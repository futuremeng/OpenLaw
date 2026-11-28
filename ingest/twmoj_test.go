package ingest

import (
	"context"
	"encoding/json"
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

// twmoj_test.go 通道骨架测试（httptest 离线，镜像 law.moj.gov.tw 真实 robots/sitemap/详情形态，
// sources-tw.md §7.2）。限速纪律：interval() 硬钳 ≥2s——每个测试最多一次真实网络请求
//（首次请求距 lastFetch 零值极远，不触发等待；fromCache 与 pcode 校验在限速点之前短路），
// 因此 MinInterval 仅示意外部注入，无需在测试里绕过护栏。

// twRobotsReal 来源站 robots.txt 实况（Disallow: / + 显式 Allow 清单与详情页，§7.2-1）。
const twRobotsReal = "User-agent: *\nDisallow: /\nAllow: /LawClass/LawAll.aspx\nAllow: /News/NewsDetail.aspx\nAllow: /SearchEngineSitemap.aspx\n"

// twSitemapBody 最小清单（形态照 §7.2-2：LawAll.aspx?pcode=<1字母+7数字>）。
const twSitemapBody = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=A1234567</loc><lastmod>2026-11-20</lastmod></url>
  <url><loc>https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=B7654321</loc><lastmod>2026-11-20</lastmod></url>
</urlset>`

// twMock httptest 镜像站：robots.txt 可控、清单固定、详情页 handler 可控，并计数请求。
type twMock struct {
	srv  *httptest.Server
	reqs atomic.Int64 // 除 robots.txt 外的全部请求
	dir  string
	db   *store.DB
	base string
}

func newTWMoj(t *testing.T, robots string, detail http.HandlerFunc) *twMock {
	t.Helper()
	m := &twMock{}
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(robots))
	})
	mux.HandleFunc("/SearchEngineSitemap.aspx", func(w http.ResponseWriter, r *http.Request) {
		m.reqs.Add(1)
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(twSitemapBody))
	})
	if detail == nil {
		detail = func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<html><body>宪法測試頁</body></html>"))
		}
	}
	mux.HandleFunc("/LawClass/LawAll.aspx", func(w http.ResponseWriter, r *http.Request) {
		m.reqs.Add(1)
		detail(w, r)
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	m.dir = t.TempDir()
	db, err := store.Open(filepath.Join(m.dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	m.db = db
	m.base = m.srv.URL
	return m
}

func (m *twMock) client() *TWMoj {
	return &TWMoj{DataDir: m.dir, DB: m.db,
		Policy:      FetchPolicy{AllowHosts: []string{"127.0.0.1"}, Timeout: 10 * time.Second},
		MinInterval: 10 * time.Millisecond, Base: m.base}
}

func twImportLog(t *testing.T, db *store.DB) []struct{ result, reason string } {
	t.Helper()
	rows, err := db.Query(`SELECT result, reason FROM import_log WHERE source_url LIKE '%/SearchEngineSitemap.aspx'
		OR source_url LIKE '%/LawClass/LawAll.aspx%' ORDER BY import_id`)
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

// TestTWMojSitemap 清单端到端（真实 robots 形态）：loc/pcode 解析、留证落盘、import_log 成功痕。
func TestTWMojSitemap(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, nil)
	sm, err := m.client().FetchSitemap(context.Background())
	if err != nil {
		t.Fatalf("清单拉取应成功: %v", err)
	}
	if sm.Locs != 2 || len(sm.Entries) != 2 {
		t.Fatalf("清单计数失真: locs=%d entries=%d", sm.Locs, len(sm.Entries))
	}
	if sm.Entries[0].Pcode != "A1234567" || sm.Entries[1].Pcode != "B7654321" {
		t.Errorf("pcode 解析失真: %+v", sm.Entries)
	}
	raw, err := os.ReadFile(filepath.Join(m.dir, sm.RawPath))
	if err != nil || string(raw) != twSitemapBody {
		t.Fatalf("留证应逐字节保留原文: %v", err)
	}
	logs := twImportLog(t, m.db)
	if len(logs) != 1 || logs[0].result != "success" || !strings.HasPrefix(logs[0].reason, "[tw-moj]") {
		t.Errorf("import_log 应有一条 [tw-moj] 成功痕: %+v", logs)
	}
}

// TestTWMojSitemapRobotsFailClosed robots 收紧（Disallow 无 Allow）→ 拒绝并留 failed 痕。
func TestTWMojSitemapRobotsFailClosed(t *testing.T) {
	m := newTWMoj(t, "User-agent: *\nDisallow: /\n", nil)
	if _, err := m.client().FetchSitemap(context.Background()); err == nil {
		t.Fatal("robots 禁止时必须拒绝")
	}
	logs := twImportLog(t, m.db)
	if len(logs) != 1 || logs[0].result != "failed" || !strings.Contains(logs[0].reason, "robots") {
		t.Errorf("应留 failed 痕并注明 robots: %+v", logs)
	}
	if n := m.reqs.Load(); n != 0 {
		t.Errorf("robots 拒绝后不得请求清单: %d", n)
	}
}

// TestTWMojSitemapEmptyFailClosed 200 但 pcode 命中为零（格式变更嫌疑）→ 如实失败，不留假成功。
func TestTWMojSitemapEmptyFailClosed(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(twRobotsReal))
	})
	mux.HandleFunc("/SearchEngineSitemap.aspx", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<urlset><url><loc>https://law.moj.gov.tw/LawClass/LawAll.aspx?cid=9</loc></url></urlset>`))
	})
	srv2 := httptest.NewServer(mux)
	t.Cleanup(srv2.Close)
	c := &TWMoj{DataDir: m.dir, DB: m.db, Policy: FetchPolicy{Timeout: 10 * time.Second},
		MinInterval: 10 * time.Millisecond, Base: srv2.URL}
	if _, err := c.FetchSitemap(context.Background()); err == nil {
		t.Fatal("pcode 命中为零必须如实失败")
	}
	// 先留证后解析：失败时原始证据必须保留（中断如实保留纪律）。
	if raw, err := os.ReadFile(filepath.Join(m.dir, "incoming", "tw_sitemap.xml")); err != nil || !strings.Contains(string(raw), "cid=9") {
		t.Errorf("格式变更的原始证据必须留证保留: %v", err)
	}
	logs := twImportLog(t, m.db)
	if len(logs) == 0 || logs[len(logs)-1].result != "failed" {
		t.Errorf("必须留 failed 痕: %+v", logs)
	}
}

// TestTWMojPcodeValidation pcode 形态校验先于一切联网（含 robots）。
func TestTWMojPcodeValidation(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, nil)
	for _, bad := range []string{"", "A123456", "12345678", "AB1234567", "A12345678", "https://evil.example/LawAll.aspx?pcode=12345678"} {
		if _, err := m.client().FetchDetail(context.Background(), bad); err == nil {
			t.Errorf("pcode %q 必须被格式校验拒绝", bad)
		}
	}
	if n := m.reqs.Load(); n != 0 {
		t.Errorf("pcode 校验阶段不得产生任何请求: %d", n)
	}
	logs := twImportLog(t, m.db)
	if len(logs) != 0 {
		t.Errorf("格式拒绝属本机校验，不应伪造访问痕: %+v", logs)
	}
}

// TestTWMojDetailEvidenceAndFromCache 详情留证 + import_log + fromCache 续跑（不重复请求）。
func TestTWMojDetailEvidenceAndFromCache(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, nil)
	c := m.client()
	d, err := c.FetchDetail(context.Background(), "a1234567")
	if err != nil {
		t.Fatalf("详情留证应成功: %v", err)
	}
	if d.DocID != "tw_a1234567" || d.FromCache {
		t.Errorf("doc_id/fromCache 失真: %+v", d)
	}
	raw, err := os.ReadFile(filepath.Join(m.dir, d.RawPath))
	if err != nil || !strings.Contains(string(raw), "宪法測試頁") {
		t.Fatalf("详情留证缺失: %v", err)
	}
	want := int64(1)
	if n := m.reqs.Load(); n != want {
		t.Errorf("应恰好一次请求: %d", n)
	}
	d2, err := c.FetchDetail(context.Background(), "A1234567")
	if err != nil {
		t.Fatalf("fromCache 续跑应成功: %v", err)
	}
	if !d2.FromCache {
		t.Error("留证已存在必须 fromCache 短路")
	}
	if n := m.reqs.Load(); n != want {
		t.Errorf("fromCache 不得再请求: %d", n)
	}
	logs := twImportLog(t, m.db)
	if len(logs) != 1 || !strings.Contains(logs[0].reason, "[tw-moj doc_id=tw_a1234567]") {
		t.Errorf("import_log 应恰有一条带 doc_id 的成功痕: %+v", logs)
	}
}

// TestTWMojDetailContentTypeGuard 非 HTML（门户/错误页冒充）→ 失败并留痕。
func TestTWMojDetailContentTypeGuard(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte("%PDF-1.4 fake"))
	})
	if _, err := m.client().FetchDetail(context.Background(), "A1234567"); err == nil {
		t.Fatal("非 HTML 必须失败")
	}
	logs := twImportLog(t, m.db)
	if len(logs) == 0 || logs[0].result != "failed" || !strings.Contains(logs[0].reason, "Content-Type") {
		t.Errorf("必须留 failed 痕并注明 Content-Type: %+v", logs)
	}
	if _, err := os.Stat(filepath.Join(m.dir, "incoming", "tw", "tw_a1234567.html")); err == nil {
		t.Error("失败的响应不得落为留证")
	}
}

// TestTWMojDetailRobotsDenied 详情页不在 Allow 内（如检索路径形态被收紧）→ fail-closed。
func TestTWMojDetailRobotsDenied(t *testing.T) {
	m := newTWMoj(t, "User-agent: *\nDisallow: /\nAllow: /SearchEngineSitemap.aspx\n", nil)
	if _, err := m.client().FetchDetail(context.Background(), "A1234567"); err == nil {
		t.Fatal("详情页不在 Allow 内必须拒绝")
	}
	if n := m.reqs.Load(); n != 0 {
		t.Errorf("robots 拒绝后不得请求详情页: %d", n)
	}
	logs := twImportLog(t, m.db)
	if len(logs) != 1 || logs[0].result != "failed" || !strings.Contains(logs[0].reason, "robots") {
		t.Errorf("应留 failed 痕: %+v", logs)
	}
}

// TestTWMojBatchPartial 批量：本机失败（pcode 不符）与成功并存 → partial 如实，
// 已采条目保留；本测试刻意只产生一次真实请求（失败项在联网前短路）。
func TestTWMojBatchPartial(t *testing.T) {
	m := newTWMoj(t, twRobotsReal, nil)
	rep, err := m.client().FetchDetails(context.Background(), []string{"BAD1234", "A1234567"})
	if err != nil {
		t.Fatalf("批量不应整体失败: %v", err)
	}
	if rep.Total != 2 || rep.Fetched != 1 || len(rep.Failed) != 1 || !rep.Partial {
		t.Fatalf("partial 计数失真: %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(m.dir, "incoming", "tw", "tw_a1234567.html")); err != nil {
		t.Errorf("已采条目必须保留: %v", err)
	}
	if !strings.Contains(rep.Failed[0].Reason, "pcode") {
		t.Errorf("失败原因必须如实可查: %+v", rep.Failed[0])
	}
	raw, _ := json.Marshal(rep)
	if !strings.Contains(string(raw), "BAD1234") {
		t.Errorf("JSON 报告应含失败 pcode: %s", raw)
	}
}

// TestTWNormPcodes pcode 规范化与清单提取（保序去重）。
func TestTWNormPcodes(t *testing.T) {
	if got := TWNormPcode(" a1234567 "); got != "A1234567" {
		t.Errorf("裸 pcode 应规范化为大写: %q", got)
	}
	if got := TWNormPcode("https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=b7654321"); got != "B7654321" {
		t.Errorf("URL 应提取 pcode: %q", got)
	}
	if got := TWNormPcode("地方自治法規"); got != "" {
		t.Errorf("非 pcode 必须返回空: %q", got)
	}
	pcodes := TWPcodesFromSitemap([]byte(twSitemapBody + `<urlset><url><loc>https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=A1234567</loc></url></urlset>`))
	if len(pcodes) != 2 || pcodes[0] != "A1234567" || pcodes[1] != "B7654321" {
		t.Errorf("清单提取应保序去重: %+v", pcodes)
	}
}
