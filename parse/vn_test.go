package parse

import (
	"encoding/json"
	"strings"
	"testing"
)

// vnRSCPage 把若干 chunk 内容编码成 RSC 页面（每个 chunk 作为 JSON 字符串
// 字面量塞进 self.__next_f.push([1,"..."])，与真实页面的转义方式一致）。
func vnRSCPage(t *testing.T, chunks ...string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head></head><body><script>`)
	for _, c := range chunks {
		lit, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(`self.__next_f.push([1,` + string(lit) + `]);`)
	}
	b.WriteString(`</script></body></html>`)
	return b.String()
}

// vnBodyHTML 正文样例：前言（国号/日期）+ 两条 Điều（条款、嵌套 em、连续空白）
// + 第二条前穿插 Chương 容器标题。
const vnBodyHTML = `<div class="doc-detail">
<p>CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM</p>
<p>Độc lập - Tự do - Hạnh phúc</p>
<p>Số: 112/2017/NĐ-CP</p>
<div class="prov-content"><p class="prov-article"><strong>Điều 1. Phạm vi điều chỉnh</strong></p>
<p class="prov-clause">1. Nghị định này quy định về   chứng thực bản sao.</p>
<p class="prov-clause">2. Mục đích <em>quản lý</em> nhà nước.</p></div>
<div class="prov-chapter"><p>Chương I QUY ĐỊNH CHUNG</p>
<div class="prov-content"><p class="prov-article"><strong>Điều 2. Đối tượng áp dụng</strong></p>
<p class="prov-item">a) Cơ quan nhà nước.</p></div></div>
</div>`

const vnInitialDocChunk = `0:I["initialDoc",{"id":"612172","docType":{"name":"Nghị định","code":"NĐ","parentCode":"VBQPPL"},"docGroup":"VBQPPL","docNum":"112/2017/NĐ-CP","title":"Nghị định 112/2017/NĐ-CP về chứng thực","issueDate":"2017-10-06T00:00:00","effFrom":"2017-11-25T00:00:00","effTo":"","effStatus":{"name":"Hết hiệu lực một phần","code":"HHL1P"},"agencyName":"Chính phủ","documentContent":"$L13","isAdministrativeDocument":false,"isConsolidatedDocument":true,"lang":"vi"}]`

const vnLDChunk = `"application/ld+json",{"@context":"https://schema.org","@type":"Legislation","name":"LD 标题兜底","legislationIdentifier":"112/2017/NĐ-CP","legislationType":"Nghị định","legislationDate":"2017-10-06","legislationPassedBy":{"name":"Chính phủ"},"legislationLegalForce":"PartiallyInForce"}`

// TestVNDetailPageRefPositional 实页形态：$L1 引用，正文 chunk 在 push 下标 1
// 且以 <html> 开首；另有 UI 标签 chunk 也含国号字串（旧标记扫描会误判歧义）。
func TestVNDetailPageRefPositional(t *testing.T) {
	meta := `0:I["initialDoc",{"id":"700001","docType":{"name":"Thông tư","code":"TT"},"docNum":"01/2024/TT-BTC","title":"Thông tư 01/2024","issueDate":"2024-01-10T00:00:00","effFrom":"2024-02-10T00:00:00","documentContent":"$L1"}]`
	body := `<html><body><div><p>CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM</p><div class="prov-content"><p class="prov-article"><strong>Điều 1. Điều khoản thi hành</strong></p><p class="prov-clause">1. Thông tư này có hiệu lực thi hành kể từ ngày 10 tháng 02 năm 2024.</p></div></div></body></html>`
	noise := `11:{"labels":{"header":"CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM"}}`
	page := vnRSCPage(t, meta, body, noise)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.BodySource != "ref:1" {
		t.Errorf("位置对位应命中正文 chunk: %q", d.BodySource)
	}
	if !VNDocHasArticles(d) || len(d.Articles()) != 1 {
		t.Errorf("正文应切出 1 条: %v", d.Articles())
	}
}

func TestVNDetailPageRefBody(t *testing.T) {
	page := vnRSCPage(t, vnInitialDocChunk, vnLDChunk, vnBodyHTML)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.PageID != "612172" || d.DocNum != "112/2017/NĐ-CP" || d.DocGroup != "VBQPPL" {
		t.Errorf("标识字段: %+v", d)
	}
	if d.Title != "Nghị định 112/2017/NĐ-CP về chứng thực" {
		t.Errorf("title 须 initialDoc 优先: %q", d.Title)
	}
	if d.DocType != "Nghị định" || d.DocTypeCode != "NĐ" || d.Agency != "Chính phủ" {
		t.Errorf("类型/机关: %+v", d)
	}
	if d.IssueDate != "2017-10-06" || d.EffFrom != "2017-11-25" || d.EffTo != "" {
		t.Errorf("日期: %+v", d)
	}
	if d.EffStatusCode != "HHL1P" || d.EffStatusName != "Hết hiệu lực một phần" {
		t.Errorf("时效状态: %+v", d)
	}
	if d.IsAdministrative || !d.IsConsolidated {
		t.Errorf("布尔标志: %+v", d)
	}
	if d.LegislationForce != "PartiallyInForce" {
		t.Errorf("ld 兜底字段: %q", d.LegislationForce)
	}
	if !strings.Contains(d.Body, `class="prov-article"`) || d.BodySource != "ref:2" {
		t.Errorf("正文引用解析: source=%q body=%.60q", d.BodySource, d.Body)
	}

	arts := d.Articles()
	if len(arts) != 2 {
		t.Fatalf("应 2 条，实际 %d: %+v", len(arts), arts)
	}
	if arts[0].No != "Điều 1. Phạm vi điều chỉnh" {
		t.Errorf("条号照录: %q", arts[0].No)
	}
	if !strings.Contains(arts[0].Content, "1. Nghị định này quy định về chứng thực bản sao.") {
		t.Errorf("条款空白未折叠或标签未剥: %q", arts[0].Content)
	}
	if !strings.Contains(arts[0].Content, "2. Mục đích quản lý nhà nước.") ||
		strings.Contains(arts[0].Content, "<em>") {
		t.Errorf("内联标签未剥: %q", arts[0].Content)
	}
	if strings.Contains(arts[0].Content, "Chương I") {
		t.Errorf("章标题不应混入条文 content: %q", arts[0].Content)
	}
	if arts[1].No != "Điều 2. Đối tượng áp dụng" ||
		!strings.Contains(arts[1].Content, "a) Cơ quan nhà nước.") {
		t.Errorf("第二条: %+v", arts[1])
	}
	if !VNDocHasArticles(d) {
		t.Error("HasArticles 应为 true")
	}

	md := VNDocMD(d)
	for _, want := range []string{
		"# Nghị định 112/2017/NĐ-CP về chứng thực",
		"CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM", // 前言不丢
		"Số: 112/2017/NĐ-CP",
		"Chương I QUY ĐỊNH CHUNG", // 章标题不丢
		"Điều 1. Phạm vi điều chỉnh",
		"Điều 2. Đối tượng áp dụng",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("md 缺 %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "<p") || strings.Contains(md, "  ") {
		t.Errorf("md 残留标签或连续空白:\n%s", md)
	}
}

func TestVNDetailPageInlineBody(t *testing.T) {
	initial := strings.Replace(vnInitialDocChunk, `"documentContent":"$L13"`,
		`"documentContent":`+vnJSONString(vnBodyHTML), 1)
	page := vnRSCPage(t, initial, vnLDChunk)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.BodySource != "inline" || !strings.Contains(d.Body, "CỘNG HÒA") {
		t.Errorf("内联正文: source=%q", d.BodySource)
	}
	if arts := d.Articles(); len(arts) != 2 || arts[1].No != "Điều 2. Đối tượng áp dụng" {
		t.Errorf("内联正文条文: %+v", arts)
	}
}

func TestVNDetailPageLDOnly(t *testing.T) {
	page := vnRSCPage(t, vnLDChunk)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "LD 标题兜底" || d.DocNum != "112/2017/NĐ-CP" || d.DocType != "Nghị định" {
		t.Errorf("ld 兜底元数据: %+v", d)
	}
	if d.IssueDate != "2017-10-06" || d.Agency != "Chính phủ" {
		t.Errorf("ld 日期/机关: %+v", d)
	}
	if d.LegislationForce != "PartiallyInForce" {
		t.Errorf("legalForce: %q", d.LegislationForce)
	}
	if d.Body != "" || d.BodySource != "absent" {
		t.Errorf("兜底页正文应缺席: %+v", d)
	}
	if len(d.Articles()) != 0 || VNDocHasArticles(d) {
		t.Error("兜底页不应有条文")
	}
}

func TestVNDetailPageNoPayloadError(t *testing.T) {
	page := vnRSCPage(t, `0:I["other",{"hello":1}]`)
	if _, err := ParseVNDetailPage([]byte(page)); err == nil {
		t.Fatal("initialDoc 与 ld+json 皆无时应报错（fail-closed）")
	}
}

func TestVNDetailPageBadDateBlank(t *testing.T) {
	initial := strings.Replace(vnInitialDocChunk, `"issueDate":"2017-10-06T00:00:00"`,
		`"issueDate":"06/10/2017"`, 1)
	initial = strings.Replace(initial, `"documentContent":"$L13"`,
		`"documentContent":`+vnJSONString(vnBodyHTML), 1)
	d, err := ParseVNDetailPage([]byte(vnRSCPage(t, initial)))
	if err != nil {
		t.Fatal(err)
	}
	if d.IssueDate != "" {
		t.Errorf("非法日期应置空: %q", d.IssueDate)
	}
	if d.EffFrom != "2017-11-25" {
		t.Errorf("合法日期不应受累: %q", d.EffFrom)
	}
}

// 实页形态（docs/sources-vn.md §7）：documentContent 是对象包装，content 值
// 是 flight 行引用 "$<hex>"（非 "$L<n>"），正文 HTML 在另一唯一 chunk。
func TestVNDetailPageObjectRowRef(t *testing.T) {
	initial := strings.Replace(vnInitialDocChunk,
		`"documentContent":"$L13"`,
		`"documentContent":{"id":"7251","title":null,"content":"$2b"}`, 1)
	page := vnRSCPage(t, initial, vnLDChunk, `1:I["flight","$2b"]`, vnBodyHTML)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.BodySource, "rowref:") || !strings.Contains(d.Body, "CỘNG HÒA") {
		t.Errorf("对象包装行引用应解引用到唯一正文 chunk: source=%q", d.BodySource)
	}
	if arts := d.Articles(); len(arts) == 0 {
		t.Errorf("解引用后应能切出条文: %+v", arts)
	}
}

func TestVNDetailPageObjectRowRefAmbiguousAbsent(t *testing.T) {
	// 行引用无法定位唯一正文 chunk = 仍 fail-closed absent，元数据保留。
	initial := strings.Replace(vnInitialDocChunk,
		`"documentContent":"$L13"`,
		`"documentContent":{"id":"7251","title":null,"content":"$2b"}`, 1)
	page := vnRSCPage(t, initial, vnLDChunk, vnBodyHTML, vnBodyHTML)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "" || d.BodySource != "absent" {
		t.Errorf("歧义行引用应 absent: source=%q", d.BodySource)
	}
	if d.DocNum == "" {
		t.Errorf("元数据不应受影响: %+v", d)
	}
}

func TestVNDetailPageRefAmbiguousAbsent(t *testing.T) {
	// 两个 chunk 都含 prov-article 标记 = 引用歧义，正文如实 absent，元数据保留。
	page := vnRSCPage(t, vnInitialDocChunk, vnLDChunk, vnBodyHTML, vnBodyHTML)
	d, err := ParseVNDetailPage([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "" || d.BodySource != "absent" {
		t.Errorf("歧义引用应 absent: source=%q", d.BodySource)
	}
	if d.DocNum == "" || d.LegislationForce == "" {
		t.Errorf("正文解析失败不得牵连元数据: %+v", d)
	}
}

func TestVNDetailPageNoArticlesWholeText(t *testing.T) {
	body := `<div><p>CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM</p><p>Quyết định cá nhân không có điều.</p></div>`
	initial := strings.Replace(vnInitialDocChunk, `"documentContent":"$L13"`,
		`"documentContent":`+vnJSONString(body), 1)
	d, err := ParseVNDetailPage([]byte(vnRSCPage(t, initial)))
	if err != nil {
		t.Fatal(err)
	}
	if arts := d.Articles(); len(arts) != 0 {
		t.Errorf("无 prov-article 不应有条文: %+v", arts)
	}
	if VNDocHasArticles(d) {
		t.Error("HasArticles 应为 false（WholeTextMode 由调用方判定）")
	}
	md := VNDocMD(d)
	if !strings.Contains(md, "CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM") {
		t.Errorf("全文层仍须保留前言: %q", md)
	}
}

// vnJSONString 把字符串编码成 JSON 字面量（拼进 initialDoc 样例用）。
func vnJSONString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}
