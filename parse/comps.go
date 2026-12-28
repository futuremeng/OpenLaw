// Statute Compilations（govinfo bulkdata COMPS，beta）解析入库的解析器
// （docs/sources-us.md 2026-12-28 整合轮）。实核格式：根元素
// <statuteCompilation>（小写 USLM 家族，与 parse/uslm.go 的 div 形态、
// parse/ecfr.go 的 DIVn 大写形态是三种实核格式，各走各的解析器）——
// 每包一部公法（Public Law）的编纂文本：
//
//	<meta>：dc:title / citableAs / docNumber / congress / approvedDate /
//	  currentThroughPublicLaw / processedDate / containsShortTitle 等元数据；
//	<main>：longTitle、enactingFormula 与若干顶层 <section>（num + heading +
//	  content，内嵌 subsection/paragraph/quotedContent）。
//
// 结构即证据：条文 = <main> 下带 <num> 的 <section> 元素（嵌套 section 归并
// 入外层 content，不重复成条——同 ParseUSLM 的零重复纪律）。
// 解析器版本化：article.parser_version = openlaw-parse/0.1.0+comps-us。
package parse

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"
)

// ParserVersionCOMPS Statute Compilations 解析器版本。
const ParserVersionCOMPS = ParserVersion + "+comps-us"

// COMPSAct 一部公法编纂文本的解析结果（字段一律元数据原文照录，不加工）。
type COMPSAct struct {
	FileID          string    // <property role="fileId"> 原文（缺失可回退文件名）
	Title           string    // meta dc:title 原文（法规名称主来源）
	ShortTitles     []string  // meta containsShortTitle 全部原文
	CitableAs       string    // meta citableAs 原文（如 Public Law 117–166）
	DocNumber       string    // meta docNumber 原文
	Congress        string    // meta congress 原文
	CurrentThrough  string    // meta currentThroughPublicLaw 原文（修订截至的公法）
	ApprovedDate    string    // meta approvedDate 原文（ISO，制定/批准日期）
	ProcessedDate   string    // meta processedDate 原文（GPO 转换日期，留证核对用）
	DocType         string    // meta dc:type 原文（如 Statute Compilation）
	OfficialTitle   string    // main longTitle officialTitle 原文（长标题）
	EnactingFormula string    // main enactingFormula 原文（制定语）
	Sections        []Article // 顶层 section（No = num 原文，Content = 节内全文）
}

// ParseStatuteCompilation 解析一个 COMPS 包。根元素、元数据、section 三层
// 各自 fail-closed：根不符报错；dc:title / approvedDate 缺失返回空串由调用方
// 处置（不猜）；零 section 视为失败（不得产出「看起来成功」的空解析）。
func ParseStatuteCompilation(data []byte) (*COMPSAct, error) {
	root := &uslmNode{}
	if err := xml.Unmarshal(data, root); err != nil {
		return nil, fmt.Errorf("COMPS XML 解析失败: %w", err)
	}
	if root.name() != "statuteCompilation" {
		return nil, fmt.Errorf("COMPS 包根元素不是 statuteCompilation（得 %s），格式可能已变更", root.name())
	}
	act := &COMPSAct{}
	var meta *uslmNode
	for _, c := range root.Children {
		if c.name() == "meta" {
			meta = c
			break
		}
	}
	if meta != nil {
		act.Title = meta.child("title") // dc:title（name() 已剥前缀）
		act.CitableAs = meta.child("citableAs")
		act.DocNumber = meta.child("docNumber")
		act.Congress = meta.child("congress")
		act.CurrentThrough = meta.child("currentThroughPublicLaw")
		act.ApprovedDate = meta.child("approvedDate")
		act.ProcessedDate = meta.child("processedDate")
		act.DocType = meta.child("type") // dc:type
		for _, c := range meta.Children {
			if c.name() == "containsShortTitle" {
				if t := collapseSpace(c.Text); t != "" {
					act.ShortTitles = append(act.ShortTitles, t)
				}
			}
		}
	}
	// fileId：<property role="fileId">（meta 子节点）。
	if meta != nil {
		for _, c := range meta.Children {
			if c.name() == "property" && c.attr("role") == "fileId" {
				act.FileID = strings.TrimSpace(c.Text)
				break
			}
		}
	}
	// main：longTitle / enactingFormula / 顶层 section。
	var main *uslmNode
	for _, c := range root.Children {
		if c.name() == "main" {
			main = c
			break
		}
	}
	if main == nil {
		return nil, fmt.Errorf("COMPS 包缺 <main> 正文层（格式可能已变更）")
	}
	for _, c := range main.Children {
		switch c.name() {
		case "longTitle":
			act.OfficialTitle = c.child("officialTitle")
		case "enactingFormula":
			act.EnactingFormula = collapseSpace(joinText(c))
		}
	}
	var hasNestedSection func(n *uslmNode) bool
	hasNestedSection = func(n *uslmNode) bool {
		for _, c := range n.Children {
			if c.name() == "section" && compsHasNum(c) {
				return true
			}
			if hasNestedSection(c) {
				return true
			}
		}
		return false
	}
	var walk func(n *uslmNode)
	walk = func(n *uslmNode) {
		for _, c := range n.Children {
			if c.name() == "section" && compsHasNum(c) {
				if !hasNestedSection(c) {
					num := collapseSpace(c.child("num"))
					// 节内全文：num/heading/editorialNote/content/quotedContent 等块级
					// 元素按文档顺序抽取（进块不再下钻——嵌套内容已由 joinText 全量收）。
					var blocks []string
					var collect func(x *uslmNode)
					collect = func(x *uslmNode) {
						if isCOMPSBlock(x.name()) {
							if t := collapseSpace(joinText(x)); t != "" {
								blocks = append(blocks, t)
							}
							return
						}
						for _, gc := range x.Children {
							collect(gc)
						}
					}
					collect(c)
					content := strings.Join(blocks, "\n")
					if content == "" {
						content = num // 纯标题节点：如实只留条号，不造正文
					}
					act.Sections = append(act.Sections, Article{No: num, Content: content})
				}
				continue // 嵌套 section 已并入外层 content，不再下钻
			}
			walk(c)
		}
	}
	walk(main)
	if len(act.Sections) == 0 {
		return nil, fmt.Errorf("COMPS 未解析出任何 <section>（结构缺失，格式可能已变更）")
	}
	return act, nil
}

func compsHasNum(n *uslmNode) bool { return strings.TrimSpace(n.child("num")) != "" }

var compsBlockNames = map[string]bool{
	"num": true, "heading": true, "content": true, "quotedContent": true,
	"editorialNote": true, "appendixNote": true, "footnote": true,
	"amendmentNote": true, "effectiveDateNote": true, "table": true,
}

// isCOMPSBlock 块级元素名单：内容抽取进块即止（块内嵌套不再单独成块）。
func isCOMPSBlock(name string) bool { return compsBlockNames[name] }

// COMPSDateRe approvedDate 的 ISO 形态核对（不合法即调用方按 no_date 处置）。
var COMPSDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// COMPSMD 一部公法编纂文本 → Markdown 正文（元数据照录 + 节级原文顺序）。
func COMPSMD(act *COMPSAct) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", act.Title)
	if act.CitableAs != "" {
		fmt.Fprintf(&md, "来源引注：%s\n\n", act.CitableAs)
	}
	if act.OfficialTitle != "" {
		fmt.Fprintf(&md, "长标题：%s\n\n", act.OfficialTitle)
	}
	for _, s := range act.Sections {
		fmt.Fprintf(&md, "%s\n%s\n\n", s.No, s.Content)
	}
	return strings.TrimRight(md.String(), "\n") + "\n"
}
