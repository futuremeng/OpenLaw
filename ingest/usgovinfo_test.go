package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// usSitemapBody 一份最小可用的 govinfo 型 sitemapindex（两条子清单）。
const usSitemapBody = `<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <sitemap><loc>https://www.govinfo.gov/sitemap/bulkdata/ECFR/sitemap-0.xml</loc><lastmod>2026-10-30</lastmod></sitemap>
  <sitemap><loc>https://www.govinfo.gov/sitemap/bulkdata/ECFR/sitemap-1.xml</loc><lastmod>2026-10-30</lastmod></sitemap>
</sitemapindex>`

func testUSGovinfo(t *testing.T, robots string) *USGovinfo {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	files := map[string]string{"/sitemap/bulkdata/ECFR/sitemapindex.xml": usSitemapBody}
	srv := mockSite(t, robots, 200, files)
	return &USGovinfo{DataDir: dir, DB: db,
		Policy:      FetchPolicy{AllowHosts: []string{"127.0.0.1"}},
		MinInterval: 10 * time.Millisecond, SitemapBase: srv.URL + "/sitemap/bulkdata"}
}

func importLogRows(t *testing.T, db *store.DB) []struct{ result, reason string } {
	t.Helper()
	rows, err := db.Query(`SELECT result, reason FROM import_log WHERE source_url LIKE '%sitemapindex.xml%' ORDER BY import_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []struct{ result, reason string }
	for rows.Next() {
		var r struct{ result, reason string }
		if err := rows.Scan(&r.result, &r.reason); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// TestUSGovinfoSitemap 骨架端到端（httptest 离线）：robots 开放 → 清单解析、
// 原始留证落 incoming/、import_log 留成功痕。
func TestUSGovinfoSitemap(t *testing.T) {
	u := testUSGovinfo(t, "User-agent: *\nAllow: /\n")
	idx, err := u.FetchSitemapIndex(context.Background(), "ecfr")
	if err != nil {
		t.Fatalf("清单拉取应成功: %v", err)
	}
	if idx.Collection != "ECFR" || len(idx.Locs) != 2 {
		t.Errorf("清单解析错: %+v", idx)
	}
	raw := filepath.Join(u.DataDir, idx.RawPath)
	bodyB, err := os.ReadFile(raw)
	if err != nil {
		t.Fatalf("留证文件缺失: %v", err)
	}
	body := string(bodyB)
	if !strings.Contains(body, "sitemap-1.xml") {
		t.Error("留证必须保存原始响应本体")
	}
	if idx.SHA256 == "" {
		t.Error("留证必须带 SHA-256")
	}
	logs := importLogRows(t, u.DB)
	if len(logs) != 1 || logs[0].result != "success" {
		t.Errorf("import_log 应留一条成功痕: %+v", logs)
	}
}

// TestUSGovinfoRobotsFailClosed 站点 Disallow: / → 拒绝并留 failed 痕（不留假成功）。
func TestUSGovinfoRobotsFailClosed(t *testing.T) {
	u := testUSGovinfo(t, "User-agent: *\nDisallow: /\n")
	if _, err := u.FetchSitemapIndex(context.Background(), "ECFR"); err == nil ||
		!strings.Contains(err.Error(), "robots 策略拒绝") {
		t.Fatalf("robots 禁止必须 fail-closed: %v", err)
	}
	logs := importLogRows(t, u.DB)
	if len(logs) != 1 || logs[0].result != "failed" {
		t.Errorf("拒绝也应留痕: %+v", logs)
	}
}

// TestUSGovinfoGuards 名单外集合拒绝；空清单如实失败；限速下限不可低于 2s。
func TestUSGovinfoGuards(t *testing.T) {
	u := testUSGovinfo(t, "User-agent: *\nAllow: /\n")
	if _, err := u.BulkSitemapURL("USCODE"); err == nil {
		t.Error("USCODE 无批量包，名单外集合必须拒绝")
	}
	// 集合名订正钉住（2026-11-30 实查）：Statute Compilations = COMPS；
	// SCD 是最高法院裁判文书，归 LocalCases，本通道不得收录。
	if !USBulkCollections["COMPS"] {
		t.Error("COMPS（Statute Compilations）必须在集合名单内")
	}
	if USBulkCollections["SCD"] {
		t.Error("SCD 为裁判文书（Supreme Court Decisions），不得入本通道集合名单")
	}
	if u.interval() < usMinIntervalFloor {
		t.Errorf("限速下限不可被配置绕过（当前 %v）", u.interval())
	}
	// 空清单：200 但无 <loc> → 失败而非假成功。
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	srv := mockSite(t, "User-agent: *\nAllow: /\n", 200,
		map[string]string{"/sitemap/bulkdata/CFR/sitemapindex.xml": `<?xml version="1.0"?><sitemapindex></sitemapindex>`})
	u2 := &USGovinfo{DataDir: dir, DB: db, SitemapBase: srv.URL + "/sitemap/bulkdata",
		Policy: FetchPolicy{AllowHosts: []string{"127.0.0.1"}}, MinInterval: 10 * time.Millisecond}
	if _, err := u2.FetchSitemapIndex(context.Background(), "CFR"); err == nil ||
		!strings.Contains(err.Error(), "清单为空") {
		t.Fatalf("空清单必须如实失败: %v", err)
	}
}

// usECFRIndexBody 两 title 的 ECFR 型 sitemapindex（title 清单 URL 形态照实网）。
const usECFRIndexBody = `<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <sitemap><loc>` + "%s" + `/sitemap/bulkdata/ECFR/title-01/sitemap.xml</loc></sitemap>
  <sitemap><loc>` + "%s" + `/sitemap/bulkdata/ECFR/title-12/sitemap.xml</loc></sitemap>
</sitemapindex>`

func usTitleSitemapBody(pkgPrefix, nn string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>` + pkgPrefix + `/bulkdata/ECFR/title-` + nn + `/ECFR-title` + nn + `.xml</loc></url>
</urlset>`
}

// TestUSGovinfoBulkEvidence 全量留证链路（httptest 离线）：集合清单 → title 清单 →
// 现行包落 incoming/us/ECFR/，import_log 留痕；重跑 = 留证复用（不新增请求痕）。
func TestUSGovinfoBulkEvidence(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// mockSite 静态表拿不到自身 URL，这里用带自引用的 handler 拼绝对 loc。
	mux := http.NewServeMux()
	var srvURL string
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
	})
	mux.HandleFunc("/sitemap/bulkdata/ECFR/sitemapindex.xml", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, usECFRIndexBody, srvURL, srvURL)
	})
	for _, nn := range []string{"01", "12"} {
		mux.HandleFunc("/sitemap/bulkdata/ECFR/title-"+nn+"/sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, usTitleSitemapBody(srvURL, nn))
		})
	}
	mux.HandleFunc("/bulkdata/ECFR/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?><uslm><title>fake</title></uslm>`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	srvURL = srv.URL

	u := &USGovinfo{DataDir: dir, DB: db,
		Policy:      FetchPolicy{AllowHosts: []string{"127.0.0.1"}},
		MinInterval: 10 * time.Millisecond, SitemapBase: srv.URL + "/sitemap/bulkdata"}
	rep, err := RunUSBulkEvidence(context.Background(), u, "ECFR")
	if err != nil {
		t.Fatalf("全量留证应成功: %v", err)
	}
	if rep.TitleSitemaps != 2 || rep.PkgDownloaded != 2 || rep.Partial || len(rep.Failed) != 0 {
		t.Errorf("报告失真: %+v", rep)
	}
	for _, nn := range []string{"01", "12"} {
		p := filepath.Join(dir, "incoming", "us", "ECFR", "ECFR-title"+nn+".xml")
		if b, err := os.ReadFile(p); err != nil || !strings.Contains(string(b), "uslm") {
			t.Errorf("现行包留证缺失: %s %v", p, err)
		}
	}
	// 包访问均留 import_log 痕。
	rows, err := db.Query(`SELECT COUNT(*) FROM import_log WHERE source_url LIKE '%/bulkdata/ECFR/title-%/ECFR-title%.xml'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var n int
	for rows.Next() {
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
	}
	if n != 2 {
		t.Errorf("包下载必须逐条进 import_log（当前 %d）", n)
	}
	// 重跑：清单与包均复用，不新增任何 import_log 痕。
	rep2, err := RunUSBulkEvidence(context.Background(), u, "ECFR")
	if err != nil {
		t.Fatalf("复用路径应成功: %v", err)
	}
	if rep2.PkgDownloaded != 0 || rep2.PkgFromCache != 2 || rep2.TitleSitemaps != 2 || rep2.TitleFromCache != 2 {
		t.Errorf("复用计数失真: %+v", rep2)
	}
	var n2 int
	rows2, err := db.Query(`SELECT COUNT(*) FROM import_log`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows2.Close()
	for rows2.Next() {
		if err := rows2.Scan(&n2); err != nil {
			t.Fatal(err)
		}
	}
	if n2 != 5 { // 首次：sitemapindex 1 + title 清单 2 + 包 2；重跑零新增
		t.Errorf("复用路径不得写 import_log（当前 %d 行）", n2)
	}
}

// TestUSGovinfoBulkColGuard 清单被篡改指向批量数据路径之外的 URL → 拒绝（fail-closed）。
func TestUSGovinfoBulkColGuard(t *testing.T) {
	for _, bad := range []string{"https://evil.example/x.xml", "https://www.govinfo.gov/content/pkg/x.xml"} {
		if _, err := (&USGovinfo{}).FetchPackage(context.Background(), bad); err == nil ||
			!strings.Contains(err.Error(), "批量数据路径") {
			t.Errorf("非批量路径必须拒绝: %s → %v", bad, err)
		}
	}
}

// TestUSGovinfoPackageResume 大包流被中段掉气（实跑实证链路）：已落字节入 part、
// 下一轮 Range 续传，写完改名正证；成功痕如实记录断点字节。
func TestUSGovinfoPackageResume(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	const total = 1000
	cut := 300
	body := []byte(strings.Repeat("x", total))
	var hits int32
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
	})
	mux.HandleFunc("/bulkdata/ECFR/title-40/ECFR-title40.xml", func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if rng := r.Header.Get("Range"); rng != "" {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", cut, total-1, total))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(body[cut:])
			return
		}
		if n == 1 { // 首轮：写到 cut 字节后掉气（模拟中间链路成流截断）。
			w.Header().Set("Content-Length", fmt.Sprint(total))
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				_, _ = w.Write(body[:cut])
				f.Flush()
			}
			panic(http.ErrAbortHandler)
		}
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	u := &USGovinfo{DataDir: dir, DB: db,
		Policy:      FetchPolicy{AllowHosts: []string{"127.0.0.1"}, Timeout: 10 * time.Second},
		MinInterval: 10 * time.Millisecond}
	pkg, err := u.FetchPackage(context.Background(), srv.URL+"/bulkdata/ECFR/title-40/ECFR-title40.xml")
	if err != nil {
		t.Fatalf("断点续传应完成: %v", err)
	}
	if pkg.Bytes != total || len(pkg.SHA256) != 64 {
		t.Errorf("包结果失真: %+v", pkg)
	}
	want := sha256.Sum256(body)
	if pkg.SHA256 != hex.EncodeToString(want[:]) {
		t.Error("续传后哈希必须与全文一致")
	}
	final := filepath.Join(dir, "incoming", "us", "ECFR", "ECFR-title40.xml")
	if b, err := os.ReadFile(final); err != nil || len(b) != total {
		t.Errorf("正证缺失/不完整: %v", err)
	}
	if _, err := os.Stat(final + ".part"); !os.IsNotExist(err) {
		t.Error("完成后 part 必须已改名")
	}
	if hits := atomic.LoadInt32(&hits); hits != 2 {
		t.Errorf("应恰好用满两次请求（首轮+续传），当前 %d", hits)
	}
	var reason string
	if err := db.QueryRow(`SELECT reason FROM import_log WHERE source_url LIKE '%ECFR-title40.xml' AND result='success'`).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reason, "断点续传 300 字节") {
		t.Errorf("成功痕应如实记录断点续传: %s", reason)
	}
}
