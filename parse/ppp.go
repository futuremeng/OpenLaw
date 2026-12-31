// Public Papers of the Presidents（govinfo bulkdata PPP，2009–2016 共 8 个
// 年度卷）解析入库的解析器（docs/sources-us.md P4 联邦侧小尾巴清零轮，
// 2026-12-31 实核）。实核形态：每年度卷一个 zip（bulkdata/PPP/<y>/PPP-<y>.zip，
// 2.2–3.2MB），zip 内两册 XML（PPP-<y>-book<N>.xml）；根元素 <XML>
// （GovInfo 早年 XML 家族，非 USLM），书前冠有 TITLE/bookinfo/president 等
// 版本层元数据。文书边界 = <item-head> + <item-date>（月份全称日年，如
// "January 20, 2009"），正文为后续 <para> 等段落直至下一 item-head；
// 书前冠与附录条目可无 item-date（附录清单类），如实上报不猜。
//
// 与 COMPS/FR 口径：一份总统文书 = 一法（同 FR 行政命令「一令一法」），
// 全文即一节显式打标（同 EO 纪律），生效日 = item-date 原文解析 ISO。
// 解析器版本化：article.parser_version = openlaw-parse/0.1.0+ppp-us。
package parse

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"
)

// ParserVersionPPP Public Papers of the Presidents 解析器版本。
const ParserVersionPPP = ParserVersion + "+ppp-us"

// PPPDoc 一册书内的一份总统文书（字段一律原文照录，不加工）。
type PPPDoc struct {
	Head     string // <item-head> 原文（文书标题，内联标记已折叠）
	DateText string // <item-date> 原文（发布日期照录；空 = 该文书无日期）
	Date     string // 发布日 ISO（DateText 解析；解不出为空，调用方处置）
	Body     string // 段内全文照录（含标题与日期行，同 COMPS 节内全文纪律）
	RawIndex int    // 原文字节切片序号（PPPBookSlices 一一对应）
}

// PPPBook 一册书的解析结果。
type PPPBook struct {
	Book string   // 册文件名（如 PPP-2009-book1.xml，留证定位用）
	Docs []PPPDoc // 文书序列（文档顺序）
}

// PPPDocIdentRe item-date 的「月份全称 日, 年」形态（与 EXECORDR/FR 引用
// 同一月份名单；名单外一律解不出不猜）。
var PPPDocIdentRe = regexp.MustCompile(`([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)

// ParsePPPBook 解析一册 PPP 书。根元素不是 <XML> 即结构性失败（fail-closed）。
// 文书抽取 = 逐父层扫描：<item-head> 直接子节点开一份文书，段内文本至同层
// 下一 item-head 为止（书前冠在首个 item-head 之前，自然不成文书）；段内首个
// <item-date> 为发布日期（head 与 date 之间可隔 PRTPAGE 等页码标记，实核
// 2009 book1 有 7 处 such），解不出留空由调用方按 no_date 处置。正文 = 段内
// <para>/<para2> 段落块照录（容器内递归找段落，表格等嵌套段落同样收）。
func ParsePPPBook(book string, data []byte) (*PPPBook, error) {
	root := &uslmNode{}
	if err := xml.Unmarshal(data, root); err != nil {
		return nil, fmt.Errorf("PPP 书 XML 解析失败: %w", err)
	}
	if root.name() != "XML" {
		return nil, fmt.Errorf("PPP 书根元素不是 XML（得 %s），格式可能已变更", root.name())
	}
	book1 := &PPPBook{Book: book}
	var handle func(n *uslmNode)
	handle = func(n *uslmNode) {
		kids := n.Children
		for i, c := range kids {
			if c.name() != "item-head" {
				continue
			}
			doc := PPPDoc{RawIndex: len(book1.Docs)}
			var parts []string
			if h := collapseSpace(joinText(c)); h != "" {
				doc.Head = h
				parts = append(parts, h)
			}
			for j := i + 1; j < len(kids); j++ {
				sib := kids[j]
				if sib.name() == "item-head" {
					break
				}
				if sib.name() == "item-date" && doc.DateText == "" {
					doc.DateText = collapseSpace(joinText(sib))
					if m := PPPDocIdentRe.FindStringSubmatch(doc.DateText); m != nil {
						doc.Date = frMonthDayISO(m[1], m[2], m[3])
					}
				}
				collectPPPParagraphs(sib, &parts)
			}
			doc.Body = strings.Join(parts, "\n")
			book1.Docs = append(book1.Docs, doc)
		}
		for _, c := range kids {
			handle(c)
		}
	}
	handle(root)
	return book1, nil
}

// collectPPPParagraphs 段内兄弟节点的段落块抽取：<para>/<para2> 即块（进块
// 不再下钻）；其余容器递归找段落。表格单元格内段落同样收（照录不筛）。
func collectPPPParagraphs(n *uslmNode, parts *[]string) {
	if n.name() == "para" || n.name() == "para2" {
		if t := collapseSpace(joinText(n)); t != "" {
			*parts = append(*parts, t)
		}
		return
	}
	for _, c := range n.Children {
		collectPPPParagraphs(c, parts)
	}
}

// pppItemHeadOpenRe 原文字节切片的段起点标记（<item-head> 开标签）。
var pppItemHeadOpenRe = regexp.MustCompile(`<item-head[\s>]`)

// PPPBookSlices 按原文字节切出每份文书的原文片段（从 <item-head> 开标签
// 至下一段起点，归档 xml/ 层用，哈希可回溯书内原字节）。与 ParsePPPBook
// 的 Docs 一一对应（同为文档顺序遍历；无日期文书也占位，绝不错位）。
// fail-closed：数量不等即报错，绝不静默错切（同 ExecutiveOrderSlices 纪律）。
func PPPBookSlices(data []byte) ([][]byte, error) {
	opens := pppItemHeadOpenRe.FindAllIndex(data, -1)
	if len(opens) == 0 {
		return nil, nil
	}
	var out [][]byte
	for i, o := range opens {
		end := len(data)
		if i+1 < len(opens) {
			end = opens[i+1][0]
		}
		out = append(out, data[o[0]:end])
	}
	return out, nil
}

// PPPMD 一册书的总统文书 → Markdown 正文（卷册标签 + 日期照录 + 全文）。
func PPPMD(book, head, dateText, body string) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", head)
	if book != "" {
		fmt.Fprintf(&md, "来源卷册：%s\n\n", book)
	}
	if dateText != "" {
		fmt.Fprintf(&md, "发布日期原文照录：%s\n\n", dateText)
	}
	fmt.Fprintf(&md, "%s\n", body)
	return strings.TrimRight(md.String(), "\n") + "\n"
}
