package ingest

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// hk_test.go HK 通道测试（httptest + 合成 fixture，全部离线，不依赖真实 bulk 包）。
// 形态依据 docs/sources-hk.md §4 实查：清单 DataSet 字段包一层 DataResource；zip 条目名
// 用反斜杠；instruments 包目录与文件名均剥 cap_ 前缀；I 类文件名日期段为连字符占位。
// 限速纪律同 twmoj_test.go：每客户端首次请求不触发等待，夹具控制在 ≤2 次下载。

// hkXMLCap1 主法例样本（ordinance 根）：meta/dc、part、section 边界、无编号 section、
// 表、schedule、editorialNote（应丢弃）与 sourceNote（应保留）。
const hkXMLCap1 = `<?xml version="1.0" encoding="UTF-8"?>
<ordinance xmlns="http://www.xml.gov.hk/schemas/hklm/1.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
<meta>
<docName>cap1</docName><docType>ordinance</docType><docNumber>1</docNumber>
<docStatus>In effect</docStatus>
<dc:identifier>/hk/cap1!zh-Hant-HK</dc:identifier>
<dc:date>2026-07-31</dc:date>
<dc:language>zh-Hant-HK</dc:language>
<dc:publisher>DoJ</dc:publisher>
</meta>
<main>
<longTitle>本條例旨在綜合與釋義及通則有關的法律。</longTitle>
<commencementNote><ref>1990年6月1日生效（注记应丢弃）</ref></commencementNote>
<sourceNote>（1989年第38號）</sourceNote>
<part>
<num>第I部</num>
<heading>導言</heading>
<section id="X1" name="s1" status="operational"><num value="1">1.</num><heading>簡稱</heading><content>本條例可引稱為<shortTitle>《釋義及通則條例》</shortTitle>。<editorialNote><ref>編輯注記文本應丟棄</ref></editorialNote><sourceNote>（2019年第6號第2條）</sourceNote></content></section>
<section id="X2"><content>無編號條文文本。</content></section>
<section id="X3" name="s2"><num value="2">2.</num><heading>適用範圍</heading><content><table><row><cell>甲</cell><cell>乙</cell></row><row><cell>丙</cell><cell>丁</cell></row></table></content></section>
</part>
<schedule id="S1" name="sch1"><num value="1">1</num><heading>附表標題</heading><text>　附表全文內容。</text></schedule>
</main>
</ordinance>`

// hkXMLCapDup 重复号样本：正文同号兑底补注；附表内 section 作用域标号「附表1第N條」；
// s0 分节 marker 节不开条目；附表内未编号节并入当前条目；正文空 s0 marker 节不出条目；
// 印刷 num value="0" 照录为第0條。
const hkXMLCapDup = `<?xml version="1.0" encoding="UTF-8"?>
<ordinance xmlns="http://www.xml.gov.hk/schemas/hklm/1.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
<meta><docName>capdup</docName><docType>ordinance</docType><docNumber>DUP</docNumber></meta>
<main>
<section id="D1" name="s1"><num value="1">1.</num><heading>正文一</heading><content>正文一。</content></section>
<section id="D2" name="s1"><num value="1">1.</num><content>正文一重复（原样如此）。</content></section>
<section id="D3" name="s0"></section>
<section id="D4" name="s0"><num value="0">0.</num><content>印刷第0條照录。</content></section>
<schedule id="DS" name="sch1"><num value="1">1</num><heading>附表標題</heading><leadIn>就附表而言 ——</leadIn>
<section id="DB1" name="s0"><content><marker role="section-break"></marker></content></section>
<section id="DS1" name="s1"><num value="1">1.</num><content>附表第一款。</content></section>
<section id="DS2"><content>附表内未编号文本。</content></section>
<section id="DB2" name="s0"><content><marker role="section-break"></marker></content></section>
<section id="DS3" name="s2"><num value="2">2.</num><content>附表第二款。</content></section>
</schedule>
</main>
</ordinance>`

func TestParseHKChapterXMLDupNos(t *testing.T) {
	p, err := ParseHKChapterXML([]byte(hkXMLCapDup))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	want := []string{"第1條", "第1條（2）", "第0條", "附表1", "附表1第1條", "附表1第2條"}
	if len(p.Articles) != len(want) {
		t.Fatalf("条目数失真: %+v", p.Articles)
	}
	for i, w := range want {
		if p.Articles[i].No != w {
			t.Errorf("条目 %d 编号失真: got %q want %q", i, p.Articles[i].No, w)
		}
	}
	if !strings.Contains(p.Articles[4].Content, "附表内未编号文本") {
		t.Errorf("附表内未编号节应并入当前条目: %q", p.Articles[4].Content)
	}
	if !strings.Contains(p.Articles[2].Content, "印刷第0條照录") {
		t.Errorf("印刷第0條内容失真: %q", p.Articles[2].Content)
	}
	for _, a := range p.Articles {
		if a.No == "" {
			t.Errorf("不应产生空号条目: %+v", a)
		}
		if a.No == "第0條" && !strings.Contains(a.Content, "印刷") {
			t.Errorf("s0 结构 marker 不应产出第0條: %q", a.Content)
		}
	}
	if len(p.DupNos) != 1 || p.DupNos[0] != "第1條（2）" {
		t.Errorf("DupNos 应如实记录补注: %v", p.DupNos)
	}
}

// hkXMLCapS0 正文 s0 marker 样本：空 s0 不出条目（123n 形态）；带 leadIn 内容的 s0
// 按皆缺原则落空号条目（116b 决议形态）。
const hkXMLCapS0 = `<?xml version="1.0" encoding="UTF-8"?>
<ordinance xmlns="http://www.xml.gov.hk/schemas/hklm/1.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
<meta><docName>caps0</docName><docType>ordinance</docType><docNumber>S0</docNumber></meta>
<main>
<section id="T1" name="s0"></section>
<section id="T2"><content>正文首條。</content></section>
<section id="T3" name="s0"><leadIn>在某條例行使权力下，<b>议决</b>由1979年4月1日起——</leadIn><paragraph><num value="1">(1)</num><content>撤销某决议。</content></paragraph></section>
<section id="T4" name="s0"></section>
</main>
</ordinance>`

func TestParseHKChapterXMLS0Marker(t *testing.T) {
	p, err := ParseHKChapterXML([]byte(hkXMLCapS0))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	want := []string{"", "（未编号 2）"} // 空号×2：无编号首條（皆缺）+ s0 带内容决议（皆缺）；
	// 同号空号相撞由 flushArticle 兑底补注并记入 DupNos（UNIQUE(version_id, article_no)）。
	if len(p.Articles) != len(want) {
		t.Fatalf("条目数失真（s0 空节不应出条目）: %+v", p.Articles)
	}
	for i, w := range want {
		if p.Articles[i].No != w {
			t.Errorf("条目 %d 编号失真: got %q want %q", i, p.Articles[i].No, w)
		}
	}
	if len(p.DupNos) != 1 || p.DupNos[0] != "（未编号 2）" {
		t.Errorf("DupNos 应如实记录空号兑底补注: %v", p.DupNos)
	}
	if !strings.Contains(p.Articles[1].Content, "议决") || !strings.Contains(p.Articles[1].Content, "撤销某决议") {
		t.Errorf("s0 带内容节应落空号条目并保留 leadIn 正文: %q", p.Articles[1].Content)
	}
	for _, a := range p.Articles {
		if a.No == "第0條" {
			t.Errorf("s0 结构 marker 不应产出第0條: %q", a.Content)
		}
	}
}

// hkXMLLawDoc 文件类样本（lawDoc 根，I 类）。
const hkXMLLawDoc = `<?xml version="1.0" encoding="UTF-8"?>
<lawDoc xmlns="http://www.xml.gov.hk/schemas/hklm/1.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
<meta><docName>capA1</docName><docType>lawDoc</docType><docNumber>A1</docNumber>
<docStatus>No longer in effect</docStatus><dc:date>1982-12-04</dc:date></meta>
<main><docTitle>中華人民共和國憲法</docTitle>
<section name="s1"><num value="1">1.</num><heading>序言</heading><content>序言文本。</content></section>
</main></lawDoc>`

// hkBuildZip 合成 zip：条目名逐字保留（含反斜杠）。
func hkBuildZip(t *testing.T, entries [][2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		fw, err := zw.Create(e[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(e[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func hkSHA(b []byte) (string, int64) {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), int64(len(b))
}

// hkListJSON 合成清单：6 章覆盖 ok_inferred×2、skip_no_zip、skip_no_entry、skip_no_meta×2。
// DataResourceUrl 的 host 一律不被信任（endpointFrom 重组），保留真实形态即可。
func hkListJSON(shaLeg string, szLeg int64, shaI string, szI int64) string {
	return fmt.Sprintf(`{
 "UpdatedDateTime": "2026-11-29T08:00:00",
 "lang": "zh-Hant", "pointOfTime": "c", "legislationType": "ALL",
 "DataSet": [
  {"DataResource": {"url": "https://resource.data.one.gov.hk/doj/data/test_leg.zip",
    "LegislationType": "LEG", "fileSize": %d, "sha256": "%s"}},
  {"DataResource": {"url": "https://resource.data.one.gov.hk/doj/data/test_instr.zip",
    "LegislationType": "INSTRUMENTS", "fileSize": %d, "sha256": "%s"}}
 ],
 "Chapter": [
  {"CapNo": "1", "CapNoDisplay": "Cap. 1", "ChapterTitleTraditionalChinese": "《釋義及通則條例》",
   "LegislationType": "O", "Version": [{"VersionDate": {"statusCategory": "InEffect",
     "value": "2026-07-31T00:00:00"},
    "DataResourceUrl": "https://resource.data.one.gov.hk/doj/data/test_leg.zip",
    "FileLocation": "cap_1_zh-Hant_c", "FileName": "cap_1_----_zh-Hant_c.xml",
    "Web": "https://architecture.elegislation.gov.hk/x1"}]},
  {"CapNo": "A1", "CapNoDisplay": "Cap. A1", "ChapterTitleTraditionalChinese": "《中華人民共和國憲法》",
   "LegislationType": "I", "Version": [{"VersionDate": {"statusCategory": "NoLongerInEffect",
     "value": "1982-12-04T00:00:00"},
    "DataResourceUrl": "https://resource.data.one.gov.hk/doj/data/test_instr.zip",
    "FileLocation": "cap_A1_zh-Hant_c", "FileName": "cap_A1_--------------_zh-Hant_c.xml",
    "Web": ""}]},
  {"CapNo": "B7", "CapNoDisplay": "Cap. B7", "ChapterTitleTraditionalChinese": "《缺包條例》",
   "LegislationType": "S", "Version": [{"VersionDate": {"statusCategory": "InEffect",
     "value": "1990-06-01T00:00:00"},
    "DataResourceUrl": "https://resource.data.one.gov.hk/doj/data/missing.zip",
    "FileLocation": "cap_B7_zh-Hant_c", "FileName": "x.xml", "Web": ""}]},
  {"CapNo": "C2", "CapNoDisplay": "Cap. C2", "ChapterTitleTraditionalChinese": "《缺条目條例》",
   "LegislationType": "S", "Version": [{"VersionDate": {"statusCategory": "InEffect",
     "value": "2000-01-01T00:00:00"},
    "DataResourceUrl": "https://resource.data.one.gov.hk/doj/data/test_leg.zip",
    "FileLocation": "cap_C2_zh-Hant_c", "FileName": "cap_C2_----_zh-Hant_c.xml", "Web": ""}]},
  {"CapNo": "D3", "CapNoDisplay": "Cap. D3", "ChapterTitleTraditionalChinese": "《枚举外條例》",
   "LegislationType": "X", "Version": [{"VersionDate": {"statusCategory": "InEffect",
     "value": "2001-01-01T00:00:00"},
    "DataResourceUrl": "", "FileLocation": "", "FileName": "", "Web": ""}]},
  {"CapNo": "1-x", "CapNoDisplay": "Cap. 1-x", "ChapterTitleTraditionalChinese": "《异形条例》",
   "LegislationType": "O", "Version": [{"VersionDate": {"statusCategory": "InEffect",
     "value": "2002-01-01T00:00:00"},
    "DataResourceUrl": "", "FileLocation": "", "FileName": "", "Web": ""}]}
 ]}`, szLeg, shaLeg, szI, shaI)
}

// hkFixtureZips 两个测试 zip：LEG 用精确反斜杠条目名；INSTRUMENTS 剥 cap_ 前缀。
func hkFixtureZips(t *testing.T) (leg, instr []byte) {
	t.Helper()
	leg = hkBuildZip(t, [][2]string{{`cap_1_zh-Hant_c\cap_1_----_zh-Hant_c.xml`, hkXMLCap1}})
	instr = hkBuildZip(t, [][2]string{{`A1_zh-Hant_c\A1_--------------_zh-Hant_c.xml`, hkXMLLawDoc}})
	return
}

// hkSetupDir 落盘留证清单 + zip 于 incoming/hk。
func hkSetupDir(t *testing.T, listJSON string, zips map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	hkDir := filepath.Join(dir, "incoming", "hk")
	if err := os.MkdirAll(hkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hkDir, HKListEvidence), []byte(listJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, b := range zips {
		if err := os.WriteFile(filepath.Join(hkDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func hkOpenDB(t *testing.T, dir string) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ---- 清单核验 ----

func TestHKListLoadAndDrift(t *testing.T) {
	leg, instr := hkFixtureZips(t)
	shaL, szL := hkSHA(leg)
	shaI, szI := hkSHA(instr)
	l, err := LoadHKList([]byte(hkListJSON(shaL, szL, shaI, szI)))
	if err != nil {
		t.Fatalf("夹具清单应通过核验: %v", err)
	}
	if len(l.Chapter) != 6 {
		t.Fatalf("章数失真: %d", len(l.Chapter))
	}
	// DataResource 包装层必须解开（JSON 实证多一层）。
	if !strings.HasPrefix(l.DataSet[0].DataResource.URL, "https://resource.data.one.gov.hk/") ||
		l.DataSet[0].DataResource.FileSize != szL ||
		!strings.EqualFold(l.DataSet[0].DataResource.SHA256, shaL) {
		t.Errorf("DataSet.DataResource 解析失真: %+v", l.DataSet[0])
	}
	drifts := []string{
		`{"lang":"zh-Hant","pointOfTime":"p","legislationType":"ALL","Chapter":[{"CapNo":"1","Version":[{}]}]}`,
		`{"lang":"zh-Hans","pointOfTime":"c","legislationType":"ALL","Chapter":[{"CapNo":"1","Version":[{}]}]}`,
		`{"lang":"zh-Hant","pointOfTime":"c","legislationType":"LEG","Chapter":[{"CapNo":"1","Version":[{}]}]}`,
		`{"lang":"zh-Hant","pointOfTime":"c","legislationType":"ALL","Chapter":[]}`,
		`{"lang":"zh-Hant","pointOfTime":"c","legislationType":"ALL","Chapter":[{"CapNo":"1","Version":[{},{}]}]}`,
	}
	for i, d := range drifts {
		if _, err := LoadHKList([]byte(d)); err == nil {
			t.Errorf("漂移夹具 %d 必须 fail-closed", i)
		}
	}
}

// ---- doc_id / cap / 效力级别 ----

func TestHKDocIDLevelAndResolve(t *testing.T) {
	if got := HKDocID("A118A"); got != "hk_capa118a" {
		t.Errorf("capNo 大写形态 docID 失真: %q", got)
	}
	if got := HKDocID("1-x"); got != "" {
		t.Errorf("capNo 形态不符必须空串: %q", got)
	}
	for in, want := range map[string]string{"1": "1", "1A": "1A", "cap1A": "1A", "hk_cap1a": "1A", "1-x": ""} {
		if got := HKResolveCap(in); got != want {
			t.Errorf("HKResolveCap(%q)=%q want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"O": "HK主法例", "S": "HK附屬法例", "I": "HK文件", "X": ""} {
		if got := HKLevel(in); got != want {
			t.Errorf("HKLevel(%q)=%q want %q", in, got, want)
		}
	}
}

// ---- XML 解析 ----

func TestParseHKChapterXML(t *testing.T) {
	p, err := ParseHKChapterXML([]byte(hkXMLCap1))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if p.Root != "ordinance" || p.DocStatus != "In effect" || p.DCDate != "2026-07-31" ||
		p.Identifier != "/hk/cap1!zh-Hant-HK" || p.Publisher != "DoJ" {
		t.Errorf("meta/dc 失真: %+v", p)
	}
	if len(p.Articles) != 4 {
		t.Fatalf("条目数失真: %+v", p.Articles)
	}
	if p.Articles[0].No != "第1條" {
		t.Errorf("第1條边界失真: %q", p.Articles[0].No)
	}
	if !strings.Contains(p.Articles[0].Content, "釋義及通則條例") {
		t.Errorf("shortTitle 内联文本丢失: %q", p.Articles[0].Content)
	}
	if !strings.Contains(p.Articles[0].Content, "【源注】（2019年第6號第2條）") {
		t.Errorf("sourceNote 应保留: %q", p.Articles[0].Content)
	}
	if strings.Contains(p.Articles[0].Content, "編輯注記") {
		t.Errorf("editorialNote 必须丢弃: %q", p.Articles[0].Content)
	}
	if p.Articles[1].No != "" || !strings.Contains(p.Articles[1].Content, "無編號條文文本") {
		t.Errorf("无编号条目应如实空 article_no: %+v", p.Articles[1])
	}
	if !strings.Contains(p.Articles[2].Content, "甲 | 乙") || !strings.Contains(p.Articles[2].Content, "丙 | 丁") {
		t.Errorf("表格未转行: %q", p.Articles[2].Content)
	}
	if p.Articles[3].No != "附表1" || !strings.Contains(p.Articles[3].Content, "附表全文內容") {
		t.Errorf("schedule 边界失真: %+v", p.Articles[3])
	}
	if strings.Contains(p.Markdown, "編輯注記") || strings.Contains(p.Markdown, "1990年6月1日生效") {
		t.Errorf("markdown 混入注记")
	}
	if !strings.Contains(p.Markdown, "第I部") || !strings.Contains(p.Markdown, "## 第1條") {
		t.Errorf("part 上下文或条目标题缺失:\n%s", p.Markdown)
	}
	if _, err := ParseHKChapterXML([]byte(`<html><body/></html>`)); err == nil {
		t.Error("非 HKLM 根必须拒绝")
	}
	if _, err := ParseHKChapterXML(nil); err == nil {
		t.Error("空输入必须拒绝")
	}
	if q, err := ParseHKChapterXML([]byte(hkXMLLawDoc)); err != nil || q.Root != "lawDoc" || len(q.Articles) != 1 {
		t.Errorf("lawDoc 解析失真: %v %+v", err, q)
	}
	// 实查第四根 resolution（LEG 包内决议类）：同一结构，应收录。
	if q, err := ParseHKChapterXML([]byte(`<resolution xmlns="http://www.xml.gov.hk/schemas/hklm/1.0"><main><section name="s1"><num value="1">1.</num><content>决议文本。</content></section></main></resolution>`)); err != nil || q.Root != "resolution" || len(q.Articles) != 1 {
		t.Errorf("resolution 根应收录: %v %+v", err, q)
	}
}

// ---- 离线入库 ----

func TestRunHKIngestOffline(t *testing.T) {
	leg, instr := hkFixtureZips(t)
	shaL, szL := hkSHA(leg)
	shaI, szI := hkSHA(instr)
	dir := hkSetupDir(t, hkListJSON(shaL, szL, shaI, szI),
		map[string][]byte{"test_leg.zip": leg, "test_instr.zip": instr})
	db := hkOpenDB(t, dir)

	rep, err := RunHKIngest(dir, db, HKIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 6 || rep.Chapters != 6 {
		t.Fatalf("计数失真: %+v", rep)
	}
	want := map[string]int{"ok_inferred": 2, "skip_no_zip": 1, "skip_no_entry": 1, "skip_no_meta": 2}
	for k, v := range want {
		if rep.Counts[k] != v {
			t.Errorf("counts[%s]=%d want %d items=%+v", k, rep.Counts[k], v, rep.Items)
		}
	}
	if len(rep.Counts) != len(want) {
		t.Errorf("不应出现预期外状态: %+v", rep.Counts)
	}

	var confirm, lang, level, juris, eff string
	var n int
	if err := db.QueryRow(`SELECT confirm_status, lang FROM document WHERE doc_id='hk_cap1'`).Scan(&confirm, &lang); err != nil {
		t.Fatalf("hk_cap1 未入库: %v", err)
	}
	if confirm != "pending" || lang != "zho" {
		t.Errorf("hk_cap1 pending/zho 失真: %s %s", confirm, lang)
	}
	if err := db.QueryRow(`SELECT effect_level, jurisdiction FROM law WHERE law_id='hk_cap1'`).Scan(&level, &juris); err != nil || level != "HK主法例" || juris != "HK" {
		t.Errorf("hk_cap1 law 行失真: %v %s %s", err, level, juris)
	}
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='hk_cap1'`).Scan(&eff); err != nil || eff != "2026-07-31" {
		t.Errorf("生效日（版本合并日期）失真: %v %s", err, eff)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='hk_cap1'`).Scan(&n); err != nil || n != 4 {
		t.Errorf("hk_cap1 条目数失真: %v %d", err, n)
	}
	var content string
	if err := db.QueryRow(`SELECT content FROM article WHERE doc_id='hk_cap1' AND article_no='第2條'`).Scan(&content); err != nil || !strings.Contains(content, "甲 | 乙") {
		t.Errorf("第2條表格未入库: %v %q", err, content)
	}
	if err := db.QueryRow(`SELECT name FROM law WHERE law_id='hk_capa1'`).Scan(&level); err != nil || level != "中華人民共和國憲法" {
		t.Errorf("I 类标题剥书名号失真: %v %q", err, level)
	}
	if err := db.QueryRow(`SELECT effect_level FROM law WHERE law_id='hk_capa1'`).Scan(&level); err != nil || level != "HK文件" {
		t.Errorf("I 类级别失真: %v %s", err, level)
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "hk", "hk_cap1.xml")); err != nil {
		t.Errorf("zip 条目应留证落盘: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "hk", "hk_capa1.xml")); err != nil {
		t.Errorf("剥 cap_ 前缀路径的条目应留证落盘: %v", err)
	}

	// 幂等：再跑 = 已入库条目 skip_dup_db，失败项仍如实。
	rep2, err := RunHKIngest(dir, db, HKIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Counts["skip_dup_db"] != 2 || rep2.Counts["ok_inferred"] != 0 {
		t.Errorf("幂等失真: %+v", rep2.Counts)
	}
	if rep2.Counts["skip_no_zip"] != 1 || rep2.Counts["skip_no_entry"] != 1 || rep2.Counts["skip_no_meta"] != 2 {
		t.Errorf("幂等轮失败项应如实保留: %+v", rep2.Counts)
	}

	// 单条模式 + dry_run：不入库。
	dir2 := hkSetupDir(t, hkListJSON(shaL, szL, shaI, szI), map[string][]byte{"test_leg.zip": leg})
	db2 := hkOpenDB(t, dir2)
	rep3, err := RunHKIngest(dir2, db2, HKIngestOptions{Cap: "cap1", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep3.Total != 1 || rep3.Counts["dry_run"] != 1 || !strings.Contains(rep3.Items[0].Reason, "articles=4") {
		t.Errorf("dry_run 报告失真: %+v", rep3.Items)
	}
	if err := db2.QueryRow(`SELECT COUNT(*) FROM document`).Scan(&n); err != nil || n != 0 {
		t.Errorf("dry_run 不得入库: %v %d", err, n)
	}
}

// ---- httptest 下载通道 ----

type hkMock struct {
	srv     *httptest.Server
	dir     string
	db      *store.DB
	listReq atomic.Int64
	zipReq  atomic.Int64
	robots  string
}

func newHKMock(t *testing.T, robots string, listJSON string, zips map[string][]byte) *hkMock {
	t.Helper()
	m := &hkMock{robots: robots}
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		if m.robots == "" {
			w.WriteHeader(http.StatusNotFound) // 实证：该域无 robots.txt = 无限制
			return
		}
		_, _ = w.Write([]byte(m.robots))
	})
	mux.HandleFunc(HKListPath, func(w http.ResponseWriter, r *http.Request) {
		m.listReq.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(listJSON))
	})
	for name, b := range zips {
		body := b
		mux.HandleFunc("/doj/data/"+name, func(w http.ResponseWriter, r *http.Request) {
			m.zipReq.Add(1)
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(body)
		})
	}
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	m.dir = t.TempDir()
	db, err := store.Open(filepath.Join(m.dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	m.db = db
	return m
}

func (m *hkMock) client() *HKBulk {
	return &HKBulk{DataDir: m.dir, DB: m.db, Base: m.srv.URL,
		Policy:      FetchPolicy{AllowHosts: []string{"127.0.0.1"}, Timeout: 15 * time.Second},
		MinInterval: 10 * time.Millisecond}
}

func hkLogs(t *testing.T, db *store.DB) []struct{ result, reason string } {
	t.Helper()
	rows, err := db.Query(`SELECT result, reason FROM import_log ORDER BY import_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []struct{ result, reason string }
	for rows.Next() {
		var r struct{ result, reason string }
		if err := rows.Scan(&r.result, &r.reason); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func TestHKBulkListAndBulks(t *testing.T) {
	leg, instr := hkFixtureZips(t)
	shaL, szL := hkSHA(leg)
	shaI, szI := hkSHA(instr)
	m := newHKMock(t, "", hkListJSON(shaL, szL, shaI, szI),
		map[string][]byte{"test_leg.zip": leg, "test_instr.zip": instr})

	lr, err := m.client().FetchList(context.Background())
	if err != nil {
		t.Fatalf("清单拉取失败: %v", err)
	}
	if lr.Chapters != 6 || lr.FromCache {
		t.Errorf("清单结果失真: %+v", lr)
	}
	lr2, err := m.client().FetchList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !lr2.FromCache || m.listReq.Load() != 1 {
		t.Errorf("留证必须复用不重请求: fromCache=%v reqs=%d", lr2.FromCache, m.listReq.Load())
	}

	br, err := m.client().FetchBulks(context.Background())
	if err != nil {
		t.Fatalf("bulk 下载失败: %v", err)
	}
	if br.Downloaded != 2 || len(br.Failed) != 0 || br.Bytes != szL+szI {
		t.Errorf("bulk 结果失真: %+v", br)
	}
	for _, f := range br.Files {
		want := leg
		if strings.Contains(f.Name, "instr") {
			want = instr
		}
		raw, err := os.ReadFile(filepath.Join(m.dir, f.Path))
		if err != nil || !bytes.Equal(raw, want) {
			t.Errorf("bulk 落盘失真 %s: %v", f.Name, err)
		}
	}
	br2, err := m.client().FetchBulks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if br2.FromCache != 2 || br2.Downloaded != 0 || m.zipReq.Load() != 2 {
		t.Errorf("bulk 留证必须复用: %+v reqs=%d", br2, m.zipReq.Load())
	}
	var logsOK, listOK int
	for _, l := range hkLogs(t, m.db) {
		if !strings.HasPrefix(l.reason, "[hk-bulk]") {
			continue
		}
		logsOK++
		if l.result == "success" && strings.Contains(l.reason, "清单 6 章") {
			listOK++
		}
	}
	if logsOK != 3 || listOK != 1 {
		t.Errorf("import_log 应含清单+2包成功痕: %+v", hkLogs(t, m.db))
	}
}

func TestHKBulkSHAVerifyFail(t *testing.T) {
	leg, instr := hkFixtureZips(t)
	shaL, szL := hkSHA(leg)
	shaI, szI := hkSHA(instr)
	listJSON := hkListJSON(shaL, szL, shaI, szI)
	m := newHKMock(t, "", listJSON, map[string][]byte{
		// LEG 包内容与清单自署 sha256 不符；INSTRUMENTS 正常。
		"test_leg.zip": append(append([]byte{}, leg...), 'X'), "test_instr.zip": instr})
	if _, err := m.client().FetchList(context.Background()); err != nil {
		t.Fatal(err)
	}
	br, err := m.client().FetchBulks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if br.Downloaded != 1 || len(br.Failed) != 1 || !strings.Contains(br.Failed[0].Reason, "核验不过") {
		t.Errorf("sha256 不符必须如实失败: %+v", br)
	}
	if _, err := os.Stat(filepath.Join(m.dir, "incoming", "hk", "test_leg.zip")); !os.IsNotExist(err) {
		t.Errorf("核验不过的包必须删除，不得留在盘上: %v", err)
	}
	var failed int
	for _, l := range hkLogs(t, m.db) {
		if l.result == "failed" && strings.Contains(l.reason, "核验不过") {
			failed++
		}
	}
	if failed != 1 {
		t.Errorf("import_log 应留核验失败痕: %+v", hkLogs(t, m.db))
	}
}

func TestHKBulkRobotsDenied(t *testing.T) {
	m := newHKMock(t, "User-agent: *\nDisallow: /\n", `{}`, nil)
	if _, err := m.client().FetchList(context.Background()); err == nil {
		t.Fatal("robots 禁止时必须拒绝")
	}
	if m.listReq.Load() != 0 {
		t.Errorf("robots 拒绝后不得请求清单: %d", m.listReq.Load())
	}
	logs := hkLogs(t, m.db)
	if len(logs) != 1 || logs[0].result != "failed" || !strings.Contains(logs[0].reason, "robots") {
		t.Errorf("应留 robots failed 痕: %+v", logs)
	}
}

// json round-trip 防呆：报告结构必须可序列化（-json 输出契约）。
func TestHKReportJSONShape(t *testing.T) {
	raw, err := json.Marshal(&HKIngestReport{Counts: map[string]int{"ok_inferred": 1},
		Items: []HKIngestItem{{Cap: "1", DocID: "hk_cap1", Status: "ok_inferred"}}})
	if err != nil || !json.Valid(raw) {
		t.Fatalf("报告不可序列化: %v", err)
	}
}
