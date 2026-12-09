// nmpa_test.go NMPA 列表浏览与详情留证的离线测试：fake PageBrowser 按 URL 路由
// 合成页面（列表页条目/WAF 特征页/详情页 outerHTML），虚拟时钟照 govlist_test.go
// 注入手法断言限速下限。站点形态依据 docs/sources-nmpa.md 实查记录。
package browser

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// nmpaFakePage 按 URL 挂载的合成页面。
type nmpaFakePage struct {
	entries []nmpaRawEntry // 列表页条目（evaluate 回传前已是 JS 口径：绝对 URL、去括号日期）
	total   string         // 分页区文本（如「共166页」）
	waf     bool           // 页面文本命中 WAF/拦截特征
	dead    bool           // 页面为 404/不存在（探测回 dead，不计熔断）
	// hasMain = 页面带实义主内容容器（详情页 div.wenzhang / 列表页 div.yp-child-list）。
	// 新探测按容器优先：有实义内容即 clean，正文数字串（注册证号等）含 403/404
	// 也不误判——实盘教训 2026-12-06 ggtg 7 件误报熔断。
	hasMain bool
	html    string // 详情页 document.documentElement.outerHTML
	href    string // location.href 覆写（主机核验测试用；空 = 打开的 URL）
	// inlineCap >0 时，分块回传 JSON 截断到该字节数——模拟老构建 evaluate
	// 无 maxChars、默认内联约 15000 字节的静默截断。
	inlineCap int
}

// nmpaFakeBrowser NMPA 专用 fake：按 URL 路由（列表浏览允许未知 index URL = 空页；
// 详情采集 strictOpen，未知 URL 报错防测试拼错）。
type nmpaFakeBrowser struct {
	pages      map[string]*nmpaFakePage
	strictOpen bool
	opened     []string
	closed     int
	chunkCalls int
	curURL     string
	cur        *nmpaFakePage
}

func (f *nmpaFakeBrowser) Enabled() bool { return true }

func (f *nmpaFakeBrowser) Open(ctx context.Context, url string) (int, error) {
	p, ok := f.pages[url]
	if !ok {
		if f.strictOpen {
			return 0, fmt.Errorf("fake: 未知详情页 %s", url)
		}
		if !strings.Contains(filepath.Base(url), "index") {
			return 0, fmt.Errorf("fake: 非法浏览 URL %s", url)
		}
		p = &nmpaFakePage{} // 页码越界 = 无条目无特征的干净空页
	}
	f.opened = append(f.opened, url)
	f.curURL, f.cur = url, p
	return len(f.opened), nil
}

func (f *nmpaFakeBrowser) ClosePage(ctx context.Context, pageID int) error {
	f.closed++
	return nil
}

func (f *nmpaFakeBrowser) Evaluate(ctx context.Context, pageID int, code string) (string, error) {
	switch {
	case strings.Contains(code, "return location.href;"):
		if f.cur != nil && f.cur.href != "" {
			return f.cur.href, nil
		}
		return f.curURL, nil
	case strings.Contains(code, "document.title"):
		if f.cur != nil && f.cur.hasMain {
			return "clean", nil
		}
		if f.cur != nil && f.cur.waf {
			return "waf", nil
		}
		if f.cur != nil && f.cur.dead {
			return "dead", nil
		}
		return "clean", nil
	case strings.Contains(code, "div.yp-child-list"):
		items := []nmpaRawEntry{}
		total := ""
		if f.cur != nil {
			items = f.cur.entries
			total = f.cur.total
		}
		if items == nil {
			items = []nmpaRawEntry{}
		}
		b, _ := json.Marshal(map[string]any{"total": total, "items": items})
		return string(b), nil
	case strings.Contains(code, "documentElement.outerHTML"):
		m := reNMPAChunkOff.FindStringSubmatch(code)
		ms := reNMPAChunkSize.FindStringSubmatch(code)
		if m == nil || ms == nil || f.cur == nil {
			return "", fmt.Errorf("fake: 分块脚本缺偏移/块幅")
		}
		var off, size int
		fmt.Sscanf(m[1], "%d", &off)
		fmt.Sscanf(ms[1], "%d", &size)
		f.chunkCalls++
		h := f.cur.html
		total := len(h)
		chunk := ""
		if off < total {
			end := off + size
			if end > total {
				end = total
			}
			chunk = h[off:end]
		}
		b, _ := json.Marshal(map[string]any{"total": total, "chunk": chunk})
		if f.cur.inlineCap > 0 && len(b) > f.cur.inlineCap {
			b = b[:f.cur.inlineCap] // 静默截断：回传变坏 JSON
		}
		return string(b), nil
	}
	return "", fmt.Errorf("fake: 未知脚本（不得自由代码）")
}

// nmpaBase xzhgfxwj 栏目 URL 前缀（与 NMPASections 一致）。
const nmpaBase = "https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/"

// nmpaEntries 合成一页：20 条合法条目（URL 尾 17 位数字）+ 噪声（外链、非 html、空标题）。
func nmpaEntries(page int) []nmpaRawEntry {
	var out []nmpaRawEntry
	for i := 1; i <= 20; i++ {
		out = append(out, nmpaRawEntry{
			Title: fmt.Sprintf("药品公告甲-%d-%d", page, i),
			URL:   fmt.Sprintf("https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/%017d.html", page*100+i),
			Date:  "2026-11-30",
		})
	}
	out = append(out,
		nmpaRawEntry{Title: "噪声外链", URL: "https://evil.example/a.html", Date: "2026-11-30"},
		nmpaRawEntry{Title: "噪声资源", URL: "https://www.nmpa.gov.cn/x/style.css"},
		nmpaRawEntry{Title: "", URL: "https://www.nmpa.gov.cn/x/00000000000009999.html"},
	)
	return out
}

func nmpaListFake(pageCount int) *nmpaFakeBrowser {
	f := &nmpaFakeBrowser{pages: map[string]*nmpaFakePage{}}
	for p := 1; p <= pageCount; p++ {
		f.pages[nmpaPageURL(nmpaBase, p)] = &nmpaFakePage{
			entries: nmpaEntries(p), total: fmt.Sprintf("共%d页", pageCount),
		}
	}
	return f
}

func readNMPAList(t *testing.T, path string) []NMPAEntry {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读清单失败: %v", err)
	}
	var entries []NMPAEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		t.Fatalf("清单解析失败: %v", err)
	}
	return entries
}

// TestNMPAListMultiPageEmptyStop 满页采集 → 页码越界干净空页连续 3 页 → empty_page；
// 噪声被滤、20 条/页、清单原子落盘无 .part 残留。
func TestNMPAListMultiPageEmptyStop(t *testing.T) {
	dir := t.TempDir()
	out := DefaultNMPAListOutPath(dir, "xzhgfxwj")
	f := nmpaListFake(3)
	rep, err := RunNMPAListAgent(context.Background(), f, "xzhgfxwj", NMPAListOptions{Delay: 2 * time.Second}, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.StoppedAt != "empty_page" {
		t.Errorf("空页三连应 empty_page 停: %s", rep.StoppedAt)
	}
	if rep.Pages != 6 || len(rep.Entries) != 60 { // 3 满页 + 3 空页，每页 20 条
		t.Errorf("pages=%d entries=%d", rep.Pages, len(rep.Entries))
	}
	if rep.Total != "共3页" {
		t.Errorf("total=%q", rep.Total)
	}
	if rep.Section != "xzhgfxwj" || rep.StartURL != nmpaBase+"index.html" {
		t.Errorf("报告头: %+v", rep)
	}
	if got := readNMPAList(t, out); len(got) != 60 {
		t.Errorf("落盘条目=%d", len(got))
	}
	if _, err := os.Stat(out + ".part"); !os.IsNotExist(err) {
		t.Error("原子写不得残留 .part")
	}
	if f.closed != rep.Pages {
		t.Errorf("每页都应关闭: opened=%d closed=%d", len(f.opened), f.closed)
	}
}

// TestNMPAListWAFFailFast WAF 特征页且无条目 → 立即报错，已采条目照常落盘（partial）。
func TestNMPAListWAFFailFast(t *testing.T) {
	dir := t.TempDir()
	out := DefaultNMPAListOutPath(dir, "xzhgfxwj")
	f := nmpaListFake(2)
	f.pages[nmpaPageURL(nmpaBase, 3)] = &nmpaFakePage{waf: true}
	rep, err := RunNMPAListAgent(context.Background(), f, "xzhgfxwj", NMPAListOptions{Delay: 2 * time.Second}, out, nil)
	if err == nil {
		t.Fatal("WAF 页必须报错，不得重试硬闯")
	}
	if !strings.Contains(rep.StoppedAt, "error:") || !strings.Contains(rep.StoppedAt, "WAF") {
		t.Errorf("StoppedAt 应标注 error+WAF: %s", rep.StoppedAt)
	}
	if rep.Pages != 2 || len(rep.Entries) != 40 {
		t.Errorf("已采条目应如实保留: pages=%d entries=%d", rep.Pages, len(rep.Entries))
	}
	if got := readNMPAList(t, out); len(got) != 40 {
		t.Errorf("partial 清单应落盘 40 条: %d", len(got))
	}
}

// TestNMPAListDelayFloor 虚拟时钟：页间隔低于 2s 下限一律抬到 ≥2s。
func TestNMPAListDelayFloor(t *testing.T) {
	clock := time.Now()
	pauseCh := make(chan time.Duration, 64)
	f := nmpaListFake(4)
	out := filepath.Join(t.TempDir(), "list.json")
	rep, err := runNMPAListAgent(context.Background(), f, "xzhgfxwj",
		NMPAListOptions{MaxPages: 4, Delay: time.Millisecond}, out, nil, &clock, pauseCh, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if rep.StoppedAt != "max_pages" {
		t.Fatalf("stopped=%s", rep.StoppedAt)
	}
	var got []time.Duration
drain:
	for {
		select {
		case d := <-pauseCh:
			got = append(got, d)
		default:
			break drain
		}
	}
	if len(got) != 3 { // 4 页 = 3 次翻页间隔
		t.Fatalf("翻页等待次数=%d", len(got))
	}
	for _, d := range got {
		if d < nmpaMinDelay {
			t.Errorf("翻页等待低于 2s 下限: %v", d)
		}
	}
}

// TestNMPAListStartPage 续采：起始页直接经静态分页 URL 到达，不访问前置页。
// 分页 0 偏移（2026-12-07 修正）：第 4 页 = index_3.html。
func TestNMPAListStartPage(t *testing.T) {
	f := nmpaListFake(5)
	out := filepath.Join(t.TempDir(), "list.json")
	rep, err := RunNMPAListAgent(context.Background(), f, "xzhgfxwj",
		NMPAListOptions{MaxPages: 2, StartPage: 4, Delay: 2 * time.Second}, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{nmpaBase + "index_3.html", nmpaBase + "index_4.html"}
	if len(f.opened) != 2 || f.opened[0] != want[0] || f.opened[1] != want[1] {
		t.Errorf("应只打开续接页: %v", f.opened)
	}
	if rep.StoppedAt != "max_pages" || len(rep.Entries) != 40 || rep.StartURL != want[0] {
		t.Errorf("续接结果: %+v", rep)
	}
}

// TestNMPAListHrefMismatch Open 后 URL 核验不过 → 报错，绝不在错误页采集。
func TestNMPAListHrefMismatch(t *testing.T) {
	f := nmpaListFake(3)
	f.pages[nmpaBase+"index.html"].href = "https://evil.example/phishing"
	out := filepath.Join(t.TempDir(), "list.json")
	_, err := RunNMPAListAgent(context.Background(), f, "xzhgfxwj", NMPAListOptions{Delay: 2 * time.Second}, out, nil)
	if err == nil || !strings.Contains(err.Error(), "核验不过") {
		t.Fatalf("URL 核验不过必须报错: %v", err)
	}
}

func TestNMPAUnknownSection(t *testing.T) {
	f := nmpaListFake(1)
	if _, err := RunNMPAListAgent(context.Background(), f, "瞎填", NMPAListOptions{}, filepath.Join(t.TempDir(), "l.json"), nil); err == nil {
		t.Error("未知栏目码必须报错")
	}
	if _, err := RunNMPAHarvest(context.Background(), f, t.TempDir(), "瞎填", NMPAHarvestOptions{}, nil); err == nil {
		t.Error("未知栏目码必须报错")
	}
}

// TestNMPAPageURLZeroOffset 分页 0 偏移实查坐实（2026-12-07 修正）：分页控件
// 「2→index_1.html」，ggtg/nbmgzh 两栏目一致；此前 1 偏移致 0 偏移第 1 页
// 从未被访问（ggtg 实漏 20 件）。
func TestNMPAPageURLZeroOffset(t *testing.T) {
	if got := nmpaPageURL(nmpaBase, 1); got != nmpaBase+"index.html" {
		t.Errorf("第 1 页应为 index.html，得 %q", got)
	}
	for page, want := range map[int]string{2: "index_1.html", 3: "index_2.html", 1323: "index_1322.html"} {
		if got := nmpaPageURL(nmpaBase, page); got != nmpaBase+want {
			t.Errorf("第 %d 页应为 %s，得 %q", page, want, got)
		}
	}
}

// TestParseNMPAListExtract href 解绝对 + URL 硬校验过滤 + 日期去括号/非法留空。
func TestParseNMPAListExtract(t *testing.T) {
	pageURL := nmpaBase + "index_2.html"
	raw := `noise {"total":"共166页","items":[` +
		`{"title":"同目录相对链接条目","url":"20261130145254168.html","date":"(2026-11-30)"},` +
		`{"title":"绝对条目","url":"https://www.nmpa.gov.cn/x/20261130145254169.html","date":"乱码"},` +
		`{"title":"伪装域","url":"https://www.nmpa.gov.cn.evil.example/x.html"},` +
		`{"title":"协议伪装","url":"http://www.nmpa.gov.cn/x.html"},` +
		`{"title":"资源","url":"https://www.nmpa.gov.cn/x.js"},` +
		`{"title":"","url":"https://www.nmpa.gov.cn/x/1.html"}]} noise`
	entries, total := ParseNMPAListExtract(raw, pageURL, "ggtg")
	if total != "共166页" {
		t.Errorf("total=%q", total)
	}
	if len(entries) != 2 {
		t.Fatalf("应滤掉伪装域/非 https/非 .html/空标题: %+v", entries)
	}
	if entries[0].URL != "https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/20261130145254168.html" {
		t.Errorf("相对链接应解绝对: %s", entries[0].URL)
	}
	if entries[0].Date != "2026-11-30" {
		t.Errorf("日期应去括号: %q", entries[0].Date)
	}
	if entries[1].Date != "" {
		t.Errorf("非法日期应如实留空: %q", entries[1].Date)
	}
	// 栏目级 host 白名单（2026-12-08 拍板 a 案）：samr 外链仅在 nbmgzh
	// 放行；同一 raw 在其他栏目仍被滤。
	samrRaw := `noise {"items":[` +
		`{"title":"samr 外链","url":"https://www.samr.gov.cn/zw/zfxxgk/fdzdgknr/fgs/art/2026/art_e4d03a20c0fd49769e408c7bf3791ff5.html"}]} noise`
	if got, _ := ParseNMPAListExtract(samrRaw, nmpaBase+"index.html", "nbmgzh"); len(got) != 1 {
		t.Errorf("nbmgzh 应放行 samr 外链: %+v", got)
	}
	if got, _ := ParseNMPAListExtract(samrRaw, nmpaBase+"index.html", "ggtg"); len(got) != 0 {
		t.Errorf("ggtg 不应放行 samr 外链: %+v", got)
	}
}

// TestNMPASlugFromURL slug 规则：URL 尾部恰好 17 位数字，否则 sha256(URL) hex 前 16。
func TestNMPASlugFromURL(t *testing.T) {
	if got := NMPASlugFromURL("https://www.nmpa.gov.cn/xxgk/ggtg/20261130145254168.html"); got != "20261130145254168" {
		t.Errorf("17 位数字: %s", got)
	}
	sum := sha256.Sum256([]byte("https://www.nmpa.gov.cn/xxgk/ggtg/other.html"))
	want := hex.EncodeToString(sum[:])[:16]
	if got := NMPASlugFromURL("https://www.nmpa.gov.cn/xxgk/ggtg/other.html"); got != want {
		t.Errorf("无数字回退 sha16: %s != %s", got, want)
	}
	// 19 位数字不是「恰好 17 位」→ 回退 sha16。
	sum2 := sha256.Sum256([]byte("https://www.nmpa.gov.cn/x/1234567890123456789.html"))
	if got := NMPASlugFromURL("https://www.nmpa.gov.cn/x/1234567890123456789.html"); got != hex.EncodeToString(sum2[:])[:16] {
		t.Errorf("长数字串应回退 sha16: %s", got)
	}
}

// nmpaWriteList 详情采集入参：手写某栏目 list.json。
func nmpaWriteList(t *testing.T, dataDir, section string, entries []NMPAEntry) {
	t.Helper()
	path := DefaultNMPAListOutPath(dataDir, section)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(entries)
	if err := os.WriteFile(path, body, 0o640); err != nil {
		t.Fatal(err)
	}
}

func nmpaGunzip(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读留证失败: %v", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("gzip 解析失败: %v", err)
	}
	var out bytes.Buffer
	if _, err := out.ReadFrom(zr); err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	return out.Bytes()
}

// TestNMPAHarvestEvidenceAndIdempotent 逐篇留证（gzip 原始字节）、已存在即跳过、
// 二次运行全部 skipped（幂等续采）、报告落盘。
func TestNMPAHarvestEvidenceAndIdempotent(t *testing.T) {
	dir := t.TempDir()
	uA := "https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/20261130145254001.html"
	uB := "https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/no-digits.html"
	uC := "https://www.nmpa.gov.cn/xxgk/fgwj/xzhgfxwj/20261130145254003.html"
	nmpaWriteList(t, dir, "gzwjyp", []NMPAEntry{
		{Title: "甲", URL: uA, Date: "2026-11-30"},
		{Title: "乙", URL: uB},
		{Title: "丙", URL: uC},
	})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		uA: {html: "<html><head><title>甲</title></head><body>药品规章正文</body></html>"},
		uB: {html: "<html><body>乙</body></html>"},
		uC: {html: "<html><body>旧留证不读我</body></html>"},
	}}
	// 预置 C 的留证（幂等 skip 的来源），内容不得被覆盖。
	destC := filepath.Join(dir, "incoming", "nmpa", "gzwjyp", "20261130145254003.html.gz")
	var zb bytes.Buffer
	zw := gzip.NewWriter(&zb)
	zw.Write([]byte("<html><body>丙-原有留证</body></html>"))
	zw.Close()
	if err := os.WriteFile(destC, zb.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := RunNMPAHarvest(context.Background(), f, dir, "gzwjyp", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 2 || rep.Skipped != 1 || rep.Partial || len(rep.Failed) != 0 {
		t.Fatalf("首轮: %+v", rep)
	}
	dirC := filepath.Join(dir, "incoming", "nmpa", "gzwjyp")
	if got := string(nmpaGunzip(t, filepath.Join(dirC, "20261130145254001.html.gz"))); !strings.Contains(got, "药品规章正文") {
		t.Errorf("甲留证内容: %s", got)
	}
	slugB := NMPASlugFromURL(uB)
	if _, err := os.Stat(filepath.Join(dirC, slugB+".html.gz")); err != nil {
		t.Errorf("乙应留证为 sha16 文件名: %v", err)
	}
	if got := string(nmpaGunzip(t, destC)); !strings.Contains(got, "原有留证") {
		t.Errorf("已存在留证不得被改写: %s", got)
	}
	if _, err := os.Stat(rep.ReportPath); err != nil {
		t.Errorf("采集报告应落盘: %v", err)
	}

	// 二次运行：全部 skip，零网络浏览。
	f2 := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{}}
	rep2, err := RunNMPAHarvest(context.Background(), f2, dir, "gzwjyp", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Fetched != 0 || rep2.Skipped != 3 || len(f2.opened) != 0 {
		t.Errorf("幂等续采: %+v opened=%v", rep2, f2.opened)
	}
}

// TestNMPAHarvestWAFOneItemContinues 单件 WAF 污染页 → 该件 fail-closed 记失败、
// Partial 如实标注，但不堵整批：不重试该件，后续篇目照限速继续采。
// 实盘教训：ggtg 首采 49 件后单个污染 URL 反复堵死 2.6 万件续采（2026-12-03）。
func TestNMPAHarvestWAFOneItemContinues(t *testing.T) {
	dir := t.TempDir()
	u1 := "https://www.nmpa.gov.cn/x/20261130145254111.html"
	u2 := "https://www.nmpa.gov.cn/x/20261130145254112.html"
	u3 := "https://www.nmpa.gov.cn/x/20261130145254113.html"
	nmpaWriteList(t, dir, "ggtg", []NMPAEntry{{URL: u1}, {URL: u2}, {URL: u3}})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u1: {html: "<html>ok</html>"},
		u2: {waf: true, html: "<html>403 禁止访问</html>"},
		u3: {html: "<html>后续照采</html>"},
	}}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "ggtg", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Partial || rep.Fetched != 2 || len(rep.Failed) != 1 {
		t.Fatalf("单件 WAF 应记失败后续采: %+v", rep)
	}
	if !strings.Contains(rep.Failed[0].Reason, "WAF") || rep.Failed[0].URL != u2 {
		t.Errorf("失败原因: %+v", rep.Failed[0])
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "nmpa", "ggtg", "20261130145254113.html.gz")); err != nil {
		t.Errorf("WAF 后的篇目应照常留证: %v", err)
	}
	// 污染件不得被重试（只打开一次）。
	opened := 0
	for _, u := range f.opened {
		if u == u2 {
			opened++
		}
	}
	if opened != 1 {
		t.Errorf("WAF 件本程不得重试: opened=%d", opened)
	}
}

// TestNMPAHarvestPollutedPageNotFalsePositive 正文含 403/404 数字串的真实详情页
// （注册证号「国药准字HJ20140362」等）→ 探测按主内容容器优先判 clean，照常留证，
// 不记失败也不触发熔断。实盘教训：ggtg 7 件纯数字误报曾把整批误停成「站点封锁」
// （2026-12-06 浏览器实访坐实页面均正常）。
func TestNMPAHarvestPollutedPageNotFalsePositive(t *testing.T) {
	dir := t.TempDir()
	u1 := "https://www.nmpa.gov.cn/x/20261130145254111.html"
	u2 := "https://www.nmpa.gov.cn/x/20261130145254112.html"
	u3 := "https://www.nmpa.gov.cn/x/20261130145254113.html"
	u4 := "https://www.nmpa.gov.cn/x/20261130145254114.html"
	nmpaWriteList(t, dir, "ggtg", []NMPAEntry{{URL: u1}, {URL: u2}, {URL: u3}, {URL: u4}})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u1: {html: "<html>ok</html>"},
		u2: {waf: true, hasMain: true, html: "<html>国药准字HJ20140362</html>"},
		u3: {dead: true, hasMain: true, html: "<html>第404页</html>"},
		u4: {html: "<html>ok</html>"},
	}}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "ggtg", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Partial || rep.Fetched != 4 || len(rep.Failed) != 0 {
		t.Fatalf("污染数字串的真实详情页应全部照采: %+v", rep)
	}
	for _, slug := range []string{"20261130145254112", "20261130145254113"} {
		if _, err := os.Stat(filepath.Join(dir, "incoming", "nmpa", "ggtg", slug+".html.gz")); err != nil {
			t.Errorf("污染件 %s 应照常留证: %v", slug, err)
		}
	}
}

// TestNMPAHarvestWAFBreaker 连续命中熔断阈（5 件）→ 按站点级封锁整批停：
// 后续篇目不再访问；已成功采到的留证保留，Partial 如实标注。
func TestNMPAHarvestWAFBreaker(t *testing.T) {
	dir := t.TempDir()
	var es []NMPAEntry
	pages := map[string]*nmpaFakePage{}
	for i := 1; i <= 7; i++ {
		u := fmt.Sprintf("https://www.nmpa.gov.cn/x/2026113014525420%d.html", i)
		es = append(es, NMPAEntry{URL: u})
		pages[u] = &nmpaFakePage{waf: true, html: "<html>403 禁止访问</html>"}
	}
	nmpaWriteList(t, dir, "ggtg", es)
	f := &nmpaFakeBrowser{strictOpen: true, pages: pages}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "ggtg", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Partial || rep.Fetched != 0 || len(rep.Failed) != nmpaWAFBreaker {
		t.Fatalf("连续 WAF 应熔断停批: %+v", rep)
	}
	for _, u := range f.opened {
		if strings.HasSuffix(u, "206.html") || strings.HasSuffix(u, "207.html") {
			t.Errorf("熔断后不得继续访问: %s", u)
		}
	}
}

// TestNMPAHarvestDeadNoBreaker 历史归档段整批 404 删页 → 逐件记失败转人工，
// 不得误判为站点级封锁熔断：后续存活的篇目必须照常采到。
func TestNMPAHarvestDeadNoBreaker(t *testing.T) {
	dir := t.TempDir()
	var es []NMPAEntry
	pages := map[string]*nmpaFakePage{}
	for i := 1; i <= 6; i++ {
		u := fmt.Sprintf("https://www.nmpa.gov.cn/x/2011010100000120%d.html", i)
		es = append(es, NMPAEntry{URL: u})
		pages[u] = &nmpaFakePage{dead: true, html: "<html>404 页面不存在</html>"}
	}
	uAlive := "https://www.nmpa.gov.cn/x/20261130145254301.html"
	es = append(es, NMPAEntry{URL: uAlive})
	pages[uAlive] = &nmpaFakePage{html: "<html>还活着</html>"}
	nmpaWriteList(t, dir, "ggtg", es)
	f := &nmpaFakeBrowser{strictOpen: true, pages: pages}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "ggtg", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 1 || len(rep.Failed) != 6 || !rep.Partial {
		t.Fatalf("删页不得触发熔断: %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "nmpa", "ggtg", "20261130145254301.html.gz")); err != nil {
		t.Errorf("删页堆后续存活篇必须采到: %v", err)
	}
	for _, fl := range rep.Failed {
		if !strings.Contains(fl.Reason, "404") {
			t.Errorf("删页失败原因应如实标 404: %s", fl.Reason)
		}
	}
}

// TestNMPAHarvestHostMismatch 详情页跳转出允许主机 → 记录失败、不留证、不采集。
func TestNMPAHarvestHostMismatch(t *testing.T) {
	dir := t.TempDir()
	u1 := "https://www.nmpa.gov.cn/x/20261130145254221.html"
	nmpaWriteList(t, dir, "zhqyj", []NMPAEntry{{URL: u1}})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u1: {href: "https://evil.example/login", html: "<html>不得采集</html>"},
	}}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "zhqyj", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 0 || len(rep.Failed) != 1 || !rep.Partial {
		t.Fatalf("主机核验: %+v", rep)
	}
	if !strings.Contains(rep.Failed[0].Reason, "主机核验") {
		t.Errorf("原因: %s", rep.Failed[0].Reason)
	}
	entries := readNMPAList(t, DefaultNMPAListOutPath(dir, "zhqyj"))
	if len(entries) != 1 {
		t.Errorf("清单不得被采集层改写: %d", len(entries))
	}
}

// TestNMPAHarvestChunked 大于块幅的合成页分块（≥2 块）拼回后字节相等。
func TestNMPAHarvestChunked(t *testing.T) {
	dir := t.TempDir()
	u := "https://www.nmpa.gov.cn/x/20261130145254331.html"
	nmpaWriteList(t, dir, "zhcjd", []NMPAEntry{{URL: u}})
	html := strings.Repeat("abcdefghij", nmpaChunkSize/10+12) + "<!--tail-->"
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{u: {html: html}}}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "zhcjd", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 1 {
		t.Fatalf("%+v", rep)
	}
	if f.chunkCalls < 2 {
		t.Errorf("大页必须分多块抽取: calls=%d", f.chunkCalls)
	}
	if got := nmpaGunzip(t, filepath.Join(dir, "incoming", "nmpa", "zhcjd", "20261130145254331.html.gz")); string(got) != html {
		t.Errorf("分块拼回字节必须相等: got %d bytes", len(got))
	}
}

// TestNMPAHarvestChunkAdaptive 脚本工具内联截断（老构建无 maxChars）：解析失败
// 必须同偏移半块重试直到能解析，拼回字节仍须相等；不得因首块失败中断整批。
func TestNMPAHarvestChunkAdaptive(t *testing.T) {
	dir := t.TempDir()
	u := "https://www.nmpa.gov.cn/x/20261130145254661.html"
	nmpaWriteList(t, dir, "zhqyj", []NMPAEntry{{URL: u}})
	html := strings.Repeat("x", 20000) + "<!--tail-->"
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u: {html: html, inlineCap: 15000},
	}}
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "zhqyj", NMPAHarvestOptions{Interval: 2 * time.Second}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 1 {
		t.Fatalf("%+v", rep)
	}
	if got := nmpaGunzip(t, filepath.Join(dir, "incoming", "nmpa", "zhqyj", "20261130145254661.html.gz")); string(got) != html {
		t.Errorf("自适应回退后拼回字节必须相等: got %d bytes, want %d", len(got), len(html))
	}
	// 首块（32768）与半块（16384）均超限 → 至少 2 次失败重试 + 后续小块。
	if f.chunkCalls < 4 {
		t.Errorf("应发生同偏移半块重试: calls=%d", f.chunkCalls)
	}
}

// TestNMPAHarvestDelayFloor 虚拟时钟：篇间隔低于下限一律抬到 ≥2s。
func TestNMPAHarvestDelayFloor(t *testing.T) {
	clock := time.Now()
	pauseCh := make(chan time.Duration, 64)
	dir := t.TempDir()
	u1 := "https://www.nmpa.gov.cn/x/20261130145254441.html"
	u2 := "https://www.nmpa.gov.cn/x/20261130145254442.html"
	nmpaWriteList(t, dir, "gzwjzh", []NMPAEntry{{URL: u1}, {URL: u2}})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u1: {html: "<html>1</html>"}, u2: {html: "<html>2</html>"},
	}}
	rep, err := runNMPAHarvest(context.Background(), f, dir, "gzwjzh",
		NMPAHarvestOptions{Interval: time.Millisecond}, nil, &clock, pauseCh, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 2 {
		t.Fatalf("%+v", rep)
	}
	var got []time.Duration
drain:
	for {
		select {
		case d := <-pauseCh:
			got = append(got, d)
		default:
			break drain
		}
	}
	if len(got) != 1 { // 2 篇 = 1 次篇间隔
		t.Fatalf("篇间隔次数=%d", len(got))
	}
	for _, d := range got {
		if d < nmpaMinDelay {
			t.Errorf("篇间隔低于 2s 下限: %v", d)
		}
	}
}

// TestNMPAHarvestLimitAndMissingList Limit 截断本会话篇数；清单缺失报错给指引。
func TestNMPAHarvestLimitAndMissingList(t *testing.T) {
	dir := t.TempDir()
	u1 := "https://www.nmpa.gov.cn/x/20261130145254551.html"
	u2 := "https://www.nmpa.gov.cn/x/20261130145254552.html"
	nmpaWriteList(t, dir, "gzwjhzhp", []NMPAEntry{{URL: u1}, {URL: u2}})
	f := &nmpaFakeBrowser{strictOpen: true, pages: map[string]*nmpaFakePage{
		u1: {html: "<html>1</html>"}, u2: {html: "<html>2</html>"},
	}}
	var done, tot int
	rep, err := RunNMPAHarvest(context.Background(), f, dir, "gzwjhzhp",
		NMPAHarvestOptions{Limit: 1, Interval: 2 * time.Second}, func(d, tt int) { done, tot = d, tt })
	if err != nil {
		t.Fatal(err)
	}
	if rep.Fetched != 1 || done != 1 || tot != 1 { // 进度分母 = 本会话计划篇数（Limit 后）
		t.Errorf("limit 截断: %+v done=%d total=%d", rep, done, tot)
	}
	if _, err := RunNMPAHarvest(context.Background(), f, t.TempDir(), "ggtg", NMPAHarvestOptions{}, nil); err == nil ||
		!strings.Contains(err.Error(), "列表任务") {
		t.Errorf("清单缺失应报错给指引: %v", err)
	}
}

// fakeNeoServer 假 BrowserOS MCP 端点：tools/list 返回给定工具面，tools/call 记录工具名。
func fakeNeoServer(t *testing.T, tools []string, callNames *[]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req mcpEnvelope
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "initialize":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2025-03-26"}}`, req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			names := make([]string, 0, len(tools))
			for _, name := range tools {
				names = append(names, fmt.Sprintf(`{"name":%q}`, name))
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[%s]}}`, req.ID, strings.Join(names, ","))
		case "tools/call":
			params, _ := req.Params.(map[string]any)
			name, _ := params["name"].(string)
			*callNames = append(*callNames, name)
			text := "opened page 7"
			if name == "evaluate" || name == "evaluate_in_page" {
				text = "https://www.nmpa.gov.cn/x.html"
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"content":[{"type":"text","text":%q}]}}`, req.ID, text)
		}
	}))
}

// TestBrowserOSScriptToolRename 新构建改名 evaluate_in_page：握手接受、Evaluate 用实际名调用。
func TestBrowserOSScriptToolRename(t *testing.T) {
	var calls []string
	srv := fakeNeoServer(t, []string{"tabs", "read", "grep", "evaluate_in_page"}, &calls)
	defer srv.Close()
	b := NewBrowserOS(srv.URL)
	page, err := b.Open(context.Background(), "https://www.nmpa.gov.cn/x.html")
	if err != nil {
		t.Fatal(err)
	}
	got, err := b.Evaluate(context.Background(), page, "return location.href;")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://www.nmpa.gov.cn/x.html" {
		t.Errorf("Evaluate 回传: %q", got)
	}
	if len(calls) < 2 || calls[len(calls)-1] != "evaluate_in_page" {
		t.Errorf("脚本应按实际工具名调用: %v", calls)
	}
}

// TestBrowserOSScriptToolBothMissing 两形态皆缺 → missing 提示仍用 evaluate 字样。
func TestBrowserOSScriptToolBothMissing(t *testing.T) {
	var calls []string
	srv := fakeNeoServer(t, []string{"tabs", "read", "grep"}, &calls)
	defer srv.Close()
	if _, err := NewBrowserOS(srv.URL).Open(context.Background(), "https://x"); err == nil ||
		!strings.Contains(err.Error(), "evaluate") {
		t.Errorf("缺脚本工具必须报 missing evaluate: %v", err)
	}
}
