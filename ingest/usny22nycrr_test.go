// usny22nycrr_test.go：22 NYCRR 通道解析器与入库的测试（httptest 离线）。
package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

const ny22PageTpl = `<!doctype html><html><head><title>x</title></head><body>
<h1>N.Y. Comp. Codes R. &amp; Regs. Tit. 22 § %[1]s - 节题 %[1]s</h1>
<div class="tab-content">
<div class="tab-pane active" id="tab_default_1">
<!-- 'text' content area -->
<p>（a）这是第 %[1]s 节的正文内容，足够长以通过空壳闸门，机器可读的结构化承载。</p>
<p>（b）第二款正文继续。</p>
</div>
<div class="statereg-note">
<note>Amended <span class="regcitation">New York State Register June 4, 2025/Volume LIII, Issue 22</span>, eff. <effectivedate>6/4/2025</effectivedate></note>
<note>Amended <span class="regcitation">New York State Register January 1, 2020/Volume XLVII, Issue 1</span>, eff. <effectivedate>1/1/2020</effectivedate></note>
</div>
</div>
</div></body></html>`

func ny22TOCPage(secLinks []string) string {
	s := "<!doctype html><html><body>"
	for _, l := range secLinks {
		s += `<li><a href="` + l + `">§ 链接</a></li>`
	}
	// part 名照录素材：目录页上的 part 链接（带链接文本）
	s += `<a href="/regulations/new-york/title-22/subtitle-B/chapter-I/subchapter-A/part-500">Part 500 - Rules Of Practice</a>`
	s += "</body></html>"
	return s
}

func TestParseNY22SectionPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, ny22PageTpl, "500.2")
	}))
	defer srv.Close()
	dir := t.TempDir()
	db0 := openTestDB(t, dir)
	c := &NY22CRR{DataDir: dir, DB: db0, Base: srv.URL}
	body, _, err := c.fetch(context0(), srv.URL+"/regulations/new-york/22-NYCRR-500.2", "500.2")
	if err != nil {
		t.Fatal(err)
	}
	sec, err := parse.ParseNY22SectionPage(body)
	if err != nil {
		t.Fatal(err)
	}
	if sec.SecNo != "500.2" || sec.PartNo != 500 {
		t.Fatalf("节号/part 错：%+v", sec)
	}
	if sec.Title != "节题 500.2" {
		t.Fatalf("节题照录错：%q", sec.Title)
	}
	if sec.Amended != "6/4/2025" {
		t.Fatalf("最晚修订日应取 6/4/2025（字典序最大≠最晚），实际 %q", sec.Amended)
	}
	// 留证落盘只追加
	if _, err := os.Stat(filepath.Join(dir, "incoming", "us", "NY", "rules22", "500_2.html")); err != nil {
		t.Fatalf("留证未落盘: %v", err)
	}
}

func TestParseNY22EmptyShellRejected(t *testing.T) {
	raw := []byte(`<h1>N.Y. Comp. Codes R. & Regs. Tit. 22 § 500.9 - X</h1>
<!-- 'text' content area --><div class="statereg-note"></div>`)
	if _, err := parse.ParseNY22SectionPage(raw); err == nil {
		t.Fatal("空壳应 fail-closed 拒采")
	}
}

func TestRunNY22CollectAndIngest(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// 目录页（全量枚举起点 title-22 整树）→ 两节 500.1/500.2（court_appeals 栏）
	// + 一节 1700.1（title-22 在册、五栏外——out_of_range 单独归档）
	sec1 := "/regulations/new-york/22-NYCRR-500.1"
	sec2 := "/regulations/new-york/22-NYCRR-500.2"
	sec3 := "/regulations/new-york/22-NYCRR-1700.1"
	toc := ny22TOCPage([]string{sec1, sec2, sec3})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case p == "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case p == NY22CRRRoot:
			fmt.Fprint(w, toc)
		default:
			sec := filepath.Base(p)
			if i := strings.LastIndex(sec, "22-NYCRR-"); i >= 0 {
				fmt.Fprintf(w, ny22PageTpl, strings.TrimSuffix(strings.TrimPrefix(sec[i+len("22-NYCRR-"):], ".html"), ""))
				return
			}
			fmt.Fprintf(w, ny22PageTpl, "500.1")
		}
	}))
	defer srv.Close()
	c := &NY22CRR{DataDir: dir, DB: db, Base: srv.URL}
	rep, err := RunNY22Collect(context0(), c, "2026-12-29")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Enumerated != 3 || rep.Downloaded != 3 {
		t.Fatalf("全量应采 500.1/500.2/1700.1 三节（栏外在册也采，记账侧分档），实际 %+v", rep)
	}
	// 逐栏恒等式：Σenumerated == Enumerated 且 Σcollected == 实采数
	var sumE, sumC int
	cols := map[string]NY22ColumnStat{}
	for _, cs := range rep.Columns {
		cols[cs.Column] = cs
		sumE += cs.Enumerated
		sumC += cs.Collected
	}
	if sumE != rep.Enumerated || sumC != rep.Downloaded+rep.FromCache {
		t.Fatalf("逐栏恒等式失真：%d/%d vs %d", sumE, sumC, rep.Enumerated)
	}
	if ca, ok := cols["court_appeals"]; !ok || ca.Parts != 1 || ca.Enumerated != 2 || ca.Collected != 2 {
		t.Fatalf("court_appeals 栏记账错：%+v", cols)
	}
	if oo, ok := cols[NY22ColumnOutOfRange]; !ok || oo.Parts != 1 || oo.Enumerated != 1 || oo.Collected != 1 {
		t.Fatalf("out_of_range 档记账错：%+v", cols)
	}
	// part 名照录留证
	pj, err := os.ReadFile(filepath.Join(dir, "incoming", "us", "NY", "rules22", "_parts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var names map[string]string
	if err := json.Unmarshal(pj, &names); err != nil {
		t.Fatal(err)
	}
	if names["500"] != "Part 500 - Rules Of Practice" {
		t.Fatalf("part 名照录错：%+v", names)
	}
	// 入库：2 part 3 节（含 out_of_range part）
	irep, err := RunNY22Ingest(dir, db, "2026-12-29", NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if irep.Imported != 2 || irep.Articles != 3 {
		t.Fatalf("应入库 2 part 3 节，实际 %+v", irep.Counts)
	}
	if irep.Columns["court_appeals"] != 2 || irep.Columns[NY22ColumnOutOfRange] != 1 {
		t.Fatalf("逐栏入库记账错：%+v", irep.Columns)
	}
	var level, form string
	if err := db.QueryRow(`SELECT COALESCE(effect_level,''), COALESCE(doc_form,'') FROM law WHERE law_id='usny_nycrr-part500'`).
		Scan(&level, &form); err != nil {
		t.Fatal(err)
	}
	if level != "州规章" || form != "US-RUL" {
		t.Fatalf("应州规章/US-RUL，实际 %s/%s", level, form)
	}
	// 例外条款：机器确认
	ac, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if ac.ConfirmedNew != 2 {
		t.Fatalf("22 NYCRR 文档应机器确认 2 件，实际 %d（例外 %d）", ac.ConfirmedNew, ac.Exceptions)
	}
	// 复跑幂等
	irep2, err := RunNY22Ingest(dir, db, "2026-12-29", NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if irep2.Imported != 0 || irep2.Counts["skip_dup_db"] != 2 {
		t.Fatalf("复跑应 skip_dup_db 2 零写入，实际 %+v", irep2.Counts)
	}
}

func context0() context.Context { return context.Background() }

// TestNY22ColumnName 五栏闭区间边界与栏外归档（2026-12-30 实核 211 部的
// 分档谓词；边界值逐点钉死，防手滑改宽）。
func TestNY22ColumnName(t *testing.T) {
	cases := []struct {
		part int
		want string
	}{
		{1, "chief_judge"}, {81, "chief_judge"}, {82, NY22ColumnOutOfRange},
		{100, "chief_admin"}, {161, "chief_admin"}, {162, NY22ColumnOutOfRange},
		{200, "trial_courts"}, {221, "trial_courts"}, {222, NY22ColumnOutOfRange},
		{500, "court_appeals"}, {540, "court_appeals"}, {541, NY22ColumnOutOfRange},
		{600, "appellate_division"}, {1500, "appellate_division"},
		{1501, NY22ColumnOutOfRange},
		// 实核栏外 part 抽点（台账 out_of_range 档成员）
		{1590, NY22ColumnOutOfRange}, {6000, NY22ColumnOutOfRange}, {7400, NY22ColumnOutOfRange},
	}
	for _, tc := range cases {
		if got := ny22ColumnName(tc.part); got != tc.want {
			t.Errorf("ny22ColumnName(%d)=%s 应 %s", tc.part, got, tc.want)
		}
	}
}

// TestNY22PartsRegistryMerge _parts.json 只追加：既有 entries 不改动，
// 新发现 part 增量并入（全量采证的目录页发现新 part 名时不得覆盖试点批名录）。
func TestNY22PartsRegistryMerge(t *testing.T) {
	dir := t.TempDir()
	db0 := openTestDB(t, dir)
	rulesDir := filepath.Join(dir, "incoming", "us", "NY", "rules22")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := map[string]string{"500": "Part 500 - Rules Of Practice（试点批旧录）"}
	b, _ := json.MarshalIndent(old, "", "  ")
	if err := os.WriteFile(filepath.Join(rulesDir, "_parts.json"), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	// 目录页发现 part 500（同名不同文——不得改写旧录）与 part 100（新录）
	toc := `<html><body><a href="/regulations/new-york/title-22/subtitle-B/chapter-I/subchapter-A/part-500">Part 500 新文本不得覆盖</a>` +
		`<a href="/regulations/new-york/title-22/subtitle-B/chapter-IV/subchapter-B/part-100">Part 100 - Uniform Rules</a></body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case NY22CRRRoot:
			fmt.Fprint(w, toc)
		default:
			fmt.Fprint(w, toc)
		}
	}))
	defer srv.Close()
	c := &NY22CRR{DataDir: dir, DB: db0, Base: srv.URL}
	if _, err := RunNY22Collect(context0(), c, "2026-12-30"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(rulesDir, "_parts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var merged map[string]string
	if err := json.Unmarshal(raw, &merged); err != nil {
		t.Fatal(err)
	}
	if merged["500"] != "Part 500 - Rules Of Practice（试点批旧录）" {
		t.Fatalf("既有 entries 被改写：%q", merged["500"])
	}
	if merged["100"] != "Part 100 - Uniform Rules" {
		t.Fatalf("新发现 part 未增量并入：%+v", merged)
	}
}

// TestNY22RejectedRegistry 空壳拒入名录（_rejected.json 只追加）：
// 缓存命中且在册的节复跑不再采不验（Rejected 记账）；新拒入增量并入名录，
// 既有 entries 不改动。恒等式：Enumerated == 采成 + Rejected + Failed。
func TestNY22RejectedRegistry(t *testing.T) {
	dir := t.TempDir()
	db0 := openTestDB(t, dir)
	rulesDir := filepath.Join(dir, "incoming", "us", "NY", "rules22")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 既有拒入名录：500.9 空壳在案（reason 与日期不得被改写）
	old := map[string]map[string]string{
		"500.9": {"reason": "采后验失败: 内容区正文为空（9 字节）——不采空壳", "rejected_at": "2026-12-29"},
	}
	ob, _ := json.MarshalIndent(old, "", "  ")
	if err := os.WriteFile(filepath.Join(rulesDir, "_rejected.json"), append(ob, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	// 500.9 的留证在案（缓存命中）；1700.1 为新增空壳（首采拒入并增量入册）
	shell := `<h1>N.Y. Comp. Codes R. & Regs. Tit. 22 § 500.9 - X</h1><!-- 'text' content area --><div class="statereg-note"></div>`
	if err := os.WriteFile(filepath.Join(rulesDir, "500_9.html"), []byte(shell), 0o644); err != nil {
		t.Fatal(err)
	}
	toc := ny22TOCPage([]string{"/regulations/new-york/22-NYCRR-500.1", "/regulations/new-york/22-NYCRR-500.9", "/regulations/new-york/22-NYCRR-1700.1"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case NY22CRRRoot:
			fmt.Fprint(w, toc)
		default:
			if strings.Contains(r.URL.Path, "22-NYCRR-1700.1") {
				fmt.Fprint(w, `<h1>N.Y. Comp. Codes R. & Regs. Tit. 22 § 1700.1 - X</h1><!-- 'text' content area --><div class="statereg-note"></div>`)
				return
			}
			fmt.Fprintf(w, ny22PageTpl, "500.1")
		}
	}))
	defer srv.Close()
	c := &NY22CRR{DataDir: dir, DB: db0, Base: srv.URL}
	rep, err := RunNY22Collect(context0(), c, "2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rejected != 1 || rep.Downloaded != 1 {
		t.Fatalf("在册空壳应 Rejected=1 不再采、500.1 应采成，实际 %+v", rep)
	}
	if rep.Enumerated != rep.Downloaded+rep.FromCache+rep.Rejected+len(rep.Failed) {
		t.Fatalf("恒等式失真：%+v", rep)
	}
	if len(rep.Failed) != 1 || !strings.Contains(rep.Failed[0], "1700.1") {
		t.Fatalf("新空壳应如实 Failed 并增量入册：%v", rep.Failed)
	}
	raw, err := os.ReadFile(filepath.Join(rulesDir, "_rejected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var merged map[string]struct {
		Reason     string `json:"reason"`
		RejectedAt string `json:"rejected_at"`
	}
	if err := json.Unmarshal(raw, &merged); err != nil {
		t.Fatal(err)
	}
	if merged["500.9"].RejectedAt != "2026-12-29" || !strings.Contains(merged["500.9"].Reason, "9 字节") {
		t.Fatalf("既有名录 entries 被改写：%+v", merged["500.9"])
	}
	if _, ok := merged["1700.1"]; !ok {
		t.Fatalf("新拒入未增量并入：%+v", merged)
	}
	// 复跑：在册空壳（含刚入册的 1700.1）全部 Rejected，零 Failed
	rep2, err := RunNY22Collect(context0(), c, "2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Rejected != 2 || len(rep2.Failed) != 0 || rep2.Downloaded != 0 {
		t.Fatalf("复跑应全部名录命中零新采零失败，实际 %+v", rep2)
	}
}

// TestNY22FetchRetry 瞬时错误（连接被掐/5xx）退避重试即愈；404 不重试
// （真缺页不该耗重试预算）。2026-12-30 实核：LII 偶发连接重置，重试 200。
func TestNY22FetchRetry(t *testing.T) {
	dir := t.TempDir()
	db0 := openTestDB(t, dir)
	orig := ny22RetryWait
	ny22RetryWait = time.Millisecond
	defer func() { ny22RetryWait = orig }()
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case "/flaky":
			if hits <= 2 {
				w.WriteHeader(503)
				return
			}
			fmt.Fprint(w, "ok-body")
		case "/gone":
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c := &NY22CRR{DataDir: dir, DB: db0, Base: srv.URL}
	body, _, err := c.fetchWithRetry(context0(), srv.URL+"/flaky", "")
	if err != nil || string(body) != "ok-body" {
		t.Fatalf("瞬时 5xx 应重试即愈：%q %v", body, err)
	}
	before := hits
	_, _, err = c.fetchWithRetry(context0(), srv.URL+"/gone", "")
	if err == nil {
		t.Fatal("404 应如实失败")
	}
	if hits != before+1 {
		t.Fatalf("404 不该重试（应恰 1 次尝试），实际 %d 次", hits-before)
	}
}
