package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/element"
	"github.com/futuremeng/OpenLaw/store"
)

// setupStatsDB 最小可溯源语料（同 element 包 setupDB 纪律）：l1/v1/条文 a1。
func setupStatsDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		`INSERT INTO law(law_id, name) VALUES('l1', '合同法')`,
		`INSERT INTO document(doc_id, file_name, file_path, file_size, sha256, hash_computed_at)
		 VALUES('d1','d1.pdf','pdf/d1.pdf',1,'aa','2026-01-01T00:00:00Z')`,
		`INSERT INTO law_version(version_id, law_id, version_no, effective_date, doc_id)
		 VALUES('l1_v1','l1','v1','1999-10-01','d1')`,
		`INSERT INTO article(article_id, version_id, article_no, content, md_path, doc_id, parser_version)
		 VALUES('a1','l1_v1','第二百一十条','自然人之间的借款合同，自贷款人提供借款时生效。','md/d1.md','d1','test')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

// TestRenderStatsEmptyHonest 零输出缺陷回归：element 表 0 行时 stats 不得静默，
// 必须如实报「缺失」并带可见补救指引（诚实展示纪律，演示圈复现：data/ 下零输出）。
func TestRenderStatsEmptyHonest(t *testing.T) {
	db := setupStatsDB(t)
	var buf bytes.Buffer
	n, err := renderStats(&buf, db)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("空表应报 0 行统计，实得 %d", n)
	}
	out := buf.String()
	if !strings.Contains(out, "构成要件 0 条") {
		t.Errorf("空表必须如实报 0 条：%q", out)
	}
	if !strings.Contains(out, "import -in") {
		t.Errorf("空表必须带可见补救指引（不得只挂 title）：%q", out)
	}
}

// TestRenderStatsCounts 有数据一态：按案由分组计数与三种复核状态如实对账，
// 且不触发空表提示。
func TestRenderStatsCounts(t *testing.T) {
	db := setupStatsDB(t)
	_, err := element.Import(db, []element.Input{
		{ElementID: "e1", ArticleID: "a1", CaseType: "民间借贷", Name: "借贷合意"},
		{ElementID: "e2", ArticleID: "a1", CaseType: "民间借贷", Name: "款项交付"},
		{ElementID: "e3", ArticleID: "a1", CaseType: "买卖合同", Name: "标的物交付"},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := element.Confirm(db, []string{"e1"}, "confirm", "王复核", "对照原文"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	n, err := renderStats(&buf, db)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("应按案由输出 2 行，实得 %d：%q", n, buf.String())
	}
	out := buf.String()
	for _, want := range []string{
		"民间借贷：共 2 | 已复核确认 1 | 待复核 1 | 已驳回 0",
		"买卖合同：共 1 | 已复核确认 0 | 待复核 1 | 已驳回 0",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("缺统计行 %q：%q", want, out)
		}
	}
	if strings.Contains(out, "0 条") {
		t.Errorf("有数据不得触发空表提示：%q", out)
	}
}
