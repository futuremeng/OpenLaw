package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// compsPkgFull 测试包（可参数化 currentThrough/processedDate/title/fileId）：
// 版本链入账测试用（快照日依据与真重复判据）。
func compsPkgFull(fileID, title, congress, docNumber, approvedDate, currentThrough, processedDate string) string {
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
	if currentThrough != "" {
		meta += "<currentThroughPublicLaw>" + currentThrough + "</currentThroughPublicLaw>"
	}
	if processedDate != "" {
		meta += "<processedDate>" + processedDate + "</processedDate>"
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

type compsVersionRow struct {
	VersionNo, Effective, Expire string
	Seq                          int
}

func compsVersionRows(t *testing.T, db *store.DB, lawID string) []compsVersionRow {
	t.Helper()
	rows, err := db.DB.Query(`SELECT version_no, effective_date, COALESCE(expire_date,''), COALESCE(version_seq,0)
		FROM law_version WHERE law_id=? ORDER BY effective_date, version_id`, lawID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []compsVersionRow
	for rows.Next() {
		var r compsVersionRow
		if err := rows.Scan(&r.VersionNo, &r.Effective, &r.Expire, &r.Seq); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// TestRunCOMPSIngestRevisionChain 修订链（SSA 七卷编纂形态）：同篇异快照
// 定档包按版本链入账——已入库制定版本序 1 闭合于首个定档快照日，定档版本
// 序 2 至现行（链式闭合，末卷开放）；快照日依据=processedDate 照录（在库未解出）。
func TestRunCOMPSIngestRevisionChain(t *testing.T) {
	dir, db := setupCOMPSTest(t, map[string]string{
		"COMPS-16446.xml": compsPkgFull("16446", "Social Security Act", "74", "ch531", "1935-08-14", "117–328", "2023-03-10"),
		"COMPS-8766.xml":  compsPkgFull("8766", "SOCIAL SECURITY ACT", "74", "ch531", "1935-08-14", "115–165", "2023-07-21"),
	})
	// 第一跑即完整链路：制定本包入库 + 异卷定档包版本链入账（已入库核对
	// 先于撞号判定，同一跑内收敛——实跑 1,118 包单跑处置）。
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 2 || rep.Counts["ok"] != 2 {
		t.Fatalf("制定本包+定档版本链应入库 2，实际 %+v", rep.Counts)
	}
	vers := compsVersionRows(t, db, "us_comps_pl74_ch531")
	if len(vers) != 2 {
		t.Fatalf("应两版本，实际 %d", len(vers))
	}
	if vers[0].Seq != 1 || vers[0].Expire != "2023-07-21" {
		t.Errorf("制定版本应序 1 闭合约 2023-07-21（首定档快照日），实际 %+v", vers[0])
	}
	if vers[1].Seq != 2 || vers[1].Expire != "" || vers[1].Effective != "2023-07-21" {
		t.Errorf("定档版本应序 2 至现行（快照日 2023-07-21 照录），实际 %+v", vers[1])
	}
	// 依据照录：provenance 快照日依据（processedDate 未解出标注）。
	prov, err := os.ReadFile(filepath.Join(dir, "provenance", "us_comps_pl74_ch531_v8766.json"))
	if err != nil {
		t.Fatalf("定档版本 provenance 缺失: %v", err)
	}
	if !strings.Contains(string(prov), "GPO 转换日") || !strings.Contains(string(prov), "2023-07-21") {
		t.Errorf("provenance 应照录快照日依据: %s", string(prov)[:300])
	}
	// 幂等复跑：两包皆已入库本包 → skip_dup_db（不再入账）。
	rep2, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] != 2 {
		t.Fatalf("幂等复跑应全 skip_dup_db，实际 %+v", rep2.Counts)
	}
	vers2 := compsVersionRows(t, db, "us_comps_pl74_ch531")
	if len(vers2) != 2 {
		t.Fatalf("幂等复跑动了版本数: %d", len(vers2))
	}
}

// TestRunCOMPSIngestParallelSections 并行篇（分篇编纂/孪生异卷形态）：标题异源
// 定档包版本链入账——已入库篇保持开放（序 1），定档篇序 2 至现行；区间重叠是
// 并行篇文本事实（AllowParallel 放行），不伪装成修订链闭合。
func TestRunCOMPSIngestParallelSections(t *testing.T) {
	dir, db := setupCOMPSTest(t, map[string]string{
		"COMPS-10917.xml": compsPkgFull("10917", "River and Harbor Act of 1968 (Secs. 111 and 117)", "90", "483", "1968-08-13", "118–272", "2025-01-01"),
		"COMPS-1117.xml":  compsPkgFull("1117", "Flood Control Act of 1968-(Recreational User Fees)", "90", "483", "1968-08-13", "118–272", "2025-02-07"),
	})
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 2 {
		t.Fatalf("并行篇应制定+版本链入账 2，实际 %+v", rep.Counts)
	}
	vers := compsVersionRows(t, db, "us_comps_pl90_483")
	if len(vers) != 2 {
		t.Fatalf("应两版本，实际 %d", len(vers))
	}
	if vers[0].Seq != 1 || vers[0].Expire != "" {
		t.Errorf("已入库篇应序 1 保持开放（并行篇），实际 %+v", vers[0])
	}
	if vers[1].Seq != 2 || vers[1].Expire != "" {
		t.Errorf("并行篇定档版本应序 2 至现行，实际 %+v", vers[1])
	}
	// 干跑误伤修正：复跑干跑，本包 skip_dup_db 不标冲突。
	dry, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry.Conflicts) != 0 {
		t.Errorf("误伤修正后干跑不应有冲突（已入库本包），实际 %+v", dry.Conflicts)
	}
	if dry.Counts["skip_dup_db"] != 2 {
		t.Errorf("干跑应两包皆 skip_dup_db 本包，实际 %+v", dry.Counts)
	}
}

// TestRunCOMPSIngestTrueDuplicate 真重复（18092/10429 实核同款）：标题同源 +
// currentThrough 同 + 去 fileId/processedDate 后字节全等 → 销账保持不进版本链。
func TestRunCOMPSIngestTrueDuplicate(t *testing.T) {
	dir, db := setupCOMPSTest(t, map[string]string{
		"COMPS-10429.xml": compsPkgFull("10429", "Coast Guard and Maritime Transportation Act of 2006", "109", "241", "2006-07-11", "116–283", "2025-01-01"),
		"COMPS-18092.xml": compsPkgFull("18092", "Coast Guard and Maritime Transportation Act of 2006", "109", "241", "2006-07-11", "116–283", "2025-02-28"),
	})
	rep, err := RunCOMPSIngest(dir, db, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Counts["skip_dup_db"] != 1 {
		t.Fatalf("真重复应销账 skip_dup_db 不进版本链，实际 %+v", rep.Counts)
	}
	vers := compsVersionRows(t, db, "us_comps_pl109_241")
	if len(vers) != 1 {
		t.Fatalf("真重复不应进版本链（应 1 版本），实际 %d", len(vers))
	}
}

// TestRunCOMPSIngestDryRunVersionChainPending 干跑态：异卷定档包报「版本链待入账」
// 冲突并照录快照日依据（试采不写入）。
func TestRunCOMPSIngestDryRunVersionChainPending(t *testing.T) {
	// 中断场景：先只入库制定本包（模拟实跑中断），干跑复跑 → 定档包报
	// 「版本链待入账」冲突并照录快照日依据（试采不写入）。
	dir2, db2 := setupCOMPSTest(t, map[string]string{
		"COMPS-10916.xml": compsPkgFull("10916", "SECTION 107 OF THE RIVER AND HARBOR ACT OF 1960", "86", "645", "1960-07-14", "117–263", "2023-01-01"),
	})
	if _, err := RunCOMPSIngest(dir2, db2, COMPSIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir2, "incoming", "us", "COMPS", "COMPS-10922.xml"),
		[]byte(compsPkgFull("10922", "SECTION 206 OF THE FLOOD CONTROL ACT OF 1960", "86", "645", "1960-07-14", "117–263", "2023-01-13")), 0o644); err != nil {
		t.Fatal(err)
	}
	dry, err := RunCOMPSIngest(dir2, db2, COMPSIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry.Conflicts) != 1 {
		t.Fatalf("中断场景干跑应报版本链待入账 1，实际 %+v", dry.Conflicts)
	}
	if !strings.Contains(dry.Conflicts[0].Reason, "版本链待入账") || !strings.Contains(dry.Conflicts[0].Reason, "快照日依据") {
		t.Errorf("干跑冲突应照录判据与快照日依据: %s", dry.Conflicts[0].Reason)
	}
	// 实跑补账后干跑：已入库本包 skip_dup_db，不报冲突。
	rep2, err := RunCOMPSIngest(dir2, db2, COMPSIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 1 {
		t.Fatalf("实跑补账应入账 1，实际 %+v", rep2.Counts)
	}
	dry2, err := RunCOMPSIngest(dir2, db2, COMPSIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry2.Conflicts) != 0 || dry2.Counts["skip_dup_db"] != 2 {
		t.Errorf("补账后干跑应全 skip_dup_db 本包，实际 %+v", dry2.Counts)
	}
}

// TestRunFROPSEIngestRepublish EO 同号重刊（13526/13719/14388 实核同款）：
// 刊期日不同签署日同 → 第二份按版本链入账版本 2（生效日=重刊刊期日照录），
// 已入库版本序 1 闭合于该日；文本全等 → 重刊同文判据照录。
func TestRunFROPSEIngestRepublish(t *testing.T) {
	daily := func(dateText, body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?>
<FEDREG>
  <VOL>90</VOL><NO>15</NO><DATE>` + dateText + `</DATE>
  <PRESDOCS><PRESDOCU>
    <EXECORD>
      <EXECORDR>Executive Order 14145 of January 19, 2025</EXECORDR>
      <HD SOURCE="HED">Helping Left-Behind Communities Make a Comeback</HD>
      <FP>` + body + `</FP>
    </EXECORD>
  </PRESDOCU></PRESDOCS>
</FEDREG>`
	}
	zips := map[string]string{}
	zips["FR-2025.zip"] = frZipWithIssue(t, "2025", daily("Friday, January 24, 2025", "First publication text."), map[string]string{})
	// 第二份：不同刊期日（同号重刊）。
	zips["FR-2025b.zip"] = frZipWithIssue(t, "2025", daily("Monday, February 3, 2025", "First publication text."), map[string]string{})
	_ = zips
	dir, db := setupFRTest(t, map[string]string{
		"FR-2025.zip": frZipWithIssue(t, "2025", daily("Friday, January 24, 2025", "First publication text."), map[string]string{}),
	})
	// 首份入库。
	rep, err := RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 {
		t.Fatalf("首份应入库 1，实际 %d", rep.Imported)
	}
	// 重刊第二份：不同刊期日 → 版本链入账。
	if err := os.WriteFile(filepath.Join(dir, "incoming", "us", "FR", "FR-2025.zip"),
		[]byte(frZipWithIssue(t, "2025", daily("Friday, January 24, 2025", "First publication text."), map[string]string{
			"FR-2025-02-03/FR-2025-02-03.xml": daily("Monday, February 3, 2025", "First publication text."),
		})), 0o644); err != nil {
		t.Fatal(err)
	}
	rep2, err := RunFROPSEIngest(dir, db, FROPSEOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 1 || rep2.Counts["ok"] != 1 {
		t.Fatalf("重刊第二份应版本链入账 1，实际 %+v", rep2.Counts)
	}
	vers, err := db.DB.Query(`SELECT version_no, effective_date, COALESCE(expire_date,''), COALESCE(version_seq,0), doc_id
		FROM law_version WHERE law_id='us_fr_eo14145' ORDER BY effective_date`)
	if err != nil {
		t.Fatal(err)
	}
	defer vers.Close()
	type row struct {
		VersionNo, Eff, Exp string
		Seq                 int
		DocID               string
	}
	var rows []row
	for vers.Next() {
		var r row
		if err := vers.Scan(&r.VersionNo, &r.Eff, &r.Exp, &r.Seq, &r.DocID); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if len(rows) != 2 {
		t.Fatalf("应两版本，实际 %d", len(rows))
	}
	if rows[0].Seq != 1 || rows[0].Exp != "2025-02-03" {
		t.Errorf("已入库版本应序 1 闭合于重刊刊期日 2025-02-03，实际 %+v", rows[0])
	}
	if rows[1].Seq != 2 || rows[1].Eff != "2025-02-03" || rows[1].Exp != "" || rows[1].DocID != "us_fr_eo14145_r2" {
		t.Errorf("重刊版本应序 2 生效 2025-02-03 至现行 doc_id=_r2，实际 %+v", rows[1])
	}
	// 判据照录：重刊同文。
	prov, err := os.ReadFile(filepath.Join(dir, "provenance", "us_fr_eo14145_r2.json"))
	if err != nil {
		t.Fatalf("重刊版本 provenance 缺失: %v", err)
	}
	if !strings.Contains(string(prov), "重刊同文") {
		t.Errorf("provenance 应照录重刊判据（文本全等）: %s", string(prov)[:300])
	}
}
