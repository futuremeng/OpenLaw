package ingest

// nmpa_test.go NMPA 通道离线入库层测试（合成 fixture，tmp 目录，全部离线，禁网络）。
// 依据 docs/sources-nmpa.md §4 拍板（全生命周期：征求意见稿→现行→已废止均收，
// 政策解读也收）与 §5 通道方案（browser 层留证，本层只读 incoming/nmpa/<section>/
// <slug>.html.gz）。详情页夹具按实查形态：<title> 带站点后缀、meta 表 tr 行
// （索引号/主题分类/发布日期，ggtg 无 meta 表）、正文容器 div class="text"。

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// ---- 夹具 ----

// nmpaFill 通用正文段（保证正文容器 ≥50 字门禁；正文「第X条」在引文类正文中出现
// 属预期，由 WholeTextMode/Force 承载）。
const nmpaFill = "根据《中华人民共和国药品管理法》《中华人民共和国疫苗管理法》有关规定，" +
	"为进一步加强药品全生命周期监管，切实维护公众用药安全，现就有关事项公告如下。"

// nmpaPage 合成详情页 HTML：title 带站点后缀；meta 行可选；正文容器 div.text。
func nmpaPage(title string, meta [][2]string, body string) string {
	var b strings.Builder
	b.WriteString("<html><head><title>" + title + " - 国家药品监督管理局</title></head><body>")
	if len(meta) > 0 {
		b.WriteString(`<table class="xxgk_table">`)
		for _, kv := range meta {
			b.WriteString("<tr><td>" + kv[0] + "</td><td>" + kv[1] + "</td></tr>")
		}
		b.WriteString("</table>")
	}
	b.WriteString(`<div class="text">` + body + `</div></body></html>`)
	return b.String()
}

// nmpaWriteGz 写 <dataDir>/incoming/nmpa/<section>/<slug>.html.gz。
func nmpaWriteGz(t *testing.T, dir, section, slug, html string) {
	t.Helper()
	p := filepath.Join(dir, "incoming", "nmpa", section, slug+".html.gz")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(html)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// nmpaOpenDB 临时目录库。
func nmpaOpenDB(t *testing.T, dir string) *store.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// nmpaFixtures 主夹具：六件（规范性文件 / ggtg 明示生效 / ggtg 自发布推断 /
// 征求意见稿 / 已废止带日期（关于废止标题）/ 已废止不带日期）。
func nmpaFixtures(t *testing.T, dir string) {
	t.Helper()
	nmpaWriteGz(t, dir, "xzhgfxwj", "20261201102446001", nmpaPage(
		"国家药监局关于加强中药品种保护工作的公告",
		[][2]string{{"索引号", "FGWJ-2026-10077"}, {"主题分类", "法规文件 / 规范性文件"}, {"发布日期", "2026-09-20"}},
		"<p>"+nmpaFill+"</p>"+
			"<p>国药监药注〔2026〕15号</p>"+
			"<p>发布时间：2026-09-20</p>"+
			"<p>本公告自2026年10月1日起施行。</p>"+
			"<p>国家药监局综合司</p><p>2026年9月20日</p>"))
	nmpaWriteGz(t, dir, "ggtg", "20261201102446002", nmpaPage(
		"国家药监局关于药品注册检验有关事项的公告（2025年第120号）", nil,
		"<p>"+nmpaFill+"</p>"+
			"<p>发布时间：2025-12-01</p>"+
			"<p>本公告自2026年1月1日起施行。</p>"))
	nmpaWriteGz(t, dir, "ggtg", "20261201102446003", nmpaPage(
		"国家药监局关于优化化妆品备案管理的公告（2025年第118号）", nil,
		"<p>"+nmpaFill+"</p>"+
			"<p>发布时间：2025-11-01</p>"+
			"<p>本公告自发布之日起施行。</p>"))
	nmpaWriteGz(t, dir, "zhqyj", "20261201102446004", nmpaPage(
		"国家药监局综合司公开征求《药品追溯码编码要求》意见",
		[][2]string{{"索引号", "ZHQYJ-2026-10001"}, {"主题分类", "征求意见稿"}, {"发布日期", "2026-08-01"}},
		"<p>"+nmpaFill+"</p>"+
			"<p>意见反馈截止日期：2026年9月10日。</p>"+
			"<p>国家药监局综合司</p>"))
	nmpaWriteGz(t, dir, "xzhgfxwj", "20261201102446005", nmpaPage(
		"国家药监局关于废止部分规范性文件的公告",
		[][2]string{{"索引号", "FGWJ-2024-10005"}, {"发布日期", "2024-01-01"}},
		"<p>"+nmpaFill+"</p>"+
			"<p>第一条 《药品注册管理办法》（国药监法〔2020〕1号）等文件已废止。</p>"+
			"<p>第二条 相关配套文件自2025年12月31日起废止。</p>"+
			"<p>国家药监局综合司</p><p>2024年1月5日</p>"))
	nmpaWriteGz(t, dir, "xzhgfxwj", "20261201102446006", nmpaPage(
		"国家药监局关于加强上市后监管工作的公告",
		[][2]string{{"发布日期", "2026-05-01"}},
		"<p>"+nmpaFill+"</p><p>本公告所列两个附件文件已废止。</p>"))
}

// ---- 断言助手 ----

func nmpaQueryStr(t *testing.T, db *store.DB, query string, args ...any) string {
	t.Helper()
	var s string
	if err := db.QueryRow(query, args...).Scan(&s); err != nil {
		t.Fatalf("查询失败 %q: %v", query, err)
	}
	return s
}

// nmpaProv 读 provenance/<doc_id>.json。
func nmpaProv(t *testing.T, dir, docID string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "provenance", docID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var p map[string]any
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func nmpaNotes(t *testing.T, dir, docID string) string {
	t.Helper()
	n, _ := nmpaProv(t, dir, docID)["notes"].(string)
	return n
}

func nmpaInferred(t *testing.T, dir, docID string) bool {
	t.Helper()
	v, _ := nmpaProv(t, dir, docID)["effective_date_inferred"].(bool)
	return v
}

// nmpaCheckIdentity 台账恒等式：Files == Imported + Skipped + Failed + dry_run。
func nmpaCheckIdentity(t *testing.T, rep *NMPAIngestReport) {
	t.Helper()
	if got := rep.Imported + rep.Skipped + rep.Failed + rep.Counts["dry_run"]; got != rep.Files {
		t.Fatalf("台账恒等式不成立：Files=%d 但 Imported+Skipped+Failed+dry=%d（counts=%v）", rep.Files, got, rep.Counts)
	}
	if rep.Pages != rep.Files {
		t.Errorf("Pages(%d) 应等于 Files(%d)", rep.Pages, rep.Files)
	}
	if rep.Failed != len(rep.FailedItems) {
		t.Errorf("Failed(%d) 应等于 len(FailedItems)(%d)", rep.Failed, len(rep.FailedItems))
	}
}

// ---- 测试 ----

// 规范性文件：主题分类自署与栏目一致 → 入库 pending，明示施行日非推断，
// Notes 含栏目口径、详情自署、文号、索引号、留证路径。
func TestNMPAIngestNormativeFile(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	nmpaCheckIdentity(t, rep)
	if rep.Imported != 6 || rep.Failed != 0 {
		t.Fatalf("应 6 件全部入库，得 imported=%d failed=%d counts=%v items=%v failed_items=%v", rep.Imported, rep.Failed, rep.Counts, rep.Items, rep.FailedItems)
	}
	docID := "nmpa_20261201102446001"

	if got := nmpaQueryStr(t, db, `SELECT COALESCE(effect_level,'')||'|'||COALESCE(jurisdiction,'') FROM law WHERE law_id=?`, docID); got != "规范性文件|CN" {
		t.Errorf("层级/法域应为 规范性文件|CN，得 %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT name FROM law WHERE law_id=?`, docID); got != "国家药监局关于加强中药品种保护工作的公告" {
		t.Errorf("<title> 站点后缀未清理或取名错误: %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT issuer FROM law WHERE law_id=?`, docID); got != "国家药监局综合司" {
		t.Errorf("落款机关应为综合司，得 %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT confirm_status||'|'||publish_date||'|'||COALESCE(source_type,'') FROM document WHERE doc_id=?`, docID); got != "pending|2026-09-20|"+nmpaSourceType {
		t.Errorf("document 字段异常（pending 人工闸口/公布日/来源类型）: %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT effective_date||'|'||COALESCE(expire_date,'') FROM law_version WHERE doc_id=?`, docID); got != "2026-10-01|" {
		t.Errorf("明示施行日应非推断入库且未失效，得 %q", got)
	}
	if nmpaInferred(t, dir, docID) {
		t.Error("明示「自2026年10月1日起施行」不得打标 inferred")
	}
	notes := nmpaNotes(t, dir, docID)
	for _, want := range []string{
		"栏目 xzhgfxwj", // 栏目自署口径
		"详情自署主题分类「法规文件 / 规范性文件」", // 详情自署
		"文号：国药监药注〔2026〕15号",
		"索引号：FGWJ-2026-10077",
		`留证 incoming` + string(filepath.Separator) + "nmpa" + string(filepath.Separator) + "xzhgfxwj" + string(filepath.Separator) + docID[5:] + ".html.gz",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("Notes 缺 %q，全文：%s", want, notes)
		}
	}
}

// 公告通告：详情无 meta 表（实查形态）→ 层级按栏目自署口径，Notes 如实注明。
func TestNMPAIngestGGTGNoMeta(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	if _, err := RunNMPAIngest(dir, db, NMPAIngestOptions{Section: "ggtg"}); err != nil {
		t.Fatal(err)
	}
	docID := "nmpa_20261201102446003"
	if got := nmpaQueryStr(t, db, `SELECT COALESCE(effect_level,'') FROM law WHERE law_id=?`, docID); got != "公告通告" {
		t.Errorf("ggtg 栏目默认层级应为公告通告，得 %q", got)
	}
	notes := nmpaNotes(t, dir, docID)
	for _, want := range []string{"层级「公告通告」按栏目自署口径（栏目 ggtg）", "索引号：未载（详情无 meta 表）", "自发布之日起"} {
		if !strings.Contains(notes, want) {
			t.Errorf("Notes 缺 %q，全文：%s", want, notes)
		}
	}
}

// ggtg 生效日两形态：「自2026年1月1日起施行」明示（inferred=false）vs
// 「自发布之日起施行」推断（eff=publish，inferred=true）。
func TestNMPAIngestExplicitVsInferredEffective(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	if _, err := RunNMPAIngest(dir, db, NMPAIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	explicit, inferred := "nmpa_20261201102446002", "nmpa_20261201102446003"
	if got := nmpaQueryStr(t, db, `SELECT effective_date FROM law_version WHERE doc_id=?`, explicit); got != "2026-01-01" {
		t.Errorf("明示施行日应入库为 2026-01-01，得 %q", got)
	}
	if nmpaInferred(t, dir, explicit) {
		t.Error("明示施行日不得打标 effective_date_inferred")
	}
	if got := nmpaQueryStr(t, db, `SELECT effective_date FROM law_version WHERE doc_id=?`, inferred); got != "2025-11-01" {
		t.Errorf("「自发布之日起施行」生效日应=publish 2025-11-01，得 %q", got)
	}
	if !nmpaInferred(t, dir, inferred) {
		t.Error("自发布之日起施行必须打标 effective_date_inferred")
	}
}

// 征求意见稿：层级征求意见稿、截止照录、沿革组关联声明待人工。
func TestNMPAIngestZHQYJ(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	if _, err := RunNMPAIngest(dir, db, NMPAIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	docID := "nmpa_20261201102446004"
	if got := nmpaQueryStr(t, db, `SELECT COALESCE(effect_level,'') FROM law WHERE law_id=?`, docID); got != "征求意见稿" {
		t.Errorf("层级应为征求意见稿，得 %q", got)
	}
	if !nmpaInferred(t, dir, docID) {
		t.Error("征求意见稿无施行日标注，生效日应按公布日推断并声明")
	}
	notes := nmpaNotes(t, dir, docID)
	for _, want := range []string{"意见反馈截止日期：2026年9月10日", "沿革组关联后续正式版待人工", "group_code 不写"} {
		if !strings.Contains(notes, want) {
			t.Errorf("Notes 缺 %q，全文：%s", want, notes)
		}
	}
}

// samr 外链页解析（2026-12-09 实查，host 白名单 a 案）：散落 <p> 元素，
// gztitle 标题 / gztz 令号线照录 / gzpub 自署机关 / 发布时间入 PubMeta。
func TestNMPAIngestSAMRExternal(t *testing.T) {
	dir := t.TempDir()
	slug := "05faaaa77ab2a47b" // sha256 兑底形态（samr URL 尾部 art_<32hex>）
	body := "第一条" + strings.Repeat("为了加强医疗器械生产监督管理，规范生产活动。", 4)
	html := `<html><head><title>医疗器械生产监督管理办法</title></head><body>` +
		`<div class="gzpub">国家市场监督管理总局发布</div>` +
		`<li class="Three_xilan_04">发布时间：2022-03-22 03:27&nbsp;&nbsp;来源：法规司</li>` +
		`<p class="gztitle">医疗器械生产监督管理办法</p>` +
		`<p class="gztz">（2022年3月10日国家市场监督管理总局令第53号公布 自2022年5月1日起施行）</p>` +
		`<p align="justify"><font face="黑体">` + body + `</font></p>` +
		`<div class="gzbluebotline">&nbsp;</div><div class="gzpub">国家市场监督管理总局发布</div>` +
		`</body></html>`
	nmpaWriteGz(t, dir, "nbmgzh", slug, html)
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{Section: "nbmgzh"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Failed != 0 {
		t.Fatalf("应 1 件入库，得 imported=%d failed=%d items=%v failed=%v", rep.Imported, rep.Failed, rep.Items, rep.FailedItems)
	}
	docID := "nmpa_" + slug
	if got := nmpaQueryStr(t, db, `SELECT name||'|'||issuer||'|'||effect_level FROM law WHERE law_id=?`, docID); got != "医疗器械生产监督管理办法|国家市场监督管理总局|部门规章" {
		t.Errorf("标题/机关（gzpub 照录）/层级异常: %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT publish_date FROM document WHERE doc_id=?`, docID); got != "2022-03-22" {
		t.Errorf("公布日（发布时间）异常: %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT effective_date FROM law_version WHERE doc_id=?`, docID); got != "2022-05-01" {
		t.Errorf("施行日（gztz 照录）异常: %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM article WHERE doc_id=?`, docID); got != "1" {
		t.Errorf("全文应成节，得 %q", got)
	}
	notes := nmpaNotes(t, dir, docID)
	if !strings.Contains(notes, "samr.gov.cn 外链") || !strings.Contains(notes, "总局令第53号") {
		t.Errorf("Notes 缺外链来源/令号照录，全文：%s", notes)
	}
}

// 已废止也收（拍板 2）：带日期落 ExpireDate；不带日期仅 Notes 标注、ExpireDate 留空。
// 「关于废止…」标题正文「第X条」为引文 → WholeTextForce，全文即一节（条文恰 1 条）。
// 标题脏 HTML 清洗（2026-12-08 nbmgzh 实查）：站内 <title> 自带转义标签
// （废止件标记 &lt;font...&gt;），先解实体再剥标签，照录可见文字。
func TestNMPAIngestTitleDirtyHTML(t *testing.T) {
	dir := t.TempDir()
	slug := "20040204010101393"
	title := `《药品经营许可证管理办法》（局令第6号）&lt;font color=red&gt;(废止)&lt;/font&gt;`
	html := nmpaPage(title, [][2]string{{"发布日期", "2004-02-04"}}, nmpaFill)
	nmpaWriteGz(t, dir, "nbmgzh", slug, html)
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{Section: "nbmgzh"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Failed != 0 {
		t.Fatalf("应 1 件入库，得 imported=%d failed=%d", rep.Imported, rep.Failed)
	}
	got := nmpaQueryStr(t, db, `SELECT name FROM law WHERE law_id=?`, "nmpa_"+slug)
	if got != "《药品经营许可证管理办法》（局令第6号）(废止)" {
		t.Errorf("标题应照录可见文字（去转义标签），得 %q", got)
	}
}

func TestNMPAIngestRepealed(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	if _, err := RunNMPAIngest(dir, db, NMPAIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	dated, undated := "nmpa_20261201102446005", "nmpa_20261201102446006"
	if got := nmpaQueryStr(t, db, `SELECT COALESCE(expire_date,'') FROM law_version WHERE doc_id=?`, dated); got != "2025-12-31" {
		t.Errorf("明示废止日应落 ExpireDate，得 %q", got)
	}
	if got := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM article WHERE doc_id=?`, dated); got != "1" {
		t.Errorf("关于废止类标题应 WholeTextForce 全文即一节（含第X条引文仍恰 1 条），得 %q", got)
	}
	notesD := nmpaNotes(t, dir, dated)
	if !strings.Contains(notesD, "来源自署已废止，废止日照录：自2025年12月31日起废止") {
		t.Errorf("Notes 缺废止日照录，全文：%s", notesD)
	}
	if got := nmpaQueryStr(t, db, `SELECT COALESCE(expire_date,'') FROM law_version WHERE doc_id=?`, undated); got != "" {
		t.Errorf("无日期废止不得造数，ExpireDate 应留空，得 %q", got)
	}
	if notes := nmpaNotes(t, dir, undated); !strings.Contains(notes, "来源自署已废止，废止日期缺失") {
		t.Errorf("Notes 缺废止日期缺失标注，全文：%s", notes)
	}
}

// skip_no_date：meta 无、发布时间无、落款无 → 转人工不入库，绝不推断造数。
func TestNMPAIngestSkipNoDate(t *testing.T) {
	dir := t.TempDir()
	nmpaWriteGz(t, dir, "xzhgfxwj", "20261201102446007", nmpaPage(
		"国家药监局关于开展专项检查的公告", nil,
		"<p>"+nmpaFill+"</p><p>有关单位应当按要求开展自查整改并报送情况。</p>"))
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	nmpaCheckIdentity(t, rep)
	if rep.Imported != 0 || rep.Skipped != 1 || rep.Counts["skip_no_date"] != 1 {
		t.Fatalf("应 skip_no_date 转人工，得 imported=%d skipped=%d counts=%v", rep.Imported, rep.Skipped, rep.Counts)
	}
	if len(rep.Items) != 1 || !strings.Contains(rep.Items[0].Reason, "转人工") {
		t.Errorf("明细应给出转人工原因：%v", rep.Items)
	}
	if n := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM document WHERE doc_id LIKE 'nmpa_%'`); n != "0" {
		t.Errorf("不得入库，得 %s 行", n)
	}
}

// fail-closed：八码之外的栏目目录逐件转人工不入库；文件名非 slug 形态转人工；
// Section 选项不在八码内直接报错。
func TestNMPAIngestFailClosed(t *testing.T) {
	dir := t.TempDir()
	nmpaWriteGz(t, dir, "xzhgfxwj", "20261201102446001", nmpaPage(
		"国家药监局关于加强中药品种保护工作的公告",
		[][2]string{{"发布日期", "2026-09-20"}},
		"<p>"+nmpaFill+"</p><p>本公告自发布之日起施行。</p>"))
	nmpaWriteGz(t, dir, "xzhgfxwj", "notes", nmpaPage("非 slug 形态件", nil, "<p>"+nmpaFill+"</p>"))
	nmpaWriteGz(t, dir, "lvyou", "20261201102446009", nmpaPage("未知栏目件", nil, "<p>"+nmpaFill+"</p>"))
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	nmpaCheckIdentity(t, rep)
	if rep.Imported != 1 || rep.Failed != 2 {
		t.Fatalf("应 1 入库 2 转人工，得 imported=%d failed=%d counts=%v", rep.Imported, rep.Failed, rep.Counts)
	}
	joined := rep.FailedItems[0].Reason + "|" + rep.FailedItems[1].Reason
	for _, want := range []string{"未知栏目目录", "非 slug 形态"} {
		if !strings.Contains(joined, want) {
			t.Errorf("转人工原因缺 %q：%s", want, joined)
		}
	}
	if n := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM document WHERE doc_id='nmpa_20261201102446009'`); n != "0" {
		t.Errorf("未知栏目不得入库，得 %s 行", n)
	}
	if _, err := RunNMPAIngest(dir, db, NMPAIngestOptions{Section: "lvyou"}); err == nil {
		t.Error("未知 Section 应报错")
	}
}

// 幂等：重跑 document 已有 nmpa_ 行即 skip_dup_db，不重复入库。
func TestNMPAIngestIdempotent(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	first, err := RunNMPAIngest(dir, db, NMPAIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := RunNMPAIngest(dir, db, NMPAIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	nmpaCheckIdentity(t, second)
	if first.Imported != 6 || second.Imported != 0 || second.Counts["skip_dup_db"] != 6 {
		t.Fatalf("重跑应全部 skip_dup_db，得 first=%+v second imported=%d counts=%v", first, second.Imported, second.Counts)
	}
	if n := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM document WHERE doc_id LIKE 'nmpa_%'`); n != "6" {
		t.Errorf("重跑不得重复入库，得 %s 行", n)
	}
}

// DryRun 恒等式：files = imported + skipped + failed + dry，不写库。
func TestNMPAIngestDryRun(t *testing.T) {
	dir := t.TempDir()
	nmpaFixtures(t, dir)
	db := nmpaOpenDB(t, dir)
	rep, err := RunNMPAIngest(dir, db, NMPAIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	nmpaCheckIdentity(t, rep)
	if rep.Files != 6 || rep.Imported != 0 || rep.Skipped != 0 || rep.Failed != 0 || rep.Counts["dry_run"] != 6 {
		t.Fatalf("DryRun 应全部计入 dry_run 桶，得 %+v", rep)
	}
	if n := nmpaQueryStr(t, db, `SELECT COUNT(*)||'' FROM document WHERE doc_id LIKE 'nmpa_%'`); n != "0" {
		t.Errorf("DryRun 不得写库，得 %s 行", n)
	}
	if _, err := os.Stat(filepath.Join(dir, "provenance")); err == nil {
		t.Error("DryRun 不得写溯源文件")
	}
}

// 对齐门禁：NMPASectionLevels 全部层级值必须法域可判（CN）且列入
// nationalEffectLevels（中央机关栏目自署，不进地域列，docs/sources-nmpa.md §4）。
func TestNMPASectionLevelsAlignment(t *testing.T) {
	if len(NMPASectionLevels) != 9 {
		t.Fatalf("九栏目应为 9 项，得 %d", len(NMPASectionLevels))
	}
	for code, level := range NMPASectionLevels {
		if got := DeriveJurisdiction(level); got != "CN" {
			t.Errorf("栏目 %s → 层级 %q 法域应为 CN，得 %q", code, level, got)
		}
		if !nationalEffectLevels[level] {
			t.Errorf("栏目 %s → 层级 %q 应列入 nationalEffectLevels", code, level)
		}
	}
}
