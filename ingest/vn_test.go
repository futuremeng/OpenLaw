package ingest

// vn_test.go VN 通道测试（合成 fixture，全部离线，httptest 仅限采集路径）。
// 实网事实依据 docs/sources-vn.md：vbpl.vn robots.txt「User-agent: * / Allow: / /
// Disallow: /api/ / Disallow: /Pages/」；sitemap index 以 XML 注释分组
// 「Trung ương」（中央，片 1..12）/「Địa phương」（地方，片 13..36），0.xml 为静态页
// 必须跳过；详情页 URL /van-ban/chi-tiet/<slug>-<id>。
//
// 详情页夹具为最小 RSC 页：单个 self.__next_f.push chunk 内联 initialDoc +
// 内联 documentContent（不用 $L 引用）。键名与 parse/vn.go 对齐：id/title/docNum/
// docType{name,code}/docGroup/agencyName/issueDate/effFrom/effTo/effStatus{name,code}/
// documentContent；条文边界用 prov-article 段落标记（parse 侧 Articles 的判据）。

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// ---- 夹具 ----

// vnTestPage 最小 RSC 详情页（gzip 前即此原文字节）：initialDoc 内联 documentContent。
func vnTestPage(t *testing.T, doc map[string]any) []byte {
	t.Helper()
	j, err := json.Marshal(map[string]any{"initialDoc": doc})
	if err != nil {
		t.Fatal(err)
	}
	esc := strings.ReplaceAll(string(j), `\`, `\\`)
	esc = strings.ReplaceAll(esc, `"`, `\"`)
	return []byte(`<html><head><title>vbpl</title></head><body><script>self.__next_f.push([1,"` + esc + `"])</script></body></html>`)
}

// vnTestDoc initialDoc 最小文档对象（键名对齐 parse/vn.go；空串字段省略）。
func vnTestDoc(id, title, code, typeName, issueDate, effFrom, effTo, content string) map[string]any {
	doc := map[string]any{
		"id":              id,
		"title":           title,
		"docNum":          "15/2024/" + code,
		"docType":         map[string]any{"code": code, "name": typeName},
		"docGroup":        "Văn bản quy phạm pháp luật",
		"agencyName":      "Chính phủ",
		"effStatus":       map[string]any{"code": "1", "name": "Còn hiệu lực"},
		"documentContent": content,
	}
	if issueDate != "" {
		doc["issueDate"] = issueDate
	}
	if effFrom != "" {
		doc["effFrom"] = effFrom
	}
	if effTo != "" {
		doc["effTo"] = effTo
	}
	return doc
}

// 条文页：prov-article 段落标记为条文边界（parse 侧判据）；无标记页走 WholeText。
const vnArts = `<p class="prov-article">Điều 1.</p><p>Phạm vi điều chỉnh một.</p>` +
	`<p class="prov-article">Điều 2.</p><p>Đối tượng áp dụng hai.</p>`
const vnNoArts = `<p>Ghi chép chung, không có điều khoản.</p>`

// vnMock httptest 站点：robots + sitemap index（注释分组）+ 两片 urlset + 详情页。
type vnMock struct {
	srv    *httptest.Server
	mu     sync.Mutex
	counts map[string]int
	pages  map[string][]byte // id → 原文字节
	robots string
}

func (m *vnMock) hit(p string) {
	m.mu.Lock()
	m.counts[p]++
	m.mu.Unlock()
}

func (m *vnMock) count(p string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.counts[p]
}

func (m *vnMock) totalPageReqs() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for k, v := range m.counts {
		if strings.HasPrefix(k, "/van-ban/") {
			n += v
		}
	}
	return n
}

func newVNMock(t *testing.T, robots string) *vnMock {
	t.Helper()
	m := &vnMock{counts: map[string]int{}, robots: robots, pages: map[string][]byte{}}
	for _, id := range []string{"101", "102", "103", "104", "201"} {
		code := "QĐ"
		if id == "201" {
			code = "NĐ"
		}
		doc := vnTestDoc(id, "Văn bản test "+id, code, "Quyết định", "2024-03-11", "2024-05-11", "", vnArts)
		m.pages[id] = vnTestPage(t, doc)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/robots.txt")
		if m.robots == "" {
			w.WriteHeader(http.StatusNotFound) // 取不到（404）——本通道必须 fail-closed 拒绝
			return
		}
		_, _ = w.Write([]byte(m.robots))
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/sitemap.xml")
		base := "http://" + r.Host
		_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<!-- Trung ương --><sitemap><loc>%s/sitemap/1.xml</loc></sitemap>
<sitemap><loc>%s/sitemap/2.xml</loc></sitemap>
<!-- Địa phương --><sitemap><loc>%s/sitemap/13.xml</loc></sitemap>
<!-- Trang tĩnh --><sitemap><loc>%s/sitemap/0.xml</loc></sitemap>
</sitemapindex>`, base, base, base, base)
	})
	urlset := func(host string, ids ...string) string {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
		for _, id := range ids {
			fmt.Fprintf(&b, `<url><loc>http://%s/van-ban/chi-tiet/vb-test-%s</loc></url>`, host, id)
		}
		b.WriteString(`</urlset>`)
		return b.String()
	}
	mux.HandleFunc("/sitemap/1.xml", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/sitemap/1.xml")
		host := r.Host
		_, _ = io.WriteString(w, urlset(host, "101", "102", "103")+
			// 纯数字尾段（实查 200 现行形态）与旧库残影死链（不请求）各一。
			fmt.Sprintf(`<url><loc>http://%s/van-ban/chi-tiet/104</loc></url>`, host)+
			fmt.Sprintf(`<url><loc>http://%s/van-ban/chi-tiet/quyet-dinh-105-2002-qd-ttg--vbpqta_9</loc></url>`, host))
	})
	mux.HandleFunc("/sitemap/2.xml", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/sitemap/2.xml")
		_, _ = io.WriteString(w, urlset(r.Host))
	})
	mux.HandleFunc("/sitemap/13.xml", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/sitemap/13.xml")
		_, _ = io.WriteString(w, urlset(r.Host, "201"))
	})
	mux.HandleFunc("/sitemap/0.xml", func(w http.ResponseWriter, r *http.Request) {
		m.hit("/sitemap/0.xml")
		_, _ = io.WriteString(w, `<?xml version="1.0"?><urlset/>`)
	})
	reDetail := regexp.MustCompile(`^/van-ban/chi-tiet/(?:vb-test-)?([0-9]+)$`)
	mux.HandleFunc("/van-ban/chi-tiet/", func(w http.ResponseWriter, r *http.Request) {
		m.hit(r.URL.Path)
		mm := reDetail.FindStringSubmatch(r.URL.Path)
		if mm == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		page, ok := m.pages[mm[1]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	return m
}

const vnRobotsOK = "User-agent: *\nAllow: /\nDisallow: /api/\nDisallow: /Pages/\nSitemap: http://vbpl.vn/sitemap.xml\n"
const vnRobotsBanVanBan = "User-agent: *\nAllow: /\nDisallow: /api/\nDisallow: /Pages/\nDisallow: /van-ban/\n"

// vnSetupDir 临时数据目录 + db（与 jp_test/eubatch_test 同款 MkdirAll）。
func vnSetupDir(t *testing.T) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return dir, db
}

// vnUseBase 注入 httptest 基址（生产恒留空 = VNBase）。
func vnUseBase(t *testing.T, url string) {
	t.Helper()
	old := vnTestBase
	vnTestBase = url
	t.Cleanup(func() { vnTestBase = old })
}

func vnLogsCount(t *testing.T, db *store.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM import_log`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func vnFileExists(t *testing.T, path string) bool {
	t.Helper()
	st, err := os.Stat(path)
	return err == nil && st.Size() > 0
}

// vnReadGz 解 gzip 留证（测试侧独立实现，不复用生产 gunzip——夹具必须能反向核验生产写入）。
func vnReadGz(t *testing.T, path string) []byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// ---- 采集 ----

func TestVNHarvestFirstRun(t *testing.T) {
	m := newVNMock(t, vnRobotsOK)
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)

	rep, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "all", Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("首次采集失败: %v", err)
	}
	if rep.SitemapSlices != 3 || rep.URLsTotal != 5 || rep.Downloaded != 5 || rep.AlreadyStored != 0 || len(rep.Failed) != 0 || rep.DeadLegacy != 1 || rep.Partial {
		t.Errorf("报告失真: %+v", rep)
	}
	if m.totalPageReqs() != 5 {
		t.Errorf("旧库死链不得请求（正文请求应恰 5）: %d", m.totalPageReqs())
	}
	if rep.Base != m.srv.URL {
		t.Errorf("Base 应回填本次基址: %q", rep.Base)
	}
	if m.count("/sitemap/0.xml") != 0 {
		t.Errorf("0.xml 静态页必须跳过，不得请求")
	}
	vnDir := filepath.Join(dir, "incoming", "vn")
	for _, p := range []string{
		filepath.Join(vnDir, "sitemap.xml"),
		filepath.Join(vnDir, "sitemap", "1.xml"),
		filepath.Join(vnDir, "sitemap", "2.xml"),
		filepath.Join(vnDir, "sitemap", "13.xml"),
	} {
		if !vnFileExists(t, p) {
			t.Errorf("sitemap 留证缺失: %s", p)
		}
	}
	for id := range m.pages {
		gz := filepath.Join(vnDir, "van-ban", id+".html.gz")
		if !vnFileExists(t, gz) {
			t.Fatalf("详情页留证缺失: %s", gz)
		}
		if !bytes.Equal(vnReadGz(t, gz), m.pages[id]) {
			t.Errorf("留证与原文不一致（gzip 前后必须逐字节相等）: %s", gz)
		}
		reqPath := "/van-ban/chi-tiet/vb-test-" + id
		if id == "104" {
			reqPath = "/van-ban/chi-tiet/104" // 纯数字尾段形态
		}
		if m.count(reqPath) != 1 {
			t.Errorf("详情页 %s 请求数应为 1: %d", id, m.count(reqPath))
		}
	}
	// index.tsv sidecar：5 行（id \t 片号 \t url）。
	idx, err := os.ReadFile(filepath.Join(vnDir, "index.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.FieldsFunc(string(idx), func(r rune) bool { return r == '\n' })
	if len(lines) != 5 {
		t.Errorf("index.tsv 应 5 行: %q", idx)
	}
	var has201 bool
	for _, l := range lines {
		if strings.HasPrefix(l, "201\t13\t") {
			has201 = true
		}
	}
	if !has201 {
		t.Errorf("地方件必须按注释归属切片 13: %q", idx)
	}
	// import_log：robots 1 + index 1 + 切片 3 + 详情页 5 = 10 行（每请求留痕；死链零请求零痕）。
	if got := vnLogsCount(t, db); got != 10 {
		t.Errorf("import_log 行数应 9: %d", got)
	}
}

func TestVNHarvestIdempotentRerun(t *testing.T) {
	m := newVNMock(t, vnRobotsOK)
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)
	if _, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "central", Interval: time.Millisecond}); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	for k := range m.counts {
		m.counts[k] = 0
	}
	m.mu.Unlock()

	rep, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "central", Interval: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if rep.AlreadyStored != 4 || rep.Downloaded != 0 || rep.DeadLegacy != 1 {
		t.Errorf("幂等复跑失真: %+v", rep)
	}
	if got := m.count("/sitemap.xml") + m.count("/sitemap/1.xml") + m.count("/sitemap/2.xml"); got != 0 {
		t.Errorf("留证复用仍发清单请求: %d", got)
	}
	if got := m.totalPageReqs(); got != 0 {
		t.Errorf("已存在正证必须零请求: %d", got)
	}
	if got := m.count("/robots.txt"); got != 1 {
		t.Errorf("robots 前置每运行恰一次: %d", got)
	}
	// 首跑 central：robots+index+中央 2 片+4 页 = 8 行；复跑仅 robots 1 行 → 共 9。
	if got := vnLogsCount(t, db); got != 9 {
		t.Errorf("import_log 行数失真（首跑 7 + 复跑 1）: %d", got)
	}
}

func TestVNHarvestRobotsReject(t *testing.T) {
	m := newVNMock(t, vnRobotsBanVanBan)
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)
	rep, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "central", Interval: time.Millisecond})
	if err == nil {
		t.Fatalf("Disallow /van-ban/ 必须拒绝任务")
	}
	if !strings.Contains(err.Error(), "robots") {
		t.Errorf("拒绝原因应指 robots: %v", err)
	}
	if vnFileExists(t, filepath.Join(dir, "incoming", "vn", "sitemap.xml")) {
		t.Errorf("拒绝路径不得落任何盘")
	}
	if rep == nil || rep.Downloaded != 0 {
		t.Errorf("拒绝报告失真: %+v", rep)
	}
}

func TestVNHarvestRobotsMissingReject(t *testing.T) {
	m := newVNMock(t, "")
	// 空 robots → 404：本通道 fail-closed 比通用惯例更严（取不到即拒绝）。
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)
	if _, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "central", Interval: time.Millisecond}); err == nil {
		t.Fatalf("robots 取不到（404）必须按 fail-closed 拒绝")
	}
}

func TestVNHarvestLimit(t *testing.T) {
	m := newVNMock(t, vnRobotsOK)
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)
	rep, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "central", Limit: 1, Interval: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if rep.URLsTotal != 4 || rep.Downloaded != 1 || rep.AlreadyStored != 0 || rep.DeadLegacy != 1 {
		t.Errorf("Limit 截断失真: %+v", rep)
	}
	if !vnFileExists(t, filepath.Join(dir, "incoming", "vn", "van-ban", "101.html.gz")) {
		t.Errorf("Limit 只采前 N 件：应仅 101")
	}
	if vnFileExists(t, filepath.Join(dir, "incoming", "vn", "van-ban", "102.html.gz")) {
		t.Errorf("Limit=1 越界落盘")
	}
}

func TestVNHarvestDryRun(t *testing.T) {
	m := newVNMock(t, vnRobotsOK)
	dir, db := vnSetupDir(t)
	vnUseBase(t, m.srv.URL)
	rep, err := RunVNHarvest(context.Background(), dir, db, VNHarvestOptions{Scope: "all", DryRun: true, Interval: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if rep.SitemapSlices != 3 || rep.URLsTotal != 5 || rep.Downloaded != 0 || rep.DeadLegacy != 1 {
		t.Errorf("DryRun 枚举统计失真: %+v", rep)
	}
	if got := m.totalPageReqs(); got != 0 {
		t.Errorf("DryRun 不得发正文请求: %d", got)
	}
	// 清单请求照常留痕（5 行 = robots + index + 中央 2 片 + 地方 1 片），但一切不落盘。
	if got := vnLogsCount(t, db); got != 5 {
		t.Errorf("DryRun 清单请求 import_log 失真: %d", got)
	}
	if vnFileExists(t, filepath.Join(dir, "incoming", "vn", "sitemap.xml")) {
		t.Errorf("DryRun 不得落清单")
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "vn", "van-ban")); !os.IsNotExist(err) {
		t.Errorf("DryRun 不得建正文目录")
	}
}

// ---- 入库 ----

// vnIngestFixture 直接落 gz 留证 + index.tsv + sitemap.xml（不经采集路径，入库纯离线）。
func vnIngestFixture(t *testing.T, dir string, pages map[string][]byte, indexRows []string) {
	t.Helper()
	van := filepath.Join(dir, "incoming", "vn", "van-ban")
	if err := os.MkdirAll(van, 0o755); err != nil {
		t.Fatal(err)
	}
	for id, raw := range pages {
		if _, err := vnWriteGz(filepath.Join(van, id+".html.gz"), raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "incoming", "vn", "index.tsv"),
		[]byte(strings.Join(indexRows, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := "https://vbpl.vn"
	idx := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<!-- Trung ương --><sitemap><loc>%s/sitemap/1.xml</loc></sitemap>
<!-- Địa phương --><sitemap><loc>%s/sitemap/13.xml</loc></sitemap>
</sitemapindex>`, base, base)
	if err := os.WriteFile(filepath.Join(dir, "incoming", "vn", "sitemap.xml"), []byte(idx), 0o644); err != nil {
		t.Fatal(err)
	}
}

func vnIngestPages(t *testing.T) map[string][]byte {
	t.Helper()
	pages := map[string][]byte{}
	pages["101"] = vnTestPage(t, vnTestDoc("101", "Quyết định 15/2024/QĐ-TTg", "QĐ", "Quyết định", "2024-03-01", "2024-05-01", "", vnArts))
	pages["102"] = vnTestPage(t, vnTestDoc("102", "Thông tư 05/2024/TT-BTC", "TT", "Thông tư", "2024-04-02", "", "", vnArts)) // 仅公布日 → 推断
	pages["103"] = vnTestPage(t, vnTestDoc("103", "Luật 13/2024/QH15", "L", "Luật", "2024-01-03", "2024-07-01", "2029-01-01", vnArts))
	pages["104"] = vnTestPage(t, vnTestDoc("104", "Văn bản lạ 01/2024/XB", "XB", "Không xác định", "2024-02-04", "2024-06-01", "", vnArts)) // 表外 code
	pages["105"] = vnTestPage(t, vnTestDoc("105", "Văn bản không có ngày", "QĐ", "Quyết định", "", "", "", vnArts))                         // 双无日期
	pages["106"] = vnTestPage(t, vnTestDoc("106", "", "QĐ", "Quyết định", "2024-03-06", "2024-05-06", "", vnArts))                          // 空标题
	pages["107"] = vnTestPage(t, vnTestDoc("107", "Báo cáo tổng hợp", "QĐ", "Quyết định", "2024-03-07", "2024-05-07", "", vnNoArts))        // 无条文 → 全文
	pages["201"] = vnTestPage(t, vnTestDoc("201", "Nghị định địa phương", "NĐ", "Nghị định", "2024-03-11", "2024-05-11", "", vnArts))       // 地方归属
	return pages
}

func vnIngestIndexRows() []string {
	base := "https://vbpl.vn/van-ban/chi-tiet/vb-test-"
	return []string{
		"101\t1\t" + base + "101", "102\t1\t" + base + "102", "103\t1\t" + base + "103",
		"104\t1\t" + base + "104", "105\t1\t" + base + "105", "106\t13\t" + base + "106",
		"107\t1\t" + base + "107", "201\t13\t" + base + "201",
	}
}

// TestVNIngest 3 ok + 1 未知类型 + 1 无日期 + 1 空标题 + 1 无条文（WholeText）+ 1 地方归属。
// TestVNDetailURLForms 实查 URL 形态四态：现行数字/纯数字/UUID 尾缀可采；
// 旧库残影三形态判死链不请求；其余形态不采不猜。
func TestVNDetailURLForms(t *testing.T) {
	cases := []struct {
		url    string
		id     string
		legacy bool
	}{
		{"https://vbpl.vn/van-ban/chi-tiet/nghi-dinh-so-112-2017-nd-cp-quy-dinh--127367", "127367", false},
		{"https://vbpl.vn/van-ban/chi-tiet/173680", "173680", false},
		{"https://vbpl.vn/van-ban/chi-tiet/thong-tu-so-26-2026-tt-btc-huong-dan--d8909ce0-6967-11f1-8a46-8fe3a24b9563",
			"d8909ce0-6967-11f1-8a46-8fe3a24b9563", false},
		{"https://vbpl.vn/van-ban/chi-tiet/quyet-dinh-105-2002-qd-ttg--vbpqta_10015", "", true},
		{"https://vbpl.vn/van-ban/chi-tiet/ve-viec-cong-bo--hhtquyetdinh_4421", "", true},
		{"https://vbpl.vn/van-ban/chi-tiet/vbpqdinhchinh_74", "", true},
		{"https://vbpl.vn/trang-chu", "", false},
		{"https://example.org/van-ban/chi-tiet/1", "1", false}, // 形态提取不看主机；主机锁死在请求重建处
	}
	for _, c := range cases {
		if got := vnDetailID(c.url); got != c.id {
			t.Errorf("vnDetailID(%s) = %q, want %q", c.url, got, c.id)
		}
		if got := vnLegacyDeadURL(c.url); got != c.legacy {
			t.Errorf("vnLegacyDeadURL(%s) = %v, want %v", c.url, got, c.legacy)
		}
	}
}

func TestVNIngest(t *testing.T) {
	dir, db := vnSetupDir(t)
	vnIngestFixture(t, dir, vnIngestPages(t), vnIngestIndexRows())

	rep, err := RunVNIngest(dir, db, VNIngestOptions{})
	if err != nil {
		t.Fatalf("入库失败: %v", err)
	}
	if rep.Pages != 8 {
		t.Errorf("Pages 失真: %d", rep.Pages)
	}
	// 台账恒等式：Pages == Imported + Σskip_* + len(Conflicts) + len(Failed)。
	skip := rep.Counts["skip_dup_db"] + rep.Counts["skip_no_date"] + rep.Counts["skip_unknown_type"] + rep.Counts["skip_empty"]
	if rep.Imported+skip+len(rep.Conflicts)+len(rep.Failed) != rep.Pages {
		t.Errorf("台账恒等式失真: pages=%d imported=%d counts=%v conflicts=%d failed=%d",
			rep.Pages, rep.Imported, rep.Counts, len(rep.Conflicts), len(rep.Failed))
	}
	if rep.Imported != 5 || rep.Counts["ok"] != 5 {
		t.Errorf("应入库 5（101/102/103/107/201）: %+v", rep)
	}
	if rep.Counts["skip_unknown_type"] != 1 || len(rep.UnknownTypes) != 1 || rep.UnknownTypes[0].ID != "104" {
		t.Errorf("表外 code 应 fail-closed 转人工: %+v", rep.UnknownTypes)
	}
	if rep.Counts["skip_no_date"] != 1 || len(rep.SkippedNoDate) != 1 || rep.SkippedNoDate[0].ID != "105" {
		t.Errorf("双无日期应转人工: %+v", rep.SkippedNoDate)
	}
	if rep.Counts["skip_empty"] != 1 || len(rep.Empty) != 1 || rep.Empty[0].ID != "106" {
		t.Errorf("空标题应 skip_empty 不造名: %+v", rep.Empty)
	}
	if rep.WholeText != 1 {
		t.Errorf("无条文页应 WholeText 恰 1: %d", rep.WholeText)
	}
	if rep.Articles != 2+2+2+1+2 { // 101/102/103/201 各 2 条 + 107 全文 1 条
		t.Errorf("条数失真: %d", rep.Articles)
	}

	// 法域：VN 层级由 DeriveJurisdiction 推导（v19）。
	var jur string
	if err := db.QueryRow(`SELECT jurisdiction FROM law WHERE law_id='vn_vbpl_101'`).Scan(&jur); err != nil || jur != "VN" {
		t.Errorf("law.jurisdiction 应为 VN: %q err=%v", jur, err)
	}
	var lvl string
	if err := db.QueryRow(`SELECT effect_level FROM law WHERE law_id='vn_vbpl_101'`).Scan(&lvl); err != nil || lvl != "VN决定" {
		t.Errorf("effect_level 映射失真: %q err=%v", lvl, err)
	}
	// 生效日：EffFrom 优先；仅公布日者取公布日（推断标注）。
	var eff string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='vn_vbpl_103'`).Scan(&eff); err != nil || eff != "2024-07-01" {
		t.Errorf("103 生效日应为 effFrom: %q err=%v", eff, err)
	}
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='vn_vbpl_102'`).Scan(&eff); err != nil || eff != "2024-04-02" {
		t.Errorf("102 生效日应为公布日: %q err=%v", eff, err)
	}
	var exp string
	if err := db.QueryRow(`SELECT expire_date FROM law_version WHERE law_id='vn_vbpl_103'`).Scan(&exp); err != nil || exp != "2029-01-01" {
		t.Errorf("103 失效日应照录 effTo: %q err=%v", exp, err)
	}
	// 中央/地方归属：201（切片 13）溯源 notes 应注「地方」（index.tsv + sitemap 注释反查）。
	provB, err := os.ReadFile(filepath.Join(dir, "provenance", "vn_vbpl_201.json"))
	if err != nil {
		t.Fatalf("溯源缺失: %v", err)
	}
	if !strings.Contains(string(provB), "地方") {
		t.Errorf("201 溯源 notes 应注「地方」归属: %s", provB)
	}
	// article 数：101 两条。
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='vn_vbpl_101'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("101 条文数应 2: %d err=%v", n, err)
	}
	// 全文即一节：107 一条 article。
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id='vn_vbpl_107'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("107 全文应 1 条: %d err=%v", n, err)
	}
	// md 层文件存在。
	if !vnFileExists(t, filepath.Join(dir, "md", "vn_vbpl_101.md")) {
		t.Errorf("md 层缺失: vn_vbpl_101.md")
	}
	// 一律 pending + Lang vie。
	var cs, lang string
	if err := db.QueryRow(`SELECT confirm_status, lang FROM document WHERE doc_id='vn_vbpl_101'`).Scan(&cs, &lang); err != nil || cs != "pending" || lang != "vie" {
		t.Errorf("document 口径失真: %q %q err=%v", cs, lang, err)
	}
}

func TestVNIngestRerunSkipDup(t *testing.T) {
	dir, db := vnSetupDir(t)
	vnIngestFixture(t, dir, vnIngestPages(t), vnIngestIndexRows())
	if _, err := RunVNIngest(dir, db, VNIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	rep, err := RunVNIngest(dir, db, VNIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 0 || rep.Counts["skip_dup_db"] != 5 {
		t.Errorf("二次跑应全量 skip_dup_db: %+v", rep.Counts)
	}
	skip := rep.Counts["skip_dup_db"] + rep.Counts["skip_no_date"] + rep.Counts["skip_unknown_type"] + rep.Counts["skip_empty"]
	if rep.Imported+skip+len(rep.Conflicts)+len(rep.Failed) != rep.Pages {
		t.Errorf("台账恒等式失真: %+v", rep)
	}
}

func TestVNIngestDryRun(t *testing.T) {
	dir, db := vnSetupDir(t)
	vnIngestFixture(t, dir, vnIngestPages(t), vnIngestIndexRows())
	rep, err := RunVNIngest(dir, db, VNIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["dry_run"] != 5 || rep.Imported != 0 {
		t.Errorf("DryRun 失真: %+v", rep.Counts)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document`).Scan(&n); err != nil || n != 0 {
		t.Errorf("DryRun 不得写库: %d err=%v", n, err)
	}
	if vnFileExists(t, filepath.Join(dir, "md", "vn_vbpl_101.md")) {
		t.Errorf("DryRun 不得写 md 层")
	}
}

func TestVNIngestConflictAndBad(t *testing.T) {
	dir, db := vnSetupDir(t)
	pages := vnIngestPages(t)
	pages["999"] = vnTestPage(t, vnTestDoc("101", "Quyết định 15/2024/QĐ-TTg（重复留证）", "QĐ", "Quyết định", "2024-03-01", "2024-05-01", "", vnArts))
	pages["108"] = vnTestPage(t, vnTestDoc("", "无 id 文档", "QĐ", "Quyết định", "2024-03-08", "2024-05-08", "", vnArts))
	vnIngestFixture(t, dir, pages, vnIngestIndexRows())
	if err := os.WriteFile(filepath.Join(dir, "incoming", "vn", "van-ban", "109.html.gz"), []byte("not gzip at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := RunVNIngest(dir, db, VNIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Conflicts) != 1 || rep.Conflicts[0].ID != "101" {
		t.Errorf("同 law_id 双留证应 conflict 转人工: %+v", rep.Conflicts)
	}
	if len(rep.Failed) != 2 { // 108 空 PageID + 109 gunzip 坏
		t.Errorf("failed 清单失真: %+v", rep.Failed)
	}
	skip := rep.Counts["skip_no_date"] + rep.Counts["skip_unknown_type"] + rep.Counts["skip_empty"]
	if rep.Imported+skip+len(rep.Conflicts)+len(rep.Failed) != rep.Pages {
		t.Errorf("台账恒等式失真: pages=%d counts=%v", rep.Pages, rep.Counts)
	}
}

func TestVNIngestMissingEvidence(t *testing.T) {
	dir, db := vnSetupDir(t)
	if _, err := RunVNIngest(dir, db, VNIngestOptions{}); err == nil ||
		!strings.Contains(err.Error(), "-harvest") {
		t.Errorf("缺留证应指路 -harvest: %v", err)
	}
}

// ---- 映射表与护栏（直测，优先于入库侧）----

func TestVNEffectLevelsTable(t *testing.T) {
	want := map[string]string{
		"HP": "VN宪法", "BL": "VN法典", "L": "VN法律", "PL": "VN法令",
		"NQ": "VN决议", "NĐ": "VN政令", "QĐ": "VN决定", "CT": "VN指示",
		"TT": "VN通报", "TTLT": "VN联合通报", "VBHN": "VN合并文本", "CV": "VN公函",
		// 实收 code 变体（§7.5 实查）：Lu/TTLT_TW 归既有级，VBHC 归 VN行政文书；
		// CThi（§7.7）自署名与 CT 同源，归既有级 VN指示，无需 schema 扩枚举。
		"Lu": "VN法律", "TTLT_TW": "VN联合通报", "VBHC": "VN行政文书", "CThi": "VN指示",
		// 平铺历史归类 17 类实查（§7.8，拍板 2026-12-06 扩表）：同称归既有级 2 类 +
		// 异称新级 14 类（v23）；CHUA_XAC_DINH 自署未定不入表（fail-closed 留人工）。
		"LVBM-CV": "VN公函", "LVB-VBLQ": "VN行政文书",
		"LVB-SLe": "VN敕令", "L-CTN": "VN令", "LVB-CTr": "VN规划",
		"NQLT": "VN联合决议", "LVBM-HD": "VN协定", "VBHTH": "VN汇编文本",
		"LVBM-CU": "VN公约", "LVB-VBK": "VN其它文书", "LVBM-TB": "VN通知",
		"LVBM-TTLB": "VN部际通报", "LVBM-SL": "VN敕律", "LVBM-NDT": "VN议定书",
		"LVBM-BGN": "VN备忘录", "LVBM-TT": "VN协议",
	}
	if len(VNEffectLevels) != len(want) {
		t.Fatalf("映射表规模失真: %d", len(VNEffectLevels))
	}
	for code, lvl := range want {
		if got := VNEffectLevels[code]; got != lvl {
			t.Errorf("VNEffectLevels[%q] = %q, want %q", code, got, lvl)
		}
		if got := DeriveJurisdiction(lvl); got != "VN" {
			t.Errorf("DeriveJurisdiction(%q) = %q, want VN", lvl, got)
		}
		if !nationalEffectLevels[lvl] {
			t.Errorf("%q 必须进 nationalEffectLevels 护栏（VN 条目不进地域列）", lvl)
		}
	}
	if got := VNEffectLevels["XB"]; got != "" {
		t.Errorf("表外 code 必须空（fail-closed 不猜）: %q", got)
	}
}

func TestVNIntervalFloor(t *testing.T) {
	if got := (&vnSource{MinInterval: time.Millisecond}).interval(); got != vnMinIntervalFloor {
		t.Errorf("限速下限不可绕过: %v", got)
	}
	if got := (&vnSource{MinInterval: 5 * time.Second}).interval(); got != 5*time.Second {
		t.Errorf("高于下限应照给: %v", got)
	}
	if vnMinIntervalFloor != 2*time.Second {
		t.Errorf("下限即 2s（同 govcn/jp/hk 纪律）")
	}
}

// TestVNSitemapCommentParsing index 注释归属判定（central/local/未知/片号提取）。
func TestVNSitemapCommentParsing(t *testing.T) {
	raw := []byte(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
		`<!-- Trung ương --><sitemap><loc>https://vbpl.vn/sitemap/1.xml</loc></sitemap>` +
		`<!-- Địa phương --><sitemap><loc>https://vbpl.vn/sitemap/13.xml</loc></sitemap>` +
		`<!-- Trang tĩnh --><sitemap><loc>https://vbpl.vn/sitemap/0.xml</loc></sitemap></sitemapindex>`)
	refs, err := vnParseSitemapIndex(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 3 || vnSliceNum(refs[0].Loc) != 1 || vnSliceNum(refs[1].Loc) != 13 || vnSliceNum(refs[2].Loc) != 0 {
		t.Fatalf("片号提取失真: %+v", refs)
	}
	if vnScopeOfComment(refs[0].Comment) != "central" || vnScopeOfComment(refs[1].Comment) != "local" {
		t.Errorf("注释归属判定失真: %q %q", refs[0].Comment, refs[1].Comment)
	}
	if vnScopeOfComment(refs[2].Comment) != "" {
		t.Errorf("未知归属必须空（不猜）")
	}
	if id := vnDetailID("https://vbpl.vn/van-ban/chi-tiet/qd-15-2024-7788"); id != "7788" {
		t.Errorf("尾部 id 提取失真: %q", id)
	}
	if id := vnDetailID("https://vbpl.vn/static/x-1"); id != "" {
		t.Errorf("/van-ban/ 前缀外必须拒: %q", id)
	}
	if id := vnDetailID("https://vbpl.vn/van-ban/chi-tiet/khong-so"); id != "" {
		t.Errorf("尾部无 -<数字> 必须拒: %q", id)
	}
}
