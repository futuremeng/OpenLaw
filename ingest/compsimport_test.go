package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

func setupCOMPSTest(t *testing.T, pkgs map[string]string) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "md", "db", "provenance", "xml", "incoming", filepath.Join("incoming", "us", "COMPS")} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for name, body := range pkgs {
		if err := os.WriteFile(filepath.Join(dir, "incoming", "us", "COMPS", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, db
}

// compsPkgFor 测试包：fileId/title 可参数化（默认镜像 16988 实包形态）。
func compsPkgFor(fileID, title, congress, docNumber, approvedDate string) string {
	meta := ""
	if title != "" {
		meta += "<dc:title>" + title + "</dc:title>"
	}
	if congress != "" && docNumber != "" {
		meta += "<congress>" + congress + "</congress><docNumber>" + docNumber + "</docNumber>"
	}
	if approvedDate != "" {
		meta += "<approvedDate>" + approvedDate + "</approvedDate>"
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<statuteCompilation xmlns="http://schemas.gpo.gov/xml/uslm" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <meta>` + meta + `<property role="fileId">` + fileID + `</property></meta>
  <main>
    <section identifier="/us/sComp/x/s1">
      <num value="1">SECTION 1. </num><heading>SHORT TITLE.</heading>
      <content>This Act may be cited as the "Test Act".</content>
    </section>
  </main>
</statuteCompilation>`
}

// TestRunCOMPSIngest 真实链路：dry-run 不写库；正式导入 law.jurisdiction=US、
// effect_level=联邦法律、pending、生效日=approvedDate 元数据；原始包归档 xml/ 层；
// 幂等复跑 skip_dup_db；无标题/无生效日各自 fail-closed 不造。
func TestRunCOMPSIngest(t *testing.T) {
	dir, db := setupCOMPSTest(t, map[string]string{
		"COMPS-16988.xml": compsPkgFor("16988", "Test Harmonization Act", "117", "166", "2022-08-05"),
		"COMPS-20001.xml": compsPkgFor("20001", "", "118", "7", "2024-01-01"),  // 无标题 → skip_noname
		"COMPS-20002.xml": compsPkgFor("20002", "No Date Act", "118", "8", ""), // 无生效日 → skip_no_date
	})
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Packages != 3 || rep.Counts["dry_run"] != 1 {
		t.Fatalf("dry-run 计数失真: %+v", rep)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("dry-run 不得写库")
	}

	rep, err = RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Articles != 1 || rep.Counts["skip_noname"] != 1 || rep.Counts["skip_no_date"] != 1 {
		t.Fatalf("实跑计数失真: %+v", rep)
	}
	var jur, level, confirm string
	if err := db.QueryRow(`SELECT l.jurisdiction, l.effect_level, d.confirm_status FROM law l
		JOIN document d ON d.doc_id = l.law_id WHERE l.law_id='us_comps_pl117_166'`).
		Scan(&jur, &level, &confirm); err != nil {
		t.Fatal(err)
	}
	if jur != "US" || level != "联邦法律" || confirm != "pending" {
		t.Errorf("法域/层级/闸口失真: %q %q %q", jur, level, confirm)
	}
	var eff string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='us_comps_pl117_166'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "2022-08-05" {
		t.Errorf("生效日应取 approvedDate 元数据: %q", eff)
	}
	if _, err := os.Stat(filepath.Join(dir, "xml", "us_comps_pl117_166.xml")); err != nil {
		t.Errorf("原始包应归档 xml/ 层: %v", err)
	}
	// 幂等复跑：库内已存在 → skip_dup_db，不新增。
	rep2, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] != 1 {
		t.Errorf("复跑应全部 skip_dup_db: %+v", rep2)
	}
}

// TestRunCOMPSIngestNoEvidence 无留证包必须如实报错（先采证再入库）。
func TestRunCOMPSIngestNoEvidence(t *testing.T) {
	dir, db := setupCOMPSTest(t, nil)
	if _, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{}); err == nil ||
		!strings.Contains(err.Error(), "COMPS 留证包") {
		t.Fatalf("无留证必须报错: %v", err)
	}
}

// TestRunCOMPSIngestDupSections 同号 section 源码事实：按原文顺序全文并入
// 同一条号行（UNIQUE 约束不炸），notes 如实披露重复。
func TestRunCOMPSIngestDupSections(t *testing.T) {
	pkg := `<?xml version="1.0" encoding="UTF-8"?>
<statuteCompilation xmlns="http://schemas.gpo.gov/xml/uslm" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <meta><dc:title>Dup Sections Act</dc:title><congress>118</congress><docNumber>42</docNumber>
    <approvedDate>2024-05-01</approvedDate></meta>
  <main>
    <section><num value="1">SEC. 1.</num><heading>A.</heading><content>First text.</content></section>
    <section><num value="2">SEC. 297A.</num><heading>DUP HEAD.</heading><content>Dup text one.</content></section>
    <section><num value="3">SEC. 297A.</num><heading>DUP HEAD.</heading><content>Dup text two.</content></section>
  </main>
</statuteCompilation>`
	dir, db := setupCOMPSTest(t, map[string]string{"COMPS-30001.xml": pkg})
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Failed != nil && len(rep.Failed) > 0 {
		t.Fatalf("同号并入后应入库 1 法 0 失败: %+v", rep)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article a JOIN document d ON a.doc_id=d.doc_id WHERE d.doc_id='us_comps_pl118_42'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("SEC. 297A 应并入一条（共 2 条），实际 %d", n)
	}
	var content string
	if err := db.QueryRow(`SELECT a.content FROM article a JOIN document d ON a.doc_id=d.doc_id WHERE d.doc_id='us_comps_pl118_42' AND a.article_no='SEC. 297A.'`).Scan(&content); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "Dup text one") || !strings.Contains(content, "Dup text two") {
		t.Errorf("重复号应按原文顺序全文并入: %q", content)
	}
	// notes 落溯源 JSON（provenance/<doc_id>.json），同号重复应如实披露。
	provBytes, err := os.ReadFile(filepath.Join(dir, "provenance", "us_comps_pl118_42.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(provBytes), "×2") {
		t.Errorf("溯源 notes 应披露同号重复: %s", string(provBytes))
	}
}

// TestRunCOMPSIngestPassthroughAndAltDate 无编号节构透传入库（条号=来源
// 标题照录 + 导文壳挂账披露）与替代制定日（包内脚注照录，生效日取用）。
func TestRunCOMPSIngestPassthroughAndAltDate(t *testing.T) {
	pkg := `<?xml version="1.0" encoding="UTF-8"?>
<statuteCompilation xmlns="http://schemas.gpo.gov/xml/uslm" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <meta><dc:title>Test Appropriations Act</dc:title><congress>114</congress><docNumber>17683</docNumber>
    <approvedDate>--</approvedDate><property role="fileId">11570</property></meta>
  <main>
    <enactingFormula>Be it enacted.</enactingFormula>
    <foreign role="passthroughContent">
      <compsdtd:account xmlns:compsdtd="http://schemas.gpo.gov/xml/comps-dtd">
        <compsdtd:header>OFFICE OF TEST</compsdtd:header>
        <compsdtd:text>For necessary expenses, $100.</compsdtd:text>
      </compsdtd:account>
    </foreign>
  </main>
</statuteCompilation>`
	altDatePkg := strings.Replace(pkg,
		"<approvedDate>--</approvedDate>", "<approvedDate>--</approvedDate>", 1)
	altDatePkg = strings.Replace(altDatePkg, "</main>",
		`<editorialNote><p>means the Test Appropriations Act, which was enacted March 4, 2015.</p></editorialNote></main>`, 1)
	altDatePkg = strings.Replace(altDatePkg, "<docNumber>17683</docNumber>", "<docNumber>4</docNumber>", 1)
	dir, db := setupCOMPSTest(t, map[string]string{
		"COMPS-11570.xml": pkg, // 导文壳挂账 + 无替代日 → skip_no_date
		"COMPS-20003.xml": strings.Replace(altDatePkg, `<property role="fileId">11570</property>`, `<property role="fileId">20003</property>`, 1),
	})
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Counts["skip_no_date"] != 1 {
		t.Fatalf("计数失真: %+v", rep)
	}
	// 入库那法：生效日=脚注照录日；溯源 notes 含透传披露与替代日披露。
	provBytes, err := os.ReadFile(filepath.Join(dir, "provenance", "us_comps_pl114_4.json"))
	if err != nil {
		t.Fatal(err)
	}
	notes := string(provBytes)
	if !strings.Contains(notes, "无编号节构透传入库 1 块") || !strings.Contains(notes, "which was enacted March 4, 2015") {
		t.Fatalf("notes 披露失真: %s", notes)
	}
	var eff string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='us_comps_pl114_4'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "2015-03-04" {
		t.Fatalf("生效日失真: %s", eff)
	}
	// 导文壳那包：skip_no_date 且无日期可替（唯一透传块无题仅导文）。
	if len(rep.SkippedNoDate) != 1 || rep.SkippedNoDate[0].LawID != "us_comps_pl114_17683" {
		t.Fatalf("skip_no_date 清单失真: %+v", rep.SkippedNoDate)
	}
}
