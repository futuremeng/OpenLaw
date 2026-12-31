// region.go 法规地域标引的库层执行路径（F3，docs/design-region-write.md §5、§7）。
// CLI（openlaw-region）与桌面端必须共用这里——桌面端不是第二条写路径。
//
// 纪律：
//   - 机器只出建议，且只写 region_code 为空（未标注）的行——同 openlaw-level 的 WHERE 护栏，
//     因此撤销 = 把该批次写过的行清回空，无需记录原值；
//   - 人工复核过的行（region_reviewer 非空）机器一律不再写：驳回后地域留空但署名仍在，
//     不得让后续自动写入把人工结论顶回去；
//   - 机器写入 region_reviewer 一律留空（人工落判才填），界面据此显示「机器建议 · 待复核」；
//   - 每一笔都写 region_log（law 级审计），批量带 batch_id，可整批撤销；
//   - 中置信（发布机关）与冲突一律不写库，只进报告（§9.2 拍板）。
package ingest

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/futuremeng/OpenLaw/geo"
	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// 建议置信口径（报告与界面共用，避免各处自造说法）。
const (
	RegionConfMarked   = "marked"   // 已有地域标注（本次不动）
	RegionConfHigh     = "high"     // 高置信：名称前缀命中且不冲突 → 可写
	RegionConfMedium   = "medium"   // 中置信：仅发布机关命中 → 只进报告
	RegionConfConflict = "conflict" // 名称与发布机关互不隶属 → 转人工
	RegionConfNational = "national" // 国家级效力：名称里的行政区名不是本法规的地域 → 不写
	RegionConfRejected = "rejected" // 人工已驳回：留空但已复核，机器不得再写
	RegionConfNone     = "none"     // 无法判定 → 留空（绝不猜）
)

// RegionSourcePack 随更新包携带的地域来源（§9.4 拍板：机器建议随包分发，但
// region_reviewer 留空 → 接收方界面仍显示待复核）。pack 既不是「已复核」也不等于
// 本库机器判定，它的含义是「这个码来自签名包，本库尚未复核」。
const (
	RegionSourcePack = "pack"
	// regionActorPack region_log.actor：包携带写入的机器署名（非人工，不得冒充复核人）。
	regionActorPack = "openlaw-pack"
)

// DeriveJurisdiction 法域判定（v7 多法域，docs/design-multi-jurisdiction.md）：
// 由效力等级推出法域——欧盟三类 → EU；美国五类 → US；中国各级 → CN；
// TW 五级加條約協定（v15/v16，docs/sources-tw.md §5）→ TW；
// 「其他」或空 = 无法判定，返回空串（法域未标注：界面必须如实显示，禁止瞎猜）。
func DeriveJurisdiction(effectLevel string) string {
	switch effectLevel {
	case "欧盟条例", "欧盟指令", "欧盟决定":
		return "EU"
	case "美国宪法", "联邦法律", "联邦规章", "行政命令", "联邦条约":
		return "US"
	// v25：总统文书（PPP 通道，docs/sources-us.md §6.2）法域同 US。
	case "总统文书":
		return "US"
	// v24：美国州法两级（docs/sources-states.md §1，NY 通道落地）——法域同 US
	// （州法仍是美国法），联邦/州由 effect_level 区分，不另立法域码。
	case "州法律", "州规章":
		return "US"
	case "宪法", "法律", "行政法规", "监察法规", "地方性法规", "部门规章", "地方政府规章", "司法解释":
		return "CN"
	// v15：带 TW 前缀的技术标识（避撞 CN「法律」「憲法」取值，docs/sources-tw.md §5）；
	// v16 加條約協定（避撞 v7「联邦条约」取值，同口径）。
	case "TW憲法", "TW法律", "TW法規命令", "TW行政規則", "TW地方法規", "TW條約協定":
		return "TW"
	// v17：带 HK 前缀的技术标识（避撞既有取值，docs/sources-hk.md §5）；UI 展示按来源原文。
	case "HK主法例", "HK附屬法例", "HK文件":
		return "HK"
	// v18：带 JP 前缀的技术标识（避撞既有取值，docs/sources-jp.md §5），对应 e-Gov law_type
	// 枚举按来源自行归类；UI 展示按来源原文。
	case "JP憲法", "JP法律", "JP政令", "JP勅令", "JP府省令", "JP規則":
		return "JP"
	// v19：带 VN 前缀的技术标识（避撞既有取值，docs/sources-vn.md §5），对应 vbpl.vn
	// docType.code 枚举按来源自行归类；UI 展示按来源原文。
	// v20 加 VN行政文书（来源自置非规范文件树 VBHC，§5/§7.5，TW行政規則同口径）。
	// v23 加 VN 十四级（§7.8：2,314 件平铺历史归类逐类实查，parentCode 多 null，
	// 按自署名逐项对应设级）。
	case "VN宪法", "VN法典", "VN法律", "VN法令", "VN决议", "VN政令", "VN决定", "VN指示", "VN通报", "VN联合通报", "VN合并文本", "VN公函", "VN行政文书",
		"VN敕令", "VN令", "VN规划", "VN联合决议", "VN协定", "VN汇编文本", "VN公约", "VN其它文书", "VN通知", "VN部际通报", "VN敕律", "VN议定书", "VN备忘录", "VN协议":
		return "VN"
	// v22：NMPA 通道新增 CN 四级（docs/sources-nmpa.md §4 拍板 2026-12-02：全生命周期——
	// 征求意见稿→现行→废止，政策解读也收）。栏目自署照录，无撞值不加前缀（同 CN 既有各级）；
	// 公文详情页面包屑自署即规范性文件，不另设「公文」取值。
	case "规范性文件", "公告通告", "政策解读", "征求意见稿":
		return "CN"
	default:
		return ""
	}
}

// nationalEffectLevels 国家级效力等级：这类法规的地域不是「名称开头的行政区」。
// 实测抓出的反例：「台湾渔船停泊点边防治安管理办法」（issuer=公安部，部门规章）
// 按名称前缀会误标 710000 台湾省——名称里的地名不等于法规的地域归属。
// 「其他」不在列内：语料里它既可能国家级也可能地方级，不据此否决。
var nationalEffectLevels = map[string]bool{
	"宪法": true, "法律": true, "行政法规": true, "监察法规": true,
	"部门规章": true, "司法解释": true,
	"欧盟条例": true, "欧盟指令": true, "欧盟决定": true,
	// v7 多法域：美国联邦各级同样不适用「名称开头行政区」规则（中国区划码与其无关）。
	"美国宪法": true, "联邦法律": true, "联邦规章": true, "行政命令": true, "联邦条约": true,
	// v25：总统文书（PPP 八卷，总统文书汇编非规范文件树）同口径不进地域列。
	"总统文书": true,
	// v24：美国州法同口径——「纽约州刑法典」名称开头的「纽约」不是中国行政区划，
	// 州法条目不进地域列（docs/sources-states.md）。
	"州法律": true, "州规章": true,
	// v15：TW 各级一律不进地域列（docs/sources-tw.md §5，与美/欧同口径：region 列只表达
	// CN 内区划归属）。区划表 710000 与 TW 条目无任何写入关系，两列不得互相推导。
	"TW憲法": true, "TW法律": true, "TW法規命令": true, "TW行政規則": true, "TW地方法規": true,
	// v16：條約協定同口径不进地域列。
	"TW條約協定": true,
	// v17：HK 三级一律不进地域列（docs/sources-hk.md §5，与 TW/美/欧同口径）。
	"HK主法例": true, "HK附屬法例": true, "HK文件": true,
	// v18：JP 六级一律不进地域列（docs/sources-jp.md §5，与 HK/TW/美/欧同口径）。
	"JP憲法": true, "JP法律": true, "JP政令": true, "JP勅令": true, "JP府省令": true, "JP規則": true,
	// v19：VN 十二级一律不进地域列（docs/sources-vn.md §5，与 JP/HK/TW/美/欧同口径）。
	"VN宪法": true, "VN法典": true, "VN法律": true, "VN法令": true, "VN决议": true, "VN政令": true,
	"VN决定": true, "VN指示": true, "VN通报": true, "VN联合通报": true, "VN合并文本": true, "VN公函": true,
	// v20：VN行政文书同口径不进地域列（docs/sources-vn.md §7.5）。
	"VN行政文书": true,
	// v23：VN 十四级同口径不进地域列（docs/sources-vn.md §7.8）。
	"VN敕令": true, "VN令": true, "VN规划": true, "VN联合决议": true,
	"VN协定": true, "VN汇编文本": true, "VN公约": true, "VN其它文书": true,
	"VN通知": true, "VN部际通报": true, "VN敕律": true, "VN议定书": true,
	"VN备忘录": true, "VN协议": true,
	// v22：NMPA 四类（docs/sources-nmpa.md §4）：中央机关栏目自署，名称开头地名永不
	// 触发地域规则（若日后 CN 通道收录地方规范性文件，此护栏再议）。
	"规范性文件": true, "公告通告": true, "政策解读": true, "征求意见稿": true,
}

// RegionMarker 地域标引执行器（库层）。
type RegionMarker struct {
	DB *store.DB
}

// RegionCandidate 一条法规的地域建议（报告一行）。
type RegionCandidate struct {
	LawID       string
	Name        string
	Issuer      string
	EffectLevel string
	Code        string // 建议区划码；空 = 无建议
	RegionPath  string // 行政区路径名（空 = 未标注/未知码）
	Rule        int    // 规则号（0 = 无）
	Confidence  string // RegionConf* 之一
	Note        string // 依据（写入 region_rule，供复核追溯）
}

// RegionCounts 试采统计。分类计数，不给单一「覆盖率」了事。
type RegionCounts struct {
	Total         int
	AlreadyMarked int
	High          int
	Medium        int
	Conflict      int
	National      int
	Rejected      int
	Undecided     int
}

// Scan 只读扫描全库，给出每条法规的地域建议与分类计数。
func (m *RegionMarker) Scan() ([]RegionCandidate, RegionCounts, error) {
	rows, err := m.DB.Query(`SELECT law_id, name, COALESCE(issuer,''), COALESCE(region_code,''),
		COALESCE(effect_level,''), COALESCE(region_reviewer,'') FROM law ORDER BY law_id`)
	if err != nil {
		return nil, RegionCounts{}, fmt.Errorf("读取法规清单失败: %w", err)
	}
	defer rows.Close()
	var out []RegionCandidate
	var cnt RegionCounts
	for rows.Next() {
		var lawID, name, issuer, existing, effectLevel, reviewer string
		if err := rows.Scan(&lawID, &name, &issuer, &existing, &effectLevel, &reviewer); err != nil {
			return nil, RegionCounts{}, err
		}
		c := RegionCandidate{LawID: lawID, Name: name, Issuer: issuer, EffectLevel: effectLevel}
		cnt.Total++
		switch classify(&c, existing, reviewer) {
		case "marked":
			cnt.AlreadyMarked++
		case "rejected":
			cnt.Rejected++
		case "national":
			cnt.National++
		case "high":
			cnt.High++
		case "medium":
			cnt.Medium++
		case "conflict":
			cnt.Conflict++
		default:
			cnt.Undecided++
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, RegionCounts{}, err
	}
	return out, cnt, nil
}

// classify 单条法规的地域判定分类。Scan（全量）与 SuggestOne（单条）共用这一份实现，
// 保证面板里看到的「为什么没写」与批量扫描的口径完全一致，不会两边各说一套。
// 返回桶名：marked / rejected / national / high / medium / conflict / none。
func classify(c *RegionCandidate, existing, reviewer string) string {
	switch {
	case existing != "":
		c.Confidence, c.Code = RegionConfMarked, existing
		c.RegionPath = geo.PathName(existing)
		c.Note = "已标注"
		if reviewer != "" {
			c.Note = "已标注（人工已复核：" + reviewer + "）"
		}
		if c.RegionPath == "" {
			c.Note = "已标注（区划码不在内置区划表内）" // 如实呈现，不假装可解释
		}
		return "marked"
	case reviewer != "":
		// 人工驳回/清除过的行：留空但已复核，机器不得再写（Apply 的 WHERE 同样拦）
		c.Confidence = RegionConfRejected
		c.Note = "人工已复核并留空（" + reviewer + "），机器不再写入"
		return "rejected"
	case nationalEffectLevels[c.EffectLevel]:
		// 护栏：国家级效力的法规，名称开头的地名不是它的地域归属（见 nationalEffectLevels 注释）
		c.Confidence = RegionConfNational
		c.Note = "国家级效力（" + c.EffectLevel + "），不按名称标地域"
		return "national"
	default:
		s := parse.SuggestRegion(c.Name, c.Issuer)
		c.Code, c.RegionPath, c.Rule, c.Note = s.Code, s.Name, s.Rule, s.Note
		switch {
		case s.Conflict:
			c.Confidence = RegionConfConflict
			return "conflict"
		case s.HighConfidence():
			c.Confidence = RegionConfHigh
			return "high"
		case s.Code != "":
			c.Confidence = RegionConfMedium
			return "medium"
		default:
			c.Confidence = RegionConfNone
			return "none"
		}
	}
}

// SuggestOne 单条法规的地域判定（面板预览用；与 Scan 同一分类口径）。
func (m *RegionMarker) SuggestOne(lawID string) (RegionCandidate, error) {
	if m.DB == nil {
		return RegionCandidate{}, errors.New("未连接数据库")
	}
	var name, issuer, existing, effectLevel, reviewer string
	err := m.DB.QueryRow(`SELECT name, COALESCE(issuer,''), COALESCE(region_code,''),
		COALESCE(effect_level,''), COALESCE(region_reviewer,'') FROM law WHERE law_id=?`, lawID).
		Scan(&name, &issuer, &existing, &effectLevel, &reviewer)
	if errors.Is(err, sql.ErrNoRows) {
		return RegionCandidate{}, fmt.Errorf("法规 %s 不存在", lawID)
	}
	if err != nil {
		return RegionCandidate{}, err
	}
	c := RegionCandidate{LawID: lawID, Name: name, Issuer: issuer, EffectLevel: effectLevel}
	classify(&c, existing, reviewer)
	return c, nil
}

// Apply 写入高置信建议（调用方负责先给用户看过报告）。返回 batch_id 与实际写入条数。
// 只写 region_code 为空的行：已被人工或其他批次标注的一律跳过，不覆盖。
func (m *RegionMarker) Apply(cands []RegionCandidate) (string, int, error) {
	batchID := fmt.Sprintf("region-%s", time.Now().UTC().Format("20060102T150405Z"))
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := m.DB.Begin()
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, c := range cands {
		if c.Confidence != RegionConfHigh {
			continue // 中置信与冲突一律不写（§9.2）
		}
		res, err := tx.Exec(`UPDATE law SET region_code=?, region_source='auto', region_rule=?,
			region_reviewer=NULL, region_reviewed_at=NULL
			WHERE law_id=? AND (region_code IS NULL OR region_code='') AND region_reviewer IS NULL`,
			c.Code, c.Note, c.LawID)
		if err != nil {
			return "", 0, fmt.Errorf("写入地域失败（%s）: %w", c.LawID, err)
		}
		if aff, _ := res.RowsAffected(); aff == 1 {
			n++
			if _, err := tx.Exec(`INSERT INTO region_log(law_id,action,to_code,source,rule,actor,batch_id,created_at)
				VALUES(?,'suggest',?,'auto',?,'openlaw-region',?,?)`,
				c.LawID, c.Code, c.Note, batchID, now); err != nil {
				return "", 0, fmt.Errorf("写地域审计失败（%s）: %w", c.LawID, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return "", 0, err
	}
	return batchID, n, nil
}

// Undo 撤销某批次的机器建议。apply=false 只计数（干跑），与批量流转「先干跑再执行」一致。
// 只撤销仍是该批原样的行（region_reviewer 为空且 region_code 仍等于该批写入值）——
// 已被人工落判的绝不清除。
func (m *RegionMarker) Undo(batchID string, apply bool) (int, error) {
	rows, err := m.DB.Query(`SELECT r.law_id, r.to_code FROM region_log r JOIN law l ON l.law_id = r.law_id
		WHERE r.batch_id = ? AND r.action = 'suggest'
		  AND l.region_reviewer IS NULL AND l.region_code = r.to_code`, batchID)
	if err != nil {
		return 0, fmt.Errorf("查询批次失败: %w", err)
	}
	type target struct{ lawID, code string }
	var targets []target
	for rows.Next() {
		var x target
		if err := rows.Scan(&x.lawID, &x.code); err != nil {
			rows.Close()
			return 0, err
		}
		targets = append(targets, x)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if !apply {
		return len(targets), nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := m.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, x := range targets {
		res, err := tx.Exec(`UPDATE law SET region_code=NULL, region_source=NULL, region_rule=NULL,
			region_reviewer=NULL, region_reviewed_at=NULL
			WHERE law_id=? AND region_reviewer IS NULL AND region_code=?`, x.lawID, x.code)
		if err != nil {
			return 0, fmt.Errorf("撤销失败（%s）: %w", x.lawID, err)
		}
		if aff, _ := res.RowsAffected(); aff == 1 {
			n++
			if _, err := tx.Exec(`INSERT INTO region_log(law_id,action,from_code,source,actor,batch_id,reason,created_at)
				VALUES(?,'undo',?,'auto','openlaw-region',?,?,?)`,
				x.lawID, x.code, batchID, "撤销批次 "+batchID, now); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}
