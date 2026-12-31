package ingest

import (
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/parse"
)

// frTestIssueSplittable 含一份可拆 EO（14150，三节 + 序言）与一份不可拆
// 修正令（14145 单标记，同 frTestIssue 形态）。
const frTestIssueSplittable = `<?xml version="1.0" encoding="UTF-8"?>
<FEDREG>
  <VOL>90</VOL><NO>15</NO><DATE>Friday, January 24, 2025</DATE>
  <PRESDOCS><PRESDOCU>
    <EXECORD>
      <EXECORDR>Executive Order 14150 of January 19, 2025</EXECORDR>
      <HD SOURCE="HED">Example Sectional Order</HD>
      <FP>By the authority vested in me, it is hereby ordered:</FP>
      <FP><E T="04">Section 1</E>. <E T="03">Policy.</E> First policy text.</FP>
      <FP>(a) Subsection detail.</FP>
      <FP><E T="04">Sec. 2</E>. <E T="03">Definitions.</E> Second section text.</FP>
      <FP><E T="04">Sec. 3</E>. <E T="03">General Provisions.</E> Nothing shall be construed.</FP>
    </EXECORD>
    <EXECORD>
      <EXECORDR>Executive Order 14145 of January 19, 2025</EXECORDR>
      <HD SOURCE="HED">Helping Left-Behind Communities Make a Comeback</HD>
      <FP>By the authority vested in me as President, it is hereby ordered as follows:</FP>
      <FP><E T="04">Section 1</E>. <E T="03">Policy.</E> Whole-of-government approach.</FP>
    </EXECORD>
  </PRESDOCU></PRESDOCS>
</FEDREG>`

// TestRunFROSectionSplit 真实链路：先全文即一节入库，再节级拆分重建——
// 可拆令重建为 序言+三节（parser_version 升 fr-us-sec、回落 pending）；
// 不可拆令保持全文形态不动；恒等式成立；复跑幂等（已拆分零写入）。
func TestRunFROSectionSplit(t *testing.T) {
	zbody := frZipWithIssue(t, "2025", frTestIssueSplittable, nil)
	dir, db := setupFRTest(t, map[string]string{"FR-2025.zip": zbody})

	// ① 先按既有路径全文即一节入库。
	ing, err := RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ing.Imported != 2 {
		t.Fatalf("前置入库应 2 令，实际 %d", ing.Imported)
	}
	// ② 拆分重建。
	rep, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rebuilt != 1 || rep.KeptWhole != 1 {
		t.Fatalf("dry-run 应 可拆 1 / 不可拆 1，实际 rebuilt=%d kept=%d", rep.Rebuilt, rep.KeptWhole)
	}
	var nDoc int
	_ = db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_fr_eo14150'`).Scan(&nDoc)
	if nDoc != 1 {
		t.Fatalf("dry-run 后不应写库，article 应仍 1 条，实际 %d", nDoc)
	}
	rep, err = RunFROSectionSplit(dir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rebuilt != 1 || rep.KeptWhole != 1 || rep.Failed != 0 ||
		rep.Execords != rep.Rebuilt+rep.KeptWhole {
		t.Fatalf("恒等式不成立: %+v", rep)
	}
	// ③ 重建后的条文形态：序言 + 三节，逐条非空，版本升 fr-us-sec。
	rows, err := db.Query(`SELECT article_no, content, parser_version FROM article
		WHERE doc_id='us_fr_eo14150' ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var no, content, pv string
		if err := rows.Scan(&no, &content, &pv); err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(content) == "" || pv != parse.ParserVersionFRSections {
			t.Fatalf("条 %q 形态失真: pv=%q content=%q", no, pv, content)
		}
		got = append(got, no)
	}
	want := []string{parse.EOSectionPreambleNo, "SEC. 1.", "SEC. 2.", "SEC. 3."}
	if len(got) != len(want) {
		t.Fatalf("条文应 %d 条（序言+三节），实际 %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("条号序失真: 应 %v 实得 %v", want, got)
		}
	}
	// 复核状态回落 pending（机器确认复跑另行落判）。
	var st string
	_ = db.QueryRow(`SELECT confirm_status FROM document WHERE doc_id='us_fr_eo14150'`).Scan(&st)
	if st != "pending" {
		t.Errorf("重建后应 pending，实际 %q", st)
	}
	// ④ 复跑幂等：已拆分零写入、不可拆仍如实计。
	rep2, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.SkipAlreadySplit != 1 || rep2.Rebuilt != 0 || rep2.KeptWhole != 1 || rep2.Failed != 0 {
		t.Fatalf("复跑幂等失真: %+v", rep2)
	}
}

// TestRunFROSectionSplitConfirmedDoc 回归例（2026-12-31 实跑事故）：真实库内
// 行政命令全部已经机器确认（review_log 有行），而 dropSameDayDoc 早期版本
// 未清 review_log/agent_review/relation 的 document 外键引用，导致
// DELETE FROM document 外键失败——条文已清而重导未成。本例在入库后补
// 复核记录再拆，另造半态（条文已清、document 残留）验修复路径可收敛。
func TestRunFROSectionSplitConfirmedDoc(t *testing.T) {
	zbody := frZipWithIssue(t, "2025", frTestIssueSplittable, nil)
	dir, db := setupFRTest(t, map[string]string{"FR-2025.zip": zbody})
	if _, err := RunFROPSEIngest(dir, db, FROPSEOptions{}); err != nil {
		t.Fatal(err)
	}
	// 机器确认形态：confirmed + review_log 行（真实库内 1,297 令的现状）。
	if _, err := db.Exec(`UPDATE document SET confirm_status='confirmed', confirm_source='agent'
		WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO review_log(doc_id, action, from_status, to_status, reviewer, reason, created_at)
		VALUES ('us_fr_eo14150','confirm','pending','confirmed','agent','机器确认（回归例）','2026-12-31T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	rep, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rebuilt != 1 || rep.Failed != 0 {
		t.Fatalf("已确认文档应可重建（清旧形态须断外键），实际: %+v", rep)
	}
	var nArts int
	_ = db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_fr_eo14150'`).Scan(&nArts)
	if nArts < 2 {
		t.Fatalf("重建后条文应≥ 2 条，实际 %d", nArts)
	}
	// 半态修复：清条文与版本但留 document 残行（前次失败现场），复跑应可修。
	if _, err := db.Exec(`DELETE FROM ref_flag WHERE citing_article_id IN
		(SELECT article_id FROM article WHERE doc_id='us_fr_eo14150')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM article WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM law_version WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM review_log WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	rep2, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Rebuilt != 1 || rep2.Failed != 0 {
		t.Fatalf("半态应可修（条文已清按可拆重建），实际: %+v", rep2)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='us_fr_eo14150'`).Scan(&nArts)
	if nArts < 2 {
		t.Fatalf("修复后条文应≥ 2 条，实际 %d", nArts)
	}
	// 14075 事故回归：document 整行也被前次失败吞掉（半态更深一层）——
	// 同法无任何版本无 doc 时应修复重建而非 SkipNotInDB。
	if _, err := db.Exec(`DELETE FROM ref_flag WHERE citing_article_id IN
		(SELECT article_id FROM article WHERE doc_id='us_fr_eo14150')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM article WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM law_version WHERE law_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	// import_log 是流水：断引用置 NULL 不删行（同 dropSameDayDoc 纪律）。
	if _, err := db.Exec(`UPDATE import_log SET doc_id=NULL WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM document WHERE doc_id='us_fr_eo14150'`); err != nil {
		t.Fatal(err)
	}
	rep3, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep3.Rebuilt != 1 || rep3.SkipNotInDB != 0 || rep3.Failed != 0 {
		t.Fatalf("doc 整行丢失应修复重建，实际: %+v", rep3)
	}
}

// TestRunFROSectionSplitIdentity 恒等自检的库内证明：重建后 序言+各节
// 拼接可逐字节还原重建前的全文条（拆分零丢失零重复）。
func TestRunFROSectionSplitIdentity(t *testing.T) {
	zbody := frZipWithIssue(t, "2025", frTestIssueSplittable, nil)
	dir, db := setupFRTest(t, map[string]string{"FR-2025.zip": zbody})
	if _, err := RunFROPSEIngest(dir, db, FROPSEOptions{}); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := db.QueryRow(`SELECT content FROM article WHERE doc_id='us_fr_eo14150'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFROSectionSplit(dir, db, FROSectionSplitOptions{}); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT article_no, content FROM article
		WHERE doc_id='us_fr_eo14150' ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var no, content string
		if err := rows.Scan(&no, &content); err != nil {
			t.Fatal(err)
		}
		parts = append(parts, content)
	}
	if strings.Join(parts, "\n\n") != before {
		t.Error("恒等：拆分条文拼接 != 重建前全文条")
	}
}
