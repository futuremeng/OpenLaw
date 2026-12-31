// frimport.go Federal Register 行政命令批量解析入库（读 incoming/us/FR/ 年度 zip
// 留证包，默认离线；docs/sources-us.md 2026-12-28 整合轮）。law 粒度 = 一令一法：
// 每份 <EXECORD> 是一部行政命令，effect_level 一律「行政命令」，生效日取
// EXECORDR 原文签署日（"of January 19, 2025" 解析，解不出 skip_no_date），
// 刊期日入 publish_date；节级拆分本轮不做（FP 段标记跨年报格式漂移未实核，
// 全文即一节显式打标，挂账见 sources-us.md），一律 pending。
//
// 写路径纪律：与 govcn/cellar/jp/ecfr/comps 同一 Importer；年度 zip 留证
// （incoming/us/FR/FR-YYYY.zip + import_log 逐包 sha256）在采证阶段已完成，
// 本 runner 默认离线，zip 内逐日 XML 从留证读取，不重复下载。
// 零猜测：EXECORDR 缺失或编号/签署日解不出的 EXECORD 不成令，逐条上报
// skip_unparsed 转人工，绝不入库假条目。
package ingest

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// FROPSEOptions FR 行政命令批量入库参数。
type FROPSEOptions struct {
	DryRun bool     // 只解析计数，不入库
	Years  []string // 限定年度（空=全部；版本链重刊入账只跑涉事年度用）
}

// FROEOResult 单份行政命令的处置结果。
type FROEOResult struct {
	LawID  string `json:"law_id"`
	Status string `json:"status"` // ok/dry_run/skip_dup_db/skip_no_date/skip_noname/skip_unparsed/failed
	Reason string `json:"reason,omitempty"`
	EO     string `json:"eo,omitempty"` // 行政命令编号（skip_unparsed 时定位用）
}

// FROPSEIngestReport 批量目录全量入库报告（恒等式：每份 EXECORD 恰一条状态）。
type FROPSEIngestReport struct {
	Packages int            `json:"packages"` // 年度 zip 留证包数
	Issues   int            `json:"issues"`   // 解析的日报期数
	Execords int            `json:"execords"` // 包内 EXECORD 节点总数
	Imported int            `json:"imported"` // 入库的行政命令数
	EOYears  []string       `json:"eo_years"` // 实际入库的年度（如实盘点）
	Counts   map[string]int `json:"counts"`
	Unparsed []FROEOResult  `json:"skipped_unparsed,omitempty"`
	NoDate   []FROEOResult  `json:"skipped_no_date,omitempty"`
	NoName   []FROEOResult  `json:"skipped_noname,omitempty"`
	Failed   []FROEOResult  `json:"failed,omitempty"`
	// Conflicts 同号重刊待入账清单（干跑态，判据照录；实跑入账后清空）。
	Conflicts []FROEOResult `json:"conflicts,omitempty"`
	DryRun    bool          `json:"dry_run,omitempty"`
}

var (
	frZipNameRe    = regexp.MustCompile(`^FR-(\d{4})\.zip$`)
	frIssueEntryRe = regexp.MustCompile(`FR-\d{4}-\d{2}-\d{2}\.xml$`) // zip 内日报期文件名
)

// RunFROPSEIngest 解析入库 incoming/us/FR/ 全部年度 zip 中的行政命令
// （按年度升序）。单包失败不停摆；结束后计数与逐条清单如实。
func RunFROPSEIngest(dataDir string, db *store.DB, o FROPSEOptions) (*FROPSEIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "FR")
	matches, err := filepath.Glob(filepath.Join(dir, "FR-*.zip"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 FR 年度 zip 留证包（%s）——先跑 openlaw-us -collection FR -bulk 采证", dir)
	}
	sort.Slice(matches, func(i, j int) bool { return filepath.Base(matches[i]) < filepath.Base(matches[j]) })
	if len(o.Years) > 0 {
		want := map[string]bool{}
		for _, y := range o.Years {
			want[y] = true
		}
		var kept []string
		for _, m := range matches {
			if want[frZipYear(m)] {
				kept = append(kept, m)
			}
		}
		matches = kept
	}
	rep := &FROPSEIngestReport{Counts: map[string]int{}, DryRun: o.DryRun}
	yearSet := map[string]bool{}
	for _, zpath := range matches {
		year := frZipYear(zpath)
		zr, err := zip.OpenReader(zpath)
		if err != nil {
			rep.record(&rep.Failed, FROEOResult{LawID: "us_fr_" + year, Status: "failed", Reason: "年度 zip 打开失败: " + err.Error()})
			continue
		}
		rep.Packages++
		entries := zr.File
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
		for _, fe := range entries {
			if fe.FileInfo().IsDir() || !strings.HasSuffix(fe.Name, ".xml") {
				continue
			}
			rc, err := fe.Open()
			if err != nil {
				rep.record(&rep.Failed, FROEOResult{LawID: "us_fr_" + year, Status: "failed", EO: fe.Name, Reason: "zip 条目打开失败: " + err.Error()})
				continue
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				rep.record(&rep.Failed, FROEOResult{LawID: "us_fr_" + year, Status: "failed", EO: fe.Name, Reason: "zip 条目读取失败: " + err.Error()})
				continue
			}
			set, err := parse.ExtractFRResDocs(data)
			if err != nil {
				// 只有日报期文件名才 fail-closed；zip 内附属 XML 如实不成令。
				if frIssueEntryRe.MatchString(filepath.Base(fe.Name)) {
					rep.record(&rep.Failed, FROEOResult{LawID: "us_fr_" + year, Status: "failed", EO: fe.Name, Reason: err.Error()})
				}
				continue
			}
			rep.Issues++
			slices, sliceErr := parse.ExecutiveOrderSlices(data)
			if sliceErr != nil && len(slices) == 0 {
				rep.record(&rep.Failed, FROEOResult{LawID: "us_fr_" + year, Status: "failed", EO: fe.Name, Reason: sliceErr.Error()})
			}
			// 恒等式：每份 EXECORD 恰一条状态——切片器在位时以原文切片为准
			// 盘点（含解不出的），解不出的逐条 skip_unparsed 上报不静默丢。
			valid := map[int]bool{}
			for _, eo := range set.EOs {
				valid[eo.RawIndex] = true
			}
			total := len(set.EOs)
			if sliceErr == nil {
				total = len(slices)
				for i := range slices {
					if valid[i] {
						continue
					}
					rep.record(&rep.Unparsed, FROEOResult{LawID: "us_fr_" + year,
						Status: "skip_unparsed", EO: fmt.Sprintf("%s EXECORD#%d", filepath.Base(fe.Name), i),
						Reason: "EXECORD 标识行缺失或解不出（不造名，转人工）"})
				}
			}
			rep.Execords += total
			for _, eo := range set.EOs {
				var raw []byte
				if sliceErr == nil && eo.RawIndex < len(slices) {
					raw = slices[eo.RawIndex]
				}
				status := frIngestEO(db, dataDir, year, fe.Name, set, eo, raw, o, rep)
				if status == "ok" {
					yearSet[year] = true
				}
			}
		}
		zr.Close()
	}
	for y := range yearSet {
		rep.EOYears = append(rep.EOYears, y)
	}
	sort.Strings(rep.EOYears)
	return rep, nil
}

// frIngestEO 单份行政命令的处置（返回终态，计数已记入报告）。raw 为该 EO 的
// EXECORD 原文字节切片（归档 xml/ 层用；缺失时 fail-closed 拒入）。
func frIngestEO(db *store.DB, dataDir, year, entry string, set *parse.FRPresDocSet, eo parse.FRExecutiveOrder, raw []byte, o FROPSEOptions, rep *FROPSEIngestReport) string {
	lawID := "us_fr_eo" + eo.Number
	// 解析器版本如实标识（item 584 方案①）：标识行放宽形态命中（缺 of/无日期）
	// 走派生形态 fr-us-ident-relaxed，登记册按派生形态认可，不笼统报主版本。
	pv := parse.ParserVersionFR
	if eo.IdentVariant {
		pv = parse.ParserVersionFREOIdentRelaxed
	}
	notes := frEOBaseNotes(eo, set, year, entry, pv)
	switch {
	case eo.SignDate == "":
		rep.record(&rep.NoDate, FROEOResult{LawID: lawID, Status: "skip_no_date", EO: eo.Number,
			Reason: "EXECORDR 签署日解不出：" + eo.IdentText})
		return "skip_no_date"
	case strings.TrimSpace(eo.Title) == "":
		rep.record(&rep.NoName, FROEOResult{LawID: lawID, Status: "skip_noname", EO: eo.Number,
			Reason: "无标题 <HD>（不造名；EXECORDR：" + eo.IdentText + "）"})
		return "skip_noname"
	case len(eo.Blocks) == 0:
		rep.record(&rep.NoName, FROEOResult{LawID: lawID, Status: "skip_noname", EO: eo.Number,
			Reason: "正文块为空（不造文）"})
		return "skip_noname"
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
		rep.record(&rep.Failed, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number, Reason: err.Error()})
		return "failed"
	}
	if n > 0 {
		// 同号重刊判定（拍板 559 选②，2026-12-31）：已入库版本的刊期日（document.publish_date）
		// 与本份不同 → 同号重刊 → 第二份按版本链入账（干跑报重刊待入账，实跑入账，依据照录）；
		// 同刊期 → 真重复 skip_dup_db（重复就是重复，不进版本链）。
		ingIssue := frIngestedIssue(db, lawID)
		if ingIssue != "" && set.IssueDate != "" && ingIssue != set.IssueDate {
			textSame := frTextSame(db, lawID, eo.Body())
			kind := "重刊同文"
			if !textSame {
				kind = "修订重刊"
			}
			if o.DryRun {
				rep.record(&rep.Conflicts, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number,
					Reason: fmt.Sprintf("同号重刊（版本链待入账）：刊期 %s → %s 重刊（%s）；签署日同 %s", ingIssue, set.IssueDate, kind, eo.SignDate)})
				return "failed"
			}
			if _, err := frVersionIngest(dataDir, db, lawID, year, entry, set, eo, raw, textSame); err != nil {
				rep.record(&rep.Failed, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number, Reason: err.Error()})
				return "failed"
			}
			rep.record(nil, FROEOResult{LawID: lawID, Status: "ok", EO: eo.Number,
				Reason: "版本链入账（" + kind + "第二份）：刊期 " + set.IssueDate + " 重刊，已入库版本闭合于该日"})
			rep.Imported++
			return "ok"
		}
		rep.record(nil, FROEOResult{LawID: lawID, Status: "skip_dup_db", EO: eo.Number})
		return "skip_dup_db"
	}
	if o.DryRun {
		rep.record(nil, FROEOResult{LawID: lawID, Status: "dry_run", EO: eo.Number})
		return "dry_run"
	}
	if len(raw) == 0 {
		rep.record(&rep.Failed, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number,
			Reason: "EXECORD 原文字节切片缺失（切片器缺陷），拒入不归档假证"})
		return "failed"
	}
	// 全文即一节：单条 article 承载 EO 全文（节级拆分挂账，显式打标不伪装）。
	// 原始层归档：EXECORD 原文切片经 Importer 落 xml/ 层（同 ECFR 片段归档纪律）。
	arts := []parse.Article{{No: parse.WholeArticleNo, Content: eo.Body()}}
	fragment := filepath.Join(dataDir, "tmp-fr-eo-fragment.xml")
	if err := os.WriteFile(fragment, raw, 0o644); err != nil {
		rep.record(&rep.Failed, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number, Reason: "切片落盘失败: " + err.Error()})
		return "failed"
	}
	defer os.Remove(fragment)
	im := &Importer{DataDir: dataDir, DB: db}
	_, err := im.Import(Request{
		DocID: lawID, LawID: lawID, LawName: frEOLawName(eo),
		EffectLevel: "行政命令", VersionNo: eo.SignDate + "签署",
		EffectiveDate: eo.SignDate, PublishDate: set.IssueDate,
		SourceURL:  fmt.Sprintf("https://www.govinfo.gov/bulkdata/FR/%s/FR-%s.zip", year, year),
		SourceType: "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		WholeTextMode: true, Articles: arts, PDFPath: fragment,
		MDContent:     frEOMD(eo, set),
		DocForm:       "US-EO",
		ParserVersion: pv,
	})
	if err != nil {
		status := "failed"
		reason := fmt.Sprintf("导入失败已回滚: %v", err)
		if strings.Contains(err.Error(), "doc_id 已存在") {
			status, reason = "skip_dup_db", ""
		}
		var list *[]FROEOResult
		if status != "skip_dup_db" {
			list = &rep.Failed
		}
		rep.record(list, FROEOResult{LawID: lawID, Status: status, EO: eo.Number, Reason: reason})
		return status
	}
	rep.Imported++
	rep.count("ok")
	return "ok"
}

// frEOBaseNotes 入库与节级拆分重建共用的 notes 底账（字段同源，不各写一份
// 防漂移）；解析器版本参数化（全文形态=fr-us，节级形态=fr-us-sec）。
func frEOBaseNotes(eo parse.FRExecutiveOrder, set *parse.FRPresDocSet, year, entry, parserVersion string) string {
	sum := sha256.Sum256([]byte(eo.Body()))
	rel := filepath.Join("incoming", "us", "FR", "FR-"+year+".zip")
	notes := fmt.Sprintf("govinfo Federal Register 行政命令入库：%s（EXECORDR 照录）；刊期 %s（%s 期）；留证 %s 内 %s（命令正文 sha256 %s）；解析器 %s",
		eo.IdentText, set.IssueDateText, entry, rel, entry, hex.EncodeToString(sum[:]), parserVersion)
	if set.IssueDate != "" {
		notes += fmt.Sprintf("；刊期日 %s", set.IssueDate)
	}
	if eo.Title != "" {
		notes += "；标题照录：" + eo.Title
	}
	if eo.SignDateText != "" {
		notes += "；签署日原文照录：" + eo.SignDateText
	}
	return notes
}

func (r *FROPSEIngestReport) record(list *[]FROEOResult, res FROEOResult) {
	r.count(res.Status)
	if list != nil {
		*list = append(*list, res)
	}
}

func (r *FROPSEIngestReport) count(status string) { r.Counts[status]++ }

func frZipYear(path string) string {
	if m := frZipNameRe.FindStringSubmatch(filepath.Base(path)); m != nil {
		return m[1]
	}
	return strings.TrimSuffix(filepath.Base(path), ".zip")
}

// frEOLawName 法名：EXECORDR 与标题原文并置（照录不加工）。
func frEOLawName(eo parse.FRExecutiveOrder) string {
	name := eo.IdentText
	if eo.Title != "" {
		name += "—" + eo.Title
	}
	return name
}

// frEOMD 行政命令 → Markdown 正文（标识行与块按原文顺序）。
func frEOMD(eo parse.FRExecutiveOrder, set *parse.FRPresDocSet) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", frEOLawName(eo))
	fmt.Fprintf(&md, "刊期：Federal Register %s No. %s（%s）\n\n", set.Volume, set.IssueNo, set.IssueDateText)
	for _, b := range eo.Blocks {
		if b.Kind == "heading" {
			fmt.Fprintf(&md, "## %s\n\n", b.Text)
		} else {
			fmt.Fprintf(&md, "%s\n\n", b.Text)
		}
	}
	return strings.TrimRight(md.String(), "\n") + "\n"
}
