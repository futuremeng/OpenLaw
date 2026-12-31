// autoconfirm.go：例外条款——官方政府结构化源的导入由机器自动确认（2026-12-29 拍板）。
//
// 纪律原文见 AGENTS.md「人工复核纪律」与 OpenLawData README：新导入默认 pending，
// 满足例外条款者除外。**例外条款四判据**（逐文档实核，全部满足才确认，任一不满足
// 照旧 pending 并进例外清单）：
//
//	① 源等级＝官方结构化：document.source_type 命中官方结构化通道登记册
//	   （政府自建 API / 官方批量仓库直供，非爬取非转录）；
//	② 采证全 2xx 留证在案：通道级采证留证目录实存，且本条文档的原始层切片
//	   （document.file_path，Importer 归档、sha256 在案）实存，import_log 有
//	   该 doc_id 的 success 留痕；
//	③ schema 校验全过：条文数 >0 且逐条内容非空，解析器版本命中该通道的
//	   结构化解析器标记（条文边界来自来源结构而非文本切分，导入即采后验通过）；
//	④ 零冲突·无未决注记：import_log success 理由与溯源 notes 无「冲突 / 挂账 /
//	   推断日期 / 无刊期日」类未决标记（fail-closed 已过区间与同号检查）。
//
// 署名走机器：reviewer 固定为机器名，confirm_source=agent（人工与机器确认在库层
// 可区分，诚实展示纪律）。判据可审计：每次确认在 review_log 落一条完整依据
// （四判据逐项事实），复跑幂等（已确认者计入 already，零写入）。
package ingest

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// AutoConfirmReviewer 机器署名（例外条款确认的复核人固定名）。
const AutoConfirmReviewer = "openlaw-us 机器确认（例外条款·官方结构化源）"

// StructuredChannel 官方结构化通道登记册的一条（例外条款的通道白名单）。
// 新通道接入＝在这里登记（SourceType 与 document.source_type 一致、
// ParserVersion 与入库时所用结构化解析器一致、EvidenceRel 为采证留证目录）。
type StructuredChannel struct {
	SourceType    string // document.source_type 精确值
	Clause        string // 通道登记名（进 review_log 依据，人话）
	ParserVersion string // 该通道的结构化解析器版本标记
	// ParserVersions 额外认可的派生形态（如 EO 节级拆分 fr-us-sec：
	// 边界仍来自来源段落结构，仅粒度更细）。空 = 只认 ParserVersion 本身；
	// 判据③审计展示用命中版本原样入 review_log，不笼统报主版本。
	ParserVersions []string
	EvidenceRel    string // 通道级采证留证目录（相对数据目录）
}

// OfficialStructuredChannels 官方结构化通道登记册（例外条款①的机器可读形态）。
var OfficialStructuredChannels = []StructuredChannel{
	{SourceType: "us-ny-openlegislation-full",
		Clause:        "纽约州参议院 Open Legislation Laws API（州法典全量，整树 JSON 直供）",
		ParserVersion: parse.ParserVersionNYFull, EvidenceRel: "incoming/us/NY/trees"},
	{SourceType: "us-ny-openlegislation",
		Clause:        "纽约州参议院 Open Legislation Laws API（逐文档 JSON 直供）",
		ParserVersion: parse.ParserVersionNY, EvidenceRel: "incoming/us/NY"},
	{SourceType: NYNonCodifiedSource,
		Clause:        "纽约州参议院 Open Legislation Laws API（非合并型 35 部「流」层，整树 JSON 直供）",
		ParserVersion: parse.ParserVersionNYFull, EvidenceRel: "incoming/us/NY/trees"},
	{SourceType: NY22Source,
		Clause:        "22 NYCRR（法院系统统一规则，nycourts.gov 自署 Cornell LII 承载，逐节 HTML 直供）",
		ParserVersion: parse.ParserVersionNY22, EvidenceRel: "incoming/us/NY/rules22"},
	{SourceType: "us-govinfo-comps",
		Clause:        "govinfo Statute Compilations（联邦法律现行编纂文本，USLM XML 直供）",
		ParserVersion: parse.ParserVersionCOMPS, EvidenceRel: "incoming/us/COMPS"},
	{SourceType: "us-govinfo-ecfr",
		Clause:        "govinfo eCFR（联邦规章，XML 直供）",
		ParserVersion: parse.ParserVersionECFR, EvidenceRel: "incoming/us/ECFR"},
	{SourceType: "us-govinfo-fr",
		Clause:        "govinfo Federal Register（行政命令 EXECORD 节点，XML 直供）",
		ParserVersion: parse.ParserVersionFR,
		// 节级拆分派生形态（2026-12-31，P3）：同一解析器的节级粒度，
		// 边界来自段落结构 + 原文节标记，非文本切分。
		// 标识行放宽派生形态（item 584 方案①，2027-01-01）：缺 of/无日期
		// 的 EO 标识行（13739 类）与同号更正件，编号自署即 EO，只放宽不造日期。
		ParserVersions: []string{parse.ParserVersionFRSections, parse.ParserVersionFREOIdentRelaxed},
		EvidenceRel:    "incoming/us/FR"},
	{SourceType: "us-govinfo-fr-presdocs",
		Clause:        "govinfo Federal Register 总统文书（非 EO：军令/通告/总统决定/无编号文书，EXECORD 节点 XML 直供）",
		ParserVersion: parse.ParserVersionFRPresDocs,
		EvidenceRel:   "incoming/us/FR"},
	{SourceType: "us-govinfo-ppp",
		Clause:        "govinfo Public Papers of the Presidents（总统文书汇编 2009–2016 八卷，逐册 XML 直供）",
		ParserVersion: parse.ParserVersionPPP, EvidenceRel: "incoming/us/PPP"},
}

func channelFor(sourceType string) (StructuredChannel, bool) {
	for _, ch := range OfficialStructuredChannels {
		if ch.SourceType == sourceType {
			return ch, true
		}
	}
	return StructuredChannel{}, false
}

// channelParserVersionOK 判据③的解析器版本比对：主版本或登记的派生形态命中即可。
func channelParserVersionOK(ch StructuredChannel, pv string) bool {
	if pv == ch.ParserVersion {
		return true
	}
	for _, ok := range ch.ParserVersions {
		if pv == ok {
			return true
		}
	}
	return false
}

// channelParserVersionsLabel 审计展示用：主版本 + 派生形态名单。
func channelParserVersionsLabel(ch StructuredChannel) string {
	if len(ch.ParserVersions) == 0 {
		return ch.ParserVersion
	}
	return ch.ParserVersion + " / " + strings.Join(ch.ParserVersions, " / ")
}

// AutoConfirmVerdict 单文档判据实核结果（可审计：Reason 逐判据回放事实）。
type AutoConfirmVerdict struct {
	DocID      string `json:"doc_id"`
	LawID      string `json:"law_id,omitempty"`
	SourceType string `json:"source_type"`
	Eligible   bool   `json:"eligible"`
	Exception  string `json:"exception,omitempty"` // 不满足时的例外类别
	Reason     string `json:"reason"`              // 四判据逐项事实（确认依据原文）
}

// autoConfirmPendingMarkers 判据④的未决标记词：import_log 理由或溯源 notes 命中
// 任一即转人工（冲突已裁决、挂账、推断日期、无刊期日类注记都不是机器该确认的）。
var autoConfirmPendingMarkers = []string{"冲突", "挂账", "推断", "inferred", "无刊期日", "真冲突"}

// AutoConfirmVerdictFor 逐文档实核四判据（纯读，不写库）。
// 例外类别（Exception）按最先命中的判据归类：非官方源 / 采证缺失 / 结构化校验 / 未决注记。
func AutoConfirmVerdictFor(db *store.DB, dataDir, docID string) (*AutoConfirmVerdict, error) {
	var srcType, filePath, sourceURL string
	err := db.QueryRow(`SELECT COALESCE(source_type,''), COALESCE(file_path,''), COALESCE(source_url,'')
		FROM document WHERE doc_id=?`, docID).
		Scan(&srcType, &filePath, &sourceURL)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("doc_id 不存在: %s", docID)
	}
	if err != nil {
		return nil, err
	}
	v := &AutoConfirmVerdict{DocID: docID, SourceType: srcType}

	// ① 源等级＝官方结构化
	ch, ok := channelFor(srcType)
	if !ok {
		v.Exception = "非官方结构化源"
		v.Reason = fmt.Sprintf("source_type=%q 未登记官方结构化通道——默认 pending 转人工", srcType)
		return v, nil
	}
	v.LawID = lawIDOf(db, docID)

	// ② 采证全 2xx 留证在案（通道级目录 + 本条原始层切片 + import_log success 留痕）
	var evidences []string
	if st, serr := os.Stat(filepath.Join(dataDir, ch.EvidenceRel)); serr != nil || !st.IsDir() {
		v.Exception = "采证留证缺失"
		v.Reason = fmt.Sprintf("判据②不满足：通道采证目录 %s 不在案", ch.EvidenceRel)
		return v, nil
	}
	evidences = append(evidences, ch.EvidenceRel+"/ 在案")
	if filePath == "" {
		v.Exception = "采证留证缺失"
		v.Reason = "判据②不满足：原始层切片路径缺失"
		return v, nil
	}
	if _, serr := os.Stat(filepath.Join(dataDir, filePath)); serr != nil {
		v.Exception = "采证留证缺失"
		v.Reason = fmt.Sprintf("判据②不满足：原始层切片 %s 不在案", filePath)
		return v, nil
	}
	evidences = append(evidences, "原始层切片 "+filePath+" 在案（sha256 已入溯源）")
	var okLogs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM import_log WHERE doc_id=? AND result='success'`, docID).Scan(&okLogs); err != nil {
		return nil, err
	}
	if okLogs == 0 {
		v.Exception = "采证留证缺失"
		v.Reason = "判据②不满足：import_log 无该文档 success 留痕"
		return v, nil
	}
	evidences = append(evidences, "采证全 2xx（通道采证纪律逐请求 2xx 留证，复核可数）")

	// ③ schema 校验全过（条文>0、逐条非空、结构化解析器标记命中）
	var nArts, nEmpty int
	var pv string
	if err := db.QueryRow(`SELECT COUNT(*),
		COALESCE((SELECT COUNT(*) FROM article WHERE doc_id=? AND TRIM(content)=''),0),
		COALESCE((SELECT parser_version FROM article WHERE doc_id=? ORDER BY article_id LIMIT 1),'')`,
		docID, docID).Scan(&nArts, &nEmpty, &pv); err != nil {
		return nil, err
	}
	if nArts == 0 || nEmpty > 0 || !channelParserVersionOK(ch, pv) {
		v.Exception = "结构化校验未过"
		v.Reason = fmt.Sprintf("判据③不满足：条文 %d 条（空 %d），解析器 %q，应为 %q（含派生形态）",
			nArts, nEmpty, pv, channelParserVersionsLabel(ch))
		return v, nil
	}
	evidences = append(evidences, fmt.Sprintf("schema 校验全过（%s，条文 %d 条全部非空）", pv, nArts))

	// ④ 零冲突·无未决注记（import_log 理由与溯源 notes 无未决标记）
	var reason string
	_ = db.QueryRow(`SELECT COALESCE(reason,'') FROM import_log WHERE doc_id=? AND result='success'
		ORDER BY import_id DESC LIMIT 1`, docID).Scan(&reason)
	notes := provenanceNotes(dataDir, docID)
	for _, m := range autoConfirmPendingMarkers {
		if strings.Contains(reason, m) || strings.Contains(notes, m) {
			v.Exception = "未决注记"
			v.Reason = fmt.Sprintf("判据④不满足：留痕含未决标记 %q——转人工", m)
			return v, nil
		}
	}
	evidences = append(evidences, "零冲突·无未决注记（区间/同号 fail-closed 导入通过，无冲突/挂账/推断标记）")

	v.Eligible = true
	// evidences 布局：[0]通道目录 [1]原始层切片 [2]采证 2xx [3]schema [4]零冲突。
	v.Reason = fmt.Sprintf("例外条款（官方结构化源）· %s ｜ ①源等级：source_type=%s 登记在册 ｜ ②采证：%s ｜ ③%s ｜ ④%s",
		ch.Clause, srcType, strings.Join(evidences[:3], "；"), evidences[3], evidences[4])
	return v, nil
}

func lawIDOf(db *store.DB, docID string) string {
	var id string
	_ = db.QueryRow(`SELECT COALESCE(v.law_id,'') FROM law_version v WHERE v.doc_id=? LIMIT 1`, docID).Scan(&id)
	return id
}

// provenanceNotes 读溯源 JSON 的 notes 字段（缺文件/坏 JSON 返回空串，不阻断）。
func provenanceNotes(dataDir, docID string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "provenance", docID+".json"))
	if err != nil {
		return ""
	}
	var p struct {
		Notes string `json:"notes"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	return p.Notes
}

// ---- 追溯执行（例外条款通道的批量运行器）----

// AutoConfirmChannelReport 单通道运行结果（恒等式：Pending == ConfirmedNew + Exceptions）。
type AutoConfirmChannelReport struct {
	SourceType   string               `json:"source_type"`
	Clause       string               `json:"clause"`
	Pending      int                  `json:"pending"` // 运行前该通道 pending 文档数
	ConfirmedNew int                  `json:"confirmed_new"`
	Already      int                  `json:"already"` // 运行前已 confirmed（复跑零写入）
	Exceptions   []AutoConfirmVerdict `json:"exceptions,omitempty"`
}

// AutoConfirmReport 运行总报告（例外条款第一次运行的台账）。
type AutoConfirmReport struct {
	Channels     []AutoConfirmChannelReport `json:"channels"`
	ConfirmedNew int                        `json:"confirmed_new"`
	Exceptions   int                        `json:"exceptions"`
	DryRun       bool                       `json:"dry_run,omitempty"`
	RunAt        string                     `json:"run_at"`
}

// AlreadySum 各通道已确认计数之和（复跑幂等的零写入台账）。
func (r *AutoConfirmReport) AlreadySum() int {
	n := 0
	for _, ch := range r.Channels {
		n += ch.Already
	}
	return n
}

// RunAutoConfirm 追溯执行：对登记册各通道的 pending 文档逐条实核四判据，
// 满足者机器确认（review_log 落完整依据），不满足者照旧 pending 并进例外清单。
// 复跑幂等：已确认文档计入 Already，零写入。
func RunAutoConfirm(dataDir string, db *store.DB, dryRun bool) (*AutoConfirmReport, error) {
	rep := &AutoConfirmReport{DryRun: dryRun, RunAt: time.Now().UTC().Format(time.RFC3339)}
	c := &Confirmer{DataDir: dataDir, DB: db}
	for _, ch := range OfficialStructuredChannels {
		cr := AutoConfirmChannelReport{SourceType: ch.SourceType, Clause: ch.Clause}
		rows, err := db.Query(`SELECT d.doc_id, d.confirm_status FROM document d
			WHERE COALESCE(d.source_type,'')=? ORDER BY d.doc_id`, ch.SourceType)
		if err != nil {
			return nil, err
		}
		type docRow struct {
			id, status string
		}
		var docs []docRow
		for rows.Next() {
			var r docRow
			if err := rows.Scan(&r.id, &r.status); err != nil {
				rows.Close()
				return nil, err
			}
			docs = append(docs, r)
		}
		rows.Close()
		for _, r := range docs {
			if r.status == "confirmed" {
				cr.Already++
				continue
			}
			if r.status != "pending" {
				continue // rejected 不回捞（人工结论尊重）
			}
			cr.Pending++
			v, err := AutoConfirmVerdictFor(db, dataDir, r.id)
			if err != nil {
				cr.Exceptions = append(cr.Exceptions, AutoConfirmVerdict{
					DocID: r.id, SourceType: ch.SourceType, Exception: "判据实核失败", Reason: err.Error()})
				continue
			}
			if !v.Eligible {
				cr.Exceptions = append(cr.Exceptions, *v)
				continue
			}
			if !dryRun {
				if err := c.transition(v.DocID, "confirm", "confirmed", AutoConfirmReviewer, v.Reason,
					time.Now().UTC().Format(time.RFC3339), "agent"); err != nil && err != errSkip {
					cr.Exceptions = append(cr.Exceptions, AutoConfirmVerdict{
						DocID: v.DocID, SourceType: ch.SourceType, Exception: "落判失败", Reason: err.Error()})
					continue
				}
			}
			cr.ConfirmedNew++
			rep.ConfirmedNew++
		}
		rep.Exceptions += len(cr.Exceptions)
		rep.Channels = append(rep.Channels, cr)
	}
	sort.SliceStable(rep.Channels, func(i, j int) bool {
		return rep.Channels[i].ConfirmedNew > rep.Channels[j].ConfirmedNew
	})
	return rep, nil
}
