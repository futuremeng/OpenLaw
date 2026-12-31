package ingest

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// pppZipWithBook 构造一个年度 zip 留证包（含一册书 XML 与一份附属条目）。
func pppZipWithBook(t *testing.T, year, bookXML string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("PPP-" + year + "-book1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(bookXML)); err != nil {
		t.Fatal(err)
	}
	w, err = zw.Create("PPP-" + year + "/index.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("附属条目不成册不失败")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// pppTestBookXML 实核形态夹具：书前冠 + 两份有日期文书 + 一份无日期
// 附录类条目（如实 skip_no_date 不猜）。
const pppTestBookXML = `<?xml version="1.0" encoding="UTF-8"?>
<XML>
<TITLE> </TITLE>
<para>PUBLIC PAPERS OF THE PRESIDENTS</para>
<president>Barack Obama</president>
<para>2009</para>
<PRTPAGE P="3"/><item-head> Inaugural Address</item-head>
<item-date> January 20, 2009</item-date>
<para> My fellow citizens.</para>
<PRTPAGE P="398"/><item-head> Statement on the Budget</item-head>
<item-date> April 2, 2009</item-date>
<para> Tonight the House took another step.</para>
<item-head> Appendix item without date</item-head>
<para> Appendix body text.</para>
</XML>`

func setupPPPTest(t *testing.T, zips map[string]string) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "md", "db", "provenance", "xml", "incoming", filepath.Join("incoming", "us", "PPP")} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for name, body := range zips {
		if err := os.WriteFile(filepath.Join(dir, "incoming", "us", "PPP", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, db
}

// TestRunPPPIngest 真实链路：dry-run 不写库；正式导入两份文书——
// law_id=us_ppp<年度>_b<册>_<序>、effect_level=总统文书、pending、
// 生效日=item-date 解析 ISO；全文即一节显式打标；原文切片归档 xml/ 层；
// 无日期附录类条目 skip_no_date 如实上报；幂等复跑 skip_dup_db。
func TestRunPPPIngest(t *testing.T) {
	zbody := pppZipWithBook(t, "2009", pppTestBookXML)
	dir, db := setupPPPTest(t, map[string]string{"PPP-2009.zip": zbody})
	rep, err := RunPPPIngest(dir, db, PPPIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Packages != 1 || rep.Books != 1 || rep.Docs != 3 || rep.Counts["dry_run"] != 2 || rep.Counts["skip_no_date"] != 1 {
		t.Fatalf("dry-run 计数失真: %+v", rep)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("dry-run 不得写库")
	}

	rep, err = RunPPPIngest(dir, db, PPPIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 2 || rep.Counts["ok"] != 2 || strings.Join(rep.Years, ",") != "2009" {
		t.Fatalf("实跑计数失真: %+v", rep)
	}
	if len(rep.NoDate) != 1 || !strings.Contains(rep.NoDate[0].Doc, "Appendix item without date") {
		t.Fatalf("无日期清单失真: %+v", rep.NoDate)
	}
	// 库层核对：总统文书、pending、生效日=解析 ISO、全文即一节。
	var level, status, eff string
	if err := db.QueryRow(`SELECT l.effect_level, d.confirm_status, v.effective_date
		FROM law l JOIN document d ON d.doc_id=l.law_id JOIN law_version v ON v.law_id=l.law_id
		WHERE l.law_id='us_ppp2009_b1_0001'`).Scan(&level, &status, &eff); err != nil {
		t.Fatal(err)
	}
	if level != "总统文书" || status != "pending" || eff != "2009-01-20" {
		t.Fatalf("库层字段失真: %s/%s/%s", level, status, eff)
	}
	var arts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_ppp2009_b1_0001' AND article_no='全文'`).Scan(&arts); err != nil {
		t.Fatal(err)
	}
	if arts != 1 {
		t.Fatalf("全文即一节失真: %d", arts)
	}
	// 原始层切片归档 xml/ 层。
	if _, err := os.Stat(filepath.Join(dir, "xml", "us_ppp2009_b1_0001.xml")); err != nil {
		t.Fatalf("切片未归档: %v", err)
	}
	// 幂等复跑。
	rep, err = RunPPPIngest(dir, db, PPPIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 0 || rep.Counts["skip_dup_db"] != 2 {
		t.Fatalf("幂等复跑失真: %+v", rep)
	}
}
