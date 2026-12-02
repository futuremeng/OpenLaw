// twimport.go 「全国法规数据库」详情留证解析入库（law.jurisdiction=TW，
// docs/sources-tw.md §5、docs/design-multi-jurisdiction.md §2）。CLI（openlaw-tw -ingest）
// 与桌面端共用本 runner——同一代码路径纪律。
//
// 全程离线：只解析 incoming/tw/ 已留证 HTML，绝不抓取——联网留证是 -fetch 的
// 独立职责（绑定用户代理出口）。写路径纪律同 govcn/usimport：新条目一律
// confirm_status=pending（人工闸口）；日期从详情页元数据表照录（民國纪年换算
// 为 ISO，原样字串留 Notes），公布/修正日期不是明示施行日 → EffectiveDateInferred
// 如实标注；层级按来源页「法規類別」原文 fail-closed 映射（见 TWResolveLevel），
// 映射不出 = 不入库转人工，绝不猜；系统讯息/错误页一律失败不入库。
//
// 层级映射依据 2026-11-28 实采样本（sitemap 各字母系列一页一样）：
//   - 「憲法」直标 → TW憲法；
//   - 「<院> ＞ <机关> ＞ <类目>」五院分类路径（行政/立法/司法/考試/監察 起）→ TW法律；
//   - 「廢止法規 ＞ …」废止单元——层级不可从路径保守判定（该单元亦可能收命令类），
//     连同法规命令/行政规则/地方法规等未覆盖形态一律 fail-closed 转人工。
package ingest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// TWParserVersion TW 详情页解析器版本，随 article.parser_version 落库。
// v2：新增 Y 系列「條約協定」页形态解析（law-content law-agree 容器整块正文、
// 簽訂/生效日期 meta 与 fail-closed 层级映射，docs/sources-tw.md §5）；
// 既有法律/憲法形态的解析行为不变。
const TWParserVersion = "tw-moj-v2"

// ErrTWNobody 详情页无可解析条文/正文行（实采实证主体为编制表等表格页与非条文
// 形态）：非入库失败，是 fail-closed 转人工——此类页面尚无自动解析入库规则，
// 站点结构变更时也呈此态，须人工核对（sources-tw.md §7.4）。
var ErrTWNobody = errors.New("详情页未解析到可辨识的条文/正文行")

var (
	twLawNameRe   = regexp.MustCompile(`(?is)<a\s+id="hlLawName"[^>]*>(.*?)</a>`)
	twMetaPairRe  = regexp.MustCompile(`(?is)<th>\s*([^<]*?)\s*：</th>\s*<td[^>]*>(.*?)</td>`)
	twRowRe       = regexp.MustCompile(`(?is)<div class="row">`)
	twColNoRe     = regexp.MustCompile(`(?is)<div class="col-no">(.*?)</div>`)
	twColDataRe   = regexp.MustCompile(`(?is)<div class="col-data">`)
	twLineRe      = regexp.MustCompile(`(?is)<div class="line-[^"]*">(.*?)</div>`)
	twNoRe        = regexp.MustCompile(`^第\s*(\S{1,8}?)\s*條$`)
	twMinguoRe    = regexp.MustCompile(`民國\s*(\d{2,3})\s*年\s*(\d{1,2})\s*月\s*(\d{1,2})\s*日`)
	twYuanPathRe  = regexp.MustCompile(`^(?:中央法規\s*＞\s*)?(?:行政|立法|司法|考試|監察)\s*＞`)
	twTagTrimRe   = regexp.MustCompile(`(?s)<[^>]+>`)
	twSpaceRe     = regexp.MustCompile(`[\p{Z}\s]+`)
	twDocIDRe     = regexp.MustCompile(`^tw_([A-Za-z]\d{7})$`)
	twAgreeOpenRe = regexp.MustCompile(`(?is)<div[^>]*class="[^"]*\blaw-agree\b[^"]*"[^>]*>`)
	twPreBlockRe  = regexp.MustCompile(`(?is)<div[^>]*class="[^"]*\btext-pre\b[^"]*"[^>]*>`)
)

// TWMojParsed TW 详情页解析结果。字段全部照录来源页，缺失即空串——不得编造。
type TWMojParsed struct {
	Name          string            `json:"name"`           // 法規名稱（hlLawName 原文）
	Category      string            `json:"category"`       // 法規類別原文
	Meta          map[string]string `json:"meta"`           // 元数据表 label→原文值
	PublishDate   string            `json:"publish_date"`   // 公布日期 ISO（民國纪年换算；缺失=空）
	AmendDate     string            `json:"amend_date"`     // 修正日期 ISO
	RepealDate    string            `json:"repeal_date"`    // 废止日期 ISO
	EffectDate    string            `json:"effect_date"`    // 條約页生效日期 ISO（页面明示）
	SignDate      string            `json:"sign_date"`      // 條約页簽訂日期 ISO
	TerminateDate string            `json:"terminate_date"` // 條約页終止日期 ISO（已终止條約；页面明示）
	Level         string            `json:"level"`          // fail-closed 映射结果；空=转人工
	Articles      []parse.Article   `json:"articles"`
	Markdown      string            `json:"-"`
}

// twText 去标签 + 实体还原 + 空白压缩为单行文本。
func twText(h string) string {
	s := govcnUnescape(twTagTrimRe.ReplaceAllString(h, " "))
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(twSpaceRe.ReplaceAllString(s, " "))
}

// twMinguoISO 民國元数字串 → ISO（年+1911）；不含阿拉伯数字完整日期返回空串
// （汉数字纪年只见于条文沿革注记，不做解析——宁缺毋猜）。
func twMinguoISO(s string) string {
	m := twMinguoRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	if y < 1 || y > 200 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", y+1911, mo, d)
}

// TWResolveLevel 来源页「法規類別」原文 → TW 层级枚举（fail-closed）。
// 映射不出返回 ok=false——废止单元、法规命令等未证实形态一律转人工，绝不猜。
// 例外形态「條約協定」（Y 系列）不靠法規類別：页无该字段而 meta 有「簽約國」，
// 在 ParseTWMojDetail 内 fail-closed 判定（样本 Y0000039/Y0070428，sources-tw.md §5）。
func TWResolveLevel(category string) (string, bool) {
	c := strings.TrimSpace(category)
	switch {
	case c == "憲法":
		return "TW憲法", true
	case twYuanPathRe.MatchString(c):
		return "TW法律", true
	default:
		return "", false
	}
}

// ParseTWMojDetail 解析详情页留证 HTML。错误页（title「系統訊息」）与缺
// 法規名稱一律报错不入库；条文按 div.row 结构提取，序言行（无條號）并入正文。
func ParseTWMojDetail(html string) (*TWMojParsed, error) {
	low := strings.ToLower(html)
	if i := strings.Index(low, "<title>"); i >= 0 && strings.Contains(low[i:min(i+400, len(low))], "系統訊息") {
		return nil, fmt.Errorf("详情页为站点「系統訊息」错误页（HTTP 200 伪装），不解析入库")
	}
	p := &TWMojParsed{Meta: map[string]string{}}
	m := twLawNameRe.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("详情页缺法規名稱（hlLawName）——非法规详情页或结构已变更")
	}
	p.Name = twText(m[1])
	if p.Name == "" {
		return nil, fmt.Errorf("法規名稱照录为空，不得造名")
	}
	for _, pm := range twMetaPairRe.FindAllStringSubmatch(html, -1) {
		label := strings.TrimSuffix(twText(pm[1]), "：")
		if v := twText(pm[2]); v != "" && p.Meta[label] == "" {
			p.Meta[label] = v
		}
	}
	p.Category = p.Meta["法規類別"]
	p.PublishDate = twMinguoISO(p.Meta["公布日期"])
	p.AmendDate = twMinguoISO(p.Meta["修正日期"])
	p.RepealDate = twMinguoISO(p.Meta["廢止日期"])
	p.EffectDate = twMinguoISO(p.Meta["生效日期"])
	p.SignDate = twMinguoISO(p.Meta["簽訂日期"])
	p.TerminateDate = twMinguoISO(p.Meta["終止日期"])
	p.Level, _ = TWResolveLevel(p.Category)
	if p.Level == "" && p.Category == "" && p.Meta["簽約國"] != "" {
		// Y 系列「條約協定」页形态（实查样本 Y0000039/Y0070428）：meta 无「法規類別」、
		// 有「簽約國」→ TW條約協定。仅在类别缺失时命中；若页面另有法規類別仍按上方映射。
		p.Level = "TW條約協定"
	}

	var preamble, body []string
	rest := html
	for {
		start, end, ok := divSpan(rest, twRowRe)
		if !ok {
			break
		}
		row := rest[start:end]
		rest = rest[end:]
		no := ""
		if nm := twColNoRe.FindStringSubmatch(row); nm != nil {
			if t := twText(nm[1]); t != "" && t != "　" {
				if km := twNoRe.FindStringSubmatch(t); km != nil {
					no = "第" + km[1] + "條"
				} else {
					no = t // 非「第X條」编号形态（如编章标题）照录，交人工辨识
				}
			}
		}
		var lines []string
		if ds, de, dok := divSpan(row, twColDataRe); dok {
			for _, lm := range twLineRe.FindAllStringSubmatch(row[ds:de], -1) {
				if t := twText(lm[1]); t != "" {
					lines = append(lines, t)
				}
			}
		}
		text := strings.Join(lines, "\n")
		if no == "" {
			if text != "" {
				preamble = append(preamble, text)
			}
			continue
		}
		p.Articles = append(p.Articles, parse.Article{No: no, Content: no + "\n" + text})
		body = append(body, no+"\n"+text)
	}
	if len(p.Articles) == 0 && len(preamble) == 0 {
		// 條約協定页正文容器 law-content law-agree（Y 系列实查）：正文为整块 text-pre
		// 预排版文本（沿革+序言+全文），无 line- 行结构；按页内顺序整块进正文。
		// 容器缺失或块为空仍 ErrTWNobody 转人工，不猜。
		if seg, ok := twAgreeSegment(html); ok {
			for _, b := range twPreBlocks(seg) {
				preamble = append(preamble, b)
			}
		}
	}
	if len(p.Articles) == 0 && len(preamble) == 0 {
		return nil, fmt.Errorf("%w——可能为编制表等表格或非条文形态；若站点结构已变更亦呈此态", ErrTWNobody)
	}
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", p.Name)
	for _, label := range []string{"法規類別", "公布日期", "發布日期", "修正日期", "廢止日期", "施行日期", "簽訂日期", "生效日期", "終止日期", "簽約國"} {
		if v := p.Meta[label]; v != "" {
			fmt.Fprintf(&md, "%s：%s\n", label, v)
		}
		md.WriteString("\n")
	}
	for _, t := range preamble {
		fmt.Fprintf(&md, "%s\n\n", t)
	}
	for _, seg := range body {
		fmt.Fprintf(&md, "%s\n\n", seg)
	}
	p.Markdown = md.String()
	return p, nil
}

// twAgreeSegment 條約正文容器 law-content law-agree 整段（不存在返回 false）。
func twAgreeSegment(html string) (string, bool) {
	s, e, ok := divSpan(html, twAgreeOpenRe)
	if !ok {
		return "", false
	}
	return html[s:e], true
}

// twPreBlocks 容器内按文档顺序抽取各 text-pre 块文本。
func twPreBlocks(seg string) []string {
	var out []string
	rest := seg
	for {
		s, e, ok := divSpan(rest, twPreBlockRe)
		if !ok {
			break
		}
		if t := twPreText(rest[s:e]); t != "" {
			out = append(out, t)
		}
		rest = rest[e:]
	}
	return out
}

// twPreText 去标签+实体还原+逐行 trim 去空行；保留块内换行——text-pre 排版以
// 换行为段落分隔，不得像 twText 那样压成单行。
func twPreText(h string) string {
	s := govcnUnescape(twTagTrimRe.ReplaceAllString(h, ""))
	s = strings.ReplaceAll(s, "\u00a0", " ")
	var lines []string
	for _, ln := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if ln = strings.TrimSpace(ln); ln != "" {
			lines = append(lines, ln)
		}
	}
	return strings.Join(lines, "\n")
}

// TWMojIngestOptions 批量入库参数（与 openlaw-tw -ingest flag 同语义）。
type TWMojIngestOptions struct {
	Pcode    string   // 单条模式：pcode / 详情 URL / doc_id；留空 = 批量
	Pcodes   []string // 批量模式预加载清单（CLI 支持 pcode/URL 行清单时用）；非空优先于 Manifest
	Manifest string   // 批量清单文件（sitemap XML；留空 = incoming/tw_sitemap.xml 留证清单）
	Limit    int      // 批量最多处理条数（0 = 全部）
	DryRun   bool     // 只解析不入库
}

// TWMojIngestItem 单条结果（逐条如实列出，不静默丢弃）。
type TWMojIngestItem struct {
	Pcode    string `json:"pcode"`
	DocID    string `json:"doc_id"`
	Status   string `json:"status"` // ok/ok_inferred/dry_run/skip_dup_db/skip_no_evidence/skip_no_date/skip_no_meta/failed
	Reason   string `json:"reason,omitempty"`
	Level    string `json:"level,omitempty"`
	Articles int    `json:"articles,omitempty"`
}

// TWMojIngestReport 批量入库报告。Counts 按 Status 归类；离线批次无 partial
// 概念——失败逐条如实列出。Manifest 如实声明层级裁决依据来源。
type TWMojIngestReport struct {
	Total    int               `json:"total"`
	Counts   map[string]int    `json:"counts"`
	Manifest string            `json:"manifest"`
	Items    []TWMojIngestItem `json:"items"`
}

func (r *TWMojIngestReport) add(it TWMojIngestItem) {
	r.Items = append(r.Items, it)
	r.Total++
	if r.Counts == nil {
		r.Counts = map[string]int{}
	}
	r.Counts[it.Status]++
}

// twIngestPcode 接受 pcode / 详情 URL / doc_id 三种形态。
func twIngestPcode(s string) string {
	if m := twDocIDRe.FindStringSubmatch(strings.TrimSpace(s)); m != nil {
		return strings.ToUpper(m[1])
	}
	return TWNormPcode(s)
}

// RunTWMojIngest 解析留证并入库。绝不联网（留证缺失 skip_no_evidence 转 -fetch）。
// 幂等：doc_id 已在库 = skip_dup_db。任何条目失败都不影响其余条目（逐条如实）。
func RunTWMojIngest(dataDir string, db *store.DB, o TWMojIngestOptions) (*TWMojIngestReport, error) {
	var pcodes []string
	if strings.TrimSpace(o.Pcode) != "" {
		p := twIngestPcode(o.Pcode)
		if p == "" {
			return nil, fmt.Errorf("条目形态不符（pcode / 详情 URL / tw_<pcode>）: %q", o.Pcode)
		}
		pcodes = []string{p}
	} else if len(o.Pcodes) > 0 {
		for _, s := range o.Pcodes {
			p := twIngestPcode(s)
			if p == "" {
				return nil, fmt.Errorf("清单条目形态不符（pcode / 详情 URL / tw_<pcode>）: %q", s)
			}
			pcodes = append(pcodes, p)
		}
	} else {
		manifest := o.Manifest
		if manifest == "" {
			manifest = filepath.Join(dataDir, "incoming", "tw_sitemap.xml")
		}
		raw, err := os.ReadFile(manifest)
		if err != nil {
			return nil, fmt.Errorf("读取清单失败: %w", err)
		}
		pcodes = TWPcodesFromSitemap(raw)
		if len(pcodes) == 0 {
			return nil, fmt.Errorf("清单 pcode 命中为零: %s", manifest)
		}
	}
	if o.Limit > 0 && len(pcodes) > o.Limit {
		pcodes = pcodes[:o.Limit]
	}
	// 层级 manifest（来源站官方批量 dump 自署 LawLevel，§7.6）：在档即层级唯一
	// 裁决来源；不在档退回面包屑规则并在每条 Notes 如实标注「manifest 缺失」。
	man, err := LoadTWLevelManifest(twAPIDir(dataDir))
	switch {
	case errors.Is(err, os.ErrNotExist):
		man = nil
	case err != nil:
		return nil, err
	}
	im := &Importer{DataDir: dataDir, DB: db}
	rep := &TWMojIngestReport{}
	if man != nil {
		rep.Manifest = "批量 dump UpdateDate " + man.UpdateDate + "，条目 " + strconv.Itoa(man.Size()) + " 件"
	} else {
		rep.Manifest = "层级 manifest 缺失（-fetchapi 可得），层级按面包屑规则保守映射"
	}
	for _, p := range pcodes {
		docID := twDocID(p)
		it := TWMojIngestItem{Pcode: p, DocID: docID}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id = ?`, docID).Scan(&n); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			rep.add(it)
			continue
		}
		if n > 0 {
			it.Status, it.Reason = "skip_dup_db", docID
			rep.add(it)
			continue
		}
		htmlPath := filepath.Join(dataDir, "incoming", "tw", docID+".html")
		raw, err := os.ReadFile(htmlPath)
		if err != nil {
			it.Status, it.Reason = "skip_no_evidence", "留证缺失，先 -fetch（本命令不联网）"
			rep.add(it)
			continue
		}
		parsed, err := ParseTWMojDetail(string(raw))
		if err != nil {
			if errors.Is(err, ErrTWNobody) {
				it.Status, it.Reason = "skip_no_body", err.Error()+"，转人工"
			} else {
				it.Status, it.Reason = "failed", err.Error()
			}
			rep.add(it)
			continue
		}
		it.Articles = len(parsed.Articles)
		// 已终止條約形态（2026-11-29 用户拍板纳入，订正 §7.5 原 fail-closed 口径）：
		// 站内 Y 系列清单系单元导航树枚举所得，pcode 归属即官方口径；层级未映射
		// 而页自署「簽訂日期」（條約页特征字段；11,818 件非 Y 留证实证 meta 均无）
		// → TW條約協定。无簽訂日期的 Y 页仍按下方 fail-closed 转人工，不凭 Y 前缀臆断。
		if parsed.Level == "" && strings.HasPrefix(p, "Y") && parsed.Meta["簽訂日期"] != "" {
			parsed.Level = "TW條約協定"
		}
		// 层级裁决优先级（§7.6）：批量 dump manifest（非 Y）> Y guard / 面包屑文本。
		// manifest 在档而 pcode 不在清单/LawLevel 未映射，一律 fail-closed 转人工；
		// 面包屑文本规则不再参与有 manifest 时的裁决（实查证实法、令面包屑同形）。
		manEntry := TWLevelEntry{}
		levelNote := "层级来源：面包屑文本规则（manifest 缺失）"
		if strings.HasPrefix(p, "Y") {
			levelNote = "层级来源：條約形态字段/签约日 guard"
		}
		if man != nil && !strings.HasPrefix(p, "Y") {
			e, ok := man.Get(p)
			switch {
			case !ok:
				it.Status = "skip_no_meta"
				it.Reason = fmt.Sprintf("层级 manifest（批量 dump UpdateDate %s）不含该 pcode，面包屑 %q 不足以判级，转人工（§7.6）", man.UpdateDate, parsed.Category)
				rep.add(it)
				continue
			case e.Level == "":
				it.Status = "skip_no_meta"
				it.Reason = fmt.Sprintf("批量 dump LawLevel 原文 %q 不在既定层级枚举映射，转人工（§7.6）", e.SourceLevel)
				rep.add(it)
				continue
			default:
				parsed.Level = e.Level
				manEntry = e
				levelNote = fmt.Sprintf("层级来源：批量 dump LawLevel原文「%s」（UpdateDate %s）", e.SourceLevel, man.UpdateDate)
			}
		}
		if parsed.Level == "" {
			it.Status = "skip_no_meta"
			it.Reason = fmt.Sprintf("法規類別 %q 无法保守映射层级，转人工（sources-tw.md §5）", parsed.Category)
			rep.add(it)
			continue
		}
		it.Level = parsed.Level
		// 生效日：修正日期 > 公布日期（均为公布/修正日而非明示施行日，Inferred 如实）；
		// 條約協定页取明示「生效日期」（不推断），缺失才退簽訂日期（推断标注）；
		// 皆缺 → skip_no_date 转人工，绝不猜。公布日期独立照录（缺失=未知，不回填）。
		var eff string
		inferred := true
		expire := ""
		sameDayRepeal := false
		if parsed.Level == "TW條約協定" {
			if eff = parsed.EffectDate; eff != "" {
				inferred = false
			} else {
				eff = parsed.SignDate
			}
			// 終止日期是条约自身时效终期（不同于法规废止标注）：明示且可解析则
			// 照录 expire_date；有字段而不可解析 → fail-closed，不猜失效日。
			if parsed.Meta["終止日期"] != "" {
				if parsed.TerminateDate == "" {
					it.Status = "skip_no_meta"
					it.Reason = fmt.Sprintf("終止日期 %q 不可保守解析日期，转人工", parsed.Meta["終止日期"])
					rep.add(it)
					continue
				}
				expire = parsed.TerminateDate
			}
		} else if eff = parsed.AmendDate; eff == "" {
			eff = parsed.PublishDate
		}
		// manifest 日期退路（§7.6）：页面无可解析公布/修正日而批量 dump 自署
		// 發布/修正日在档 → 取其作生效日并推断标注；两边皆缺仍 skip_no_date。
		manifestDate := false
		if eff == "" && manEntry.ModDate != "" && !strings.HasPrefix(p, "Y") {
			eff, manifestDate = manEntry.ModDate, true
		}
		if eff == "" {
			it.Status, it.Reason = "skip_no_date", "详情页元数据无可解析日期，转人工"
			rep.add(it)
			continue
		}
		// 时效左闭右开区间要求 expire 严格晚于生效日：同日终止或终止早于生效
		// （实证 5 页：签订=终止同日 3 页、终止早于签订 2 页）属页面日期矛盾/零
		// 区间形态，机器不裁决——不得臆造次日失效日，fail-closed 转人工核对。
		if parsed.Level == "TW條約協定" && expire != "" && expire <= eff {
			it.Status = "skip_no_meta"
			it.Reason = fmt.Sprintf("页面「終止日期」%s 比生效日 %s 为同日或更早，时效区间矛盾，转人工核对", parsed.Meta["終止日期"], eff)
			rep.add(it)
			continue
		}
		if parsed.Meta["廢止日期"] != "" || parsed.RepealDate != "" {
			if parsed.RepealDate == "" {
				it.Status = "skip_no_meta"
				it.Reason = fmt.Sprintf("页面「廢止日期」%q 不可保守解析日期，转人工", parsed.Meta["廢止日期"])
				rep.add(it)
				continue
			}
			if man != nil && !strings.HasPrefix(p, "Y") {
				// 废止侧入库（与已拍板的已终止條約纳入同类同口径，来源自署层级+废止日）：
				// 失效日照录页面明示「廢止日期」（民国换算）；废止日早于生效日属页面
				// 日期矛盾仍 fail-closed 转人工；Y 系列与 manifest 缺失维持原 fail-closed。
				// 废止与生效同日（实采 3,410 件最大人工队列）：2026-12-02 拍板「废止
				// 时间落到条上」——零区间 [X,X) 如实入库（任何日从未生效，效力状态
				// UNKNOWN 待人工），不再 fail-closed 留队；废止日期同时照录于条文
				// 元数据（解析器 md）。
				expire = parsed.RepealDate
				if expire < eff {
					it.Status = "skip_no_meta"
					it.Reason = fmt.Sprintf("页面「廢止日期」%s 早于生效日 %s，时效区间矛盾，转人工核对", expire, eff)
					rep.add(it)
					continue
				}
				sameDayRepeal = expire == eff
			} else {
				it.Status = "skip_no_meta"
				it.Reason = fmt.Sprintf("页面含廢止日期 %s（%s），manifest 缺失时废止标注形态按人工核对处理", parsed.RepealDate, parsed.Meta["廢止日期"])
				rep.add(it)
				continue
			}
		}
		if o.DryRun {
			it.Status, it.Reason = "dry_run", "pub="+parsed.PublishDate+" eff="+eff+" name="+parsed.Name
			rep.add(it)
			continue
		}
		dateNote := "公布/修正日期非明示施行日，生效日按推断标注"
		if manifestDate {
			dateNote = "页面无可解析日期，生效日取批量 dump 自署發布/修正日推断标注"
		}
		if parsed.Level == "TW條約協定" {
			if inferred {
				dateNote = "页面无生效日期，生效日按簽訂日期推断标注"
			} else {
				dateNote = "生效日取页面明示「生效日期」，非推断"
			}
			if expire != "" {
				dateNote += "；失效日取页面明示「終止日期」（條約终止）"
			}
		} else if expire != "" {
			dateNote += "；失效日取页面明示「廢止日期」（法規废止照录）"
			if sameDayRepeal {
				dateNote += "；公布与废止同日，本版区间零长度（任何日从未生效），效力状态如实 UNKNOWN 待人工"
			}
		}
		if _, err := im.Import(Request{
			DocID: docID, LawID: docID, LawName: parsed.Name,
			EffectLevel: parsed.Level,
			VersionNo:   eff, EffectiveDate: eff, EffectiveDateInferred: inferred,
			ExpireDate:    expire,
			PublishDate:   parsed.PublishDate,
			SourceURL:     TWMojBase + twDetailPath + "?pcode=" + p,
			SourceType:    "law.moj.gov.tw 全國法規資料庫（详情留证解析入库）",
			ConfirmStatus: "pending", Lang: "zho",
			// 条文为空而正文非空（实采实证为「令」类一页式文书与條約協定页）：无条件全文即一节
			// （防引文中的「第X条」被误切），单条 article_no=全文，绝不伪装成条文。
			WholeTextForce: len(parsed.Articles) == 0,
			Notes: fmt.Sprintf("tw-moj 留证入库：pcode %s；%s；法規類別原文「%s」；民國原样：%s；解析器 %s；%s",
				p, levelNote, parsed.Category, metaRaw(parsed.Meta), TWParserVersion, dateNote),
			PDFPath:       htmlPath,
			MDContent:     parsed.Markdown,
			Articles:      parsed.Articles,
			ParserVersion: TWParserVersion,
		}); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			rep.add(it)
			continue
		}
		it.Status = "ok"
		if inferred {
			it.Status = "ok_inferred"
		}
		rep.add(it)
	}
	return rep, nil
}

// metaRaw 民国原样日期摘录（Notes 用，按标签顺序）。
func metaRaw(meta map[string]string) string {
	var parts []string
	for _, label := range []string{"公布日期", "發布日期", "修正日期", "廢止日期", "簽訂日期", "生效日期", "終止日期"} {
		if v := meta[label]; v != "" {
			parts = append(parts, label+"「"+v+"」")
		}
	}
	if len(parts) == 0 {
		return "无日期字段"
	}
	return strings.Join(parts, " ")
}
