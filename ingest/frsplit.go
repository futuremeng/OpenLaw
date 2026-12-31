// frsplit.go 行政命令节级拆分重建（P3 第二件，2026-12-31）。
//
// 背景：1,297 令现为令级入库（全文即一节，article_no=全文），引文只能指到令。
// 本 runner 读同一批 incoming/us/FR/ 年度 zip 留证（默认离线，不重复下载），
// 对库内已有的 EO 逐份尝试按原文段落结构拆到节级：
//
//	可拆判据（parse.SplitFREOSections，fail-closed）：≥2 个段落级节标记
//	  （Section/Sec. + 节号）且节号严格递增；否则保持全文即一节显式打标，
//	  不硬造层级。实核普查 1,327 份：1,242 可拆、85 不可拆（零标记 67 /
//	  单标记 4 / 非严格递增 14）。
//	恒等纪律：Preamble + 各节以 Body() 同款分隔符拼接必须逐字节还原原文
//	  （机器自检，不过即 skip_identity 拒重建）。
//	序言：首标记前的段落归 article_no=序言（结构标签，与「全文」同一精神——
//	  原文无此名，不伪装成节也不丢可检索层）。
//	条号：SEC. <节号照录>.（与 COMPS 口径同款，如 SEC. 1.1.）。
//
// 重建路径：dropSameDayDoc 清旧行（document/law_version/article 等）→ 同一
// Importer 重导（同 law_id/doc_id/版本链/留证切片，parser_version 升为
// openlaw-parse/0.1.0+fr-us-sec）→ 复跑幂等：已拆分者零写入，不可拆者不动。
// 复核状态：重建回落 pending，例外条款机器确认复跑（-auto-confirm，幂等）
// 按四判据重新落判——判据③经通道登记册的派生版本血缘认可 fr-us-sec。
package ingest

import (
	"archive/zip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// FROSectionSplitOptions 节级拆分重建参数。
type FROSectionSplitOptions struct {
	DryRun bool // 只解析计数，不清库不重建
}

// FROEOResult 复用 frimport.go 的单条处置结果。

// FROSectionSplitReport 全量重建报告（恒等式：Execords = Rebuilt + KeptWhole +
// SkipIdentity + SkipNotInDB + SkipAlreadySplit + Failed）。
type FROSectionSplitReport struct {
	Packages         int `json:"packages"`           // 年度 zip 留证包数
	Issues           int `json:"issues"`             // 解析的日报期数
	Execords         int `json:"execords"`           // 扫到的 EXECORD 总数
	Rebuilt          int `json:"rebuilt"`            // 节级拆分重建的令数
	KeptWhole        int `json:"kept_whole"`         // 不可拆保持全文即一节
	SkipIdentity     int `json:"skip_identity"`      // 恒等自检不过（拒重建）
	SkipNotInDB      int `json:"skip_not_in_db"`     // 库内无此令（重刊/挂账/非 EO 文书，拆分期不建库）
	SkipAlreadySplit int `json:"skip_already_split"` // 已拆分（复跑幂等）
	Failed           int `json:"failed"`
	// ArticlesAfter 条文总数度量（2027-01-01 订正，546 挂账 14 条重计重叠修复）：
	// 实跑＝实库口径——运行结束后实取 us_fr_eo% 全部条文（含序言/保持全文/
	// 重刊第二份），与四桶对账恒等一致；干跑＝按 law_id 去重的增量估算。
	// 旧口径按令逐份累加，同号重刊第二份走 SkipAlreadySplit 时把签署本条数
	// 重复计入（13719/14388 两例 6+8=14 条），度量 8,885 而实库 8,937。
	ArticlesAfter int           `json:"articles_after"`
	Detail        []FROEOResult `json:"rebuilt_detail,omitempty"`
	KeptDetail    []FROEOResult `json:"kept_whole_detail,omitempty"`
	FailedDetail  []FROEOResult `json:"failed_detail,omitempty"`
	DryRun        bool          `json:"dry_run,omitempty"`
}

// RunFROSectionSplit 对库内 EO 逐份执行节级拆分重建（按年度升序）。
// 单份失败不停摆；恒等式计数如实。
func RunFROSectionSplit(dataDir string, db *store.DB, o FROSectionSplitOptions) (*FROSectionSplitReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "FR")
	matches, err := filepath.Glob(filepath.Join(dir, "FR-*.zip"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 FR 年度 zip 留证包（%s）", dir)
	}
	sort.Slice(matches, func(i, j int) bool { return filepath.Base(matches[i]) < filepath.Base(matches[j]) })
	rep := &FROSectionSplitReport{DryRun: o.DryRun}
	// 干跑增量度量的去重账（实跑不用：终态一律实库实取）。
	counted := map[string]bool{}
	for _, zpath := range matches {
		year := frZipYear(zpath)
		zr, err := zip.OpenReader(zpath)
		if err != nil {
			rep.Failed++
			rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: "us_fr_" + year,
				Status: "failed", Reason: "年度 zip 打开失败: " + err.Error()})
			continue
		}
		rep.Packages++
		entries := zr.File
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
		for _, fe := range entries {
			if fe.FileInfo().IsDir() || !strings.HasSuffix(fe.Name, ".xml") ||
				!frIssueEntryRe.MatchString(filepath.Base(fe.Name)) {
				continue
			}
			rc, err := fe.Open()
			if err != nil {
				rep.Failed++
				rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: "us_fr_" + year,
					Status: "failed", EO: fe.Name, Reason: "zip 条目打开失败: " + err.Error()})
				continue
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				rep.Failed++
				rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: "us_fr_" + year,
					Status: "failed", EO: fe.Name, Reason: "zip 条目读取失败: " + err.Error()})
				continue
			}
			set, err := parse.ExtractFRResDocs(data)
			if err != nil {
				rep.Failed++
				rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: "us_fr_" + year,
					Status: "failed", EO: fe.Name, Reason: err.Error()})
				continue
			}
			rep.Issues++
			slices, sliceErr := parse.ExecutiveOrderSlices(data)
			if sliceErr != nil {
				rep.Failed++
				rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: "us_fr_" + year,
					Status: "failed", EO: fe.Name, Reason: sliceErr.Error()})
			}
			for _, eo := range set.EOs {
				rep.Execords++
				var raw []byte
				if sliceErr == nil && eo.RawIndex < len(slices) {
					raw = slices[eo.RawIndex]
				}
				frSplitOne(db, dataDir, year, fe.Name, set, eo, raw, o, rep, counted)
			}
		}
		zr.Close()
	}
	if !o.DryRun {
		// 实库口径终态度量（订正见 ArticlesAfter 字段注）：重建/跳过/保持/重刊
		// 全部形态一锅实取，度量与实库恒等，不再有逐份累加的重计面。
		_ = db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id LIKE 'us_fr_eo%'`).Scan(&rep.ArticlesAfter)
	}
	return rep, nil
}

// frSplitOne 单份 EO 的拆分处置。counted 为干跑度量去重账（law_id → 已计）。
func frSplitOne(db *store.DB, dataDir, year, entry string, set *parse.FRPresDocSet, eo parse.FRExecutiveOrder, raw []byte, o FROSectionSplitOptions, rep *FROSectionSplitReport, counted map[string]bool) {
	lawID := "us_fr_eo" + eo.Number
	artsCleared := false // 库内无行可校形态（半态/修复路径），可拆性仍按原文判定
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
		rep.Failed++
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number, Reason: err.Error()})
		return
	}
	if n == 0 {
		// 库内无此 doc 的三种实核处置（2026-12-31 实跑事故回归）：
		// ① 同号重刊/定档已以另一 doc_id 入账且刊期日即本份刊期日 → 真挂账，
		//    如实 SkipNotInDB（拆分期不建第二份库）；
		// ② 同法已有重刊版本而本份签署版本缺席（前次 drop 吞了序 1）→ 修复
		//    重建：失效日闭合于重刊刊期日，版本序 1（下方重刊链闭合路径）；
		// ③ 同法无任何版本无任何 doc（前次失败半态）→ 修复重建。
		var nVer, nIssue int
		_ = db.QueryRow(`SELECT COUNT(*) FROM law_version WHERE law_id=?`, lawID).Scan(&nVer)
		_ = db.QueryRow(`SELECT COUNT(*) FROM law_version WHERE law_id=? AND effective_date=?`,
			lawID, set.IssueDate).Scan(&nIssue)
		if nVer > 0 && nIssue > 0 {
			rep.SkipNotInDB++
			return
		}
		if nVer > 0 && len(raw) == 0 {
			rep.SkipNotInDB++
			return
		}
		// 修复路径：继续走可拆性判定与重建（artsCleared 同语义：库内无行可校形态）
		artsCleared = true
	} else {
		// 复跑幂等：已是节级形态零写入；不可拆形态（全文+fr-us）保持不动。
		// 条文已清而 document 尚存（前次失败残留的半态：drop 提交后 import 未成）：
		// 按可拆重建路径修——dropSameDayDoc 补清 document 残行后重导，复跑可收敛。
		var pv, no string
		err := db.QueryRow(`SELECT COALESCE(parser_version,''), COALESCE(article_no,'') FROM article
		WHERE doc_id=? ORDER BY article_id LIMIT 1`, lawID).Scan(&pv, &no)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				rep.Failed++
				rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number, Reason: err.Error()})
				return
			}
			artsCleared = true // 无条文：半态修复路径（可拆性仍按原文判，不编造形态）
		}
		if pv == parse.ParserVersionFRSections {
			rep.SkipAlreadySplit++
			// 干跑度量去重：同号重刊第二份遍历到的 lawID 若已计过条数，不再累加
			// （14 条重计重叠的修复面之一；实跑终态走实库实取，不经此路）。
			if !counted[lawID] {
				var nArts int
				_ = db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id=?`, lawID).Scan(&nArts)
				rep.ArticlesAfter += nArts
				counted[lawID] = true
			}
			return
		}
		// 放宽形态（13494/13739 类，fr-us-ident-relaxed）的全文件与主版本
		// 同形态同等待遇：条号全文即整本文档，不得误报 failed（续裁③
		// 实跑复现）。
		wholeDoc := no == parse.WholeArticleNo &&
			(pv == parse.ParserVersionFR || pv == parse.ParserVersionFREOIdentRelaxed)
		if !artsCleared && !wholeDoc {
			rep.Failed++
			rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed", EO: eo.Number,
				Reason: fmt.Sprintf("库内形态非预期（解析器 %q 条号 %q），不轻动", pv, no)})
			return
		}
	}
	sp, ok := parse.SplitFREOSections(&eo)
	if !ok {
		rep.KeptWhole++
		rep.KeptDetail = append(rep.KeptDetail, FROEOResult{LawID: lawID, Status: "kept_whole",
			EO: eo.Number, Reason: "零标记/单标记/节号非严格递增——原文无节结构，保持全文即一节"})
		return
	}
	if !sp.VerifyIdentity(&eo) {
		rep.SkipIdentity++
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "skip_identity",
			EO: eo.Number, Reason: "恒等自检不过：拼接不能还原 Body()，拒重建"})
		return
	}
	// 条文列表：序言（如有）+ 各节（条号 SEC. <节号>.，内容照录原文）。
	var arts []parse.Article
	if len(sp.Preamble) > 0 {
		arts = append(arts, parse.Article{No: parse.EOSectionPreambleNo,
			Content: strings.Join(sp.Preamble, "\n\n")})
	}
	for _, s := range sp.Sections {
		arts = append(arts, parse.Article{No: s.EOSectionNo(), Content: s.Text})
	}
	if o.DryRun {
		rep.Rebuilt++
		if !counted[lawID] {
			rep.ArticlesAfter += len(arts)
			counted[lawID] = true
		}
		rep.Detail = append(rep.Detail, FROEOResult{LawID: lawID, Status: "dry_run",
			EO: eo.Number, Reason: fmt.Sprintf("可拆 %d 节（含序言 %d 条）", len(sp.Sections), len(sp.Preamble))})
		return
	}
	if len(raw) == 0 {
		rep.Failed++
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed",
			EO: eo.Number, Reason: "EXECORD 原文字节切片缺失（切片器缺陷），拒重建不归档假证"})
		return
	}
	notes := frEOBaseNotes(eo, set, year, entry, parse.ParserVersionFRSections)
	notes += fmt.Sprintf("；2026-12-31 节级拆分重建：拆 %d 节（序言 %d 条），恒等自检通过（拼接逐字节还原 Body()）；解析器 %s",
		len(sp.Sections), len(sp.Preamble), parse.ParserVersionFRSections)
	fragment := filepath.Join(dataDir, "tmp-fr-eo-split-fragment.xml")
	if err := os.WriteFile(fragment, raw, 0o644); err != nil {
		rep.Failed++
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed",
			EO: eo.Number, Reason: "切片落盘失败: " + err.Error()})
		return
	}
	defer os.Remove(fragment)
	// 同号重刊版本链（P4 拍板 559 选②）：同法若已有重刊版本（_r2，生效日晚于
	// 本签署日），本份重建是链上序 1——失效日闭合于重刊刊期日，不猜不编。
	var expireDate string
	var versionSeq int
	var allowParallel bool
	var earliest string
	var err error
	err = db.QueryRow(`SELECT MIN(effective_date) FROM law_version
		WHERE law_id=? AND effective_date>? AND expire_date IS NULL`, lawID, eo.SignDate).Scan(&earliest)
	if err == nil && earliest != "" && earliest != "0000-00-00" {
		expireDate = earliest
		versionSeq = 1
		allowParallel = true
		notes += fmt.Sprintf("；同号重刊版本链：失效日闭合于重刊刊期日 %s（版本序 1，P4 拍板 559 选②）", earliest)
	}
	if err := dropSameDayDoc(db, lawID); err != nil {
		rep.Failed++
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed",
			EO: eo.Number, Reason: "清旧形态失败: " + err.Error()})
		return
	}
	im := &Importer{DataDir: dataDir, DB: db}
	_, err = im.Import(Request{
		DocID: lawID, LawID: lawID, LawName: frEOLawName(eo),
		EffectLevel: "行政命令", VersionNo: eo.SignDate + "签署",
		EffectiveDate: eo.SignDate, PublishDate: set.IssueDate,
		ExpireDate: expireDate, VersionSeq: versionSeq, AllowParallel: allowParallel,
		SourceURL:  fmt.Sprintf("https://www.govinfo.gov/bulkdata/FR/%s/FR-%s.zip", year, year),
		SourceType: "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		Articles: arts, PDFPath: fragment,
		MDContent:     frEOMD(eo, set),
		ParserVersion: parse.ParserVersionFRSections,
	})
	if err != nil {
		rep.Failed++
		reason := fmt.Sprintf("重建失败（旧形态已清，复跑可补）: %v", err)
		rep.FailedDetail = append(rep.FailedDetail, FROEOResult{LawID: lawID, Status: "failed",
			EO: eo.Number, Reason: reason})
		return
	}
	rep.Rebuilt++
	if !counted[lawID] {
		rep.ArticlesAfter += len(arts)
		counted[lawID] = true
	}
	rep.Detail = append(rep.Detail, FROEOResult{LawID: lawID, Status: "ok", EO: eo.Number,
		Reason: fmt.Sprintf("拆 %d 节（序言 %d 条）", len(sp.Sections), len(sp.Preamble))})
}
