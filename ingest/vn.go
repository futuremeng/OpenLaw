// vn.go 越南国家法规库 vbpl.vn（越南司法部）通道：sitemap 采集留证 + 详情页解析入库
// （docs/sources-vn.md）。纪律与 jp/hk/ecfr 同源：
//   - 默认离线：采集只在用户显式跑 openlaw-vn -harvest 时联网，入库 runner 绝不发请求；
//   - robots 前置 fail-closed：启动即取 robots.txt，取不到（含 404/网络错误）或对
//     /van-ban/ 有 Disallow 即拒绝任务——比通用 robots 缓存的「无 robots = 无限制」
//     惯例更严（本通道拍板项）；
//   - ≥2s 礼貌限速不可绕过（vnMinIntervalFloor；Interval 低于下限一律抬到下限，
//     限速休眠点贯穿 ctx 取消）；主机锁死 vbpl.vn，清单 <loc> 只取 path 重组基址，
//     重定向逐跳复查主机；
//   - 留证布局（相对 dataDir）：incoming/vn/sitemap.xml、incoming/vn/sitemap/<n>.xml、
//     incoming/vn/van-ban/<id>.html.gz（页面原始字节只经 gzip，绝不再加工；
//     import_log 记原始字节 sha256 与 gzip 后大小）；已存在正证即跳过不请求不写痕
//     （复用纪律，同 ECFR bulk）；每次网络请求写 import_log 留痕；
//   - 中断/部分失败 → Partial=true，已获取部分如实保留，其余条目如实继续（可重跑续采）；
//   - 入库一律 confirm_status=pending、law_id=doc_id=vn_vbpl_<PageID>；docType.code 不在
//     VNEffectLevels 表内 → 逐条转人工，不入库不猜；生效日优先取 EffFrom（非推断），
//     仅公布日时推断标注 EffectiveDateInferred=true 并在 notes 声明，皆无 → 不入库；
//     中央/地方归属由留证反查（index.tsv + sitemap.xml 注释），反查不到不写归属。
package ingest

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// VNHost vbpl.vn 主机锁：仅此一站（清单 <loc> 的 host 不参与决策，只取 path 重组基址）。
const VNHost = "vbpl.vn"

// VNBase 固定基址（测试经 vnTestBase 注入 httptest 回环）。
const VNBase = "https://" + VNHost

// vnMinIntervalFloor 本通道礼貌限速下限（不可绕过，同 govcn/jp/hk ≥2s 纪律）。
const vnMinIntervalFloor = 2 * time.Second

// 响应体上限（超限即失败不截断入库）。详情页定 32MiB：常态约 300KB，但实采
// 命中 8 件 >8MiB 真实页（大附件通报/VBHN 合并文本，import_log 逐件留痕），
// 原 8MiB 上限误拒真实页，放宽并保留护栏语义。
const (
	vnIndexMaxBytes = 16 << 20  // sitemap index（数十 KB）
	vnSliceMaxBytes = 64 << 20  // 单切片 urlset（1 万 URL 级）
	vnPageMaxBytes  = 128 << 20 // 单详情页（常态 300KB；>8MiB 实采 8 件、>32MiB 6 件，128MiB 从严）
)

// vnSourceType document.source_type 取值。
const vnSourceType = "vn-vbpl"

// VNEffectLevels vbpl.vn initialDoc.docType.code 枚举 → 效力等级（docs/sources-vn.md §5
// 拍板：按来源自行归类逐项对应；层级名带 VN 前缀是技术标识避撞既有取值，UI 按来源
// 原文展示；store v19 已扩枚举，DeriveJurisdiction → VN）。code 不在表中 → fail-closed
// 转人工，绝不猜。map 本体导出供 store 侧测试对齐（与 schema CHECK / DeriveJurisdiction
// 三方一致由门禁保证）。
var VNEffectLevels = map[string]string{
	"HP":   "VN宪法",
	"BL":   "VN法典",
	"L":    "VN法律",
	"PL":   "VN法令",
	"NQ":   "VN决议",
	"NĐ":   "VN政令",
	"QĐ":   "VN决定",
	"CT":   "VN指示",
	"TT":   "VN通报",
	"TTLT": "VN联合通报",
	"VBHN": "VN合并文本",
	"CV":   "VN公函",
	// 实收 code 变体（docs/sources-vn.md §7.5 实查）：自署名与既有同级同源，归既有级；
	// VBHC 由来源自置于非规范文件树（parentCode VBHC），设 VN行政文书（v20）。
	"Lu":      "VN法律",
	"TTLT_TW": "VN联合通报",
	"VBHC":    "VN行政文书",
	// CThi 实查（docs/sources-vn.md §7.7）：自署名「Chỉ thị」与 CT 同级同源，
	// 来源置于 VBQPPL 规范树（parentCode VBQPPL），照 Lu/TTLT_TW 先例归既有级，
	// 无需 schema 扩枚举。
	"CThi": "VN指示",
	// 平铺历史归类 17 类实查（docs/sources-vn.md §7.8，拍板 2026-12-06 扩表）：入库
	// 2,314 件未知类型的 code 全部 parentCode 近 null（来源平铺库，非规范树），
	// 按自署名逐项对应——同称归既有级（Lu 先例），异称设新级（v23 扩枚举十四级）；
	// 自署「未定」的 CHUA_XAC_DINH 不猜，继续 fail-closed 转人工。
	"LVBM-CV":   "VN公函",   // Công văn 与 CV 同称
	"LVB-VBLQ":  "VN行政文书", // Văn bản liên quan：行政文书自署同族简式
	"LVB-SLe":   "VN敕令",   // Sắc lệnh
	"L-CTN":     "VN令",    // Lệnh
	"LVB-CTr":   "VN规划",   // Chương trình
	"NQLT":      "VN联合决议", // Nghị quyết liên tịch（TTLT 联合通报同构）
	"LVBM-HD":   "VN协定",   // Hiệp định
	"VBHTH":     "VN汇编文本", // Văn bản hệ thống hóa（与 VBHN 合并文本同族异称）
	"LVBM-CU":   "VN公约",   // Công ước
	"LVB-VBK":   "VN其它文书", // Văn bản khác
	"LVBM-TB":   "VN通知",   // Thông báo（自署异于 TT Thông tư，不设并级）
	"LVBM-TTLB": "VN部际通报", // Thông tư liên bộ
	"LVBM-SL":   "VN敕律",   // Sắc luật
	"LVBM-NDT":  "VN议定书",  // Nghị định thư
	"LVBM-BGN":  "VN备忘录",  // Bản ghi nhớ
	"LVBM-TT":   "VN协议",   // Thỏa thuận
}

// vnTestBase 仅测试注入 httptest 基址（回环），生产恒留空 = VNBase。RunVNHarvest 的
// 公开签名固定（无 Base 字段），注入走此包级变量；用法：设值后 t.Cleanup 还原。
var vnTestBase string

var (
	// vnSliceFileRe 切片文件名/清单 loc 尾部的片号（0.xml = 静态页，必须跳过）。
	vnSliceFileRe = regexp.MustCompile(`/(\d+)\.xml$`)
	// vnDetailIDRe 详情页 URL 尾部数字 id：/van-ban/chi-tiet/<slug>-<id>。
	vnDetailIDRe = regexp.MustCompile(`-(\d+)$`)
	// vnDetailPureNumRe 纯数字尾段：/van-ban/chi-tiet/<id>（实查 200，现行形态）。
	vnDetailPureNumRe = regexp.MustCompile(`/([0-9]+)$`)
	// vnDetailUUIDRe 尾缀 UUID 形态：/van-ban/chi-tiet/<slug>--<uuid>（实查 200，
	// 新法现行形态；中央切片 1,923 条）；留证文件名取 UUID 尾段。
	vnDetailUUIDRe = regexp.MustCompile(`--([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)
	// vnLegacyFormRe 旧库导入残影尾缀形态（--vbpqta_<n> / --hhtquyetdinh_<n> /
	// --vbpqdinhchinh_<n>）及纯 <字母>_<n> 尾段：四形态抽样实测 18/18 均 404
	// （docs/sources-vn.md §2），按源码形态判死链，不请求不留证；全量清单进报告转人工。
	vnLegacySuffixRe = regexp.MustCompile(`--(?:vbpqta|hhtquyetdinh|vbpqdinhchinh)_\d+$`)
	vnLegacyBareRe   = regexp.MustCompile(`/[a-z]+_[0-9]+$`)
)

// ---- 公开报告/选项类型（cmd/openlaw-vn 按此调用）----

// VNHarvestOptions 采集留证参数。Scope："central"|"local"|"all"|"<int>"（sitemap 片号）；
// Limit>0 只采前 N 件（调试/分批）；DryRun 只取 sitemap 清单枚举统计，不发任何正文
// 请求、不落任何盘（清单请求照常计入报告与 import_log，但不写留证）。
type VNHarvestOptions struct {
	Scope    string
	Limit    int
	Interval time.Duration
	DryRun   bool
}

// VNItem 逐条清单条目（ID 为详情页尾部数字 id；入库侧为 PageID）。
type VNItem struct {
	ID     string `json:"id"`
	URL    string `json:"url,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// VNHarvestReport 采集留证汇总。Base = 本次实际使用的基址；已存在正证的条目计入
// AlreadyStored（不请求、不写痕）；中断或部分失败 → Partial=true 并如实继续其余条目。
// 枚举恒等式：清单总 loc = URLsTotal + DeadLegacy + len(Failed 形态不符)。
type VNHarvestReport struct {
	SitemapSlices   int      `json:"sitemap_slices"`
	URLsTotal       int      `json:"urls_total"`
	AlreadyStored   int      `json:"already_stored"`
	Downloaded      int      `json:"downloaded"`
	DeadLegacy      int      `json:"dead_legacy"`
	DeadLegacyItems []VNItem `json:"dead_legacy_items,omitempty"`
	Failed          []VNItem `json:"failed,omitempty"`
	Base            string   `json:"base"`
	Partial         bool     `json:"partial"`
}

// vnSource vbpl.vn 采集客户端（内部；RunVNHarvest 构造）。形态与 JPSource/HKBulk 同构。
type vnSource struct {
	DataDir     string
	DB          *store.DB
	MinInterval time.Duration // 礼貌限速；低于 2s 一律按 2s
	Base        string        // 空 = VNBase（仅测试注入 httptest）
	robots      *RobotsCache
	lastFetch   time.Time
}

func (s *vnSource) base() string {
	if s.Base != "" {
		return strings.TrimRight(s.Base, "/")
	}
	return VNBase
}

func (s *vnSource) host() string {
	if s.Base != "" {
		if u, err := url.Parse(s.Base); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	return VNHost
}

func (s *vnSource) interval() time.Duration {
	if s.MinInterval < vnMinIntervalFloor {
		return vnMinIntervalFloor
	}
	return s.MinInterval
}

// wait 礼貌限速休眠；ctx 贯穿（取消即返回，不硬睡）。
func (s *vnSource) wait(ctx context.Context) error {
	if d := s.interval() - time.Since(s.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d):
		}
	}
	s.lastFetch = time.Now()
	return nil
}

// client 主机锁死 + 重定向逐跳复查主机（离开允许主机即拒绝，同 jp.go）。
func (s *vnSource) client() *http.Client {
	return &http.Client{Timeout: 120 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return fmt.Errorf("重定向次数过多")
		}
		if hh := req.URL.Hostname(); hh != s.host() {
			return fmt.Errorf("重定向离开允许主机（%s），拒绝: %s", s.host(), req.URL.String())
		}
		return nil
	}}
}

// fetchToFile GET endpoint 原文落盘（tmp+rename，限 maxBytes+1 判越限），返回状态、
// 原始字节 sha256、大小与 Content-Type。DryRun 的内存版路径见 fetchToMemory。
func (s *vnSource) fetchToFile(ctx context.Context, endpoint, dst string, maxBytes int64) (int, string, int64, string, error) {
	body, status, sha, size, ct, err := s.fetchToMemory(ctx, endpoint, maxBytes)
	if err != nil {
		return status, sha, size, ct, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return status, sha, size, ct, err
	}
	tmp := dst + ".part"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		os.Remove(tmp)
		return status, sha, size, ct, fmt.Errorf("落盘失败: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return status, sha, size, ct, fmt.Errorf("落盘失败: %w", err)
	}
	return status, sha, size, ct, nil
}

// fetchToMemory GET 并读满上限即败（不截断入库；详情页约 300KB，内存路径无损）。
func (s *vnSource) fetchToMemory(ctx context.Context, endpoint string, maxBytes int64) ([]byte, int, string, int64, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, "", 0, "", err
	}
	req.Header.Set("User-Agent", defaultUserAgent())
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, 0, "", 0, "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != http.StatusOK {
		trunc, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, resp.StatusCode, "", 0, ct, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(trunc)))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, resp.StatusCode, "", int64(len(body)), ct, fmt.Errorf("读取中断: %w", err)
	}
	if int64(len(body)) > maxBytes {
		return nil, resp.StatusCode, "", int64(len(body)), ct, fmt.Errorf("响应超过 %d 字节上限（实际 %d+）", maxBytes, maxBytes)
	}
	sum := sha256.Sum256(body)
	return body, resp.StatusCode, hex.EncodeToString(sum[:]), int64(len(body)), ct, nil
}

// logFetch 每请求 import_log 留痕（doc_id 置 NULL——document 尚未入库，标识在 reason）。
func (s *vnSource) logFetch(endpoint, result, reason string, status int, sha string, size int64, contentType, relPath string) {
	if s.DB == nil {
		return
	}
	_, _ = s.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,?,?,?,?,?,?,?,?)`,
		endpoint, nullable(relPath), size, nullable(sha), status, nullable(contentType), result,
		"[vn] "+reason, time.Now().UTC().Format(time.RFC3339))
}

func (s *vnSource) robotsAllowed(ctx context.Context, endpoint string) error {
	if s.robots == nil {
		s.robots = NewRobotsCache(FetchPolicy{Timeout: 30 * time.Second, UserAgent: defaultUserAgent()})
	}
	if ok, why := s.robots.Allowed(ctx, endpoint); !ok {
		return fmt.Errorf("robots 策略拒绝: %s", why)
	}
	return nil
}

// ---- 采集留证 ----

// vnSitemapRef sitemap index 中一个 <sitemap> 条目：loc + 最近前置 XML 注释原文
// （vbpl.vn index 以注释分组「Trung ương」（中央）/「Địa phương」（地方），片号归属
// 按注释文本判定，不硬编码号段）。
type vnSitemapRef struct {
	Loc     string
	Comment string
}

// vnParseSitemapIndex 解析 sitemap index，保留注释归属（encoding/xml 默认丢注释，
// 必须走 token 流）。返回按文档顺序的 <sitemap> 列表。
func vnParseSitemapIndex(raw []byte) ([]vnSitemapRef, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var (
		refs        []vnSitemapRef
		comment     string
		inSitemap   bool
		inLoc       bool
		curLoc      strings.Builder
		inSitemapIX bool
	)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("sitemap index 解析失败: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "sitemapindex":
				inSitemapIX = true
			case "sitemap":
				if inSitemapIX {
					inSitemap = true
					curLoc.Reset()
				}
			case "loc":
				if inSitemap {
					inLoc = true
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "sitemap":
				if inSitemap {
					refs = append(refs, vnSitemapRef{Loc: strings.TrimSpace(curLoc.String()), Comment: comment})
					inSitemap = false
				}
			case "loc":
				inLoc = false
			case "sitemapindex":
				inSitemapIX = false
			}
		case xml.CharData:
			if inLoc {
				curLoc.Write(t)
			}
		case xml.Comment:
			comment = string(t)
		}
	}
	if !inSitemapIX && len(refs) == 0 {
		return nil, fmt.Errorf("sitemap index 结构不符：未找到任何 <sitemap><loc>")
	}
	return refs, nil
}

// vnScopeOfComment 注释文本 → 归属（fail-closed：两种归属文本都对不上 = 未知）。
func vnScopeOfComment(comment string) string {
	c := strings.ToLower(comment)
	switch {
	case strings.Contains(c, "trung ương"):
		return "central"
	case strings.Contains(c, "địa phương"):
		return "local"
	}
	return ""
}

// vnSliceNum 清单 loc 的片号（尾段 <n>.xml）；形态不符返回 -1。
func vnSliceNum(loc string) int {
	u, err := url.Parse(loc)
	p := loc
	if err == nil {
		p = u.Path
	}
	if m := vnSliceFileRe.FindStringSubmatch(p); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return -1
}

// vnDetailID 详情页 URL 尾部数字 id；形态不符（须 /van-ban/ 前缀 + -<id> 尾部）返回空。
func vnDetailID(loc string) string {
	u, err := url.Parse(loc)
	if err != nil || !strings.HasPrefix(u.EscapedPath(), "/van-ban/") {
		return ""
	}
	if m := vnDetailIDRe.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	if m := vnDetailPureNumRe.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	if m := vnDetailUUIDRe.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	return ""
}

// vnLegacyDeadURL 旧库残影 URL 形态判定（四形态抽样 18/18 均 404，死链分类
// 依据见 docs/sources-vn.md §2）：命中即不请求、不留证，全量清单进报告转人工。
func vnLegacyDeadURL(loc string) bool {
	u, err := url.Parse(loc)
	if err != nil || !strings.HasPrefix(u.EscapedPath(), "/van-ban/") {
		return false
	}
	return vnLegacySuffixRe.MatchString(u.Path) || vnLegacyBareRe.MatchString(u.Path)
}

// RunVNHarvest vbpl.vn 采集留证：robots fail-closed 前置 → sitemap index（按 Scope 选片）
// → 各切片 urlset → 详情页 gzip 原文留证 + index.tsv sidecar（id \t 片号 \t url）。
// 已存在正证即复用（不请求、不写痕）；DryRun 只枚举统计不落盘；中断/部分失败 →
// Partial=true 并如实继续其余条目（可重跑续采）。
func RunVNHarvest(ctx context.Context, dataDir string, db *store.DB, o VNHarvestOptions) (*VNHarvestReport, error) {
	rep := &VNHarvestReport{}
	s := &vnSource{DataDir: dataDir, DB: db, MinInterval: o.Interval, Base: vnTestBase}
	rep.Base = s.base()

	scope := strings.ToLower(strings.TrimSpace(o.Scope))
	if scope == "" {
		scope = "all"
	}
	wantSlice := -1
	switch scope {
	case "central", "local", "all":
	default:
		n, err := strconv.Atoi(scope)
		if err != nil || n < 0 {
			return rep, fmt.Errorf("Scope 须为 central|local|all|片号（非负整数）: %q", o.Scope)
		}
		if n == 0 {
			return rep, fmt.Errorf("0.xml 为静态页清单，不属法规切片，拒绝采集")
		}
		wantSlice = n
	}

	// 1) robots 前置 fail-closed：启动即取；取不到或对 /van-ban/ Disallow 即拒绝任务。
	if err := s.wait(ctx); err != nil {
		return rep, err
	}
	gateURL := s.base() + "/van-ban/"
	gateErr := s.robotsAllowed(ctx, gateURL)
	if gateErr == nil && s.robots.LastStatus(gateURL) != http.StatusOK {
		gateErr = fmt.Errorf("robots.txt 取不到（无 200 响应），按 fail-closed 拒绝")
	}
	st := s.robots.LastStatus(gateURL)
	if gateErr != nil {
		s.logFetch(s.base()+"/robots.txt", "failed", "robots 前置检查拒绝: "+gateErr.Error(), st, "", 0, "", "")
		return rep, gateErr
	}
	s.logFetch(s.base()+"/robots.txt", "success", "robots 前置检查通过（/van-ban/ 允许）", st, "", 0, "", "")

	// 2) sitemap index：留证复用（DryRun 只进内存不落盘）。
	idxPath := filepath.Join(dataDir, "incoming", "vn", "sitemap.xml")
	idxURL := s.base() + "/sitemap.xml"
	var idxRaw []byte
	if !o.DryRun {
		if raw, rerr := os.ReadFile(idxPath); rerr == nil && len(raw) > 0 {
			idxRaw = raw // 留证复用：不请求、不写痕
		}
	}
	if idxRaw == nil {
		if err := s.wait(ctx); err != nil {
			return rep, err
		}
		if err := s.robotsAllowed(ctx, idxURL); err != nil {
			s.logFetch(idxURL, "failed", err.Error(), 0, "", 0, "application/xml", "")
			return rep, err
		}
		if o.DryRun {
			b, st, sha, size, ct, err := s.fetchToMemory(ctx, idxURL, vnIndexMaxBytes)
			s.logFetch(idxURL, resultOf(err), dryLogNote("sitemap index（dry-run 不落盘）", err), st, sha, size, ct, "")
			if err != nil {
				return rep, err
			}
			idxRaw = b
		} else {
			st, sha, size, ct, err := s.fetchToFile(ctx, idxURL, idxPath, vnIndexMaxBytes)
			rel, _ := filepath.Rel(dataDir, idxPath)
			s.logFetch(idxURL, resultOf(err), fmt.Sprintf("sitemap index 留证 %s", rel), st, sha, size, ct, rel)
			if err != nil {
				return rep, err
			}
			idxRaw, err = os.ReadFile(idxPath)
			if err != nil {
				return rep, fmt.Errorf("留证复读失败: %w", err)
			}
		}
	}
	refs, err := vnParseSitemapIndex(idxRaw)
	if err != nil {
		return rep, err
	}

	// 3) 选片：0.xml 静态页必须跳过；归属由 index 注释文本判定；未知归属 fail-closed 不采。
	type sliceSel struct {
		no    int
		loc   string
		scope string
	}
	var sel []sliceSel
	for _, r := range refs {
		n := vnSliceNum(r.Loc)
		if n <= 0 {
			continue // 0.xml 静态页或形态不符——跳过
		}
		sc := vnScopeOfComment(r.Comment)
		if sc == "" {
			continue // 注释归属未知：不猜，不采
		}
		if wantSlice >= 0 {
			if n != wantSlice {
				continue
			}
		} else if scope != "all" && scope != sc {
			continue
		}
		sel = append(sel, sliceSel{no: n, loc: r.Loc, scope: sc})
	}
	if wantSlice >= 0 && len(sel) == 0 {
		return rep, fmt.Errorf("sitemap index 中没有片号 %d", wantSlice)
	}
	sort.Slice(sel, func(i, j int) bool { return sel[i].no < sel[j].no })
	rep.SitemapSlices = len(sel)

	// 4) 逐片枚举 URL。
	type item struct {
		id, url string
		slice   int
	}
	var items []item
	for _, sl := range sel {
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			return rep, fmt.Errorf("采集中断（partial，已留证不动）: %w", err)
		}
		p := vnSliceNum(sl.loc)
		slicePath := filepath.Join(dataDir, "incoming", "vn", "sitemap", fmt.Sprintf("%d.xml", p))
		sliceURL := s.base() + slicePathFromLoc(sl.loc)
		var raw []byte
		if !o.DryRun {
			if b, rerr := os.ReadFile(slicePath); rerr == nil && len(b) > 0 {
				raw = b // 留证复用
			}
		}
		if raw == nil {
			if err := s.wait(ctx); err != nil {
				rep.Partial = true
				return rep, err
			}
			if err := s.robotsAllowed(ctx, sliceURL); err != nil {
				rep.Partial = true
				s.logFetch(sliceURL, "failed", err.Error(), 0, "", 0, "application/xml", "")
				return rep, err
			}
			if o.DryRun {
				b, st, sha, size, ct, err := s.fetchToMemory(ctx, sliceURL, vnSliceMaxBytes)
				s.logFetch(sliceURL, resultOf(err), fmt.Sprintf("sitemap 切片 %d（dry-run 不落盘）", p), st, sha, size, ct, "")
				if err != nil {
					rep.Partial = true
					return rep, err
				}
				raw = b
			} else {
				st, sha, size, ct, err := s.fetchToFile(ctx, sliceURL, slicePath, vnSliceMaxBytes)
				rel, _ := filepath.Rel(dataDir, slicePath)
				s.logFetch(sliceURL, resultOf(err), fmt.Sprintf("sitemap 切片 %d 留证 %s", p, rel), st, sha, size, ct, rel)
				if err != nil {
					rep.Partial = true
					return rep, fmt.Errorf("切片 %d 失败（已留证 %d 片不动）: %w", p, rep.SitemapSlices, err)
				}
				raw, err = os.ReadFile(slicePath)
				if err != nil {
					rep.Partial = true
					return rep, fmt.Errorf("留证复读失败: %w", err)
				}
			}
		}
		locs, err := vnParseURLSet(raw)
		if err != nil {
			rep.Partial = true
			return rep, fmt.Errorf("切片 %d: %w", p, err)
		}
		for _, loc := range locs {
			if vnLegacyDeadURL(loc) {
				rep.DeadLegacy++
				rep.DeadLegacyItems = append(rep.DeadLegacyItems, VNItem{URL: loc, Reason: "旧库残影形态，四形态抽样 18/18 均 404，不采集"})
				continue
			}
			id := vnDetailID(loc)
			if id == "" {
				rep.Failed = append(rep.Failed, VNItem{URL: loc, Reason: "URL 形态不符（须 /van-ban/ 前缀 + 尾部数字 id 或 UUID）"})
				rep.Partial = true
				continue
			}
			items = append(items, item{id: id, url: loc, slice: p})
			rep.URLsTotal++
		}
	}
	if o.DryRun {
		return rep, nil // 只枚举统计，不发正文请求、不落任何盘
	}

	// 5) Limit 截断（调试/分批；只处理前 N 件，其余不触碰）。
	if o.Limit > 0 && len(items) > o.Limit {
		items = items[:o.Limit]
	}

	// 6) 逐件详情页：已存在正证即跳过（不请求不写痕）；否则 GET → gzip 原文留证。
	idxPathTSV := filepath.Join(dataDir, "incoming", "vn", "index.tsv")
	indexRows, err := vnReadIndex(idxPathTSV)
	if err != nil {
		return rep, err
	}
	indexDirty := false
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			return rep, fmt.Errorf("采集中断（partial，已采 %d 件如实保留）: %w", rep.Downloaded, err)
		}
		dst := filepath.Join(dataDir, "incoming", "vn", "van-ban", it.id+".html.gz")
		if st, serr := os.Stat(dst); serr == nil && st.Size() > 0 {
			rep.AlreadyStored++
			if vnSetIndex(indexRows, it.id, it.slice, it.url) {
				indexDirty = true
			}
			continue
		}
		furl := s.base() + slicePathFromLoc(it.url)
		if err := s.wait(ctx); err != nil {
			rep.Partial = true
			return rep, err
		}
		if err := s.robotsAllowed(ctx, furl); err != nil {
			rep.Failed = append(rep.Failed, VNItem{ID: it.id, URL: it.url, Reason: err.Error()})
			rep.Partial = true
			s.logFetch(furl, "failed", err.Error(), 0, "", 0, "text/html", "")
			continue
		}
		body, st, sha, size, ct, err := s.fetchToMemory(ctx, furl, vnPageMaxBytes)
		if err != nil {
			rep.Failed = append(rep.Failed, VNItem{ID: it.id, URL: it.url, Reason: err.Error()})
			rep.Partial = true
			s.logFetch(furl, "failed", fmt.Sprintf("详情页 %s 抓取失败: %v", it.id, err), st, sha, size, ct, "")
			continue
		}
		gzSize, err := vnWriteGz(dst, body)
		if err != nil {
			rep.Failed = append(rep.Failed, VNItem{ID: it.id, URL: it.url, Reason: err.Error()})
			rep.Partial = true
			s.logFetch(furl, "failed", fmt.Sprintf("详情页 %s 留证落盘失败: %v", it.id, err), st, sha, size, ct, "")
			continue
		}
		rel, _ := filepath.Rel(dataDir, dst)
		// import_log 口径：sha256 = 原始字节哈希，file_size = gzip 后大小（留证纪律）。
		s.logFetch(furl, "success", fmt.Sprintf("详情页留证 %s（原始 %d B / gzip %d B，原始 sha256 %s）", rel, size, gzSize, sha),
			st, sha, gzSize, ct, rel)
		rep.Downloaded++
		if vnSetIndex(indexRows, it.id, it.slice, it.url) {
			indexDirty = true
		}
	}
	if indexDirty {
		if err := vnWriteIndexTSV(idxPathTSV, indexRows); err != nil {
			rep.Partial = true
			return rep, fmt.Errorf("index.tsv 回写失败（入库归属依赖它）: %w", err)
		}
	}
	return rep, nil
}

// resultOf 请求错误 → import_log result 列。
func resultOf(err error) string {
	if err != nil {
		return "failed"
	}
	return "success"
}

func dryLogNote(what string, err error) string {
	if err != nil {
		return what + "失败"
	}
	return what
}

// slicePathFromLoc 清单 loc 只取 path+query 重组基址（主机锁死的实现手段，同 hk.go）。
func slicePathFromLoc(loc string) string {
	u, err := url.Parse(loc)
	if err != nil {
		return loc // 相对 loc 原样（少见）
	}
	p := u.EscapedPath()
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	return p
}

// vnParseURLSet 解析 urlset 的 <url><loc> 列表（文档顺序）。
func vnParseURLSet(raw []byte) ([]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var locs []string
	inURL, inLoc := false, false
	var cur strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("urlset 解析失败: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "url":
				inURL = true
			case "loc":
				if inURL {
					inLoc = true
					cur.Reset()
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "url":
				inURL = false
			case "loc":
				if inLoc {
					locs = append(locs, strings.TrimSpace(cur.String()))
				}
				inLoc = false
			}
		case xml.CharData:
			if inLoc {
				cur.Write(t)
			}
		}
	}
	return locs, nil
}

// vnWriteGzip 原文字节 gzip 落盘（tmp+rename）。正文只经 gzip，绝不再加工。
// 返回 gzip 后大小。
func vnWriteGz(dst string, raw []byte) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, err
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	zw := gzip.NewWriter(f)
	if _, err := zw.Write(raw); err != nil {
		zw.Close()
		f.Close()
		os.Remove(tmp)
		return 0, err
	}
	if err := zw.Close(); err != nil {
		f.Close()
		os.Remove(tmp)
		return 0, err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	st, err := os.Stat(tmp)
	if err != nil {
		os.Remove(tmp)
		return 0, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return st.Size(), nil
}

// ---- index.tsv sidecar（id \t 片号 \t url）----

type vnIndexRow struct {
	slice int
	url   string
}

// vnReadIndex 读 sidecar；缺文件 = 空表（入库不写归属，不猜）。形态不符行 fail-closed。
func vnReadIndex(path string) (map[string]vnIndexRow, error) {
	rows := map[string]vnIndexRow{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return rows, nil
	}
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 3 {
			return nil, fmt.Errorf("index.tsv 第 %d 行形态不符（须 id\\tslice\\turl）: %s", i+1, line)
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("index.tsv 第 %d 行片号非法: %s", i+1, line)
		}
		rows[parts[0]] = vnIndexRow{slice: n, url: parts[2]}
	}
	return rows, nil
}

// vnSetIndex 写入/更新一行，返回是否发生变化。
func vnSetIndex(rows map[string]vnIndexRow, id string, slice int, u string) bool {
	if old, ok := rows[id]; ok && old.slice == slice && old.url == u {
		return false
	}
	rows[id] = vnIndexRow{slice: slice, url: u}
	return true
}

func vnWriteIndexTSV(path string, rows map[string]vnIndexRow) error {
	ids := make([]string, 0, len(rows))
	for id := range rows {
		ids = append(ids, id)
	}
	sortVNIDs(ids)
	var b strings.Builder
	for _, id := range ids {
		r := rows[id]
		fmt.Fprintf(&b, "%s\t%d\t%s\n", id, r.slice, r.url)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// sortVNIDs 数字 id 升序（同为数字按数值；混入非数字按字典序兜底，确定性即可）。
func sortVNIDs(ids []string) {
	sort.Slice(ids, func(i, j int) bool {
		a, ae := strconv.Atoi(ids[i])
		b, be := strconv.Atoi(ids[j])
		if ae == nil && be == nil {
			return a < b
		}
		return ids[i] < ids[j]
	})
}

// ---- 解析入库（默认离线：只读 incoming/vn/van-ban/，绝不联网）----

// VNIngestOptions 入库参数。DryRun 只计数不写库不写文件；Limit>0 只处理前 N 件。
type VNIngestOptions struct {
	DryRun bool
	Limit  int
}

// VNIngestReport 入库台账。每页有且仅有一个状态桶：
// 恒等式 Pages == Imported + Counts[dry_run] + ΣCounts[skip_*] + len(Conflicts) + len(Failed)
// （Counts["ok"]==Imported；Counts["conflict"]==len(Conflicts)；Counts["failed"]==len(Failed)）。
type VNIngestReport struct {
	Pages         int            `json:"pages"`
	Imported      int            `json:"imported"`
	Articles      int            `json:"articles"`
	Counts        map[string]int `json:"counts"`
	SkippedNoDate []VNItem       `json:"skipped_no_date,omitempty"`
	UnknownTypes  []VNItem       `json:"unknown_types,omitempty"`
	Conflicts     []VNItem       `json:"conflicts,omitempty"`
	Failed        []VNItem       `json:"failed,omitempty"`
	Empty         []VNItem       `json:"empty,omitempty"`
	WholeText     int            `json:"whole_text"`
}

func (r *VNIngestReport) record(list *[]VNItem, it VNItem, status string) {
	r.Counts[status]++
	if list != nil {
		*list = append(*list, it)
	}
}

// RunVNIngest 逐件 gunzip → parse.ParseVNDetailPage → 裁决入库（同一 Importer 写路径）。
// 单件失败不停摆；台账恒等式见 VNIngestReport 注释；law 已存在 → skip_dup_db（幂等）。
func RunVNIngest(dataDir string, db *store.DB, o VNIngestOptions) (*VNIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "vn", "van-ban")
	matches, err := filepath.Glob(filepath.Join(dir, "*.html.gz"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 vbpl 留证（%s）——先跑 openlaw-vn -harvest 采集", dir)
	}
	sort.Slice(matches, func(i, j int) bool {
		return vnFileID(matches[i]) < vnFileID(matches[j]) ||
			(vnFileID(matches[i]) == vnFileID(matches[j]) && matches[i] < matches[j])
	})
	if o.Limit > 0 && len(matches) > o.Limit {
		matches = matches[:o.Limit]
	}
	rep := &VNIngestReport{Counts: map[string]int{}}

	// 归属反查：index.tsv（id→片号+url）+ 留证 sitemap.xml 注释（片号→中央/地方）。
	// 任一缺失 → notes 不写归属（不猜）。
	idxRows, err := vnReadIndex(filepath.Join(dataDir, "incoming", "vn", "index.tsv"))
	if err != nil {
		return nil, err
	}
	sliceScope := map[int]string{}
	if raw, err := os.ReadFile(filepath.Join(dataDir, "incoming", "vn", "sitemap.xml")); err == nil {
		if refs, perr := vnParseSitemapIndex(raw); perr == nil {
			for _, r := range refs {
				if n := vnSliceNum(r.Loc); n > 0 {
					if sc := vnScopeOfComment(r.Comment); sc != "" {
						sliceScope[n] = sc
					}
				}
			}
		} // index 留证读不出 → 归属留空，不报错（入库不猜也不败）
	}

	im := &Importer{DataDir: dataDir, DB: db}
	seen := map[string]string{} // lawID → 首个来源文件名（同 lawID 多留证 = 冲突转人工）
	for _, gzPath := range matches {
		fileBase := filepath.Base(gzPath)
		rep.Pages++
		raw, err := vnGunzip(gzPath)
		if err != nil {
			rep.record(&rep.Failed, VNItem{ID: vnFileID(gzPath), Reason: fmt.Sprintf("留证 gunzip 失败: %v", err)}, "failed")
			continue
		}
		d, err := parse.ParseVNDetailPage(raw)
		if err != nil {
			rep.record(&rep.Failed, VNItem{ID: vnFileID(gzPath), Reason: fmt.Sprintf("解析失败: %v", err)}, "failed")
			continue
		}
		pageID := strings.TrimSpace(d.PageID)
		if pageID == "" {
			rep.record(&rep.Failed, VNItem{ID: vnFileID(gzPath), URL: d.URL,
				Reason: "PageID 为空（law_id/doc_id 无法构造，fail-closed 转人工）"}, "failed")
			continue
		}
		lawID := "vn_vbpl_" + pageID
		it := VNItem{ID: pageID, URL: d.URL}

		// 空标题：不造名（纪律同 ECFR skip_noname，键名统一 skip_empty）。
		if strings.TrimSpace(d.Title) == "" {
			it.Reason = "标题为空（不造名）：" + fileBase
			rep.record(&rep.Empty, it, "skip_empty")
			continue
		}
		// 效力等级：docType.code 不在表中不入库不猜。
		level, ok := VNEffectLevels[strings.TrimSpace(d.DocTypeCode)]
		if !ok {
			it.Reason = fmt.Sprintf("docType.code %q 不在 vn_vbpl 映射表（原文 docType %q）——转人工归类", d.DocTypeCode, d.DocType)
			rep.record(&rep.UnknownTypes, it, "skip_unknown_type")
			continue
		}
		// 生效日：EffFrom 非推断；否则 IssueDate 推断并声明；皆无不入库。
		eff := strings.TrimSpace(d.EffFrom)
		inferred := false
		if eff == "" {
			if v := strings.TrimSpace(d.IssueDate); v != "" {
				eff = v
				inferred = true
			}
		}
		if eff == "" {
			it.Reason = "生效日与公布日均缺失（不得推断造数）：" + fileBase
			rep.record(&rep.SkippedNoDate, it, "skip_no_date")
			continue
		}
		// 同批两件留证解析出同一 law_id：无法裁决谁真，fail-closed 逐条转人工
		//（先于库内查重：批内新撞不得被「已入库」掩盖成幂等跳过）。
		if first, dup := seen[lawID]; dup {
			it.Reason = fmt.Sprintf("law_id %s 与本批 %s 重复（无法裁决谁真）", lawID, first)
			rep.record(&rep.Conflicts, it, "conflict")
			continue
		}
		// 幂等：document 已有行 = 已入库。
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.record(nil, it, "skip_dup_db")
			continue
		}

		notes := fmt.Sprintf("vbpl.vn 详情页留证入库：PageID %s；docType 原文 %q（code %q）；DocGroup %q；生效状态 %q（code %q）；解析器 %s",
			pageID, d.DocType, d.DocTypeCode, d.DocGroup, d.EffStatusName, d.EffStatusCode, parse.ParserVersionVN)
		sourceURL := strings.TrimSpace(d.URL)
		if row, ok := idxRows[pageID]; ok {
			if row.url != "" {
				sourceURL = row.url
			}
			if sc := sliceScope[row.slice]; sc != "" {
				name := map[string]string{"central": "中央", "local": "地方"}[sc]
				notes += fmt.Sprintf("；中央/地方归属：%s（按 sitemap 切片 %d）", name, row.slice)
			}
		}
		if inferred {
			notes += "；生效日为公布日推断（页面未标注明确生效日，effective_date_inferred）"
		}
		if d.IsConsolidated {
			notes += "；本条目为合并文本（is consolidated）"
		}
		if d.EffTo != "" {
			notes += "；失效日照录：" + d.EffTo
		}
		rel, _ := filepath.Rel(dataDir, gzPath)
		notes += "；留证 " + rel

		hasArts := parse.VNDocHasArticles(d)
		var arts []parse.Article
		if hasArts {
			arts = d.Articles()
		}
		if o.DryRun {
			rep.Articles += len(arts)
			if !hasArts {
				rep.Articles++ // 全文即一节计 1 条（与实入库口径一致）
				rep.WholeText++
			}
			rep.record(nil, it, "dry_run")
			continue
		}
		res, err := im.Import(Request{
			DocID: lawID, LawID: lawID,
			LawName: d.Title, ShortName: "", Issuer: d.Agency,
			EffectLevel: level, VersionNo: eff,
			EffectiveDate: eff, EffectiveDateInferred: inferred,
			ExpireDate: d.EffTo, PublishDate: d.IssueDate,
			SourceURL: sourceURL, SourceType: vnSourceType,
			ConfirmStatus: "pending", Lang: "vie", Notes: notes,
			PDFPath:       gzPath,
			WholeTextMode: !hasArts,
			Articles:      arts,
			MDContent:     parse.VNDocMD(d),
			ParserVersion: parse.ParserVersionVN,
		})
		if err != nil {
			if strings.Contains(err.Error(), "doc_id 已存在") {
				rep.record(nil, it, "skip_dup_db")
				continue
			}
			it.Reason = fmt.Sprintf("导入失败已回滚: %v", err)
			rep.record(&rep.Failed, it, "failed")
			continue
		}
		seen[lawID] = fileBase
		rep.Imported++
		rep.Counts["ok"]++
		if hasArts {
			rep.Articles += len(res.ArticleIDs)
		} else {
			rep.Articles++
			rep.WholeText++
		}
	}
	return rep, nil
}

// vnFileID 留证文件名 <id>.html.gz → id。
func vnFileID(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".html.gz")
}

// vnGunzip 读 gzip 留证还原原文字节（正文只经 gzip——还原后不得再加工）。
func vnGunzip(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	b, err := io.ReadAll(io.LimitReader(zr, 64<<20))
	if err != nil {
		return nil, err
	}
	return b, nil
}
