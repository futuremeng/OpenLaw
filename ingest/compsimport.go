// compsimport.go Statute Compilations 批量解析入库（读 incoming/us/COMPS/ 留证包，
// 默认离线；docs/sources-us.md 2026-12-28 整合轮）。law 粒度 = 一包一公法：
// 每个 COMPS 包是一部 Public Law 的编纂文本（实核：meta 带 citableAs /
// approvedDate / currentThroughPublicLaw），effect_level 一律「联邦法律」，
// 生效日取 meta approvedDate（批准/制定日，元数据原文，不从正文猜），
// 修订截至 currentThroughPublicLaw 照录 notes；一律 pending。
//
// 写路径纪律：与 govcn/cellar/jp/ecfr 同一 Importer；整包原始 XML 经 Importer
// 归档 xml/ 层（doc_id = law_id，哈希可回溯留证包）；包级留证
// （incoming/us/COMPS/ + import_log）在采证阶段已完成。
// 零猜测：dc:title 缺失 skip_noname（不造名）；approvedDate 缺失/不合法
// skip_no_date；零 section 由解析器报错 → failed 逐条列明。
package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// COMPSIngestOptions COMPS 批量入库参数。
type COMPSIngestOptions struct {
	DryRun bool // 只解析计数，不入库
}

// COMPSActResult 单个包的处置结果。
type COMPSActResult struct {
	LawID    string `json:"law_id"`
	Pkg      string `json:"pkg,omitempty"` // 留证包文件名（COMPS-<fileId>.xml）；撞号/失败等需逐包溯源的条目携带
	Status   string `json:"status"`        // ok/dry_run/skip_dup_db/skip_no_date/skip_noname/failed
	Articles int    `json:"articles"`
	Reason   string `json:"reason,omitempty"`
}

// COMPSIngestReport 一个批量目录的全量入库报告（恒等式：Packages 每包一条状态）。
type COMPSIngestReport struct {
	Packages      int              `json:"packages"`
	Imported      int              `json:"imported"`
	Articles      int              `json:"articles"`
	Bytes         int64            `json:"bytes"`
	Counts        map[string]int   `json:"counts"`
	SkippedNoDate []COMPSActResult `json:"skipped_no_date,omitempty"`
	SkippedNoName []COMPSActResult `json:"skipped_noname,omitempty"`
	Conflicts     []COMPSActResult `json:"conflicts,omitempty"`
	Failed        []COMPSActResult `json:"failed,omitempty"`
	DryRun        bool             `json:"dry_run,omitempty"`
}

var compsPkgNameRe = regexp.MustCompile(`^COMPS-(\d+)\.xml$`)

// RunCOMPSIngest 解析入库 incoming/us/COMPS/ 全部留证包（按 fileId 升序）。
// 单包失败不停摆；结束后计数与逐条清单如实（partial 语义 = Failed/Conflicts 非空）。
func RunCOMPSIngest(dataDir string, db *store.DB, o COMPSIngestOptions) (*COMPSIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "COMPS")
	matches, err := filepath.Glob(filepath.Join(dir, "COMPS-*.xml"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 COMPS 留证包（%s）——先跑 openlaw-us -collection COMPS -bulk 采证", dir)
	}
	sort.Slice(matches, func(i, j int) bool {
		return compsFileID(matches[i]) < compsFileID(matches[j])
	})
	rep := &COMPSIngestReport{Counts: map[string]int{}, DryRun: o.DryRun}
	seenLawID := map[string]bool{} // 跨包 law_id 撞号（两包同公法）→ fail-closed 转人工
	for _, pkg := range matches {
		fileID := compsFileID(pkg)
		rep.Packages++
		data, err := os.ReadFile(pkg)
		if err != nil {
			rep.record(&rep.Failed, COMPSActResult{LawID: compsLawIDFallback(fileID), Status: "failed", Reason: "读取留证包失败: " + err.Error()})
			continue
		}
		rep.Bytes += int64(len(data))
		act, err := parse.ParseStatuteCompilation(data)
		if err != nil {
			rep.record(&rep.Failed, COMPSActResult{LawID: compsLawIDFallback(fileID), Status: "failed", Reason: err.Error()})
			continue
		}
		if act.FileID == "" {
			act.FileID = fileID
		}
		if act.FileID != fileID {
			// 包体 fileId 与文件名不一致 = 拿错包/清单被篡改，fail-closed。
			rep.record(&rep.Failed, COMPSActResult{LawID: compsLawIDFallback(fileID), Status: "failed",
				Reason: fmt.Sprintf("包体 fileId=%s 与文件名 %s 不一致", act.FileID, fileID)})
			continue
		}
		lawID := compsLawID(act, fileID)
		if strings.TrimSpace(act.Title) == "" {
			rep.record(&rep.SkippedNoName, COMPSActResult{LawID: lawID, Status: "skip_noname", Articles: len(act.Sections), Reason: "meta dc:title 缺失（不造名）"})
			continue
		}
		altDate := ""
		if !parse.COMPSDateRe.MatchString(act.ApprovedDate) {
			// 替代制定日通道（实核 2026-12-31，仅 COMPS-77777777 命中）：包内
			// 脚注点名本法且 enacted 日期各 occurrence 一致时取用（照录披露）；
			// 解不出照旧 skip_no_date（不猜）。
			if act.AltApprovedDate != "" {
				altDate = act.AltApprovedDate
			} else {
				reason := "meta approvedDate 缺失"
				if act.ApprovedDate != "" {
					reason = fmt.Sprintf("meta approvedDate 不合法：%s", act.ApprovedDate)
				}
				rep.record(&rep.SkippedNoDate, COMPSActResult{LawID: lawID, Status: "skip_no_date", Articles: len(act.Sections), Reason: reason})
				continue
			}
		}
		// 已入库核对（干跑误伤修正 2026-12-31，拍板 559 选②）：撞号判定前，先查法是否已入库——
		// 已入库且本包是其留证本包 → skip_dup_db（本包不是冲突；此前异卷包先标 seenLawID
		// 会把本包顶成冲突）；已入库且本包为异卷/异篇 → 跨包同号异文本：干跑报冲突（判据照录），
		// 实跑按版本链入账（compsversion.go）；真重复（标题同源+字节近同）销账保持不进版本链。
		ingested, ibErr := compsIngestedPkgs(db, lawID)
		if ibErr != nil {
			return nil, ibErr
		}
		base := filepath.Base(pkg)
		if ingested[base] {
			rep.record(nil, COMPSActResult{LawID: lawID, Pkg: base, Status: "skip_dup_db", Articles: len(act.Sections), Reason: "已入库留证本包（跨包异卷/异篇另行处置）"})
			continue
		}
		if len(ingested) > 0 {
			if dup, why := compsIsTrueDuplicate(db, dataDir, lawID, pkg, act); dup {
				rep.record(nil, COMPSActResult{LawID: lawID, Pkg: base, Status: "skip_dup_db", Articles: len(act.Sections), Reason: "真重复销账：" + why})
				continue
			}
			snapshotDate, snapshotBasis, serr := compsSnapshotDate(db, act)
			if serr != nil {
				rep.record(&rep.Failed, COMPSActResult{LawID: lawID, Pkg: base, Status: "failed", Articles: len(act.Sections), Reason: "同号异文本快照日无依据: " + serr.Error()})
				continue
			}
			if o.DryRun {
				rep.record(&rep.Conflicts, COMPSActResult{LawID: lawID, Pkg: base, Status: "failed", Articles: len(act.Sections), Reason: fmt.Sprintf("跨包同号异文本（版本链待入账）：%s；快照日依据 %s", compsChainLabel(act), snapshotBasis)})
				continue
			}
			arts, _ := compsMergeSections(act.Sections)
			if _, err := compsVersionIngest(dataDir, db, lawID, pkg, act, fileID, snapshotDate, snapshotBasis, arts); err != nil {
				rep.record(&rep.Failed, COMPSActResult{LawID: lawID, Pkg: base, Status: "failed", Articles: len(act.Sections), Reason: err.Error()})
				continue
			}
			if err := compsRechainLaw(db, lawID, !compsIsRevisionChain(act)); err != nil {
				rep.record(&rep.Failed, COMPSActResult{LawID: lawID, Pkg: base, Status: "failed", Articles: len(act.Sections), Reason: "版本链整序失败: " + err.Error()})
				continue
			}
			rep.record(nil, COMPSActResult{LawID: lawID, Pkg: base, Status: "ok", Articles: len(arts), Reason: "版本链入账：" + snapshotBasis})
			rep.Imported++
			rep.Articles += len(arts)
			continue
		}
		if seenLawID[lawID] {
			rep.record(&rep.Conflicts, COMPSActResult{LawID: lawID, Pkg: filepath.Base(pkg), Status: "failed", Reason: "law_id 跨包撞号（两包同公法？），转人工", Articles: len(act.Sections)})
			continue
		}
		seenLawID[lawID] = true
		// 同号 section 源码事实（如两处 SEC. 297A）：按原文顺序全文并入同一条
		// 号行（同 ECFR 同号 div 纪律），notes 如实披露，绝不撞 UNIQUE 约束回滚。
		arts, dups := compsMergeSections(act.Sections)
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.record(nil, COMPSActResult{LawID: lawID, Status: "skip_dup_db", Articles: len(act.Sections)})
			continue
		}
		if o.DryRun {
			rep.record(nil, COMPSActResult{LawID: lawID, Status: "dry_run", Articles: len(arts)})
			rep.Articles += len(arts)
			continue
		}
		sum := sha256.Sum256(data)
		pkgSHA := hex.EncodeToString(sum[:])
		rel := filepath.Join("incoming", "us", "COMPS", filepath.Base(pkg))
		url := fmt.Sprintf("https://www.govinfo.gov/bulkdata/COMPS/COMPS-%s.xml", fileID)
		notes := fmt.Sprintf("govinfo Statute Compilations 制定文本入库：%s（dc:title 照录）；留证 %s（sha256 %s）；解析器 %s",
			compsCiteLabel(act), rel, pkgSHA, parse.ParserVersionCOMPS)
		if act.CitableAs != "" {
			notes += fmt.Sprintf("；引注 %s", act.CitableAs)
		}
		if act.CurrentThrough != "" {
			notes += fmt.Sprintf("；修订截至公法 %s（currentThroughPublicLaw 照录）", act.CurrentThrough)
		}
		if act.ProcessedDate != "" {
			notes += fmt.Sprintf("；GPO 转换日 %s", act.ProcessedDate)
		}
		if len(act.ShortTitles) > 1 {
			notes += "；同包所含短标题：" + strings.Join(act.ShortTitles, "、")
		}
		if len(dups) > 0 {
			notes += "；原文同号 section 重复：" + strings.Join(dups, "、") + "（源码事实，按原文顺序全文并入同一条号行）"
		}
		if act.Passthrough {
			// 无编号节构透传形态（实核 2026-12-31 挂账 9 包）：条号=来源标题
			// 照录，无题/重号显式打标；唯一块且无题（导文壳）= 正文源缺挂账
			// 转人工（COMPS-17683 实核：govinfo 空壳，仅制定语导文）。
			notes += fmt.Sprintf("；无编号节构透传入库 %d 块（拨款案/早期公法形态，条号=来源标题照录，显式打标，不造名）", len(act.Sections))
			if len(act.Sections) == 1 && strings.HasPrefix(act.Sections[0].No, "透传块") {
				notes += "；正文源缺挂账：唯一透传块无题仅导文（govinfo 空壳，待 govinfo 补件后复跑）"
			}
		}
		if altDate != "" {
			notes += fmt.Sprintf("；生效日取包内脚注照录（meta approvedDate 原文不合法，脚注点名本法 enacted 日期各 occurrence 一致）：%s", act.AltDateSource)
		}
		effectiveDate := act.ApprovedDate
		if altDate != "" {
			effectiveDate = altDate
		}
		im := &Importer{DataDir: dataDir, DB: db}
		_, err = im.Import(Request{
			DocID: lawID, LawID: lawID, LawName: act.Title,
			EffectLevel: "联邦法律", VersionNo: effectiveDate + "制定",
			EffectiveDate: effectiveDate, SourceURL: url, SourceType: "us-govinfo-comps",
			ConfirmStatus: "pending", Lang: "eng", Notes: notes,
			PDFPath:  pkg,
			Articles: arts, MDContent: parse.COMPSMD(act),
			ParserVersion: parse.ParserVersionCOMPS,
		})
		if err != nil {
			status, reason := "failed", err.Error()
			if strings.Contains(err.Error(), "doc_id 已存在") {
				status, reason = "skip_dup_db", ""
			}
			var list *[]COMPSActResult
			if status != "skip_dup_db" {
				list = &rep.Failed
			}
			rep.record(list, COMPSActResult{LawID: lawID, Status: status, Reason: reason, Articles: len(act.Sections)})
			continue
		}
		rep.Imported++
		rep.Articles += len(arts)
		rep.count("ok")
	}
	return rep, nil
}

func (r *COMPSIngestReport) record(list *[]COMPSActResult, res COMPSActResult) {
	r.count(res.Status)
	if list != nil {
		*list = append(*list, res)
	}
}

func (r *COMPSIngestReport) count(status string) { r.Counts[status]++ }

// compsMergeSections 同号 section 按原文顺序全文并入同一条号行（同 ECFR
// 同号 div 合并纪律）；重复清单形如 "SEC. 297A ×2"，notes 如实披露。
func compsMergeSections(secs []parse.Article) ([]parse.Article, []string) {
	idx := map[string]int{}
	count := map[string]int{}
	var out []parse.Article
	for _, s := range secs {
		count[s.No]++
		if i, ok := idx[s.No]; ok {
			out[i].Content += "\n\n" + s.Content
			continue
		}
		idx[s.No] = len(out)
		out = append(out, parse.Article{No: s.No, Content: s.Content})
	}
	var dups []string
	for _, s := range out {
		if count[s.No] > 1 {
			dups = append(dups, fmt.Sprintf("%s ×%d", s.No, count[s.No]))
		}
	}
	return out, dups
}

func compsFileID(path string) string {
	base := filepath.Base(path)
	if m := compsPkgNameRe.FindStringSubmatch(base); m != nil {
		return m[1]
	}
	return strings.TrimSuffix(base, ".xml")
}

// compsLawID law_id 规则：有国会届+公法号 → us_comps_pl<届>_<号>（与 us_ecfr 并列可辨）；
// 缺则回退 fileId；两者皆无 → 解析器已报错，此处兜底 unnamed。
func compsLawID(act *parse.COMPSAct, fileID string) string {
	if act.Congress != "" && act.DocNumber != "" {
		return fmt.Sprintf("us_comps_pl%s_%s", act.Congress, act.DocNumber)
	}
	if fileID != "" {
		return "us_comps_" + fileID
	}
	return "us_comps_unnamed"
}

func compsLawIDFallback(fileID string) string {
	if fileID != "" {
		return "us_comps_" + fileID
	}
	return "us_comps_unnamed"
}

// compsCiteLabel 引注标签（notes 用）：citableAs 优先，缺失如实写 fileId。
func compsCiteLabel(act *parse.COMPSAct) string {
	if act.CitableAs != "" {
		return act.CitableAs
	}
	return "Public Law（fileId " + act.FileID + "）"
}
