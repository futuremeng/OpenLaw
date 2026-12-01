package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// ecfrFixture title99 两卷形态夹具：正常 part（含未来修订注记）、无正文节但有
// SOURCE 的 part、[RESERVED]、无日期 part、章级孤儿附录、IDNO 与文件名核对。
const ecfrFixture = `<?xml version="1.0" encoding="UTF-8" ?>
<DLPSTEXTCLASS>
<HEADER><FILEDESC><PUBLICATIONSTMT>
<IDNO TYPE="title">99</IDNO>
</PUBLICATIONSTMT></FILEDESC></HEADER>
<TEXT><BODY><ECFRBRWS>
<AMDDATE>January 1, 2020</AMDDATE>
<DIV1 N="1" NODE="99:1" TYPE="TITLE"><HEAD>Title 99—Test Volume</HEAD>
<DIV3 N="I" TYPE="CHAPTER"><HEAD>CHAPTER I—TEST CHAPTER</HEAD>
<DIV5 N="100" NODE="99:1.0.1.1.1" TYPE="PART">
<HEAD>PART 100—TEST CONDUCT</HEAD>
<AUTH><HED>Authority:</HED><PSPACE>5 U.S.C. 7301.</PSPACE></AUTH>
<SOURCE><HED>Source:</HED><PSPACE>64 FR 12881, Mar. 16, 1999, unless otherwise noted.</PSPACE></SOURCE>
<DIV8 N="§ 100.1" TYPE="SECTION"><HEAD>§ 100.1   Ethical conduct</HEAD>
<P>All employees shall <E>act</E> honestly.</P>
<CITA>[63 FR 54089, Oct. 27, 1998]</CITA></DIV8>
<DIV8 N="§ 100.2" TYPE="SECTION"><HEAD>§ 100.2   Pending matter</HEAD>
<P>Soon to come.</P>
<CITA>[89 FR 1000, effective Jan. 1, 2999]</CITA></DIV8>
<DIV9 N="Appendix A" TYPE="APPENDIX"><HEAD>Appendix A to Subpart B of Part 100—Wage Surveys</HEAD>
<P>First appendix text.</P></DIV9>
<DIV9 N="Appendix A" TYPE="APPENDIX"><HEAD>Appendix A to Subpart E of Part 100—Hazards</HEAD>
<P>Second appendix text.</P></DIV9>
</DIV5>
<DIV5 N="101" TYPE="PART"><HEAD>PART 101—HEAD ONLY PART</HEAD>
<SOURCE><PSPACE>40 FR 8061, Feb. 25, 1975</PSPACE></SOURCE>
<DIV8 N="§ 101.1" TYPE="SECTION"><HEAD>§ 101.1   Reserved heading</HEAD></DIV8>
</DIV5>
	<DIV5 N="103" TYPE="PART"><HEAD>PARTS 103-199 [RESERVED]</HEAD></DIV5>
	<DIV5 N="104" TYPE="PART"><HEAD>PART 104-1—FIRST SPLIT</HEAD>
	<SOURCE><PSPACE>50 FR 100, Jan. 5, 1985</PSPACE></SOURCE>
	<DIV8 N="§ 104.1" TYPE="SECTION"><HEAD>§ 104.1   First split.</HEAD><P>Alpha.</P></DIV8></DIV5>
	<DIV5 N="104" TYPE="PART"><HEAD>PART 104-2—SECOND SPLIT</HEAD>
	<SOURCE><PSPACE>51 FR 200, Feb. 6, 1986</PSPACE></SOURCE>
	<DIV8 N="§ 104.2" TYPE="SECTION"><HEAD>§ 104.2   Second split.</HEAD><P>Beta.</P></DIV8></DIV5>
	<DIV5 N="105" TYPE="PART"><HEAD>PART 105—CONTINUOUS REGS</HEAD>
	<SOURCE><PSPACE>45 FR 5, Jan. 1, 1990</PSPACE></SOURCE>
	<DIV8 N="§ 105.1" TYPE="SECTION"><HEAD>§ 105.1   First chunk.</HEAD><P>One.</P></DIV8></DIV5>
	<DIV5 N="105" TYPE="PART"><HEAD>PART 105—CONTINUOUS REGS (CONTINUED)</HEAD>
	<SOURCE><PSPACE>46 FR 6, Jan. 1, 1991</PSPACE></SOURCE>
	<DIV8 N="§ 105.2" TYPE="SECTION"><HEAD>§ 105.2   Second chunk.</HEAD><P>Two.</P></DIV8></DIV5>
	<DIV5 N="106" TYPE="PART"><HEAD>PART 106—PARALLEL REGS</HEAD>
	<SOURCE><PSPACE>47 FR 7, Jan. 1, 1992</PSPACE></SOURCE>
	<DIV8 N="§ 106.1" TYPE="SECTION"><HEAD>§ 106.1   Under chapter one.</HEAD><P>First chapter text.</P></DIV8></DIV5>
	<DIV5 N="" NODE="99:1.1.1.1.33" TYPE="PART"><HEAD> </HEAD></DIV5>
	<DIV5 N="" NODE="99:1.1.1.1.44" TYPE="PART"><HEAD> </HEAD>
	<DIV9 N="" NODE="99:1.1.1.1.44.0.67.1.10" TYPE="APPENDIX"><HEAD>Appendixes A-C to Subtitle A [Reserved] </HEAD></DIV9></DIV5>
	</DIV3>
	<DIV3 N="II" TYPE="CHAPTER"><HEAD>CHAPTER II—SECOND TEST CHAPTER</HEAD>
	<DIV5 N="106" TYPE="PART"><HEAD>PART 106—PARALLEL REGS</HEAD>
	<SOURCE><PSPACE>48 FR 8, Jan. 1, 1993</PSPACE></SOURCE>
	<DIV8 N="§ 106.2" TYPE="SECTION"><HEAD>§ 106.2   Under chapter two.</HEAD><P>Second chapter text.</P></DIV8></DIV5>
	</DIV3>
	<DIV5 N="200" TYPE="PART"><HEAD>PART 200—NO DATE PART</HEAD><P>Body without citations.</P></DIV5>
<DIV6 N="A" TYPE="APPENDIX"><HEAD>APPENDIX A ORPHAN TO CHAPTER</HEAD><P>Orphan text.</P></DIV6>
</DIV1>
</ECFRBRWS></BODY></TEXT>
</DLPSTEXTCLASS>`

func ecfrFixtureDir(t *testing.T, dataDir string) {
	t.Helper()
	dir := filepath.Join(dataDir, "incoming", "us", "ECFR")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ECFR-title99.xml"), []byte(ecfrFixture), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunECFRIngest(t *testing.T) {
	dir := t.TempDir()
	ecfrFixtureDir(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	rep, err := RunECFRIngest(dir, db, ECFRIngestOptions{})
	if err != nil {
		t.Fatalf("ECFR 入库应成功: %v", err)
	}
	if rep.Parts != 12 || rep.Imported != 7 || rep.Articles != 10 {
		t.Errorf("总计数失真: parts=%d imported=%d articles=%d", rep.Parts, rep.Imported, rep.Articles)
	}
	for st, want := range map[string]int{"ok": 7, "merged": 1, "skip_reserved": 1, "skip_no_date": 1, "skip_noname": 2} {
		if rep.Counts[st] != want {
			t.Errorf("状态 %s 计数失真: got %d want %d", st, rep.Counts[st], want)
		}
	}
	if rep.FutureNoteParts != 1 {
		t.Errorf("未来生效注记 part 计数失真: %d", rep.FutureNoteParts)
	}
	if len(rep.SkippedNoDate) != 1 || !strings.Contains(rep.SkippedNoDate[0].Reason, "PART 200") {
		t.Errorf("skip_no_date 应逐条列明: %+v", rep.SkippedNoDate)
	}
	if len(rep.OrphanAppendix) != 1 || !strings.Contains(rep.OrphanAppendix[0].Ref, "APPENDIX A ORPHAN") {
		t.Errorf("章级孤儿附录应逐条上报: %+v", rep.OrphanAppendix)
	}
	if len(rep.SkippedNoName) != 2 {
		t.Errorf("无名空壳应逐条上报 NODE 定位: %+v", rep.SkippedNoName)
	}
	for _, s := range rep.SkippedNoName {
		if !strings.Contains(s.Reason, "NODE 99:1.1.1.1.") {
			t.Errorf("skip_noname 应带 NODE 定位: %+v", s)
		}
	}

	var jur, status, lang string
	if err := db.QueryRow(`SELECT jurisdiction FROM law WHERE law_id='us_ecfr_t99_p100'`).Scan(&jur); err != nil {
		t.Fatal(err)
	}
	if jur != "US" {
		t.Errorf("jurisdiction 未按效力等级推导: %q", jur)
	}
	if err := db.QueryRow(`SELECT confirm_status, lang FROM document WHERE doc_id='us_ecfr_t99_p100'`).
		Scan(&status, &lang); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || lang != "eng" {
		t.Errorf("人工闸口/语言失真: %s %s", status, lang)
	}
	var eff string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='us_ecfr_t99_p100'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "1999-03-16" { // 取注记内 ≤今日 的最新日期，未来注记不取
		t.Errorf("生效日失真（应 1999-03-16，未来注记不取）: %s", eff)
	}
	// 条文号照录 N 属性原文；纯标题节只留条号不造正文。
	var no, content string
	if err := db.QueryRow(`SELECT article_no, content FROM article WHERE doc_id='us_ecfr_t99_p100'
		AND article_no='§ 100.1'`).Scan(&no, &content); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "act") || !strings.Contains(content, "honestly") {
		t.Errorf("内联 E 文本丢失: %q", content)
	}
	if err := db.QueryRow(`SELECT content FROM article WHERE doc_id='us_ecfr_t99_p101'`).Scan(&content); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(content) != "§ 101.1 Reserved heading" && content != "§ 101.1" {
		t.Errorf("纯标题节失真: %q", content)
	}
	// xml/ 层归档 part 原文切片。
	if b, err := os.ReadFile(filepath.Join(dir, "xml", "us_ecfr_t99_p100.xml")); err != nil ||
		!strings.Contains(string(b), `<DIV5 N="100"`) {
		t.Errorf("part 切片未归档 xml/ 层: %v", err)
	}
	// FTS 与 article 一致。
	var nArt, nFts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_ecfr_t99_p100'`).Scan(&nArt); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id='us_ecfr_t99_p100'`).Scan(&nFts); err != nil {
		t.Fatal(err)
	}
	if nArt != 3 || nFts != 1 {
		t.Errorf("条数失真: %d %d", nArt, nFts)
	}
	// 同号 div（两个 Appendix A）：同一行按原文顺序全文并入，notes 如实披露。
	var artContent string
	if err := db.QueryRow(`SELECT content FROM article WHERE doc_id='us_ecfr_t99_p100' AND article_no='Appendix A'`).Scan(&artContent); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(artContent, "First appendix text") || !strings.Contains(artContent, "Second appendix text") {
		t.Errorf("同号重复 div 应全文并入同一行: %q", artContent)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "provenance", "us_ecfr_t99_p100.json")); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(raw), "原文同号 div 重复：Appendix A ×2") {
		t.Errorf("溯源应披露同号重复: %s", raw)
	}
	// HEAD 编号细分：N="104" 实为 PART 104-1/104-2，各自成法不互盖。
	var name string
	if err := db.QueryRow(`SELECT name FROM law WHERE law_id='us_ecfr_t99_p104.1'`).Scan(&name); err != nil || name != "PART 104-1—FIRST SPLIT" {
		t.Errorf("HEAD 细分 p104.1 失真: %q %v", name, err)
	}
	if err := db.QueryRow(`SELECT name FROM law WHERE law_id='us_ecfr_t99_p104.2'`).Scan(&name); err != nil || name != "PART 104-2—SECOND SPLIT" {
		t.Errorf("HEAD 细分 p104.2 失真: %q %v", name, err)
	}
	// CONTINUED 分段：一部法两文全存，生效日取分段最新。
	if err := db.QueryRow(`SELECT name FROM law WHERE law_id='us_ecfr_t99_p105'`).Scan(&name); err != nil || name != "PART 105—CONTINUOUS REGS" {
		t.Errorf("分段并入法名失真: %q %v", name, err)
	}
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='us_ecfr_t99_p105'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "1991-01-01" {
		t.Errorf("分段并入生效日应取分段最新: %s", eff)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_ecfr_t99_p105'`).Scan(&nArt); err != nil {
		t.Fatal(err)
	}
	if nArt != 2 {
		t.Errorf("分段并入条文应两段全存: %d", nArt)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "provenance", "us_ecfr_t99_p105.json")); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(raw), "源码按章分段印刷共 2 段") {
		t.Errorf("溯源应披露分段并入: %s", raw)
	}
	// 同号平行 part：章号区分 law_id，法名括注章 HEAD 原文。
	for wantID, wantName := range map[string]string{
		"us_ecfr_t99_p106_c1": "PART 106—PARALLEL REGS（CHAPTER I—TEST CHAPTER）",
		"us_ecfr_t99_p106_c2": "PART 106—PARALLEL REGS（CHAPTER II—SECOND TEST CHAPTER）",
	} {
		if err := db.QueryRow(`SELECT name FROM law WHERE law_id=?`, wantID).Scan(&name); err != nil || name != wantName {
			t.Errorf("章级括注 %s 失真: %q %v", wantID, name, err)
		}
	}

	// 重跑幂等：已入库 part 全部 skip_dup_db，不再新写。
	rep2, err := RunECFRIngest(dir, db, ECFRIngestOptions{})
	if err != nil {
		t.Fatalf("重跑应成功: %v", err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] != 8 {
		t.Errorf("重跑幂等失真: %+v", rep2.Counts)
	}
}

func TestRunECFRIngestDryRun(t *testing.T) {
	dir := t.TempDir()
	ecfrFixtureDir(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	rep, err := RunECFRIngest(dir, db, ECFRIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["dry_run"] != 8 || rep.Imported != 0 || rep.Articles != 10 {
		t.Errorf("dry-run 计数失真: %+v", rep.Counts)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM law WHERE law_id LIKE 'us_ecfr_%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("dry-run 不得写库（law 行 %d）", n)
	}
}

// TestRunECFRIngestTitleMismatch 包体 IDNO 与文件名 title 号不符 = 拿错包/清单
// 被篡改，fail-closed 整包拒绝。
func TestRunECFRIngestTitleMismatch(t *testing.T) {
	dir := t.TempDir()
	ecfrFixtureDir(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := os.WriteFile(filepath.Join(dir, "incoming", "us", "ECFR", "ECFR-title98.xml"),
		[]byte(ecfrFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunECFRIngest(dir, db, ECFRIngestOptions{DryRun: true}); err == nil ||
		!strings.Contains(err.Error(), "不一致") {
		t.Fatalf("IDNO 与文件名不符必须 fail-closed: %v", err)
	}
}
