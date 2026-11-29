package ingest

// hk.go 「香港法例」data.gov.hk DOJ/HKeL bulk 通道（docs/sources-hk.md §4-§7）。
// 来源：resource.data.one.gov.hk 的现行法律合并文本清单（zh-Hant、pointOfTime=c）
// 与四个 bulk zip（LEG 三段 + INSTRUMENTS；清单 DataSet 自带 fileSize/sha256，下载
// 必须核验）。zip 条目 = FileLocation + "\" + FileName（反斜杠路径；instruments 包
// 剥离 cap_ 前缀，实证 62/62 匹配，查找先精确后剥前缀双路）。XML 为 HKeL HKLM
// schema（根 ordinance/subLeg/lawDoc），条文边界来自 XML 结构，Articles 预置模式。
// 纪律与 govcn/twmoj 同源：默认离线（本命令不运行则绝不联网）、robots 前置
// fail-closed（该域无 robots.txt = 缺省允许；取证 sources-hk.md §4）、≥2s 礼貌限速、
// 主机锁死 resource.data.one.gov.hk（清单 URL 只取 path 重组基址，重定向逐跳复查）、
// 原始 zip 与解出 XML 均落 incoming/hk/ 留证、每次访问写 import_log、失败逐条如实。
// zip 内条目数 ≥ 清单版本数（实证 zip1 namelist 1634 > 清单命中 1366），一切以清单
// Chapter 为准，绝不按 zip namelist 入库。效力三级按来源清单 LegislationType 原样
// 映射（O→HK主法例 / S→HK附屬法例 / I→HK文件，docs/sources-hk.md §5 拍板；各法域
// 各自表述、原文照录，技术标识带 HK 前缀避撞既有取值）；生效日取清单版本日期
// （合并文本版本日，一律 Inferred 标注）；NoLongerInEffect/NotYetInEffect 照来源
// 标注进 Notes，不猜失效日、人工落判；一律 pending。

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// HKHost bulk 主机锁：仅此一站。清单 URL 的 host 不参与决策（只取 path 重组基址）。
const HKHost = "resource.data.one.gov.hk"

// HKBase 固定基址（测试经 Base 注入）。
const HKBase = "https://" + HKHost

// HKListPath 现行中文清单路径（zh-Hant、pointOfTime=c、legislationType=ALL；
// 取证 sources-hk.md §4：2026-11-29 实查 3,173 章 = O 840 + S 2271 + I 62）。
const HKListPath = "/doj/data/hkel_list_c_all_zh-Hant.json"

// hkMinIntervalFloor 本通道礼貌限速下限（不可绕过，同 govcn/tw ≥2s 纪律）。
const hkMinIntervalFloor = 2 * time.Second

// hkListMaxBytes 清单 JSON 上限（实采约 2MB，16MB 从严）。
const hkListMaxBytes = 16 << 20

// hkZipMaxBytes 单个 bulk zip 上限（实采最大 552MB，768MB 从严；超限即失败不截断入库）。
const hkZipMaxBytes = 768 << 20

// hkXMLMaxBytes zip 内单条 XML 上限（样本 cap1 约 237KB，64MB 从严）。
const hkXMLMaxBytes = 64 << 20

// HKParserVersion HKLM XML 解析器版本（进入 document.parser_version，口径同 TW/EU）。
const HKParserVersion = "hklm1-0.1"

// HKListEvidence 清单留证文件名（相对 incoming/hk/）。
const HKListEvidence = "list_c_zh-Hant.json"

var (
	// hkCapPattern capNo 合法形态（实查全库仅数字+大写字母；docID 小写化后实证无碰撞）。
	hkCapPattern = regexp.MustCompile(`^[0-9A-Z]+$`)
	// hkDatePattern 版本日期时间形态 YYYY-MM-DDTHH:MM:SS（取日期部分）。
	hkDatePattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})T`)
	// hkDigitsPattern 从 num 文本提取数字标号（"1."→1）。
	hkDigitsPattern = regexp.MustCompile(`\d+`)
	// hkWSRe 折叠空白（含全角空格与不换行空格）。
	hkWSRe = regexp.MustCompile(`[\s\x{00a0}\x{3000}]+`)
)

// HKDocID capNo → doc_id（hk_cap<capNo 小写>，照 tw_ 先例）；形态不符返回空串。
func HKDocID(capNo string) string {
	capNo = strings.TrimSpace(capNo)
	if !hkCapPattern.MatchString(capNo) {
		return ""
	}
	return "hk_cap" + strings.ToLower(capNo)
}

// HKResolveCap 接受 capNo（"1"/"1A"/"A1"）、cap1、hk_cap1 三种形态，归一化为大写 capNo。
func HKResolveCap(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "hk_cap")
	s = strings.TrimPrefix(strings.ToLower(s), "cap")
	s = strings.ToUpper(s)
	if hkCapPattern.MatchString(s) {
		return s
	}
	return ""
}

// HKLevel 效力三级映射（docs/sources-hk.md §5 拍板；枚举外 fail-closed 返回空）。
func HKLevel(legislationType string) string {
	switch legislationType {
	case "O":
		return "HK主法例"
	case "S":
		return "HK附屬法例"
	case "I":
		return "HK文件"
	default:
		return ""
	}
}

// ---- 清单结构（字段名照来源 JSON，未用字段不收）----

// HKListFile data.gov.hk DOJ/HKeL 现行清单顶层。
type HKListFile struct {
	UpdatedDateTime string      `json:"UpdatedDateTime"`
	Lang            string      `json:"lang"`
	PointOfTime     string      `json:"pointOfTime"`
	LegislationType string      `json:"legislationType"`
	DataSet         []HKDataSet `json:"DataSet"`
	Chapter         []HKChapter `json:"Chapter"`
}

// HKDataSet 清单 DataSet 元素：来源 JSON 里字段再包一层 DataResource 对象。
type HKDataSet struct {
	DataResource HKDataSetEntry `json:"DataResource"`
}

// HKDataSetEntry bulk 包条目（fileSize/sha256 为来源自署核验值，sha256 大写 hex）。
type HKDataSetEntry struct {
	URL             string `json:"url"`
	LegislationType string `json:"LegislationType"`
	FileSize        int64  `json:"fileSize"`
	SHA256          string `json:"sha256"`
}

// HKChapter 一章（实查每章恰一个 Version = 现行合并文本；多版本 = 格式变更嫌疑，fail-closed）。
type HKChapter struct {
	CapNo                          string      `json:"CapNo"`
	CapNoDisplay                   string      `json:"CapNoDisplay"`
	ChapterTitleTraditionalChinese string      `json:"ChapterTitleTraditionalChinese"`
	LegislationType                string      `json:"LegislationType"`
	Version                        []HKVersion `json:"Version"`
}

// HKVersion 章内版本（DataResourceUrl 指向 bulk zip；FileLocation/FileName 为 zip 内路径）。
type HKVersion struct {
	VersionDate     HKVersionDate `json:"VersionDate"`
	DataResourceURL string        `json:"DataResourceUrl"`
	FileLocation    string        `json:"FileLocation"`
	FileName        string        `json:"FileName"`
	Web             string        `json:"Web"`
}

type HKVersionDate struct {
	StatusCategory string `json:"statusCategory"`
	Value          string `json:"value"`
}

// LoadHKList 解析并核验清单：只接受 lang=zh-Hant、pointOfTime=c、legislationType=ALL、
// 非空 Chapter 且每章恰一个 Version；任何漂移都 fail-closed（本期口径 = 现行中文清单）。
func LoadHKList(raw []byte) (*HKListFile, error) {
	var l HKListFile
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, fmt.Errorf("清单 JSON 解析失败: %w", err)
	}
	if l.Lang != "zh-Hant" || l.PointOfTime != "c" || l.LegislationType != "ALL" {
		return nil, fmt.Errorf("清单口径漂移（要求 lang=zh-Hant、pointOfTime=c、legislationType=ALL，实际 %q/%q/%q）——本通道口径见 sources-hk.md §5",
			l.Lang, l.PointOfTime, l.LegislationType)
	}
	if len(l.Chapter) == 0 {
		return nil, fmt.Errorf("清单 Chapter 为空——格式变更嫌疑，拒绝产出「看起来成功」的空清单")
	}
	for _, c := range l.Chapter {
		if len(c.Version) != 1 {
			return nil, fmt.Errorf("cap %s 的 Version 数为 %d（本期口径要求恰 1 个现行合并文本；版本史 p 通道后置，见 sources-hk.md §5）",
				c.CapNo, len(c.Version))
		}
	}
	return &l, nil
}

func hkListEvidencePath(dataDir string) string {
	return filepath.Join(dataDir, "incoming", "hk", HKListEvidence)
}

// LoadHKListFile 读留证清单（缺失 = 提示先跑 -bulk，本命令不联网）。
func LoadHKListFile(dataDir string) (*HKListFile, error) {
	raw, err := os.ReadFile(hkListEvidencePath(dataDir))
	if err != nil {
		return nil, fmt.Errorf("读取清单留证失败: %w（先跑 openlaw-hk -bulk，本命令不联网）", err)
	}
	return LoadHKList(raw)
}

// ---- bulk 下载通道 ----

// HKBulk DOJ/HKeL bulk 客户端。Force=true 时忽略留证重新下载（默认留证即复用）。
type HKBulk struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration // 请求间礼貌限速；低于 2s 一律按 2s
	Base        string        // 空 = HKBase（仅测试注入 httptest）
	Force       bool
	robots      *RobotsCache
	lastFetch   time.Time
}

func (h *HKBulk) base() string {
	if h.Base != "" {
		return strings.TrimRight(h.Base, "/")
	}
	return HKBase
}

// host 主机锁取值：Base 注入时锁注入地址，否则锁 HKHost。
func (h *HKBulk) host() string {
	if h.Base != "" {
		if u, err := url.Parse(h.Base); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	return HKHost
}

func (h *HKBulk) interval() time.Duration {
	if h.MinInterval < hkMinIntervalFloor {
		return hkMinIntervalFloor
	}
	return h.MinInterval
}

// endpointFrom 把来源 URL 重组为锁定基址 + 原 path（清单 URL 的 host 一律不信任）。
func (h *HKBulk) endpointFrom(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return "", fmt.Errorf("来源 URL 形态异常: %q", raw)
	}
	return h.base() + u.EscapedPath(), nil
}

func (h *HKBulk) wait(ctx context.Context) error {
	if d := h.interval() - time.Since(h.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d):
		}
	}
	h.lastFetch = time.Now()
	return nil
}

// client 与 govcn/twmoj 一致：重定向逐跳复查主机锁，上限 4 跳。
func (h *HKBulk) client(pol FetchPolicy) *http.Client {
	return &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol), CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return fmt.Errorf("重定向次数过多")
		}
		if hh := req.URL.Hostname(); hh != h.host() {
			return fmt.Errorf("重定向离开允许主机（%s），拒绝: %s", h.host(), req.URL.Host)
		}
		return nil
	}}
}

// fetchToFile GET 到 dst（tmp+rename 原子落盘），返回 (状态, 落盘 sha256, 字节数, content-type, 错误)。
// maxBytes 超限即失败（不截断入库）；错误如实由调用方写 import_log。
func (h *HKBulk) fetchToFile(ctx context.Context, pol FetchPolicy, endpoint, dst string, maxBytes int64) (int, string, int64, string, error) {
	if pol.Timeout == 0 {
		pol.Timeout = 300 * time.Second
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, "", 0, "", err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	resp, err := h.client(pol).Do(req)
	if err != nil {
		return 0, "", 0, "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != http.StatusOK {
		trunc, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return resp.StatusCode, "", 0, ct, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(trunc)))
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return resp.StatusCode, "", 0, ct, err
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return resp.StatusCode, "", 0, ct, err
	}
	hasher := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(resp.Body, maxBytes+1))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp)
		return resp.StatusCode, "", n, ct, fmt.Errorf("下载中断: %w", err)
	}
	if n > maxBytes {
		os.Remove(tmp)
		return resp.StatusCode, hex.EncodeToString(hasher.Sum(nil)), n, ct, fmt.Errorf("响应超过 %d 字节上限（实际 %d）", maxBytes, n)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return resp.StatusCode, "", n, ct, fmt.Errorf("落盘失败: %w", err)
	}
	return resp.StatusCode, hex.EncodeToString(hasher.Sum(nil)), n, ct, nil
}

// fileSHA256 留证复读核验用。
func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hh := sha256.New()
	if _, err := io.Copy(hh, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hh.Sum(nil)), nil
}

// logFetch 每次访问进 import_log（与 govcn/twmoj 同一留痕口径；document 未入库 doc_id 置 NULL）。
func (h *HKBulk) logFetch(endpoint, result, reason string, status int, sha string, size int64, contentType string) {
	if h.DB == nil {
		return
	}
	_, _ = h.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,NULL,?,?,?,?,?,?,?)`,
		endpoint, size, nullable(sha), status, nullable(contentType), result,
		"[hk-bulk] "+reason, time.Now().UTC().Format(time.RFC3339))
}

// HKListResult 清单留证结果。
type HKListResult struct {
	URL            string         `json:"url"`
	RawPath        string         `json:"raw_path"`
	SHA256         string         `json:"sha256"`
	Size           int64          `json:"size"`
	Chapters       int            `json:"chapters"`
	Updated        string         `json:"updated"`
	CountsByType   map[string]int `json:"counts_by_type"`
	CountsByStatus map[string]int `json:"counts_by_status"`
	FromCache      bool           `json:"from_cache"`
	FetchedAt      string         `json:"fetched_at"`
}

// FetchList 拉清单并留证 incoming/hk/list_c_zh-Hant.json。留证存在即复用（不请求、不写日志）；
// 留证解析失败如实报错（-force 重拉），绝不静默降级。
func (h *HKBulk) FetchList(ctx context.Context) (*HKListResult, error) {
	endpoint := h.base() + HKListPath
	dst := hkListEvidencePath(h.DataDir)
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 && !h.Force {
		raw, err := os.ReadFile(dst)
		if err != nil {
			return nil, fmt.Errorf("留证复读失败: %w", err)
		}
		l, err := LoadHKList(raw)
		if err != nil {
			return nil, fmt.Errorf("留证清单不可用（%v；可 -force 重拉）", err)
		}
		sum, err := fileSHA256(dst)
		if err != nil {
			return nil, err
		}
		return h.listResult(l, dst, sum, st.Size(), true), nil
	}
	pol := h.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 60 * time.Second
	}
	if h.robots == nil {
		h.robots = NewRobotsCache(pol)
	}
	if err := h.wait(ctx); err != nil {
		return nil, err
	}
	if ok, why := h.robots.Allowed(ctx, endpoint); !ok {
		h.logFetch(endpoint, "failed", "robots 策略拒绝: "+why, 0, "", 0, "application/json")
		return nil, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	status, sha, size, ct, err := h.fetchToFile(ctx, pol, endpoint, dst, hkListMaxBytes)
	if err != nil {
		h.logFetch(endpoint, "failed", err.Error(), status, sha, size, ct)
		return nil, err
	}
	raw, err := os.ReadFile(dst)
	if err != nil {
		h.logFetch(endpoint, "failed", "留证复读失败: "+err.Error(), status, sha, size, ct)
		return nil, err
	}
	l, err := LoadHKList(raw)
	if err != nil {
		h.logFetch(endpoint, "failed", err.Error(), status, sha, size, ct)
		return nil, fmt.Errorf("清单已下载但口径/格式核验失败: %w", err)
	}
	h.logFetch(endpoint, "success", fmt.Sprintf("清单 %d 章（UpdatedDateTime %s）", len(l.Chapter), l.UpdatedDateTime),
		status, sha, size, ct)
	return h.listResult(l, dst, sha, size, false), nil
}

func (h *HKBulk) listResult(l *HKListFile, dst, sha string, size int64, fromCache bool) *HKListResult {
	rel, _ := filepath.Rel(h.DataDir, dst)
	byType, byStatus := map[string]int{}, map[string]int{}
	for _, c := range l.Chapter {
		byType[c.LegislationType]++
		byStatus[c.Version[0].VersionDate.StatusCategory]++
	}
	return &HKListResult{URL: h.base() + HKListPath, RawPath: rel, SHA256: sha, Size: size,
		Chapters: len(l.Chapter), Updated: l.UpdatedDateTime,
		CountsByType: byType, CountsByStatus: byStatus,
		FromCache: fromCache, FetchedAt: time.Now().UTC().Format(time.RFC3339)}
}

// HKBulkFile 单个 bulk 包的下载/复用结果。
type HKBulkFile struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Status string `json:"status"` // downloaded/from_cache/failed
	Reason string `json:"reason,omitempty"`
}

// HKBulkReport bulk 汇总。Failed 逐条如实列出；ctx 取消 = partial 如实保留已下文件。
type HKBulkReport struct {
	Total      int          `json:"total"`
	Downloaded int          `json:"downloaded"`
	FromCache  int          `json:"from_cache"`
	Bytes      int64        `json:"bytes"`
	Cancelled  int          `json:"cancelled"`
	Failed     []HKBulkFile `json:"failed"`
	Partial    bool         `json:"partial"`
	Files      []HKBulkFile `json:"files"`
}

// FetchBulks 按留证清单 DataSet 下载 bulk zip。核验 = 来源自署 sha256（大小写不敏感）+
// 大小；留证存在且核验通过即复用，不命中重下载。限速 + robots + 主机锁 + 大小上限，
// 全部 fail-closed；单包失败不停摆，逐条如实。清单留证缺失时先自动拉清单（同一次
// 显式 -bulk 触发内，不算自动联网）。
func (h *HKBulk) FetchBulks(ctx context.Context) (*HKBulkReport, error) {
	raw, err := os.ReadFile(hkListEvidencePath(h.DataDir))
	if err != nil {
		if _, err := h.FetchList(ctx); err != nil {
			return nil, err
		}
		raw, err = os.ReadFile(hkListEvidencePath(h.DataDir))
		if err != nil {
			return nil, err
		}
	}
	l, err := LoadHKList(raw)
	if err != nil {
		return nil, err
	}
	rep := &HKBulkReport{Failed: []HKBulkFile{}}
	pol := h.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 600 * time.Second
	}
	if h.robots == nil {
		h.robots = NewRobotsCache(pol)
	}
	for i, entry := range l.DataSet {
		ds := entry.DataResource
		if ctx.Err() != nil {
			rep.Cancelled = len(l.DataSet) - i
			rep.Partial = true
			return rep, ctx.Err()
		}
		rep.Total++
		endpoint, err := h.endpointFrom(ds.URL)
		if err != nil {
			rep.Failed = append(rep.Failed, HKBulkFile{URL: ds.URL, Status: "failed", Reason: err.Error()})
			rep.Partial = true
			continue
		}
		name := path.Base(endpoint)
		dst := filepath.Join(h.DataDir, "incoming", "hk", name)
		rel, _ := filepath.Rel(h.DataDir, dst)
		if !h.Force {
			if sha, err := fileSHA256(dst); err == nil && strings.EqualFold(sha, ds.SHA256) && !strings.EqualFold(sha, "") {
				st, _ := os.Stat(dst)
				rep.Files = append(rep.Files, HKBulkFile{Name: name, URL: endpoint, Path: rel,
					Size: st.Size(), SHA256: sha, Status: "from_cache"})
				rep.FromCache++
				rep.Bytes += st.Size()
				continue
			}
		}
		if ok, why := h.robots.Allowed(ctx, endpoint); !ok {
			h.logFetch(endpoint, "failed", "robots 策略拒绝: "+why, 0, "", 0, "application/zip")
			rep.Failed = append(rep.Failed, HKBulkFile{Name: name, URL: endpoint, Path: rel, Status: "failed",
				Reason: "robots 策略拒绝: " + why})
			rep.Partial = true
			continue
		}
		if err := h.wait(ctx); err != nil {
			rep.Cancelled = len(l.DataSet) - i
			rep.Partial = true
			return rep, err
		}
		status, sha, size, ct, err := h.fetchToFile(ctx, pol, endpoint, dst, hkZipMaxBytes)
		if err != nil {
			h.logFetch(endpoint, "failed", err.Error(), status, sha, size, ct)
			rep.Failed = append(rep.Failed, HKBulkFile{Name: name, URL: endpoint, Path: rel,
				Size: size, SHA256: sha, Status: "failed", Reason: err.Error()})
			rep.Partial = true
			continue
		}
		if !strings.EqualFold(sha, ds.SHA256) || size != ds.FileSize {
			// 核验不过 = 实际数据与清单自署不符：如实失败并删除落盘，绝不入库可疑包。
			os.Remove(dst)
			h.logFetch(endpoint, "failed",
				fmt.Sprintf("sha256/大小核验不过（清单自署 %s/%d，实际 %s/%d）", ds.SHA256, ds.FileSize, sha, size),
				status, sha, size, ct)
			rep.Failed = append(rep.Failed, HKBulkFile{Name: name, URL: endpoint, Path: "",
				Size: size, SHA256: sha, Status: "failed", Reason: "sha256/大小核验不过（已删除下载文件）"})
			rep.Partial = true
			continue
		}
		h.logFetch(endpoint, "success", fmt.Sprintf("bulk 包 %d 字节，sha256 核验通过", size), status, sha, size, ct)
		rep.Files = append(rep.Files, HKBulkFile{Name: name, URL: endpoint, Path: rel,
			Size: size, SHA256: sha, Status: "downloaded"})
		rep.Downloaded++
		rep.Bytes += size
	}
	return rep, nil
}

// ---- XML 解析（HKeL HKLM schema，http://www.xml.gov.hk/schemas/hklm/1.0）----

// HKChapterText 一章 XML 的解析产出。条文边界来自 XML 结构（section→「第N條」、
// schedule→「附表N」）；editorialNote/commencementNote/referenceNote 按 §5 拍板丢弃，
// sourceNote/ref 保留文本，table 转行。
type HKChapterText struct {
	Root       string // ordinance / subLeg / lawDoc / resolution
	DocName    string
	DocType    string
	DocNumber  string
	DocStatus  string // 如 "In effect"（与清单 statusCategory 是两个来源，冲突照录不裁决）
	Identifier string // dc:identifier，如 /hk/cap1!zh-Hant-HK
	DCDate     string // dc:date，如 2026-07-31
	Publisher  string
	LongTitle  string
	Articles   []parse.Article
	DupNos     []string // 章内重复条文号按出现顺序补注（N）的原样记录（兜底，理论应为空）
	Markdown   string
}

const hkNS = "http://www.xml.gov.hk/schemas/hklm/1.0"
const hkDCNS = "http://purl.org/dc/elements/1.1/"

type hkCtx struct {
	inMeta    bool
	inArticle bool
	inPart    bool
	sch       string // 附表编号（正文为空）；附表内 section 的作用域标号用
}

// ParseHKChapterXML 解析一章 HKLM XML。根元素必须为 ordinance/subLeg/lawDoc/resolution
// （resolution 为实查发现第四根：LEG 包内决议类章节，同一 schema 结构，照原样收录）。
func ParseHKChapterXML(raw []byte) (*HKChapterText, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	w := &hkWalker{dec: dec, p: &HKChapterText{}}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil, fmt.Errorf("XML 为空")
		}
		if err != nil {
			return nil, fmt.Errorf("XML 解析失败: %w", err)
		}
		if st, ok := tok.(xml.StartElement); ok {
			switch st.Name.Local {
			case "ordinance", "subLeg", "lawDoc", "resolution":
				w.p.Root = st.Name.Local
			default:
				return nil, fmt.Errorf("根元素非 HKLM 文书（%s）", st.Name.Local)
			}
			if err := w.children(hkCtx{}); err != nil {
				return nil, err
			}
			w.flushArticle()
			w.p.Markdown = strings.TrimSpace(w.md.String())
			return w.p, nil
		}
	}
}

type hkWalker struct {
	dec *xml.Decoder
	p   *HKChapterText
	md  strings.Builder
	// 章内条文号出现次数（flushArticle 兜底查重）
	artSeen map[string]int
	// 当前条目状态
	art    *strings.Builder
	artNo  string
	hasArt bool
}

func (w *hkWalker) children(ctx hkCtx) error {
	for {
		tok, err := w.dec.Token()
		if err == io.EOF {
			return fmt.Errorf("XML 提前结束")
		}
		if err != nil {
			return fmt.Errorf("XML 解析失败: %w", err)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			if err := w.element(tk, ctx); err != nil {
				return err
			}
		case xml.EndElement:
			return nil
		case xml.CharData:
			if !ctx.inMeta {
				w.inline(string(tk))
			}
		}
	}
}

// drain 丢弃当前元素剩余子树（编辑性注记按 §5 拍板不入库）。
func (w *hkWalker) drain() error {
	depth := 1
	for depth > 0 {
		tok, err := w.dec.Token()
		if err == io.EOF {
			return fmt.Errorf("XML 提前结束")
		}
		if err != nil {
			return fmt.Errorf("XML 解析失败: %w", err)
		}
		switch tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
	}
	return nil
}

// textOnly 收当前元素剩余全部文本（不改变条目状态之外的输出；临时接管文本收集）。
func (w *hkWalker) textOnly() (string, error) {
	var b strings.Builder
	saveArt := w.art
	w.art = &b
	err := w.children(hkCtx{inArticle: true})
	text := hkTrim(b.String())
	w.art = saveArt
	return text, err
}

func attrOf(st xml.StartElement, k string) string {
	for _, a := range st.Attr {
		if a.Name.Local == k {
			return a.Value
		}
	}
	return ""
}

func (w *hkWalker) element(st xml.StartElement, ctx hkCtx) error {
	name, ns := st.Name.Local, st.Name.Space
	// dc:* 元数据（只出现在 meta 内）。
	if ns == hkDCNS {
		if !ctx.inMeta {
			return w.drain()
		}
		t, err := w.textOnly()
		if err != nil {
			return err
		}
		switch name {
		case "identifier":
			w.p.Identifier = t
		case "date":
			w.p.DCDate = t
		case "publisher":
			w.p.Publisher = t
		}
		return nil
	}
	if ctx.inMeta {
		t, err := w.textOnly()
		if err != nil {
			return err
		}
		switch name {
		case "docName":
			w.p.DocName = t
		case "docType":
			w.p.DocType = t
		case "docNumber":
			w.p.DocNumber = t
		case "docStatus":
			w.p.DocStatus = t
		}
		return nil
	}
	switch name {
	case "meta":
		return w.children(hkCtx{inMeta: true})
	case "editorialNote", "commencementNote", "referenceNote":
		return w.drain() // 编辑/版本注记不入库（sources-hk.md §5 拍板）
	case "longTitle", "docTitle", "enactingFormula":
		t, err := w.textOnly()
		if err != nil {
			return err
		}
		if name == "longTitle" {
			w.p.LongTitle = t
		}
		w.mdLine(t)
		return nil
	case "part":
		return w.children(hkCtx{inPart: true, sch: ctx.sch})
	case "num":
		if ctx.inPart && !ctx.inArticle {
			t, err := w.textOnly()
			if err != nil {
				return err
			}
			w.md.WriteString(" " + hkTrim(t))
			if hkTrim(t) != "" {
				w.md.WriteString("\n")
			}
			return nil
		}
		return w.children(ctx) // 条目体内的 num 文本（"(1)" 等）随正文保留
	case "heading", "crossHeading":
		t, err := w.textOnly()
		if err != nil {
			return err
		}
		if ctx.inArticle {
			w.artLine(t)
		} else {
			w.mdLine(t)
		}
		return nil
	case "section", "schedule":
		return w.beginArticle(st, ctx)
	case "table":
		return w.table(ctx)
	case "sourceNote":
		t, err := w.textOnly()
		if err != nil {
			return err
		}
		if ctx.inArticle {
			w.artLine("【源注】" + t)
		} else {
			w.mdLine("【源注】" + t)
		}
		return nil
	default:
		if ns != hkNS && ns != "" {
			return w.drain()
		}
		return w.children(ctx)
	}
}

// beginArticle section/schedule → 一个条目。正文 section 标号优先级：name 属性（s12）→
// num/@value → num 文本剥数字；附表内 section 只认印刷 num（name 属性不参与），并按
// 原文引用样式作用域标号「附表X第N條」——附表内编号逐表重新起算，裸「第N條」必与正文
// 相撞（实查入库 644 章失败即此因）。附表内无印刷编号的 section（含 s0 分节 marker 节）
// 属附表正文，内容并入当前开着的条目，不开新条目。正文 name="s0" 是电子稿结构 marker，
// 不参与标号（第0條 只能来自印刷 num；实查 123n 即此伪号）：该节为空则不出条目，
// 有内容则按皆缺原则落空号条目（实查 116b 决议 leadIn 即此）。皆缺 = 无编号条目（如实空
// article_no，不臆造「第X條」）。头部 num/heading 先缓冲，确定编号后再开条目并落标题行。
func (w *hkWalker) beginArticle(st xml.StartElement, ctx hkCtx) error {
	kind := st.Name.Local
	label := ""
	s0Marker := false // 正文 name="s0" 结构 marker（见上注）
	if nameAttr := attrOf(st, "name"); nameAttr != "" {
		switch {
		case kind == "schedule":
			label = strings.TrimPrefix(nameAttr, "sch")
		case kind == "section" && ctx.sch == "":
			if nameAttr == "s0" {
				s0Marker = true
			} else if v := strings.TrimPrefix(nameAttr, "s"); v != nameAttr {
				label = v
			}
		}
	}
	// fold：附表内未编号 section 待并入；印刷 num 一旦出现即转正开条目。
	fold := kind == "section" && ctx.sch != ""
	var heads []string
	inHead := true
	for {
		tok, err := w.dec.Token()
		if err == io.EOF {
			return fmt.Errorf("XML 提前结束")
		}
		if err != nil {
			return fmt.Errorf("XML 解析失败: %w", err)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			if inHead && tk.Name.Local == "num" {
				if label == "" {
					if v := attrOf(tk, "value"); v != "" {
						label = v
						// 取属性也得把 num 子树读完，否则流停在节内、父循环错位。
						if err := w.drain(); err != nil {
							return err
						}
					} else {
						t, err := w.textOnly()
						if err != nil {
							return err
						}
						if d := hkDigitsPattern.FindString(t); d != "" {
							label = d
						} else {
							label = hkTrim(t)
						}
					}
				} else {
					if err := w.drain(); err != nil {
						return err
					}
				}
				continue
			}
			if inHead && tk.Name.Local == "heading" {
				t, err := w.textOnly()
				if err != nil {
					return err
				}
				if t != "" {
					heads = append(heads, t)
				}
				inHead = false
				continue
			}
			// 子层作用域：schedule 把自己的编号（此时已定）向下传；section 沿用外层。
			childSch := ctx.sch
			if kind == "schedule" {
				childSch = label
			}
			// 头部结束：附表内未编号 section 并入当前条目；否则开条目，回放缓冲标题。
			if fold && label == "" {
				for _, h := range heads {
					w.artLine(h)
				}
				if err := w.element(tk, hkCtx{inArticle: true, sch: childSch}); err != nil {
					return err
				}
				return w.children(hkCtx{inArticle: true, sch: childSch})
			}
			w.startArticle(hkArticleNo(kind, label, ctx.sch), heads)
			if err := w.element(tk, hkCtx{inArticle: true, sch: childSch}); err != nil {
				return err
			}
			return w.children(hkCtx{inArticle: true, sch: childSch})
		case xml.EndElement:
			if fold && label == "" {
				for _, h := range heads {
					w.artLine(h) // 带标题的空分节：标题并入当前条目
				}
				return nil
			}
			if s0Marker && label == "" {
				for _, h := range heads {
					w.artLine(h) // 空的 s0 结构 marker 节：出版电子稿无此条，标题并入当前条目
				}
				return nil
			}
			w.startArticle(hkArticleNo(kind, label, ctx.sch), heads) // 空 section/schedule 也如实开条目（体为空）
			return nil
		case xml.CharData:
			// 头部空白忽略。
		}
	}
}

// hkArticleNo 条目编号：schedule→原文印刷样式「附表N」；附表内 section→「附表X第N條」；
// 正文 section→「第N條」；无编号 = 空。
func hkArticleNo(kind, label, sch string) string {
	switch {
	case kind == "schedule":
		return "附表" + label
	case sch != "":
		return "附表" + sch + "第" + label + "條"
	case label != "":
		return "第" + label + "條"
	}
	return ""
}

func (w *hkWalker) startArticle(no string, heads []string) {
	w.flushArticle()
	var b strings.Builder
	w.art, w.artNo, w.hasArt = &b, no, true
	if no != "" {
		w.md.WriteString("\n\n## " + no + "\n")
	} else if len(heads) > 0 {
		w.md.WriteString("\n\n## " + heads[0] + "\n")
	} else {
		w.md.WriteString("\n\n## \n")
	}
	for _, h := range heads {
		w.artLine(h)
	}
}

// inline 把文本并入当前条目与 md（条目外语境丢弃，头部/注记经 textOnly 另行处理）。
func (w *hkWalker) inline(s string) {
	if w.art == nil {
		return
	}
	s = hkTrim(s)
	if s == "" {
		return
	}
	for _, b := range []*strings.Builder{w.art, &w.md} {
		if b.Len() > 0 {
			last := b.String()[b.Len()-1]
			if last != ' ' && last != '\n' {
				b.WriteByte(' ')
			}
		}
		b.WriteString(s)
	}
}

// artLine 起新段（同时进条目与 md）。
func (w *hkWalker) artLine(s string) {
	s = hkTrim(s)
	if s == "" {
		return
	}
	if w.art != nil {
		if w.art.Len() > 0 {
			w.art.WriteString("\n\n")
		}
		w.art.WriteString(s)
	}
	if w.md.Len() > 0 {
		w.md.WriteString("\n\n")
	}
	w.md.WriteString(s)
}

// mdLine 条目外语境起新行。
func (w *hkWalker) mdLine(s string) {
	s = hkTrim(s)
	if s == "" {
		return
	}
	if w.md.Len() > 0 {
		w.md.WriteString("\n\n")
	}
	w.md.WriteString(s)
}

// table 转行（§5 拍板）：单元格以「 | 」连接，不还原版式。
func (w *hkWalker) table(ctx hkCtx) error {
	for {
		tok, err := w.dec.Token()
		if err == io.EOF {
			return fmt.Errorf("XML 提前结束")
		}
		if err != nil {
			return fmt.Errorf("XML 解析失败: %w", err)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			n := tk.Name.Local
			if n == "row" || n == "tr" || n == "tableRow" {
				cells, err := w.rowCells(n)
				if err != nil {
					return err
				}
				line := strings.Join(cells, " | ")
				if ctx.inArticle {
					w.artLine(line)
				} else {
					w.mdLine(line)
				}
			} else if n != "table" {
				if err := w.drain(); err != nil {
					return err
				}
			}
		case xml.EndElement:
			if tk.Name.Local == "table" {
				return nil
			}
		}
	}
}

func (w *hkWalker) rowCells(end string) ([]string, error) {
	var cells []string
	for {
		tok, err := w.dec.Token()
		if err == io.EOF {
			return nil, fmt.Errorf("XML 提前结束")
		}
		if err != nil {
			return nil, fmt.Errorf("XML 解析失败: %w", err)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			n := tk.Name.Local
			if n == "cell" || n == "entry" || n == "td" {
				t, err := w.textOnly()
				if err != nil {
					return nil, err
				}
				cells = append(cells, t)
			} else if n == end {
				return nil, fmt.Errorf("XML 表格形态异常（行嵌套）")
			} else if err := w.drain(); err != nil {
				return nil, err
			}
		case xml.EndElement:
			if tk.Name.Local == end {
				return cells, nil
			}
		}
	}
}

func (w *hkWalker) flushArticle() {
	if !w.hasArt {
		return
	}
	content := strings.TrimSpace(w.art.String())
	no := w.artNo
	// 兜底：章内同号（含多个空号）会撞 UNIQUE(version_id, article_no)，按出现顺序
	// 补注「（N）」原样保留，并记入 DupNos 供 notes 如实披露。作用域标号后应为空转。
	if w.artSeen == nil {
		w.artSeen = map[string]int{}
	}
	w.artSeen[no]++
	if k := w.artSeen[no]; k > 1 {
		if no == "" {
			no = "（未编号 " + fmt.Sprintf("%d", k) + "）"
		} else {
			no += "（" + fmt.Sprintf("%d", k) + "）"
		}
		w.p.DupNos = append(w.p.DupNos, no)
	}
	w.p.Articles = append(w.p.Articles, parse.Article{No: no, Content: content})
	w.art, w.artNo, w.hasArt = nil, "", false
}

// hkTrim 折叠空白串为单空格并去首尾。
func hkTrim(s string) string {
	return strings.TrimSpace(hkWSRe.ReplaceAllString(s, " "))
}

// ---- 解析入库 ----

// HKIngestOptions 入库选项（全程离线：只读留证清单与 zip）。
type HKIngestOptions struct {
	Cap    string   // 单条模式：capNo / cap1 / hk_cap1；留空 = 批量
	Caps   []string // 批量模式预载 cap 列表；非空优先
	Limit  int      // 最多处理条数（0 = 全部）
	DryRun bool     // 只解析计数不入库
}

// HKIngestItem 单条结果（逐条如实列出，不静默丢弃）。
type HKIngestItem struct {
	Cap      string `json:"cap"`
	DocID    string `json:"doc_id"`
	Status   string `json:"status"` // ok_inferred/dry_run/skip_dup_db/skip_no_evidence/skip_no_zip/skip_no_entry/skip_no_date/skip_no_meta/failed
	Reason   string `json:"reason,omitempty"`
	Level    string `json:"level,omitempty"`
	Articles int    `json:"articles,omitempty"`
}

// HKIngestReport 批量入库报告。
type HKIngestReport struct {
	ListUpdated string         `json:"list_updated"`
	Chapters    int            `json:"chapters"`
	Total       int            `json:"total"`
	Counts      map[string]int `json:"counts"`
	Items       []HKIngestItem `json:"items"`
}

func (r *HKIngestReport) add(it HKIngestItem) {
	r.Items = append(r.Items, it)
	r.Total++
	if r.Counts == nil {
		r.Counts = map[string]int{}
	}
	r.Counts[it.Status]++
}

// hkZipCache 打开一次 zip、按条目名索引；条目查找先精确后剥 cap_ 前缀
// （instruments 包实证剥离，sources-hk.md §4）。
type hkZipCache struct {
	path    string
	f       *os.File // zip.Reader 惰性读取，句柄必须存活到缓存销毁
	r       *zip.Reader
	byName  map[string]*zip.File
	openErr error
}

func (z *hkZipCache) close() {
	if z.f != nil {
		z.f.Close()
		z.f = nil
	}
}

func openHKZip(p string) *hkZipCache {
	z := &hkZipCache{path: p}
	f, err := os.Open(p)
	if err != nil {
		z.openErr = err
		return z
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		z.openErr = err
		return z
	}
	r, err := zip.NewReader(f, st.Size())
	if err != nil {
		f.Close()
		z.openErr = err
		return z
	}
	z.f, z.r = f, r
	z.byName = make(map[string]*zip.File, len(r.File))
	for _, file := range r.File {
		z.byName[file.Name] = file
	}
	return z
}

// find 双路解析条目名：精确 FileLocation\FileName，再剥 cap_ 前缀。
func (z *hkZipCache) find(location, fileName string) *zip.File {
	if z.openErr != nil {
		return nil
	}
	if f, ok := z.byName[location+`\`+fileName]; ok {
		return f
	}
	loc := strings.TrimPrefix(location, "cap_")
	fn := strings.TrimPrefix(fileName, "cap_")
	if f, ok := z.byName[loc+`\`+fn]; ok {
		return f
	}
	return nil
}

func hkZipNameFromURL(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Path != "" {
		return path.Base(u.Path)
	}
	return path.Base(raw)
}

// hkStatusNote 状态标注（statusCategory 与 docStatus 是两个来源并列照录，冲突不裁决；
// NoLongerInEffect 不猜失效日）。
func hkStatusNote(statusCategory string) string {
	switch statusCategory {
	case "InEffect":
		return "来源 statusCategory「InEffect」（現行有效）"
	case "NoLongerInEffect":
		return "来源 statusCategory「NoLongerInEffect」（已不再有效）；来源未标注失效日期，不猜 expire_date，人工落判"
	case "NotYetInEffect":
		return "来源 statusCategory「NotYetInEffect」（尚未生效）"
	default:
		return fmt.Sprintf("来源 statusCategory「%s」照录", statusCategory)
	}
}

// RunHKIngest 解析留证 bulk 包并入库。绝不联网；幂等（doc_id 已在库 = skip_dup_db）；
// 一律 pending；条目级失败不影响其余（逐条如实）。zip 缺失/条目缺失/日期不可解析
// 都 fail-closed 转对应状态，不产出假成功。
func RunHKIngest(dataDir string, db *store.DB, o HKIngestOptions) (*HKIngestReport, error) {
	l, err := LoadHKListFile(dataDir)
	if err != nil {
		return nil, err
	}
	var caps map[string]bool
	switch {
	case strings.TrimSpace(o.Cap) != "":
		c := HKResolveCap(o.Cap)
		if c == "" {
			return nil, fmt.Errorf("cap 形态不符（capNo / cap1 / hk_cap1）: %q", o.Cap)
		}
		caps = map[string]bool{c: true}
	case len(o.Caps) > 0:
		caps = map[string]bool{}
		for _, s := range o.Caps {
			c := HKResolveCap(s)
			if c == "" {
				return nil, fmt.Errorf("清单 cap 形态不符: %q", s)
			}
			caps[c] = true
		}
	}
	im := &Importer{DataDir: dataDir, DB: db}
	rep := &HKIngestReport{ListUpdated: l.UpdatedDateTime, Chapters: len(l.Chapter)}
	zips := map[string]*hkZipCache{}
	zipAt := func(name string) *hkZipCache {
		if z, ok := zips[name]; ok {
			return z
		}
		z := openHKZip(filepath.Join(dataDir, "incoming", "hk", name))
		zips[name] = z
		return z
	}
	done := 0
	defer func() {
		for _, z := range zips {
			z.close()
		}
	}()
	for _, c := range l.Chapter {
		if caps != nil && !caps[c.CapNo] {
			continue
		}
		if o.Limit > 0 && done >= o.Limit {
			continue
		}
		done++
		docID := HKDocID(c.CapNo)
		it := HKIngestItem{Cap: c.CapNo, DocID: docID}
		if docID == "" {
			it.Status, it.Reason = "skip_no_meta", fmt.Sprintf("capNo %q 形态异常（仅数字+大写字母），转人工", c.CapNo)
			rep.add(it)
			continue
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id = ?`, docID).Scan(&n); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			rep.add(it)
			continue
		}
		if n > 0 {
			it.Status, it.Reason = "skip_dup_db", docID
			rep.add(it)
			continue
		}
		level := HKLevel(c.LegislationType)
		if level == "" {
			it.Status, it.Reason = "skip_no_meta", fmt.Sprintf("LegislationType %q 不在拍板映射（O/S/I），转人工（sources-hk.md §5）", c.LegislationType)
			rep.add(it)
			continue
		}
		it.Level = level
		v := c.Version[0]
		m := hkDatePattern.FindStringSubmatch(v.VersionDate.Value)
		if m == nil {
			it.Status, it.Reason = "skip_no_date", fmt.Sprintf("清单版本日期 %q 不可解析，转人工", v.VersionDate.Value)
			rep.add(it)
			continue
		}
		eff := m[1]
		zipName := hkZipNameFromURL(v.DataResourceURL)
		z := zipAt(zipName)
		if z.openErr != nil {
			it.Status, it.Reason = "skip_no_zip", fmt.Sprintf("bulk 包不可读 %s: %v（先跑 openlaw-hk -bulk，本命令不联网）", zipName, z.openErr)
			rep.add(it)
			continue
		}
		evidence := filepath.Join(dataDir, "incoming", "hk", docID+".xml")
		raw, err := os.ReadFile(evidence)
		if err != nil {
			ef := z.find(v.FileLocation, v.FileName)
			if ef == nil {
				it.Status, it.Reason = "skip_no_entry", fmt.Sprintf("zip %s 内找不到条目 %s\\%s（精确与剥 cap_ 前缀双路均落空；zip 文件数与清单不一致属正常，以清单为准）", zipName, v.FileLocation, v.FileName)
				rep.add(it)
				continue
			}
			rc, err := ef.Open()
			if err != nil {
				it.Status, it.Reason = "skip_no_entry", fmt.Sprintf("zip 条目打开失败: %v", err)
				rep.add(it)
				continue
			}
			raw, err = io.ReadAll(io.LimitReader(rc, hkXMLMaxBytes+1))
			rc.Close()
			if err != nil {
				it.Status, it.Reason = "skip_no_entry", "zip 条目读取失败: "+err.Error()
				rep.add(it)
				continue
			}
			if len(raw) > hkXMLMaxBytes {
				it.Status, it.Reason = "skip_no_entry", fmt.Sprintf("条目超过 %d 字节上限", hkXMLMaxBytes)
				rep.add(it)
				continue
			}
			tmp := evidence + ".part"
			if err := os.WriteFile(tmp, raw, 0o644); err != nil {
				it.Status, it.Reason = "failed", "留证写入失败: "+err.Error()
				rep.add(it)
				continue
			}
			if err := os.Rename(tmp, evidence); err != nil {
				os.Remove(tmp)
				it.Status, it.Reason = "failed", "留证落盘失败: "+err.Error()
				rep.add(it)
				continue
			}
		}
		parsed, err := ParseHKChapterXML(raw)
		if err != nil {
			it.Status, it.Reason = "failed", err.Error()
			rep.add(it)
			continue
		}
		it.Articles = len(parsed.Articles)
		name := strings.TrimSpace(strings.NewReplacer("《", "", "》", "").Replace(c.ChapterTitleTraditionalChinese))
		if name == "" {
			it.Status, it.Reason = "skip_no_meta", "清单标题为空，转人工"
			rep.add(it)
			continue
		}
		notes := fmt.Sprintf("hkel bulk 入库：cap %s（清单 %s）；LegislationType 原文「%s」；文书根原文「%s」；标题原文「%s」；%s；docStatus 原文「%s」（与 statusCategory 为两个来源，照录不裁决）；bulk 包 %s 条目 %s\\%s；生效日取清单版本合并日期 %s（非明示施行日，推断标注）；dc:date %s；解析器 %s",
			c.CapNo, c.CapNoDisplay, c.LegislationType, parsed.Root, c.ChapterTitleTraditionalChinese,
			hkStatusNote(v.VersionDate.StatusCategory), parsed.DocStatus,
			zipName, v.FileLocation, v.FileName, eff, parsed.DCDate, HKParserVersion)
		if o.DryRun {
			it.Status, it.Reason = "dry_run", fmt.Sprintf("name=%s eff=%s level=%s articles=%d", name, eff, level, it.Articles)
			rep.add(it)
			continue
		}
		if len(parsed.DupNos) > 0 {
			notes += fmt.Sprintf("；章内条文号重复，按出现顺序原样补注 %s", strings.Join(parsed.DupNos, "、"))
		}
		if _, err := im.Import(Request{
			DocID:                 docID,
			LawID:                 docID,
			LawName:               name,
			EffectLevel:           level,
			VersionNo:             eff,
			EffectiveDate:         eff,
			EffectiveDateInferred: true,  // 版本合并日期，非明示施行日
			SourceURL:             v.Web, // 清单 Web 字段仅作展示
			SourceType:            "data.gov.hk DOJ/HKeL 现行法律合并文本（bulk zip 解析入库）",
			ConfirmStatus:         "pending",
			Lang:                  "zho",
			WholeTextForce:        len(parsed.Articles) == 0,
			Notes:                 notes,
			PDFPath:               evidence,
			Articles:              parsed.Articles,
			MDContent:             parsed.Markdown,
			ParserVersion:         HKParserVersion,
		}); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			rep.add(it)
			continue
		}
		it.Status = "ok_inferred"
		rep.add(it)
	}
	return rep, nil
}
