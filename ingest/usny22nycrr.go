// usny22nycrr.go：22 NYCRR 州规章通道的采证与入库（2026-12-29 主人拍板
// 口径 B.3，设计见 docs/sources-states.md §1.2）。
//
// 载体实核：nycourts.gov 规则页（B 档 Cloudflare，curl 403）自署链接到
// Cornell LII 的 22 NYCRR HTML 结构化承载——法院系统指定的现行文本载体，
// 且 LII 可程序化直取（curl 200，robots 开放），浏览器通道降级为旁路验证，
// 采证改走 HTTP（同一 2s 限速 / robots 前置 fail-closed / 留证只追加）。
//
// 试点批（2026-12-29 首批）：Court of Appeals 500–540 与 Appellate
// Division 600–1500 两栏，实核 925 节在册、采 839 节、入库 84 part。
// 全量（2026-12-30 挂账清零）：枚举起点改 title-22 全树（四个副标题）——
// 实核 211 部 1,926 节，含 nycourts.gov 规则库五栏（首席法官 #1–81 /
// 首席管理员 #100–161 / 审判法院 #200–221 / 上诉法院 #500–540 /
// 上诉司 #600–1500）与栏外 20 部 156 节（title-22 全树在册而不属五栏
// 体系，单独标 out_of_range 分档记账，不硬凑进栏）。逐栏记账随采证
// 报告落账。逐节一页采证 → 逐 part 一文档入库（effect_level 州规章，
// doc_form US-RUL），确认走例外条款机器自动。
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// NY22Source 22 NYCRR 通道的 source_type（例外条款登记册用）。
const NY22Source = "us-ny-22nycrr-lii"

// NY22CRRBase LII 承载基址（测试注入 httptest）。
const NY22CRRBase = "https://www.law.cornell.edu"

// NY22CRRRoot 全量枚举起点：title-22 整树（四个副标题——试点批只从
// subtitle-B 起枚举，1-81/100-161/200-221 三栏因此零命中；2026-12-30
// 实核订正：起点错而非 LII 缺页，title-22 全树实枚举 377 目录页 0 失败）。
const NY22CRRRoot = "/regulations/new-york/title-22"

// NY22Column 22 NYCRR 分栏（nycourts.gov 规则库五栏分组，2026-12-30
// title-22 全树实核）。栏外部分单独标 out_of_range 分档记账，不混入五栏。
type NY22Column struct {
	Name   string // 机器可读档名（台账记账用）
	Label  string // 人话标签（报告/notes 用，栏目名照录规则库分组）
	Lo, Hi int    // part 号闭区间（按节号首段匹配）
}

// NY22Columns 五栏分组（闭区间，按 part 号）。
var NY22Columns = []NY22Column{
	{"chief_judge", "首席法官规则（#1–81）", 1, 81},
	{"chief_admin", "首席管理员规则（#100–161）", 100, 161},
	{"trial_courts", "审判法院规则（#200–221）", 200, 221},
	{"court_appeals", "上诉法院规则（#500–540）", 500, 540},
	{"appellate_division", "上诉司规则（#600–1500）", 600, 1500},
}

// NY22ColumnOutOfRange 栏外档名（title-22 全树在册而不属五栏的 part，
// 2026-12-30 实核 20 部 156 节：82/1590/1722/1850/1851/1858/1900/1901/
// 1913/1921/1950/1963/6000/7000/7001/7100/7101/7200/7300/7400）。
const NY22ColumnOutOfRange = "out_of_range"

// ny22ColumnName part 号 → 栏档名（五栏闭区间；区间外一律 out_of_range，
// 不猜不硬凑）。
func ny22ColumnName(partNo int) string {
	for _, c := range NY22Columns {
		if partNo >= c.Lo && partNo <= c.Hi {
			return c.Name
		}
	}
	return NY22ColumnOutOfRange
}

// ny22ColumnLabel part 号 → 栏档人话标签（notes/报告用；栏外档如实写
// 「title-22 全树在册、五栏体系外」，不硬凑进栏）。
func ny22ColumnLabel(partNo int) string {
	for _, c := range NY22Columns {
		if partNo >= c.Lo && partNo <= c.Hi {
			return c.Label
		}
	}
	return "title-22 全树在册、五栏体系外（out_of_range 单独归档）"
}

// partNumberOf 从目录页 part 链接片段提取 part 号（解不出返 0 不猜）。
func partNumberOf(s string) int {
	n := 0
	fmt.Sscanf(s, "%d", &n)
	return n
}

// NY22CRR 22 NYCRR 采证器（与 UNYLegislation 同一 HTTP 纪律设施）。
type NY22CRR struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration
	Base        string // 空 = NY22CRRBase
	robots      *RobotsCache
	lastFetch   time.Time
}

func (c *NY22CRR) base() string {
	if c.Base != "" {
		return c.Base
	}
	return NY22CRRBase
}

func (c *NY22CRR) interval() time.Duration {
	if c.MinInterval <= 0 {
		return 2 * time.Second
	}
	return c.MinInterval
}

var ny22SecLinkRe = regexp.MustCompile(`/regulations/new-york/22-NYCRR-\d[\d.]*`)

// LII 路径含大写（chapter-IV / subchapter-A / part-500），字符类不得漏大写。
// 全量枚举走 title-22 整树（四个副标题），试点批的 subtitle-B 限定已拆。
var ny22TOCLinkRe = regexp.MustCompile(`/regulations/new-york/title-22[/A-Za-z0-9-]*`)

// ny22PartLinkRe 目录页 part 链接（href 与链接文本照录，part 名不造）。
// 副标题不限 B（subtitle-A/C/D 同形态，2026-12-30 实核）。
var ny22PartLinkRe = regexp.MustCompile(`(?is)<a[^>]+href="(/regulations/new-york/title-22/subtitle-[A-Z]/[^"]*part-(\d+)[^"]*)"[^>]*>([^<]+)</a>`)

func (c *NY22CRR) logFetch(docID, sourceURL, result, reason string, status int) {
	if docID == "" {
		docID = "usny22"
	}
	reason = docID + ": " + reason
	// doc_id 恒 NULL（采证侧无 document 行，节号身份保留在 reason 前缀）
	_, _ = c.DB.Exec(`INSERT INTO import_log(doc_id, source_url, result, http_status, reason, created_at)
		VALUES(NULL,?,?,?,?,?)`, sourceURL, result, status, reason,
		time.Now().UTC().Format(time.RFC3339))
}

func (c *NY22CRR) evidencePath(secNo string) string {
	return filepath.Join(c.DataDir, "incoming", "us", "NY", "rules22",
		strings.ReplaceAll(secNo, ".", "_")+".html")
}

// fetch 取一页 HTML（robots 前置 / 限速 / 2xx fail-closed），留证只追加。
func (c *NY22CRR) fetch(ctx context.Context, rawURL, secNo string) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	rel := strings.TrimPrefix(strings.SplitN(rawURL, "?", 2)[0], c.base())
	abs := c.evidencePath(secNo)
	if secNo != "" {
		if body, err := os.ReadFile(abs); err == nil && len(body) > 0 {
			return body, true, nil
		}
	}
	pol := c.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 120 * time.Second
	}
	if c.robots == nil {
		c.robots = NewRobotsCache(pol)
	}
	if d := c.interval() - time.Since(c.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case <-time.After(d):
		}
	}
	c.lastFetch = time.Now()
	if ok, why := c.robots.Allowed(ctx, rawURL); !ok {
		c.logFetch(secNo, rawURL, "failed", "robots 策略拒绝: "+why, 0)
		return nil, false, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	client := &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol)}
	resp, err := client.Do(req)
	if err != nil {
		c.logFetch(secNo, rawURL, "failed", "请求失败: "+err.Error(), 0)
		return nil, false, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		c.logFetch(secNo, rawURL, "failed", "读取失败: "+err.Error(), resp.StatusCode)
		return nil, false, err
	}
	if resp.StatusCode != http.StatusOK {
		c.logFetch(secNo, rawURL, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode)
		return nil, false, &statusErr22{status: resp.StatusCode, rel: rel}
	}
	if secNo != "" {
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return nil, false, err
		}
		if err := os.WriteFile(abs, body, 0o644); err != nil {
			return nil, false, err
		}
	}
	sum := sha256.Sum256(body)
	c.logFetch(secNo, rawURL, "success",
		fmt.Sprintf("留证 %d 字节（sha256 %s…）", len(body), hex.EncodeToString(sum[:8])), resp.StatusCode)
	return body, false, nil
}

// ny22RetryWait 逐次退避基准（2026-12-30 实核：LII 偶发连接被掐——curl 无
// 响应码而非 404，重试即 200；与 Cellar 429 退避不同源，这里基准 2s 指数
// 翻倍封顶 30s，测试可缩短）。var 供测试注入。
var ny22RetryWait = 2 * time.Second

const ny22MaxAttempts = 3

// statusErr22 HTTP 状态错（重试判定用；rel 为留证相对路径，如实入错）。
type statusErr22 struct {
	status int
	rel    string
}

func (e *statusErr22) Error() string { return fmt.Sprintf("HTTP %d (%s)", e.status, e.rel) }

// ny22Retryable 瞬时错误判定：网络错、HTTP 5xx/403 重试；404 与其余不重试
// （LII 实核：连接被掐是间歇性的，重试即愈；404 是真缺页不该重试）。
func ny22Retryable(err error) bool {
	var se *statusErr22
	if errors.As(err, &se) {
		return se.status >= 500 || se.status == 403
	}
	return true // 非 HTTP 状态错（网络/读取）一律视为瞬时可重试
}

// fetchWithRetry 带退避重试的取页（robots 拒绝与 404 不重试，fail-closed
// 如实）。每次尝试的失败已各自留痕 import_log（fetch 内纪律，与 Cellar
// 逐次留痕同源）。
func (c *NY22CRR) fetchWithRetry(ctx context.Context, rawURL, secNo string) ([]byte, bool, error) {
	var body []byte
	var cached bool
	var err error
	for attempt := 0; ; attempt++ {
		body, cached, err = c.fetch(ctx, rawURL, secNo)
		if err == nil || attempt >= ny22MaxAttempts-1 || ctx.Err() != nil || !ny22Retryable(err) {
			return body, cached, err
		}
		w := ny22RetryWait << attempt
		if w > 30*time.Second {
			w = 30 * time.Second
		}
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case <-time.After(w):
		}
	}
}

// NY22CollectReport 采证报告（恒等式：Enumerated == Downloaded+FromCache+
// Rejected+Failed 新增——逐节恰入一桶，空壳/拒入不重不漏；
// 逐栏恒等式：ΣColumns.enumerated == Enumerated 且 ΣColumns.collected ==
// Downloaded+FromCache）。
type NY22CollectReport struct {
	Collected  string `json:"collected"`
	Enumerated int    `json:"enumerated"` // 目录枚举在册的全量节数
	Downloaded int    `json:"downloaded"`
	FromCache  int    `json:"from_cache"`
	Bytes      int64  `json:"bytes"`
	// Rejected 空壳拒入复用数：留证缓存命中且拒入名录在册（字节未变，
	// 复跑不再采——名录随提交进仓，_rejected.json 只追加）。
	Rejected    int              `json:"rejected"`
	Cancelled   int              `json:"cancelled"`
	Partial     bool             `json:"partial"`
	Failed      []string         `json:"failed,omitempty"`
	Columns     []NY22ColumnStat `json:"columns"` // 逐栏分档记账（含 out_of_range）
	CollectedAt string           `json:"collected_at"`
}

// NY22ColumnStat 单栏记账（采齐/复跑对账的单位）。
type NY22ColumnStat struct {
	Column     string `json:"column"`
	Label      string `json:"label"`
	Parts      int    `json:"parts"`      // 该栏在册 part 数
	Enumerated int    `json:"enumerated"` // 该栏在册节数
	Collected  int    `json:"collected"`  // 该栏实采（downloaded+from_cache）
}

// ny22RejectedEntry 空壳拒入名录的一条（_rejected.json，只追加：既有
// entries 不改动，新拒入增量并入——复跑据此知道「试过、是空壳、别再采」）。
type ny22RejectedEntry struct {
	Reason     string `json:"reason"`
	RejectedAt string `json:"rejected_at"`
}

// RunNY22Collect 全量采证：title-22 整树目录遍历（四个副标题，去重、限深）
// 枚举 22-NYCRR-<节号> 页面 → 逐节留证（采后即验：页面可解析出节号与正文
// 才算采成）＋逐栏分档记账。单节失败不停摆，partial 如实；复跑即续
// （留证缓存命中不重下）。
func RunNY22Collect(ctx context.Context, c *NY22CRR, collectedDate string) (*NY22CollectReport, error) {
	rep := &NY22CollectReport{Collected: collectedDate,
		CollectedAt: time.Now().UTC().Format("2006-01-02")}
	// 目录枚举（TOC 页不留证——它们是索引不是承载；逐节页才是采证对象）。
	// 上限 1000：2026-12-30 全树实核 377 目录页 0 失败，余量留给目录增长。
	seen := map[string]bool{}
	var stack []string
	stack = append(stack, NY22CRRRoot)
	secLinks := map[string]bool{}
	var partNames map[string]string
	for len(stack) > 0 {
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			rep.Cancelled++
			break
		}
		u := stack[0]
		stack = stack[1:]
		if seen[u] || len(seen) > 1000 {
			continue
		}
		seen[u] = true
		body, _, err := c.fetchWithRetry(ctx, c.base()+u, "")
		if err != nil {
			rep.Failed = append(rep.Failed, "TOC "+u+": "+err.Error())
			rep.Partial = true
			continue
		}
		s := string(body)
		for _, m := range ny22SecLinkRe.FindAllString(s, -1) {
			secLinks[m] = true
		}
		// part 名照录：目录页链接文本（全副标题同形态，2026-12-30 实核），
		// 留证只追加：_parts.json 既有 entries 不改动，新发现增量并入。
		for _, m := range ny22PartLinkRe.FindAllStringSubmatch(s, -1) {
			if partNo := partNumberOf(m[2]); partNo > 0 {
				text := strings.Join(strings.Fields(m[3]), " ")
				if text != "" {
					if partNames == nil {
						partNames = map[string]string{}
					}
					if _, ok := partNames[fmt.Sprint(partNo)]; !ok {
						partNames[fmt.Sprint(partNo)] = text
					}
				}
			}
		}
		for _, m := range ny22TOCLinkRe.FindAllString(s, -1) {
			if !seen[m] {
				stack = append(stack, m)
			}
		}
	}
	// part 名录落盘（只追加：既有 entries 照录不重写，新发现 part 增量并入）
	partsPath := filepath.Join(c.DataDir, "incoming", "us", "NY", "rules22", "_parts.json")
	if len(partNames) > 0 {
		merged := map[string]string{}
		if raw, rerr := os.ReadFile(partsPath); rerr == nil {
			if json.Unmarshal(raw, &merged) != nil {
				merged = map[string]string{}
			}
		}
		added := false
		for k, v := range partNames {
			if _, ok := merged[k]; !ok {
				merged[k] = v
				added = true
			}
		}
		if added {
			if err := os.MkdirAll(filepath.Dir(partsPath), 0o755); err == nil {
				if b, jerr := json.MarshalIndent(merged, "", "  "); jerr == nil {
					_ = os.WriteFile(partsPath, append(b, '\n'), 0o644)
				}
			}
		}
	}
	// 全量：title-22 全树在册节全部采（不再按栏过滤——三栏与栏外承载
	// 一并采齐；栏归属在记账侧分档，out_of_range 不硬凑进五栏）。
	targetPart := map[string]int{}
	var targets []string
	for link := range secLinks {
		m := regexp.MustCompile(`/22-NYCRR-(\d+)`).FindStringSubmatch(link)
		if m == nil {
			continue
		}
		partNo := 0
		fmt.Sscanf(m[1], "%d", &partNo)
		targets = append(targets, link)
		targetPart[link] = partNo
	}
	sort.Strings(targets)
	rep.Enumerated = len(targets)
	// 空壳拒入名录（只追加）：缓存命中且在册的节不再采（字节未变结果恒）；
	// 新拒入采后并入名录落盘。
	rejPath := filepath.Join(c.DataDir, "incoming", "us", "NY", "rules22", "_rejected.json")
	rejected := map[string]ny22RejectedEntry{}
	if raw, rerr := os.ReadFile(rejPath); rerr == nil {
		_ = json.Unmarshal(raw, &rejected) // 坏 JSON 按空名录（采后验仍兜底）
	}
	rejectedNew := 0
	// 逐栏分档记账（恒等式：Σenum == Enumerated）
	type colAgg struct {
		label string
		parts map[int]bool
		enum  int
		coll  int
	}
	cols := map[string]*colAgg{}
	var colOrder []string
	colOf := func(name string) *colAgg {
		if a, ok := cols[name]; ok {
			return a
		}
		label := NY22ColumnOutOfRange
		for _, cd := range NY22Columns {
			if cd.Name == name {
				label = cd.Label
			}
		}
		a := &colAgg{label: label, parts: map[int]bool{}}
		cols[name] = a
		colOrder = append(colOrder, name)
		return a
	}
	for _, link := range targets {
		a := colOf(ny22ColumnName(targetPart[link]))
		a.parts[targetPart[link]] = true
		a.enum++
	}
	for _, link := range targets {
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			rep.Cancelled = rep.Enumerated - rep.Downloaded - rep.FromCache
			break
		}
		secNo := strings.TrimPrefix(link, "/regulations/new-york/22-NYCRR-")
		body, cached, err := c.fetchWithRetry(ctx, c.base()+link, secNo)
		if err != nil {
			rep.Failed = append(rep.Failed, secNo+": "+err.Error())
			rep.Partial = true
			continue
		}
		// 复跑即续：缓存命中的空壳在拒入名录在册即跳过（不再采也不再验）
		if cached {
			if _, known := rejected[secNo]; known {
				rep.Rejected++
				continue
			}
		}
		// 采后即验：可解析出节题与正文才算采成
		if _, perr := parse.ParseNY22SectionPage(body); perr != nil {
			rep.Failed = append(rep.Failed, secNo+": 采后验失败: "+perr.Error())
			rep.Partial = true
			if _, known := rejected[secNo]; !known {
				rejected[secNo] = ny22RejectedEntry{
					Reason:     "采后验失败: " + perr.Error(),
					RejectedAt: time.Now().UTC().Format("2006-01-02")}
				rejectedNew++
			}
			continue
		}
		rep.Bytes += int64(len(body))
		cols[ny22ColumnName(targetPart[link])].coll++
		if cached {
			rep.FromCache++
		} else {
			rep.Downloaded++
		}
	}
	for _, name := range colOrder {
		a := cols[name]
		rep.Columns = append(rep.Columns, NY22ColumnStat{
			Column: name, Label: a.label, Parts: len(a.parts),
			Enumerated: a.enum, Collected: a.coll})
	}
	// 拒入名录落盘（只追加：既有 entries 照录不重写，新拒入增量并入）
	if rejectedNew > 0 {
		if b, jerr := json.MarshalIndent(rejected, "", "  "); jerr == nil {
			if err := os.MkdirAll(filepath.Dir(rejPath), 0o755); err == nil {
				_ = os.WriteFile(rejPath, append(b, '\n'), 0o644)
			}
		}
	}
	return rep, nil
}

// NY22IngestReport 入库报告（part 级恒等式：Laws == imported +
// skip_dup_db + dry_run + 导入失败 part 数；解析失败为**文件级**——留证在案
// 但采后验不过，逐条如实列 Failed，不入 part 级台账）。
type NY22IngestReport struct {
	Collected string         `json:"collected"`
	Laws      int            `json:"laws"`
	Imported  int            `json:"imported"`
	Articles  int            `json:"articles"`
	Counts    map[string]int `json:"counts"`
	// Columns 逐栏入库条文记账（ok part 按栏归档，含 out_of_range——
	// 与采证侧 NY22CollectReport.Columns 同档名对账）。
	Columns map[string]int `json:"columns_articles,omitempty"`
	Failed  []NYLawResult  `json:"failed,omitempty"`
	Skipped []NYLawResult  `json:"skipped,omitempty"`
	Results []NYLawResult  `json:"results,omitempty"`
	DryRun  bool           `json:"dry_run,omitempty"`
}

func (r *NY22IngestReport) record22(list *[]NYLawResult, res NYLawResult) {
	r.Counts[res.Status]++
	if list != nil {
		*list = append(*list, res)
	}
}

// RunNY22Ingest 读 incoming/us/NY/rules22/ 逐节留证，按 part 分组入库
// （默认离线，同一 Importer 写路径；part 名照录 LII 目录页自署名）。
// 复跑幂等：doc 已存在 → skip_dup_db。
func RunNY22Ingest(dataDir string, db *store.DB, collectedDate string, o NYIngestOptions) (*NY22IngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "NY", "rules22")
	rep := &NY22IngestReport{Collected: collectedDate, Counts: map[string]int{},
		Columns: map[string]int{}, DryRun: o.DryRun}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读 22 NYCRR 留证目录失败（先跑 -ny-collect-22nycrr 采证）: %w", err)
	}
	// 逐节解析并按 part 分组
	type secDoc struct {
		sec  *parse.NY22Section
		file string
	}
	byPart := map[int][]secDoc{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		body, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rerr != nil {
			return nil, rerr
		}
		sec, perr := parse.ParseNY22SectionPage(body)
		if perr != nil {
			rep.record22(&rep.Failed, NYLawResult{LawID: "usny_nycrr_" + e.Name(), Status: "failed",
				Reason: "留证解析失败 " + e.Name() + ": " + perr.Error()})
			continue
		}
		byPart[sec.PartNo] = append(byPart[sec.PartNo], secDoc{sec: sec, file: e.Name()})
	}
	rep.Laws = len(byPart)
	// part 名照录（采证侧目录页链接文本；无则回退通用名，如实不造）
	partNames := map[int]string{}
	if raw, perr := os.ReadFile(filepath.Join(dir, "_parts.json")); perr == nil {
		var m map[string]string
		if json.Unmarshal(raw, &m) == nil {
			for k, v := range m {
				if n := partNumberOf(k); n > 0 {
					partNames[n] = v
				}
			}
		}
	}
	parts := make([]int, 0, len(byPart))
	for p := range byPart {
		parts = append(parts, p)
	}
	sort.Ints(parts)
	for _, partNo := range parts {
		secs := byPart[partNo]
		sort.Slice(secs, func(i, j int) bool { return secLess(secs[i].sec.SecNo, secs[j].sec.SecNo) })
		lawKey := fmt.Sprintf("nycrr-part%d", partNo)
		lawIDFull := "usny_" + lawKey
		partName := partNames[partNo]
		if partName == "" {
			partName = fmt.Sprintf("22 NYCRR Part %d（Unified Court System Rules）", partNo)
		}
		docID := fmt.Sprintf("%s_%s", lawIDFull, strings.ReplaceAll(collectedDate, "-", ""))
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, docID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.record22(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: partName,
				Status: "skip_dup_db", Articles: len(secs)})
			continue
		}
		arts := make([]parse.Article, 0, len(secs))
		var md strings.Builder
		var amended []string
		for _, sd := range secs {
			arts = append(arts, parse.Article{No: "§ " + sd.sec.SecNo, Content: sd.sec.Body})
			fmt.Fprintf(&md, "§ %s %s\n\n%s\n\n", sd.sec.SecNo, sd.sec.Title, sd.sec.Body)
			if sd.sec.Amended != "" {
				amended = append(amended, fmt.Sprintf("%s→%s", sd.sec.SecNo, sd.sec.Amended))
			}
		}
		notes := fmt.Sprintf("22 NYCRR 州规章通道（法院系统统一规则，nycourts.gov 自署 LII 承载，docs/sources-states.md §1.2 全量）："+
			"Part %d 共 %d 节（§ 节号照录，逐节留证 incoming/us/NY/rules22/）；"+
			"栏档：%s（nycourts.gov 规则库分栏实核，2026-12-30 title-22 全树 211 部 1,926 节采齐）；"+
			"版本生效日=采集日（承载快照日，非逐节修订日）；逐节最晚修订日（来源 eff. 注记照录）：%s",
			partNo, len(secs), ny22ColumnLabel(partNo), strings.Join(amended, "、"))
		if o.DryRun {
			rep.record22(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: partName,
				Status: "dry_run", Articles: len(secs)})
			rep.Articles += len(secs)
			continue
		}
		// 原始层：part 内各节留证拼合为一份 XML 层切片（节间空行分隔，原文字节切片）
		var frag strings.Builder
		for _, sd := range secs {
			raw, rerr := os.ReadFile(filepath.Join(dir, sd.file))
			if rerr != nil {
				rep.record22(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
					Reason: "切片留证缺失 " + sd.file + ": " + rerr.Error()})
				frag.Reset()
				break
			}
			frag.Write(raw)
			frag.WriteString("\n")
		}
		if frag.Len() == 0 {
			continue
		}
		fpath := filepath.Join(dataDir, "tmp-ny22-fragment.html")
		if err := os.WriteFile(fpath, []byte(frag.String()), 0o644); err != nil {
			return nil, err
		}
		im := &Importer{DataDir: dataDir, DB: db}
		_, err := im.Import(Request{
			DocID: docID, LawID: lawIDFull, LawName: partName,
			Issuer:          "State of New York Unified Court System",
			EffectLevel:     "州规章",
			DocForm:         "US-RUL",
			VersionNo:       collectedDate + "采集",
			EffectiveDate:   collectedDate,
			AutoExpirePrior: true,
			SourceURL:       NY22CRRBase + "/regulations/new-york/title-22/subtitle-B",
			SourceType:      NY22Source,
			ConfirmStatus:   "pending",
			Lang:            "eng",
			Notes:           notes,
			PDFPath:         fpath,
			Articles:        arts,
			MDContent:       strings.TrimSpace(md.String()),
			ParserVersion:   parse.ParserVersionNY22,
		})
		os.Remove(fpath)
		if err != nil {
			status := "failed"
			if strings.Contains(err.Error(), "doc_id 已存在") {
				status = "skip_dup_db"
			}
			rep.record22(&rep.Failed, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: partName,
				Status: status, Articles: len(secs), Reason: fmt.Sprintf("导入失败已回滚: %v", err)})
			continue
		}
		rep.record22(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: partName,
			Status: "ok", Articles: len(secs)})
		rep.Imported++
		rep.Articles += len(secs)
		rep.Columns[ny22ColumnName(partNo)] += len(secs)
	}
	return rep, nil
}

// secLess 节号字典序比较（500.2 < 500.10 < 501.1——按段数值比较，不按字符串）。
func secLess(a, b string) bool {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		ai, bi := 0, 0
		fmt.Sscanf(as[i], "%d", &ai)
		fmt.Sscanf(bs[i], "%d", &bi)
		if ai != bi {
			return ai < bi
		}
	}
	return len(as) < len(bs)
}
