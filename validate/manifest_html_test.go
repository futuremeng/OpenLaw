// manifest_html_test.go html 留证层纳入防篡改校验（引用审计 P3 后续决策）：
// html 保存条目是部分语料的唯一留证文件，此前 manifest 只扫 pdf/docx/txt，
// 导致 html 引用方的缺陷候选整批被降级为「证据不足」（真实语料实测 206 条）。
// 纳入后 CheckDocument 必须能对其给出真实链路判定；未纳入前该行为不得静默通过。
package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestCoversHTMLLayer(t *testing.T) {
	dir, db, _ := setupChainFixture(t)

	htmlDir := filepath.Join(dir, "html")
	if err := os.MkdirAll(htmlDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("<html>d2</html>\n")
	if err := os.WriteFile(filepath.Join(htmlDir, "d2.html"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	if _, err := db.Exec(`INSERT INTO law(law_id, name) VALUES('l2','测试法二')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO document(doc_id, file_name, file_path, file_size, sha256, hash_algo, hash_computed_at, confirm_status)
		VALUES('d2','d2.html','html/d2.html', ?, ?, 'SHA-256', '2026-01-01T00:00:00Z', 'confirmed')`,
		len(content), hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_version(version_id, law_id, version_no, effective_date, doc_id)
		VALUES('l2_v1','l2','v1','2020-01-01','d2')`); err != nil {
		t.Fatal(err)
	}

	if issues := CheckDocument(db, dir, "d2"); len(issues) == 0 {
		t.Fatal("manifest 生成前 html 文档必须报断链")
	}
	if err := BuildManifest(dir, keyPath(t), "", ""); err != nil {
		t.Fatal(err)
	}
	if issues := CheckDocument(db, dir, "d2"); len(issues) != 0 {
		t.Fatalf("html 层纳入 manifest 后链路应完好，实际: %+v", issues)
	}

	// 篡改 html 留证文件必须命中哈希断言（OL-1007），与 pdf/docx 同权。
	if err := os.WriteFile(filepath.Join(htmlDir, "d2.html"), []byte("<html>TAMPERED</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues := CheckDocument(db, dir, "d2")
	if len(issues) == 0 || issues[0].ErrorCode != CodeHashFail {
		t.Fatalf("html 篡改应命中 OL-1007，实际: %+v", issues)
	}
}
