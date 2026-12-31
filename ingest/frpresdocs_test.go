package ingest

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// item 584 归档执行的离线夹具测试：临时目录 + 最小年度 zip 留证（不碰真实
// 语料不联网），钉住方案①三分层的写路径、文书类型分层、版本链与恒等式。

const frFixtureIdent13523 = "Executive Order 13523—Half-Day Closing of Executive Departments and Agencies on Thursday, December 24, 2009"

// frFixtureEO 夹具文书：标识行 + 标题 + 正文（正文留空则用标识行派生）。
type frFixtureEO struct{ ident, title, body string }

func frFixtureIssueXML(vol, no, dateText string, eos ...frFixtureEO) []byte {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<FEDREG><VOL>%s</VOL><NO>%s</NO><DATE>%s</DATE><PRESDOCS>`, vol, no, dateText)
	for _, eo := range eos {
		body := eo.body
		if body == "" {
			body = eo.ident + " body text."
		}
		fmt.Fprintf(&sb, `<PRESDOCU><EXECORD><EXECORDR>%s</EXECORDR><HD SOURCE="HED">%s</HD><P>%s</P></EXECORD></PRESDOCU>`,
			eo.ident, eo.title, body)
	}
	sb.WriteString("</PRESDOCS></FEDREG>")
	return []byte(sb.String())
}

func frFixtureWriteZip(t *testing.T, dataDir, year string, issues map[string][]byte) {
	t.Helper()
	dir := filepath.Join(dataDir, "incoming", "us", "FR")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	zpath := filepath.Join(dir, "FR-"+year+".zip")
	f, err := os.Create(zpath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, data := range issues {
		// 留证包内日报带月份前缀目录（与真实包同构）。
		w, err := zw.Create(name[:2] + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunFRPresArchive(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dataDir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	// 首刊两份（真 EO 严格标识行，走 -ingest-fr-eo 同一写路径先入库）。
	frFixtureWriteZip(t, dataDir, "2009", map[string][]byte{
		"FR-2009-11-02.xml": frFixtureIssueXML("74", "212", "November 2, 2009",
			frFixtureEO{"Executive Order 13516 of November 2, 2009—Amending Executive Order 13462", "Fixture 13516 first", ""}),
		"FR-2009-12-16.xml": frFixtureIssueXML("74", "241", "December 16, 2009",
			frFixtureEO{"Executive Order 15323 of December 11, 2009—Half-Day Closing", "Fixture 15323 first", ""}),
		// 更正件三期（真 EO 标识行放宽形态）+ 首刊之外的归档批。更正件正文
		// 引首刊刊期日（改号定位判据的原文依据）。
		"FR-2009-12-18.xml": frFixtureIssueXML("74", "243", "December 18, 2009",
			frFixtureEO{frFixtureIdent13523, "Correction", "In Presidential document E9-30020 beginning on page 66563 in the issue of Wednesday, December 16, 2009, make the following correction."}),
		"FR-2009-02-04.xml": frFixtureIssueXML("74", "24", "February 4, 2009",
			frFixtureEO{"Executive Order 13494 of Economy in Government Contracting", "Fixture 13494", ""}),
		"FR-2009-11-05.xml": frFixtureIssueXML("74", "214", "November 5, 2009",
			frFixtureEO{"Executive Order 13516—Amending Executive Order 13462", "Correction", "In Presidential document E9-26408 beginning on page 56521 in the issue of Monday, November 2, 2009, make the following correction."}),
	})
	frFixtureWriteZip(t, dataDir, "2016", map[string][]byte{
		"FR-2016-09-16.xml": frFixtureIssueXML("81", "179", "September 16, 2016",
			frFixtureEO{"Executive Order 13739 September 14, 2016", "Fixture 13739", ""}),
		"FR-2016-02-12.xml": frFixtureIssueXML("81", "30", "February 12, 2016",
			frFixtureEO{"Order of February 9, 2016", "Fixture sequestration", ""}),
		"FR-2016-11-22.xml": frFixtureIssueXML("81", "226", "November 22, 2016",
			frFixtureEO{"Proclamation 9527—National Historically Black Colleges and Universities Week, 2016", "Fixture 9527", ""}),
	})
	frFixtureWriteZip(t, dataDir, "2010", map[string][]byte{
		"FR-2010-04-13.xml": frFixtureIssueXML("75", "71", "April 13, 2010",
			frFixtureEO{"Proclamation 8485 of March 24, 2010—Greek Independence Day", "Fixture 8485", ""}),
	})
	frFixtureWriteZip(t, dataDir, "2001", map[string][]byte{
		"FR-2001-11-16.xml": frFixtureIssueXML("66", "221", "November 16, 2001",
			frFixtureEO{"Military Order of November 13, 2001", "Fixture military order", ""}),
	})

	audit := []FRPresAuditItem{
		{Issue: "FR-2001-11-16", Idx: 0, Execordr: "Military Order of November 13, 2001"},
		{Issue: "FR-2010-04-13", Idx: 0, Execordr: "Proclamation 8485 of March 24, 2010—Greek Independence Day"},
		{Issue: "FR-2016-11-22", Idx: 0, Execordr: "Proclamation 9527—National Historically Black Colleges and Universities Week, 2016"},
		{Issue: "FR-2016-02-12", Idx: 0, Execordr: "Order of February 9, 2016"},
		{Issue: "FR-2009-02-04", Idx: 0, Execordr: "Executive Order 13494 of Economy in Government Contracting"},
		{Issue: "FR-2009-11-05", Idx: 0, Execordr: "Executive Order 13516—Amending Executive Order 13462"},
		{Issue: "FR-2009-12-18", Idx: 0, Execordr: frFixtureIdent13523},
		{Issue: "FR-2016-09-16", Idx: 0, Execordr: "Executive Order 13739 September 14, 2016"},
	}
	auditRaw, _ := json.Marshal(audit)
	if err := os.MkdirAll(filepath.Join(dataDir, "reports"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, FRPresAuditReportRel), auditRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	db, err := store.Open(filepath.Join(dataDir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// 首刊入库（与 -ingest-fr-eo 同一 runner）：13516/15323 两法先在册；
	// 13739 标识行放宽后已是可解析 EO，seed 轮即入库（skip_no_date 3 份＝
	// 13494/13516 更正件/13523 更正件，归档轮接手）。
	seed, err := RunFROPSEIngest(dataDir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if seed.Imported != 3 || seed.Counts["skip_no_date"] != 3 || seed.Counts["skip_unparsed"] != 4 {
		t.Fatalf("首刊入库不符：imported=%d counts=%v（应 3 令 + 挂账 3 + 非 EO 4）", seed.Imported, seed.Counts)
	}

	// 干跑：逐份定档不入库。
	dry, err := RunFRPresArchive(dataDir, db, FRPresArchiveOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if dry.AuditItems != 8 || dry.PresDocs != 3 || dry.Unnumbered != 1 || dry.EOChannel != 4 || !dry.IdentityOK {
		t.Fatalf("干跑分层恒等不闭合：%+v", dry)
	}
	var nLaws int
	_ = db.QueryRow(`SELECT COUNT(*) FROM law WHERE law_id LIKE 'us_fr_ndoc_%' OR law_id LIKE 'us_fr_procl_%' OR law_id LIKE 'us_fr_milord_%'`).Scan(&nLaws)
	if nLaws != 0 {
		t.Fatalf("干跑不应入库，实有 %d 行", nLaws)
	}

	// 实跑：13739 已被 seed 轮入库 → 归档轮 skip_dup_db（复跑幂等同源）。
	rep, err := RunFRPresArchive(dataDir, db, FRPresArchiveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.IdentityOK {
		t.Fatalf("恒等不闭合：%+v", rep)
	}
	if rep.Imported != 4 || rep.VersionDocs != 2 || rep.HeldNoDate != 1 || rep.ManualReview != 0 {
		t.Fatalf("计数不符：imported=%d version=%d held=%d manual=%d（应 4/2/1/0；拍板 13494 挂账、续裁④ 4 通告照录不再转人工）",
			rep.Imported, rep.VersionDocs, rep.HeldNoDate, rep.ManualReview)
	}
	// EO 通道分层回填：夹具首刊已由新代码路径带 US-EO 入库 → 回填 0
	//（实库 1,297 存量 EO 无 doc_form，真实跑时回填）。
	if rep.EOBackfill != 0 {
		t.Fatalf("EO doc_form 回填应 0（夹具已分层），实 %d", rep.EOBackfill)
	}

	get := func(q string, args ...any) string {
		var s string
		if err := db.QueryRow(q, args...).Scan(&s); err != nil {
			t.Fatalf("查询 %q 失败: %v", q, err)
		}
		return s
	}
	// 有编号非 EO：通告/军令 档级 + 文书类型 + 通道 + 解析器版本。
	if got := get(`SELECT effect_level||'/'||doc_form||'/'||(SELECT source_type FROM document WHERE doc_id='us_fr_procl_8485')
		FROM law WHERE law_id='us_fr_procl_8485'`); got != "总统文书/US-PROCL/us-govinfo-fr-presdocs" {
		t.Errorf("8485 分层不符：%q", got)
	}
	if got := get(`SELECT COALESCE(doc_form,'') FROM law WHERE law_id='us_fr_milord_20011113'`); got != "US-MO" {
		t.Errorf("军令 doc_form 不符：%q", got)
	}
	pv := get(`SELECT parser_version FROM article WHERE doc_id='us_fr_procl_8485' LIMIT 1`)
	if pv != "openlaw-parse/0.1.0+fr-us-presdocs" {
		t.Errorf("8485 解析器版本不符：%q", pv)
	}
	// 无编号：定位打标显式、不造文号。
	notes := provenanceNotes(dataDir, "us_fr_ndoc_20160212_1")
	if !strings.Contains(notes, "无编号文书") || !strings.Contains(notes, "序位 1") {
		t.Errorf("无编号打标缺失：%q", notes)
	}
	// 9527 无签署日（续裁④）：生效日＝更正刊期日照录，照录不推断。
	notes9527 := provenanceNotes(dataDir, "us_fr_procl_9527")
	if !strings.Contains(notes9527, "生效日＝更正刊期日照录") || strings.Contains(notes9527, "待人工复核") {
		t.Errorf("9527 照录判据不符：%q", notes9527)
	}
	if v := get(`SELECT version_no FROM law_version WHERE doc_id='us_fr_procl_9527'`); !strings.HasSuffix(v, "刊") {
		t.Errorf("9527 版本标签应标刊（刊即生效），实 %q", v)
	}
	// 13739：EO 通道 + 派生解析器形态 + US-EO 分层。
	if got := get(`SELECT effect_level||'/'||doc_form||'/'||(SELECT source_type FROM document WHERE doc_id='us_fr_eo13739')
		FROM law WHERE law_id='us_fr_eo13739'`); got != "行政命令/US-EO/us-govinfo-fr" {
		t.Errorf("13739 分层不符：%q", got)
	}
	if pv := get(`SELECT parser_version FROM article WHERE doc_id='us_fr_eo13739' LIMIT 1`); pv != "openlaw-parse/0.1.0+fr-us-ident-relaxed" {
		t.Errorf("13739 解析器版本不符：%q", pv)
	}
	// 更正件版本链：同号（13516）与改号（15323 挂 13523 更正件）两例。
	if v := get(`SELECT COALESCE(version_seq,0) FROM law_version WHERE doc_id='us_fr_eo13516_r2'`); v != "2" {
		t.Errorf("13516_r2 版本序不符：%q", v)
	}
	if v := get(`SELECT v.law_id FROM law_version v WHERE v.doc_id='us_fr_eo15323_r2'`); v != "us_fr_eo15323" {
		t.Errorf("13523 更正件应挂 15323 法（改号照录），实挂 %q", v)
	}
	if a := get(`SELECT law_id FROM law_alias WHERE alias='13523'`); a != "us_fr_eo15323" {
		t.Errorf("别名 13523 应指 15323 法，实 %q", a)
	}
	// 13494 挂账定档（拍板 2027-01-01，方案①原文，不硬判）：不入库。
	var n13494 int
	_ = db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id='us_fr_eo13494'`).Scan(&n13494)
	if n13494 != 0 {
		t.Error("13494 挂账不应入库")
	}
	// 例外条款判据：8485 机器确认合格；9527 照录后同样合格（续裁④）。
	for _, docID := range []string{"us_fr_procl_8485", "us_fr_milord_20011113", "us_fr_ndoc_20160212_1", "us_fr_eo13739", "us_fr_eo13516_r2", "us_fr_eo15323_r2", "us_fr_procl_9527"} {
		v, err := AutoConfirmVerdictFor(db, dataDir, docID)
		if err != nil {
			t.Fatalf("%s 判据实核失败: %v", docID, err)
		}
		if !v.Eligible {
			t.Errorf("%s 应合格（例外条款），例外=%q 依据=%q", docID, v.Exception, v.Reason)
		}
	}
	v9527, _ := AutoConfirmVerdictFor(db, dataDir, "us_fr_procl_9527")
	if !v9527.Eligible {
		t.Errorf("9527 照录后应转机器确认，例外=%q 依据=%q", v9527.Exception, v9527.Reason)
	}

	// 13494 首刊签署本不得误挂版本链（引文检查前置：续裁③订正保留）。
	var n13494r2 int
	_ = db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id='us_fr_eo13494_r2'`).Scan(&n13494r2)
	if n13494r2 != 0 {
		t.Error("13494 首刊签署本不应有版本链第二本")
	}

	// 节级拆分复跑（续裁③实跑复现的护栏订正）：13494/13739 为放宽形态
	// 全文件，不得误报 failed；夹具正文无节结构 → 保持全文。
	split, err := RunFROSectionSplit(dataDir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range split.FailedDetail {
		if fd.LawID == "us_fr_eo13494" || fd.LawID == "us_fr_eo13739" {
			t.Errorf("%s 放宽形态全文件不应误报 failed: %q", fd.LawID, fd.Reason)
		}
	}

	// 复跑幂等：再跑一遍零新增。
	rep2, err := RunFRPresArchive(dataDir, db, FRPresArchiveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] == 0 && rep2.VersionDocs != 0 {
		t.Errorf("复跑应零新增（skip/幂等），实 imported=%d counts=%v version=%d",
			rep2.Imported, rep2.Counts, rep2.VersionDocs)
	}
	if n := rep2.Counts["skip_dup_db"]; n != 7 {
		t.Errorf("复跑应夹具 7 份入库件全部 skip_dup_db，实 %d", n)
	}
	if n := rep2.Counts["held_no_date"]; n != 1 {
		t.Errorf("复跑 13494 应仍 held_no_date，实 %d", n)
	}
}
