// Federal Register 总统文书解析（govinfo bulkdata FR，FEDREG 形态——实例根元素
// <FEDREG>，日报一期一文件；与 COMPS/ECFR 的 USLM 形态各异，各走各的解析器）。
// 实核（2026-12-28，FR-2025-01-24 期样例）：行政命令位于
// <PRESDOCS><PRESDOCU><EXECORD>，标识行 <EXECORDR>Executive Order 14145 of
// January 19, 2025</EXECORDR>（编号与签署日照录原文可解析），标题为首个
// <HD SOURCE="HED">，正文为 FP/P 块（Section 结构以 <E> 内联标记，跨 26 年
// 格式漂移未实核——本轮不做节级拆分，全文即一节，见 sources-us.md 挂账）。
// 解析器版本化：article.parser_version = openlaw-parse/0.1.0+fr-us。
package parse

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ParserVersionFR Federal Register 总统文书解析器版本。
const ParserVersionFR = ParserVersion + "+fr-us"

// FRBlock 日报正文按文档顺序的内容块（顺序即原文顺序）。
type FRBlock struct {
	Kind string // heading | text
	Text string
}

// FRExecutiveOrder 一份行政命令的解析结果（字段原文照录，不加工）。
type FRExecutiveOrder struct {
	RawIndex     int       // 在日报内第几个 EXECORD（0 起，文档顺序；切片配对用）
	Number       string    // EXECORDR 原文中的编号（如 14145）
	SignDate     string    // 签署日 ISO（EXECORDR "of January 19, 2025" 解析；空 = 解不出）
	SignDateText string    // 签署日原文照录（如 January 19, 2025）
	IdentText    string    // EXECORDR 行原文照录（如 Executive Order 14145 of …）
	Title        string    // 首个 <HD SOURCE="HED"> 标题原文
	Blocks       []FRBlock // 正文块（不含 EXECORDR 标识行本身）
}

// FRBody 抽取为单条全文的正文文本（块按原文顺序拼接）。
func (e *FRExecutiveOrder) Body() string {
	var parts []string
	for _, b := range e.Blocks {
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, "\n\n")
}

// FRPresDocSet 一期日报的总统文书抽取结果（卷期与刊期日期照录）。
type FRPresDocSet struct {
	Volume        string // <VOL> 原文
	IssueNo       string // <NO> 原文
	IssueDate     string // <DATE> 解析出的 ISO（刊期日；解不出为空）
	IssueDateText string
	EOs           []FRExecutiveOrder
}

var (
	frExecordrRe     = regexp.MustCompile(`(?i)^Executive\s+Order\s+(\d+)\s+of\s+([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)
	frIssueDateRe    = regexp.MustCompile(`([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)
	frExecordOpenRe  = regexp.MustCompile(`<EXECORD>`)
	frExecordCloseRe = regexp.MustCompile(`</EXECORD\s*>`)
)

// ExecutiveOrderSlices 按原文字节切出每个 EXECORD 的原文片段（含起止标签，
// 归档 xml/ 层用，哈希可回溯日报原字节）。零嵌套已实核（FR-2025-01-24 期），
// 仍 fail-closed：数量不等或交叠即报错，绝不静默错切（同 ECFRPartSlices 纪律）。
// 与 ExtractFRResDocs 的 RawIndex 一一对应（同为文档顺序遍历；解不出的
// EXECORD 也占位，绝不错位）。
func ExecutiveOrderSlices(data []byte) ([][]byte, error) {
	opens := frExecordOpenRe.FindAllIndex(data, -1)
	closes := frExecordCloseRe.FindAllIndex(data, -1)
	if len(opens) != len(closes) {
		return nil, fmt.Errorf("FR 日报 EXECORD 起止标签数量不等（%d/%d），包结构异常", len(opens), len(closes))
	}
	var out [][]byte
	prevEnd := -1
	for i, o := range opens {
		c := closes[i]
		if c[0] < o[1] {
			return nil, fmt.Errorf("第 %d 个 EXECORD 起止交叠，包结构异常", i+1)
		}
		if o[0] < prevEnd {
			return nil, fmt.Errorf("第 %d 个 EXECORD 与前一个嵌套/交叠，零嵌套假设已失效", i+1)
		}
		out = append(out, data[o[0]:c[1]])
		prevEnd = c[1]
	}
	return out, nil
}

// ExtractFRResDocs 解析一期日报，抽取其中的行政命令。零行政命令是常态
// （多数日子无总统文书），不算失败；根元素不是 FEDREG 才是结构性失败。
func ExtractFRResDocs(data []byte) (*FRPresDocSet, error) {
	root := &uslmNode{}
	if err := xml.Unmarshal(data, root); err != nil {
		return nil, fmt.Errorf("FR 日报 XML 解析失败: %w", err)
	}
	if root.name() != "FEDREG" {
		return nil, fmt.Errorf("FR 日报根元素不是 FEDREG（得 %s），格式可能已变更", root.name())
	}
	set := &FRPresDocSet{}
	for _, c := range root.Children {
		switch c.name() {
		case "VOL":
			set.Volume = strings.TrimSpace(c.Text)
		case "NO":
			set.IssueNo = strings.TrimSpace(c.Text)
		case "DATE":
			set.IssueDateText = collapseSpace(c.Text)
			if m := frIssueDateRe.FindStringSubmatch(set.IssueDateText); m != nil {
				if d := frMonthDayISO(m[1], m[2], m[3]); d != "" {
					set.IssueDate = d
				}
			}
		}
	}
	var walk func(n *uslmNode)
	execordSeq := 0
	walk = func(n *uslmNode) {
		if n.name() == "EXECORD" {
			idx := execordSeq
			execordSeq++
			if eo, ok := parseExecord(n); ok {
				eo.RawIndex = idx
				set.EOs = append(set.EOs, *eo)
			}
			return // EXECORD 不再下钻（内嵌无嵌套 EXECORD，实核）
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return set, nil
}

// parseExecord 从一个 EXECORD 节点抽行政命令。EXECORDR 缺失或编号解不出 →
// 不成令（返回 ok=false，调用方经 PRESDOCS 计数核对后如实上报，不造名）。
func parseExecord(n *uslmNode) (*FRExecutiveOrder, bool) {
	eo := &FRExecutiveOrder{}
	for _, c := range n.Children {
		if c.name() == "EXECORDR" {
			eo.IdentText = collapseSpace(joinText(c))
		}
	}
	if eo.IdentText == "" {
		return nil, false
	}
	m := frExecordrRe.FindStringSubmatch(eo.IdentText)
	if m == nil {
		return nil, false
	}
	eo.Number = m[1]
	eo.SignDateText = m[2] + " " + m[3] + ", " + m[4]
	eo.SignDate = frMonthDayISO(m[2], m[3], m[4])
	var blocks []FRBlock
	for _, c := range n.Children {
		un := upperName(c)
		if un == "EXECORDR" {
			continue
		}
		switch un {
		case "HD":
			t := collapseSpace(joinText(c))
			if t == "" {
				continue
			}
			if eo.Title == "" {
				eo.Title = t
			}
			blocks = append(blocks, FRBlock{Kind: "heading", Text: t})
		case "P", "FP", "PSPACE", "EP", "GPOTABLE", "SIG":
			if t := collapseSpace(joinText(c)); t != "" {
				blocks = append(blocks, FRBlock{Kind: "text", Text: t})
			}
		default:
			// 容器类（如 <PRES>）：下钻收集其散文块，标题块规则同上。
			var rec func(x *uslmNode)
			rec = func(x *uslmNode) {
				for _, gc := range x.Children {
					gun := upperName(gc)
					switch gun {
					case "HD":
						if t := collapseSpace(joinText(gc)); t != "" {
							if eo.Title == "" {
								eo.Title = t
							}
							blocks = append(blocks, FRBlock{Kind: "heading", Text: t})
						}
					case "P", "FP", "PSPACE", "EP":
						if t := collapseSpace(joinText(gc)); t != "" {
							blocks = append(blocks, FRBlock{Kind: "text", Text: t})
						}
					default:
						rec(gc)
					}
				}
			}
			rec(c)
		}
	}
	eo.Blocks = blocks
	return eo, true
}

// frMonthDayISO 英文月份日年 → ISO（月份名单与 ExtractFRDates 同一份；
// 解不出返回空串，调用方按 no_date 处置——不猜）。
// frMonthFullName 月份全称 → 缩写（EXECORDR 实核用全称如 "January 19, 2025"，
// 而 ExtractFRDates 的 FR 引用用缩写；两处各取所需，名单外一律解不出不猜）。
var frMonthFullName = map[string]string{
	"January": "Jan", "February": "Feb", "March": "Mar", "April": "Apr",
	"May": "May", "June": "June", "July": "July", "August": "Aug",
	"September": "Sept", "October": "Oct", "November": "Nov", "December": "Dec",
}

// frMonthDayISO 英文月份日年 → ISO（缩写直查；全称经 frMonthFullName 归一；
// 名单外一律解不出，调用方按 no_date 处置——不猜）。
func frMonthDayISO(mon, day, year string) string {
	if full, ok := frMonthFullName[mon]; ok {
		mon = full
	}
	mo, ok := frMonthsMap[mon]
	if !ok {
		return ""
	}
	d, _ := strconv.Atoi(day)
	y, _ := strconv.Atoi(year)
	if d < 1 || d > 31 || y < 1789 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
}
