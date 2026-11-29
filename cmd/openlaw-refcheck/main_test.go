// main_test.go 发布闸口退出码与 HTML 链接的离线端到端测试（design §7/§10 P3）。
// 布景直接 SQL + manifest 签名（同 validate/refcheck_test 纪律，离线可跑）：
// 已废止引用 = 新增缺陷候选 → 退出码 3；unresolved 新增不阻断；同基准重跑 = 0。
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
	"github.com/futuremeng/OpenLaw/validate"
)

// fixtureCorpus 建最小语料：lA《引用办法》现行条文引用 lB《废止法》（已废止）。
// quote 决定引用条文内容；返回数据目录。
func fixtureCorpus(t *testing.T, quote string) string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "db"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	doc := func(id string) {
		content := []byte("%PDF-1.4 gate " + id + "\n")
		if err := os.WriteFile(filepath.Join(dir, "pdf", id+".pdf"), content, 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(content)
		if _, err := db.Exec(`INSERT INTO document(doc_id, file_name, file_path, file_size, sha256, hash_algo, hash_computed_at, confirm_status)
			VALUES(?,?,?,?,?, 'SHA-256', '2026-01-01T00:00:00Z', 'confirmed')`,
			id, id+".pdf", "pdf/"+id+".pdf", len(content), hex.EncodeToString(sum[:])); err != nil {
			t.Fatal(err)
		}
	}
	doc("dA")
	doc("dB")
	if _, err := db.Exec(`INSERT INTO law(law_id, name) VALUES('lA','引用办法'),('lB','废止法')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_version(version_id, law_id, version_no, effective_date, expire_date, doc_id, lang)
		VALUES('lA_v1','lA','v1','2021-01-01',NULL,'dA','zho'),
		('lB_v1','lB','v1','2015-01-01','2020-01-01','dB','zho'),
		('lB_v2','lB','v2','2020-01-01','2024-01-01','dB','zho')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO article(article_id, version_id, article_no, content, md_path, doc_id, parser_version)
		VALUES('a1','lA_v1','第一条',?, 'md/a1.md', 'dA', 'test')`, quote); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(t.TempDir(), "sign.key")
	if err := validate.GenerateKey(key); err != nil {
		t.Fatal(err)
	}
	if err := validate.BuildManifest(dir, key, "", ""); err != nil {
		t.Fatal(err)
	}
	return dir
}

func emptyPrev(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "prev.jsonl")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func readAll(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestGateDefectBlocksRelease 引用已废止法规 = 新增缺陷候选 → 退出码 3；
// HTML 明细带指向留证文件的相对链接（file_path 以 document 表为准）。
func TestGateDefectBlocksRelease(t *testing.T) {
	dir := fixtureCorpus(t, "依照《废止法》第五条的规定，予以处理。")
	out := filepath.Join(t.TempDir(), "new.jsonl")
	html := filepath.Join(dir, "reports", "findings.html")
	if err := os.MkdirAll(filepath.Dir(html), 0o755); err != nil {
		t.Fatal(err)
	}
	rc := run([]string{"-data", dir, "-T", "2026-01-01",
		"-diff", emptyPrev(t), "-out", out, "-html", html})
	if rc != 3 {
		t.Fatalf("新增缺陷候选必须红灯退出码 3，实得 %d", rc)
	}
	page := readAll(t, html)
	for _, s := range []string{"问题明细", `href="../pdf/dA.pdf"`, "被引法规已废止",
		"缺陷候选", "待复核", `<span class="miss">缺失（语料未标注发布批次）</span>`} {
		if !strings.Contains(page, s) {
			t.Errorf("HTML 缺少 %q", s)
		}
	}
	if strings.Contains(page, "file://") || strings.Contains(page, `<a href="/`) {
		t.Error("留证链接必须相对报告路径，不得是绝对路径")
	}
}

// TestGateRerunPasses same 基准重跑：新增为 0 → 退出码 0。
func TestGateRerunPasses(t *testing.T) {
	dir := fixtureCorpus(t, "依照《废止法》第五条的规定，予以处理。")
	out := filepath.Join(t.TempDir(), "cur.jsonl")
	if rc := run([]string{"-data", dir, "-T", "2026-01-01", "-out", out}); rc != 0 {
		t.Fatalf("无 -diff 不改退出码，实得 %d", rc)
	}
	if rc := run([]string{"-data", dir, "-T", "2026-01-01", "-diff", out, "-out", out}); rc != 0 {
		t.Fatalf("同基准重跑应通过，实得 %d", rc)
	}
}

// TestGateCoverageNotBlocking unresolved（目标未入库）新增不得阻断发布。
func TestGateCoverageNotBlocking(t *testing.T) {
	dir := fixtureCorpus(t, "适用《未入库法》第十一条。")
	if rc := run([]string{"-data", dir, "-T", "2026-01-01",
		"-diff", emptyPrev(t), "-out", filepath.Join(t.TempDir(), "n.jsonl")}); rc != 0 {
		t.Fatalf("unresolved 新增不是缺陷候选，必须放行，实得 %d", rc)
	}
}

// TestGateMissingPrevBasis 基准缺失 = 首次审计，按全量新增判定，不得当错误退出。
func TestGateMissingPrevBasis(t *testing.T) {
	dir := fixtureCorpus(t, "依照《废止法》第五条的规定，予以处理。")
	missing := filepath.Join(t.TempDir(), "nope.jsonl")
	if rc := run([]string{"-data", dir, "-T", "2026-01-01",
		"-diff", missing, "-out", filepath.Join(t.TempDir(), "n.jsonl")}); rc != 3 {
		t.Fatalf("首次审计有缺陷候选仍应红灯，实得 %d", rc)
	}
}

// TestGateErrorsExit2 库打不开=2；损坏基准=2。
func TestGateErrorsExit2(t *testing.T) {
	dir := fixtureCorpus(t, "依照《废止法》第五条的规定，予以处理。")
	if rc := run([]string{"-data", filepath.Join(t.TempDir(), "ghost"),
		"-T", "2026-01-01"}); rc != 2 {
		t.Fatalf("库打不开应退出码 2，实得 %d", rc)
	}
	bad := filepath.Join(t.TempDir(), "bad.jsonl")
	if err := os.WriteFile(bad, []byte("not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := run([]string{"-data", dir, "-T", "2026-01-01", "-out", filepath.Join(t.TempDir(), "n.jsonl"), "-diff", bad}); rc != 2 {
		t.Fatalf("损坏基准应退出码 2，实得 %d", rc)
	}
}
