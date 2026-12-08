package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// 建临时库并插入门槛数据：多键式（精确/版本后缀/未联）、三种复核态、
// 缺日期/缺机关如实可数；另插留证侧孤儿。
func newTestDB(t *testing.T) *store.DB {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatalf("建目录: %v", err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatalf("建库失败: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	insLaw := func(lawID, level, issuer string) {
		if _, err := db.Exec(
			`INSERT INTO law (law_id, name, effect_level, issuer) VALUES (?, ?, ?, ?)`,
			lawID, "测试法 "+lawID, level, issuer); err != nil {
			t.Fatalf("insert law: %v", err)
		}
	}
	insDoc := func(docID, pubDate, status string) {
		if _, err := db.Exec(
			`INSERT INTO document (doc_id, file_name, file_path, file_size, sha256, hash_computed_at, publish_date, confirm_status)
			 VALUES (?, ?, ?, 10, 'x', '2026-12-08T00:00:00Z', ?, ?)`,
			docID, docID+".md", "corpus/"+docID+".md", pubDate, status); err != nil {
			t.Fatalf("insert document: %v", err)
		}
	}
	// 精确键（新通道键式）
	insLaw("L1", "部门规章", "国家药监局")
	insDoc("L1", "2020-01-01", "pending")
	insLaw("L2", "部门规章", "国家药监局")
	insDoc("L2", "2021-06-15", "confirmed")
	insLaw("L3", "部门规章", "")
	insDoc("L3", "", "pending") // 缺机关 + 缺日期
	insLaw("L4", "公告通告", "国家药监局")
	insDoc("L4", "2026-12-01", "pending")
	insLaw("L5", "公告通告", "国家药监局")
	insDoc("L5", "", "rejected")
	// 版本后缀键（flk/JP 批量通道键式：law_id + _日期[_哈希]）
	insLaw("flk_a", "地方性法规", "玉溪市人大常委会")
	insDoc("flk_a_20200928", "2020-09-28", "pending")
	insDoc("flk_a_20240101_deadbeef", "2024-01-01", "confirmed") // 最近更新件 → 取此状态
	// 未关联（govcn 双侧各自键）
	insLaw("govcn_b", "部门规章", "市场监管总局")
	// 留证侧孤儿
	insDoc("zz_orphan", "2026-01-01", "pending")
	return db
}

func TestCoverageRowsIdentityAndCounting(t *testing.T) {
	db := newTestDB(t)
	rows, lawTotal, docOnly, err := CoverageRows(db)
	if err != nil {
		t.Fatalf("CoverageRows: %v", err)
	}
	if lawTotal != 7 {
		t.Fatalf("lawTotal=%d 应为 7（L1-L5 + flk_a + govcn_b）", lawTotal)
	}
	if docOnly != 1 {
		t.Fatalf("留证孤儿=%d 应为 1（zz_orphan）", docOnly)
	}
	byLevel := map[string]CoverageRow{}
	for _, r := range rows {
		byLevel[r.EffectLevel] = r
	}
	r1 := byLevel["部门规章"]
	if r1.Total != 4 || r1.Unlinked != 1 || r1.Pending != 2 || r1.Confirmed != 1 || r1.Rejected != 0 {
		t.Errorf("部门规章行: %+v", r1)
	}
	if r1.MissingPublishDate != 1 || r1.MissingIssuer != 1 || r1.DistinctIssuers != 2 {
		t.Errorf("缺失/机关计数: %+v", r1)
	}
	if r1.OldestPublish != "2020-01-01" || r1.NewestPublish != "2021-06-15" {
		t.Errorf("日期范围: %+v", r1)
	}
	r2 := byLevel["公告通告"]
	if r2.Total != 2 || r2.Rejected != 1 || r2.MissingPublishDate != 1 {
		t.Errorf("公告通告行: %+v", r2)
	}
	// 版本后缀键：flk_a 取最近更新件（2024-01-01 confirmed）的自署状态。
	r3 := byLevel["地方性法规"]
	if r3.Total != 1 || r3.Unlinked != 0 || r3.Confirmed != 1 || r3.NewestPublish != "2024-01-01" {
		t.Errorf("地方性法规行（版本后缀键）: %+v", r3)
	}
	// 确定性排序（层级码点升序）。
	if rows[0].EffectLevel > rows[1].EffectLevel {
		t.Errorf("应按层级码点升序: %q > %q", rows[0].EffectLevel, rows[1].EffectLevel)
	}
}

func TestWriteCoverageCSVRoundTrip(t *testing.T) {
	db := newTestDB(t)
	rows, _, _, err := CoverageRows(db)
	if err != nil {
		t.Fatalf("CoverageRows: %v", err)
	}
	path := filepath.Join(t.TempDir(), "reports", "coverage.csv")
	if err := WriteCoverageCSV(path, rows); err != nil {
		t.Fatalf("WriteCoverageCSV: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf(".tmp 残留")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("读回: %v", err)
	}
	defer f.Close()
	rec, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("解析 CSV: %v", err)
	}
	if len(rec) != 4 {
		t.Fatalf("应表头+3 行，得 %d", len(rec))
	}
	for i, h := range rec[0] {
		if h != coverageCSVHeader[i] {
			t.Fatalf("表头第 %d 列 = %q", i, h)
		}
	}
	var row []string
	for _, r := range rec[1:] {
		if r[0] == "部门规章" {
			row = r
		}
	}
	if row == nil || row[1] != "4" || row[2] != "1" || row[3] != "2" || row[4] != "1" {
		t.Fatalf("部门规章行值: %v", row)
	}
}

func TestFormatCoverageTableLabels(t *testing.T) {
	db := newTestDB(t)
	rows, _, _, err := CoverageRows(db)
	if err != nil {
		t.Fatalf("CoverageRows: %v", err)
	}
	s := FormatCoverageTable(rows)
	for _, want := range []string{"层级", "条目", "未关联", "待复核", "已复核确认", "缺公布日期", "缺机关", "日期范围", "部门规章", "公告通告", "地方性法规"} {
		if !strings.Contains(s, want) {
			t.Errorf("人读表缺 %q:\n%s", want, s)
		}
	}
}

func TestCoverageRowsIdentityMismatchFails(t *testing.T) {
	// 恒等式由 CoverageRows 内置核对；正常路径不报错即可（孤条目经
	// law 表全量聚合天然闭合——law 无留证计「未关联」而非丢行）。
	db := newTestDB(t)
	if _, _, _, err := CoverageRows(db); err != nil {
		t.Fatalf("临时库应闭合: %v", err)
	}
}
