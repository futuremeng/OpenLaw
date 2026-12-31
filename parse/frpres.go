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

// ParserVersionFREOIdentRelaxed 标识行放宽形态的派生解析器版本（item 584
// 方案①："of" 与签署日可缺，日期尾锚定编号后）。边界仍来自 EXECORD 节点
// 结构，仅标识行判据放宽；登记册 fr 通道按派生形态认可（例外条款③）。
const ParserVersionFREOIdentRelaxed = ParserVersionFR + "-ident-relaxed"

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
	// IdentVariant 标识行为放宽形态命中（2026-12-31 item 584 方案①）：编号后
	// 的 "of" 与签署日皆可缺（13739 缺 of 有日期；13494/13516/13523 更正件
	// 无日期）。签署日只认紧邻编号的日期尾，尾后文内的日期不误读
	// （13523 尾文 "December 24, 2009" 是休业日非签署日，实核钉住）。
	IdentVariant bool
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
	frExecordrRe = regexp.MustCompile(`(?i)^Executive\s+Order\s+(\d+)\s+of\s+([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)
	// frExecordrNumRe / frIdentDateTailRe：标识行放宽解析（item 584 方案①）——
	// 编号必取；"of" 与签署日可选，且日期只认紧跟编号的尾段（防尾文日期误读）。
	frExecordrNumRe   = regexp.MustCompile(`(?i)^Executive\s+Order\s+(\d+)`)
	frIdentDateTailRe = regexp.MustCompile(`^\s*(?:of\s+)?([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)
	frIssueDateRe     = regexp.MustCompile(`([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)
	frExecordOpenRe   = regexp.MustCompile(`<EXECORD>`)
	frExecordCloseRe  = regexp.MustCompile(`</EXECORD\s*>`)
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
	if m != nil {
		eo.Number = m[1]
		eo.SignDateText = m[2] + " " + m[3] + ", " + m[4]
		eo.SignDate = frMonthDayISO(m[2], m[3], m[4])
	} else if mn := frExecordrNumRe.FindStringSubmatch(eo.IdentText); mn != nil {
		// 放宽形态（item 584 方案①）：编号自署即 EO，"of"/签署日可缺；
		// 日期尾锚定在编号之后（13523 类更正件尾文日期不误读为签署日）。
		eo.Number = mn[1]
		eo.IdentVariant = true
		if dm := frIdentDateTailRe.FindStringSubmatch(eo.IdentText[len(mn[0]):]); dm != nil {
			eo.SignDateText = dm[1] + " " + dm[2] + ", " + dm[3]
			eo.SignDate = frMonthDayISO(dm[1], dm[2], dm[3])
		}
	} else {
		return nil, false
	}
	eo.Title, eo.Blocks = collectExecordBlocks(n)
	return eo, true
}

// collectExecordBlocks 从 EXECORD 节点收集正文块与首个标题（parseExecord 与
// FRPresDocRaw 共用同一份收集纪律，防两条抽取路径漂移）。EXECORDR 标识行
// 本身不入块。
func collectExecordBlocks(n *uslmNode) (title string, blocks []FRBlock) {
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
			if title == "" {
				title = t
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
							if title == "" {
								title = t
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
	return title, blocks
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

// ---- 节级拆分（2026-12-31，P3 第二件：EO 节级拆分）----
//
// 实核（2026-12-31，FR 2000–2026 全部 27 个年度 zip 逐份普查）：正文段落里的
// 节标记有两种书写（"Section N" / "Sec. N"，含 13526 类小数节号 1.1/2.2），
// 标记段即该节起点，其后段落到下一标记段为止。1,327 份 EXECORD 实核：
// 1,242 份可拆（≥2 个标记且节号严格递增），85 份不可拆——
//  ① 零标记 67 份（修正/撤销/指定/无编号令等，原文即无节结构）；
//  ② 单标记 4 份；③ 多标记但节号非严格递增 14 份（修正令引用段等假阳性，
//  如 EO 13286 节点内含被修正令的引文段）。fail-closed：不满足可拆判据
//  即返回 ok=false，调用方保持「全文即一节」显式打标，绝不硬造层级。
// 恒等纪律：Preamble + 各节 Text 以 Body() 同款分隔符拼接可逐字节还原原文。

// ParserVersionFRSections 节级拆分解析器版本（FR 结构化解析器的节级派生形态，
// 例外条款③按前缀血缘认可 fr-us 通道）。
const ParserVersionFRSections = ParserVersionFR + "-sec"

// eoSectionMarkerRe 段落开头的节标记：Section/Sec. + 节号（可小数/字母尾）+ 句点。
// 段内引用（"section 604 of the Trade Act" 等无句点形态）不命中；
// 命中后还要过严格递增闸才成拆分依据（假阳性在 EO 13286 类修正令实核出现）。
var eoSectionMarkerRe = regexp.MustCompile(`(?i)^(?:Section|Sec\.)\s+(\d+(?:\.\d+)*[A-Za-z]?)\s*\.\s*`)

// EOSection 拆分出的一节（Number 照录原文节号；Text 从标记段到下一标记段前）。
type EOSection struct {
	Number string // 原文节号照录（如 1、1.1、4A）
	Text   string // 该节全文（标记段起，含节标题行）
}

// EOSectionSplit 一份行政命令的节级拆分结果。
type EOSectionSplit struct {
	// Preamble 首个节标记之前的段落（原文无编号的序言段；可空）。
	// 入库约定：article_no=序言（结构标签，与「全文」同一精神——原文无此名，
	// 不伪装成节，也不丢正文可检索层）。
	Preamble []string
	Sections []EOSection
}

// eoSectionNumKey 节号可比键："1.1" → [1,1]；"4A" → [4]+字母尾按字典序。
func eoSectionNumKey(num string) []string {
	return strings.Split(strings.ToUpper(num), ".")
}

// eoSectionNumLess a 严格早于 b：逐段比较，两段皆纯数字者按数值比
// （"10" 晚于 "9"，纯字典序会错），否则按字典序；前缀短者为早。
func eoSectionNumLess(a, b []string) bool {
	for i := range a {
		if i >= len(b) {
			return false // a 前缀更长 = 更晚（1.1 晚于 1）
		}
		if a[i] == b[i] {
			continue
		}
		an, aerr := strconv.Atoi(a[i])
		bn, berr := strconv.Atoi(b[i])
		if aerr == nil && berr == nil {
			return an < bn
		}
		return a[i] < b[i]
	}
	return len(a) < len(b)
}

// SplitFREOSections 按原文段落结构拆一节级。ok=false 表示不可拆（零标记 /
// 单标记 / 节号非严格递增），调用方保持全文即一节，绝不硬造层级。
func SplitFREOSections(eo *FRExecutiveOrder) (*EOSectionSplit, bool) {
	type mark struct {
		blockIdx int
		number   string
	}
	var marks []mark
	for i, b := range eo.Blocks {
		if b.Kind != "text" {
			continue
		}
		if m := eoSectionMarkerRe.FindStringSubmatch(b.Text); m != nil {
			marks = append(marks, mark{blockIdx: i, number: m[1]})
		}
	}
	if len(marks) < 2 {
		return nil, false
	}
	for j := 1; j < len(marks); j++ {
		if !eoSectionNumLess(eoSectionNumKey(marks[j-1].number), eoSectionNumKey(marks[j].number)) {
			return nil, false // 严格递增闸：假阳性/复合节点在此 fail-closed
		}
	}
	split := &EOSectionSplit{}
	for i := 0; i < marks[0].blockIdx; i++ {
		split.Preamble = append(split.Preamble, eo.Blocks[i].Text)
	}
	for j, mk := range marks {
		end := len(eo.Blocks)
		if j+1 < len(marks) {
			end = marks[j+1].blockIdx
		}
		var parts []string
		for i := mk.blockIdx; i < end; i++ {
			parts = append(parts, eo.Blocks[i].Text)
		}
		split.Sections = append(split.Sections, EOSection{
			Number: mk.number,
			Text:   strings.Join(parts, "\n\n"),
		})
	}
	return split, true
}

// EOSectionNo 节的入库条号：节号照录 + 前缀归一 SEC.（与 COMPS 口径同款），
// 例 1.1 → "SEC. 1.1."。
func (s EOSection) EOSectionNo() string {
	return "SEC. " + strings.ToUpper(s.Number) + "."
}

// EOSectionPreambleNo 序言段的入库条号（结构标签，非原文名，见 EOSectionSplit）。
const EOSectionPreambleNo = "序言"

// VerifyIdentity 恒等自检：Preamble + 各节以 Body() 同款分隔符拼接，
// 必须逐字节还原 eo.Body()（拆分零丢失零重复的机器证明，调用方 fail-closed 用）。
func (sp *EOSectionSplit) VerifyIdentity(eo *FRExecutiveOrder) bool {
	var parts []string
	if len(sp.Preamble) > 0 {
		parts = append(parts, sp.Preamble...)
	}
	for _, s := range sp.Sections {
		parts = append(parts, s.Text)
	}
	return strings.Join(parts, "\n\n") == eo.Body()
}
