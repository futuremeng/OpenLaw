// ustatesny35.go：纽约州法 35 部非合并型的入库口径（2026-12-29 主人拍板，
// 设计依据 docs/sources-states.md §1.1/§1.2，家族参照 us-law 的 FR 指南「流」层）。
//
// 口径（A/B/C 三类，设计已定）：
//   - UNCONSOLIDATED 32 部：逐部实核 API 元数据的现行状态（2026-12-29 实核
//     35/35 rootRepealed=false，零整体废止——单行法/特别法现行未编纂承载），
//     入库，effect_level 州法律，doc_form 记 US-UNC，与 102 部法典型并列
//     不混层；历史/已失效承载类为零（如实：如有出现走历史挂账，本批未触发）。
//     采证实核 2026-12-29：LEH/NNY 两部整树无带正文节点（空壳 fail-closed 拒入，
//     无正文例外挂账转人工）——实入 30 部，2 部挂账如实。
//   - RULES 2 部（CMA 议会规则 / CMS 参院规则）：effect_level 州规章
//     （schema v24 预留层级，不扩 schema），doc_form 记 US-RUL。
//   - MISC 1 部（CNS 纽约州宪法）：现行入库，effect_level 州法律，
//     doc_form 记 US-CON。
//
// 关系不硬拉（A.2）：slip→codified 对应节段在来源无显式映射证据，一律留空
// （relation 零写入，如实不猜）。确认走例外条款（B 条例外通道）：本文件通道
// 登记进 autoconfirm 登记册（us-ny-openlegislation-noncodified），机器自动
// confirmed。采集复用整树通道（同一 FetchTree / 同一留证目录 trees/，只追加）。
package ingest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// NYNonCodifiedSource 非合并型通道的 source_type（例外条款登记册用）。
const NYNonCodifiedSource = "us-ny-openlegislation-noncodified"

// NY35LawCodes 35 部非合并型法典码（2026-12-28 实核 137 部枚举中
// lawType ∉ {CONSOLIDATED, COURT_ACTS} 的全部：UNCONSOLIDATED 32 +
// RULES 2 + MISC 1）。代码内登记可复现——API 枚举与登记不符时如实报出。
var NY35LawCodes = []string{
	// UNCONSOLIDATED 32（单行法/特别法，按法典码字典序）
	"BAT", "BSW", "CCT", "DEA", "DPN", "EHC", "ERL", "ETP", "FDC", "FEA",
	"GCM", "HHC", "LEH", "LSA", "MCF", "NNY", "NYP", "NYW", "PAB", "PCM",
	"PNY", "POA", "RLA", "SCT", "SNH", "TRY", "TSF", "UDA", "UDG", "UDR",
	"YFA", "YTS",
	// RULES 2（法院/议会规则类）
	"CMA", "CMS",
	// MISC 1（纽约州宪法）
	"CNS",
}

// NYNonCodifiedLaws 非合并型采集清单（采集日 2026-12-29 UTC 实采；采证跨日
// 如实记 29 日，与全量通道同一纪律）。
// 采证复用 RunNYCollectFull（同一 HTTP 纪律，仅清单不同）。
var NYNonCodifiedLaws = UNYFullCollection{Collected: "2026-12-29", Laws: NY35LawCodes}

// ny35Meta 法典码 → 逐法元数据（发布机关 / 效力等级 / doc_form 词表码）。
// 机关与法典码单射登记，来源照录 API info.name 的自署形态。
type ny35Meta struct {
	Issuer  string
	Level   string // 州法律 / 州规章
	DocForm string // dict_doc_form 码（词表加法登记）
}

var ny35LawMeta = func() map[string]ny35Meta {
	m := map[string]ny35Meta{}
	for _, c := range NY35LawCodes {
		switch c {
		case "CMA":
			m[c] = ny35Meta{Issuer: "New York State Assembly", Level: "州规章", DocForm: "US-RUL"}
		case "CMS":
			m[c] = ny35Meta{Issuer: "New York State Senate", Level: "州规章", DocForm: "US-RUL"}
		case "CNS":
			m[c] = ny35Meta{Issuer: "State of New York", Level: "州法律", DocForm: "US-CON"}
		default:
			m[c] = ny35Meta{Issuer: "New York State Legislature", Level: "州法律", DocForm: "US-UNC"}
		}
	}
	return m
}()

// NY35IngestReport 非合并型入库报告（恒等式：Laws == 各状态计数之和）。
type NY35IngestReport struct {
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

// RunNYNonCodifiedIngest 读 incoming/us/NY/trees/ 整树留证，逐法解析入库
// （默认离线，同一 Importer 写路径）。与全量通道的差异只在：效力等级/doc_form
// 逐法元数据（ny35LawMeta）、notes 记「流」层口径与现行状态实核结论、
// doc_id 用 35 部自己的采集日。复跑幂等：doc 已存在 → skip_dup_db。
func RunNYNonCodifiedIngest(dataDir string, db *store.DB, coll UNYFullCollection, o NYIngestOptions) (*NY35IngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "NY", "trees")
	rep := &NY35IngestReport{Collected: coll.Collected, Counts: map[string]int{}, DryRun: o.DryRun}
	if len(coll.Laws) == 0 {
		return nil, fmt.Errorf("非合并型清单为空")
	}
	rep.Laws = len(coll.Laws)
	fragment := filepath.Join(dataDir, "tmp-ny35-fragment.json")
	defer os.Remove(fragment)
	for _, lawID := range coll.Laws {
		lawKey, ok := unyLawMeta[lawID]
		if !ok {
			rep.record35(&rep.Failed, NYLawResult{LawID: lawID, Status: "failed",
				Reason: "法典码未登记 unyLawMeta（新法接入先登记 law_id 片段，不得猜）"})
			continue
		}
		meta, ok := ny35LawMeta[lawID]
		if !ok {
			rep.record35(&rep.Failed, NYLawResult{LawID: lawID, Status: "failed",
				Reason: "法典码未登记 ny35LawMeta"})
			continue
		}
		lawIDFull := "usny_" + lawKey
		abs := filepath.Join(dir, lawID+".json")
		body, err := os.ReadFile(abs)
		if err != nil {
			rep.record35(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
				Reason: fmt.Sprintf("整树留证缺失 trees/%s.json——先跑 -ny-collect-noncodified 采证: %v", lawID, err)})
			continue
		}
		secs, perr := parse.ParseUNYTreeResponse(body)
		if perr != nil {
			rep.record35(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
				Reason: fmt.Sprintf("整树解析失败 %s.json: %v", lawID, perr)})
			continue
		}
		lawName := strings.TrimSpace(secs.Law.Name)
		if lawName == "" {
			rep.record35(&rep.Skipped, NYLawResult{LawID: lawIDFull, Status: "skip",
				Reason: "来源 info.name 为空——不自造法名，转人工"})
			continue
		}
		arts := make([]parse.Article, 0, len(secs.Section))
		var md strings.Builder
		var actives []string
		for _, s := range secs.Section {
			arts = append(arts, parse.Article{No: s.LocationID, Content: s.Text})
			if s.Title != "" {
				fmt.Fprintf(&md, "§ %s %s\n\n%s\n\n", s.LocationID, s.Title, s.Text)
			} else {
				fmt.Fprintf(&md, "§ %s\n\n%s\n\n", s.LocationID, s.Text)
			}
			actives = append(actives, fmt.Sprintf("%s→%s", s.LocationID, orDash(s.ActiveDate)))
		}
		docID := fmt.Sprintf("%s_%s", lawIDFull, strings.ReplaceAll(coll.Collected, "-", ""))
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, docID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.record35(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "skip_dup_db", Articles: len(arts)})
			continue
		}
		if o.DryRun {
			rep.record35(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "dry_run", Articles: len(arts)})
			rep.Articles += len(arts)
			continue
		}
		f, err := os.Create(fragment)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(body); err != nil {
			f.Close()
			return nil, err
		}
		if err := f.Close(); err != nil {
			f.Close()
			return nil, err
		}
		notes := fmt.Sprintf("NY Open Legislation Laws API 非合并型入库（「流」层口径，docs/sources-states.md §1.2）："+
			"%s（lawType %s 照录）；现行状态实核 2026-12-29：来源树根 repealed=false（现行未编纂承载）；"+
			"%d 条 Section（逐 SECTION 节点，无 text 节点跳过 %d）；"+
			"文本转载自州议会 Bill Drafting Commission 系统，API 自署 free for any purpose；"+
			"版本生效日=采集日（法典快照日，非条文修订日）；slip→codified 关系来源无显式映射，留空不猜；"+
			"逐条现行修订日（来源 activeDate 照录）：%s",
			lawID, orDash(secs.Law.LawType), len(arts), secs.Skipped,
			strings.Join(actives, "、"))
		im := &Importer{DataDir: dataDir, DB: db}
		_, err = im.Import(Request{
			DocID: docID, LawID: lawIDFull, LawName: lawName,
			Issuer:          meta.Issuer,
			EffectLevel:     meta.Level,
			DocForm:         meta.DocForm,
			VersionNo:       coll.Collected + "采集",
			EffectiveDate:   coll.Collected,
			AutoExpirePrior: true,
			SourceURL:       "https://legislation.nysenate.gov/api/3/laws/" + lawID + "?full=true",
			SourceType:      NYNonCodifiedSource,
			ConfirmStatus:   "pending",
			Lang:            "eng",
			Notes:           notes,
			PDFPath:         fragment,
			Articles:        arts,
			MDContent:       strings.TrimSpace(md.String()),
			ParserVersion:   parse.ParserVersionNYFull,
		})
		if err != nil {
			status := "failed"
			if strings.Contains(err.Error(), "doc_id 已存在") {
				status = "skip_dup_db"
			}
			rep.record35(&rep.Failed, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: status, Articles: len(arts), Reason: fmt.Sprintf("导入失败已回滚: %v", err)})
			continue
		}
		rep.record35(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
			Status: "ok", Articles: len(arts)})
		rep.Imported++
		rep.Articles += len(arts)
	}
	return rep, nil
}

func (r *NY35IngestReport) record35(list *[]NYLawResult, res NYLawResult) {
	r.Counts[res.Status]++
	if list != nil {
		*list = append(*list, res)
	}
}
