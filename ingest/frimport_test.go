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

// frZipWithIssue 构造一个年度 zip 留证包（含一份带 EO 的日报期与一份附属 XML）。
func frZipWithIssue(t *testing.T, year string, dailyXML string, extra map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("FR-" + year + "-01-24/FR-" + year + "-01-24.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(dailyXML)); err != nil {
		t.Fatal(err)
	}
	for name, body := range extra {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

const frTestIssue = `<?xml version="1.0" encoding="UTF-8"?>
<FEDREG>
  <VOL>90</VOL><NO>15</NO><DATE>Friday, January 24, 2025</DATE>
  <PRESDOCS><PRESDOCU>
    <EXECORD>
      <EXECORDR>Executive Order 14145 of January 19, 2025</EXECORDR>
      <HD SOURCE="HED">Helping Left-Behind Communities Make a Comeback</HD>
      <FP>By the authority vested in me as President, it is hereby ordered as follows:</FP>
      <FP><E T="04">Section 1</E>. <E T="03">Policy.</E> Whole-of-government approach.</FP>
    </EXECORD>
    <EXECORD>
      <EXECORDR>Executive Order 14146 of January 19, 2025</EXECORDR>
      <HD SOURCE="HED">Preserving American Data Centers</HD>
      <P>Section 2 of EO 14145 is revoked.</P>
    </EXECORD>
  </PRESDOCU></PRESDOCS>
</FEDREG>`

func setupFRTest(t *testing.T, zips map[string]string) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "md", "db", "provenance", "xml", "incoming", filepath.Join("incoming", "us", "FR")} {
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
		if err := os.WriteFile(filepath.Join(dir, "incoming", "us", "FR", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, db
}

// TestRunFROPSEIngest 真实链路：dry-run 不写库；正式导入两份 EO——
// law.jurisdiction=US、effect_level=行政命令、pending、生效日=签署日、
// 刊期日入 publish_date；全文即一节显式打标；EXECORD 原文切片归档 xml/ 层；
// 幂等复跑 skip_dup_db。
func TestRunFROPSEIngest(t *testing.T) {
	zbody := frZipWithIssue(t, "2025", frTestIssue, map[string]string{
		"FR-2025/index.xml": `<?xml version="1.0"?><index/>`, // 附属 XML 不成令不失败
	})
	dir, db := setupFRTest(t, map[string]string{"FR-2025.zip": zbody})
	rep, err := RunFROPSEIngest(dir, db, FROPSEOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Packages != 1 || rep.Issues != 1 || rep.Execords != 2 || rep.Counts["dry_run"] != 2 {
		t.Fatalf("dry-run 计数失真: %+v", rep)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("dry-run 不得写库")
	}

	rep, err = RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 2 || rep.Counts["ok"] != 2 || strings.Join(rep.EOYears, ",") != "2025" {
		t.Fatalf("实跑计数失真: %+v", rep)
	}
	var jur, level, confirm, publish string
	if err := db.QueryRow(`SELECT l.jurisdiction, l.effect_level, d.confirm_status, d.publish_date
		FROM law l JOIN document d ON d.doc_id = l.law_id WHERE l.law_id='us_fr_eo14145'`).
		Scan(&jur, &level, &confirm, &publish); err != nil {
		t.Fatal(err)
	}
	if jur != "US" || level != "行政命令" || confirm != "pending" || publish != "2025-01-24" {
		t.Errorf("法域/层级/闸口/刊期日失真: %q %q %q %q", jur, level, confirm, publish)
	}
	var eff string
	var no string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='us_fr_eo14145'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "2025-01-19" {
		t.Errorf("生效日应取 EXECORDR 签署日: %q", eff)
	}
	if err := db.QueryRow(`SELECT article_no FROM article WHERE doc_id='us_fr_eo14145'`).Scan(&no); err != nil {
		t.Fatal(err)
	}
	if no != "全文" {
		t.Errorf("节级拆分挂账期应全文即一节显式打标: %q", no)
	}
	if _, err := os.Stat(filepath.Join(dir, "xml", "us_fr_eo14145.xml")); err != nil {
		t.Errorf("EXECORD 原文切片应归档 xml/ 层: %v", err)
	}
	rep2, err := RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] != 2 {
		t.Errorf("复跑应全部 skip_dup_db: %+v", rep2)
	}
}

// TestRunFROPSEIngestSkips EO 标识/签署日/标题解不出的各自 fail-closed 处置。
func TestRunFROPSEIngestSkips(t *testing.T) {
	issue := `<?xml version="1.0"?>
<FEDREG><VOL>90</VOL><NO>1</NO><DATE>Monday, January 6, 2025</DATE>
<PRESDOCS><PRESDOCU>
  <EXECORD><EXECORDR>Executive Order 99 of Smoctober 2, 2025</EXECORDR>
    <HD SOURCE="HED">Bad Date Order</HD><P>text.</P></EXECORD>
  <EXECORD><P>no ident</P></EXECORD>
  <EXECORD><EXECORDR>Executive Order 100 of January 2, 2025</EXECORDR><P>no title body.</P></EXECORD>
</PRESDOCU></PRESDOCS></FEDREG>`
	dir, db := setupFRTest(t, map[string]string{"FR-2025.zip": frZipWithIssue(t, "2025", issue, nil)})
	rep, err := RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// 99 号签署日解不出；无标识 EXECORD 不成令（切片配平仍成立：3 开 3 闭）；
	// 100 号无标题不造名。
	if rep.Counts["skip_no_date"] != 1 || rep.Counts["skip_noname"] != 1 || rep.Imported != 0 {
		t.Errorf("skip 处置失真: %+v", rep)
	}
	if len(rep.Unparsed) != 1 {
		t.Errorf("无标识 EXECORD 应逐条上报: %+v", rep.Unparsed)
	}
}

// TestRunFROPSEIngestNoEvidence 无留证包必须如实报错。
func TestRunFROPSEIngestNoEvidence(t *testing.T) {
	dir, db := setupFRTest(t, nil)
	if _, err := RunFROPSEIngest(dir, db, FROPSEOptions{}); err == nil ||
		!strings.Contains(err.Error(), "FR 年度 zip") {
		t.Fatalf("无留证必须报错: %v", err)
	}
}
