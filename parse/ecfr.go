// ECFR 现行版批量包解析（govinfo bulkdata ECFR：DLPSTEXTCLASS/GPO 风格 USLM，
// 大写 DIVn + TYPE/N/NODE 属性；与 parse/uslm.go 的小写 div/type/uscrm 形态是
// 两种实核格式，各走各的解析器，结构即证据）。
// law 粒度 = part（用户拍板 2026-12-01）：每个 TYPE="PART" 的 DIV5 是一部规章，
// 其下 TYPE="SECTION" 的 DIV8 是条文；条文号取 N 属性原文（"§ 100.1"），零猜测。
// 版本生效日期来源 = part 的 SOURCE 注记与 CITA 修订注记里的 FR 引用日期
// （法定注记，不是猜测）；解析规则见 ExtractFRDates，解不出由调用方如实 skip。
// 解析器版本化：article.parser_version = openlaw-parse/0.1.0+ecfr-us。
package parse

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ParserVersionECFR ECFR part 级解析器版本。
const ParserVersionECFR = ParserVersion + "+ecfr-us"

var (
	div5OpenRe  = regexp.MustCompile(`<DIV5[^>]*TYPE="PART"[^>]*>`)
	div5CloseRe = regexp.MustCompile(`</DIV5\s*>`)
	divNAttrRe  = regexp.MustCompile(`\bN="([^"]*)"`)
	ecfrIDNORe  = regexp.MustCompile(`(?s)<IDNO[^>]*TYPE="title"[^>]*>\s*([0-9]+)`)
)

// ECFRTitleNumber 从包体读 title 号（IDNO TYPE="title"）；缺失为 0。
func ECFRTitleNumber(data []byte) int {
	m := ecfrIDNORe.FindSubmatch(data)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// ECFRPartSlice 一个 part 的原文字节切片及其在包体内的字节偏移（章级上下文定位用）。
type ECFRPartSlice struct {
	XML   []byte
	Start int
}

// ECFRPartSlices 按原始字节切出每个 DIV5 TYPE="PART" 的原文片段（含起止标签，
// 哈希可回溯到包体原字节）。零嵌套已实核（49 包全量：DIV5 起止配平、无嵌套），
// 此处仍 fail-closed：数量不等或交叠即报错，绝不静默错切。
func ECFRPartSlices(data []byte) ([]ECFRPartSlice, error) {
	opens := div5OpenRe.FindAllIndex(data, -1)
	closes := div5CloseRe.FindAllIndex(data, -1)
	if len(opens) != len(closes) {
		return nil, fmt.Errorf("DIV5 起止标签数量不等（%d/%d），包结构异常", len(opens), len(closes))
	}
	var out []ECFRPartSlice
	prevEnd := -1
	for i, o := range opens {
		c := closes[i]
		if c[0] < o[1] {
			return nil, fmt.Errorf("第 %d 个 DIV5 起止交叠，包结构异常", i+1)
		}
		if o[0] < prevEnd {
			return nil, fmt.Errorf("第 %d 个 DIV5 与前一个嵌套/交叠，零嵌套假设已失效", i+1)
		}
		out = append(out, ECFRPartSlice{XML: data[o[0]:c[1]], Start: o[0]})
		prevEnd = c[1]
	}
	return out, nil
}

// ECFRBlock part 正文按文档顺序的内容块（md 编排与条文抽取共用一次遍历，
// 顺序即原文顺序）。Kind: heading|article|text|auth|source。
type ECFRBlock struct {
	Kind string
	No   string // article 块：条文号原文
	Text string
}

// ECFRPart 一个 part 的解析结果。
type ECFRPart struct {
	Num       string      // DIV5 N 属性原文（如 "100"；附录类可能为说明文本）
	Node      string      // DIV5 NODE 属性原文（层级定位，如 "15:1.1.1.1.33"；N/HEAD 皆空时用于点名）
	Head      string      // part HEAD 原文（如 "PART 100—STANDARDS OF CONDUCT"）
	Authority string      // AUTH 注记原文（授权说明，照录）
	Source    string      // SOURCE 注记原文（来源注记，照录——也是生效日主来源）
	Blocks    []ECFRBlock // 正文块（不含 auth/source）
	CitaNotes []string    // part 内全部 CITA 注记原文（修订史/生效日，照录）
	Dups      []string    // 原文同号 div（如两个 "Appendix A"），形如 "Appendix A ×2"，notes 如实披露
	Reserved  bool        // [RESERVED]/—XXX 结构占位，无正文
}

// Articles 抽出条文块（law→article 表用）。OFR 源码里存在同号 div（两个
// "Appendix A" 分属不同 Subpart，或同号节被重复印刷）：这是源码事实，
// 条号仍照录 N 属性，同号码块按原文顺序全文并入同一行（各 div 自身 HEAD
// 已在块文本首行，区分度不丢）；重复情况记入 Dups 由 notes 如实披露。
func (p *ECFRPart) Articles() []Article {
	idx := map[string]int{}
	var out []Article
	for _, b := range p.Blocks {
		if b.Kind != "article" {
			continue
		}
		if i, ok := idx[b.No]; ok {
			out[i].Content += "\n\n" + b.Text
			continue
		}
		idx[b.No] = len(out)
		out = append(out, Article{No: b.No, Content: b.Text})
	}
	return out
}

// HasBody 是否有正文（条文或散段文本）。
func (p *ECFRPart) HasBody() bool {
	for _, b := range p.Blocks {
		if b.Kind == "article" || b.Kind == "text" {
			return true
		}
	}
	return false
}

var ecfrReservedRe = regexp.MustCompile(`\[RESERVED\]|[-—]X{3}\b`)

// ParseECFRPart 解析一个 part 原文片段。源码里存在 N/HEAD 原文皆空的结构性空壳
// （见 NODE 定位），照常返回（Head 为空），由调用方按 skip_noname 如实处置，不得造名。
func ParseECFRPart(partXML []byte) (*ECFRPart, error) {
	root := &uslmNode{}
	if err := xml.Unmarshal(partXML, root); err != nil {
		return nil, fmt.Errorf("ECFR part XML 解析失败: %w", err)
	}
	if upperName(root) != "DIV5" || !strings.EqualFold(root.attr("TYPE"), "PART") {
		return nil, fmt.Errorf("切片根节点不是 DIV5 TYPE=PART（得 %s）", root.XMLName.Local)
	}
	p := &ECFRPart{Num: strings.TrimSpace(root.attr("N")), Node: strings.TrimSpace(root.attr("NODE"))}
	p.CollectCita(root)
	var blocks []ECFRBlock
	var walk func(n *uslmNode, inSection bool)
	var collectText func(n *uslmNode, acc *[]string)
	collectText = func(n *uslmNode, acc *[]string) {
		for _, c := range n.Children {
			switch upperName(c) {
			case "HEAD", "AUTH", "SOURCE":
				continue
			case "#TEXT":
				if t := collapseSpace(c.Text); t != "" {
					*acc = append(*acc, t)
				}
			case "P", "PSPACE", "FP", "DD", "DT", "CH", "SODR", "QUOTE":
				if t := collapseSpace(joinText(c)); t != "" {
					*acc = append(*acc, t)
				}
			default:
				collectText(c, acc)
			}
		}
	}
	walk = func(n *uslmNode, inSection bool) {
		for _, c := range n.Children {
			un := upperName(c)
			typ := strings.ToUpper(strings.TrimSpace(c.attr("TYPE")))
			switch {
			case un == "HEAD" && !inSection && p.Head == "":
				p.Head = collapseSpace(c.Text)
			case un == "AUTH" && !inSection:
				p.Authority = collapseSpace(joinText(c))
			case un == "SOURCE" && !inSection:
				p.Source = collapseSpace(joinText(c))
			case strings.HasPrefix(un, "DIV") && (typ == "SECTION" || typ == "APPENDIX"):
				num := strings.TrimSpace(c.attr("N"))
				head := collapseSpace(firstHead(c))
				if num == "" {
					num = head
				}
				var acc []string
				collectText(c, &acc)
				txt := head
				if len(acc) > 0 {
					if txt != "" {
						txt += "\n"
					}
					txt += strings.Join(acc, "\n")
				}
				if txt == "" {
					txt = num // 纯标题节点：如实只留条号，不造正文
				}
				blocks = append(blocks, ECFRBlock{Kind: "article", No: num, Text: txt})
			case strings.HasPrefix(un, "DIV"):
				if h := firstHead(c); h != "" && typ != "" {
					blocks = append(blocks, ECFRBlock{Kind: "heading", Text: collapseSpace(h)})
				}
				walk(c, inSection)
			case un == "P" || un == "EXTRACT" || un == "PSPACE" || un == "DLPSSQ" || un == "FP":
				if t := collapseSpace(joinText(c)); t != "" {
					blocks = append(blocks, ECFRBlock{Kind: "text", Text: t})
				}
			case un == "#TEXT":
				if t := collapseSpace(c.Text); t != "" {
					blocks = append(blocks, ECFRBlock{Kind: "text", Text: t})
				}
			case un == "CITA" || un == "GVCITA":
				// 修订注记已入 CitaNotes；不进正文块。
			default:
				walk(c, inSection)
			}
		}
	}
	walk(root, false)
	p.Blocks = blocks
	p.Dups = ECFRDupArticleNos(blocks)
	p.Reserved = p.Head != "" && ecfrReservedRe.MatchString(p.Head) && !p.HasBody()
	return p, nil
}

// ECFRDupArticleNos part 内同号 article 块清单（按首次出现顺序，仅计重复项）。
func ECFRDupArticleNos(blocks []ECFRBlock) []string {
	count := map[string]int{}
	var order []string
	for _, b := range blocks {
		if b.Kind != "article" {
			continue
		}
		if _, ok := count[b.No]; !ok {
			order = append(order, b.No)
		}
		count[b.No]++
	}
	var out []string
	for _, no := range order {
		if count[no] > 1 {
			out = append(out, fmt.Sprintf("%s ×%d", no, count[no]))
		}
	}
	return out
}

// CollectCita 收集子树内全部 CITA/GVCITA 注记文本（修订史 FR 引用原文）。
func (p *ECFRPart) CollectCita(n *uslmNode) {
	for _, c := range n.Children {
		if un := upperName(c); un == "CITA" || un == "GVCITA" {
			if t := collapseSpace(joinText(c)); t != "" {
				p.CitaNotes = append(p.CitaNotes, t)
			}
			continue
		}
		p.CollectCita(c)
	}
}

// upperName 节点标签大写（ECFR 为 DIVn/P/HEAD 大写；name() 原样返回）。
func upperName(n *uslmNode) string { return strings.ToUpper(n.name()) }

// firstHead 首个直接 HEAD 子节点文本节点（大小写不敏感）。
func firstHead(n *uslmNode) string {
	for _, c := range n.Children {
		if upperName(c) == "HEAD" && strings.TrimSpace(c.Text) != "" {
			return c.Text
		}
	}
	return ""
}

// joinText 子树文本按文档顺序（混排内联 E 经 "#text" 子节点保序）。
func joinText(n *uslmNode) string {
	var b strings.Builder
	var rec func(x *uslmNode)
	rec = func(x *uslmNode) {
		if len(x.Children) == 0 {
			b.WriteString(x.Text)
			return
		}
		for _, c := range x.Children {
			rec(c)
		}
	}
	rec(n)
	return b.String()
}

var (
	// FR 引用后短窗口内的日期（单一组合正则；窗口非贪婪到首个日期即止）。
	frCiteDateRe = regexp.MustCompile(`\b\d{1,3}\s+FR\s+\d{1,5}(?:\.\d+)?[,;\s][^\[\]\n]{0,48}?\b(Jan|Feb|Mar|Apr|May|June|July|Aug|Sept|Oct|Nov|Dec)\.?\s+(\d{1,2}),\s+(\d{4})`)
	frMonthsMap  = map[string]int{
		"Jan": 1, "Feb": 2, "Mar": 3, "Apr": 4, "May": 5, "June": 6,
		"July": 7, "Aug": 8, "Sept": 9, "Oct": 10, "Nov": 11, "Dec": 12,
	}
)

// ExtractFRDates 从 Federal Register 引用文本中提取日期（"64 FR 12881, Mar. 16,
// 1999" → 1999-03-16），返回去重升序 ISO。只在「NN FR nnnn」引用之后的短窗口内
// 找日期，避免正文偶发的独立日期混入。解不出 = 空切片（调用方如实处置）。
func ExtractFRDates(texts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range texts {
		for _, m := range frCiteDateRe.FindAllStringSubmatch(t, -1) {
			mo, ok := frMonthsMap[m[1]]
			if !ok {
				continue
			}
			d, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			if d < 1 || d > 31 || y < 1935 {
				continue
			}
			iso := fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
			if !seen[iso] {
				seen[iso] = true
				out = append(out, iso)
			}
		}
	}
	// 升序
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// ECFRTitleCheck 包体 IDNO 与文件名 title 号一致性核对（不一致 = 拿错包/清单被
// 篡改，fail-closed）。
func ECFRTitleCheck(data []byte, want int) error {
	got := ECFRTitleNumber(data)
	if got == 0 {
		return fmt.Errorf("包体缺 IDNO TYPE=\"title\"，无法核对 title 号")
	}
	if got != want {
		return fmt.Errorf("包体 IDNO=%d 与文件名 title 号 %d 不一致", got, want)
	}
	return nil
}

// ECFRPartMD part → Markdown 正文（注记照录 + 正文块按原文顺序）。
func ECFRPartMD(titleNo int, p *ECFRPart) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", p.Head)
	fmt.Fprintf(&md, "来源引注：%d CFR %s\n\n", titleNo, p.Head)
	if p.Authority != "" {
		fmt.Fprintf(&md, "授权注记：%s\n\n", p.Authority)
	}
	if p.Source != "" {
		fmt.Fprintf(&md, "来源注记：%s\n\n", p.Source)
	}
	for _, b := range p.Blocks {
		switch b.Kind {
		case "heading":
			fmt.Fprintf(&md, "## %s\n\n", b.Text)
		case "article":
			fmt.Fprintf(&md, "%s\n%s\n\n", b.No, b.Text)
		default:
			fmt.Fprintf(&md, "%s\n\n", b.Text)
		}
	}
	return strings.TrimRight(md.String(), "\n") + "\n"
}
