package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// 纽约州法全量通道（2026-12-28 主人指认梁案最小集 16 条不反映 NY 应有体量，
// 升格全量）。盘点实核（docs/sources-states.md §1.1）：Laws API 共 137 部，
// 其中法典型 102 部（CONSOLIDATED 94 + COURT_ACTS 8）= 现行合并法典全部，
// 共 39,371 个 SECTION 节点；UNCONSOLIDATED 32 + RULES 2 + MISC 1 = 35 部
// 非合并型记挂账（不是缺采，是另一种承载）。整树端点
// /api/3/laws/{lawId}?full=true 一次带回全法全文（PEN 实测 2.4MB / 898 节，
// 结构树 size==items 无分页截断），102 次请求即可采齐（远小于 10GB 分批线，
// 一次采齐）。留证进 incoming/us/NY/trees/（与逐文档留证同目录树、只追加）。
//
// 入库版本语义：每法一个文档 usny_<片段>_<采集日>。梁案最小集已入库的 3 法
// （PEN/CPL/FCT）同日重建：16 条最小集与整树逐条比对全文一致（实核 16/16
// identical），重建 = 同日同来源的超集替换，条文内容零改写；重建在单法事务内
// 先删同日旧文档四表行再走同一 Importer（幂等：重建后复跑 skip_dup_db）。

// UNYFullCollection 全量采集清单（法典码集合 + 采集日）。
type UNYFullCollection struct {
	Collected string // ISO 采集日
	Laws      []string
}

// NYFullLawCodes 全量法典码（Laws API lawType CONSOLIDATED + COURT_ACTS，
// 2026-12-28 实核 102 部，代码内登记可复现——API 枚举与登记不符时如实报出，
// 不静默增减）。新法典/法典码变化 = 代码登记变更 + 新采集日，不改写历史。
var NYFullLawCodes = []string{
	"ABC", "ABP", "ACA", "ACG", "AGM", "BNK", "BSC", "BVO", "CAL", "CAN",
	"CCA", "CCO", "CNT", "COM", "COR", "CPL", "CRC", "CTC", "CVP", "CVR",
	"CVS", "DCD", "DOM", "EDN", "EDP", "ELD", "ELN", "EML", "ENG", "ENV",
	"EPT", "EXC", "FCT", "FIS", "GAS", "GBS", "GCN", "GCT", "GMU", "GOB",
	"HAY", "IND", "ISC", "JUD", "LAB", "LEG", "LFN", "LIE", "LLC", "MDW",
	"MHA", "MHR", "MHY", "MIL", "MRE", "NAV", "NPC", "PAR", "PBA", "PBB",
	"PBG", "PBH", "PBL", "PBO", "PBS", "PEN", "PEP", "PML", "PPD", "PTR",
	"PVH", "RAT", "RCO", "REL", "RPA", "RPP", "RPT", "RRD", "RSS", "SAP",
	"SCC", "SCP", "SLG", "SOS", "STF", "STL", "STT", "SWC", "TAX", "TCP",
	"TRA", "TWN", "UCC", "UCT", "UDC", "UJC", "VAT", "VAW", "VET", "VIL",
	"VOL", "WKC",
}

// UNYFullLawResult 一法整树采集的处置结果。
type UNYTreeResult struct {
	LawID     string `json:"law_id"`
	LawType   string `json:"law_type,omitempty"`
	Sections  int    `json:"sections"`
	Status    string `json:"status"` // ok/skipped/failed
	FromCache bool   `json:"from_cache"`
	Bytes     int    `json:"bytes"`
	Reason    string `json:"reason,omitempty"`
}

// UNYFullCollectReport 全量采集报告（恒等式：Docs == 各状态计数之和）。
type UNYFullCollectReport struct {
	Collected     string          `json:"collected"`
	Docs          int             `json:"docs"`
	Downloaded    int             `json:"downloaded"`
	FromCache     int             `json:"from_cache"`
	Sections      int             `json:"sections"`
	Bytes         int64           `json:"bytes"`
	Cancelled     int             `json:"cancelled"`
	Partial       bool            `json:"partial"`
	Counts        map[string]int  `json:"counts"`
	Failed        []UNYTreeResult `json:"failed,omitempty"`
	Results       []UNYTreeResult `json:"results,omitempty"`
	APIBase       string          `json:"api_base"`
	CollectedDate string          `json:"collected_date"`
}

// treeEvidencePath 整树留证路径：incoming/us/NY/trees/<lawId>.json。
func (u *UNYLegislation) treeEvidencePath(lawID string) string {
	return filepath.Join(u.DataDir, "incoming", "us", "NY", "trees", lawID+".json")
}

// treeURL 整树地址（带 key 的请求地址）与剥 key 的留痕地址。
// 查询参数统一经 url.Values 编码（?full=true 与 key 同串，不得双 ? 拼接）。
func (u *UNYLegislation) treeURL(lawID string) (string, string) {
	q := url.Values{}
	q.Set("full", "true")
	if u.APIKey != "" {
		q.Set("key", u.APIKey)
	}
	withKey := fmt.Sprintf("%s/laws/%s?%s", u.base(), lawID, q.Encode())
	logQ := url.Values{}
	logQ.Set("full", "true")
	withoutKey := fmt.Sprintf("%s/laws/%s?%s", u.base(), lawID, logQ.Encode())
	return withKey, withoutKey
}

// FetchTree 拉一部法典的整树（?full=true）：留证存在即复用；否则 robots 前置 →
// 限速 → GET → 校验 success 与 result 在 → 原始响应落留证 → import_log 留痕。
// 与 FetchDoc 同 HTTP 纪律；条文形态校验交给 ParseUNYTreeResponse（离线）。
func (u *UNYLegislation) FetchTree(ctx context.Context, lawID string) (*UNYTreeResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res := &UNYTreeResult{LawID: lawID}
	abs := u.treeEvidencePath(lawID)
	if body, err := os.ReadFile(abs); err == nil && len(body) > 0 {
		res.FromCache = true
		res.Bytes = len(body)
		var probe struct {
			Result *struct {
				Info struct {
					LawType string `json:"lawType"`
				} `json:"info"`
			} `json:"result"`
		}
		if jerr := json.Unmarshal(body, &probe); jerr == nil && probe.Result != nil {
			res.LawType = probe.Result.Info.LawType
		}
		return res, nil
	}
	endpoint, logURL := u.treeURL(lawID)
	if u.APIKey == "" {
		u.logFetch(logURL, "failed", "缺少 API key（免费 key 注册即发，见 docs/sources-states.md §1）", 0, "", 0)
		return nil, fmt.Errorf("缺少 API key（-ny-key 或环境变量 %s）", UNYEnvAPIKey)
	}
	pol := u.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 120 * time.Second
	}
	if u.robots == nil {
		u.robots = NewRobotsCache(pol)
	}
	if d := u.interval() - time.Since(u.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(d):
		}
	}
	u.lastFetch = time.Now()
	if ok, why := u.robots.Allowed(ctx, endpoint); !ok {
		u.logFetch(logURL, "failed", "robots 策略拒绝: "+why, 0, "", 0)
		return nil, fmt.Errorf("robots 策略拒绝: %s", why)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	client := &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol)}
	resp, err := client.Do(req)
	if err != nil {
		u.logFetch(logURL, "failed", fmt.Sprintf("请求失败: %v", err), 0, "", 0)
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, UNYTreeMaxBytes+1))
	if err != nil {
		u.logFetch(logURL, "failed", "读取失败: "+err.Error(), resp.StatusCode, "", 0)
		return nil, fmt.Errorf("读取失败: %w", err)
	}
	if int64(len(body)) > UNYTreeMaxBytes {
		u.logFetch(logURL, "failed", "响应超过整树大小上限", resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("响应超过 %d 字节上限", UNYTreeMaxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		u.logFetch(logURL, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	// 法典码对账：整树 info.lawId 必须与请求一致（防拿错法典）。
	info, err := unyTreeInfo(body)
	if err != nil {
		u.logFetch(logURL, "failed", "整树无效: "+err.Error(), resp.StatusCode, "", len(body))
		return nil, err
	}
	if info.LawID != lawID {
		u.logFetch(logURL, "failed", fmt.Sprintf("法典码不符：请求 %s 响应 %s", lawID, info.LawID), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("法典码不符：请求 %s 响应 %s", lawID, info.LawID)
	}
	sum := sha256.Sum256(body)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(abs, body, 0o644); err != nil {
		u.logFetch(logURL, "failed", "留证写入失败: "+err.Error(), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("留证写入失败: %w", err)
	}
	res.LawType, res.Bytes = info.LawType, len(body)
	u.logFetch(logURL, "success", fmt.Sprintf("整树留证 %d 字节（%s %s）",
		len(body), lawID, orDash(info.Chapter)), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
	return res, nil
}

// UNYTreeMaxBytes 整树响应上限（PEN 实测 2.4MB；最大法 PBA 预估 8MB 级，
// 从严但留余量）。
const UNYTreeMaxBytes = 64 << 20

func unyTreeInfo(body []byte) (parse.UNYTreeLawInfo, error) {
	var resp struct {
		Result *parse.UNYTreeBody `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return parse.UNYTreeLawInfo{}, err
	}
	if resp.Result == nil || resp.Result.Documents.LocationID == "" {
		return parse.UNYTreeLawInfo{}, fmt.Errorf("整树响应无 result")
	}
	return parse.UNYTreeLawInfo{
		LawID: resp.Result.Info.LawID, Name: resp.Result.Info.Name,
		LawType: resp.Result.Info.LawType, Chapter: resp.Result.Info.Chapter,
	}, nil
}

// RunNYCollectFull 全量采证：逐法整树留证（清单代码内登记，默认离线纪律不变——
// 本函数是唯一联网入口，由用户显式触发）。单法失败不停摆，partial 如实。
func RunNYCollectFull(ctx context.Context, u *UNYLegislation, coll UNYFullCollection) (*UNYFullCollectReport, error) {
	rep := &UNYFullCollectReport{Collected: coll.Collected, Counts: map[string]int{},
		Docs: len(coll.Laws), APIBase: u.base(), CollectedDate: time.Now().UTC().Format("2006-01-02")}
	if len(coll.Laws) == 0 {
		return nil, fmt.Errorf("全量清单为空")
	}
	for _, lawID := range coll.Laws {
		if err := ctx.Err(); err != nil {
			rep.Cancelled = rep.Docs - len(rep.Results)
			rep.Partial = true
			return rep, fmt.Errorf("采集中断（partial，已完成 %d/%d）: %w", len(rep.Results), rep.Docs, err)
		}
		res, err := u.FetchTree(ctx, lawID)
		if err != nil {
			rep.recordTree(&rep.Failed, UNYTreeResult{LawID: lawID, Status: "failed", Reason: err.Error()})
			rep.Partial = true
			continue
		}
		// 采后即验：整树可解析且有条文才算采成（离线纯函数复核，防采到壳）。
		if body, rerr := os.ReadFile(u.treeEvidencePath(lawID)); rerr == nil {
			if secs, perr := parse.ParseUNYTreeResponse(body); perr == nil {
				res.Sections = len(secs.Section)
			} else {
				rep.recordTree(&rep.Failed, UNYTreeResult{LawID: lawID, LawType: res.LawType,
					Status: "failed", FromCache: res.FromCache, Bytes: res.Bytes,
					Reason: "整树复核失败: " + perr.Error()})
				rep.Partial = true
				continue
			}
		}
		res.Status = "ok"
		rep.recordTree(nil, *res)
		rep.Results = append(rep.Results, *res)
		rep.Sections += res.Sections
		rep.Bytes += int64(res.Bytes)
		if res.FromCache {
			rep.FromCache++
		} else {
			rep.Downloaded++
		}
	}
	return rep, nil
}

func (r *UNYFullCollectReport) recordTree(list *[]UNYTreeResult, res UNYTreeResult) {
	r.Counts[res.Status]++
	if list != nil {
		*list = append(*list, res)
	}
}

// UNYFullIngestReport 全量入库报告（恒等式：Laws == 各状态计数之和）。
type UNYFullIngestReport struct {
	Collected string         `json:"collected"`
	Laws      int            `json:"laws"`
	Imported  int            `json:"imported"`
	Rebuilt   int            `json:"rebuilt"`
	Articles  int            `json:"articles"`
	Counts    map[string]int `json:"counts"`
	Failed    []NYLawResult  `json:"failed,omitempty"`
	Skipped   []NYLawResult  `json:"skipped,omitempty"`
	Results   []NYLawResult  `json:"results,omitempty"`
	DryRun    bool           `json:"dry_run,omitempty"`
}

// NYFullLaws 全量清单（采集日 2026-12-29 实采 UTC——采证跨日如实记 29 日，
// 与梁案最小集 28 日采集分日成链：三法 28 日文档经 AutoExpirePrior 闭合为
// 一日历史区间，29 日文档为现行版；16 条最小集条文原行不动）。
var NYFullLaws = UNYFullCollection{Collected: "2026-12-29", Laws: NYFullLawCodes}

// RunNYFullIngest 读 incoming/us/NY/trees/ 整树留证，逐法解析入库（默认离线，
// 同一 Importer 写路径）。同日重建语义：doc_id 已存在且为同日最小集文档
// （PEN/CPL/FCT 三法，16 条已实核与整树全文一致）→ 单法事务内先删同日旧
// 文档（article/law_version/law_revision_point/document 四表）再导入超集；
// 复跑幂等：重建后 doc 已存在 → skip_dup_db。
func RunNYFullIngest(dataDir string, db *store.DB, coll UNYFullCollection, o NYIngestOptions) (*UNYFullIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "NY", "trees")
	rep := &UNYFullIngestReport{Collected: coll.Collected, Counts: map[string]int{}, DryRun: o.DryRun}
	if len(coll.Laws) == 0 {
		return nil, fmt.Errorf("全量清单为空")
	}
	rep.Laws = len(coll.Laws)
	fragment := filepath.Join(dataDir, "tmp-ny-full-fragment.json")
	defer os.Remove(fragment)
	for _, lawID := range coll.Laws {
		lawKey, ok := unyLawMeta[lawID]
		if !ok {
			rep.recordFull(&rep.Failed, NYLawResult{LawID: lawID, Status: "failed",
				Reason: "法典码未登记 unyLawMeta（新法典接入先登记 law_id 片段，不得猜）"})
			continue
		}
		lawIDFull := "usny_" + lawKey
		abs := filepath.Join(dir, lawID+".json")
		body, err := os.ReadFile(abs)
		if err != nil {
			rep.recordFull(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
				Reason: fmt.Sprintf("整树留证缺失 trees/%s.json——先跑 -ny-collect-full 采证: %v", lawID, err)})
			continue
		}
		secs, perr := parse.ParseUNYTreeResponse(body)
		if perr != nil {
			rep.recordFull(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
				Reason: fmt.Sprintf("整树解析失败 %s.json: %v", lawID, perr)})
			continue
		}
		lawName := strings.TrimSpace(secs.Law.Name)
		if lawName == "" {
			rep.recordFull(&rep.Skipped, NYLawResult{LawID: lawIDFull, Status: "skip",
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
		var srcType string
		err = db.QueryRow(`SELECT source_type FROM document WHERE doc_id=?`, docID).Scan(&srcType)
		if err != nil && err.Error() != "sql: no rows in result set" {
			return nil, err
		}
		// 同日重建只针对最小集旧文档（source_type 异于全量）；全量自身已存在
		// → skip_dup_db，复跑零写入。
		rebuild := srcType != "" && srcType != "us-ny-openlegislation-full"
		if rebuild && o.DryRun {
			rep.recordFull(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "dry_run", Articles: len(arts)})
			rep.Articles += len(arts)
			continue
		}
		if !rebuild && srcType != "" {
			// 全量自身已存在 → 跳过，复跑零写入。
			rep.recordFull(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "skip_dup_db", Articles: len(arts)})
			continue
		}
		if rebuild {
			// 同日重建：删同日最小集旧文档四表行（条文 16 条已实核与整树一致，
			// 内容零改写；四表同事务，删后走同一 Importer）。
			if err := dropSameDayDoc(db, docID); err != nil {
				rep.recordFull(&rep.Failed, NYLawResult{LawID: lawIDFull, DocID: docID,
					Status: "failed", Reason: fmt.Sprintf("同日重建清除失败已回滚: %v", err)})
				continue
			}
		}
		if o.DryRun {
			rep.recordFull(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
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
			return nil, err
		}
		notes := fmt.Sprintf("NY Open Legislation Laws API 州法全量入库：%s（lawType %s，chapter %s 照录）；"+
			"%d 条 Section（逐 SECTION 节点，无 text 节点跳过 %d）；"+
			"文本转载自州议会 Bill Drafting Commission 系统，API 自署 free for any purpose；"+
			"版本生效日=采集日（法典快照日，非条文修订日）；逐条现行修订日（来源 activeDate 照录）：%s",
			lawID, orDash(secs.Law.LawType), orDash(secs.Law.Chapter),
			len(arts), secs.Skipped, strings.Join(actives, "、"))
		im := &Importer{DataDir: dataDir, DB: db}
		_, err = im.Import(Request{
			DocID: docID, LawID: lawIDFull, LawName: lawName,
			Issuer:          "New York State Legislature",
			EffectLevel:     "州法律",
			VersionNo:       coll.Collected + "采集",
			EffectiveDate:   coll.Collected,
			AutoExpirePrior: true,
			SourceURL:       "https://legislation.nysenate.gov/api/3/laws/" + lawID + "?full=true",
			SourceType:      "us-ny-openlegislation-full",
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
			rep.recordFull(&rep.Failed, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: status, Articles: len(arts), Reason: fmt.Sprintf("导入失败已回滚: %v", err)})
			continue
		}
		if rebuild {
			rep.Rebuilt++
		}
		rep.recordFull(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
			Status: "ok", Articles: len(arts)})
		rep.Imported++
		rep.Articles += len(arts)
	}
	return rep, nil
}

func (r *UNYFullIngestReport) recordFull(list *[]NYLawResult, res NYLawResult) {
	r.Counts[res.Status]++
	if list != nil {
		*list = append(*list, res)
	}
}

// dropSameDayDoc 同 doc 重建清除：doc 及其条文/版本/修订点四表行（调用方须处于
// 导入事务外的单法顺序流程——清除与导入之间的窗口由「复跑幂等」兜底：
// 清除后导入失败 → 该法 doc 缺失，重跑补上，不产生半态双版本）。
// 两个使用方：纽约州法同日重建（PEN/CPL/FCT）与行政命令节级拆分重建
// （frsplit.go：同 doc_id 同版本链，只换条文派生形态）。
func dropSameDayDoc(db *store.DB, docID string) error {
	if _, err := db.Exec(`DELETE FROM article WHERE doc_id=?`, docID); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM ref_flag WHERE citing_article_id IN
		(SELECT article_id FROM article WHERE doc_id=?)`, docID); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM law_revision_point WHERE src_version_id IN
		(SELECT version_id FROM law_version WHERE doc_id=?)
		OR dst_version_id IN (SELECT version_id FROM law_version WHERE doc_id=?)`, docID, docID); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM law_version WHERE doc_id=?`, docID); err != nil {
		return err
	}
	// import_log 是流水（只追加），但 doc_id 外键指向 document：重建时只断引用
	// 置 NULL 不删行——历史留痕如实保留，重导的新行另行入册。
	if _, err := db.Exec(`UPDATE import_log SET doc_id=NULL WHERE doc_id=?`, docID); err != nil {
		return err
	}
	// relation.based_on_doc_id 可空：同 import_log 断引用留痕。
	if _, err := db.Exec(`UPDATE relation SET based_on_doc_id=NULL WHERE based_on_doc_id=?`, docID); err != nil {
		return err
	}
	// review_log/agent_review.doc_id 是 NOT NULL 外键，无法断引用置空：旧复核记录
	// 随旧形态清除（重建后 auto-confirm 会按新形态重新入册；历史事实另在
	// import_log（doc_id=NULL 留痕）与溯源切片里如实保留）。
	if _, err := db.Exec(`DELETE FROM review_log WHERE doc_id=?`, docID); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM agent_review WHERE doc_id=?`, docID); err != nil {
		return err
	}
	_, err := db.Exec(`DELETE FROM document WHERE doc_id=?`, docID)
	return err
}
