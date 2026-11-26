// refcheck.go 僵尸引用审计（docs/design-stale-ref-audit.md，P1）。
//
// 命题：现行有效的法规条文中，有若干处对具体条文的引用，其指向的法规或条文在判定日
// T 已经废止、改号或删除（灵感来自 lexifina/global-law 的 dead_reference 证书）。
// 本文件是库层 runner——桌面端与 CLI 必须走同一代码路径；默认**只读、不开事务**：
// 唯一例外是显式给出 DataDir 时的溯源核验，复用 CheckDocument 既有入口
// （断链按既有纪律写 validate_log，与数据自检同一路径，绝非本文件另起写路径；
// 只读连接下该写入自然失败被丢弃，证据以报告与证书为准，CLI 须如实声明。）
//
// 判定是机械的，**不是法律意见**：一切 flag 一律 pending；真实缺陷/预期内/误报
// 由人工落判（P2）。为凑数放宽判据禁止：unresolved/ambiguous/断链一律不进缺陷计数。
package validate

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// kind 常量（design §4.3 顺序表；计入缺陷的只有 repealed/moved/missing 三种）。
const (
	RefKindAmbiguous      = "ambiguous"             // 法名多候选：并列交人工，不自动采信
	RefKindUnresolved     = "unresolved"            // 法名库内无：语料覆盖问题，绝不进缺陷
	RefKindLawRepealed    = "cited_law_repealed"    // 被引法规在 T 已废止
	RefKindStatusUnknown  = "cited_status_unknown"  // 被引法规无版本链：缺证据，不判
	RefKindArticleMoved   = "cited_article_moved"   // 现行无、历史版本有（改号/并入/删条）
	RefKindArticleMissing = "cited_article_missing" // 条号从未存在于任何版本
	RefKindNotYet         = "cited_not_yet"         // 被引现行版本在 T 尚未生效：v1 只报告
)

// 链核验状态。
const (
	ChainStatusOK        = "ok"
	ChainStatusBroken    = "broken"
	ChainStatusUnchecked = "unchecked"
)

// CheckerID 证书里的检查器标识（改行为必须改这里，findings 可追溯）。
const CheckerID = "openlaw-refcheck/0.1.0"

// 判定日 T 的依据来源（输出必须标明，不得用本机时间冒充当期日）。
const (
	TSourceFlag = "flag -T"
	TSourceMeta = "meta corpus_release_date"
	TSourceMax  = "语料内最晚版本生效日（兜底）"
)

var (
	refNumMark = `[一二三四五六七八九十百千零〇两0-9\x{2e80}-\x{2fdf}]+`
	// P1：《X》第N条（可带「的」前缀、第M款、后接「(的)规定」）。跨句邻接（P3）v1 不判。
	refP1Re      = regexp.MustCompile(`^[的\s]{0,3}第\s*` + refNumMark + `\s*条(?:第\s*` + refNumMark + `\s*款)?(?:的?规定)?`)
	refP2Re      = regexp.MustCompile(`^[的\s]{0,3}(?:有关)?规定的?`)
	refArticleRe = regexp.MustCompile(`第\s*` + refNumMark + `\s*条`)
	refDigitsRe  = regexp.MustCompile(`\d+`)
)

// refHintWords 复核面线索：命中即预标 hint=intended_candidate（只提示，不改 kind 不改计数）。
var refHintWords = []string{"原按照", "此前", "施行前", "过渡", "同时废止"}

// RefLimitNotes 报告必附的护栏（design §9，逐条如实披露，不得省略）。
var RefLimitNotes = []string{
	"句式外引用（跨句邻接 P3、无书名号引用）未覆盖，v1 不判。",
	"引文中的引文（「原文：《X》第N条修改为…」）会误命中，由人工分诊 false_positive 出口。",
	"目标法未入库 ≠ 已废止：unresolved 反映语料覆盖，不进缺陷计数。",
	"law_status=未知（无版本链）的目标不参与判定。",
	"whole 全文即一节的决定/公告类文本与 lang≠zho（EU 通道）不参与判定。",
	"T 用发布日语义，历史条文中指向「当时有效」的引用不在判定范围。",
	"本审计不构成法律意见；真实缺陷由复核人落判，机器不裁决。",
}

// ---------- 证书与报告结构（findings.jsonl 每行 = 一个 RefFlag，design §5） ----------

// RefTool 证书头：判定环境与判定日及其依据。
type RefTool struct {
	Checker       string `json:"checker"`
	CorpusRelease string `json:"corpus_release"` // 语料无标识时为空串，界面显示「缺失」
	SchemaVersion string `json:"schema_version"`
	T             string `json:"T"`
	TSource       string `json:"T_source"`
}

// RefQuoteSpan 引用短语在条文原文（Kangxi 折叠后文本）中的偏移（字节）与原文，供界面定位。
type RefQuoteSpan struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Text  string `json:"text"`
}

// RefCiting 引用方（引文所在的现行条文）。
type RefCiting struct {
	LawID           string       `json:"law_id"`
	LawName         string       `json:"law_name"`
	VersionID       string       `json:"version_id"`
	VersionInterval []any        `json:"version_interval"` // [effective, expire|null]
	ArticleID       string       `json:"article_id"`
	ArticleNo       string       `json:"article_no"`
	QuoteSpan       RefQuoteSpan `json:"quote_span"`
	DocID           string       `json:"doc_id"`
	SHA256          string       `json:"sha256"`
}

// RefVersionRef 版本级反查锚点（doc_id+sha256 可回官方文件）。
type RefVersionRef struct {
	VersionID string `json:"version_id"`
	VersionNo string `json:"version_no,omitempty"`
	Effective string `json:"effective"`
	Expire    string `json:"expire,omitempty"`
	DocID     string `json:"doc_id"`
	SHA256    string `json:"sha256"`
}

// RefCurrentArticle 所引条号在现行版本内的查证结果。
type RefCurrentArticle struct {
	Exists            bool   `json:"exists"`
	SearchedVersionID string `json:"searched_version_id,omitempty"`
}

// RefCited 被引方在 T 的状态快照。
type RefCited struct {
	WrittenName         string             `json:"written_name"`
	ResolvedFrom        string             `json:"resolved_from,omitempty"`
	DateDisambiguated   bool               `json:"date_disambiguated,omitempty"`
	Candidates          []LawCandidate     `json:"candidates,omitempty"` // ambiguous 时并列交人工
	LawID               string             `json:"law_id,omitempty"`
	LawStatusAtT        string             `json:"law_status_at_T,omitempty"`
	WrittenArticleNo    string             `json:"written_article_no,omitempty"` // 空 = P2 法级
	ArticleNumber       int                `json:"article_number,omitempty"`
	CurrentArticle      *RefCurrentArticle `json:"current_article,omitempty"`
	LastVersionHavingIt *RefVersionRef     `json:"last_version_having_it,omitempty"`
}

// RefHistoryEntry 被引法规版本链快照（证书 history 字段）。
type RefHistoryEntry struct {
	VersionNo     string `json:"version_no"`
	EffectiveDate string `json:"effective_date"`
	ExpireDate    string `json:"expire_date,omitempty"`
	DocID         string `json:"doc_id"`
	SHA256        string `json:"sha256"`
}

// RefChangedBy 归因：被引目标的版本边界由哪部法写成（relation 修改/废止）。
type RefChangedBy struct {
	LawID         string `json:"law_id"`
	Name          string `json:"name"`
	DocID         string `json:"doc_id,omitempty"`
	Relation      string `json:"relation"`
	ConfirmStatus string `json:"confirm_status"`
}

// RefBlame git blame 等价物。relation 缺失或 pending 时 note 必须如实写「归因未确认」，
// 不得留空当无。
type RefBlame struct {
	ChangedBy *RefChangedBy `json:"changed_by"`
	Note      string        `json:"note"`
}

// RefChain 溯源链核验（仅当给出 DataDir 时执行；断链 = 证据不足，不进缺陷计数）。
type RefChain struct {
	Status string  `json:"status"` // ok | broken | unchecked
	Issues []Issue `json:"issues,omitempty"`
}

// RefTriage 人工落判槽（P1 恒为 null——机器不裁决）。
type RefTriage struct {
	Verdict  *string `json:"verdict"`
	Reviewer *string `json:"reviewer"`
	Reason   *string `json:"reason"`
	At       *string `json:"at"`
}

// RefFlag findings.jsonl 每行。
type RefFlag struct {
	FlagID string `json:"flag_id"`
	Kind   string `json:"kind"`
	Hint   string `json:"hint,omitempty"` // intended_candidate
	// Defect 机器候选标记：kind 计入缺陷且溯源链未断。最终「缺陷数」由人工落判给出。
	Defect  bool              `json:"defect_candidate"`
	Tool    RefTool           `json:"tool"`
	Citing  RefCiting         `json:"citing"`
	Cited   RefCited          `json:"cited"`
	History []RefHistoryEntry `json:"history,omitempty"`
	Blame   *RefBlame         `json:"blame,omitempty"`
	Chain   RefChain          `json:"chain"`
	Triage  RefTriage         `json:"triage"`
}

// RefCounts 计数。落判前缺陷只能叫「候选」；unresolved/ambiguous 单列，不混入缺陷。
type RefCounts struct {
	CitingArticles   int            `json:"citing_articles"`
	Citations        int            `json:"citations"`
	Flags            int            `json:"flags"`
	DefectCandidates int            `json:"defect_candidates"`
	ChainBroken      int            `json:"chain_broken_downgraded"`
	ByKind           map[string]int `json:"by_kind"`
}

// RefCheckReport 一次审计的完整产出。
type RefCheckReport struct {
	Tool       RefTool   `json:"tool"`
	Counts     RefCounts `json:"counts"`
	Flags      []RefFlag `json:"flags"`
	LimitNotes []string  `json:"limits"`
}

// RefCheckOptions 审计参数。DataDir 为空 = 跳过溯源核验（chain=unchecked，
// 缺陷候选照常计数但报告必须注明未核验）；正常使用应始终给真实数据目录。
type RefCheckOptions struct {
	DataDir string
	T       string   // 判定日；空 = meta corpus_release_date → 语料 max(effective_date) 兜底
	Kinds   []string // 输出过滤（计数仍按全量）
	LawID   string   // 只看引用方为该法规
	Limit   int      // flag 数上限（0=不限）
}

// ---------- 内部类型 ----------

// refVersionRow 被引法规版本链一行。
type refVersionRow struct {
	VersionID, VersionNo, Effective, Expire, DocID, SHA256, Lang string
}

// namedResolution ResolveNamedVersion 在判定日语义下的归一结果。
type namedResolution struct {
	status     string // ""=唯一确定 | ambiguous | unresolved
	lawID      string
	resolved   string // full_name|short_name|alias|name_rule
	disambig   bool
	candidates []LawCandidate
	inForce    *refVersionRow // T 时现行版本（若有）
}

// foundCite 条文文本里认出的一处引用。
type foundCite struct {
	name      string
	mark      string // P1 的条号原文（P2 为空 = 法级）
	spanStart int    // 字节偏移（Kangxi 折叠后文本）
	spanEnd   int
}

// ---------- runner ----------

// RunRefCheck 只读审计（design §4）。不开事务、不写业务表；唯一可能的写入是
// DataDir 核验模式下 CheckDocument 对断链的 validate_log（既有纪律，不静默）。
func RunRefCheck(db *store.DB, opts RefCheckOptions) (*RefCheckReport, error) {
	tStr, tSource, err := resolveAuditT(db, opts.T)
	if err != nil {
		return nil, err
	}
	rep := &RefCheckReport{
		Tool:       RefTool{Checker: CheckerID, SchemaVersion: store.SchemaVersion, T: tStr, TSource: tSource},
		Counts:     RefCounts{ByKind: map[string]int{}},
		LimitNotes: RefLimitNotes,
	}
	if v, ok := metaValue(db, "corpus_release"); ok {
		rep.Tool.CorpusRelease = v
	}

	resolveCache := map[string]*namedResolution{}
	versCache := map[string][]refVersionRow{}
	chainCache := map[string][]Issue{}
	seen := map[string]bool{}

	kindFilter := map[string]bool{}
	for _, k := range opts.Kinds {
		if k = strings.TrimSpace(k); k != "" {
			kindFilter[k] = true
		}
	}

	rows, err := db.Query(`
		SELECT a.article_id, a.version_id, a.article_no, a.content, a.doc_id, d.sha256,
		       v.effective_date, COALESCE(v.expire_date, ''), l.law_id, l.name
		FROM article a
		JOIN law_version v ON v.version_id = a.version_id
		JOIN law l ON l.law_id = v.law_id
		JOIN document d ON d.doc_id = a.doc_id
		WHERE v.effective_date <= ? AND (v.expire_date IS NULL OR v.expire_date > ?)
		  AND a.parser_version NOT LIKE '%+whole'
		  AND a.article_no <> '全文' AND a.article_no NOT LIKE 'Article%'
		  AND COALESCE(v.lang, 'zho') = 'zho'
		ORDER BY a.article_id`, tStr, tStr)
	if err != nil {
		return nil, fmt.Errorf("遍历引用方失败: %w", err)
	}
	defer rows.Close() // 下方显式 Close 后重复调用为 no-op，仅为兑错误早退路径
	// 先一次性装入（现行条文库量级，几万行）再判定：store 的连接池只有 1 条连接
	// （SetMaxOpenConns(1)），游标未关时嵌套查询会死锁在池上等空闲。
	type citingRow struct{ articleID, versionID, articleNo, content, docID, sha, eff, exp, lawID, lawName string }
	var all []citingRow
	for rows.Next() {
		var r citingRow
		if err := rows.Scan(&r.articleID, &r.versionID, &r.articleNo, &r.content, &r.docID,
			&r.sha, &r.eff, &r.exp, &r.lawID, &r.lawName); err != nil {
			return nil, err
		}
		if opts.LawID != "" && r.lawID != opts.LawID {
			continue
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for _, r := range all {
		rep.Counts.CitingArticles++
		cites := extractRefCites(r.content)
		if len(cites) == 0 {
			continue
		}
		hint := ""
		for _, w := range refHintWords {
			if strings.Contains(r.content, w) {
				hint = "intended_candidate"
				break
			}
		}
		for _, ct := range cites {
			rep.Counts.Citations++
			res := resolveForAudit(db, ct.name, tStr, resolveCache)
			flag, flagged := buildFlag(db, opts, rep.Tool, res, ct,
				RefCiting{
					LawID: r.lawID, LawName: r.lawName, VersionID: r.versionID,
					VersionInterval: []any{r.eff, nilIfEmpty(r.exp)},
					ArticleID:       r.articleID, ArticleNo: r.articleNo,
					QuoteSpan: RefQuoteSpan{Start: ct.spanStart, End: ct.spanEnd,
						Text: refSpanText(r.content, ct.spanStart, ct.spanEnd)},
					DocID: r.docID, SHA256: r.sha,
				}, tStr, versCache, chainCache)
			if !flagged {
				continue
			}
			if seen[flag.FlagID] {
				continue // 同一条文重复引用同一目标只 flag 一次
			}
			seen[flag.FlagID] = true
			flag.Hint = hint
			if len(kindFilter) > 0 && !kindFilter[flag.Kind] {
				continue // 过滤只影响输出，计数保持全量
			}
			rep.Counts.ByKind[flag.Kind]++
			rep.Counts.Flags++
			if flag.Defect {
				rep.Counts.DefectCandidates++
			}
			if flag.Chain.Status == ChainStatusBroken {
				rep.Counts.ChainBroken++
			}
			rep.Flags = append(rep.Flags, flag)
			if opts.Limit > 0 && len(rep.Flags) >= opts.Limit {
				return rep, nil
			}
		}
	}
	return rep, nil
}

// ---------- 判定日 ----------

// resolveAuditT T 的三级来源：-T flag > meta.corpus_release_date > 语料 max(effective_date)。
// law_status 视图用 date('now') 钉死、不可参数化，所以一律由 Go 侧按 T 判定（design §2）。
// 绝不取本机时间——机器日期不等于语料发布日。
func resolveAuditT(db *store.DB, flagT string) (string, string, error) {
	if flagT != "" {
		if d := normalizeISODate(flagT); d != "" {
			return d, TSourceFlag, nil
		}
		return "", "", fmt.Errorf("-T 不是合法日期（须 YYYY-MM-DD）: %q", flagT)
	}
	if v, ok := metaValue(db, "corpus_release_date"); ok {
		if d := normalizeISODate(v); d != "" {
			return d, TSourceMeta, nil
		}
	}
	var maxEff string
	err := db.QueryRow(`SELECT COALESCE(MAX(effective_date), '') FROM law_version`).Scan(&maxEff)
	if err != nil {
		return "", "", fmt.Errorf("读取语料最晚版本生效日失败: %w", err)
	}
	if d := normalizeISODate(maxEff); d != "" {
		return d, TSourceMax, nil
	}
	return "", "", fmt.Errorf("无法确定判定日：语料没有任何版本生效日期，请用 -T 显式指定")
}

func metaValue(db *store.DB, key string) (string, bool) {
	var v string
	err := db.QueryRow(`SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	return v, err == nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---------- 法名解析（缓存按法名；语义见 ResolveNamedVersion） ----------

func resolveForAudit(db *store.DB, name, tStr string, cache map[string]*namedResolution) *namedResolution {
	if r, ok := cache[name]; ok {
		return r
	}
	r := &namedResolution{}
	rv, lr, err := ResolveNamedVersion(db, name, tStr)
	switch {
	case err != nil: // ErrAmbiguousLawName：并列候选交人工，不自动采信
		r.status = RefKindAmbiguous
		if lr != nil {
			r.candidates = lr.Candidates
		}
	case rv == nil && (lr == nil || len(lr.Candidates) == 0):
		r.status = RefKindUnresolved
	case rv == nil: // 法在库、T 日无生效版本：状态由版本链判定
		r.lawID = lr.Candidates[0].LawID
		r.resolved = lr.Candidates[0].ResolvedFrom
		r.disambig = lr.DateDisambiguated
	default:
		r.lawID = rv.LawID
		r.resolved = rvResolvedFrom(lr)
		r.disambig = lr != nil && lr.DateDisambiguated
		r.inForce = &refVersionRow{VersionID: rv.VersionID, VersionNo: rv.VersionNo,
			Effective: rv.EffectiveDate, Expire: rv.ExpireDate, DocID: rv.DocID}
	}
	cache[name] = r
	return r
}

func rvResolvedFrom(lr *LawResolution) string {
	if lr != nil && len(lr.Candidates) > 0 {
		return lr.Candidates[0].ResolvedFrom
	}
	return ""
}

// ---------- 被引法规版本链与 T 日时效 ----------

func refVersions(db *store.DB, lawID string, cache map[string][]refVersionRow) []refVersionRow {
	if vs, ok := cache[lawID]; ok {
		return vs
	}
	var vs []refVersionRow
	rows, err := db.Query(`
		SELECT v.version_id, v.version_no, v.effective_date, COALESCE(v.expire_date, ''),
		       v.doc_id, d.sha256, COALESCE(v.lang, 'zho')
		FROM law_version v JOIN document d ON d.doc_id = v.doc_id
		WHERE v.law_id = ? ORDER BY v.effective_date, v.version_no`, lawID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var r refVersionRow
			if err := rows.Scan(&r.VersionID, &r.VersionNo, &r.Effective, &r.Expire,
				&r.DocID, &r.SHA256, &r.Lang); err == nil {
				vs = append(vs, r)
			}
		}
	}
	cache[lawID] = vs
	return vs
}

// lawStatusAtT 与 law_status 视图同一优先级序列，只是把 date('now') 换成参数 T：
// 无版本→未知；有现行且更早有版本→已修改；有现行→现行有效；
// 全部未到期→尚未生效；曾有但现行区间为空→已废止。
func lawStatusAtT(vs []refVersionRow, t string) string {
	if len(vs) == 0 {
		return "未知"
	}
	var cur *refVersionRow
	var anyBefore, anyAfter bool
	for i := range vs {
		v := &vs[i]
		switch {
		case v.Effective <= t && (v.Expire == "" || v.Expire > t):
			if cur == nil || v.Effective > cur.Effective {
				cur = v
			}
		case v.Effective <= t:
			anyBefore = true
		default:
			anyAfter = true
		}
	}
	switch {
	case cur != nil:
		for _, v := range vs {
			if v.Effective < cur.Effective {
				return "已修改"
			}
		}
		return "现行有效"
	case !anyBefore && anyAfter:
		return "尚未生效"
	default:
		return "已废止"
	}
}

// ---------- 条文文本里的引用识别（design §3：P1/P2 封闭句式集） ----------

func extractRefCites(content string) []foundCite {
	folded := parse.FoldKangxi(content)
	var out []foundCite
	for _, m := range bookTitleRe.FindAllStringSubmatchIndex(folded, -1) {
		name := punctStripRe.ReplaceAllString(folded[m[2]:m[3]], "")
		if name == "" {
			continue
		}
		tail := folded[m[1]:]
		if mm := refP1Re.FindStringIndex(tail); mm != nil && mm[1] > 0 {
			phrase := tail[:mm[1]]
			mark := refArticleRe.FindString(phrase)
			if mark == "" {
				continue
			}
			out = append(out, foundCite{name: name, mark: mark,
				spanStart: m[0], spanEnd: m[1] + mm[1]})
			continue
		}
		if mm := refP2Re.FindStringIndex(tail); mm != nil && mm[1] > 0 {
			out = append(out, foundCite{name: name, spanStart: m[0], spanEnd: m[1] + mm[1]})
		}
	}
	return out
}

func refSpanText(content string, start, end int) string {
	folded := parse.FoldKangxi(content)
	if end > len(folded) {
		end = len(folded)
	}
	return folded[start:end]
}

// ---------- flag 组装（kind 判定顺序照 design §4.3） ----------

func buildFlag(db *store.DB, opts RefCheckOptions, tool RefTool, res *namedResolution, ct foundCite,
	citing RefCiting, tStr string, versCache map[string][]refVersionRow, chainCache map[string][]Issue) (RefFlag, bool) {
	flag := RefFlag{Tool: tool, Citing: citing}
	cited := RefCited{WrittenName: ct.name}
	if ct.mark != "" {
		written := strings.Join(strings.Fields(ct.mark), "")
		cited.WrittenArticleNo = written
		if n, ok := parse.ArticleNumber(written); ok {
			cited.ArticleNumber = n
		}
	}

	switch res.status {
	case RefKindAmbiguous:
		flag.Kind = RefKindAmbiguous
		cited.Candidates = res.candidates
	case RefKindUnresolved:
		flag.Kind = RefKindUnresolved
	default:
		cited.LawID = res.lawID
		cited.ResolvedFrom = res.resolved
		cited.DateDisambiguated = res.disambig
		vs := refVersions(db, res.lawID, versCache)
		status := lawStatusAtT(vs, tStr)
		cited.LawStatusAtT = status
		cur := inForceRow(vs, tStr)
		switch {
		case status == "未知":
			flag.Kind = RefKindStatusUnknown
		case status == "已废止":
			flag.Kind = RefKindLawRepealed
		case status == "尚未生效":
			flag.Kind = RefKindNotYet
		case ct.mark == "": // P2 法级：现行/已修改 = 法规存在，无缺陷
			return RefFlag{}, false
		default:
			flag.Kind = articleAudit(db, res, vs, cur, cited.ArticleNumber, ct.mark, &cited)
			if flag.Kind == "" {
				return RefFlag{}, false // 条号在现行版本存在
			}
		}
		flag.History = refHistory(vs)
		flag.Blame = blameFor(db, res.lawID)
	}
	flag.Cited = cited
	flag.FlagID = refFlagID(citing.ArticleID, res, ct, flag.Kind)

	if defectKind(flag.Kind) {
		inForceDoc := ""
		if res.inForce != nil {
			inForceDoc = res.inForce.DocID
		}
		if issues := chainIssues(db, opts.DataDir, citing, cited, inForceDoc, chainCache); len(issues) > 0 {
			flag.Chain = RefChain{Status: ChainStatusBroken, Issues: issues}
		} else if opts.DataDir != "" {
			flag.Chain = RefChain{Status: ChainStatusOK}
			flag.Defect = true
		} else {
			flag.Chain = RefChain{Status: ChainStatusUnchecked}
			flag.Defect = true // 未核验：候选照记，报告必须注明未经溯源核验
		}
	} else if opts.DataDir != "" {
		flag.Chain = RefChain{Status: ChainStatusOK}
	} else {
		flag.Chain = RefChain{Status: ChainStatusUnchecked}
	}
	return flag, true
}

func defectKind(kind string) bool {
	switch kind {
	case RefKindLawRepealed, RefKindArticleMoved, RefKindArticleMissing:
		return true
	}
	return false
}

// articleAudit 现行版本内按数字比对条号；现行无、历史有 = moved；全无 = missing。
func articleAudit(db *store.DB, res *namedResolution, vs []refVersionRow, cur *refVersionRow,
	want int, mark string, cited *RefCited) string {
	if cur == nil {
		return ""
	}
	cited.CurrentArticle = &RefCurrentArticle{Exists: false, SearchedVersionID: cur.VersionID}
	if versionHasArticle(db, cur.VersionID, want, mark) {
		cited.CurrentArticle.Exists = true
		return ""
	}
	var last *RefVersionRef
	for i := range vs {
		if vs[i].VersionID == cur.VersionID {
			continue
		}
		if versionHasArticle(db, vs[i].VersionID, want, mark) {
			last = &RefVersionRef{VersionID: vs[i].VersionID, VersionNo: vs[i].VersionNo,
				Effective: vs[i].Effective, Expire: vs[i].Expire, DocID: vs[i].DocID, SHA256: vs[i].SHA256}
		}
	}
	if last != nil {
		cited.LastVersionHavingIt = last
		return RefKindArticleMoved
	}
	return RefKindArticleMissing
}

// versionHasArticle 按数字比对（写法差异不构成缺陷——matchArticleByNumber 既有口径）；
// 数字解析不出的条号（如「Article 5」）退化为阿拉伯数字片段与原文比对。
func versionHasArticle(db *store.DB, versionID string, want int, mark string) bool {
	if versionID == "" {
		return false
	}
	rows, err := db.Query(`SELECT article_no FROM article WHERE version_id = ?`, versionID)
	if err != nil {
		return false
	}
	defer rows.Close()
	written := strings.Join(strings.Fields(mark), "")
	for rows.Next() {
		var no string
		if err := rows.Scan(&no); err != nil {
			continue
		}
		if n, ok := parse.ArticleNumber(no); ok {
			if n == want {
				return true
			}
			continue
		}
		if want == 0 && no == written {
			return true
		}
		if m := refDigitsRe.FindString(no); m != "" && atoiSafe(m) == want {
			return true
		}
	}
	return false
}

func inForceRow(vs []refVersionRow, t string) *refVersionRow {
	for i := range vs {
		v := &vs[i]
		if v.Effective <= t && (v.Expire == "" || v.Expire > t) {
			return v
		}
	}
	return nil
}

func refHistory(vs []refVersionRow) []RefHistoryEntry {
	out := make([]RefHistoryEntry, 0, len(vs))
	for _, v := range vs {
		out = append(out, RefHistoryEntry{VersionNo: v.VersionNo, EffectiveDate: v.Effective,
			ExpireDate: v.Expire, DocID: v.DocID, SHA256: v.SHA256})
	}
	return out
}

// blameFor 被引法规的版本边界由哪部法写成：relation(修改/废止)。废止优先；
// 未挂或 pending 必须如实标注「归因未确认」，不得留空当无。
func blameFor(db *store.DB, citedLawID string) *RefBlame {
	if citedLawID == "" {
		return nil
	}
	rows, err := db.Query(`
		SELECT r.src_law_id, l.name, COALESCE(r.based_on_doc_id, ''), r.relation_type, r.confirm_status
		FROM relation r JOIN law l ON l.law_id = r.src_law_id
		WHERE r.dst_law_id = ? AND r.relation_type IN ('修改', '废止')
		ORDER BY CASE r.relation_type WHEN '废止' THEN 0 ELSE 1 END, r.src_law_id`, citedLawID)
	if err != nil {
		return &RefBlame{Note: "关联关系无法读取：归因未确认"}
	}
	defer rows.Close()
	if !rows.Next() {
		return &RefBlame{Note: "关联关系缺失：归因未确认"}
	}
	var cb RefChangedBy
	if err := rows.Scan(&cb.LawID, &cb.Name, &cb.DocID, &cb.Relation, &cb.ConfirmStatus); err != nil {
		return &RefBlame{Note: "关联关系无法读取：归因未确认"}
	}
	note := ""
	if cb.ConfirmStatus != "confirmed" {
		note = "关联关系待人工确认：归因未确认"
	}
	return &RefBlame{ChangedBy: &cb, Note: note}
}

// chainIssues 反查锚点核验：引用方条文文档 + 被引法现行文档 + 最后一个含所引条号的版本。
// 断链 = 证据不足，不进缺陷计数（design §5 要点）。
func chainIssues(db *store.DB, dataDir string, citing RefCiting, cited RefCited, inForceDoc string, cache map[string][]Issue) []Issue {
	if dataDir == "" {
		return nil
	}
	var out []Issue
	add := func(docID string) {
		if docID == "" {
			return
		}
		if issues, ok := cache[docID]; ok {
			out = append(out, issues...)
			return
		}
		issues := CheckDocument(db, dataDir, docID)
		cache[docID] = issues
		out = append(out, issues...)
	}
	add(citing.DocID)
	add(inForceDoc)
	if cited.LastVersionHavingIt != nil {
		add(cited.LastVersionHavingIt.DocID)
	}
	return dedupIssues(out)
}

func dedupIssues(in []Issue) []Issue {
	seen := map[string]bool{}
	var out []Issue
	for _, it := range in {
		k := it.Step + "|" + it.Reason + "|" + it.ErrorCode
		if !seen[k] {
			seen[k] = true
			out = append(out, it)
		}
	}
	return out
}

// refFlagID 稳定摘要：flag_id = sha1(citing.article_id|cited.law_id|written_article_no|kind)。
// unresolved 没有 law_id，用法名占位，避免不同法名的 unresolved 引用互相吞并。
func refFlagID(articleID string, res *namedResolution, ct foundCite, kind string) string {
	target := res.lawID
	if target == "" {
		target = ":" + ct.name
	}
	key := fmt.Sprintf("%s|%s|%s|%s", articleID, target, ct.mark, kind)
	sum := sha1.Sum([]byte(key))
	return hex.EncodeToString(sum[:])[:12]
}

// ---------- 复跑增量（design §7：新增即红灯） ----------

// RefDiff 按 flag_id 对比两次 findings：新增 = 新写入的引用缺陷候选，消失 = 已被修复或语料变化。
func RefDiff(prev, cur []RefFlag) (added, gone []RefFlag) {
	prevSet := map[string]int{}
	for i, f := range prev {
		prevSet[f.FlagID] = i
	}
	curSet := map[string]bool{}
	for _, f := range cur {
		curSet[f.FlagID] = true
		if _, ok := prevSet[f.FlagID]; !ok {
			added = append(added, f)
		}
	}
	for _, f := range prev {
		if !curSet[f.FlagID] {
			gone = append(gone, f)
		}
	}
	return added, gone
}

// RefGate 发布闸口判据（design §7/§10 P3：新增缺陷候选即红灯）：只数 added 里
// Defect=true 的条目。unresolved/ambiguous 新增是语料覆盖与消歧积压，不是失效引用，
// 不得阻断发布；断链降级条目（Defect=false）同理不阻断。
func RefGate(added []RefFlag) int {
	n := 0
	for _, f := range added {
		if f.Defect {
			n++
		}
	}
	return n
}

// refKindLabel 问题类型的中文标签（报告页给人分诊用；kind 码照列不藏）。
var refKindLabel = map[string]string{
	RefKindLawRepealed:    "被引法规已废止",
	RefKindArticleMoved:   "所引条文已改号或并入",
	RefKindArticleMissing: "所引条号从未存在",
	RefKindAmbiguous:      "法名多候选待消歧",
	RefKindUnresolved:     "被引法规未入库",
	RefKindStatusUnknown:  "被引版本链未知",
	RefKindNotYet:         "被引版本尚未生效",
}

// ---------- HTML 报告 ----------

// RenderRefHTML 报告首节即计数与五桶框架（落判前两桶如实留「待人工」），
// 其后是 flag 明细（design §10 P3：每条可点回官方 PDF）。
// link 把 doc_id 解成相对报告的 href（返回空串 = 留证路径不可解析，如实显示条目号）；
// 传 nil 则明细不带链接。
func RenderRefHTML(r *RefCheckReport, link func(docID string) string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="zh-CN"><meta charset="utf-8"><title>引用失效审计报告</title>`)
	b.WriteString(`<style>body{font-family:system-ui;max-width:60em;margin:2em auto;color:#1a1a1a}` +
		`table{border-collapse:collapse}td,th{border:1px solid #bbb;padding:.3em .7em;font-size:.95em}` +
		`h1,h2{margin-top:1.4em}.miss{color:#a00}</style>`)
	b.WriteString("<h1>引用失效审计报告</h1>")
	fmt.Fprintf(&b, "<p>判定日 T = <b>%s</b>（依据：%s）。检查器 %s，模式库版本 %s，语料标识 %s。</p>",
		htmlEscape(r.Tool.T), htmlEscape(r.Tool.TSource), htmlEscape(r.Tool.Checker),
		htmlEscape(r.Tool.SchemaVersion), missingHTML(r.Tool.CorpusRelease))
	b.WriteString("<h2>计数</h2><table><tr><th>口径</th><th>数量</th></tr>")
	fmt.Fprintf(&b, "<tr><td>现行有效条文（参与判定）</td><td>%d</td></tr>", r.Counts.CitingArticles)
	fmt.Fprintf(&b, "<tr><td>识别出的跨法引用</td><td>%d</td></tr>", r.Counts.Citations)
	fmt.Fprintf(&b, "<tr><td>缺陷候选（链未断）</td><td>%d</td></tr>", r.Counts.DefectCandidates)
	fmt.Fprintf(&b, "<tr><td>证据不足降级（溯源断链）</td><td>%d</td></tr>", r.Counts.ChainBroken)
	b.WriteString("</table>")
	b.WriteString("<h2>分桶</h2><table><tr><th>kind</th><th>数量</th><th>是否计入缺陷候选</th></tr>")
	kinds := []string{RefKindLawRepealed, RefKindArticleMoved, RefKindArticleMissing,
		RefKindAmbiguous, RefKindUnresolved, RefKindStatusUnknown, RefKindNotYet}
	for _, k := range kinds {
		n := r.Counts.ByKind[k]
		hit := "否"
		if defectKind(k) {
			hit = "是"
		}
		if k == RefKindUnresolved {
			hit = "否（语料覆盖问题，不是法律缺陷）"
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%d</td><td>%s</td></tr>", htmlEscape(k), n, hit)
	}
	b.WriteString("</table>")
	b.WriteString("<h2>问题明细（每条可点回留证原文与官方 PDF）</h2>")
	if len(r.Flags) == 0 {
		b.WriteString("<p>本次审计没有产出机器 flag。</p>")
	} else {
		b.WriteString("<table><tr><th>#</th><th>问题类型</th><th>引用方条文与引文</th>" +
			"<th>被引写法（T 日状态）</th><th>溯源链</th><th>落判</th><th>留证</th></tr>")
		for i, fl := range r.Flags {
			label := refKindLabel[fl.Kind]
			if label == "" {
				label = fl.Kind
			}
			defect := ""
			if fl.Defect {
				defect = " <b>缺陷候选</b>"
			}
			citing := htmlEscape("《"+fl.Citing.LawName+"》"+fl.Citing.ArticleNo) +
				"：「" + htmlEscape(fl.Citing.QuoteSpan.Text) + "」"
			written := htmlEscape("《"+fl.Cited.WrittenName+"》"+fl.Cited.WrittenArticleNo) +
				"（" + refCitedStatusText(fl) + "）"
			links := refFlagLinks(r, fl, link)
			fmt.Fprintf(&b, "<tr><td>%d</td><td>%s（%s）%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>",
				i+1, htmlEscape(label), htmlEscape(fl.Kind), defect, citing, written,
				refChainText(fl.Chain.Status), refTriageText(fl.Triage), strings.Join(links, " · "))
		}
		b.WriteString("</table>")
	}
	b.WriteString("<h2>人工落判</h2><p>真实缺陷 / 预期内 / 误报为人工落判三分类，当前全部<b>待复核</b>；" +
		"机器不裁决，落判须署名并写结论依据。</p>")
	if r.Counts.ByKind[RefKindUnresolved] > 0 {
		b.WriteString(`<p class="miss">存在库内无名的被引法规：这是<b>语料覆盖不足</b>，不代表法规失效。` +
			`可在「按条件筛选」按名称片段确认缺失，再到「获取最新法规」从官方渠道补采。</p>`)
	}
	b.WriteString("<h2>护栏与 Limits</h2><ul>")
	for _, s := range r.LimitNotes {
		fmt.Fprintf(&b, "<li>%s</li>", htmlEscape(s))
	}
	b.WriteString("</ul></body></html>")
	return b.String()
}

func missingHTML(v string) string {
	if v == "" {
		return `<span class="miss">缺失（语料未标注发布批次）</span>`
	}
	return htmlEscape(v)
}

// refCitedStatusText 被引写法在 T 日的状态；未入库/多候选如实写明，不得留空。
func refCitedStatusText(fl RefFlag) string {
	switch fl.Kind {
	case RefKindUnresolved:
		return "未入库（语料覆盖缺口）"
	case RefKindAmbiguous:
		return "多候选待人工消歧"
	}
	if fl.Cited.LawStatusAtT == "" {
		return `<span class="miss">状态缺失</span>`
	}
	return htmlEscape(fl.Cited.LawStatusAtT)
}

func refChainText(status string) string {
	switch status {
	case ChainStatusOK:
		return "链完好"
	case ChainStatusBroken:
		return `<span class="miss">断链（证据不足，不计入缺陷）</span>`
	default:
		return "未反查（-no-chain）"
	}
}

func refTriageText(t RefTriage) string {
	if t.Verdict == nil || *t.Verdict == "" {
		return "待复核"
	}
	return htmlEscape(*t.Verdict)
}

// refFlagLinks 明细行的留证链接：引用方条文文档 + 被引现行版本文档 +
// 末个含所引条文的历史版本 + 归因决定（有则给，链接文案说清楚链到哪）。
func refFlagLinks(r *RefCheckReport, fl RefFlag, link func(string) string) []string {
	var out []string
	out = append(out, refLinkCell(link, fl.Citing.DocID, "引用方留证"))
	if inForce := refInForceDoc(fl, r.Tool.T); inForce != "" {
		out = append(out, refLinkCell(link, inForce, "被引现行留证"))
	}
	if fl.Cited.LastVersionHavingIt != nil {
		out = append(out, refLinkCell(link, fl.Cited.LastVersionHavingIt.DocID, "末含所引条文版本留证"))
	}
	if fl.Blame != nil && fl.Blame.ChangedBy != nil && fl.Blame.ChangedBy.DocID != "" {
		out = append(out, refLinkCell(link, fl.Blame.ChangedBy.DocID, "归因决定留证"))
	}
	return out
}

func refLinkCell(link func(string) string, docID, label string) string {
	if docID == "" {
		return `<span class="miss">缺失</span>`
	}
	if link != nil {
		if href := link(docID); href != "" {
			return `<a href="` + htmlEscape(href) + `">` + htmlEscape(label) + `</a>`
		}
	}
	return htmlEscape(label + "（条目 " + docID + "，留证路径不可解析）")
}

// refInForceDoc 判定日 T 现行生效的版本文档（日期 ISO 字典序比较，与 lawStatusAtT 同口径）。
func refInForceDoc(fl RefFlag, t string) string {
	for _, h := range fl.History {
		if h.EffectiveDate != "" && h.EffectiveDate <= t && (h.ExpireDate == "" || h.ExpireDate > t) {
			return h.DocID
		}
	}
	return ""
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
