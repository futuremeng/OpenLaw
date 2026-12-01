package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// twmoj.go 「全国法规数据库」（law.moj.gov.tw）清单与详情页留证通道骨架
//（docs/sources-tw.md §4、docs/design-multi-jurisdiction.md §2）。
// robots.txt 为 `Disallow: /` + 显式 Allow 清单入口 `/SearchEngineSitemap.aspx` 与
// 详情页 `/LawClass/LawAll.aspx`——清单发现与详情抓取均在来源站明确允许范围内；
// 检索页与沿革页不在 Allow 内，不得程序化访问（沿革按 xzfgm 先例人工浏览导出）。
// 纪律与 govcn/usgovinfo 同源：robots 强制（同一引擎，fail-closed）、≥2s 礼貌限速、
// 主机锁死单站（重定向逐跳复查，不随 .gov.tw 域族扩展——新域名族需独立主机策略常量，
// 防伪装后缀）、原始响应落 incoming/ 留证、每次访问写 import_log、中断 partial 如实。
// 全文解析入库不在本通道（条目与法域层级虽已备 schema v15，解析器与人工闸口另行实施，
// 调用方得到如实拒绝，不产出假成功）。
// 出口依赖如实：本通道可用性绑定用户显式配置的代理出口（sources-tw.md §7.2），
// 程序侧不探测网络、不自动联网——默认离线纪律不变。

// TWMojBase 来源站基址（站名自署「全國法規資料庫」，sources-tw.md §2/§3）。
const TWMojBase = "https://law.moj.gov.tw"

// TWMojHost 主机锁：仅此一站。跨主机（哪怕同为 .gov.tw）一律拒绝，防伪装后缀。
const TWMojHost = "law.moj.gov.tw"

// twMinIntervalFloor 本通道礼貌限速下限（不可绕过，同 govcn ≥2s / us ≥2s 纪律）。
const twMinIntervalFloor = 2 * time.Second

// twMaxBytes 单次响应大小上限（清单为 XML、详情页为 HTML，16 MiB 从严）。
const twMaxBytes = 16 << 20

// twSitemapPath robots.txt 显式 Allow 的清单入口；twDetailPath 详情页（同在 Allow 内）。
const (
	twSitemapPath = "/SearchEngineSitemap.aspx"
	twDetailPath  = "/LawClass/LawAll.aspx"
)

// twPcodePattern pcode 形态：1 字母 + 7 数字，跨条目稳定唯一（sources-tw.md §7.2-2）。
var twPcodePattern = regexp.MustCompile(`^[A-Za-z]\d{7}$`)

// twPcodeQuery 从 URL/清单行中提取 pcode。
var twPcodeQuery = regexp.MustCompile(`[?&]pcode=([A-Za-z]\d{7})`)

// TWMoj 全国法规数据库清单/详情客户端（骨架：留证，不入库）。
type TWMoj struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration // 请求间礼貌限速；低于 2s 一律按 2s
	Base        string        // 空 = TWMojBase（仅测试注入 httptest）
	robots      *RobotsCache
	lastFetch   time.Time
}

func (t *TWMoj) base() string {
	if t.Base != "" {
		return strings.TrimRight(t.Base, "/")
	}
	return TWMojBase
}

// host 主机锁取值：Base 注入时锁注入地址，否则锁 TWMojHost。
func (t *TWMoj) host() string {
	if t.Base != "" {
		if u, err := url.Parse(t.Base); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	return TWMojHost
}

func (t *TWMoj) interval() time.Duration {
	if t.MinInterval < twMinIntervalFloor {
		return twMinIntervalFloor
	}
	return t.MinInterval
}

// TWNormPcode 从裸 pcode、详情页 URL 或 sitemap 行中提取规范 pcode（大写）；不合格返回空。
func TWNormPcode(s string) string {
	s = strings.TrimSpace(s)
	if twPcodePattern.MatchString(s) {
		return strings.ToUpper(s)
	}
	if m := twPcodeQuery.FindStringSubmatch(s); m != nil {
		return strings.ToUpper(m[1])
	}
	return ""
}

func twDocID(pcode string) string {
	return "tw_" + strings.ToLower(pcode)
}

// TWSitemapEntry 清单条目（pcode + 详情页地址）。
type TWSitemapEntry struct {
	Pcode string `json:"pcode"`
	URL   string `json:"url"`
}

// TWSitemap 一次清单拉取的结果（如实：loc 总数与 pcode 命中数分开给出）。
type TWSitemap struct {
	URL       string           `json:"url"`
	Locs      int              `json:"locs"`
	Entries   []TWSitemapEntry `json:"entries"`
	RawPath   string           `json:"raw_path"` // incoming/ 下留证文件（相对数据目录）
	SHA256    string           `json:"sha256"`
	FetchedAt string           `json:"fetched_at"`
}

// FetchSitemap 拉取清单：限速 → robots 前置（fail-closed）→ GET（UA 如实 + 大小上限）
// → 原始留证 incoming/tw_sitemap.xml → 解析 loc/pcode → import_log 留痕。
// pcode 命中为零 = 格式变更嫌疑，如实失败，绝不产出「看起来成功」的空清单。
func (t *TWMoj) FetchSitemap(ctx context.Context) (*TWSitemap, error) {
	endpoint := t.base() + twSitemapPath
	pol := t.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 30 * time.Second
	}
	if t.robots == nil {
		t.robots = NewRobotsCache(pol)
	}
	if err := t.wait(ctx); err != nil {
		return nil, err
	}
	if ok, why := t.robots.Allowed(ctx, endpoint); !ok {
		t.logFetch(endpoint, "", "failed", "robots 策略拒绝: "+why, 0, "", 0, "application/xml")
		return nil, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	body, status, ct, err := t.get(ctx, pol, endpoint, twMaxBytes)
	sum := sha256.Sum256(body)
	if err != nil {
		t.logFetch(endpoint, "", "failed", err.Error(), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(t.DataDir, "incoming"), 0o755); err != nil {
		return nil, err
	}
	rawName := "tw_sitemap.xml"
	if err := os.WriteFile(filepath.Join(t.DataDir, "incoming", rawName), body, 0o644); err != nil {
		t.logFetch(endpoint, "", "failed", "留证写入失败: "+err.Error(), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, fmt.Errorf("留证写入失败: %w", err)
	}
	locs := locPattern.FindAllStringSubmatch(string(body), -1)
	entries := []TWSitemapEntry{}
	for _, m := range locs {
		if p := TWNormPcode(m[1]); p != "" {
			entries = append(entries, TWSitemapEntry{Pcode: p, URL: m[1]})
		}
	}
	if len(entries) == 0 {
		// loc 为零或 pcode 形态变更：一律如实失败（sources-tw.md §7.2-2 的稳定形态被破坏）。
		t.logFetch(endpoint, "", "failed",
			fmt.Sprintf("清单 pcode 命中为零（loc %d 项，格式可能已变更）", len(locs)),
			status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, fmt.Errorf("清单 pcode 命中为零（loc %d 项）——pcode 形态或清单格式可能已变更，见 docs/sources-tw.md §7.2-2", len(locs))
	}
	now := time.Now().UTC().Format(time.RFC3339)
	t.logFetch(endpoint, "", "success",
		fmt.Sprintf("清单 %d 项（pcode 命中 %d 项）", len(locs), len(entries)),
		status, hex.EncodeToString(sum[:]), len(body), ct)
	return &TWSitemap{URL: endpoint, Locs: len(locs), Entries: entries,
		RawPath: filepath.Join("incoming", rawName), SHA256: hex.EncodeToString(sum[:]), FetchedAt: now}, nil
}

// TWPcodesFromSitemap 从留证清单正文提取 pcode（保序去重）；供 CLI 复用留证跑批量。
func TWPcodesFromSitemap(body []byte) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
		p := TWNormPcode(m[1])
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// TWDetail 一次详情页留证的结果。
type TWDetail struct {
	Pcode     string `json:"pcode"`
	DocID     string `json:"doc_id"` // 转正案 tw_<pcode 小写>（sources-tw.md §7.2-2）
	URL       string `json:"url"`
	RawPath   string `json:"raw_path"` // incoming/tw/ 下留证文件（相对数据目录）
	SHA256    string `json:"sha256"`
	Size      int    `json:"size"`
	FromCache bool   `json:"from_cache"` // 留证已存在即复用，不再请求（-fromCache 续跑）
	FetchedAt string `json:"fetched_at"`
}

// FetchDetail 抓一个 pcode 的详情页留证 incoming/tw/<doc_id>.html。
// pcode 格式校验先于任何联网；留证已存在直接复用（fromCache，不产生请求与日志）；
// 请求路径：限速 → robots（fail-closed）→ 主机锁重定向逐跳复查 → HTML content-type
// 校验（防门户/错误页冒充）→ tmp+rename 原子落盘 → import_log。任何失败都留 failed 痕。
func (t *TWMoj) FetchDetail(ctx context.Context, pcode string) (*TWDetail, error) {
	p := TWNormPcode(pcode)
	if p == "" {
		return nil, fmt.Errorf("pcode 形态不符（要求 1 字母 + 7 数字，如 A1234567）: %q", pcode)
	}
	docID := twDocID(p)
	rawRel := filepath.Join("incoming", "tw", docID+".html")
	dst := filepath.Join(t.DataDir, rawRel)
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
		raw, err := os.ReadFile(dst)
		if err != nil {
			return nil, fmt.Errorf("留证复读失败: %w", err)
		}
		sum := sha256.Sum256(raw)
		return &TWDetail{Pcode: p, DocID: docID, URL: t.base() + twDetailPath + "?pcode=" + p,
			RawPath: rawRel, SHA256: hex.EncodeToString(sum[:]), Size: len(raw),
			FromCache: true, FetchedAt: time.Now().UTC().Format(time.RFC3339)}, nil
	}
	endpoint := t.base() + twDetailPath + "?pcode=" + p
	pol := t.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 30 * time.Second
	}
	if t.robots == nil {
		t.robots = NewRobotsCache(pol)
	}
	if err := t.wait(ctx); err != nil {
		return nil, err
	}
	if ok, why := t.robots.Allowed(ctx, endpoint); !ok {
		t.logFetch(endpoint, docID, "failed", "robots 策略拒绝: "+why, 0, "", 0, "text/html")
		return nil, fmt.Errorf("robots 策略拒绝抓取: %s", why)
	}
	body, status, ct, err := t.get(ctx, pol, endpoint, twMaxBytes)
	sum := sha256.Sum256(body)
	if err != nil {
		t.logFetch(endpoint, docID, "failed", err.Error(), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, err
	}
	if !strings.Contains(strings.ToLower(ct), "text/html") {
		// 门户/错误页冒充拦截：非 HTML 一律失败（同 govcn 详情页口径）。
		t.logFetch(endpoint, docID, "failed", fmt.Sprintf("Content-Type 非 HTML（%q）", ct), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, fmt.Errorf("详情页 Content-Type 非 HTML，可能是门户/错误页")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, err
	}
	tmp := dst + ".part"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		t.logFetch(endpoint, docID, "failed", "留证写入失败: "+err.Error(), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		t.logFetch(endpoint, docID, "failed", "留证落盘失败: "+err.Error(), status, hex.EncodeToString(sum[:]), len(body), ct)
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	t.logFetch(endpoint, docID, "success", fmt.Sprintf("详情留证 %d 字节", len(body)),
		status, hex.EncodeToString(sum[:]), len(body), ct)
	return &TWDetail{Pcode: p, DocID: docID, URL: endpoint, RawPath: rawRel,
		SHA256: hex.EncodeToString(sum[:]), Size: len(body), FetchedAt: now}, nil
}

// TWFailure 批量中的单条失败（如实逐条列出，不静默丢弃）。
type TWFailure struct {
	Pcode  string `json:"pcode"`
	Reason string `json:"reason"`
}

// TWBatchReport 批量留证汇总。Partial = 存在失败条目；Cancelled = ctx 取消后未跑的条目数。
type TWBatchReport struct {
	Total     int         `json:"total"`
	Fetched   int         `json:"fetched"`
	FromCache int         `json:"from_cache"`
	Cancelled int         `json:"cancelled"`
	Failed    []TWFailure `json:"failed"`
	Partial   bool        `json:"partial"`
}

// FetchDetails 按 pcode 清单批量留证。单条失败不停摆——如实累计；ctx 取消时保留
// 已完成部分并携带 ctx.Err()（中断如实保留与 partial 报告纪律，同 govcn 批量）。
func (t *TWMoj) FetchDetails(ctx context.Context, pcodes []string) (*TWBatchReport, error) {
	res := &TWBatchReport{Failed: []TWFailure{}}
	for i, p := range pcodes {
		if ctx.Err() != nil {
			res.Cancelled = len(pcodes) - i
			res.Total = i
			res.Partial = res.Cancelled > 0 || len(res.Failed) > 0
			return res, ctx.Err()
		}
		res.Total++
		d, err := t.FetchDetail(ctx, p)
		if err != nil {
			res.Failed = append(res.Failed, TWFailure{Pcode: p, Reason: err.Error()})
			continue
		}
		if d.FromCache {
			res.FromCache++
		} else {
			res.Fetched++
		}
	}
	res.Partial = len(res.Failed) > 0 || res.Cancelled > 0
	return res, nil
}

// wait 礼貌限速等待（context 取消贯穿等待点）。
func (t *TWMoj) wait(ctx context.Context) error {
	if d := t.interval() - time.Since(t.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d):
		}
	}
	t.lastFetch = time.Now()
	return nil
}

// get 单一 GET 实现：UA 如实、主机锁重定向逐跳复查、大小上限与 200 校验。
// 返回已读正文、HTTP 状态与 Content-Type（错误也尽量带正文供留痕核对）。
func (t *TWMoj) get(ctx context.Context, pol FetchPolicy, endpoint string, maxBytes int64) ([]byte, int, string, error) {
	if maxBytes <= 0 {
		maxBytes = twMaxBytes
	}
	client := &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol), CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return fmt.Errorf("重定向次数过多")
		}
		if h := req.URL.Hostname(); h != t.host() {
			return fmt.Errorf("重定向离开允许主机（%s），拒绝: %s", t.host(), req.URL.Host)
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, "", err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return body, resp.StatusCode, ct, fmt.Errorf("读取失败: %w", err)
	}
	if int64(len(body)) > maxBytes {
		return body, resp.StatusCode, ct, fmt.Errorf("响应超过 %d 字节上限", maxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		return body, resp.StatusCode, ct, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, resp.StatusCode, ct, nil
}

// logFetch 每次访问进 import_log（与 govcn/cellar 同一留痕口径）。
// document 尚未入库，doc_id 置 NULL，标识保留在 reason 中。
func (t *TWMoj) logFetch(endpoint, docID, result, reason string, status int, sha string, size int, contentType string) {
	if t.DB == nil {
		return
	}
	prefix := "[tw-moj]"
	if docID != "" {
		prefix = fmt.Sprintf("[tw-moj doc_id=%s]", docID)
	}
	_, _ = t.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,NULL,?,?,?,?,?,?,?)`,
		endpoint, size, nullable(sha), status, nullable(contentType), result,
		prefix+" "+reason, time.Now().UTC().Format(time.RFC3339))
}
