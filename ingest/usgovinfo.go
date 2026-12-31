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
	"sort"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// usgovinfo.go 美国官方通道骨架（docs/sources-us.md、docs/design-multi-jurisdiction.md §6）。
// 本阶段只做「批量清单拉取与留证」：govinfo 批量数据 sitemap 索引（其路径由
// govinfo robots.txt 的 Sitemap 行显式公布，属官方开放的自动化入口）。
// 纪律与 govcn/cellar 同源：robots 强制（同一引擎，fail-closed）、≥2s 礼貌限速、
// 原始响应落 incoming/ 留证、每次访问写 import_log、中断如实失败。
// 全文解析入库不在本通道：那是写路径高风险变更（USLM/USC 结构化、规章切分、
// 生效废止关系），按阶段另行实施并带真实链路测试。

// USGovinfoBulkSitemapBase govinfo 批量数据 sitemap 索引基址（2026-10-31 实网核实）。
const USGovinfoBulkSitemapBase = "https://www.govinfo.gov/sitemap/bulkdata"

// usMinIntervalFloor 美国通道礼貌限速下限（不可绕过，同 govcn ≥2s 纪律）。
const usMinIntervalFloor = 2 * time.Second

// usBulkMaxBytes 清单响应大小上限（sitemap 索引为小文件，从严）。
const usBulkMaxBytes = 8 << 20

// usPackageMaxBytes 现行 XML/年度包大小上限。ECFR 每 title 一个现行全量 XML，
// 体量在数 MB 至数十 MB 量级；FR 年度 zip 实核 100–156MB 级且逐年增长，
// 2026-12-28 整合轮从 256MB 上调至 512MB（docs/sources-us.md 坑账：
// FR-2020.zip 实测 156,150,894 字节）。
const usPackageMaxBytes = 512 << 20

// USBulkCollections govinfo 批量仓库收录且属本通道职责的集合名（页面 +
// bulkdata sitemap 双实查，订正 2026-11-30，docs/sources-us.md §1）。
// 订正两处：Statute Compilations 的官方集合名是 COMPS（早期骨架误记为 SCD）；
// SCD 实为 Supreme Court Decisions 1937–1975（裁判文书，按 AGENTS 纪律归
// LocalCases，本通道不收）。USCODE 无批量包，联邦法律现行文本走 COMPS（beta）。
var USBulkCollections = map[string]bool{
	"BILLSTATUS": true, "BILLSUM": true, "BILLS": true, "CBD": true,
	"CFR": true, "COMPS": true, "ECFR": true, "FR": true, "GOVMAN": true,
	"HMAN": true, "PAI": true, "PPP": true, "PLAW": true, "STATUTE": true,
}

// USGovinfo govinfo 批量清单客户端（骨架）。
type USGovinfo struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration // 请求间礼貌限速；低于 2s 一律按 2s
	SitemapBase string        // 空 = USGovinfoBulkSitemapBase（仅测试注入 httptest）
	robots      *RobotsCache
	lastFetch   time.Time
}

func (u *USGovinfo) base() string {
	if u.SitemapBase != "" {
		return strings.TrimRight(u.SitemapBase, "/")
	}
	return USGovinfoBulkSitemapBase
}

func (u *USGovinfo) interval() time.Duration {
	if u.MinInterval < usMinIntervalFloor {
		return usMinIntervalFloor
	}
	return u.MinInterval
}

// USSitemapIndex 一次批量清单拉取的结果（如实：条目数 + 留证路径）。
type USSitemapIndex struct {
	Collection string   `json:"collection"`
	URL        string   `json:"url"`
	Locs       []string `json:"locs"`
	RawPath    string   `json:"raw_path"` // incoming/ 下留证文件（相对数据目录）
	SHA256     string   `json:"sha256"`
	FetchedAt  string   `json:"fetched_at"`
}

// BulkSitemapURL 集合 → 批量清单地址；名单外集合直接拒绝（防拼错路径乱枪打鸟）。
func (u *USGovinfo) BulkSitemapURL(collection string) (string, error) {
	col := strings.ToUpper(strings.TrimSpace(collection))
	if !USBulkCollections[col] {
		names := make([]string, 0, len(USBulkCollections))
		for k := range USBulkCollections {
			names = append(names, k)
		}
		sort.Strings(names)
		return "", fmt.Errorf("未知集合 %q——govinfo 批量仓库收录集合见 docs/sources-us.md（%s）",
			collection, strings.Join(names, "/"))
	}
	return fmt.Sprintf("%s/%s/sitemapindex.xml", u.base(), col), nil
}

var locPattern = regexp.MustCompile(`<loc>\s*([^<\s]+)\s*</loc>`)

// FetchSitemapIndex 拉取一个集合的批量清单：robots 前置（fail-closed）→ 限速 →
// GET（UA 如实标识 + 大小上限）→ 原始留证 incoming/us_<COL>_sitemapindex.xml →
// 解析 <loc> 清单 → import_log 留痕。任何一步失败都如实报错并留 failed 记录，
// 绝不产出「看起来成功」的空清单。
func (u *USGovinfo) FetchSitemapIndex(ctx context.Context, collection string) (*USSitemapIndex, error) {
	endpoint, err := u.BulkSitemapURL(collection)
	if err != nil {
		return nil, err
	}
	pol := u.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 30 * time.Second
	}
	if u.robots == nil {
		u.robots = NewRobotsCache(pol)
	}
	// 礼貌限速：两次请求之间不小于 MinInterval（context 取消贯穿等待点）。
	if d := u.interval() - time.Since(u.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(d):
		}
	}
	u.lastFetch = time.Now()
	col := strings.ToUpper(strings.TrimSpace(collection))
	if ok, why := u.robots.Allowed(ctx, endpoint); !ok {
		u.logFetch(endpoint, "failed", "robots 策略拒绝: "+why, 0, "", 0)
		return nil, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	client := &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol)}
	resp, err := client.Do(req)
	if err != nil {
		u.logFetch(endpoint, "failed", fmt.Sprintf("请求失败: %v", err), 0, "", 0)
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, usBulkMaxBytes+1))
	if err != nil {
		u.logFetch(endpoint, "failed", fmt.Sprintf("读取失败: %v", err), resp.StatusCode, "", 0)
		return nil, fmt.Errorf("读取失败: %w", err)
	}
	if int64(len(body)) > usBulkMaxBytes {
		u.logFetch(endpoint, "failed", "响应超过大小上限", resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("清单响应超过 %d 字节上限", usBulkMaxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		u.logFetch(endpoint, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	sum := sha256.Sum256(body)
	rawName := "us_" + col + "_sitemapindex.xml"
	if err := os.MkdirAll(filepath.Join(u.DataDir, "incoming"), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(u.DataDir, "incoming", rawName), body, 0o644); err != nil {
		u.logFetch(endpoint, "failed", "留证写入失败: "+err.Error(), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("留证写入失败: %w", err)
	}
	locs := []string{}
	for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
		locs = append(locs, m[1])
	}
	if len(locs) == 0 {
		// 200 但一条清单都没有：要么格式变了要么拿错文件——如实失败，不留假成功。
		u.logFetch(endpoint, "failed", "清单为空（格式可能已变更）", resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("清单为空（govinfo 批量清单格式可能已变更，见 docs/sources-us.md）")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	u.logFetch(endpoint, "success", fmt.Sprintf("清单 %d 项", len(locs)), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
	return &USSitemapIndex{Collection: col, URL: endpoint, Locs: locs,
		RawPath: filepath.Join("incoming", rawName), SHA256: hex.EncodeToString(sum[:]), FetchedAt: now}, nil
}

// usBulkCol 从 govinfo 批量数据 URL 提取集合名（bulkdata 后一段）。
// 兼作入口护栏：留证命名照来源路径层级，清单被篡改指向批量路径之外的 URL 直接拒绝。
func usBulkCol(endpoint string) (string, error) {
	uu, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("清单条目地址无法解析: %w", err)
	}
	parts := strings.Split(uu.Path, "/")
	for i, p := range parts {
		if strings.EqualFold(p, "bulkdata") && i+1 < len(parts) && parts[i+1] != "" {
			return strings.ToUpper(parts[i+1]), nil
		}
	}
	return "", fmt.Errorf("地址不在 govinfo 批量数据路径下，拒绝: %s", endpoint)
}

// prepareGet 请求前护栏：限速 → robots 前置（fail-closed）→ 组装请求（UA 如实）。
// 失败一律已留 failed 痕并返回错误。
func (u *USGovinfo) prepareGet(ctx context.Context, endpoint string) (*http.Client, *http.Request, error) {
	pol := u.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 30 * time.Second
	}
	if u.robots == nil {
		u.robots = NewRobotsCache(pol)
	}
	// 礼貌限速：两次请求之间不小于 MinInterval（context 取消贯穿等待点）。
	if d := u.interval() - time.Since(u.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(d):
		}
	}
	u.lastFetch = time.Now()
	if ok, why := u.robots.Allowed(ctx, endpoint); !ok {
		u.logFetch(endpoint, "failed", "robots 策略拒绝: "+why, 0, "", 0)
		return nil, nil, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, nil, err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	return &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol)}, req, nil
}

// getGuarded 带护栏的一次 GET（小文件：清单类）：prepareGet → GET → 大小上限 →
// 200 才收。任何一步失败都留 failed 痕并返回错误，与 FetchSitemapIndex 同纪律。
func (u *USGovinfo) getGuarded(ctx context.Context, endpoint string, maxBytes int64) ([]byte, int, error) {
	client, req, err := u.prepareGet(ctx, endpoint)
	resp, err := client.Do(req)
	if err != nil {
		u.logFetch(endpoint, "failed", fmt.Sprintf("请求失败: %v", err), 0, "", 0)
		return nil, 0, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		u.logFetch(endpoint, "failed", fmt.Sprintf("读取失败: %v", err), resp.StatusCode, "", 0)
		return nil, resp.StatusCode, fmt.Errorf("读取失败: %w", err)
	}
	if int64(len(body)) > maxBytes {
		u.logFetch(endpoint, "failed", "响应超过大小上限", resp.StatusCode, "", len(body))
		return nil, resp.StatusCode, fmt.Errorf("响应超过 %d 字节上限", maxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		u.logFetch(endpoint, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode, "", len(body))
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, resp.StatusCode, nil
}

// USTitleSitemap title 级清单一次拉取的结果（留证复用与实拉同构，FromCache 如实区分）。
type USTitleSitemap struct {
	URL       string   `json:"url"`
	Locs      []string `json:"locs"`
	RawPath   string   `json:"raw_path"`
	SHA256    string   `json:"sha256"`
	FetchedAt string   `json:"fetched_at"`
	FromCache bool     `json:"from_cache"`
}

// FetchTitleSitemap 拉取一条 title 级 sitemap（集合清单的 <loc>）：留证存在即复用
// （不请求、不写日志，同 JP 枚举复用纪律）；否则 getGuarded → 落
// incoming/us_<COL>_<title>_sitemap.xml → 解析 <loc>。0 loc 一律 fail-closed。
func (u *USGovinfo) FetchTitleSitemap(ctx context.Context, sitemapURL string) (*USTitleSitemap, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	col, err := usBulkCol(sitemapURL)
	if err != nil {
		return nil, err
	}
	uu, _ := url.Parse(sitemapURL)
	parts := strings.Split(strings.Trim(uu.Path, "/"), "/")
	// 留证名照来源路径：…/bulkdata/<COL>/<title>/sitemap.xml → us_<COL>_<title>_sitemap.xml。
	name := strings.ReplaceAll(strings.TrimSuffix(filepath.Base(uu.Path), ".xml"), "/", "_")
	for i, p := range parts {
		if strings.EqualFold(p, "bulkdata") && i+2 < len(parts) {
			name = parts[i+2]
			break
		}
	}
	rawName := fmt.Sprintf("us_%s_%s_sitemap.xml", col, name)
	rawPath := filepath.Join(u.DataDir, "incoming", rawName)
	if body, err := os.ReadFile(rawPath); err == nil {
		locs := []string{}
		for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
			locs = append(locs, m[1])
		}
		if len(locs) == 0 {
			return nil, fmt.Errorf("留证清单为空（%s），请删除后重拉", rawName)
		}
		sum := sha256.Sum256(body)
		return &USTitleSitemap{URL: sitemapURL, Locs: locs,
			RawPath: filepath.Join("incoming", rawName),
			SHA256:  hex.EncodeToString(sum[:]), FromCache: true}, nil
	}
	body, _, err := u.getGuarded(ctx, sitemapURL, usBulkMaxBytes)
	if err != nil {
		return nil, err
	}
	locs := []string{}
	for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
		locs = append(locs, m[1])
	}
	if len(locs) == 0 {
		sum := sha256.Sum256(body)
		u.logFetch(sitemapURL, "failed", "清单为空（格式可能已变更）", 200, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("清单为空（govinfo title sitemap 格式可能已变更，见 docs/sources-us.md）")
	}
	sum := sha256.Sum256(body)
	if err := os.MkdirAll(filepath.Join(u.DataDir, "incoming"), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(rawPath, body, 0o644); err != nil {
		u.logFetch(sitemapURL, "failed", "留证写入失败: "+err.Error(), 200, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("留证写入失败: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	u.logFetch(sitemapURL, "success", fmt.Sprintf("title 清单 %d 项", len(locs)), 200, hex.EncodeToString(sum[:]), len(body))
	return &USTitleSitemap{URL: sitemapURL, Locs: locs,
		RawPath: filepath.Join("incoming", rawName), SHA256: hex.EncodeToString(sum[:]), FetchedAt: now}, nil
}

// USPkg 一个现行 XML 包的留证结果。
type USPkg struct {
	URL       string `json:"url"`
	RawPath   string `json:"raw_path"` // 相对数据目录（incoming/us/<COL>/ 子目录，照 JP 风格）
	SHA256    string `json:"sha256"`
	Bytes     int    `json:"bytes"`
	FetchedAt string `json:"fetched_at"`
	FromCache bool   `json:"from_cache"`
}

// FetchPackage 下载一个批量包（title 清单的 <loc>）：留证存在即复用；否则流式
// 落盘 + Range 断点续传（大包在长链接上会被中间链路成流截断，实跑实证：
// 154MB 级 title-40 反复 stream INTERNAL_ERROR）：已写字节落 <文件>.part 不丢，
// 重试从断点续拉；写完才改名正证并留 success 痕，中断如实 failed。文件名取
// 来源 URL 末段，不改写。
func (u *USGovinfo) FetchPackage(ctx context.Context, pkgURL string) (*USPkg, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	col, err := usBulkCol(pkgURL)
	if err != nil {
		return nil, err
	}
	uu, err := url.Parse(pkgURL)
	if err != nil {
		return nil, fmt.Errorf("包地址无法解析: %w", err)
	}
	base := filepath.Base(uu.Path)
	if base == "" || base == "/" || base == "." || base == ".." {
		return nil, fmt.Errorf("包地址末段不是文件名，拒绝: %s", pkgURL)
	}
	rel := filepath.Join("incoming", "us", col, base)
	abs := filepath.Join(u.DataDir, rel)
	if st, err := os.Stat(abs); err == nil && st.Size() > 0 {
		f, err := os.Open(abs)
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			f.Close()
			return nil, err
		}
		f.Close()
		return &USPkg{URL: pkgURL, RawPath: rel, SHA256: hex.EncodeToString(h.Sum(nil)),
			Bytes: int(st.Size()), FromCache: true}, nil
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	part := abs + ".part"
	const pkgMaxAttempts = 6
	var lastErr error
	for attempt := 1; attempt <= pkgMaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		have := int64(0)
		if st, err := os.Stat(part); err == nil {
			have = st.Size()
		}
		resume, err := u.downloadAttempt(ctx, pkgURL, part, have)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue // 断点续传：已落盘字节保留，下一轮从 have 续拉
		}
		st, err := os.Stat(part)
		if err != nil {
			return nil, err
		}
		if st.Size() == 0 {
			_ = os.Remove(part)
			u.logFetch(pkgURL, "failed", "包为空", 200, "", 0)
			return nil, fmt.Errorf("包为空（%s），不入库不留假证", base)
		}
		f, err := os.Open(part)
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			f.Close()
			return nil, err
		}
		f.Close()
		sum := h.Sum(nil)
		if err := os.Rename(part, abs); err != nil {
			u.logFetch(pkgURL, "failed", "留证改名失败: "+err.Error(), 200, hex.EncodeToString(sum[:]), int(st.Size()))
			return nil, fmt.Errorf("留证改名失败: %w", err)
		}
		now := time.Now().UTC().Format(time.RFC3339)
		reason := fmt.Sprintf("现行包留证 %d 字节", st.Size())
		if resume > 0 {
			reason += fmt.Sprintf("（第 %d 轮，断点续传 %d 字节）", attempt, resume)
		}
		u.logFetch(pkgURL, "success", reason, 200, hex.EncodeToString(sum[:]), int(st.Size()))
		return &USPkg{URL: pkgURL, RawPath: rel, SHA256: hex.EncodeToString(sum[:]),
			Bytes: int(st.Size()), FetchedAt: now}, nil
	}
	return nil, fmt.Errorf("包下载经 %d 轮仍未完成（已落字节保留于 part 文件，可重跑续传）: %w", pkgMaxAttempts, lastErr)
}

// downloadAttempt 一轮下载尝试：have>0 时带 Range 请求续传。返回 resume（本轮
// 开始前已落盘字节）与 err；err 非空时 part 已写字节原样保留。完成判据：
// 流读到 EOF。服务端忽略 Range 回 200 则从头重写（如实保留进度归零）；
// 416 = 已字节数覆盖全文，视为完成。
func (u *USGovinfo) downloadAttempt(ctx context.Context, pkgURL, part string, have int64) (resume int64, err error) {
	client, req, err := u.prepareGet(ctx, pkgURL)
	if err != nil {
		return have, err
	}
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	resp, err := client.Do(req)
	if err != nil {
		u.logFetch(pkgURL, "failed", fmt.Sprintf("请求失败（断点 %d）: %v", have, err), 0, "", int(have))
		return have, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	mode := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && have > 0 {
		return have, nil // 已落字节覆盖全文，视为完成
	}
	if resp.StatusCode == http.StatusOK {
		// 服务端不支持/未命中 Range：从头重写，旧进度不污染新流。
		mode = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		have = 0
	} else if resp.StatusCode != http.StatusPartialContent {
		u.logFetch(pkgURL, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode, "", int(have))
		return have, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(part, mode, 0o644)
	if err != nil {
		return have, err
	}
	// 大小护栏：累计落盘超上限即熔断删 part（拿错文件的断点不得毒化后续续传）。
	cp, cpErr := io.Copy(f, io.LimitReader(resp.Body, usPackageMaxBytes-have+1))
	closeErr := f.Close()
	if cpErr != nil || closeErr != nil {
		st, _ := os.Stat(part)
		got := int64(0)
		if st != nil {
			got = st.Size()
		}
		if cp+have > usPackageMaxBytes {
			_ = os.Remove(part)
			u.logFetch(pkgURL, "failed", "包超过大小上限，断点已废弃", resp.StatusCode, "", int(got))
			return 0, fmt.Errorf("包超过 %d 字节上限，断点已废弃", usPackageMaxBytes)
		}
		reason := fmt.Sprintf("读取失败（已落 %d 字节可续）: %v", got, cpErr)
		if closeErr != nil {
			reason = fmt.Sprintf("落盘失败（已落 %d 字节）: %v", got, closeErr)
		}
		u.logFetch(pkgURL, "failed", reason, resp.StatusCode, "", int(got))
		return have, fmt.Errorf("读取失败: %w", cpErr)
	}
	st, err := os.Stat(part)
	if err != nil {
		return have, err
	}
	if st.Size() > usPackageMaxBytes {
		_ = os.Remove(part)
		u.logFetch(pkgURL, "failed", "包超过大小上限，断点已废弃", resp.StatusCode, "", int(st.Size()))
		return 0, fmt.Errorf("包超过 %d 字节上限，断点已废弃", usPackageMaxBytes)
	}
	return have, nil
}

// USFail 批量留证中的单点失败（单点失败不停摆，报告如实列明）。
type USFail struct {
	URL    string `json:"url"`
	Reason string `json:"reason"`
}

// USBulkEvidence 一个集合的 title 清单 + 现行包全量留证报告。中断/失败 = partial
// 如实保留已留证部分，绝不产出「看起来完整」的计数。
type USBulkEvidence struct {
	Collection     string   `json:"collection"`
	TitleSitemaps  int      `json:"title_sitemaps"`
	TitleFromCache int      `json:"title_sitemaps_from_cache"`
	PkgDownloaded  int      `json:"pkg_downloaded"`
	PkgFromCache   int      `json:"pkg_from_cache"`
	Bytes          int64    `json:"bytes"`
	Cancelled      int      `json:"cancelled"`
	Partial        bool     `json:"partial"`
	Failed         []USFail `json:"failed"`
}

// RunUSBulkEvidence 对一个集合做全量「清单 → 现行包」留证：集合清单优先复用
// 留证（incoming/us_<COL>_sitemapindex.xml，离线可跑）；逐 title 拉 title 清单，
// 逐包 loc 下载现行 XML。单点失败记录后继续；context 取消 = partial 如实。
func RunUSBulkEvidence(ctx context.Context, u *USGovinfo, collection string) (*USBulkEvidence, error) {
	col := strings.ToUpper(strings.TrimSpace(collection))
	locs := []string{}
	rawName := "us_" + col + "_sitemapindex.xml"
	if body, err := os.ReadFile(filepath.Join(u.DataDir, "incoming", rawName)); err == nil {
		for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
			locs = append(locs, m[1])
		}
	} else {
		idx, err := u.FetchSitemapIndex(ctx, col)
		if err != nil {
			return &USBulkEvidence{Collection: col}, err
		}
		locs = idx.Locs
	}
	if len(locs) == 0 {
		return &USBulkEvidence{Collection: col}, fmt.Errorf("集合清单为空或缺失（%s）——先跑清单模式留证", rawName)
	}
	return runUSBulkFromLocs(ctx, u, col, locs)
}

// RunFRAnnualEvidenceYears FR 年度包留证（docs/sources-us.md 2026-12-28 整合轮）：
// FR 集合清单逐年混列嵌套索引（<year>/sitemapindex.xml，内为月级索引）与
// 年度清单（<year>/sitemap.xml）。实核（2026-12-28）：2000–2010 年度清单
// 在 sitemap 树内逐包列年度 zip；**2011 起年度 zip 不再进 sitemap 树**，
// 只剩嵌套索引——但 zip 实物在服务器上（bulkdata/FR/<y>/FR-<y>.zip，
// 4 个年度 Range 实核 + 2000–2010 清单形态推得，坑账 6.4⑤），故：
// 年度清单在册的走清单；不在册的按 bulkdata 路径直取年度 zip（逐包
// sha256 留证纪律不变）。嵌套索引与日级 sitemap 不进本通道（日报全文
// 挂账如实）。years 非空时只留指定年度（实跑预算分批用，未跑年度挂账）。
func RunFRAnnualEvidenceYears(ctx context.Context, u *USGovinfo, years []string) (*USBulkEvidence, error) {
	col := "FR"
	locs := []string{}
	rawName := "us_FR_sitemapindex.xml"
	if body, err := os.ReadFile(filepath.Join(u.DataDir, "incoming", rawName)); err == nil {
		for _, m := range locPattern.FindAllStringSubmatch(string(body), -1) {
			locs = append(locs, m[1])
		}
	} else {
		idx, err := u.FetchSitemapIndex(ctx, col)
		if err != nil {
			return &USBulkEvidence{Collection: col}, err
		}
		locs = idx.Locs
	}
	if len(locs) == 0 {
		return &USBulkEvidence{Collection: col}, fmt.Errorf("FR 集合清单为空或缺失（%s）", rawName)
	}
	// 年度盘点：从全部 loc 提取年份段（嵌套索引与年度清单同目录层级）。
	want := map[string]bool{}
	for _, y := range years {
		if y = strings.TrimSpace(y); y != "" {
			want[y] = true
		}
	}
	listed := map[string]string{} // year → 在册的年度清单 loc
	seenYears := map[string]bool{}
	anchor := "" // bulkdata 路径锚点（任一 FR loc，zip 直取路径的推得基准）
	for _, l := range locs {
		year := frSitemapYear(l)
		if year == "" {
			continue
		}
		seenYears[year] = true
		if anchor == "" {
			anchor = l
		}
		if strings.HasSuffix(l, "/sitemap.xml") {
			if _, dup := listed[year]; !dup {
				listed[year] = l
			}
		}
	}
	var targets []string // 年度清单 loc 或 zip 直取地址
	for _, l := range locs {
		if strings.HasSuffix(l, "/sitemap.xml") {
			year := frSitemapYear(l)
			if len(want) > 0 && !want[year] {
				continue
			}
			targets = append(targets, l)
		}
	}
	// 不在册年度：按 bulkdata 路径直取年度 zip（实核形态，坑账 6.4⑤）。
	for year := range seenYears {
		if len(want) > 0 && !want[year] {
			continue
		}
		if _, ok := listed[year]; ok {
			continue
		}
		if zipURL := frAnnualZipURL(anchor, year); zipURL != "" {
			targets = append(targets, zipURL)
		}
	}
	if len(targets) == 0 {
		return &USBulkEvidence{Collection: col}, fmt.Errorf("FR 集合清单内未找到任何年度目标（%s 共 %d 项，过滤年度 %v，在册年度 %v）", rawName, len(locs), years, len(listed))
	}
	return runFRTargets(ctx, u, col, targets)
}

// frSitemapYear 从 FR 清单 loc 取年份段（…/bulkdata/FR/<year>/… 下一段）；
// 取不到返回空（护栏：非 FR 层级的 loc 不进通道）。
func frSitemapYear(loc string) string {
	uu, err := url.Parse(loc)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(uu.Path, "/"), "/")
	for i, p := range parts {
		if strings.EqualFold(p, "FR") && i+1 < len(parts) && frZipYearRe.MatchString(parts[i+1]) {
			return parts[i+1]
		}
	}
	return ""
}

var frZipYearRe = regexp.MustCompile(`^\d{4}$`)

// frAnnualZipURL 年度 zip 直取地址：实核形态 https://www.govinfo.gov/bulkdata/FR/<y>/FR-<y>.zip
// （2000–2010 在册清单与 4 个年度 Range 实核钉住，docs/sources-us.md 6.4⑤；
// 注意批量包在 /bulkdata/ 而非 sitemap 树的 /sitemap/bulkdata/）。锚点仅用于
// 校验 loc 确在 bulkdata 层级护栏内；不在则拒绝。
func frAnnualZipURL(anchor, year string) string {
	uu, err := url.Parse(anchor)
	if err != nil {
		return ""
	}
	hasBulkdata := false
	for _, p := range strings.Split(strings.Trim(uu.Path, "/"), "/") {
		if strings.EqualFold(p, "bulkdata") {
			hasBulkdata = true
			break
		}
	}
	if !hasBulkdata {
		return ""
	}
	uu.Path = "/bulkdata/FR/" + year + "/FR-" + year + ".zip"
	return uu.String()
}

// runFRTargets 逐年度目标（清单 loc 或 zip 直取地址）留证：清单型先拉清单
// 再逐包；zip 直取型直接 FetchPackage（robots/限速/续传/留证同一护栏）。
func runFRTargets(ctx context.Context, u *USGovinfo, col string, targets []string) (*USBulkEvidence, error) {
	rep := &USBulkEvidence{Collection: col}
	for _, target := range targets {
		if strings.HasSuffix(target, ".zip") {
			pkg, err := u.FetchPackage(ctx, target)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					rep.Cancelled = len(targets) - rep.TitleSitemaps
					rep.Partial = true
					return rep, fmt.Errorf("留证中断（partial，已留 %d 个年度包）: %w", rep.PkgDownloaded+rep.PkgFromCache, ctxErr)
				}
				rep.Failed = append(rep.Failed, USFail{URL: target, Reason: "年度 zip: " + err.Error()})
				rep.Partial = true
				continue
			}
			if pkg.FromCache {
				rep.PkgFromCache++
			} else {
				rep.PkgDownloaded++
			}
			rep.Bytes += int64(pkg.Bytes)
			continue
		}
		ts, err := u.FetchTitleSitemap(ctx, target)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				rep.Cancelled = len(targets) - rep.TitleSitemaps
				rep.Partial = true
				return rep, fmt.Errorf("留证中断（partial，已留 %d 个年度清单）: %w", rep.TitleSitemaps, ctxErr)
			}
			rep.Failed = append(rep.Failed, USFail{URL: target, Reason: "年度清单: " + err.Error()})
			rep.Partial = true
			continue
		}
		rep.TitleSitemaps++
		if ts.FromCache {
			rep.TitleFromCache++
		}
		for _, pURL := range ts.Locs {
			pkg, err := u.FetchPackage(ctx, pURL)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					rep.Cancelled = len(targets) - rep.TitleSitemaps
					rep.Partial = true
					return rep, fmt.Errorf("留证中断（partial，已留 %d 个年度清单）: %w", rep.TitleSitemaps, ctxErr)
				}
				rep.Failed = append(rep.Failed, USFail{URL: pURL, Reason: "包: " + err.Error()})
				rep.Partial = true
				continue
			}
			if pkg.FromCache {
				rep.PkgFromCache++
			} else {
				rep.PkgDownloaded++
			}
			rep.Bytes += int64(pkg.Bytes)
		}
	}
	return rep, nil
}

// runUSBulkFromLocs 逐清单 → title 清单 → 包下载的内层循环（两种集合形态共用）。
func runUSBulkFromLocs(ctx context.Context, u *USGovinfo, col string, locs []string) (*USBulkEvidence, error) {
	rep := &USBulkEvidence{Collection: col}
	for _, tURL := range locs {
		ts, err := u.FetchTitleSitemap(ctx, tURL)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				rep.Cancelled = len(locs) - rep.TitleSitemaps
				rep.Partial = true
				return rep, fmt.Errorf("留证中断（partial，已留 %d 个 title 清单）: %w", rep.TitleSitemaps, ctxErr)
			}
			rep.Failed = append(rep.Failed, USFail{URL: tURL, Reason: "title 清单: " + err.Error()})
			rep.Partial = true
			continue
		}
		rep.TitleSitemaps++
		if ts.FromCache {
			rep.TitleFromCache++
		}
		for _, pURL := range ts.Locs {
			pkg, err := u.FetchPackage(ctx, pURL)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					rep.Cancelled = len(locs) - rep.TitleSitemaps
					rep.Partial = true
					return rep, fmt.Errorf("留证中断（partial，已留 %d 个 title 清单）: %w", rep.TitleSitemaps, ctxErr)
				}
				rep.Failed = append(rep.Failed, USFail{URL: pURL, Reason: "包: " + err.Error()})
				rep.Partial = true
				continue
			}
			if pkg.FromCache {
				rep.PkgFromCache++
			} else {
				rep.PkgDownloaded++
			}
			rep.Bytes += int64(pkg.Bytes)
		}
	}
	return rep, nil
}

// logFetch 每次访问进 import_log（与 cellar 同一留痕口径：来源、状态、哈希、结果）。
func (u *USGovinfo) logFetch(endpoint, result, reason string, status int, sha string, size int) {
	if u.DB == nil {
		return
	}
	_, _ = u.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,NULL,?,?,?,'application/xml',?,?,?)`,
		endpoint, size, nullable(sha), status, result, "[us-govinfo] "+reason,
		time.Now().UTC().Format(time.RFC3339))
}

// RunPPPEvidenceYears PPP 年度卷留证（docs/sources-us.md P4 小尾巴清零轮，
// 2026-12-31 实核）：Public Papers of the Presidents 批量仓库仅 2009–2016
// 共 8 个年度卷；集合清单 sitemapindex 为 0 字节 200（同 6.4① xsd 缺件症），
// 年度目录页为在册核对基准（8 个年度目录页逐个实核，每卷 zip 2.2–3.2MB +
// 两册 book XML）。years 为空取默认 8 卷；逐卷 zip 走 FetchPackage
// （robots/限速/断点续传/sha256 留证同一护栏，复跑走缓存）。
var pppDefaultYears = []string{"2009", "2010", "2011", "2012", "2013", "2014", "2015", "2016"}

func RunPPPEvidenceYears(ctx context.Context, u *USGovinfo, years []string) (*USBulkEvidence, error) {
	col := "PPP"
	if len(years) == 0 {
		years = pppDefaultYears
	}
	rep := &USBulkEvidence{Collection: col}
	for _, y := range years {
		y = strings.TrimSpace(y)
		if !frZipYearRe.MatchString(y) {
			rep.Failed = append(rep.Failed, USFail{URL: y, Reason: "年度号形态不合法"})
			rep.Partial = true
			continue
		}
		// 批量 zip 实物在主机根 /bulkdata/ 而非 sitemap 树的 /sitemap/bulkdata/
		// （实核 2026-12-31，同 FR 坑账 6.4⑤ 口径）：从清单基址剔回主机根
		// （剔不掉原样保留——测试注入的裸基址仍可用）。
		host := strings.TrimSuffix(u.base(), "/sitemap/bulkdata")
		target := host + "/bulkdata/PPP/" + y + "/PPP-" + y + ".zip"
		pkg, err := u.FetchPackage(ctx, target)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				rep.Cancelled = len(years) - rep.PkgDownloaded - rep.PkgFromCache
				rep.Partial = true
				return rep, fmt.Errorf("留证中断（partial，已留 %d 个年度包）: %w", rep.PkgDownloaded+rep.PkgFromCache, ctxErr)
			}
			rep.Failed = append(rep.Failed, USFail{URL: target, Reason: "年度 zip: " + err.Error()})
			rep.Partial = true
			continue
		}
		if pkg.FromCache {
			rep.PkgFromCache++
		} else {
			rep.PkgDownloaded++
		}
		rep.Bytes += int64(pkg.Bytes)
	}
	return rep, nil
}
