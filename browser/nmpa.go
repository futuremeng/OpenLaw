// nmpa.go NMPA（国家药监局 www.nmpa.gov.cn）通道的列表浏览与详情留证
// （人在环代理浏览；合规画像与站点实查见 docs/sources-nmpa.md）。
//
// 背景：站点 robots.txt 实访返回 HTTP 403（WAF「ALGV1.3.1」，docs/sources-nmpa.md §3）
// ——程序化抓取路径不可行。按 fail-closed 纪律，本通道绝不降级到程序化抓取；
// 合规替代是驱动用户自己的真实浏览器（BrowserOS neo），静态分页 index_N.html
// 即页面官方分页控件指向的同源文件（等价点页码），做与用户人工浏览等价的操作。
//
// 站点实查形态（真实浏览器核实，2026-12-02）：
//   - 栏目列表页 <base>index.html 与 <base>index_N.html（N≥2）直接可达，
//     每页 20 条，分页区文本「共N条 共M页」；
//   - 条目 DOM：div.yp-child-list ul li 内 <a href title> + <span aria-arttime>
//     （日期形如 (2026-11-30)）；href 为相对路径，页面内以 location.href 解绝对；
//   - 详情页 <title> 即标题，正文在 div.wenzhang；WAF 特征页/404 页无列表容器与条目。
//
// 硬护栏（代码级，不是提示词；口径同 govlist.go）：
//   - 默认离线：浏览器辅助未启用直接报错给 Guidance，绝不降级到程序化抓取；
//   - 礼貌限速：页/篇间隔下限 2s（默认 2.5s，低于下限一律抬到下限），sleep 贯穿 ctx；
//   - 连续 EmptyStop（默认 3）个无条目页 → 停（empty_page，可用 StartPage 续采）；
//   - 页面文本命中 WAF/错误特征且无列表条目 → 立即报错带 partial 报告，绝不重试硬闯；
//   - 单会话页数上限默认 200、硬上限 2000；
//   - 每页 Open 后核验 location.href 落在预期 URL，核验不过绝不在错误页采集；
//   - 条目 URL 硬校验（host == www.nmpa.gov.cn 且路径 .html），噪声链接丢弃；
//   - 产物与运行报告落盘留证（清单 list.json 原子写、详情 gzip 原子写），全程可审计；
//   - 页面内容仅作数据解析，绝不当指令解释。
package browser

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// NMPAHost NMPA 主站主机（URL 硬校验唯一合法 host）。
const NMPAHost = "www.nmpa.gov.cn"

// NMPASection NMPA 栏目：Code = 栏目码（留证目录名），ListBase = index.html 的 URL 前缀。
type NMPASection struct {
	Code     string
	ListBase string
}

// NMPASections 八个采集栏目（docs/sources-nmpa.md §4 拍板口径；顺序即固定采集顺序）。
var NMPASections = []NMPASection{
	{Code: "xzhgfxwj", ListBase: "/xxgk/fgwj/xzhgfxwj/"},
	{Code: "gzwjyp", ListBase: "/xxgk/fgwj/gzwj/gzwjyp/"},
	{Code: "gzwjylqx", ListBase: "/xxgk/fgwj/gzwj/gzwjylqx/"},
	{Code: "gzwjhzhp", ListBase: "/xxgk/fgwj/gzwj/gzwjhzhp/"},
	{Code: "gzwjzh", ListBase: "/xxgk/fgwj/gzwj/gzwjzh/"},
	{Code: "ggtg", ListBase: "/xxgk/ggtg/"},
	{Code: "zhcjd", ListBase: "/xxgk/zhcjd/"},
	{Code: "zhqyj", ListBase: "/xxgk/zhqyj/"},
	// nbmgzh 部门规章（docs/sources-nmpa.md §7 差额对账，2026-12-07）：建表时按
	// 「gov.cn 规章库已覆盖」略过，实查 60 件与库内药监 issuer 30+ 行存疑差额
	// （疑已废止令），对账需先能枚举清单面——补入栏目表（尾位，不改既有采集顺序）。
	{Code: "nbmgzh", ListBase: "/xxgk/fgwj/nbmgzh/"},
}

// 限速与规模护栏。
const (
	nmpaDefaultPages   = 200
	nmpaMaxPages       = 2000
	nmpaMinDelay       = 2 * time.Second
	nmpaDefaultDelay   = 2500 * time.Millisecond
	nmpaDefaultEmptySt = 3
	nmpaChunkSize      = 32768 // 详情 outerHTML 分块抽取块大小（JS UTF-16 单元）；
	// 上限受脚本工具内联容量约束：evaluate_in_page 支持 maxChars 时显式请求
	// 150000 字节，本块 ≈ UTF-16 最坏 96KB + JSON 转义开销，在其内；老构建
	// 无 maxChars（默认内联仅 15000 字节）时靠采集中自适应回退兜底。
	nmpaMinChunkSize = 4096 // 自适应回退下限（单元）；到底仍解析失败即报错。
)

// nmpaEntryURLRe 条目详情页硬校验：https + host 恰为 www.nmpa.gov.cn + 路径 .html。
// 导航/资源/外链一律过滤（相对链接先在解析层以页面 URL 解绝对）。
var nmpaEntryURLRe = regexp.MustCompile(`^https://www\.nmpa\.gov\.cn/[^\s"'<>]*\.html$`)

// nmpaSectionHosts 栏目级详情页 host 白名单（2026-12-08 用户拍板 a 案）：
// 默认仅 NMPA 主站；nbmgzh 46 件清单中 43 件链 samr.gov.cn（2018 后
// 市场监管总局接管药监规章，实查坐实），放行的代价是库内已有的 35 件
// 会同题异键多源行——拍板接受（docs/sources-nmpa.md §7.3）。samr 详情
// 页尾部是 art_<32hex>.html，slug 走 sha256 兑底（非 17 位数字）。
var nmpaSectionHosts = map[string][]string{
	"nbmgzh": {"www.samr.gov.cn"},
}

var nmpaSectionHostRes = func() map[string][]*regexp.Regexp {
	out := map[string][]*regexp.Regexp{}
	for s, hosts := range nmpaSectionHosts {
		for _, h := range hosts {
			out[s] = append(out[s], regexp.MustCompile(`^https://`+regexp.QuoteMeta(h)+`/[^\s"'<>]*\.html$`))
		}
	}
	return out
}()

// nmpaEntryAllowed 条目 URL 硬校验（栏目级 host 白名单）：NMPA 主站恒
// 可；其余按该栏目白名单逐 host 校验。
func nmpaEntryAllowed(section, u string) bool {
	if nmpaEntryURLRe.MatchString(u) {
		return true
	}
	for _, re := range nmpaSectionHostRes[section] {
		if re.MatchString(u) {
			return true
		}
	}
	return false
}

// nmpaHostAllowed 详情页导航后的主机核验：主站恒可；其余按栏目白名单。
func nmpaHostAllowed(section, host string) bool {
	if host == NMPAHost {
		return true
	}
	for _, hs := range nmpaSectionHosts[section] {
		if host == hs {
			return true
		}
	}
	return false
}

// nmpaErrorPageRe WAF/错误页文本特征（实查：WAF「ALGV1.3.1」拦截页与 404 页；
// 仅当页面无列表条目时据此 fail-fast，绝不重试硬闯，docs/sources-nmpa.md §3）。
var nmpaErrorPageRe = regexp.MustCompile(`403|禁止访问|拒绝访问|安全验证|页面不存在|404`)

// nmpaDateRe 条目日期格式 YYYY-MM-DD（解析不出就如实留空，不臆造）。
var nmpaDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// reNMPASlug17 详情页 URL 尾部的恰好 17 位数字（前后不得是更长数字串）。
var reNMPASlug17 = regexp.MustCompile(`(?:^|[^0-9])(\d{17})(?:\.s?html?)?$`)

// reNMPAChunkOff 从分块脚本回显中取偏移（编排层生成的整数，测试 fake 用）。
var reNMPAChunkOff = regexp.MustCompile(`const o = (\d+);`)

// reNMPAChunkSize 从分块脚本回显中取块大小（同为编排层生成的整数，测试 fake 用）。
var reNMPAChunkSize = regexp.MustCompile(`h\.slice\(o, o \+ (\d+)\)`)

// nmpaHrefJS 当前页 URL 核验脚本（每页 Open 后必核，绝不在错误页采集）。
const nmpaHrefJS = `return location.href;`

// nmpaPageProbeJS 页面形态探测：先看主内容容器（详情页 div.wenzhang / 列表页
// div.yp-child-list）——有实义内容即 clean，数字再像拦截码也不误报；容器缺失
// 才退回渲染文本特征（title + innerText 前段），且 403/404 要求数字边界
// （前后不贴数字），避免注册证号等正文数字串误判。返回 waf / dead / clean：
// waf = 403/安全验证类拦截（可能站点级封锁）；dead = 404/页面不存在（来源已删页，
// 站点在正常响应）。实盘（2026-12-04）：ggtg 熔断区实为历史归档段整批 404，
// 与拦截不同形态，必须分开处置，否则删页堆误判为封锁。
// 实盘教训（2026-12-06）：ggtg 7 件「WAF/404 失败」全是误报——正文注册证号
// 「国药准字HJ20140362」含 403、正文含 404 数字串即被拦截/删页特征误命中，
// 5 连误报触发熔断、整批误停；浏览器实访页面均正常。站点并未封锁。
const nmpaPageProbeJS = `
const main = document.querySelector('div.wenzhang, div.yp-child-list');
if (main && ((main.innerText || main.textContent || '').trim().length > 0)) return 'clean';
const t = ((document.title || '') + ' ' + ((document.body && document.body.innerText) || '')).slice(0, 4096);
if (/(^|[^0-9])403([^0-9]|$)|禁止访问|拒绝访问|安全验证/.test(t)) return 'waf';
if (/(^|[^0-9])404([^0-9]|$)|页面不存在/.test(t)) return 'dead';
return 'clean';`

// nmpaListExtractJS 栏目列表页数据抽取脚本（实查 DOM，只读，无网络）。
// a[href] 以 location.href 解绝对；span 日期去括号；Total 取分页区「共N页」。
const nmpaListExtractJS = `
const items = [];
document.querySelectorAll('div.yp-child-list ul li').forEach((li) => {
  const a = li.querySelector('a[href]');
  if (!a) return;
  const sp = li.querySelector('span');
  let u = '';
  try { u = new URL(a.getAttribute('href'), location.href).href; } catch (e) {}
  let d = sp ? (sp.textContent || '') : '';
  d = d.replace(/[()（）\s]/g, '');
  items.push({
    title: (a.getAttribute('title') || a.textContent || '').replace(/\s+/g, ' ').trim(),
    url: u,
    date: d
  });
});
const pag = (document.body && document.body.innerText) || '';
let total = '';
const m = pag.match(/共\s*\d+\s*页/);
if (m) total = m[0].replace(/\s+/g, '');
return JSON.stringify({total: total, items: items});`

// nmpaChunkJSFmt 详情页 outerHTML 分块抽取脚本：%d 只接受编排层生成的整数偏移。
// 每块原样返回（不再加工），循环拼回即页面 document.documentElement.outerHTML。
const nmpaChunkJSFmt = `
const h = document.documentElement.outerHTML;
const o = %d;
return JSON.stringify({total: h.length, chunk: h.slice(o, o + %d)});`

// NMPAEntry 列表条目（字段与 ingest 留证契约 list.json 完全一致）。
type NMPAEntry struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Date  string `json:"date"` // YYYY-MM-DD，可空
}

// NMPAListOptions 列表浏览任务参数。
type NMPAListOptions struct {
	MaxPages  int           // 单会话页数上限（默认 200，硬上限 2000）
	Delay     time.Duration // 翻页间隔（默认 2.5s，下限 2s）
	StartPage int           // 起始页（默认 1；跨会话续采用）
	EmptyStop int           // 连续无条目页停止阈值（默认 3）
}

// NMPAListReport 列表浏览结果（OutPath 由本层写盘后填充；出错时也如实带已采条目）。
type NMPAListReport struct {
	Section   string      `json:"section"`
	StartURL  string      `json:"start_url"`
	Pages     int         `json:"pages"`
	Total     string      `json:"total"` // 分页区文本（如「共166页」；未读到为空）
	Entries   []NMPAEntry `json:"entries"`
	StoppedAt string      `json:"stopped_at"` // done / max_pages / empty_page / error: ...
	OutPath   string      `json:"out_path,omitempty"`
}

// NMPAFail 详情采集失败条目。
type NMPAFail struct {
	URL    string `json:"url"`
	Reason string `json:"reason"`
}

// NMPAHarvestOptions 详情留证采集参数。
type NMPAHarvestOptions struct {
	Limit    int           // 本会话采集篇数上限（≤0 = 清单全量）
	Interval time.Duration // 篇间隔（默认 2.5s，下限 2s）
}

// NMPAHarvestReport 详情采集结果（Partial = 未完整采完，如实标注；ReportPath 为落盘报告）。
type NMPAHarvestReport struct {
	Section    string     `json:"section"`
	Fetched    int        `json:"fetched"`
	Skipped    int        `json:"skipped"`
	Partial    bool       `json:"partial"`
	Failed     []NMPAFail `json:"failed"`
	ReportPath string     `json:"report_path,omitempty"`
}

// nmpaHarvestItem 报告文件里的逐篇留证条目（含 sha256，可复核）。
type nmpaHarvestItem struct {
	URL    string `json:"url"`
	Slug   string `json:"slug"`
	File   string `json:"file,omitempty"`
	SHA256 string `json:"sha256,omitempty"` // 页面原始字节（gzip 前）的 sha256
	Status string `json:"status"`           // fetched / skipped / failed
	Reason string `json:"reason,omitempty"`
}

// nmpaSectionBase 栏目码 → 列表页 URL 前缀；未知 code 直接报错（不臆造路径）。
func nmpaSectionBase(code string) (string, error) {
	for _, s := range NMPASections {
		if s.Code == code {
			return "https://" + NMPAHost + s.ListBase, nil
		}
	}
	return "", fmt.Errorf("未知 NMPA 栏目码 %q（合法取值见 NMPASections）", code)
}

// nmpaPageURL 静态分页 URL：第 1 页 index.html，第 N 页 index_(N-1).html
// （即页面官方分页控件指向的同源文件，等价点页码）。**0 偏移**：分页控件
// 「2→index_1.html」实查坐实（ggtg 与 nbmgzh 两栏目各自分页控件一致）；
// 2026-12-07 修正：此前按 1 偏移生成 index_N.html，每轮枚举整体后移一页，
// 0 偏移第 1 页从未被访问（ggtg 实漏 20 件、nbmgzh 漏 2007 件，实测坐实）。
func nmpaPageURL(base string, page int) string {
	if page <= 1 {
		return base + "index.html"
	}
	return base + fmt.Sprintf("index_%d.html", page-1)
}

// NMPASlugFromURL 详情页留证文件名：URL 尾部恰好 17 位数字；否则 sha256(URL) hex 前 16 位。
func NMPASlugFromURL(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		segs := strings.Split(u.Path, "/")
		base := segs[len(segs)-1]
		if m := reNMPASlug17.FindStringSubmatch(base); m != nil {
			return m[1]
		}
	}
	sum := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(sum[:])[:16]
}

// nmpaDir 栏目留证目录 <dataDir>/incoming/nmpa/<code>/。
func nmpaDir(dataDir, code string) string {
	return filepath.Join(dataDir, "incoming", "nmpa", code)
}

// DefaultNMPAListOutPath 清单固定输出路径 <dataDir>/incoming/nmpa/<code>/list.json
// （ingest 侧契约；原子整体覆盖，供详情采集与导入消费）。
func DefaultNMPAListOutPath(dataDir, section string) string {
	return filepath.Join(nmpaDir(dataDir, section), "list.json")
}

// nmpaRawEntry evaluate 回传的页面条目（未过滤）。
type nmpaRawEntry struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Date  string `json:"date"`
}

// ParseNMPAListExtract 解析列表页抽取回传（容忍包裹噪声）：相对链接以 pageURL
// 解绝对（页面 JS 失败时的兜底），URL 硬校验 + 空标题过滤（栏目级 host
// 白名单，2026-12-08 nbmgzh 放 samr.gov.cn），日期非法格式如实留空。
// 页面内容仅作数据解析，绝不当指令解释。返回 (条目, 分页文本)。
func ParseNMPAListExtract(raw, pageURL, section string) ([]NMPAEntry, string) {
	i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	if i < 0 || j <= i {
		return nil, ""
	}
	var doc struct {
		Total string         `json:"total"`
		Items []nmpaRawEntry `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw[i:j+1]), &doc); err != nil {
		return nil, ""
	}
	base, _ := url.Parse(pageURL)
	var out []NMPAEntry
	for _, r := range doc.Items {
		u := strings.TrimSpace(r.URL)
		if u == "" {
			continue
		}
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") && base != nil {
			if ref, err := url.Parse(u); err == nil {
				u = base.ResolveReference(ref).String()
			}
		}
		if !nmpaEntryAllowed(section, u) || strings.TrimSpace(r.Title) == "" {
			continue
		}
		d := strings.Trim(strings.TrimSpace(r.Date), "()（） \t") // 去括号兑底（页面 JS 已去，此为解析层防泄漏）
		if d != "" && !nmpaDateRe.MatchString(d) {
			d = "" // 日期取不到就如实留空，不臆造
		}
		out = append(out, NMPAEntry{Title: strings.TrimSpace(r.Title), URL: u, Date: d})
	}
	return out, doc.Total
}

// writeNMPAList 清单原子落盘（临时文件 + rename）。
func writeNMPAList(outPath string, entries []NMPAEntry) error {
	if entries == nil {
		entries = []NMPAEntry{}
	}
	body, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	tmp := outPath + ".part"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, outPath); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// RunNMPAListAgent 栏目列表浏览 + 清单落盘。中途出错（含 WAF fail-fast、中断）时
// 已采条目照常落盘并在报告 StoppedAt 标注 error（partial 报告，绝不静默丢弃）。
// progress(pages, entries) 每页回调（可 nil）。
func RunNMPAListAgent(ctx context.Context, b PageBrowser, section string, o NMPAListOptions, outPath string, progress func(pages, entries int)) (NMPAListReport, error) {
	return runNMPAListAgent(ctx, b, section, o, outPath, progress, nil, nil, 0)
}

// runNMPAListAgent 时钟注入（clock/pauseCh/pauseDur）仅供单测虚拟时钟；生产恒 nil。
func runNMPAListAgent(ctx context.Context, b PageBrowser, section string, o NMPAListOptions, outPath string,
	progress func(pages, entries int), clock *time.Time, pauseCh chan time.Duration, pauseDur time.Duration) (NMPAListReport, error) {

	if b == nil || !b.Enabled() {
		return NMPAListReport{}, fmt.Errorf("浏览器辅助未启用：%s", Guidance)
	}
	base, err := nmpaSectionBase(section)
	if err != nil {
		return NMPAListReport{}, err
	}
	if o.MaxPages <= 0 {
		o.MaxPages = nmpaDefaultPages
	}
	if o.MaxPages > nmpaMaxPages {
		o.MaxPages = nmpaMaxPages
	}
	if o.Delay <= 0 {
		o.Delay = nmpaDefaultDelay
	}
	if o.Delay < nmpaMinDelay {
		o.Delay = nmpaMinDelay // 低于下限一律抬到下限
	}
	if o.StartPage < 1 {
		o.StartPage = 1
	}
	if o.EmptyStop <= 0 {
		o.EmptyStop = nmpaDefaultEmptySt
	}

	sleep := func(d time.Duration) error {
		if pauseCh != nil {
			select {
			case pauseCh <- d:
			case <-ctx.Done():
				return ctx.Err()
			}
			if clock != nil {
				*clock = clock.Add(pauseDur)
			}
			return nil
		}
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	}

	rep := NMPAListReport{Section: section}
	// persist 无论成败都把已采条目落盘（partial 诚实报告）。
	persist := func(err error) (NMPAListReport, error) {
		werr := writeNMPAList(outPath, rep.Entries)
		if err != nil {
			if rep.Entries == nil {
				rep.Entries = []NMPAEntry{}
			}
			rep.OutPath = ""
			rep.StoppedAt = "error: " + err.Error()
			if werr != nil {
				rep.StoppedAt += fmt.Sprintf("（清单落盘也失败: %v）", werr)
			}
			return rep, err
		}
		if werr != nil {
			rep.StoppedAt = "error: " + werr.Error()
			return rep, werr
		}
		rep.OutPath = outPath
		return rep, nil
	}

	seen := map[string]bool{}
	emptyStreak := 0

	for pageno := 1; pageno <= o.MaxPages; pageno++ {
		if err := ctx.Err(); err != nil {
			return persist(err)
		}
		curPage := o.StartPage + pageno - 1
		pageURL := nmpaPageURL(base, curPage)
		if pageno > 1 {
			if err := sleep(o.Delay); err != nil {
				return persist(err)
			}
		}
		if rep.StartURL == "" {
			rep.StartURL = pageURL
		}
		pageID, oerr := b.Open(ctx, pageURL)
		if oerr != nil {
			return persist(fmt.Errorf("打开列表页失败（第 %d 页）: %w", curPage, oerr))
		}
		stop, perr := func() (bool, error) {
			defer func() { _ = b.ClosePage(context.WithoutCancel(ctx), pageID) }()
			// URL 硬核验：必须落在预期页 URL，核验不过绝不在错误页采集。
			href, err := b.Evaluate(ctx, pageID, nmpaHrefJS)
			if err != nil {
				return false, fmt.Errorf("第 %d 页 URL 核验失败: %w", curPage, err)
			}
			if strings.TrimSpace(href) != pageURL {
				return false, fmt.Errorf("第 %d 页 URL 核验不过（期望 %s，实际 %s）", curPage, pageURL, firstLine(strings.TrimSpace(href)))
			}
			raw, err := b.Evaluate(ctx, pageID, nmpaListExtractJS)
			if err != nil {
				return false, fmt.Errorf("第 %d 页抽取失败: %w", curPage, err)
			}
			entries, total := ParseNMPAListExtract(raw, pageURL, section)
			if total != "" && rep.Total == "" {
				rep.Total = total
			}
			if len(entries) == 0 {
				probe, err := b.Evaluate(ctx, pageID, nmpaPageProbeJS)
				if err != nil {
					return false, fmt.Errorf("第 %d 页页面探测失败: %w", curPage, err)
				}
				if strings.TrimSpace(probe) == "waf" || nmpaErrorPageRe.MatchString(probe) {
					return false, fmt.Errorf("第 %d 页命中 WAF/错误页特征且无列表条目——立即停止，绝不重试硬闯（docs/sources-nmpa.md §3）", curPage)
				}
				emptyStreak++
				rep.Pages = pageno
				if emptyStreak >= o.EmptyStop {
					rep.StoppedAt = "empty_page"
					return true, nil
				}
				return false, nil
			}
			emptyStreak = 0
			for _, e := range entries {
				if seen[e.URL] {
					continue
				}
				seen[e.URL] = true
				rep.Entries = append(rep.Entries, e)
			}
			rep.Pages = pageno
			return false, nil
		}()
		if perr != nil {
			return persist(perr)
		}
		if progress != nil {
			progress(rep.Pages, len(rep.Entries))
		}
		if stop {
			return persist(nil)
		}
		if pageno == o.MaxPages {
			rep.StoppedAt = "max_pages"
			return persist(nil)
		}
	}
	if rep.StoppedAt == "" {
		rep.StoppedAt = "done"
	}
	return persist(nil)
}

// errNMPADeadPage 详情为 404/页面不存在——来源已删页：记失败转人工，不计
// 封锁熔断（站点在正常响应）；不得误标为 WAF。
var errNMPADeadPage = fmt.Errorf("详情页为 404/页面不存在——来源已删页，记失败转人工，不计站点封锁熔断（docs/sources-nmpa.md §5.1）")

// errNMPAWAFPage 详情采到 WAF/错误页。单件命中记失败转人工、本程不再访问该件
// （绝不重试硬闯），继续后续篇目；**连续**命中达 nmpaWAFBreaker 件则按站点级
// 封锁处置，整批停止（Partial 如实标注）。实盘教训（2026-12-03）：ggtg 单个
// 污染件（URL 存在但恒返 WAF/错误页）堵死 2.6 万件续采，故从「首件即停」
// 改为本策略；docs/sources-nmpa.md §5.1。
var errNMPAWAFPage = fmt.Errorf("详情页命中 WAF/错误页特征——该件记失败转人工，本程不重试硬闯；连续命中达熔断阈则整批停（docs/sources-nmpa.md §3）")

// nmpaWAFBreaker 详情连续 WAF 拦截熔断阈：连续这么多件命中即视站点级封锁，整批停。
// 404 删页（dead）不计入本阈：那是内容缺失不是封锁。
const nmpaWAFBreaker = 5

// jsUTF16Len JS 侧 string.length 口径（UTF-16 码元数）：Go 字符串字节数与其不等，
// 分块偏移必须按此推进，否则中文页会错位截断。
func jsUTF16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// fetchNMPAPageHTML 分块抽取当前页 document.documentElement.outerHTML 原始字节
// （每块原样拼接，不再加工）。防非推进死循环：块数超预算即报错。
//
// 自适应回退：脚本工具回传有内联上限（evaluate_in_page 支持 maxChars、本
// 端已显式请求最大值；老构建 evaluate 无此参数、默认约 15000 字节），超限时
// 结果被静默截断成坏 JSON。故解析失败时在**同偏移**以半块重试（下限
// nmpaMinChunkSize），后续沿用缩小后的块幅；到底仍失败则如实报错，不谎报完整。
func fetchNMPAPageHTML(ctx context.Context, b PageBrowser, pageID int) ([]byte, error) {
	var buf strings.Builder
	off := 0
	chunk := nmpaChunkSize
	for blocks := 0; blocks < 4096; blocks++ {
		raw, err := b.Evaluate(ctx, pageID, fmt.Sprintf(nmpaChunkJSFmt, off, chunk))
		if err != nil {
			return nil, err
		}
		i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
		var blk struct {
			Total int    `json:"total"`
			Chunk string `json:"chunk"`
		}
		ok := false
		if i >= 0 && j > i {
			if err := json.Unmarshal([]byte(raw[i:j+1]), &blk); err == nil {
				ok = true
			}
		}
		if !ok {
			if chunk <= nmpaMinChunkSize {
				return nil, fmt.Errorf("分块回传无法解析（块幅已降至下限 %d，off=%d）: %s", nmpaMinChunkSize, off, firstLine(raw))
			}
			chunk /= 2
			if chunk < nmpaMinChunkSize {
				chunk = nmpaMinChunkSize
			}
			continue
		}
		if blk.Chunk == "" {
			if buf.Len() == 0 && blk.Total > 0 {
				return nil, fmt.Errorf("分块抽取无进展（total=%d, off=%d）", blk.Total, off)
			}
			break
		}
		buf.WriteString(blk.Chunk)
		off += jsUTF16Len(blk.Chunk)
		if off >= blk.Total {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return []byte(buf.String()), nil
}

// writeNMPAPageGz 详情留证原子落盘：<slug>.html.gz（页面原始字节只经 gzip，不再加工）。
func writeNMPAPageGz(path string, html []byte) error {
	var zb bytes.Buffer
	zw := gzip.NewWriter(&zb)
	if _, err := zw.Write(html); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	tmp := path + ".part"
	if err := os.WriteFile(tmp, zb.Bytes(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// RunNMPAHarvest 栏目详情留证采集：读该栏目 list.json → 逐条（已存在
// <slug>.html.gz 即跳过，幂等续采）Open 详情页 → URL/WAF 核验 → 分块抽取
// outerHTML → gzip 原子留证。每篇之间 Interval 限速（下限 2s，sleep 贯穿 ctx）。
// WAF/错误页 → 单件记失败续采后续；连续命中达熔断阈 → 整批停（Partial=true）；
// 中断/其它失败 → Failed 逐条如实记录。
// 收尾写 harvest_report_<UTC ts>.json（含逐篇 sha256 与状态）。
func RunNMPAHarvest(ctx context.Context, b PageBrowser, dataDir, section string, o NMPAHarvestOptions, progress func(done, total int)) (NMPAHarvestReport, error) {
	return runNMPAHarvest(ctx, b, dataDir, section, o, progress, nil, nil, 0)
}

func runNMPAHarvest(ctx context.Context, b PageBrowser, dataDir, section string, o NMPAHarvestOptions,
	progress func(done, total int), clock *time.Time, pauseCh chan time.Duration, pauseDur time.Duration) (NMPAHarvestReport, error) {

	rep := NMPAHarvestReport{Section: section}
	if b == nil || !b.Enabled() {
		return rep, fmt.Errorf("浏览器辅助未启用：%s", Guidance)
	}
	if _, err := nmpaSectionBase(section); err != nil {
		return rep, err
	}
	if o.Interval <= 0 {
		o.Interval = nmpaDefaultDelay
	}
	if o.Interval < nmpaMinDelay {
		o.Interval = nmpaMinDelay
	}

	dir := nmpaDir(dataDir, section)
	listPath := filepath.Join(dir, "list.json")
	body, err := os.ReadFile(listPath)
	if err != nil {
		return rep, fmt.Errorf("读取栏目清单失败（%s）——请先运行该栏目列表任务: %w", listPath, err)
	}
	var entries []NMPAEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return rep, fmt.Errorf("清单 %s 解析失败: %w", listPath, err)
	}
	total := len(entries)
	if o.Limit > 0 && o.Limit < total {
		total = o.Limit
	}

	sleep := func(d time.Duration) error {
		if pauseCh != nil {
			select {
			case pauseCh <- d:
			case <-ctx.Done():
				return ctx.Err()
			}
			if clock != nil {
				*clock = clock.Add(pauseDur)
			}
			return nil
		}
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	}

	items := make([]nmpaHarvestItem, 0, total)
	requests := 0
	stopReason := ""
	wafStreak := 0 // 连续 WAF 件数（成功采到即归零；skipped 不算请求不动计数）

	for idx := 0; idx < total; idx++ {
		e := entries[idx]
		if err := ctx.Err(); err != nil {
			rep.Partial = true
			stopReason = err.Error()
			break
		}
		slug := NMPASlugFromURL(e.URL)
		dest := filepath.Join(dir, slug+".html.gz")
		item := nmpaHarvestItem{URL: e.URL, Slug: slug}
		if _, err := os.Stat(dest); err == nil {
			item.Status = "skipped"
			rep.Skipped++
			items = append(items, item)
			if progress != nil {
				progress(idx+1, total)
			}
			continue // 幂等续采：已有留证不重复抓
		}
		if !nmpaEntryAllowed(section, e.URL) {
			item.Status = "failed"
			item.Reason = "URL 硬校验不过"
			rep.Failed = append(rep.Failed, NMPAFail{URL: e.URL, Reason: item.Reason})
			items = append(items, item)
			if progress != nil {
				progress(idx+1, total)
			}
			continue
		}
		if requests > 0 {
			if err := sleep(o.Interval); err != nil {
				rep.Partial = true
				stopReason = err.Error()
				break
			}
		}
		requests++

		html, ferr := func() ([]byte, error) {
			pageID, err := b.Open(ctx, e.URL)
			if err != nil {
				return nil, fmt.Errorf("打开失败: %v", err)
			}
			defer func() { _ = b.ClosePage(context.WithoutCancel(ctx), pageID) }()
			href, err := b.Evaluate(ctx, pageID, nmpaHrefJS)
			if err != nil {
				return nil, err
			}
			href = strings.TrimSpace(href)
			if u, perr := url.Parse(href); perr != nil || !nmpaHostAllowed(section, u.Host) {
				return nil, fmt.Errorf("详情页主机核验不过: %s", firstLine(href))
			}
			probe, err := b.Evaluate(ctx, pageID, nmpaPageProbeJS)
			if err != nil {
				return nil, err
			}
			p := strings.TrimSpace(probe)
			switch {
			case p == "dead":
				return nil, errNMPADeadPage
			case p == "waf" || nmpaErrorPageRe.MatchString(p):
				return nil, errNMPAWAFPage
			}
			return fetchNMPAPageHTML(ctx, b, pageID)
		}()

		if ferr != nil {
			item.Status = "failed"
			item.Reason = ferr.Error()
			rep.Failed = append(rep.Failed, NMPAFail{URL: e.URL, Reason: ferr.Error()})
			items = append(items, item)
			rep.Partial = true
			if errors.Is(ferr, errNMPADeadPage) {
				if progress != nil { // 删页：记失败继续，不计熔断，也不重置连续计数
					progress(idx+1, total)
				}
				continue
			}
			if errors.Is(ferr, errNMPAWAFPage) {
				wafStreak++
				if wafStreak >= nmpaWAFBreaker {
					stopReason = fmt.Sprintf("连续 %d 件详情页命中 WAF/错误页——按站点级封锁处置，整批停止，绝不硬闯（docs/sources-nmpa.md §3）", wafStreak)
					break
				}
				if progress != nil {
					progress(idx+1, total)
				}
				continue // 单件污染不堵整批：转人工，后续篇目照限速继续
			}
			if progress != nil {
				progress(idx+1, total)
			}
			continue
		}
		sum := sha256.Sum256(html)
		if err := writeNMPAPageGz(dest, html); err != nil {
			item.Status = "failed"
			item.Reason = "留证写盘失败: " + err.Error()
			rep.Failed = append(rep.Failed, NMPAFail{URL: e.URL, Reason: item.Reason})
			items = append(items, item)
			rep.Partial = true
			break
		}
		item.Status = "fetched"
		item.File = filepath.Base(dest)
		item.SHA256 = hex.EncodeToString(sum[:])
		items = append(items, item)
		rep.Fetched++
		wafStreak = 0
		if progress != nil {
			progress(idx+1, total)
		}
	}
	if stopReason != "" {
		rep.Partial = true
	}
	if rep.Failed == nil {
		rep.Failed = []NMPAFail{}
	}

	doc := struct {
		NMPAHarvestReport
		ListPath   string            `json:"list_path"`
		StopReason string            `json:"stop_reason,omitempty"`
		FinishedAt string            `json:"finished_at"`
		Items      []nmpaHarvestItem `json:"items"`
	}{NMPAHarvestReport: rep, ListPath: listPath, StopReason: stopReason,
		FinishedAt: time.Now().UTC().Format(time.RFC3339), Items: items}
	rb, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return rep, err
	}
	repPath := filepath.Join(dir, "harvest_report_"+time.Now().UTC().Format("20060102T150405")+".json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return rep, err
	}
	if err := os.WriteFile(repPath, rb, 0o644); err != nil {
		return rep, err
	}
	rep.ReportPath = repPath
	return rep, nil
}
