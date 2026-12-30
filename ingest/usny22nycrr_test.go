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
	// 目录页 → 两节 500.1/500.2 + 一节点范围外 1700.1（试点闸门外）
	sec1 := "/regulations/new-york/22-NYCRR-500.1"
	sec2 := "/regulations/new-york/22-NYCRR-500.2"
	sec3 := "/regulations/new-york/22-NYCRR-1700.1"
	toc := ny22TOCPage([]string{sec1, sec2, sec3})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case p == "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case p == "/regulations/new-york/title-22/subtitle-B":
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
	if rep.Enumerated != 2 || rep.Downloaded != 2 {
		t.Fatalf("试点闸应放行 500.1/500.2 两节（1700.1 在范围外），实际 %+v", rep)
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
	// 入库：1 part 2 节
	irep, err := RunNY22Ingest(dir, db, "2026-12-29", NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if irep.Imported != 1 || irep.Articles != 2 {
		t.Fatalf("应入库 1 part 2 节，实际 %+v", irep.Counts)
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
	if ac.ConfirmedNew != 1 {
		t.Fatalf("22 NYCRR 文档应机器确认 1 件，实际 %d（例外 %d）", ac.ConfirmedNew, ac.Exceptions)
	}
	// 复跑幂等
	irep2, err := RunNY22Ingest(dir, db, "2026-12-29", NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if irep2.Imported != 0 || irep2.Counts["skip_dup_db"] != 1 {
		t.Fatalf("复跑应 skip_dup_db 1 零写入，实际 %+v", irep2.Counts)
	}
}

func context0() context.Context { return context.Background() }
