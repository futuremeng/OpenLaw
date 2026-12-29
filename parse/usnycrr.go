// usnycrr.go：22 NYCRR（纽约州法院系统统一规则汇编）逐节页面解析器。
// 载体：nycourts.gov 规则页自署链接到 Cornell LII 的 HTML 结构化承载
// （法院系统指定的现行文本载体，docs/sources-states.md §1.2 试点批）。
// 页面形态：逐节一页（22-NYCRR-<节号>），内容区在 'text' content area
// 注释标记之后、statereg-note（修订注记）之前；节号与节题在 h1。
// 修订注记（Amended … N.Y. State Register … eff. 日期）逐条照录，
// 最晚生效日为该节现行修订日（来源原文，不猜）。
package parse

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// ParserVersionNY22 22 NYCRR 逐节页面解析器版本。
const ParserVersionNY22 = ParserVersion + "+nycrr22-us"

// NY22Section 一节规则（页面直供的结构化事实）。
type NY22Section struct {
	SecNo   string // 节号（如 500.2）
	PartNo  int    // 归属 part（500/1250…，按节号首位段）
	Title   string // 节题（h1 照录，去 "N.Y. Comp. Codes R. & Regs. Tit. 22" 前缀）
	Body    string // 正文（内容区去标签、空白归一）
	Amended string // 最晚修订生效日（statereg-note 的 eff. 日期照录，空=无注记）
}

var (
	ny22H1Re         = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	ny22TagRe        = regexp.MustCompile(`<[^>]+>`)
	ny22EffRe        = regexp.MustCompile(`(?is)<effectivedate>\s*([^<]+?)\s*</effectivedate>`)
	ny22SecNoRe      = regexp.MustCompile(`§\s*(\d+(?:\.\d+)*)`)
	ny22ContentStart = "text' content area"
)

// ParseNY22SectionPage 解析一页 22 NYCRR 节页面。fail-closed：无 h1 节题、
// 内容区缺失、正文为空一律报错，不采空壳。
func ParseNY22SectionPage(raw []byte) (*NY22Section, error) {
	s := string(raw)
	h1m := ny22H1Re.FindStringSubmatch(s)
	if h1m == nil {
		return nil, fmt.Errorf("页面无 h1 节题")
	}
	heading := strings.TrimSpace(ny22TagRe.ReplaceAllString(h1m[1], ""))
	heading = html.UnescapeString(strings.Join(strings.Fields(heading), " "))
	secm := ny22SecNoRe.FindStringSubmatch(heading)
	if secm == nil {
		return nil, fmt.Errorf("h1 无 § 节号: %q", heading)
	}
	// 节题 = 标题去掉 § 号与法学引注前缀（照录剩余部分）
	title := heading
	if i := strings.Index(title, " - "); i >= 0 {
		title = strings.TrimSpace(title[i+3:])
	}
	// 内容区：'text' content area 注释之后、首个 statereg-note 之前
	i := strings.Index(s, ny22ContentStart)
	if i < 0 {
		return nil, fmt.Errorf("无 'text' content area 标记")
	}
	seg := s[i+len(ny22ContentStart):]
	if j := strings.Index(seg, `<div class="statereg-note">`); j >= 0 {
		seg = seg[:j]
	}
	body := html.UnescapeString(ny22TagRe.ReplaceAllString(seg, " "))
	body = strings.Join(strings.Fields(body), " ")
	if len([]rune(body)) < 20 {
		return nil, fmt.Errorf("内容区正文为空（%d 字节）——不采空壳", len(body))
	}
	partNo := 0
	if _, err := fmt.Sscanf(secm[1], "%d", &partNo); err != nil {
		return nil, fmt.Errorf("节号解析失败 %q", secm[1])
	}
	sec := &NY22Section{SecNo: secm[1], PartNo: partNo, Title: title, Body: body}
	// 最晚修订生效日：statereg-note 在正文截断点之后，故 eff. 日期在整页扫
	// （effectivedate 只出现在注记区，不会混入正文）。
	var effs []string
	for _, m := range ny22EffRe.FindAllStringSubmatch(s, -1) {
		effs = append(effs, strings.TrimSpace(m[1]))
	}
	if len(effs) > 0 {
		sortDatesDesc(effs)
		sec.Amended = effs[0]
	}
	return sec, nil
}

// sortDatesDesc 把 M/D/YYYY 形态的日期按真实时间降序（解析失败者沉底，
// 保原文序不猜）。
func sortDatesDesc(xs []string) {
	type pd struct {
		s       string
		y, m, d int
		ok      bool
	}
	ps := make([]pd, 0, len(xs))
	for _, s := range xs {
		var y, m, d int
		ok, _ := fmt.Sscanf(s, "%d/%d/%d", &m, &d, &y)
		ps = append(ps, pd{s: s, y: y, m: m, d: d, ok: ok == 3})
	}
	for i := 0; i < len(ps); i++ {
		for j := i + 1; j < len(ps); j++ {
			less := false
			switch {
			case ps[i].ok && ps[j].ok:
				less = ps[i].y*10000+ps[i].m*100+ps[i].d < ps[j].y*10000+ps[j].m*100+ps[j].d
			case !ps[i].ok && ps[j].ok:
				less = true
			}
			if less {
				ps[i], ps[j] = ps[j], ps[i]
			}
		}
	}
	for i := range ps {
		xs[i] = ps[i].s
	}
}
