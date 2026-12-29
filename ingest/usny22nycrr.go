// usny22nycrr.go：22 NYCRR 州规章通道的采证与入库（2026-12-29 主人拍板
// 口径 B.3，设计见 docs/sources-states.md §1.2）。
//
// 载体实核：nycourts.gov 规则页（B 档 Cloudflare，curl 403）自署链接到
// Cornell LII 的 22 NYCRR HTML 结构化承载——法院系统指定的现行文本载体，
// 且 LII 可程序化直取（curl 200，robots 开放），浏览器通道降级为旁路验证，
// 采证改走 HTTP（同一 2s 限速 / robots 前置 fail-closed / 留证只追加）。
//
// 试点批（本文件钉死的范围）：Court of Appeals 500–540 与 Appellate
// Division 600–1500 两栏（推演引用最频），2026-12-29 实核 857 节在册；
// 全量 81/100/200 栏记挂账。逐节一页采证 → 逐 part 一文档入库
// （effect_level 州规章，doc_form US-RUL），确认走例外条款机器自动。
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

// NY22PilotRanges 试点批两栏的 part 范围（闭区间，按节号首段匹配）。
var NY22PilotRanges = [][2]int{{500, 540}, {600, 1500}}

func ny22InPilot(partNo int) bool {
	for _, r := range NY22PilotRanges {
		if partNo >= r[0] && partNo <= r[1] {
			return true
		}
	}
	return false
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
var ny22TOCLinkRe = regexp.MustCompile(`/regulations/new-york/title-22/subtitle-B[/A-Za-z0-9-]*`)

// ny22PartLinkRe 目录页 part 链接（href 与链接文本照录，part 名不造）。
var ny22PartLinkRe = regexp.MustCompile(`(?is)<a[^>]+href="(/regulations/new-york/title-22/subtitle-B/[^"]*part-(\d+)[^"]*)"[^>]*>([^<]+)</a>`)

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
		return nil, false, fmt.Errorf("HTTP %d (%s)", resp.StatusCode, rel)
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

// NY22CollectReport 采证报告（恒等式：Enumerated == 各状态计数之和）。
type NY22CollectReport struct {
	Collected   string   `json:"collected"`
	Enumerated  int      `json:"enumerated"` // 目录枚举在册的试点范围节数
	Downloaded  int      `json:"downloaded"`
	FromCache   int      `json:"from_cache"`
	Bytes       int64    `json:"bytes"`
	Cancelled   int      `json:"cancelled"`
	Partial     bool     `json:"partial"`
	Failed      []string `json:"failed,omitempty"`
	CollectedAt string   `json:"collected_at"`
}

// RunNY22Collect 试点批采证：目录遍历（subtitle-B 树，去重、限深度）枚举
// 22-NYCRR-<节号> 页面 → 过滤 500–540 / 600–1500 → 逐节留证（采后即验：
// 页面可解析出节号与正文才算采成）。单节失败不停摆，partial 如实。
func RunNY22Collect(ctx context.Context, c *NY22CRR, collectedDate string) (*NY22CollectReport, error) {
	rep := &NY22CollectReport{Collected: collectedDate,
		CollectedAt: time.Now().UTC().Format("2006-01-02")}
	// 目录枚举（TOC 页不留证——它们是索引不是承载；逐节页才是采证对象）
	seen := map[string]bool{}
	var stack []string
	stack = append(stack, "/regulations/new-york/title-22/subtitle-B")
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
		if seen[u] || len(seen) > 400 {
			continue
		}
		seen[u] = true
		body, _, err := c.fetch(ctx, c.base()+u, "")
		if err != nil {
			rep.Failed = append(rep.Failed, "TOC "+u+": "+err.Error())
			rep.Partial = true
			continue
		}
		s := string(body)
		for _, m := range ny22SecLinkRe.FindAllString(s, -1) {
			secLinks[m] = true
		}
		// part 名照录：目录页链接文本（如 "Subchapter A - Rules Of Practice (Part 500)"
		// 所在页上的 part 链接），留证只追加：_parts.json 已存在不重写。
		for _, m := range ny22PartLinkRe.FindAllStringSubmatch(s, -1) {
			if partNo := partNumberOf(m[2]); partNo > 0 && ny22InPilot(partNo) {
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
	// part 名录落盘（只追加：已存在则不重写，采证纪律同源）
	partsPath := filepath.Join(c.DataDir, "incoming", "us", "NY", "rules22", "_parts.json")
	if len(partNames) > 0 {
		if _, err := os.Stat(partsPath); err != nil {
			if err := os.MkdirAll(filepath.Dir(partsPath), 0o755); err == nil {
				if b, jerr := json.MarshalIndent(partNames, "", "  "); jerr == nil {
					_ = os.WriteFile(partsPath, append(b, '\n'), 0o644)
				}
			}
		}
	}
	// 过滤试点范围（节号首段 = part）
	var targets []string
	for link := range secLinks {
		m := regexp.MustCompile(`/22-NYCRR-(\d+)`).FindStringSubmatch(link)
		if m == nil {
			continue
		}
		partNo := 0
		fmt.Sscanf(m[1], "%d", &partNo)
		if ny22InPilot(partNo) {
			targets = append(targets, link)
		}
	}
	sort.Strings(targets)
	rep.Enumerated = len(targets)
	for _, link := range targets {
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			rep.Cancelled = rep.Enumerated - rep.Downloaded - rep.FromCache
			return rep, fmt.Errorf("采集中断（partial，已完成 %d/%d）: %w",
				rep.Downloaded+rep.FromCache, rep.Enumerated, err)
		}
		secNo := strings.TrimPrefix(link, "/regulations/new-york/22-NYCRR-")
		body, cached, err := c.fetch(ctx, c.base()+link, secNo)
		if err != nil {
			rep.Failed = append(rep.Failed, secNo+": "+err.Error())
			rep.Partial = true
			continue
		}
		// 采后即验：可解析出节题与正文才算采成
		if _, perr := parse.ParseNY22SectionPage(body); perr != nil {
			rep.Failed = append(rep.Failed, secNo+": 采后验失败: "+perr.Error())
			rep.Partial = true
			continue
		}
		rep.Bytes += int64(len(body))
		if cached {
			rep.FromCache++
		} else {
			rep.Downloaded++
		}
	}
	return rep, nil
}

// NY22IngestReport 入库报告（恒等式：Laws == 各状态计数之和）。
type NY22IngestReport struct {
	Collected string         `json:"collected"`
	Laws      int            `json:"laws"`
	Imported  int            `json:"imported"`
	Articles  int            `json:"articles"`
	Counts    map[string]int `json:"counts"`
	Failed    []NYLawResult  `json:"failed,omitempty"`
	Skipped   []NYLawResult  `json:"skipped,omitempty"`
	Results   []NYLawResult  `json:"results,omitempty"`
	DryRun    bool           `json:"dry_run,omitempty"`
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
	rep := &NY22IngestReport{Collected: collectedDate, Counts: map[string]int{}, DryRun: o.DryRun}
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
		notes := fmt.Sprintf("22 NYCRR 州规章通道（法院系统统一规则，nycourts.gov 自署 LII 承载，docs/sources-states.md §1.2 试点批）："+
			"Part %d 共 %d 节（§ 节号照录，逐节留证 incoming/us/NY/rules22/）；"+
			"试点批范围 Court of Appeals 500–540 与 Appellate Division 600–1500（81/100/200 栏全量待采，清单记 docs/sources-states.md §1.2）；"+
			"版本生效日=采集日（承载快照日，非逐节修订日）；逐节最晚修订日（来源 eff. 注记照录）：%s",
			partNo, len(secs), strings.Join(amended, "、"))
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
