// vbpl.vn（越南司法部国家法规库）详情页解析（docs/sources-vn.md §5，实网核实）。
// 页面是 Next.js RSC：正文与元数据都在 self.__next_f.push([1,"<JSON字符串字面量>"])
// 的解码串里。两个载荷源：
//   - initialDoc JSON 对象（主源）：花括号配平截取 + json.Unmarshal；
//   - schema.org Legislation 的 application/ld+json 对象（兜底源）：仅补 initialDoc
//     缺字段；两源皆缺 = 页面结构不符，直接报错（fail-closed，绝不产出空壳）。
//
// 条文边界来自 prov-article/prov-clause/prov-item class 结构（结构即证据，零猜测）；
// prov-chapter/prov-content 是章/部分容器，其标题文本不单独成 Article，
// 但必须出现在 VNDocMD 全文层，不得丢文字。
// 照录纪律：标题、条号、正文一律来源原文（越文），只做空白折叠与标签剥离；
// Body 保留 documentContent 解码/解引用后的原文 HTML，不清洗。
// 日期只接受 ^\d{4}-\d{2}-\d{2} 前缀，解析不出留空（不猜测、不造数）。
// documentContent 实查两态：字符串（内联或 "$L<n>" 引用）与对象包装
// {"id":"…","title":null,"content":"$2b"}——后者 content 值是 flight 行引用
// "$<hex>"（非 "$L<n>"），按唯一正文 chunk 扫描解引用（rowref）。
// 解析器版本化：article.parser_version = openlaw-parse/vn-0.2。
package parse

import (
	"encoding/json"
	"fmt"
	stdhtml "html" // 别名：ParseVNDetailPage 形参名 html 会遮蔽包名
	"regexp"
	"strconv"
	"strings"
)

// ParserVersionVN vbpl.vn 详情页解析器版本。
const ParserVersionVN = "openlaw-parse/vn-0.2"

// VNDoc 一部越南法规详情页的解析产出。字段缺失一律留空如实反映，不造数。
type VNDoc struct {
	PageID           string // initialDoc.id
	URL              string // 可为空（调用方补）
	Title            string // title 原文照录
	DocNum           string // docNum 原文
	DocType          string // docType.name 越文原文
	DocTypeCode      string // docType.code
	DocGroup         string // VBQPPL 等
	Agency           string // agencyName
	IssueDate        string // ISO yyyy-mm-dd（T00:00:00 截断）；解析不出留空
	EffFrom          string // ISO；可空
	EffTo            string // ISO；可空
	EffStatusCode    string // HQ/HHL/HHL1P/...
	EffStatusName    string // 越文原文
	LegislationForce string // ld+json legislationLegalForce（兜底源，可空）
	IsAdministrative bool
	IsConsolidated   bool
	Body             string // 正文 HTML（documentContent 解码/解引用后的原文，不清洗）
	BodySource       string // 记录正文来源："inline"|"ref:<chunk>"|"rowref:<chunk>"|"absent"
}

var (
	// RSC push chunk（捕获串是 JSON 字符串字面量的内部，需再解码一次）。
	vnPushRe = regexp.MustCompile(`self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\]\)`)
	// ld+json Legislation 定位标记。
	vnLegMarkRe = regexp.MustCompile(`"@type"\s*:\s*"Legislation|"legislationLegalForce"|"legislationIdentifier"`)
	// 页内 <script type="application/ld+json"> 块。
	vnLDScriptRe = regexp.MustCompile(`(?is)<script[^>]*application/ld\+json[^>]*>(.*?)</script>`)
	vnISODateRe  = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})`)
	vnRefRe      = regexp.MustCompile(`^\$L(\d+)$`)
	// flight 行引用 "$<hex>"（documentContent 对象包装的 content 值实查形态）。
	vnRowRefRe    = regexp.MustCompile(`^\$[0-9a-f]+$`)
	vnArticleOpen = regexp.MustCompile(`(?is)<p\b[^>]*class\s*=\s*["'][^"']*\bprov-article\b[^"']*["'][^>]*>`)
	vnContainerRe = regexp.MustCompile(`(?is)<(?:div|section|p)\b[^>]*class\s*=\s*["'][^"']*\b(?:prov-chapter|prov-content)\b[^"']*["'][^>]*>`)
	vnPCloseRe    = regexp.MustCompile(`(?i)</p\s*>`)
	// 段落边界：块级闭合与换行标记转成换行，其余标签剥除。
	vnBlockRe  = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>|</li>|</h[1-6]>|</blockquote>|</tr>|</table>`)
	vnTagAnyRe = regexp.MustCompile(`<[^>]*>`)
)

// ParseVNDetailPage 解析 vbpl.vn 详情页原文。initialDoc 与 ld+json 都取不到
// = 页面结构不符，返回 error（不得产出「看起来成功」的空解析）。
func ParseVNDetailPage(html []byte) (*VNDoc, error) {
	page := string(html)
	chunks := vnChunks(page)
	initial := vnFindInitialDoc(chunks)
	leg := vnFindLegislation(chunks, page)
	if initial == nil && leg == nil {
		return nil, fmt.Errorf("vbpl 详情页结构不符：initialDoc 与 ld+json Legislation 均未找到（页面结构可能已变更）")
	}
	d := &VNDoc{}
	var contentRaw string
	if initial != nil {
		d.PageID = vnString(initial, "id")
		d.Title = vnString(initial, "title")
		d.DocNum = vnString(initial, "docnum")
		if dt, ok := initial["doctype"].(map[string]any); ok {
			dtc := vnFlat(dt)
			d.DocType = vnString(dtc, "name")
			d.DocTypeCode = vnString(dtc, "code")
		}
		d.DocGroup = vnString(initial, "docgroup")
		d.Agency = vnString(initial, "agencyname")
		d.IssueDate = vnDate(vnString(initial, "issuedate"))
		d.EffFrom = vnDate(vnString(initial, "efffrom"))
		d.EffTo = vnDate(vnString(initial, "effto"))
		if es, ok := initial["effstatus"].(map[string]any); ok {
			est := vnFlat(es)
			d.EffStatusName = vnString(est, "name")
			d.EffStatusCode = vnString(est, "code")
		}
		d.IsAdministrative = vnBool(initial, "isadministrativedocument")
		d.IsConsolidated = vnBool(initial, "isconsolidateddocument")
		contentRaw = vnString(initial, "documentcontent")
		if contentRaw == "" {
			// 对象包装形态：正文引用在 documentContent.content 里。
			if dc, ok := initial["documentcontent"].(map[string]any); ok {
				contentRaw = vnString(vnFlat(dc), "content")
			}
		}
	}
	if leg != nil {
		if d.Title == "" {
			d.Title = vnString(leg, "name")
		}
		if d.DocNum == "" {
			d.DocNum = vnString(leg, "legislationidentifier")
		}
		if d.DocType == "" {
			d.DocType = vnString(leg, "legislationtype")
		}
		if d.IssueDate == "" {
			d.IssueDate = vnDate(vnDateish(leg, "legislationdate"))
		}
		if d.Agency == "" {
			if pb, ok := leg["legislationpassedby"].(map[string]any); ok {
				d.Agency = vnString(vnFlat(pb), "name")
			} else {
				d.Agency = vnString(leg, "legislationpassedby")
			}
		}
		d.LegislationForce = vnString(leg, "legislationlegalforce")
	}
	// 正文来源：内联字符串 / "$L<n>" 惰性引用 / 缺失，三种如实记录。
	switch {
	case strings.TrimSpace(contentRaw) == "":
		d.BodySource = "absent"
	case vnRefRe.MatchString(strings.TrimSpace(contentRaw)):
		m := vnRefRe.FindStringSubmatch(strings.TrimSpace(contentRaw))
		n, _ := strconv.Atoi(m[1])
		if idx := vnRefChunk(chunks, n); idx >= 0 {
			d.Body = chunks[idx]
			d.BodySource = fmt.Sprintf("ref:%d", idx) // <chunk> = 该 chunk 在页面 push 序列中的下标（0 起）
		} else {
			// 引用落不到唯一正文 chunk：该引用解析失败，如实 absent，不猜正文。
			d.BodySource = "absent"
		}
	case vnRowRefRe.MatchString(strings.TrimSpace(contentRaw)):
		// 行引用不带 chunk 下标（n<0 只走唯一扫描步）：恰 1 个 chunk 含
		// prov-article 才解引用；歧义/落空仍 fail-closed 记 absent，不猜正文。
		if idx := vnRefChunk(chunks, -1); idx >= 0 {
			d.Body = chunks[idx]
			d.BodySource = fmt.Sprintf("rowref:%d", idx)
		} else {
			d.BodySource = "absent"
		}
	default:
		d.Body = contentRaw
		d.BodySource = "inline"
	}
	return d, nil
}

// Articles prov-article → 一个 Article：No = 该 p 内文本折叠空白后的原文
// （照录越文，含编号与标题）；Content = 标题行 + 其后直到下一条 prov-article
// （或正文末）的段落文本（剥 HTML、逐段折叠空白）。章/部分容器
// （prov-chapter/prov-content）起始处的文字属于容器而非条文，从区间截断；
// 其标题文字由 VNDocMD 全文层保留，不丢。无 prov-article → 返回 nil
// （WholeTextMode 判定由调用方做）。
func (d *VNDoc) Articles() []Article {
	if d == nil || d.Body == "" {
		return nil
	}
	opens := vnArticleOpen.FindAllStringIndex(d.Body, -1)
	var out []Article
	for i, m := range opens {
		end := len(d.Body)
		if i+1 < len(opens) {
			end = opens[i+1][0]
		}
		if c := vnContainerRe.FindStringIndex(d.Body[m[1]:end]); c != nil {
			end = m[1] + c[0] // 章/部分容器起始：其文字只进 md 全文层
		}
		pc := vnPClose(d.Body, m[1])
		if pc > end {
			pc = end // 异常嵌套（</p> 落在下一条之后）：区间如实截断，文字不重不漏
		}
		no := collapseSpace(vnPlain(d.Body[m[1]:pc]))
		tail := vnParagraphs(d.Body[pc:end])
		content := no
		if len(tail) > 0 {
			content += "\n\n" + strings.Join(tail, "\n\n")
		}
		out = append(out, Article{No: no, Content: content})
	}
	return out
}

// VNDocMD md 层全文：标题头 + 按原文顺序（含前言与章标题）的纯文本全文。
// HTML 标签剥离、逐段折叠空白，文字照录；无标题且无正文时返回空串。
func VNDocMD(d *VNDoc) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	if t := collapseSpace(d.Title); t != "" {
		b.WriteString("# " + t + "\n\n")
	}
	for _, p := range vnParagraphs(d.Body) {
		b.WriteString(p + "\n\n")
	}
	if b.Len() == 0 {
		return ""
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// VNDocHasArticles 正文是否含 prov-article 条文（WholeTextMode 判定输入）。
func VNDocHasArticles(d *VNDoc) bool {
	return len(d.Articles()) > 0
}

// vnChunks 提取并解码全部 RSC push chunk；解码失败的 chunk 按原文使用（如实）。
func vnChunks(page string) []string {
	var out []string
	for _, m := range vnPushRe.FindAllStringSubmatch(page, -1) {
		var s string
		if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &s); err != nil {
			out = append(out, m[1])
			continue
		}
		out = append(out, s)
	}
	return out
}

// vnFindInitialDoc 在解码 chunk 中找首个可解析的 "initialDoc":{...} JSON 对象
// （花括号配平截取，配不平或解不出 = 该处不算，继续找）。返回键已归一化的 map。
func vnFindInitialDoc(chunks []string) map[string]any {
	for _, c := range chunks {
		for off := 0; ; {
			i := strings.Index(c[off:], `"initialDoc"`)
			if i < 0 {
				break
			}
			i += off
			if j := strings.IndexByte(c[i:], '{'); j >= 0 {
				if obj, ok := vnJSONObject(c, i+j); ok {
					var m map[string]any
					if json.Unmarshal([]byte(obj), &m) == nil && len(m) > 0 {
						return vnFlat(m)
					}
				}
			}
			off = i + len(`"initialDoc"`)
		}
	}
	return nil
}

// vnFindLegislation 定位 schema.org Legislation 对象：RSC chunk + 页内 ld+json
// script 块。按标记处向外找最外层未闭合 {，配平截取后解析，再在对象树里
// （兼容 @graph 嵌套）找带 legislation* 键的节点。找不到返回 nil。
func vnFindLegislation(chunks []string, page string) map[string]any {
	texts := append([]string{page}, chunks...)
	for _, t := range texts {
		for _, m := range vnLDScriptRe.FindAllStringSubmatch(t, -1) {
			if lk := vnLegislationIn(m[1]); lk != nil {
				return lk
			}
		}
		for _, m := range vnLegMarkRe.FindAllStringIndex(t, -1) {
			start, ok := vnOuterBrace(t, m[0])
			if !ok {
				continue
			}
			obj, ok := vnJSONObject(t, start)
			if !ok {
				continue
			}
			if lk := vnLegislationIn(obj); lk != nil {
				return lk
			}
		}
	}
	return nil
}

// vnLegislationIn 解析一段 JSON 文本并找 Legislation 节点（键已归一化）。
func vnLegislationIn(text string) map[string]any {
	var v any
	if json.Unmarshal([]byte(text), &v) != nil {
		return nil
	}
	return vnLegislationNode(v)
}

// vnLegislationNode 对象树里首个带 legislationlegalforce/legislationtype/
// legislationidentifier 键的 map（@graph 数组兼容递归）。
func vnLegislationNode(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		nk := vnFlat(t)
		for _, k := range []string{"legislationlegalforce", "legislationtype", "legislationidentifier"} {
			if _, ok := nk[k]; ok {
				return nk
			}
		}
		for _, c := range t {
			if r := vnLegislationNode(c); r != nil {
				return r
			}
		}
	case []any:
		for _, c := range t {
			if r := vnLegislationNode(c); r != nil {
				return r
			}
		}
	}
	return nil
}

// vnRefChunk "$L<n>" 引用解析（实页实查：正文 chunk 在 push 序列中的下标恰等于
// 引用号，如 17 chunk 页面的 $L13 = 下标 13 的正文 HTML）：
//  1. 对位优先：chunks[n] 存在且具正文形态（<html> 开首或 prov-article 结构）→ 用它；
//  2. 退回标记扫描：恰 1 个 chunk 含 prov-article 结构 → 用它；
//  3. 仍歧义/落空 = fail-closed 返回 -1，不猜正文。
func vnRefChunk(chunks []string, n int) int {
	if n >= 0 && n < len(chunks) && vnLooksBody(chunks[n]) {
		return n
	}
	found, idx := 0, -1
	for i, c := range chunks {
		// 正文形态用结构正则判定（多 class 属性如 class="MsoNormal prov-article"
		// 实页存在，179776 实查）：能匹配 vnArticleOpen 的 chunk 才能切出条文，
		// 与 Articles() 口径一致。
		if vnArticleOpen.MatchString(c) {
			found++
			idx = i
		}
	}
	if found == 1 {
		return idx
	}
	return -1
}

// vnLooksBody 正文形态启发：整页 <html> 开首或含 prov-article 结构标记。
func vnLooksBody(s string) bool {
	t := strings.TrimLeft(s, " \t\r\n")
	return strings.HasPrefix(t, "<html") || strings.Contains(s, `class="prov-article"`)
}

// vnJSONObject 从 s[start]（须为 '{'）起花括号配平截取（字符串感知，含转义）。
// 配不平返回 ok=false。
func vnJSONObject(s string, start int) (string, bool) {
	if start < 0 || start >= len(s) || s[start] != '{' {
		return "", false
	}
	depth := 0
	inStr, esc := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inStr {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1], true
			}
		}
	}
	return "", false
}

// vnOuterBrace pos 处最外层未闭合 { 的位置（字符串感知的深度扫描）。
func vnOuterBrace(s string, pos int) (int, bool) {
	depth, start := 0, -1
	inStr, esc := false, false
	for i := 0; i < pos && i < len(s); i++ {
		c := s[i]
		if inStr {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			if depth == 0 {
				start = i
			}
			depth++
		case '}':
			depth--
			if depth == 0 {
				start = -1
			}
		}
	}
	if start >= 0 && depth > 0 {
		return start, true
	}
	return -1, false
}

// vnKey 键名归一化：小写并去 "_" "-"（initialDoc 字段 snake/camel 混杂，
// issueDate/issue_date 同键对待——键名归一是零猜测的取值容错，不改值）。
func vnKey(k string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))
}

// vnFlat 顶层键归一化副本。
func vnFlat(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[vnKey(k)] = v
	}
	return out
}

// vnString 首个非空取值的字符串形式（数字按整数原样格式化）。
func vnString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := vnValueString(m[k]); s != "" {
			return s
		}
	}
	return ""
}

func vnValueString(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	}
	return ""
}

// vnDateish legislationDate 允许是 Date 对象（{"datePublished":...}）；取字符串。
func vnDateish(m map[string]any, key string) string {
	if s := vnString(m, key); s != "" {
		return s
	}
	if sub, ok := m[key].(map[string]any); ok {
		return vnString(vnFlat(sub), "datepublished", "name")
	}
	return ""
}

func vnBool(m map[string]any, key string) bool {
	switch t := m[key].(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	}
	return false
}

// vnDate 只接受 ISO 前缀 yyyy-mm-dd（T00:00:00 截断即此效果）；解析不出留空。
func vnDate(s string) string {
	return vnISODateRe.FindString(strings.TrimSpace(s))
}

// vnPClose pos 起最近的 </p> 闭合位置；找不到回退到 pos（文字不丢，宁可多并段）。
func vnPClose(s string, pos int) int {
	if m := vnPCloseRe.FindStringIndex(s[pos:]); m != nil {
		return pos + m[1]
	}
	return pos
}

// vnPlain 剥标签 + 实体解码 + 折叠为一行（条号行用）。
func vnPlain(s string) string {
	return collapseSpace(vnUnescape(vnTagAnyRe.ReplaceAllString(s, " ")))
}

// vnParagraphs 按块级边界切段，逐段剥标签、实体解码、折叠空白；空段丢弃。
func vnParagraphs(s string) []string {
	var out []string
	for _, line := range strings.Split(vnUnescape(vnBlockRe.ReplaceAllString(s, "\n")), "\n") {
		line = collapseSpace(vnTagAnyRe.ReplaceAllString(line, " "))
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func vnUnescape(s string) string {
	return stdhtml.UnescapeString(s)
}
