// nmpa.go 国家药监局 nmpa.gov.cn 通道的离线入库层（docs/sources-nmpa.md §4 拍板
// 2026-12-02：全生命周期——征求意见稿→现行→已废止均收，政策解读也收；§5 通道方案
// 走 govlist 先例，采集留证由 browser 层负责）。本文件绝不联网：只读留证
// <dataDir>/incoming/nmpa/<section>/<slug>.html.gz（页面原始字节只经 gzip，绝不再加工）。
// 纪律与 vn/govcn 同源：
//   - 新条目一律 confirm_status=pending（机器不裁决，人工闸口）；
//   - 缺数如实转人工不猜：栏目目录不在八码内 → fail-closed 逐件转人工不入库；
//     公布日与施行日均无 → skip_no_date；文件名非 slug 形态（详情页 URL 尾部
//     17 位数字，非此形态时 browser 层回退 sha256(URL) hex 前 16 位）→ 留证契约
//     不符转人工；law_id=doc_id=nmpa_<slug>；
//   - 幂等：document 已有 nmpa_ 行即 skip_dup_db；
//   - 层级取来源自署（docs/sources-nmpa.md §4：栏目自署照录）：详情 meta 主题分类
//     含「规范性文件」或命中其余三级 → 以详情自署为准（详情更具体，非机器裁决），
//     与栏目默认不一致时 Notes 双记；否则用 NMPASectionLevels 栏目默认并在 Notes
//     注明「栏目自署口径」；
//   - 生效日：正文明示「自YYYY年M月D日起施行/实施/生效」→ 明示（inferred=false）；
//     「自发布之日起施行/实施/生效」→ eff=publish（inferred=true，Notes 声明）；
//     皆无 → eff=publish inferred=true（VN 先例「仅公布日时推断标注」）；publish
//     亦无 → skip_no_date。VersionNo=eff（govcn 先例）；
//   - 已废止也收（拍板 2）：有「自YYYY年M月D日起废止」→ ExpireDate 照录；无日期 →
//     仅 Notes 标注「来源自署已废止，废止日期缺失」，ExpireDate 留空，不得拒收；
//   - 征求意见稿（拍板 3）：层级征求意见稿；意见反馈截止日照录进 Notes；沿革组
//     关联后续正式版待人工（本 runner 不做组关联，group_code 不写）；
//   - 文种为公告/通知/函，正文「第X条」多为被引法规条文（govcn 先例）→ 一律
//     WholeTextMode=true；标题为「关于(废止|修改|停止执行)」类再加 WholeTextForce。
package ingest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/store"
)

// nmpaSourceType document.source_type 取值（来源与获取方式如实标注）。
const nmpaSourceType = "nmpa.gov.cn 栏目浏览留证（BrowserOS 真实浏览）"

// NMPASectionLevels 栏目目录码 → 默认效力等级（docs/sources-nmpa.md §4：八栏目；
// 公文子栏目详情页面包屑自署即「规范性文件」，不另设「公文」取值）。map 本体导出
// 供测试对齐（与 store schema v22 CHECK / DeriveJurisdiction / nationalEffectLevels
// 三方一致由门禁保证）；八码之外的目录 = 未知栏目 → fail-closed 逐件转人工。
var NMPASectionLevels = map[string]string{
	"xzhgfxwj": "规范性文件", // 法规文件 / 行政规范性文件
	"gzwjyp":   "规范性文件", // 公文文件 / 药品
	"gzwjylqx": "规范性文件", // 公文文件 / 医疗器械
	"gzwjhzhp": "规范性文件", // 公文文件 / 化妆品
	"gzwjzh":   "规范性文件", // 公文文件 / 综合
	"ggtg":     "公告通告",  // 公告通告
	"zhcjd":    "政策解读",  // 政策解读
	"zhqyj":    "征求意见稿", // 征求意见
	// nbmgzh 部门规章（§7 差额对账补入，2026-12-07）：面包屑自署即「部门规章」，
	// 既有 CN 级无需扩枚举；已废止令的废止日期照 v21 零区间先例落条目。
	"nbmgzh": "部门规章", // 部门规章（含历史卫生部/食药监总局令）
}

// nmpaSectionCodes 八码定序（报错信息与遍历用）。
func nmpaSectionCodes() []string {
	codes := make([]string, 0, len(NMPASectionLevels))
	for c := range NMPASectionLevels {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes
}

// nmpaSlugRe 留证文件名 slug 形态：详情页 URL 尾部 17 位数字，或回退形态
// sha256(URL) hex 前 16 位（browser 层契约，docs/sources-nmpa.md §5）。
var nmpaSlugRe = regexp.MustCompile(`^[0-9]{17}$|^[0-9a-f]{16}$`)

// nmpaTitleSuffixRe 详情页 <title> 站点后缀清理。
var nmpaTitleSuffixRe = regexp.MustCompile(`\s*(?:[-–—|—]|_{1,2})\s*国家(?:药品)?监督管理局\s*$`)

// nmpaBodyRe 正文容器：div class="text"，回退 class="wenzhang"（实查形态；
// 精确 class 同 govcn 惯例，防 header__content 等前缀噪声）。
var nmpaBodyRe = regexp.MustCompile(`(?i)<div\b[^>]*class="(?:text|wenzhang)"[^>]*>`)

// nmpaTrRe meta 表行（索引号/主题分类/发布日期；ggtg 详情无 meta 表属常态）。
var nmpaTrRe = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)

var (
	nmpaIndexNoRe = regexp.MustCompile(`索引号\s*[:：]?\s*(\S+)`)
	nmpaTopicRe   = regexp.MustCompile(`主题分类\s*[:：]?\s*(.*)`)
	nmpaPubMetaRe = regexp.MustCompile(`发布日期\s*[:：]?\s*([0-9]{4}[-./][0-9]{1,2}[-./][0-9]{1,2}日?|[0-9]{4}年[0-9]{1,2}月[0-9]{1,2}日)`)
)

// 正文内日期与状态标记（docs/sources-nmpa.md §5 实查形态）。
var (
	nmpaPubTimeRe = regexp.MustCompile(`发布时间\s*[:：]\s*([0-9]{4}-[0-9]{1,2}-[0-9]{1,2}|[0-9]{4}年[0-9]{1,2}月[0-9]{1,2}日)`)
	nmpaCNDateRe  = regexp.MustCompile(`[0-9]{4}年[0-9]{1,2}月[0-9]{1,2}日`)
	nmpaEffFromRe = regexp.MustCompile(`自\s*([0-9]{4})年([0-9]{1,2})月([0-9]{1,2})日?起\s*(?:施行|实施|生效)`)
	nmpaEffPubRe  = regexp.MustCompile(`自(?:本公告)?发布之日起(?:施行|实施|生效)`)
	nmpaExpireRe  = regexp.MustCompile(`自\s*([0-9]{4})年([0-9]{1,2})月([0-9]{1,2})日起\s*废止`)
	nmpaDocNoRe   = regexp.MustCompile(`[\p{Han}A-Za-z0-9]{2,15}〔[0-9]{4}〕[0-9]+号`)
	// samr 令号另式（2026-12-09 实查）：总局令第 53 号，无〔〕年份。
	nmpaSAMRDocNoRe = regexp.MustCompile(`[^\s（）()]{2,25}令第[0-9]+号`)
	// samr 详情页标记：gztitle 标题 / gzpub 自署发布机关（照录）。
	nmpaSAMRGZTitleRe = regexp.MustCompile(`(?s)<p class="gztitle">(.*?)</p>`)
	nmpaSAMRBPubRe    = regexp.MustCompile(`(?s)<div class="gzpub">(.*?)</div>`)
	nmpaFeedbackRe    = regexp.MustCompile(`意见反馈截止日期?[^\n]{0,40}`)
)

// nmpaRepealedMark 来源自署已废止标记（正文或 meta 状态行，照录不裁决）。
const nmpaRepealedMark = "已废止"

// NMPAIngestOptions 入库参数。Section 空 = 全部八栏目；非空 = 只处理该栏目目录
// （八码之外报错）。DryRun 只计数不写库不写文件；Limit>0 只处理前 N 件。
type NMPAIngestOptions struct {
	Section string
	Limit   int
	DryRun  bool
}

// NMPAItem 单件留证的处理明细（栏目 + 文件名 + 转人工原因）。
type NMPAItem struct {
	Slug    string `json:"slug"`
	Section string `json:"section"`
	File    string `json:"file"`
	Reason  string `json:"reason,omitempty"`
}

// NMPAIngestReport 入库台账。每件留证有且仅有一个状态桶，恒等式：
// Files == Imported + Skipped + Failed + Counts["dry_run"]（Pages == Files；
// Failed == len(FailedItems)；Skipped 计 skip_dup_db 与 skip_no_date；
// Imported == Counts["ok"]；Failed 含未知栏目目录与解析/导入失败，均 fail-closed 转人工）。
type NMPAIngestReport struct {
	Files       int            `json:"files"`
	Pages       int            `json:"pages"`
	Imported    int            `json:"imported"`
	Skipped     int            `json:"skipped"`
	Failed      int            `json:"failed"`
	Counts      map[string]int `json:"counts"`
	Items       []NMPAItem     `json:"items,omitempty"`
	FailedItems []NMPAItem     `json:"failed_items,omitempty"`
	DryRun      bool           `json:"dry_run,omitempty"`
}

// bucket 计一件（恒等式的唯一入口，防止某桶漏计）。
func (r *NMPAIngestReport) bucket(list *[]NMPAItem, it NMPAItem, status string) {
	r.Counts[status]++
	switch status {
	case "ok":
		r.Imported++
	case "failed":
		r.Failed++
	case "dry_run":
	default: // skip_*
		r.Skipped++
	}
	if list != nil {
		*list = append(*list, it)
	}
}

// nmpaFile 待处理的一件留证。
type nmpaFile struct {
	path    string
	section string
	known   bool // 目录码在 NMPASectionLevels 内；false = 未知栏目 → fail-closed
}

// RunNMPAIngest 逐件 gunzip → 解析详情页 → 裁决入库（同一 Importer 写路径）。
// 单件失败不停摆；台账恒等式见 NMPAIngestReport 注释；已入库 → skip_dup_db（幂等）。
func RunNMPAIngest(dataDir string, db *store.DB, o NMPAIngestOptions) (*NMPAIngestReport, error) {
	if o.Section != "" {
		if _, ok := NMPASectionLevels[o.Section]; !ok {
			return nil, fmt.Errorf("未知 NMPA 栏目 %q（已知九码：%s）", o.Section, strings.Join(nmpaSectionCodes(), " "))
		}
	}
	root := filepath.Join(dataDir, "incoming", "nmpa")
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) == 0 {
		return nil, fmt.Errorf("未找到 NMPA 留证（%s）——先由 browser 层跑 NMPA 栏目浏览留证", root)
	}
	var plan []nmpaFile
	for _, de := range dirs {
		if !de.IsDir() {
			continue
		}
		if o.Section != "" && de.Name() != o.Section {
			continue
		}
		_, known := NMPASectionLevels[de.Name()]
		matches, err := filepath.Glob(filepath.Join(root, de.Name(), "*.html.gz"))
		if err != nil {
			return nil, err
		}
		sort.Strings(matches)
		for _, p := range matches {
			plan = append(plan, nmpaFile{path: p, section: de.Name(), known: known})
		}
	}
	if len(plan) == 0 {
		return nil, fmt.Errorf("未找到 NMPA 留证（%s）——先由 browser 层跑 NMPA 栏目浏览留证", root)
	}
	if o.Limit > 0 && len(plan) > o.Limit {
		plan = plan[:o.Limit]
	}
	rep := &NMPAIngestReport{Files: len(plan), DryRun: o.DryRun, Counts: map[string]int{}}

	im := &Importer{DataDir: dataDir, DB: db}
	for _, f := range plan {
		base := filepath.Base(f.path)
		slug := strings.TrimSuffix(base, ".html.gz")
		it := NMPAItem{Slug: slug, Section: f.section, File: base}
		rep.Pages++

		// 未知栏目目录：栏目→层级映射无从依据，fail-closed 逐件转人工，不入库不猜。
		if !f.known {
			it.Reason = fmt.Sprintf("未知栏目目录 %q：不在八码（%s）内，层级无从依据——转人工归类", f.section, strings.Join(nmpaSectionCodes(), " "))
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}
		if !nmpaSlugRe.MatchString(slug) {
			it.Reason = "留证文件名非 slug 形态（17 位数字或 sha256 hex 前 16 位）——留证契约不符，转人工"
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}
		lawID := "nmpa_" + slug

		raw, err := vnGunzip(f.path)
		if err != nil {
			it.Reason = fmt.Sprintf("留证 gunzip 失败: %v", err)
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}
		d, err := parseNMPADetail(string(raw))
		if err != nil {
			it.Reason = fmt.Sprintf("解析失败: %v", err)
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}
		if strings.TrimSpace(d.Title) == "" {
			it.Reason = "标题为空（不造名）：" + base
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}

		// 幂等：document 已有 nmpa_ 行 = 已入库。
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.bucket(&rep.Items, it, "skip_dup_db")
			continue
		}

		// 层级：详情自署（主题分类）优先于栏目默认，二者互记（详情更具体，非机器裁决）。
		sectionLevel := NMPASectionLevels[f.section]
		level, levelNote := nmpaResolveLevel(f.section, sectionLevel, d.Topic)

		// 公布日：meta 发布日期 → 正文发布时间 → 正文落款日期；皆无 → skip_no_date。
		publish, pubNote := d.PubMeta, "公布日取 meta 发布日期"
		if publish == "" {
			if m := nmpaPubTimeRe.FindStringSubmatch(d.MD); m != nil {
				if v := govcnNormalizeDate(m[1]); v != "" {
					publish, pubNote = v, "公布日取正文发布时间"
				}
			}
		}
		if publish == "" {
			if ms := nmpaCNDateRe.FindAllString(d.MD, -1); len(ms) > 0 {
				if v := govcnNormalizeDate(ms[len(ms)-1]); v != "" { // 末位 ≈ 落款日期（govcn 先例）
					publish, pubNote = v, "公布日取正文落款日期"
				}
			}
		}
		if publish == "" {
			it.Reason = "meta 发布日期、正文发布时间与落款日期皆缺失（不得推断造数，转人工）：" + base
			rep.bucket(&rep.Items, it, "skip_no_date")
			continue
		}
		// 生效日：明示施行日 → 非推断；「自发布之日起施行」→ 公布日推断并声明；
		// 皆无 → 公布日推断（VN 先例「仅公布日时推断标注」）。
		eff, inferred, effNote := "", false, ""
		if m := nmpaEffFromRe.FindStringSubmatch(d.MD); m != nil {
			v := govcnNormalizeDate(m[1] + "年" + m[2] + "月" + m[3] + "日")
			if v == "" {
				it.Reason = "正文明示施行日非法（" + m[0] + "）——转人工核查：" + base
				rep.bucket(&rep.FailedItems, it, "failed")
				continue
			}
			eff, effNote = v, "生效日取正文明示施行日（"+m[0]+"）"
		} else if m := nmpaEffPubRe.FindString(d.MD); m != "" {
			eff, inferred = publish, true
			effNote = "生效日按「" + m + "」取公布日（effective_date_inferred）"
		} else {
			eff, inferred = publish, true
			effNote = "页面未标注施行日，生效日按公布日推断（仅公布日时推断标注，effective_date_inferred）"
		}

		// 废止：已废止也收（拍板 2）；有明示废止日照录，无日期仅 Notes 标注。
		expire := ""
		repealNote := ""
		if strings.Contains(d.FullText, nmpaRepealedMark) {
			if m := nmpaExpireRe.FindStringSubmatch(d.FullText); m != nil {
				v := govcnNormalizeDate(m[1] + "年" + m[2] + "月" + m[3] + "日")
				if v == "" {
					it.Reason = "正文明示废止日非法（" + m[0] + "）——转人工核查：" + base
					rep.bucket(&rep.FailedItems, it, "failed")
					continue
				}
				expire, repealNote = v, "来源自署已废止，废止日照录："+m[0]
			} else {
				repealNote = "来源自署已废止，废止日期缺失（ExpireDate 留空，待人工补）"
			}
		}

		issuer := "国家药品监督管理局"
		if strings.Contains(d.FullText, "国家药监局综合司") {
			issuer = "国家药监局综合司"
		}
		if samr := strings.TrimSpace(d.Issuer); samr != "" {
			issuer = samr // samr gzpub 自署（照录，不改写）
		}

		srcNote := fmt.Sprintf("nmpa.gov.cn 栏目浏览留证入库")
		if strings.TrimSpace(d.Issuer) != "" {
			srcNote = "栏目浏览留证入库（详情页 samr.gov.cn 外链，host 白名单 a 案 2026-12-08）"
		}
		notes := []string{
			srcNote + fmt.Sprintf("：%s；%s", levelNote, pubNote),
			fmt.Sprintf("文号：%s；索引号：%s", orAbsent(d.DocNo, "未提取"), orAbsent(d.IndexNo, "未载（详情无 meta 表）")),
			effNote,
		}
		if repealNote != "" {
			notes = append(notes, repealNote)
		}
		if f.section == "zhqyj" {
			if m := nmpaFeedbackRe.FindString(d.FullText); m != "" {
				notes = append(notes, "征求意见截止照录："+strings.TrimSpace(m))
			}
			notes = append(notes, "征求意见稿：沿革组关联后续正式版待人工（本 runner 不做组关联，group_code 不写）")
		}
		rel, _ := filepath.Rel(dataDir, f.path)
		notes = append(notes, "留证 "+rel+"；详情页 URL 未随留证携带，source_url 如实留空")

		if o.DryRun {
			rep.bucket(&rep.Items, it, "dry_run")
			continue
		}
		_, err = im.Import(Request{
			DocID: lawID, LawID: lawID,
			LawName: d.Title, Issuer: issuer,
			EffectLevel: level, VersionNo: eff,
			EffectiveDate: eff, EffectiveDateInferred: inferred,
			ExpireDate: expire, PublishDate: publish,
			SourceType: nmpaSourceType,
			// Lang 留空（默认 zho）。
			ConfirmStatus: "pending", Notes: strings.Join(notes, "；"),
			PDFPath:        f.path, // 留证 html.gz 即源文件（VN 先例）
			MDContent:      d.MD,   // 正文转 Markdown 显式提供（MDPath 留空）
			WholeTextMode:  true,   // 公告/通知/函，正文「第X条」多为引文（govcn 先例）
			WholeTextForce: govcnDecisionTitleRe.MatchString(d.Title),
		})
		if err != nil {
			if strings.Contains(err.Error(), "doc_id 已存在") {
				rep.bucket(&rep.Items, it, "skip_dup_db")
				continue
			}
			it.Reason = fmt.Sprintf("导入失败已回滚: %v", err)
			rep.bucket(&rep.FailedItems, it, "failed")
			continue
		}
		rep.bucket(nil, it, "ok")
	}
	return rep, nil
}

// nmpaResolveLevel 层级裁决（docs/sources-nmpa.md §4：栏目自署照录）：详情主题分类
// 命中库内四级 → 以详情自署为准（详情更具体，非机器裁决），与栏目默认不一致时 Notes
// 双记；主题分类为空或未命中 → 栏目默认并注明栏目自署口径。
func nmpaResolveLevel(section, sectionLevel, topic string) (level, note string) {
	topic = strings.TrimSpace(topic)
	detail := ""
	switch {
	case topic == "":
	case strings.Contains(topic, "规范性文件"):
		detail = "规范性文件"
	case topic == "公告通告" || topic == "政策解读" || topic == "征求意见稿":
		detail = topic
	}
	if detail != "" {
		note = fmt.Sprintf("层级「%s」按详情自署主题分类「%s」（栏目 %s 默认「%s」口径一致）", detail, topic, section, sectionLevel)
		if detail != sectionLevel {
			note = fmt.Sprintf("层级「%s」以详情自署主题分类「%s」为准（栏目 %s 默认「%s」，与详情不一致，双记待人工）", detail, topic, section, sectionLevel)
		}
		return detail, note
	}
	note = fmt.Sprintf("层级「%s」按栏目自署口径（栏目 %s）", sectionLevel, section)
	if topic != "" {
		note += fmt.Sprintf("；主题分类原文「%s」未命中库内层级，照录不裁决", topic)
	}
	return sectionLevel, note
}

// nmpaDetail 详情页解析产物。
type nmpaDetail struct {
	Title    string
	MD       string // 正文容器 → Markdown
	FullText string // 正文 + meta 行文本（废止/落款/截止日期的检索域，不含脚本噪声）
	Topic    string // meta 主题分类（可空；ggtg 详情无 meta 表）
	IndexNo  string // meta 索引号（留证引用，进 Notes）
	PubMeta  string // meta 发布日期（ISO，非法即空）
	DocNo    string // 文号（〔〕内含年份；samr 令号另式，见 nmpaSAMRDocNoRe）
	Issuer   string // 自署发布机关（samr gzpub，照录；空则调用方取默认）
}

// parseNMPADetail 解析 NMPA 详情页 HTML：标题取 <title>（去站点后缀）；meta 取
// 表格行文本；正文取 div.text/wenzhang（divSpan 深度配对，复用 govcn 实现）。
// 正文容器缺失/过短即报错（绝不静默入库），由调用方 fail-closed 转人工。
func parseNMPADetail(h string) (*nmpaDetail, error) {
	if strings.Contains(h, `<p class="gztitle">`) {
		// samr.gov.cn 外链页（nbmgzh host 白名单 a 案 2026-12-08 放行）：页面
		// 形态不同，按页面特征派发（留证不带 URL）；nmpa 自站页无 gztitle，
		// samr 页无 div.text/wenzhang，二者不歧义。
		return parseNMPASAMRDetail(h)
	}
	d := &nmpaDetail{}
	if m := govcnTitleRe.FindStringSubmatch(h); m != nil {
		title := strings.TrimSpace(m[1])
		// 标题脏 HTML 清洗（2026-12-08 nbmgzh 实查）：站内 <title> 自带转义
		// 标签（如 &lt;font color=red&gt;(废止)&lt;/font&gt;，废止件标记），先解
		// 实体再剥标签，照录可见文字；不洗则 HTML 残迹入库。
		title = strings.TrimSpace(govcnTagRe.ReplaceAllString(govcnUnescape(title), ""))
		for {
			t2 := strings.TrimSpace(nmpaTitleSuffixRe.ReplaceAllString(title, ""))
			if t2 == title {
				break
			}
			title = t2
		}
		d.Title = title
	}
	var metaLines []string
	for _, rm := range nmpaTrRe.FindAllStringSubmatch(h, -1) {
		// </td> 补空格：去标签后标签列与值列不得粘连（否则 \S+ 越界吞并下一列）。
		text := strings.Join(strings.Fields(govcnUnescape(govcnTagRe.ReplaceAllString(strings.ReplaceAll(rm[1], "</td>", " </td>"), ""))), " ")
		if text == "" {
			continue
		}
		metaLines = append(metaLines, text)
		if d.IndexNo == "" {
			if m := nmpaIndexNoRe.FindStringSubmatch(text); m != nil {
				d.IndexNo = m[1]
			}
		}
		if d.Topic == "" {
			if m := nmpaTopicRe.FindStringSubmatch(text); m != nil {
				d.Topic = strings.TrimSpace(m[1])
			}
		}
		if d.PubMeta == "" {
			if m := nmpaPubMetaRe.FindStringSubmatch(text); m != nil {
				d.PubMeta = govcnNormalizeDate(m[1])
			}
		}
	}
	start, end, ok := divSpan(h, nmpaBodyRe)
	if !ok {
		return nil, fmt.Errorf("详情页缺少 div.text/wenzhang 正文容器——页面形态与 NMPA 实查不符，转人工核查")
	}
	d.MD = govcnToMarkdown(h[start:end])
	if len([]rune(d.MD)) < 50 {
		return nil, fmt.Errorf("正文容器缺失或过短（%d 字）——页面形态与 NMPA 实查不符，转人工核查", len([]rune(d.MD)))
	}
	d.FullText = d.MD + "\n" + strings.Join(metaLines, "\n")
	if m := nmpaDocNoRe.FindString(d.FullText); m != "" {
		d.DocNo = m
	}
	return d, nil
}

// parseNMPASAMRDetail 解析 samr.gov.cn 详情页（2026-12-09 实查）：正文无
// 容器包裹，为散落 <p> 元素，边界 <p class="gztitle"> → <div class="gzbluebotline">；
// gztitle 即标题，gztz 令号线（含公布/施行日，照录留正文供施行日/废止日
// 检索域照常工作），gzpub 自署发布机关（照录），发布时间入 PubMeta。
// 边界/正文过短即报错，绝不静默入库。
func parseNMPASAMRDetail(h string) (*nmpaDetail, error) {
	d := &nmpaDetail{}
	if m := nmpaSAMRGZTitleRe.FindStringSubmatch(h); m != nil {
		d.Title = strings.TrimSpace(govcnUnescape(govcnTagRe.ReplaceAllString(m[1], "")))
	}
	if m := nmpaSAMRBPubRe.FindStringSubmatch(h); m != nil {
		// gzpub 自署发布声明（「国家市场监督管理总局发布」）：机关名照录，
		// 去尾部动词「发布」（gzpub 是声明句非机关名）。
		d.Issuer = strings.TrimSuffix(strings.TrimSpace(govcnUnescape(govcnTagRe.ReplaceAllString(m[1], ""))), "发布")
	}
	if m := nmpaPubTimeRe.FindStringSubmatch(h); m != nil {
		d.PubMeta = govcnNormalizeDate(m[1])
	}
	i := strings.Index(h, `<p class="gztitle">`)
	j := strings.Index(h, `<div class="gzbluebotline">`)
	if i < 0 || j <= i {
		return nil, fmt.Errorf("samr 详情页缺 gztitle/gzbluebotline 正文边界——页面形态与实查不符，转人工核查")
	}
	md := govcnToMarkdown(h[i:j])
	// 剔 gztitle 行（另存 Title）；gztz 令号线照录留正文。
	if d.Title != "" {
		if k := strings.Index(md, d.Title); k >= 0 {
			md = strings.TrimSpace(md[:k] + md[k+len(d.Title):])
		}
	}
	if len([]rune(md)) < 50 {
		return nil, fmt.Errorf("samr 正文缺失或过短（%d 字）——页面形态与实查不符，转人工核查", len([]rune(md)))
	}
	d.MD = md
	d.FullText = d.Title + "\n" + md
	if m := nmpaSAMRDocNoRe.FindString(d.FullText); m != "" {
		d.DocNo = strings.TrimSpace(m)
	}
	return d, nil
}

// orAbsent 诚实展示：缺失字段如实标注，不留空含糊。
func orAbsent(v, absent string) string {
	if strings.TrimSpace(v) == "" {
		return absent
	}
	return v
}
