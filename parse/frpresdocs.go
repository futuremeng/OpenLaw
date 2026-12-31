// frpresdocs.go Federal Register 总统文书标识行解析（2026-12-31 item 584
// 归档执行，拍板方案①）。EO 通道之外的总统文书（军令/通告/总统决定/无编号
// 文书）标识行同为 <EXECORDR> 自署，只是编号空间独立（Proc 8485 与 EO 8485
// 非同一文书）——docs/sources-us.md §7.3 方案②乙：独立通道 + 档级「总统
// 文书」，引证以「文书类型 + 编号」区分。
//
// 分类判据全部来自标识行原文照录（实核 27 份权威清单
// reports/eo-unparsed-27-audit-20261231.json）：
//   - 军令：Military Order of <签署日>（无编号，自署即名）
//   - 通告：Proclamation <编号>[ of <签署日>]（9198/9215/9216/9527 四份无签署日）
//   - 总统决定：Presidential Determination No. <编号>[ of <签署日>]
//   - 无编号文书：Order/Notice/Decision of <日期>（2 封缜 + 3 CFIUS + 2 指定
//   - 1 通知 + 1 决定，方案④甲：公布日 + 序位定位，不造文号）
//
// 日期尾一律锚定在编号/「of」之后——尾文内的日期（如 13523 的休业日）不误读。
package parse

import (
	"encoding/xml"
	"regexp"
)

// ParserVersionFRPresDocs 总统文书（非 EO）标识行解析器版本（item 584 通道
// us-govinfo-fr-presdocs 的结构化解析器；例外条款③按登记册命中）。
const ParserVersionFRPresDocs = ParserVersion + "+fr-us-presdocs"

// 文书类型（法言法语，来源自署照录；进 law.doc_form 词表与 notes 打标）。
const (
	PresDocKindMilitaryOrder = "军令"
	PresDocKindProclamation  = "通告"
	PresDocKindPresDet       = "总统决定"
	PresDocKindUnnumbered    = "无编号文书"
)

// FRPresDocIdent 标识行分类结果（字段照录，不加工）。
type FRPresDocIdent struct {
	Kind         string // PresDocKind* 之一
	Number       string // 编号（通告 8485 / 总统决定 2010-11）；军令与无编号文书为空
	Subtype      string // 无编号文书的自署首词照录（Order/Notice/Decision）
	SignDate     string // 签署日 ISO（标识行内可解析时；空 = 解不出，不猜）
	SignDateText string // 签署日原文照录
	IdentText    string // 标识行原文照录
}

var (
	frPresMilOrdRe = regexp.MustCompile(`(?i)^Military\s+Order\s+of\s+`)
	frPresProclRe  = regexp.MustCompile(`(?i)^Proclamation\s+(\d+)(?:\s+of\s+)?`)
	frPresPdetRe   = regexp.MustCompile(`(?i)^Presidential\s+Determination\s+No\.\s*([0-9]+(?:-[0-9]+)+)(?:\s+of\s+)?`)
	frPresUnnumRe  = regexp.MustCompile(`(?i)^(Order|Notice|Decision)\s+of\s+`)
)

// ClassifyFRPresIdent 对标识行原文分类（不含 EO 通道——Executive Order 归
// parseExecord 的放宽解析）。解不出类型返回 ok=false，调用方挂账转人工，
// 绝不猜类。
func ClassifyFRPresIdent(identText string) (*FRPresDocIdent, bool) {
	id := &FRPresDocIdent{IdentText: identText}
	switch {
	case frPresMilOrdRe.MatchString(identText):
		id.Kind = PresDocKindMilitaryOrder
		if d := frIdentDateTailRe.FindStringSubmatch(identText[len(frPresMilOrdRe.FindString(identText)):]); d != nil {
			id.SignDateText = d[1] + " " + d[2] + ", " + d[3]
			id.SignDate = frMonthDayISO(d[1], d[2], d[3])
		}
	case frPresProclRe.MatchString(identText):
		m := frPresProclRe.FindStringSubmatch(identText)
		id.Kind = PresDocKindProclamation
		id.Number = m[1]
		if d := frIdentDateTailRe.FindStringSubmatch(identText[len(m[0]):]); d != nil {
			id.SignDateText = d[1] + " " + d[2] + ", " + d[3]
			id.SignDate = frMonthDayISO(d[1], d[2], d[3])
		}
	case frPresPdetRe.MatchString(identText):
		m := frPresPdetRe.FindStringSubmatch(identText)
		id.Kind = PresDocKindPresDet
		id.Number = m[1]
		if d := frIdentDateTailRe.FindStringSubmatch(identText[len(m[0]):]); d != nil {
			id.SignDateText = d[1] + " " + d[2] + ", " + d[3]
			id.SignDate = frMonthDayISO(d[1], d[2], d[3])
		}
	case frPresUnnumRe.MatchString(identText):
		m := frPresUnnumRe.FindStringSubmatch(identText)
		id.Kind = PresDocKindUnnumbered
		id.Subtype = m[1]
		if d := frIdentDateTailRe.FindStringSubmatch(identText[len(m[0]):]); d != nil {
			id.SignDateText = d[1] + " " + d[2] + ", " + d[3]
			id.SignDate = frMonthDayISO(d[1], d[2], d[3])
		}
	default:
		return nil, false
	}
	return id, true
}

var frSliceExecordrRe = regexp.MustCompile(`(?is)<EXECORDR>\s*(.*?)\s*</EXECORDR>`)

// FREOIdentNumber 标识行是否真 EO 自署（Executive Order + 编号，含放宽形态），
// 是则返回编号照录，否则空串。归档 runner 的 EO 通道分层判据（与
// parseExecord 放宽解析同一套锚定，不另立判据）。
func FREOIdentNumber(identText string) string {
	if m := frExecordrNumRe.FindStringSubmatch(identText); m != nil {
		return m[1]
	}
	return ""
}

// MonthDayISO 英文月份日年 → ISO（导出包装：ingest 侧更正件引文刊期日等
// 用同一份月份名单与不猜纪律）。解不出返回空串。
func MonthDayISO(mon, day, year string) string { return frMonthDayISO(mon, day, year) }

// ExecordrIdentText 从 EXECORD 原文字节切片抽标识行原文（首个 EXECORDR，
// 空白归一照录；缺失返回空串）。归档 runner 用：非 EO 总统文书不在
// ExtractFRResDocs 的成令集合内，标识行直接从原文切片取，与解析器同源。
func ExecordrIdentText(slice []byte) string {
	if m := frSliceExecordrRe.FindSubmatch(slice); m != nil {
		return collapseSpace(string(m[1]))
	}
	return ""
}

// FRPresDocRaw 从 EXECORD 原文字节切片抽总统文书通用结构：标识行 + 首个
// 标题 + 正文块（收集纪律与 parseExecord 共用 collectExecordBlocks，两条
// 抽取路径不漂移）。切片结构异常（XML 解不开 / 无 EXECORDR）返回 ok=false。
func FRPresDocRaw(slice []byte) (ident, title string, blocks []FRBlock, ok bool) {
	root := &uslmNode{}
	if err := xml.Unmarshal(slice, root); err != nil || root.name() != "EXECORD" {
		return "", "", nil, false
	}
	ident = ExecordrIdentText(slice)
	if ident == "" {
		return "", "", nil, false
	}
	title, blocks = collectExecordBlocks(root)
	return ident, title, blocks, true
}
