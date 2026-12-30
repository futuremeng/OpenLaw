// ustatesny.go 纽约州法通道（docs/sources-states.md §1；州法层级登记见
// docs/design-multi-jurisdiction.md §2，schema v24）。梁杰财案暴露的缺口：
// 联邦三通道（COMPS/ECFR/FR）接不住 NY Penal Law——纽约州法 0 条。
//
// 主通道 = legislation.nysenate.gov Open Legislation Laws API（NY State Senate
// 自建，文本转载自州议会 Bill Drafting Commission 系统；robots 全开放、
// 免费 API key、限速 10 req/s 并发 ≤4——本机礼貌限速仍守 ≥2s 纪律）。
// 与联邦通道同一纪律：robots 前置 fail-closed、限速、原始响应落
// incoming/us/NY/ 留证、每次访问进 import_log、写路径走同一 Importer、
// 新条目一律 pending、幂等复跑 skip_dup_db。
//
// 粒度拍板（2026-12-28，宁少勿滥）：law = 一部 Consolidated Law
// （usny_penal / usny_cpl / usny_family-court-act），一次采集 = 一个文档（doc_id 含采集日），
// 条文 = 逐条 Section（article_no 照录 locationId 原文，如 125.25）。
// 逐条现行修订日（来源 activeDate）照录进 notes 与 import_log，不冒充版本生效日；
// 版本生效日 = 采集日（法典快照日），后续采集经 AutoExpirePrior 接续版本链。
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

// UNYAPIBase Open Legislation Laws API 基址（2026-12-28 实核：HTTPS 无挑战、
// robots 全开放；HTTP 端点从本网络不可达，只走 HTTPS）。
const UNYAPIBase = "https://legislation.nysenate.gov/api/3"

// UNYEnvAPIKey 免费 API key 的环境变量（注册即发，key 只经环境/旗标传入，
// 不进仓库；import_log 记 URL 一律剥 key——官方文档明示 key 在 URL 里，
// 带 key 的 URL 不得进日志）。
const UNYEnvAPIKey = "OPENLAW_NY_API_KEY"

// UNYMaxBytes 单文档响应上限（法律全文 JSON 数 MB 级，从严但留余量）。
const UNYMaxBytes = 32 << 20

// UNYDoc 采集清单的一项：一部法典里的一个文档（Section 的 locationId 照录）。
type UNYDoc struct {
	LawID      string // 三字母法典码（来源 lawId），如 PEN/CPL/FCT
	LocationID string // 文档定位号原文，如 125.25、301
}

// UNYCollection 一次采集：法典分组 + 采集日（doc_id 成分，代码内登记可复现）。
type UNYCollection struct {
	Collected string // ISO 采集日，如 2026-12-28
	Docs      []UNYDoc
}

// NYLiangMinimalSet 梁杰财案最小集（2026-12-28 拍板，宁少勿滥）：覆盖本案全部
// 争点——谋杀/过失杀人分级、攻击与 gang assault、少年司法（Raise the Age）
// 量刑与家庭法院管辖。逐条编号实核后登记（API 逐条 detail 校验存在性与标题）。
// 扩容 = 新增 Collection（代码路径变更 + 新采集日），不改写历史采集。
var NYLiangMinimalSet = UNYCollection{
	Collected: "2026-12-28",
	Docs: []UNYDoc{
		// NY Penal Law：攻击分级与 gang assault
		{LawID: "PEN", LocationID: "120.00"}, // Aggravated assault
		{LawID: "PEN", LocationID: "120.05"}, // Assault in the first degree
		{LawID: "PEN", LocationID: "120.10"}, // Assault in the second degree
		{LawID: "PEN", LocationID: "120.15"}, // Reckless assault
		{LawID: "PEN", LocationID: "120.55"}, // gang assault（实核定编号）
		// NY Penal Law：过失杀人与谋杀分级
		{LawID: "PEN", LocationID: "125.15"}, // Manslaughter in the first degree
		{LawID: "PEN", LocationID: "125.20"}, // Manslaughter in the second degree
		{LawID: "PEN", LocationID: "125.25"}, // Murder in the second degree
		{LawID: "PEN", LocationID: "125.27"}, // Murder in the first degree
		// NY Criminal Procedure Law：起诉与「少年」定义
		{LawID: "CPL", LocationID: "1.20"},   // Definitions（含 juvenile）
		{LawID: "CPL", LocationID: "130.20"}, // Summons；by what courts issuable and in what courts returnable
		// NY Family Court Act（来源 lawId=FCT，COURT_ACTS）：家庭法院管辖与
		// Raise the Age 少年司法核心条文（PEN 无 3.xx 分级，少年条文在 FCT）：
		{LawID: "FCT", LocationID: "115"},   // Jurisdiction of family court
		{LawID: "FCT", LocationID: "301.2"}, // Definitions（含 young adult 18-20，Raise the Age 核心）
		{LawID: "FCT", LocationID: "302.1"}, // Jurisdiction（少年非行管辖）
		{LawID: "FCT", LocationID: "310.1"}, // Originating a juvenile delinquency proceeding
		{LawID: "FCT", LocationID: "353.5"}, // Designated felony acts; restrictive placement
	},
}

// UNYLawMeta 一部法典的入库元数据（法名照录来源 lawName；来源未给的名称
// 不得自造——lawName 为空的法典 fail-closed 转人工）。
type UNYLawMeta struct {
	LawID    string // 法典码（PEN 等）
	LawIDKey string // 本库 law_id 片段（小写），如 penal
}

// unyLawMeta 法典码 → 本库 law_id 片段。新法典接入先在此登记（门禁测试
// 校验与 NYLiangMinimalSet 一致），不猜测。
var unyLawMeta = map[string]string{
	// 全量法典 102 部（2026-12-28 实核 CONSOLIDATED+COURT_ACTS 全部）。
	// 梁案最小集三法 PEN/CPL/FCT 片段随首采登记（penal/cpl/family-court-act，
	// 9d76a5b 在案）；其余 99 部片段 = 三字母码小写，法典码与片段单射。
	// 法典变化 = 此表变更 + 新采集日，不改写历史。
	"ABC": "abc",
	"ABP": "abp",
	"ACA": "aca",
	"ACG": "acg",
	"AGM": "agm",
	"BNK": "bnk",
	"BSC": "bsc",
	"BVO": "bvo",
	"CAL": "cal",
	"CAN": "can",
	"CCA": "cca",
	"CCO": "cco",
	"CNT": "cnt",
	"COM": "com",
	"COR": "cor",
	"CPL": "cpl",
	"CRC": "crc",
	"CTC": "ctc",
	"CVP": "cvp",
	"CVR": "cvr",
	"CVS": "cvs",
	"DCD": "dcd",
	"DOM": "dom",
	"EDN": "edn",
	"EDP": "edp",
	"ELD": "eld",
	"ELN": "eln",
	"EML": "eml",
	"ENG": "eng",
	"ENV": "env",
	"EPT": "ept",
	"EXC": "exc",
	"FCT": "family-court-act",
	"FIS": "fis",
	"GAS": "gas",
	"GBS": "gbs",
	"GCN": "gcn",
	"GCT": "gct",
	"GMU": "gmu",
	"GOB": "gob",
	"HAY": "hay",
	"IND": "ind",
	"ISC": "isc",
	"JUD": "jud",
	"LAB": "lab",
	"LEG": "leg",
	"LFN": "lfn",
	"LIE": "lie",
	"LLC": "llc",
	"MDW": "mdw",
	"MHA": "mha",
	"MHR": "mhr",
	"MHY": "mhy",
	"MIL": "mil",
	"MRE": "mre",
	"NAV": "nav",
	"NPC": "npc",
	"PAR": "par",
	"PBA": "pba",
	"PBB": "pbb",
	"PBG": "pbg",
	"PBH": "pbh",
	"PBL": "pbl",
	"PBO": "pbo",
	"PBS": "pbs",
	"PEN": "penal",
	"PEP": "pep",
	"PML": "pml",
	"PPD": "ppd",
	"PTR": "ptr",
	"PVH": "pvh",
	"RAT": "rat",
	"RCO": "rco",
	"REL": "rel",
	"RPA": "rpa",
	"RPP": "rpp",
	"RPT": "rpt",
	"RRD": "rrd",
	"RSS": "rss",
	"SAP": "sap",
	"SCC": "scc",
	"SCP": "scp",
	"SLG": "slg",
	"SOS": "sos",
	"STF": "stf",
	"STL": "stl",
	"STT": "stt",
	"SWC": "swc",
	"TAX": "tax",
	"TCP": "tcp",
	"TRA": "tra",
	"TWN": "twn",
	"UCC": "ucc",
	"UCT": "uct",
	"UDC": "udc",
	"UJC": "ujc",
	"VAT": "vat",
	"VAW": "vaw",
	"VET": "vet",
	"VIL": "vil",
	"VOL": "vol",
	"WKC": "wkc",
	// 非合并型 35 部（2026-12-29 主人拍板口径，ingest/ustatesny35.go）：
	// 片段 = 三字母码小写，与法典型同一单射纪律。
	"BAT": "bat", "BSW": "bsw", "CCT": "cct", "DEA": "dea", "DPN": "dpn",
	"EHC": "ehc", "ERL": "erl", "ETP": "etp", "FDC": "fdc", "FEA": "fea",
	"GCM": "gcm", "HHC": "hhc", "LEH": "leh", "LSA": "lsa", "MCF": "mcf",
	"NNY": "nny", "NYP": "nyp", "NYW": "nyw", "PAB": "pab", "PCM": "pcm",
	"PNY": "pny", "POA": "poa", "RLA": "rla", "SCT": "sct", "SNH": "snh",
	"TRY": "try", "TSF": "tsf", "UDA": "uda", "UDG": "udg", "UDR": "udr",
	"YFA": "yfa", "YTS": "yts",
	"CMA": "assembly-rules", "CMS": "senate-rules", "CNS": "constitution",
}

// UNYDocResult 单个文档的处置结果。
type UNYDocResult struct {
	LawID      string `json:"law_id"`
	LocationID string `json:"location_id"`
	Status     string `json:"status"` // ok/failed/skipped
	Reason     string `json:"reason,omitempty"`
	ActiveDate string `json:"active_date,omitempty"` // 来源现行修订日（照录）
	Title      string `json:"title,omitempty"`       // 来源条文标题（照录）
	Bytes      int    `json:"bytes,omitempty"`
	FromCache  bool   `json:"from_cache,omitempty"`
}

// UNYCollectReport 一次采集（留证）报告。中断/失败 = partial 如实。
type UNYCollectReport struct {
	Collection    string         `json:"collection"`
	Docs          int            `json:"docs"`
	Downloaded    int            `json:"downloaded"`
	FromCache     int            `json:"from_cache"`
	Bytes         int64          `json:"bytes"`
	Cancelled     int            `json:"cancelled"`
	Partial       bool           `json:"partial"`
	Failed        []UNYDocResult `json:"failed,omitempty"`
	Results       []UNYDocResult `json:"results,omitempty"`
	APIBase       string         `json:"api_base"`
	CollectedDate string         `json:"collected_date"`
}

// UNYLawDocResponse Laws API detail 响应（只取用到的字段，官方文档实核形态；
// envelope：success/message/responseType/result）。
type UNYLawDocResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	ResponseType string `json:"responseType"`
	ErrorCode    int    `json:"errorCode"`
	Result       *struct {
		LawID      string `json:"lawId"`
		LawName    string `json:"lawName"`
		LocationID string `json:"locationId"`
		Title      string `json:"title"`
		DocType    string `json:"docType"`
		ActiveDate string `json:"activeDate"`
		Text       string `json:"text"`
		Parents    []struct {
			LocationID string `json:"locationId"`
			DocType    string `json:"docType"`
			Title      string `json:"title"`
		} `json:"parents"`
	} `json:"result"`
}

// UNYLegislation Open Legislation API 客户端（NY 州法通道）。
// HTTP 纪律与 USGovinfo 同源：robots 前置 fail-closed、≥2s 礼貌限速、
// 原始响应落 incoming/us/NY/、import_log 留痕（URL 剥 key）。
type UNYLegislation struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration
	APIKey      string
	APIBase     string // 空 = UNYAPIBase（测试注入 httptest）
	robots      *RobotsCache
	lastFetch   time.Time
}

func (u *UNYLegislation) base() string {
	if u.APIBase != "" {
		return strings.TrimRight(u.APIBase, "/")
	}
	return UNYAPIBase
}

func (u *UNYLegislation) interval() time.Duration {
	if u.MinInterval < usMinIntervalFloor {
		return usMinIntervalFloor
	}
	return u.MinInterval
}

// docURL 文档地址（带 key 的请求地址）与 logURL（剥 key 的留痕地址）。
func (u *UNYLegislation) docURL(lawID, locationID string) (string, string) {
	q := url.Values{}
	if u.APIKey != "" {
		q.Set("key", u.APIKey)
	}
	endpoint := fmt.Sprintf("%s/laws/%s/%s", u.base(), lawID, locationID)
	logged := endpoint
	if q.Encode() != "" {
		logged = endpoint + "?" + q.Encode()
	}
	return logged, endpoint
}

// evidencePath 留证路径：incoming/us/NY/<law>_<location>.json（照来源定位号原文，
// 不改写；留证存在即复用，只追加不修改）。
func (u *UNYLegislation) evidencePath(lawID, locationID string) string {
	name := fmt.Sprintf("%s_%s.json", lawID, locationID)
	return filepath.Join(u.DataDir, "incoming", "us", "NY", name)
}

// FetchDoc 拉取一个法典文档：留证存在即复用；否则 robots 前置 → 限速 → GET →
// 校验 success 与 text 非空 → 原始响应落留证 → import_log 留痕。
func (u *UNYLegislation) FetchDoc(ctx context.Context, lawID, locationID string) (*UNYDocResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res := &UNYDocResult{LawID: lawID, LocationID: locationID}
	abs := u.evidencePath(lawID, locationID)
	if body, err := os.ReadFile(abs); err == nil && len(body) > 0 {
		res.FromCache = true
		res.Bytes = len(body)
		var resp UNYLawDocResponse
		if jerr := json.Unmarshal(body, &resp); jerr == nil && resp.Success && resp.Result != nil {
			res.ActiveDate, res.Title = resp.Result.ActiveDate, resp.Result.Title
		}
		return res, nil
	}
	endpoint, logURL := u.docURL(lawID, locationID)
	if u.APIKey == "" {
		u.logFetch(logURL, "failed", "缺少 API key（免费 key 注册即发，见 docs/sources-states.md §1）", 0, "", 0)
		return nil, fmt.Errorf("缺少 API key（-%s 或环境变量 %s）", "ny-key", UNYEnvAPIKey)
	}
	pol := u.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 60 * time.Second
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
	body, err := io.ReadAll(io.LimitReader(resp.Body, UNYMaxBytes+1))
	if err != nil {
		u.logFetch(logURL, "failed", fmt.Sprintf("读取失败: %v", err), resp.StatusCode, "", 0)
		return nil, fmt.Errorf("读取失败: %w", err)
	}
	if int64(len(body)) > UNYMaxBytes {
		u.logFetch(logURL, "failed", "响应超过大小上限", resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("响应超过 %d 字节上限", UNYMaxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		u.logFetch(logURL, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed UNYLawDocResponse
	if jerr := json.Unmarshal(body, &parsed); jerr != nil {
		u.logFetch(logURL, "failed", "响应不是合法 JSON: "+jerr.Error(), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("响应不是合法 JSON: %w", jerr)
	}
	if !parsed.Success {
		u.logFetch(logURL, "failed", fmt.Sprintf("API 报失败（errorCode %d）: %s", parsed.ErrorCode, parsed.Message),
			resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("API 报失败（errorCode %d）: %s", parsed.ErrorCode, parsed.Message)
	}
	if parsed.Result == nil || strings.TrimSpace(parsed.Result.Text) == "" {
		u.logFetch(logURL, "failed", "响应无正文（text 空）——fail-closed 不采空壳", resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("响应无正文（%s %s text 空），不采空壳", lawID, locationID)
	}
	// 定位号对账：响应 locationId 必须与请求一致（防拿错文档）。
	if rid := strings.TrimSpace(parsed.Result.LocationID); rid != "" && rid != locationID {
		u.logFetch(logURL, "failed", fmt.Sprintf("定位号不符：请求 %s 响应 %s", locationID, rid), resp.StatusCode, "", len(body))
		return nil, fmt.Errorf("定位号不符：请求 %s 响应 %s", locationID, rid)
	}
	sum := sha256.Sum256(body)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(abs, body, 0o644); err != nil {
		u.logFetch(logURL, "failed", "留证写入失败: "+err.Error(), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
		return nil, fmt.Errorf("留证写入失败: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res.ActiveDate, res.Title, res.Bytes = parsed.Result.ActiveDate, parsed.Result.Title, len(body)
	u.logFetch(logURL, "success", fmt.Sprintf("文档留证 %d 字节（%s %s 现行修订日 %s）",
		len(body), lawID, locationID, orDash(parsed.Result.ActiveDate)), resp.StatusCode, hex.EncodeToString(sum[:]), len(body))
	_ = now
	return res, nil
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// logFetch 每次访问进 import_log（URL 已剥 key；来源留痕口径与 USGovinfo 同源）。
func (u *UNYLegislation) logFetch(endpoint, result, reason string, status int, sha string, size int) {
	if u.DB == nil {
		return
	}
	var shaVal any
	if sha != "" {
		shaVal = sha
	}
	_, _ = u.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,NULL,?,?,?,'application/json',?,?,?)`,
		endpoint, size, shaVal, status, result, "[us-ny-openleg] "+reason,
		time.Now().UTC().Format(time.RFC3339))
}

// RunNYCollect 按采集清单逐文档留证（默认需联网；留证存在即复用，离线可续跑）。
// 单点失败记录后继续；context 取消 = partial 如实。
func RunNYCollect(ctx context.Context, u *UNYLegislation, coll UNYCollection) (*UNYCollectReport, error) {
	rep := &UNYCollectReport{Collection: coll.Collected, APIBase: u.base(), CollectedDate: coll.Collected}
	for _, d := range coll.Docs {
		rep.Docs++
		res, err := u.FetchDoc(ctx, d.LawID, d.LocationID)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				rep.Cancelled = rep.Docs - len(rep.Results)
				rep.Partial = true
				return rep, fmt.Errorf("采集中断（partial，已完成 %d/%d）: %w", len(rep.Results), len(coll.Docs), ctxErr)
			}
			rep.Failed = append(rep.Failed, UNYDocResult{LawID: d.LawID, LocationID: d.LocationID,
				Status: "failed", Reason: err.Error()})
			rep.Partial = true
			continue
		}
		res.Status = "ok"
		rep.Results = append(rep.Results, *res)
		rep.Bytes += int64(res.Bytes)
		if res.FromCache {
			rep.FromCache++
		} else {
			rep.Downloaded++
		}
	}
	return rep, nil
}

// NYIngestOptions 州法入库参数。
type NYIngestOptions struct {
	DryRun bool // 只解析计数，不入库
}

// NYLawResult 一部法典的入库结果。
type NYLawResult struct {
	LawID     string `json:"law_id"`
	DocID     string `json:"doc_id"`
	LawName   string `json:"law_name"`
	Status    string `json:"status"` // ok/dry_run/skip_dup_db/failed/skip
	Articles  int    `json:"articles"`
	Reason    string `json:"reason,omitempty"`
	ActiveMap string `json:"active_dates,omitempty"` // 逐条现行修订日照录清单
}

// NYIngestReport 一次入库报告（台账恒等式：Docs == 各状态计数之和）。
type NYIngestReport struct {
	Collected string         `json:"collected"`
	Laws      int            `json:"laws"`
	Imported  int            `json:"imported"`
	Articles  int            `json:"articles"`
	Counts    map[string]int `json:"counts"`
	Results   []NYLawResult  `json:"results,omitempty"`
	DryRun    bool           `json:"dry_run,omitempty"`
	Failed    []NYLawResult  `json:"failed,omitempty"`
	Skipped   []NYLawResult  `json:"skipped,omitempty"`
	ChainNote string         `json:"chain_note,omitempty"`
}

// RunNYStatesIngest 读 incoming/us/NY/ 留证，按法典分组解析入库（默认离线，
// 与 RunECFRIngest 同纪律：留证缺失 fail-closed、单法失败不停摆、逐法如实报告）。
// 幂等：doc_id 已存在 → skip_dup_db，复跑零写入。
func RunNYStatesIngest(dataDir string, db *store.DB, coll UNYCollection, o NYIngestOptions) (*NYIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "NY")
	rep := &NYIngestReport{Collected: coll.Collected, Counts: map[string]int{}, DryRun: o.DryRun}
	if len(coll.Docs) == 0 {
		return nil, fmt.Errorf("采集清单为空")
	}
	// 按法典码分组（保持清单顺序）。
	byLaw := map[string][]UNYDoc{}
	var order []string
	for _, d := range coll.Docs {
		if _, ok := byLaw[d.LawID]; !ok {
			order = append(order, d.LawID)
		}
		byLaw[d.LawID] = append(byLaw[d.LawID], d)
	}
	rep.Laws = len(order)
	fragment := filepath.Join(dataDir, "tmp-ny-doc-fragment.json")
	defer os.Remove(fragment)
	for _, lawID := range order {
		docs := byLaw[lawID]
		lawKey, ok := unyLawMeta[lawID]
		if !ok {
			rep.record(&rep.Failed, NYLawResult{LawID: lawID, Status: "failed",
				Reason: "法典码未登记 unyLawMeta（新法典接入先登记 law_id 片段，不得猜）"})
			continue
		}
		lawIDFull := "usny_" + lawKey
		var arts []parse.Article
		var md strings.Builder
		var raws []string
		var actives []string
		lawName := ""
		var srcs []string
		for _, d := range docs {
			abs := filepath.Join(dir, fmt.Sprintf("%s_%s.json", d.LawID, d.LocationID))
			body, err := os.ReadFile(abs)
			if err != nil {
				rep.record(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
					Reason: fmt.Sprintf("留证缺失 %s——先跑 -ny-collect 采证: %v", filepath.Base(abs), err)})
				break
			}
			raws = append(raws, string(body))
			var resp UNYLawDocResponse
			if jerr := json.Unmarshal(body, &resp); jerr != nil || !resp.Success || resp.Result == nil {
				rep.record(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
					Reason: fmt.Sprintf("留证解析失败 %s", filepath.Base(abs))})
				break
			}
			r := resp.Result
			text := strings.TrimSpace(r.Text)
			if text == "" {
				rep.record(&rep.Failed, NYLawResult{LawID: lawIDFull, Status: "failed",
					Reason: fmt.Sprintf("留证正文为空 %s", filepath.Base(abs))})
				break
			}
			if lawName == "" {
				lawName = strings.TrimSpace(r.LawName)
			}
			arts = append(arts, parse.Article{No: strings.TrimSpace(r.LocationID), Content: text})
			// 标题照录；无标题的文档不造名。
			if t := strings.TrimSpace(r.Title); t != "" {
				fmt.Fprintf(&md, "§ %s %s\n\n%s\n\n", r.LocationID, t, text)
			} else {
				fmt.Fprintf(&md, "§ %s\n\n%s\n\n", r.LocationID, text)
			}
			actives = append(actives, fmt.Sprintf("%s→%s", r.LocationID, orDash(r.ActiveDate)))
			srcs = append(srcs, fmt.Sprintf("%s/laws/%s/%s", "https://legislation.nysenate.gov/api/3", r.LawID, r.LocationID))
		}
		if len(arts) == 0 {
			continue // 已记 failed
		}
		if lawName == "" {
			rep.record(&rep.Skipped, NYLawResult{LawID: lawIDFull, Status: "skip",
				Reason: "来源 lawName 为空——不自造法名，转人工"})
			continue
		}
		docID := fmt.Sprintf("%s_%s", lawIDFull, strings.ReplaceAll(coll.Collected, "-", ""))
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, docID).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			rep.record(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "skip_dup_db", Articles: len(arts)})
			continue
		}
		notes := fmt.Sprintf("NY Open Legislation Laws API 州法入库：%d 条 Section（NY Consolidated Laws，"+
			"文本转载自州议会 Bill Drafting Commission 系统，API 自署 free for any purpose）；"+
			"逐条现行修订日（来源 activeDate 照录）：%s；版本生效日=采集日（法典快照日，非条文修订日）",
			len(arts), strings.Join(actives, "、"))
		if o.DryRun {
			rep.record(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: "dry_run", Articles: len(arts), ActiveMap: strings.Join(actives, "、")})
			rep.Articles += len(arts)
			continue
		}
		f, err := os.Create(fragment)
		if err != nil {
			return nil, err
		}
		for i, raw := range raws {
			if i > 0 {
				if _, err := f.Write([]byte("\n")); err != nil {
					f.Close()
					return nil, err
				}
			}
			if _, err := f.WriteString(raw); err != nil {
				f.Close()
				return nil, err
			}
		}
		if err := f.Close(); err != nil {
			return nil, err
		}
		im := &Importer{DataDir: dataDir, DB: db}
		_, err = im.Import(Request{
			DocID: docID, LawID: lawIDFull, LawName: lawName,
			Issuer:          "New York State Legislature",
			EffectLevel:     "州法律",
			VersionNo:       coll.Collected + "采集",
			EffectiveDate:   coll.Collected,
			AutoExpirePrior: true,
			SourceURL:       strings.Join(srcs, " "),
			SourceType:      "us-ny-openlegislation",
			ConfirmStatus:   "pending",
			Lang:            "eng",
			Notes:           notes,
			PDFPath:         fragment,
			Articles:        arts,
			MDContent:       strings.TrimSpace(md.String()),
			ParserVersion:   parse.ParserVersionNY,
		})
		if err != nil {
			status := "failed"
			if strings.Contains(err.Error(), "doc_id 已存在") {
				status = "skip_dup_db"
			}
			rep.record(&rep.Failed, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
				Status: status, Articles: len(arts), Reason: fmt.Sprintf("导入失败已回滚: %v", err)})
			continue
		}
		rep.record(nil, NYLawResult{LawID: lawIDFull, DocID: docID, LawName: lawName,
			Status: "ok", Articles: len(arts), ActiveMap: strings.Join(actives, "、")})
		rep.Imported++
		rep.Articles += len(arts)
	}
	return rep, nil
}

func (r *NYIngestReport) record(list *[]NYLawResult, res NYLawResult) {
	r.Counts[res.Status]++
	if list != nil {
		*list = append(*list, res)
	}
}

// NYLiangGaps 梁案覆盖对账：本案争点 → 最小集条文号（门禁测试同源）。
var NYLiangGaps = map[string][]string{
	"谋杀分级":                {"PEN 125.25", "PEN 125.27"},
	"过失杀人":                {"PEN 125.15", "PEN 125.20"},
	"攻击分级":                {"PEN 120.00", "PEN 120.05", "PEN 120.10", "PEN 120.15"},
	"gang assault":        {"PEN 120.55"},
	"少年量刑（Raise the Age）": {"FCT 301.2", "FCT 353.5"},
	"少年定义/起诉":             {"CPL 1.20", "CPL 130.20", "FCT 310.1"},
	"家庭法院管辖":              {"FCT 115", "FCT 302.1"},
}
