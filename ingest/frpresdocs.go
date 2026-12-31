// frpresdocs.go FR 总统文书 27 份归档执行（item 584，2027-01-01 拍板方案①）。
// 权威清单 = OpenLawData reports/eo-unparsed-27-audit-20261231.json（27 份
// EXECORD 不成令实核，docs/sources-us.md §7.3）。逐份定档三分层：
//
//	① 14 份有编号非 EO（1 军令 + 6 通告 + 7 总统决定）→ 方案②乙：独立通道
//	  us-govinfo-fr-presdocs + 档级「总统文书」+ 文书类型分层（doc_form 词表
//	  US-MO/US-PROCL/US-PDET），引证以「文书类型 + 编号」区分；
//	② 9 份无编号文书（2 封缜 + 3 CFIUS + 2 指定 + 1 通知 + 1 决定）→ 方案④甲：
//	  公布日 + 序位定位入库，显式打标「无编号文书」（US-NDOC），不造文号；
//	③ 4 份真 EO 标识行（13494 无日期、13739 缺 of、13516/13523 同号更正件）
//	  → 方案①：回 EO 通道——13739 放宽解析入库（派生形态 fr-us-ident-relaxed）；
//	  13494 首刊签署日解不出 → 挂账 skip_no_date 定档 EO 通道（方案①拍板
//	  原文明说，不硬判；续裁③ 刊期日回退入库不取，如实记）；13516/13523 更正件按方案③甲
//	  版本链入账（第二本以重刊刊期日为新版本；13523 首刊误印 15323 入库，
//	  更正件挂 15323 法下并登记别名 13523，出处＝更正件正文可溯源）。
//
// 写路径纪律：与 fr/PPP 同一 Importer；年度 zip 留证（incoming/us/FR/）已采，
// 本 runner 默认离线读留证，EXECORD 原文切片归档 xml/ 层（哈希可回溯）。
// 恒等式：逐份 EXECORD 恰一条终态；分层恒等 27 = 14 + 9 + 4 闭合。
// 零猜测：类型解不出挂账转人工；签署日解不出不造日期；生效日推断显式打标。
package ingest

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// FRPresAuditReportRel 权威清单（实核报告）在数据目录内的相对路径。
const FRPresAuditReportRel = "reports/eo-unparsed-27-audit-20261231.json"

// FRPresAuditItem 权威清单的一条（字段照录）。
type FRPresAuditItem struct {
	Issue    string `json:"issue"`
	Idx      int    `json:"idx"`
	Execordr string `json:"execordr"`
	Title    string `json:"title"`
	BodyHead string `json:"body_head"`
}

// FRPresArchiveOptions 归档执行参数。
type FRPresArchiveOptions struct {
	DryRun bool // 只分类计数，不入库
}

// 归档三分层（报告与文档同源）。
const (
	frLayerPresDoc    = "presdoc"    // 有编号非 EO 总统文书（方案②乙）
	frLayerUnnumbered = "unnumbered" // 无编号文书（方案④甲）
	frLayerEOChannel  = "eo_channel" // 真 EO 标识行（方案①）
)

// FRPresArchiveItemResult 单份文书的定档结果（恒等式：每份恰一条终态）。
type FRPresArchiveItemResult struct {
	AuditIdx int    `json:"audit_idx"`
	Issue    string `json:"issue"`
	Layer    string `json:"layer"`    // presdoc/unnumbered/eo_channel
	DocKind  string `json:"doc_kind"` // 文书类型（照录）
	LawID    string `json:"law_id"`
	DocID    string `json:"doc_id,omitempty"` // 入库/版本链文书编号
	Alias    string `json:"alias,omitempty"`  // 改号更正件登记的别名
	Status   string `json:"status"`           // ok/dry_run/held_no_date/skip_dup_db/failed
	Reason   string `json:"reason,omitempty"`
}

// FRPresArchiveReport 归档执行报告（恒等式：AuditItems = 三分层之和，逐份恰一态）。
type FRPresArchiveReport struct {
	AuditPath    string                    `json:"audit_path"`
	AuditItems   int                       `json:"audit_items"`
	PresDocs     int                       `json:"presdocs"`             // 有编号非 EO（应 14）
	Unnumbered   int                       `json:"unnumbered"`           // 无编号文书（应 9）
	EOChannel    int                       `json:"eo_channel"`           // 真 EO 标识行（应 4）
	IdentityOK   bool                      `json:"identity_ok"`          // 分层恒等 + 逐份恰一态 + 零失败
	Imported     int                       `json:"imported"`             // 新入库文书（含 13739）
	VersionDocs  int                       `json:"version_docs"`         // 版本链第二本入账
	HeldNoDate   int                       `json:"held_no_date"`         // 挂账定档（签署日解不出）
	ManualReview int                       `json:"manual_review"`        // 生效日推断转人工（4 通告类）
	EOBackfill   int                       `json:"eo_doc_form_backfill"` // 行政命令层 doc_form=US-EO 回填数
	Aliases      []string                  `json:"aliases_added,omitempty"`
	Items        []FRPresArchiveItemResult `json:"items"`
	Counts       map[string]int            `json:"counts"`
	DryRun       bool                      `json:"dry_run,omitempty"`
}

// 更正件正文引首刊刊期日（"in the issue of Monday, November 2, 2009"）——
// 同号法不在库时按引文刊期日唯一定位首刊法（改号更正件，依据照录）。
var frCitedIssueRe = regexp.MustCompile(`(?i)issue of\s+(?:[A-Z][a-z]+day,\s+)?([A-Z][a-z]+)\.?\s+(\d{1,2}),\s+(\d{4})`)

type frPresZipCtx struct {
	zr   *zip.ReadCloser
	file map[string]*zip.File // 期文件名 → 条目
}

// RunFRPresArchive 27 份归档执行（默认离线读年度 zip 留证）。单份失败不停摆；
// 结束后分层计数与逐份清单如实（partial 语义 = Failed 非空）。
func RunFRPresArchive(dataDir string, db *store.DB, o FRPresArchiveOptions) (*FRPresArchiveReport, error) {
	auditPath := filepath.Join(dataDir, FRPresAuditReportRel)
	raw, err := os.ReadFile(auditPath)
	if err != nil {
		return nil, fmt.Errorf("读权威清单失败（%s 不在案）: %w", FRPresAuditReportRel, err)
	}
	var audit []FRPresAuditItem
	if err := json.Unmarshal(raw, &audit); err != nil {
		return nil, fmt.Errorf("权威清单 JSON 解析失败: %w", err)
	}
	if len(audit) == 0 {
		return nil, fmt.Errorf("权威清单为空（%s），拒跑", FRPresAuditReportRel)
	}
	rep := &FRPresArchiveReport{AuditPath: FRPresAuditReportRel, AuditItems: len(audit),
		Counts: map[string]int{}, DryRun: o.DryRun}

	// 年度 zip 句柄缓存（同一期多份文书复用；收尾统一关闭）。
	zips := map[string]*frPresZipCtx{}
	getZip := func(year string) (*frPresZipCtx, error) {
		if z, ok := zips[year]; ok {
			return z, nil
		}
		zpath := filepath.Join(dataDir, "incoming", "us", "FR", "FR-"+year+".zip")
		zr, err := zip.OpenReader(zpath)
		if err != nil {
			return nil, fmt.Errorf("年度 zip 打开失败（%s）: %w", zpath, err)
		}
		zc := &frPresZipCtx{zr: zr, file: map[string]*zip.File{}}
		for _, fe := range zr.File {
			if !fe.FileInfo().IsDir() && strings.HasSuffix(fe.Name, ".xml") {
				zc.file[filepath.Base(fe.Name)] = fe
			}
		}
		zips[year] = zc
		return zc, nil
	}
	defer func() {
		for _, z := range zips {
			_ = z.zr.Close()
		}
	}()

	for i, item := range audit {
		res := frArchiveOne(db, dataDir, i, item, o, getZip)
		rep.Items = append(rep.Items, res)
		switch res.Layer {
		case frLayerPresDoc:
			rep.PresDocs++
		case frLayerUnnumbered:
			rep.Unnumbered++
		case frLayerEOChannel:
			rep.EOChannel++
		}
		rep.count(res.Status)
		switch res.Status {
		case "ok":
			if strings.HasSuffix(res.DocID, "_r2") {
				rep.VersionDocs++
			} else {
				rep.Imported++
			}
		case "held_no_date":
			rep.HeldNoDate++
		}
		if res.Alias != "" {
			rep.Aliases = append(rep.Aliases, res.Alias)
		}
		if strings.Contains(res.Reason, "推断") {
			rep.ManualReview++
		}
	}

	// EO 通道文书类型分层回填（行政命令层）：doc_form 为空的行政命令法如实
	// 回填 US-EO（幂等；词表已登记，机器判定不裁决）。新入库条目写入时已带
	// US-EO，此处只补存量。
	if !o.DryRun {
		r, err := db.Exec(`UPDATE law SET doc_form='US-EO'
			WHERE effect_level='行政命令' AND (doc_form IS NULL OR doc_form='')`)
		if err != nil {
			return nil, fmt.Errorf("行政命令层 doc_form 回填失败: %w", err)
		}
		n, _ := r.RowsAffected()
		rep.EOBackfill = int(n)
	}

	rep.IdentityOK = rep.PresDocs+rep.Unnumbered+rep.EOChannel == rep.AuditItems &&
		len(rep.Items) == rep.AuditItems && rep.Counts["failed"] == 0
	return rep, nil
}

func (r *FRPresArchiveReport) count(status string) { r.Counts[status]++ }

// frArchiveOne 单份归档定档（终态必达：任何分支都返回一条结果）。
func frArchiveOne(db *store.DB, dataDir string, i int, item FRPresAuditItem,
	o FRPresArchiveOptions, getZip func(string) (*frPresZipCtx, error)) FRPresArchiveItemResult {
	res := FRPresArchiveItemResult{AuditIdx: i, Issue: item.Issue}
	year := ""
	if len(item.Issue) >= 7 {
		year = item.Issue[3:7]
	}
	if len(item.Issue) < 13 {
		res.Status, res.Reason = "failed", "权威清单期名不合 FR-YYYY-MM-DD 形态（切日越界），拒跑不猜："+item.Issue
		return res
	}
	zc, err := getZip(year)
	if err != nil {
		res.Status, res.Reason = "failed", err.Error()
		return res
	}
	fe, ok := zc.file[item.Issue+".xml"]
	if !ok {
		res.Status, res.Reason = "failed", "留证包内无该期日报条目："+item.Issue+".xml"
		return res
	}
	rc, err := fe.Open()
	if err != nil {
		res.Status, res.Reason = "failed", "日报条目打开失败: "+err.Error()
		return res
	}
	data, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		res.Status, res.Reason = "failed", "日报条目读取失败: "+err.Error()
		return res
	}
	slices, sliceErr := parse.ExecutiveOrderSlices(data)
	if sliceErr != nil {
		res.Status, res.Reason = "failed", sliceErr.Error()
		return res
	}
	if item.Idx < 0 || item.Idx >= len(slices) {
		res.Status, res.Reason = "failed",
			fmt.Sprintf("权威清单序位 %d 越界（该期 EXECORD %d 份），清单与留证漂移", item.Idx, len(slices))
		return res
	}
	rawSlice := slices[item.Idx]
	ident := parse.ExecordrIdentText(rawSlice)
	if ident == "" {
		res.Status, res.Reason = "failed", "EXECORD 切片内标识行缺失（清单却称有），漂移如实上报"
		return res
	}
	// 清单与原文核对：标识行归一化后必须一致（漂移不入库，如实上报）。
	if normIdent(ident) != normIdent(item.Execordr) {
		res.Status, res.Reason = "failed",
			fmt.Sprintf("标识行与权威清单不一致：留证 %q ≠ 清单 %q", ident, item.Execordr)
		return res
	}
	set, setErr := parse.ExtractFRResDocs(data)
	if setErr != nil {
		res.Status, res.Reason = "failed", setErr.Error()
		return res
	}

	// 分层判据③：真 EO 标识行（Executive Order 自署）→ EO 通道。
	if parse.FREOIdentNumber(ident) != "" {
		return frArchiveEOChannel(db, dataDir, year, item, set, rawSlice, ident, o, &res)
	}
	// 分层判据①②：非 EO 总统文书分类（军令/通告/总统决定/无编号）。
	id, ok := parse.ClassifyFRPresIdent(ident)
	if !ok {
		res.Layer, res.DocKind = frLayerPresDoc, "未分类"
		res.Status, res.Reason = "failed",
			"标识行类型解不出（军令/通告/总统决定/无编号皆不命中），挂账转人工不猜类"
		return res
	}
	switch id.Kind {
	case parse.PresDocKindUnnumbered:
		res.Layer = frLayerUnnumbered
	default:
		res.Layer = frLayerPresDoc
	}
	res.DocKind = id.Kind
	locator, lawID := frPresDocLocator(id, item, ident)
	res.LawID = lawID
	if err := frPresDocIngest(db, dataDir, year, item, set, rawSlice, ident, id, locator, lawID, o, &res); err != nil {
		res.Status, res.Reason = "failed", err.Error()
	}
	return res
}

// frArchiveEOChannel 真 EO 标识行 4 份的定档（方案①）：
// 有签署日 → 回 EO 通道入库（frIngestEO 同一写路径，派生解析器版本如实）；
// 无签署日 → 同号法在库走版本链（方案③甲），不在库按引文刊期日唯一定位
// 首刊法（改号更正件）；引文也无 → 首刊签署本（13494 类）挂账
// skip_no_date 定档（拍板 2027-01-01，不硬判）。
func frArchiveEOChannel(db *store.DB, dataDir, year string, item FRPresAuditItem,
	set *parse.FRPresDocSet, rawSlice []byte, ident string, o FRPresArchiveOptions,
	res *FRPresArchiveItemResult) FRPresArchiveItemResult {
	res.Layer = frLayerEOChannel
	res.DocKind = "行政命令"
	var eo *parse.FRExecutiveOrder
	for j := range set.EOs {
		if set.EOs[j].RawIndex == item.Idx {
			eo = &set.EOs[j]
			break
		}
	}
	if eo == nil {
		res.Status, res.Reason = "failed", "放宽解析未命中该序位 EXECORD（切片在案而集合缺位），漂移如实上报"
		return *res
	}
	lawID := "us_fr_eo" + eo.Number
	res.LawID = lawID
	if eo.SignDate != "" {
		// 13739 类：签署日照录可解析 → 回 EO 通道正常入库（与 -ingest-fr-eo
		// 同一写路径；解析器版本按标识行形态如实）。
		scratch := &FROPSEIngestReport{Counts: map[string]int{}, DryRun: o.DryRun}
		st := frIngestEO(db, dataDir, year, item.Issue+".xml", set, *eo, rawSlice,
			FROPSEOptions{DryRun: o.DryRun}, scratch)
		reason := ""
		for _, l := range []*[]FROEOResult{&scratch.Failed, &scratch.NoDate, &scratch.NoName} {
			if len(*l) > 0 {
				reason = (*l)[0].Reason
				break
			}
		}
		res.Status = st
		if st == "ok" {
			res.DocID = lawID
		}
		if reason != "" {
			res.Reason = reason
		}
		return *res
	}
	// 更正件（标识行无签署日）：方案③甲版本链——第二本以重刊刊期日为新版本。
	// 引文检查前置（续裁③订正）：正文无可引首刊刊期日的不是更正件而是
	// 首刊签署本（13494 类），不得误挂版本链。
	m := frCitedIssueRe.FindStringSubmatch(eo.Body())
	if m == nil {
		// 13494 类：首刊签署本，标识行签署日缺失、正文无可引首刊刊期日——
		// 拍板 2027-01-01：挂账 skip_no_date 定档 EO 通道（方案①拍板原文
		// 明说，不硬判；续裁③ 刊期日回退入库不取，如实记）。
		res.Status, res.Reason = "held_no_date",
			"首刊签署日解不出、正文无可引首刊刊期日——挂账转人工（定档 EO 通道，待人工补签署日）"
		return *res
	}
	kind := "同号更正件"
	targetLaw := lawID
	if n := frPresLawExists(db, lawID); n == 0 {
		// 同号法不在库：按更正件正文所引首刊刊期日唯一定位（13523 首刊以
		// 误印号 15323 入库的实核先例）。零/多命中挂账转人工，不猜。
		cited := parse.MonthDayISO(m[1], m[2], m[3])
		laws := frPresLawsByPublishDate(db, cited)
		if len(laws) != 1 {
			res.Status, res.Reason = "held_no_date",
				fmt.Sprintf("更正件签署日缺、同号法不在库，引文刊期日 %s 命中 EO 法 %d 部（非唯一）——挂账转人工", cited, len(laws))
			return *res
		}
		targetLaw = laws[0]
		kind = "改号更正件"
	}
	if o.DryRun {
		res.Status = "dry_run"
		res.Reason = fmt.Sprintf("版本链待入账（%s）：目标法 %s，生效日取重刊刊期日 %s", kind, targetLaw, set.IssueDate)
		return *res
	}
	// 复跑幂等：版本链第二本已在册则不重复入账（_r2 是 doc_id 非 law_id）。
	var n2 int
	_ = db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, targetLaw+"_r2").Scan(&n2)
	if n2 > 0 {
		res.Status = "skip_dup_db"
		res.DocID = targetLaw + "_r2"
		res.Reason = "版本链已入账（复跑幂等）"
		if kind == "改号更正件" {
			res.Alias = eo.Number
			res.Reason += "；别名已登记"
		}
		return *res
	}
	docID, err := frPresVersionIngest(dataDir, db, targetLaw, year, item.Issue+".xml", set, *eo, rawSlice, kind)
	if err != nil {
		res.Status, res.Reason = "failed", err.Error()
		return *res
	}
	res.DocID, res.LawID, res.Status = docID, targetLaw, "ok"
	// 改号更正件：更正后编号登记别名（出处＝更正件正文，corpus-text 可溯源）。
	if kind == "改号更正件" {
		if err := frPresAliasRegister(db, eo.Number, targetLaw, docID); err != nil {
			res.Reason = "版本链已入账，别名登记失败（如实补录）: " + err.Error()
		}
	}
	return *res
}

// frPresDocLocator law_id 与定位（照录）：军令自署即名；通告/总统决定以编号
// 为法号；无编号文书以「公布日 + 该期序位」定位，不造文号。
func frPresDocLocator(id *parse.FRPresDocIdent, item FRPresAuditItem, ident string) (locator, lawID string) {
	digits := strings.NewReplacer("-", "")
	switch id.Kind {
	case parse.PresDocKindMilitaryOrder:
		locator = "军令自署即名（编号缺失如实）：" + ident
		return locator, "us_fr_milord_" + digits.Replace(id.SignDate)
	case parse.PresDocKindProclamation:
		locator = "通告编号照录：Proclamation " + id.Number
		return locator, "us_fr_procl_" + id.Number
	case parse.PresDocKindPresDet:
		locator = "总统决定编号照录：Presidential Determination No. " + id.Number
		return locator, "us_fr_pdet_" + id.Number
	default: // 无编号文书：序位＝该期 EXECORD 序位照录（1 起）
		locator = fmt.Sprintf("无编号文书（编号缺失如实，不造文号）；定位＝公布日 %s＋该期序位 %d（EXECORD 序位照录）",
			item.Issue[3:13], item.Idx+1)
		return locator, fmt.Sprintf("us_fr_ndoc_%s_%d", digits.Replace(item.Issue[3:13]), item.Idx+1)
	}
}

// frPresDocIngest 非 EO 总统文书入库（方案②乙/④甲 共用写路径）。
func frPresDocIngest(db *store.DB, dataDir, year string, item FRPresAuditItem,
	set *parse.FRPresDocSet, rawSlice []byte, ident string, id *parse.FRPresDocIdent,
	locator, lawID string, o FRPresArchiveOptions, res *FRPresArchiveItemResult) error {
	ident2, title, blocks, ok := parse.FRPresDocRaw(rawSlice)
	_ = ident2
	if !ok || len(blocks) == 0 {
		return fmt.Errorf("正文块为空或结构异常（不造文）")
	}
	// 生效日判据（续裁④，2027-01-01）：① 签署日照录可解析则取之；② 布告类
	// 更正件标识行无签署日 → 生效日＝更正刊期日照录（刊即生效，照录不推断；
	// 4 件 9198/9215/9216/9527 更正件正文所引日期皆为首刊签署日或首刊刊期日，
	// 与本件生效日不同角色，无冲突——四判据齐、留证在案，转机器确认）；
	// ③ 军令无签署日 → 挂账（不造文号不猜日期）；④ 签署日与刊期日皆解不出
	// → 挂账。首跑标推断的 4 件由订正复跑销标重建。
	effective := id.SignDate
	inferred := false
	if effective == "" {
		if id.Kind == parse.PresDocKindMilitaryOrder {
			return fmt.Errorf("军令标识行无签署日（不造文号不猜日期），挂账转人工")
		}
		if set.IssueDate == "" {
			return fmt.Errorf("签署日与刊期日皆解不出（不猜生效日）")
		}
		effective = set.IssueDate
		inferred = true
	}
	docForm := map[string]string{
		parse.PresDocKindMilitaryOrder: "US-MO",
		parse.PresDocKindProclamation:  "US-PROCL",
		parse.PresDocKindPresDet:       "US-PDET",
		parse.PresDocKindUnnumbered:    "US-NDOC",
	}[id.Kind]
	// 版本标签如实：签署日承载 → 签署；刊期日承载 → 刊（刊即生效，续裁④
	// 照录不标推断）。
	versionNo := effective + "签署"
	if inferred {
		versionNo = set.IssueDate + "刊"
	}
	byIssueDate := inferred // 生效日由刊期日承载（布告类照录判据）
	notes := frPresDocNotes(ident, title, id, locator, set, year, item.Issue+".xml", blocks, byIssueDate)
	if o.DryRun {
		res.Status = "dry_run"
		res.Reason = fmt.Sprintf("待入库：%s（%s，生效日 %s）", lawID, id.Kind, effective)
		return nil
	}
	if frPresLawExists(db, lawID) > 0 {
		// 订正复跑（续裁④）：4 布告首跑以推断打标转人工，现改刊期日照录——
		// 库内留推断残记者（import_log 流水含「推断」）销标重建，复跑收敛；
		// 残记销尽后再复跑走幂等闸，不再动。
		var stale int
		_ = db.QueryRow(`SELECT COUNT(*) FROM import_log WHERE doc_id=? AND result='success' AND reason LIKE '%推断%'`, lawID).Scan(&stale)
		if stale == 0 || !inferred {
			res.Status, res.Reason = "skip_dup_db", "库内已存在同 law_id（复跑幂等）"
			return nil
		}
		if err := dropSameDayDoc(db, lawID); err != nil {
			return fmt.Errorf("推断残留订正清除失败: %w", err)
		}
	}
	if len(rawSlice) == 0 {
		return fmt.Errorf("EXECORD 原文字节切片缺失（切片器缺陷），拒入不归档假证")
	}
	arts := []parse.Article{{No: parse.WholeArticleNo, Content: strings.Join(frBlockTexts(blocks), "\n\n")}}
	fragment := filepath.Join(dataDir, "tmp-fr-presdoc-fragment.xml")
	if err := os.WriteFile(fragment, rawSlice, 0o644); err != nil {
		return fmt.Errorf("切片落盘失败: %w", err)
	}
	defer os.Remove(fragment)
	im := &Importer{DataDir: dataDir, DB: db}
	lawName := ident
	if title != "" {
		lawName += "—" + title
	}
	_, err := im.Import(Request{
		DocID: lawID, LawID: lawID, LawName: lawName,
		EffectLevel: "总统文书", DocForm: docForm,
		VersionNo: versionNo, EffectiveDate: effective,
		// 刊期日承载＝照录不推断（续裁④）：溯源不再打推断标，判据④ 无残留。
		EffectiveDateInferred: false,
		PublishDate:           set.IssueDate,
		SourceURL:             fmt.Sprintf("https://www.govinfo.gov/bulkdata/FR/%s/FR-%s.zip", year, year),
		SourceType:            "us-govinfo-fr-presdocs", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		WholeTextMode: true, Articles: arts, PDFPath: fragment,
		MDContent:     frPresDocMD(ident, title, id, locator, blocks, set),
		ParserVersion: parse.ParserVersionFRPresDocs,
	})
	if err != nil {
		if strings.Contains(err.Error(), "doc_id 已存在") {
			res.Status, res.Reason = "skip_dup_db", ""
			return nil
		}
		return fmt.Errorf("导入失败已回滚: %w", err)
	}
	res.Status = "ok"
	res.DocID = lawID
	if inferred {
		res.Reason = "标识行无签署日，生效日＝更正刊期日照录（刊即生效，续裁④）"
	}
	return nil
}

// frPresVersionIngest 更正件按版本链入账（方案③甲）：先闭合已入库首刊版本
// （失效日＝重刊刊期日，依据照录），再入新 document + law_version（版本 2，
// 生效日＝重刊刊期日）。签署日照录缺失如实，不猜。
func frPresVersionIngest(dataDir string, db *store.DB, lawID, year, entry string,
	set *parse.FRPresDocSet, eo parse.FRExecutiveOrder, raw []byte, kind string) (string, error) {
	docID := lawID + "_r2"
	rel := filepath.Join("incoming", "us", "FR", "FR-"+year+".zip")
	sum := sha256.Sum256([]byte(eo.Body()))
	textKind := "修订更正"
	if frTextSame(db, lawID, eo.Body()) {
		textKind = "同文更正"
	}
	notes := fmt.Sprintf("govinfo Federal Register 行政命令更正件按版本链入账（%s，拍板方案③甲：第二本以重刊刊期日为新版本）：%s；文本比对：%s；刊期 %s（%s 期）；留证 %s 内 %s（更正件正文 sha256 %s）；版本序 2（已入库首刊版本闭合于本重刊刊期日，依据照录）；签署日照录缺失（更正件标识行无日期，不猜）；解析器 %s",
		kind, eo.IdentText, textKind, set.IssueDateText, entry, rel, entry, hex.EncodeToString(sum[:]), parserVersionOfEO(eo))
	if len(raw) == 0 {
		return "", fmt.Errorf("EXECORD 原文字节切片缺失（切片器缺陷），拒入不归档假证")
	}
	if _, err := db.Exec(`UPDATE law_version SET expire_date=?, version_seq=1 WHERE law_id=? AND expire_date IS NULL`,
		set.IssueDate, lawID); err != nil {
		return "", fmt.Errorf("闭合首刊版本失败: %w", err)
	}
	arts := []parse.Article{{No: parse.WholeArticleNo, Content: eo.Body()}}
	fragment := filepath.Join(dataDir, "tmp-fr-eo-fragment.xml")
	if err := os.WriteFile(fragment, raw, 0o644); err != nil {
		return "", fmt.Errorf("切片落盘失败: %w", err)
	}
	defer os.Remove(fragment)
	lawName := frEOLawName(eo)
	im := &Importer{DataDir: dataDir, DB: db}
	_, err := im.Import(Request{
		DocID: docID, LawID: lawID, LawName: lawName,
		EffectLevel: "行政命令", DocForm: "US-EO",
		VersionNo: set.IssueDate + "重刊", EffectiveDate: set.IssueDate, PublishDate: set.IssueDate,
		VersionSeq: 2, AllowParallel: true,
		SourceURL:  fmt.Sprintf("https://www.govinfo.gov/bulkdata/FR/%s/FR-%s.zip", year, year),
		SourceType: "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		WholeTextMode: true, Articles: arts, PDFPath: fragment,
		MDContent:     frEOMD(eo, set),
		ParserVersion: parserVersionOfEO(eo),
	})
	if err != nil {
		return "", fmt.Errorf("版本链入账失败: %w", err)
	}
	return docID, nil
}

// frPresAliasRegister 改号更正件登记别名（更正后编号 → 首刊法）。判据（续裁②，
// 恒等表 4 变体之别名子项）：13523 系 15323 的误印号——同一份文书印错了号，
// 不是新文书，故不另立法、只挂别名（误印号 15323 首刊在库，与 13523 同文，
// 来源同一份 EXECORD 更正件，出处＝更正件正文可溯源）。source 取 corpus-text：
// 更正后编号出现在该法版本 2 的正文里。
func frPresAliasRegister(db *store.DB, alias, lawID, docID string) error {
	var articleID string
	err := db.QueryRow(`SELECT article_id FROM article WHERE doc_id=? ORDER BY article_id LIMIT 1`, docID).Scan(&articleID)
	if err != nil {
		return fmt.Errorf("出处条文定位失败: %w", err)
	}
	_, err = db.Exec(`INSERT OR IGNORE INTO law_alias(alias, law_id, source, source_article_id, built_at)
		VALUES(?, ?, 'corpus-text', ?, ?)`,
		alias, lawID, articleID, time.Now().UTC().Format(time.RFC3339))
	return err
}

func parserVersionOfEO(eo parse.FRExecutiveOrder) string {
	if eo.IdentVariant {
		return parse.ParserVersionFREOIdentRelaxed
	}
	return parse.ParserVersionFR
}

func frPresLawExists(db *store.DB, lawID string) int {
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM law WHERE law_id=?`, lawID).Scan(&n)
	return n
}

// frPresLawsByPublishDate 按刊期日命中该日入库的行政命令法（更正件引文定位用；
// 唯一命中才可用，多命中挂账转人工）。
func frPresLawsByPublishDate(db *store.DB, issueDate string) []string {
	rows, err := db.Query(`SELECT DISTINCT v.law_id FROM law_version v
		JOIN document d ON d.doc_id=v.doc_id JOIN law l ON l.law_id=v.law_id
		WHERE COALESCE(d.publish_date,'')=? AND l.effect_level='行政命令'
		ORDER BY v.law_id`, issueDate)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		out = append(out, s)
	}
	return out
}

func frBlockTexts(blocks []parse.FRBlock) []string {
	var out []string
	for _, b := range blocks {
		out = append(out, b.Text)
	}
	return out
}

// frPresDocNotes 入库 notes（字段同源照录：通道登记名 + 文书类型 + 定位 +
// 刊期 + 留证 + 解析器版本；推断日显式打标）。
func frPresDocNotes(ident, title string, id *parse.FRPresDocIdent, locator string,
	set *parse.FRPresDocSet, year, entry string, blocks []parse.FRBlock, byIssueDate bool) string {
	sum := sha256.Sum256([]byte(strings.Join(frBlockTexts(blocks), "\n\n")))
	rel := filepath.Join("incoming", "us", "FR", "FR-"+year+".zip")
	notes := fmt.Sprintf("govinfo Federal Register 总统文书归档（item 584 拍板方案①）：%s（EXECORDR 照录）；文书类型：%s；%s；刊期 %s（%s 期）；留证 %s 内 %s（文书正文 sha256 %s）；解析器 %s",
		ident, id.Kind, locator, set.IssueDateText, entry, rel, entry, hex.EncodeToString(sum[:]), parse.ParserVersionFRPresDocs)
	if id.SignDateText != "" {
		notes += "；签署日原文照录：" + id.SignDateText
	} else {
		notes += "；签署日照录缺失（标识行无日期）"
	}
	if title != "" {
		notes += "；标题照录：" + title
	}
	if byIssueDate {
		notes += "；生效日＝更正刊期日照录（标识行无签署日，布告类刊即生效；续裁④）"
	}
	return notes
}

// frPresDocMD Markdown 正文（标识行与块按原文顺序；文书类型与定位显式打标）。
func frPresDocMD(ident, title string, id *parse.FRPresDocIdent, locator string,
	blocks []parse.FRBlock, set *parse.FRPresDocSet) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# %s\n\n", ident)
	if title != "" {
		fmt.Fprintf(&md, "## %s\n\n", title)
	}
	fmt.Fprintf(&md, "文书类型：%s ｜ 定位：%s\n\n", id.Kind, locator)
	fmt.Fprintf(&md, "刊期：Federal Register %s No. %s（%s）\n\n", set.Volume, set.IssueNo, set.IssueDateText)
	for _, b := range blocks {
		if b.Kind == "heading" {
			fmt.Fprintf(&md, "## %s\n\n", b.Text)
		} else {
			fmt.Fprintf(&md, "%s\n\n", b.Text)
		}
	}
	return strings.TrimRight(md.String(), "\n") + "\n"
}

func normIdent(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
