// ecfrimport.go ECFR 现行版 part 级解析入库（用户拍板 2026-12-01：law 粒度按
// part；效力等级一律「联邦规章」；生效日期取 part 注记中的 FR 引用最新日期，
// 未来生效注记不取为生效日、如实列明；注记全部照录原文；一律 pending）。
//
// 写路径纪律：与 govcn/cellar/jp 同一 Importer；每部法归档其全部原文片段字节
// xml/ 层（DIV5 原文，哈希可回溯包体）；包级留证（incoming/us/ECFR/ +
// import_log）在采证阶段已完成，本 runner 默认离线，只读留证文件。
// 零猜测：条文号取 N 属性原文；名称取 part HEAD 原文；无正文的 [RESERVED]/XXX
// 结构占位与注记解不出生效日的 part 一律 skip 并逐条列明，绝不入库假条目。
//
// 同号 part 实核（49 包扫描）：CFR 的 part 号在 title 内跨章复用是源码事实，
// 冲突一律由源码证据裁决，绝不先到先得：
//   - HEAD 自带更细编号（如 N="101" 实为 PART 101-1/101-3/…）→ 按 HEAD 编号细分；
//   - 同编号且 HEAD 仅差「(CONTINUED)」→ 同一部法按章分段印刷，按原文顺序并入一法；
//   - 同编号不同章的平行 part → law_id 以章号区分、法名括注章 HEAD 原文；
//   - 仍无法区分 → conflict fail-closed 逐条转人工。
package ingest

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

// ECFRIngestOptions ECFR 批量入库参数。
type ECFRIngestOptions struct {
	DryRun bool // 只解析计数，不入库
}

// ECFRPartResult 单个 part 切片的处置结果。
type ECFRPartResult struct {
	LawID    string `json:"law_id"`
	Status   string `json:"status"` // ok/dry_run/merged/skip_dup_db/skip_reserved/skip_empty/skip_noname/skip_no_date/conflict/failed
	Articles int    `json:"articles"`
	Reason   string `json:"reason,omitempty"`
}

// ECFROrphanAppendix part 之外的章级附录（按拍板粒度不成法，逐条转人工）。
type ECFROrphanAppendix struct {
	File string `json:"file"`
	Ref  string `json:"ref"` // N 属性 + 首个 HEAD 摘要
}

// ECFRIngestReport 一个批量目录的全量入库报告。
type ECFRIngestReport struct {
	Packages        int                  `json:"packages"`
	Parts           int                  `json:"parts"` // part 切片总数（含并入的分段）
	Imported        int                  `json:"imported"`
	Articles        int                  `json:"articles"`
	Counts          map[string]int       `json:"counts"`
	FutureNoteParts int                  `json:"future_note_parts"` // 注记含未来生效日的法数
	SkippedNoDate   []ECFRPartResult     `json:"skipped_no_date,omitempty"`
	SkippedEmpty    []ECFRPartResult     `json:"skipped_empty,omitempty"`
	SkippedNoName   []ECFRPartResult     `json:"skipped_noname,omitempty"` // N/HEAD 原文皆空的结构性空壳（转人工）
	Conflicts       []ECFRPartResult     `json:"conflicts,omitempty"`      // 源码证据无法区分的同号 part（fail-closed 转人工）
	Failed          []ECFRPartResult     `json:"failed,omitempty"`
	OrphanAppendix  []ECFROrphanAppendix `json:"orphan_appendices,omitempty"`
	DryRun          bool                 `json:"dry_run,omitempty"`
}

var ecfrPkgNameRe = regexp.MustCompile(`ECFR-title(\d+)\.xml$`)

// ecfrAppendixOpenRe 用于在 part 切片间隙找章级附录（不成法，如实上报）。
var ecfrAppendixOpenRe = regexp.MustCompile(`<DIV\d[^>]*TYPE="APPENDIX"[^>]*>`)

// RunECFRIngest 解析入库 incoming/us/ECFR/ 全部现行包（按 title 号升序）。
// 单 part 失败不停摆；结束后计数与逐条清单如实（partial 语义 = Failed/Conflicts 非空）。
// 台账恒等式：Parts == 各状态计数之和；每 part 切片有且仅有一条状态记录。
func RunECFRIngest(dataDir string, db *store.DB, o ECFRIngestOptions) (*ECFRIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "ECFR")
	matches, err := filepath.Glob(filepath.Join(dir, "ECFR-title*.xml"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 ECFR 留证包（%s）——先跑 openlaw-us -collection ECFR -bulk 采证", dir)
	}
	sort.Slice(matches, func(i, j int) bool {
		return ecfrTitleNum(matches[i]) < ecfrTitleNum(matches[j])
	})
	rep := &ECFRIngestReport{Counts: map[string]int{}, DryRun: o.DryRun}
	fragment := filepath.Join(dataDir, "tmp-ecfr-part-fragment.xml")
	defer os.Remove(fragment)
	today := time.Now().UTC().Format("2006-01-02")
	for _, pkg := range matches {
		m := ecfrPkgNameRe.FindStringSubmatch(filepath.Base(pkg))
		if m == nil {
			return nil, fmt.Errorf("包文件名不符 ECFR-titleNN.xml: %s", pkg)
		}
		num, _ := strconv.Atoi(m[1])
		rep.Packages++
		data, err := os.ReadFile(pkg)
		if err != nil {
			return nil, fmt.Errorf("读取留证包失败: %w", err)
		}
		if err := parse.ECFRTitleCheck(data, num); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(pkg), err)
		}
		sum := sha256.Sum256(data)
		pkgSHA := hex.EncodeToString(sum[:])
		rel, _ := filepath.Rel(dataDir, pkg)
		url := fmt.Sprintf("https://www.govinfo.gov/bulkdata/ECFR/title-%d/ECFR-title%d.xml", num, num)
		slices, err := parse.ECFRPartSlices(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(pkg), err)
		}
		rep.OrphanAppendix = append(rep.OrphanAppendix, ecfrOrphanAppendices(data, slices, filepath.Base(pkg))...)
		refs := ecfrScanRefs(data, slices)
		groups := ecfrResolveGroups(refs, num)
		groupOf := make([]*ecfrGroup, len(slices))
		for _, g := range groups {
			for _, mi := range g.members {
				groupOf[mi] = g
			}
		}
		done := make([]bool, len(slices))
		for i := range slices {
			if done[i] {
				continue
			}
			g := groupOf[i]
			if g == nil { // 理论不达（resolve 保证全覆盖）；fail-closed 不静默丢段
				done[i] = true
				rep.Parts++
				rep.record(&rep.Failed, ECFRPartResult{LawID: fmt.Sprintf("us_ecfr_t%02d_?", num), Status: "failed", Reason: "未进入任何法分组（分组器缺陷）"})
				continue
			}
			if g.conflict != "" {
				for _, mi := range g.members {
					done[mi] = true
					rep.Parts++
					rep.record(&rep.Conflicts, ECFRPartResult{LawID: g.lawID, Status: "conflict", Reason: g.conflict + ecfrRefsBrief(refs, g.members)})
				}
				continue
			}
			// 逐成员分类；可导入成员进入合并集。
			var set []ecfrMemberPart
			for _, mi := range g.members {
				done[mi] = true
				rep.Parts++
				p, err := parse.ParseECFRPart(slices[mi].XML)
				if err != nil {
					rep.record(&rep.Failed, ECFRPartResult{LawID: fmt.Sprintf("us_ecfr_t%02d_?", num), Status: "failed", Reason: err.Error()})
					continue
				}
				head := strings.TrimSpace(p.Head)
				if head == "" {
					// 源码 N/HEAD 原文皆空的结构性空壳（多仅含 [Reserved] 附录壳）：
					// 不得造名，逐条如实上报 NODE 定位转人工。
					rep.record(&rep.SkippedNoName, ECFRPartResult{LawID: fmt.Sprintf("us_ecfr_t%02d_p?", num), Status: "skip_noname",
						Articles: len(p.Articles()), Reason: fmt.Sprintf("N/HEAD 原文皆空（NODE %s）", p.Node)})
					continue
				}
				switch {
				case p.Reserved:
					rep.record(nil, ECFRPartResult{LawID: g.lawID, Status: "skip_reserved", Reason: head})
					continue
				case !p.HasBody():
					rep.record(&rep.SkippedEmpty, ECFRPartResult{LawID: g.lawID, Status: "skip_empty", Reason: head})
					continue
				}
				set = append(set, ecfrMemberPart{idx: mi, slice: slices[mi].XML, p: p})
			}
			if len(set) == 0 {
				continue
			}
			var n int
			if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, g.lawID).Scan(&n); err != nil {
				return nil, err
			}
			if n > 0 {
				for range set {
					rep.record(nil, ECFRPartResult{LawID: g.lawID, Status: "skip_dup_db"})
				}
				continue
			}
			mp := ecfrMergeParts(set)
			name := strings.TrimSpace(set[0].p.Head)
			if len(set) > 1 && ecfrContRe.MatchString(name) {
				name = strings.TrimSpace(ecfrContRe.ReplaceAllString(name, "")) // 分段主段的 HEAD 亦可能带标记，取原文主名
			}
			if g.chapQual != "" {
				name += "（" + g.chapQual + "）"
			}
			arts := mp.Articles()
			if len(arts) == 0 {
				// part 级散段正文（无节结构）：全文即一节，显式打标不伪装。
				var texts []string
				for _, b := range mp.Blocks {
					if b.Kind == "text" || b.Kind == "heading" {
						texts = append(texts, b.Text)
					}
				}
				arts = []parse.Article{{No: parse.WholeArticleNo, Content: strings.Join(texts, "\n\n")}}
			}
			var strs []string
			for _, m := range set {
				strs = append(strs, m.p.Source)
				strs = append(strs, m.p.CitaNotes...)
			}
			dates := parse.ExtractFRDates(strs...)
			var eff, future string
			for _, d := range dates {
				if d <= today {
					eff = d
				} else if d > future {
					future = d
				}
			}
			if eff == "" {
				for _, m := range set {
					res := ECFRPartResult{LawID: g.lawID, Status: "skip_no_date", Reason: strings.TrimSpace(m.p.Head), Articles: len(m.p.Articles())}
					if future != "" {
						res.Reason += fmt.Sprintf("（注记仅见未来生效日 %s）", future)
					} else {
						res.Reason += "（SOURCE/CITA 注记未含可解日期）"
					}
					rep.record(&rep.SkippedNoDate, res)
				}
				continue
			}
			if future != "" {
				rep.FutureNoteParts++
			}
			notes := fmt.Sprintf("govinfo ECFR 现行包 part 级入库：%d CFR %s；留证 %s（sha256 %s）；解析器 %s",
				num, name, rel, pkgSHA, parse.ParserVersionECFR)
			if mp.Authority != "" {
				notes += "；授权注记照录：" + mp.Authority
			}
			if future != "" {
				notes += fmt.Sprintf("；修订注记含未来生效日 %s（不取为版本生效日，注记原文照录于正文）", future)
			}
			if len(mp.Dups) > 0 {
				notes += "；原文同号 div 重复：" + strings.Join(mp.Dups, "、") + "（源码事实，按原文顺序全文并入同一条号行）"
			}
			if g.note != "" {
				notes += "；" + g.note
			}
			if o.DryRun {
				for j := range set {
					rec := ECFRPartResult{LawID: g.lawID, Status: "dry_run"}
					if j == 0 {
						rec.Articles = len(arts)
					} else {
						rec.Reason = "同一法分段（归档含全部原文片段）"
					}
					rep.record(nil, rec)
				}
				rep.Articles += len(arts)
				continue
			}
			f, err := os.Create(fragment)
			if err != nil {
				return nil, err
			}
			for j, m := range set {
				if j > 0 {
					if _, err := f.Write([]byte("\n")); err != nil {
						f.Close()
						return nil, err
					}
				}
				if _, err := f.Write(m.slice); err != nil {
					f.Close()
					return nil, err
				}
			}
			if err := f.Close(); err != nil {
				return nil, err
			}
			im := &Importer{DataDir: dataDir, DB: db}
			_, err = im.Import(Request{
				DocID: g.lawID, LawID: g.lawID, LawName: name,
				EffectLevel: "联邦规章", VersionNo: eff + "修订",
				EffectiveDate: eff, SourceURL: url, SourceType: "us-govinfo-ecfr",
				ConfirmStatus: "pending", Lang: "eng", Notes: notes,
				PDFPath: fragment, Articles: arts,
				MDContent:     parse.ECFRPartMD(num, mp),
				ParserVersion: parse.ParserVersionECFR,
			})
			if err != nil {
				status := "failed"
				list := &rep.Failed
				if strings.Contains(err.Error(), "doc_id 已存在") {
					status, list = "skip_dup_db", nil
				}
				for j := range set {
					rec := ECFRPartResult{LawID: g.lawID, Status: status, Reason: fmt.Sprintf("导入失败已回滚: %v", err)}
					if status == "skip_dup_db" {
						rec.Reason = ""
					}
					if j > 0 && list != nil {
						rec.Reason = fmt.Sprintf("同法其余分段（%d 段一并失败已回滚）", len(set))
					}
					rep.record(list, rec)
				}
				continue
			}
			rep.Imported++
			rep.Articles += len(arts)
			rep.count("ok")
			for j := 1; j < len(set); j++ {
				rep.record(nil, ECFRPartResult{LawID: g.lawID, Status: "merged", Reason: "同一法分段并入（原文片段一并归档）"})
			}
		}
	}
	return rep, nil
}

func (r *ECFRIngestReport) record(list *[]ECFRPartResult, res ECFRPartResult) {
	r.count(res.Status)
	if list != nil {
		*list = append(*list, res)
	}
}

func (r *ECFRIngestReport) count(status string) { r.Counts[status]++ }

func ecfrTitleNum(path string) int {
	if m := ecfrPkgNameRe.FindStringSubmatch(filepath.Base(path)); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

var ecfrNumStripRe = regexp.MustCompile(`[^a-z0-9.]+`)

var ecfrHeadNumRe = regexp.MustCompile(`^(?:PARTS?|APPENDIXES?)\s+([0-9][0-9.,\-]*)`)

// ecfrNumKey part 编号 → law_id 片段（小写、非字母数字点折叠为单点）。
// N 缺失时回退 HEAD 首串编号，仍为空置 unnamed（noname 路径在入库前已拦）。
func ecfrNumKey(num, head string) string {
	key := strings.ToLower(strings.TrimSpace(num))
	if key == "" {
		if m := ecfrHeadNumRe.FindStringSubmatch(strings.ToUpper(head)); m != nil {
			key = strings.ToLower(m[1])
		}
	}
	key = ecfrNumStripRe.ReplaceAllString(key, ".")
	key = strings.Trim(key, ".")
	if key == "" {
		key = "unnamed"
	}
	return key
}

// ---- 同号 part 冲突裁决（源码证据，非先到先得） ----

// ecfrRef part 切片预扫描轻量信息（不整包重解析，供分组裁决）。
type ecfrRef struct {
	idx   int
	num   string // DIV5 N 属性原文
	node  string // DIV5 NODE 属性原文
	head  string // part 起始处首个 HEAD 摘要（空白折叠）
	chapN string // 所在章号（罗马→阿拉伯数字）；""=定位失败
	chap  string // 所在章 HEAD 原文（折叠空白）
}

// ecfrGroup 一部法（一个 law_id）对应的 part 切片集合；conflict 非空 = fail-closed 转人工。
type ecfrGroup struct {
	lawID    string
	chapQual string // 章级括注（章 HEAD 原文）；平行同号 part 消歧用
	note     string // 分段并入/源码重复披露（追加进 notes）
	conflict string
	members  []int // part 切片下标，原文顺序
}

type ecfrMemberPart struct {
	idx   int
	slice []byte
	p     *parse.ECFRPart
}

var ecfrAttrNodeRe = regexp.MustCompile(`\bNODE="([^"]*)"`)

// ecfrScanRefs 预扫描 part 切片属性与章归属（正则只读起始窗口，不整包解析）。
func ecfrScanRefs(data []byte, slices []parse.ECFRPartSlice) []ecfrRef {
	chaps := ecfrChapterIndex(data)
	refs := make([]ecfrRef, len(slices))
	for i, s := range slices {
		lt := bytes.IndexByte(s.XML, '>')
		open := s.XML[:lt+1]
		r := ecfrRef{idx: i}
		if m := ecfrAttrNRe.FindSubmatch(open); m != nil {
			r.num = strings.TrimSpace(string(m[1]))
		}
		if m := ecfrAttrNodeRe.FindSubmatch(open); m != nil {
			r.node = string(m[1])
		}
		win := s.XML[lt+1:]
		if len(win) > 8192 {
			win = win[:8192]
		}
		if h := ecfrHeadOpenRe.FindSubmatch(win); h != nil {
			r.head = strings.Join(strings.Fields(string(h[1])), " ")
		}
		if c := ecfrChapterAt(chaps, s.Start); c != nil {
			r.chapN, r.chap = c.num, c.head
		}
		refs[i] = r
	}
	return refs
}

type ecfrChapter struct {
	off  int
	num  string
	head string
}

var ecfrChapterOpenRe = regexp.MustCompile(`<DIV\d[^>]*TYPE="CHAPTER"[^>]*>\s*<HEAD>\s*([^<]{0,160})`)
var ecfrChapterNumRe = regexp.MustCompile(`^CHAPTERS?\s+([IVXLC]+|[0-9]+)`)

func ecfrChapterIndex(data []byte) []ecfrChapter {
	var out []ecfrChapter
	for _, m := range ecfrChapterOpenRe.FindAllSubmatchIndex(data, -1) {
		head := strings.Join(strings.Fields(string(data[m[2]:m[3]])), " ")
		out = append(out, ecfrChapter{off: m[0], num: ecfrChapterNum(head), head: head})
	}
	return out
}

// ecfrChapterAt 按字节偏移定位所属章（最近一个前置 CHAPTER 起始）。
func ecfrChapterAt(chaps []ecfrChapter, off int) *ecfrChapter {
	i := sort.Search(len(chaps), func(i int) bool { return chaps[i].off > off }) - 1
	if i < 0 {
		return nil
	}
	return &chaps[i]
}

func ecfrChapterNum(head string) string {
	m := ecfrChapterNumRe.FindStringSubmatch(strings.ToUpper(strings.TrimSpace(head)))
	if m == nil {
		return ""
	}
	if n, err := strconv.Atoi(m[1]); err == nil {
		return strconv.Itoa(n)
	}
	if v, ok := ecfrRomanToNum(m[1]); ok {
		return strconv.Itoa(v)
	}
	return ""
}

func ecfrRomanToNum(s string) (int, bool) {
	vals := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100}
	total := 0
	for i := 0; i < len(s); i++ {
		v, ok := vals[s[i]]
		if !ok {
			return 0, false
		}
		if i+1 < len(s) && v < vals[s[i+1]] {
			total += vals[s[i+1]] - v
			i++
			continue
		}
		total += v
	}
	return total, total > 0
}

var ecfrContRe = regexp.MustCompile(`(?i)\s*\(\s*CONTINUED\s*\)\s*$`)

func ecfrBaseKey(r ecfrRef) string {
	if r.num != "" {
		return ecfrNumKey(r.num, "")
	}
	return ecfrNumKey("", r.head)
}

func ecfrLawID(title int, key string) string {
	return fmt.Sprintf("us_ecfr_t%02d_p%s", title, key)
}

// ecfrResolveGroups 把一个包内全部 part 切片裁决为法分组（原文顺序，确定性）。
func ecfrResolveGroups(refs []ecfrRef, title int) []*ecfrGroup {
	var order []string
	buckets := map[string][]int{}
	for _, r := range refs {
		k := ecfrBaseKey(r)
		if _, ok := buckets[k]; !ok {
			order = append(order, k)
		}
		buckets[k] = append(buckets[k], r.idx)
	}
	var groups []*ecfrGroup
	for _, k := range order {
		idxs := buckets[k]
		if len(idxs) == 1 {
			groups = append(groups, &ecfrGroup{lawID: ecfrLawID(title, k), members: idxs})
			continue
		}
		groups = append(groups, ecfrResolveBucket(title, k, idxs, refs)...)
	}
	return ecfrDedupLawIDs(groups, refs, title)
}

// ecfrResolveBucket 同号桶内裁决：HEAD 细分 → CONTINUED 分段合并 → 章级括注。
func ecfrResolveBucket(title int, key string, idxs []int, refs []ecfrRef) []*ecfrGroup {
	// 1) HEAD 自带更细编号（PART 101-1 等）。
	sub := map[string][]int{}
	var subOrder []string
	for _, i := range idxs {
		rk := key
		if m := ecfrHeadNumRe.FindStringSubmatch(strings.ToUpper(refs[i].head)); m != nil {
			if k2 := ecfrNumKey(m[1], ""); k2 != "" && k2 != key {
				rk = k2
			}
		}
		if _, ok := sub[rk]; !ok {
			subOrder = append(subOrder, rk)
		}
		sub[rk] = append(sub[rk], i)
	}
	var out []*ecfrGroup
	for _, rk := range subOrder {
		if len(sub[rk]) == 1 {
			out = append(out, &ecfrGroup{lawID: ecfrLawID(title, rk), members: sub[rk]})
			continue
		}
		out = append(out, ecfrMergeContinuations(title, rk, sub[rk], refs)...)
	}
	return out
}

// ecfrMergeContinuations 「PART X—NAME (CONTINUED)」分段合并；未成段的（含无标记
// 主段）降级章级括注消歧。
func ecfrMergeContinuations(title int, key string, idxs []int, refs []ecfrRef) []*ecfrGroup {
	var primaries []int
	marked := map[int]bool{}
	for _, i := range idxs {
		if ecfrContRe.MatchString(refs[i].head) {
			marked[i] = true
		} else {
			primaries = append(primaries, i)
		}
	}
	taken := map[int]int{} // 分段 → 主段
	for _, pi := range primaries {
		base := strings.TrimSpace(ecfrContRe.ReplaceAllString(refs[pi].head, ""))
		if base == "" {
			continue
		}
		for _, mi := range idxs {
			if !marked[mi] || taken[mi] > 0 {
				continue
			}
			if strings.TrimSpace(ecfrContRe.ReplaceAllString(refs[mi].head, "")) == base {
				taken[mi] = pi
			}
		}
	}
	inMerge := map[int]bool{}
	var out []*ecfrGroup
	for _, pi := range primaries {
		var ms []int
		for _, mi := range idxs { // 原文顺序收段（主段在其自身位置）
			if mi == pi || taken[mi] == pi {
				ms = append(ms, mi)
			}
		}
		if len(ms) == 1 {
			continue // 无分段可并，降级章级消歧
		}
		for _, mi := range ms {
			inMerge[mi] = true
		}
		out = append(out, &ecfrGroup{lawID: ecfrLawID(title, key), members: ms,
			note: fmt.Sprintf("源码按章分段印刷共 %d 段，按原文顺序并入一法（各段 HEAD 照录于正文：%s）",
				len(ms), ecfrRefsHeads(refs, ms))})
	}
	var rest []int
	for _, i := range idxs {
		if !inMerge[i] {
			rest = append(rest, i)
		}
	}
	out = append(out, ecfrQualifyByChapter(title, key, rest, refs)...)
	return out
}

// ecfrQualifyByChapter 章级消歧：law_id 缀章号、法名括注章 HEAD 原文；
// 同章同号同 HEAD = 源码整段重复，并入一法如实披露；仍无法区分 = conflict。
func ecfrQualifyByChapter(title int, key string, idxs []int, refs []ecfrRef) []*ecfrGroup {
	var out []*ecfrGroup
	byChap := map[string][]int{}
	var order []string
	for _, i := range idxs {
		cn := refs[i].chapN
		if _, ok := byChap[cn]; !ok {
			order = append(order, cn)
		}
		byChap[cn] = append(byChap[cn], i)
	}
	for _, cn := range order {
		members := byChap[cn]
		if cn == "" {
			for _, i := range members {
				out = append(out, &ecfrGroup{lawID: ecfrLawID(title, key), conflict: "同号且章定位失败，源码证据不足以区分", members: []int{i}})
			}
			continue
		}
		headsEq := true
		for _, i := range members[1:] {
			if refs[i].head != refs[members[0]].head {
				headsEq = false
			}
		}
		g := &ecfrGroup{lawID: ecfrLawID(title, key) + "_c" + cn, chapQual: refs[members[0]].chap, members: members}
		if len(members) > 1 {
			if !headsEq {
				for _, i := range members {
					out = append(out, &ecfrGroup{lawID: ecfrLawID(title, key) + "_c" + cn, conflict: "同号同章且 HEAD 各异，转人工", members: []int{i}})
				}
				continue
			}
			g.note = fmt.Sprintf("源码整段重复共 %d 处（同章同号同 HEAD），按原文顺序并入一法", len(members))
		}
		out = append(out, g)
	}
	return out
}

// ecfrDedupLawIDs 跨桶 law_id 终检（HEAD 细分可能撞其他桶）：HEAD 一致则并入，否则 fail-closed。
func ecfrDedupLawIDs(groups []*ecfrGroup, refs []ecfrRef, title int) []*ecfrGroup {
	seen := map[string]*ecfrGroup{}
	var out []*ecfrGroup
	for _, g := range groups {
		if g.conflict != "" {
			out = append(out, g)
			continue
		}
		prev, ok := seen[g.lawID]
		if !ok {
			seen[g.lawID] = g
			out = append(out, g)
			continue
		}
		headsEq := true
		for _, i := range g.members {
			if refs[i].head != refs[prev.members[0]].head {
				headsEq = false
			}
		}
		if headsEq && prev.chapQual == g.chapQual {
			prev.members = append(prev.members, g.members...)
			if prev.note == "" {
				prev.note = "源码同号 div 按原文顺序并入一法"
			}
			continue
		}
		out = append(out, &ecfrGroup{lawID: g.lawID, conflict: "law_id 跨桶相撞且证据不足以区分", members: g.members})
	}
	return out
}

func ecfrRefsHeads(refs []ecfrRef, idxs []int) string {
	var parts []string
	for _, i := range idxs {
		parts = append(parts, refs[i].head)
	}
	return strings.Join(parts, " / ")
}

func ecfrRefsBrief(refs []ecfrRef, idxs []int) string {
	var parts []string
	for _, i := range idxs {
		parts = append(parts, fmt.Sprintf("%s NODE %s", refs[i].head, refs[i].node))
	}
	return "：" + strings.Join(parts, "；")
}

// ecfrMergeParts 组内合并为单一 ECFRPart：分段 HEAD 以 heading 块按原文顺序插前，
// Cita/Source 照录拼接，条号重复清单按合并后块重算。
func ecfrMergeParts(set []ecfrMemberPart) *parse.ECFRPart {
	primary := set[0].p
	mp := &parse.ECFRPart{Num: primary.Num, Node: primary.Node, Head: primary.Head}
	blocks := append([]parse.ECFRBlock{}, primary.Blocks...)
	mp.CitaNotes = append(mp.CitaNotes, primary.CitaNotes...)
	var srcs, auths []string
	addUniq := func(list []string, v string) []string {
		v = strings.TrimSpace(v)
		if v == "" {
			return list
		}
		for _, x := range list {
			if x == v {
				return list
			}
		}
		return append(list, v)
	}
	srcs = addUniq(srcs, primary.Source)
	auths = addUniq(auths, primary.Authority)
	for _, m := range set[1:] {
		if h := strings.TrimSpace(m.p.Head); h != "" {
			blocks = append(blocks, parse.ECFRBlock{Kind: "heading", Text: h})
		}
		blocks = append(blocks, m.p.Blocks...)
		mp.CitaNotes = append(mp.CitaNotes, m.p.CitaNotes...)
		srcs = addUniq(srcs, m.p.Source)
		auths = addUniq(auths, m.p.Authority)
	}
	mp.Blocks = blocks
	mp.Source = strings.Join(srcs, "；")
	mp.Authority = strings.Join(auths, "；")
	mp.Dups = parse.ECFRDupArticleNos(blocks)
	return mp
}

// ecfrOrphanAppendices 在 part 切片间隙找 TYPE="APPENDIX" div（章级附录）：
// 按 part 粒度拍板不成法，逐条上报转人工，绝不悄悄丢文。
func ecfrOrphanAppendices(data []byte, slices []parse.ECFRPartSlice, file string) []ECFROrphanAppendix {
	var out []ECFROrphanAppendix
	off := 0
	for _, s := range slices {
		if s.Start > off {
			out = append(out, ecfrAppendicesIn(data[off:s.Start], file)...)
		}
		if end := s.Start + len(s.XML); end > off {
			off = end
		}
	}
	out = append(out, ecfrAppendicesIn(data[off:], file)...)
	return out
}

var ecfrAttrNRe = regexp.MustCompile(`\bN="([^"]*)"`)
var ecfrHeadOpenRe = regexp.MustCompile(`<HEAD>\s*([^<]{0,120})`)

func ecfrAppendicesIn(gap []byte, file string) []ECFROrphanAppendix {
	var out []ECFROrphanAppendix
	for _, loc := range ecfrAppendixOpenRe.FindAllIndex(gap, -1) {
		ref := ""
		if m := ecfrAttrNRe.FindSubmatch(gap[loc[0]:loc[1]]); m != nil {
			ref = string(m[1])
		}
		tail := gap[loc[1]:min(loc[1]+4096, len(gap))]
		if h := ecfrHeadOpenRe.FindSubmatch(tail); h != nil {
			if ref != "" {
				ref += " "
			}
			ref += strings.Join(strings.Fields(string(h[1])), " ")
		}
		out = append(out, ECFROrphanAppendix{File: file, Ref: ref})
	}
	return out
}
