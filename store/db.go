// Package store 本地 SQLite 存储层（开发文档 3.3、13 章）。
// 使用 modernc.org/sqlite（纯 Go 无 CGO，内置 FTS5），整个数据目录可拷贝迁移。
// DuckDB 仅用于离线数据体检，不在此层，不作为主库。
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// SchemaVersion 当前数据模型版本，迁移框架据此判断（见 migrate）。
// v2（2026-10）：law +eli/celex、effect_level 扩展欧盟类别；law_version +application_date/lang；
// document +lang；relation_type +依据。v1 库自动原地升级，数据保留。
// v3（2026-10）：law.effect_level 枚举 +「宪法」（flk 收录宪法与宪法修正案，此前无处归类）；
// 新表 review_log（人工确认审计）与新索引经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。
// v4（2026-10）：law +地域标引 5 列（region_code/source/rule/reviewer/reviewed_at）与新表
// region_log（law 级地域审计）。加法式：不加 CHECK、不重建表（见 docs/design-region-write.md §3）。
// 自 v4 起，结构迁移前一律先自动备份（store/backup.go），备份失败即中止迁移。
// v5（2026-10）：document +confirm_source（agent|human，区分智能体确认与人工确认，诚实展示）
// 与新表 agent_review（智能体自审核留痕）+ 两索引。加法式：ALTER ADD COLUMN + IF NOT EXISTS，
// 见 docs/design-agent-review.md。
// v6（2026-10）：新表 pack_log（更新包安装台账：基础包/增量包按包幂等导入的依据）。
// 加法式：仅新表经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。
// v7（2026-10）：多法域（docs/design-multi-jurisdiction.md）——law +jurisdiction
// （CN|EU|US，空=未标注）；effect_level CHECK 扩展美国类别（美国宪法/联邦法律/
// 联邦规章/行政命令/联邦条约）。改 CHECK 须重建表（同 v2/v3 十二步法，迁移前已自动备份）。
// v8（2026-11）：element +confirm_status（OL-2，docs/tasks-opencourt-bridge.md）——
// 要件导入一律 pending，人工确认后才 confirmed；加法式：不加 CHECK、纯 ALTER。
// 只读消费方读 v7 语料时该列缺失，element 加载层按「未确认」如实处理（不被迫升级）。
// v9（2026-11）：新表 law_alias（OL-4 法名规范化：全称 ↔ 简称/别名，来源必须语料内可溯源）。
// 加法式：仅新表经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。只读消费方读 v8 语料时
// 该表不存在，法名解析按「无别名」如实处理并给出构建指引（不被迫升级）。
// v10（2026-11）：新表 usage_event（本机使用事件台账，产品评审「度量体系」）。
// 加法式：仅新表经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。台账只记计数与结论，
// 不记检索词与案件内容，且只在写入入口记录（只读消费方不写本机台账）。
// 自 v10 起，每次真实结构迁移都在 meta.migration_report 留下「从哪个版本来、备份在哪」，
// 界面据此如实说明本机数据被升级过（不再只有内部人才看得到）。
// v11（2026-11）：多维标引（docs/design-taxonomy.md，拍板 2026-11-04）——law +部门法标引
// 5 列（subject_code/source/rule/reviewer/reviewed_at，与 region_* 同构）+ doc_form
// （文档形态，全自动机器判定）；新表 dict_subject/dict_doc_form/subject_log、派生视图
// law_status（时效五态，纯派生不缓存）与索引。加法式：不加 CHECK、不重建表。
// 只读消费方读 v10 语料时新列/视图缺失，标引与时效层按「未标注/未知」如实处理。
// v12（2026-11）：僵尸引用审计落库（docs/design-stale-ref-audit.md §6.4）——新表
// ref_flag（flag 证书与人工落判）/ ref_flag_log（批次审计，可 -undo）+ 三索引。
// 加法式：仅新表经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。只读消费方读
// v11 语料时该表不存在，引用审计层按「本机尚未记录」如实处理，不得渲染成 0。
// v13（2026-11）：新表 alias_log（法名别名人工登记审计，署名 + 结论依据逐条留痕）+ 两索引。
// 加法式：仅新表经 schemaSQL IF NOT EXISTS 自动补齐，无需结构迁移。只读消费方读 v12 语料时
// 该表不存在，登记审计按「本机无登记记录」如实处理；law_alias 本体不受影响，解析照旧。
// v14（2026-11）：沿革组归并与修订点记录（对标“征求意见稿→正式版→修订版”归并）——
// law +group_code（ALTER ADD COLUMN，加法式）；law_version +version_stage（ALTER ADD COLUMN，
// CHECK enum，默认「正式」）；新表 law_revision_point（版本间条文级差异候选，default pending，
// 人工确认写 review_log）+ 三索引。加法式：不加 CHECK、不重建表。
// 只读消费方读 v13 语料时新列/表缺失，沿革层按「未归并/版本阶段未标注/无修订点记录」
// 如实处理，不得渲染成 0 或假占位；需要写归并则必须升到 v14（结构迁移前自动备份）。
// v15（2026-11）：TW 法域层级（docs/sources-tw.md §5）——law.effect_level CHECK 扩展
// TW憲法/TW法律/TW法規命令/TW行政規則/TW地方法规五级。改 CHECK 须十二步重建表（v2/v3/v7
// 先例，迁移前自动备份）；枚举用带 TW 前缀的技术标识避撞 CN 取值，UI 按来源原文展示。
// 加法式：法域列、地域列、层级取值合法性均在应用层（DeriveJurisdiction 与门禁测试）。
// 只读消费方读 v14 语料不受影响（SchemaMin 不变）；要写 TW 条目必须升到 v15。
// v16（2026-11）：TW條約協定层级（docs/sources-tw.md §5）——law.effect_level CHECK 扩展
// 'TW條約協定'（Y 系列條約協定单元，样本 Y0000039/Y0070428 实查）。改 CHECK 仍须十二步重建；
// 加法式同 v15：只扩枚举，既有行取值不变。只读消费方读 v15 语料不受影响（SchemaMin 不变）；
// 要写條約協定条目必须升到 v16。
// v17（2026-11）：HK 法域层级（docs/sources-hk.md §5）——law.effect_level CHECK 扩展
// HK主法例/HK附屬法例/HK文件三级（data.gov.hk DOJ/HKeL 批量数据集清单原文：LegislationType
// O=主法例、S=附属法例，I 类条目 CapNoDisplay 自署「文件A1」式）。枚举用带 HK 前缀的技术
// 标识（同 v15 避撞策略；UI 按来源原文展示），法域由枚举推导（DeriveJurisdiction → HK），
// HK 条目不进地域列（与美/欧/TW 同口径）。改 CHECK 仍须十二步重建；加法式同 v15/v16：
// 只扩枚举，既有行取值不变。只读消费方读 v16 语料不受影响（SchemaMin 不变）；
// 要写 HK 条目必须升到 v17。
// v18（2026-12）：JP 法域层级（docs/sources-jp.md §5）——law.effect_level CHECK 扩展
// JP憲法/JP法律/JP政令/JP勅令/JP府省令/JP規則 六级。依据：e-Gov 法令検索 /api/2 law_type
// 枚举（Constitution/Act/CabinetOrder/ImperialOrder/MinisterialOrdinance/Rule）按来源自行归类
// 逐项对应；层级名带 JP 前缀是技术标识避撞既有取值（同 v15 起口径），UI 展示按来源原文。
// 法域由枚举推导（DeriveJurisdiction → JP），JP 条目不进地域列（与 HK/TW/US/EU 同口径）。
// 改 CHECK 仍须十二步重建；加法式同 v15–v17：只扩枚举，既有行取值不变。只读消费方读 v17
// 语料不受影响（SchemaMin 不变）；要写 JP 条目必须升到 v18。
// v19（2026-12）：VN 法域层级（docs/sources-vn.md §5）——law.effect_level CHECK 扩展
// VN宪法/VN法典/VN法律/VN法令/VN决议/VN政令/VN决定/VN指示/VN通报/VN联合通报/VN合并文本/VN公函
// 十二级。依据：vbpl.vn（越南司法部国家法规库）initialDoc.docType.code 枚举实查
// （HP/BL/L/PL/NQ/NĐ/QĐ/CT/TT/TTLT/VBHN/CV）按来源自行归类逐项对应；层级名带 VN 前缀是
// 技术标识避撞既有取值（同 v15 起口径），UI 展示按来源原文。
// 法域由枚举推导（DeriveJurisdiction → VN），VN 条目不进地域列（与 JP/HK/TW/US/EU 同口径）。
// 改 CHECK 仍须十二步重建；加法式同 v15–v18：只扩枚举，既有行取值不变。只读消费方读 v18
// 语料不受影响（SchemaMin 不变）；要写 VN 条目必须升到 v19。
// v20（2026-12）：effect_level 扩展 VN行政文书一级——vbpl.vn 清单实收 code 变体
// 实查（docs/sources-vn.md §7.5）：Lu/TTLT_TW 自署名即 Luật / Thông tư liên tịch
// （docGroup VBQPPL）归既有 VN法律/VN联合通报；VBHC（parentCode VBHC，来源自置
// 非规范文件树）按来源自行归类设 VN行政文书（TW行政規則 v15 先例同口径：非规范
// 层级入枚举、不进地域列）。加法式：只扩枚举，既有行取值不变；要写 VBHC 条目须升 v20。
// v21（2026-12）：law_version 时效 CHECK 由 expire_date > effective_date 放宽为 >=（十二步
// 重建 law_version，同 v15–v20 先例；迁移前自动备份）。同日零区间 [X,X) 代表来源自署
// 公布即同日废止（拍板 2026-12-02，docs/sources-tw.md §7.6、docs/sources-vn.md §8：废止
// 时间落到条上，law 级如实零区间入库）：该版任何日从未生效，效力状态层（sdk EffectStatus）
// 无关系佐证时如实 UNKNOWN 待人工，绝不渲染成现行有效。既有行全部满足 > 故也满足 >=，
// 存量零回填；expire 早于生效日仍为非法。只读消费方读 v20 语料不受影响（SchemaMin 不变，
// 旧 CHECK 只会更严不会误写）；要写同日废止条目须升 v21。
// v22（2026-12）：NMPA 全生命周期四级（docs/sources-nmpa.md §4，拍板 2026-12-02）——
// law.effect_level CHECK 加法式扩展 规范性文件/公告通告/政策解读/征求意见稿 四值。依据：
// www.nmpa.gov.cn 栏目自署实查（公文详情页面包屑自署「规范性文件」，公文不另设值；
// 公告通告详情页无面包屑、按栏目名自署；政策解读/征求意见列表页自署，条目含「征求意见稿」）。
// 十二步重建 law（同 v15–v21 先例；迁移前自动备份），只扩枚举，既有行取值不变。
// CN 自署层级名无撞值不加前缀（同 CN 既有各级）；法域由枚举推导（DeriveJurisdiction → CN），
// 四级入 nationalEffectLevels 护栏（中央机关自署，不进地域列）。只读消费方读 v21 语料
// 不受影响（SchemaMin 不变，旧 CHECK 只会更严不会误写）；要写 NMPA 条目须升 v22。
// v23（2026-12）：VN 十四级（docs/sources-vn.md §7.8，拍板 2026-12-06 用户拍板「可以扩表」）——
// 入库 2,314 件未知类型逐类实查：17 类 code 的 parentCode 几乎全 null（来源平铺历史
// 归类，非规范树），按自署名逐项对应——同称归既有级（LVBM-CV/LVB-VBLQ），异称设新级
// 十四级（敕令/令/规划/联合决议/协定/汇编文本/公约/其它文书/通知/部际通报/敕律/议定书/
// 备忘录/协议），自署「未定」的 CHUA_XAC_DINH 留人工不猜。
// 十二步重建 law（同 v15–v22 先例；迁移前自动备份），只扩枚举，既有行取值不变。
// 层级名带 VN 前缀是技术标识；法域由枚举推导（DeriveJurisdiction → VN），
// 十四级入 nationalEffectLevels 护栏（VN 条目不进地域列）。只读消费方读 v22 语料
// 不受影响（SchemaMin 不变，旧 CHECK 只会更严不会误写）；要写新级条目须升 v23。
// v24（2026-12-28）：effect_level 加法式扩美国州法两级「州法律/州规章」
// （NY 州法通道落地，docs/sources-states.md §1）；法域由枚举推导 → US，
// 两级入 nationalEffectLevels 护栏。只读消费方读 v23 语料不受影响。
// v25（2026-12-31）：effect_level 加法式扩「总统文书」一级（PPP 通道落地，
// docs/sources-us.md §6.2 PPP：Public Papers of the Presidents 2009–2016 八卷，
// 一总统文书一法）；法域由枚举推导 → US，入 nationalEffectLevels 护栏。
// 只读消费方读 v24 语料不受影响（SchemaMin 不变，旧 CHECK 只会更严不会误写）。
// v26（2026-12-31）：law_version +version_seq（版本链 版本序，拍板 559 选②：
// 同法多版本加版本序与生效区间，检索按版本取——COMPS 同号异文本定档 / EO 同号
// 重刊入账用）。加法式纯 ALTER ADD COLUMN + 索引，无 CHECK 变更不重建表
// （同 v5/v14 策略）；只读消费方读 v25 语料不受影响（缺列如实未编序）。
const SchemaVersion = "26"

// OL-8 版本协商（docs/tasks-opencourt-bridge.md）：
//   - SchemaMax：本 SDK 可支持的最高 schema（高于它一律 fail-closed：不迁移、
//     不部分读、绝不把 meta.schema_version 回写降级——那是数据完整性事故）；
//   - SchemaMin：只读入口可接受的最低 schema（消费方遇到更低版本 → 指引其用
//     OpenLaw 升级语料，消费方不得代跑迁移）；
//   - 写入入口（Open）可接受任何 ≤ SchemaMax 的旧版本并执行迁移链（v1→v2→v3）。
const (
	SchemaMax = SchemaVersion
	// SchemaMin 保持 "3"（2026-10 拍板，docs/design-region-write.md §9.1）：
	// 只读消费方读 v3 语料时没有地域标引列，界面显示「地域未标注」即可，
	// 不被迫升级；代价仅是看不到地域列。需要写地域则必须升到 v4。
	SchemaMin = "3"
)

// VersionGuidance schema 不匹配时统一给出的两条出路（升级消费方应用 / 换兼容
// 数据包；生产者侧则升级 OpenLaw），错误文案必须可行动。
// 文案遵守 docs/design-ui-language.md：不得出现「语料」这类内部说法（列名
// schema_version 属技术标识，保留）。
const VersionGuidance = "两条出路：① 升级本应用至支持该数据格式的版本；② 使用 OpenLaw 生成的兼容数据包（openlaw-pack build）。数据生产者请用新版 OpenLaw CLI 升级法规库数据后重新分发。"

// DB OpenLaw 数据库句柄，内嵌 *sql.DB 供上层在事务内复用。
type DB struct {
	*sql.DB
}

// Open 打开（或创建）数据目录下的 SQLite 库并完成幂等模式迁移。
// 建议路径：<dataDir>/db/openlaw.db。
// OL-8：迁移前先读 meta.schema_version——高于 SchemaMax 直接报错（不迁移、
// 不回写标记）；范围内旧版本走迁移链升级。
func Open(path string) (*DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// SQLite 单写者；限制连接数避免导入事务与查询互锁导致 busy 超时误报。
	sqlDB.SetMaxOpenConns(1)
	ver, err := readSchemaVersion(sqlDB)
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	if versionLess(SchemaMax, ver) {
		sqlDB.Close()
		return nil, fmt.Errorf("法规库数据格式版本 schema_version=%s 高于本版本支持上限 %s——拒绝打开（不迁移、不回写标记）。%s", ver, SchemaMax, VersionGuidance)
	}
	// 结构迁移前自动备份（release-process.md §4 承诺的机制；store/backup.go 实现）。
	// ver=="" 是空库/未初始化，无数据可失，不备份；版本一致不备份（避免每次启动产文件）。
	// 备份失败一律 fail-closed：不迁移、不改结构，原库保持原样。
	backupPath := ""
	if ver != "" && ver != SchemaVersion {
		backupPath, err = backupBeforeMigration(sqlDB, path, ver)
		if err != nil {
			sqlDB.Close()
			return nil, fmt.Errorf("迁移前自动备份失败，迁移已中止（库未改动）: %w", err)
		}
	}
	if err := migrate(sqlDB, ver, backupPath); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return &DB{sqlDB}, nil
}

// OpenReadOnly 只读打开（OL-7）：供消费方（如 OpenCourt）使用——
//   - DSN 追加 _pragma=query_only(1)：按连接生效，与 WAL 兼容（不用 mode=ro，
//     WAL 库只读打开仍需 -shm/-wal 可写，易失败）；
//   - 不执行 migrate、不写 meta：消费方绝不修改生产者数据；
//   - schema_version 不在 [SchemaMin, SchemaMax] 内直接报错（fail-closed）。
func OpenReadOnly(path string) (*DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=query_only(1)", path)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("只读打开数据库失败: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	ver, err := readSchemaVersion(sqlDB)
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	switch {
	case ver == "":
		sqlDB.Close()
		return nil, fmt.Errorf("法规库数据缺少 schema_version 标记（空库或未初始化）——只读入口不代跑迁移。%s", VersionGuidance)
	case versionLess(SchemaMax, ver):
		sqlDB.Close()
		return nil, fmt.Errorf("法规库数据格式版本 schema_version=%s 高于本版本支持上限 %s——拒绝打开（不部分读、不猜）。%s", ver, SchemaMax, VersionGuidance)
	case versionLess(ver, SchemaMin):
		sqlDB.Close()
		return nil, fmt.Errorf("法规库数据格式版本 schema_version=%s 低于本版本只读下限 %s——数据过旧，请用新版 OpenLaw 升级法规库数据后重试（消费方不代跑迁移）", ver, SchemaMin)
	}
	return &DB{sqlDB}, nil
}

// versionLess 按数值比较 schema 版本（双位数起字符串序失真："10" < "3"）。
// 任一侧不是纯十进制整数时回退字符串序——保持对异常值的保守行为。
func versionLess(a, b string) bool {
	ai, aerr := strconv.Atoi(a)
	bi, berr := strconv.Atoi(b)
	if aerr == nil && berr == nil {
		return ai < bi
	}
	return a < b
}

// readSchemaVersion 读取 meta.schema_version（只读查询，绝不写）。
// meta 表不存在或无该键 → 返回 ""（空库/未初始化/极旧库），由调用方按入口语义处置。
func readSchemaVersion(db *sql.DB) (string, error) {
	var ver string
	err := db.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&ver)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		// meta 表尚不存在（全新库/空库文件）不是错误：按未标记处理。
		if strings.Contains(err.Error(), "no such table") {
			return "", nil
		}
		return "", fmt.Errorf("读取 schema_version 失败: %w", err)
	}
	return strings.TrimSpace(ver), nil
}

// MigrationReport 一次真实结构迁移的留痕（meta.migration_report，界面如实展示用）。
// 没有发生过迁移时 ok=false——「没升级过」与「读不到」必须区分（诚实展示）。
type MigrationReport struct {
	OK     bool   `json:"ok"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	At     string `json:"at,omitempty"`
	Backup string `json:"backup,omitempty"`
}

// LoadMigrationReport 读取迁移留痕；meta 表缺失或无该键 → ok=false。
func LoadMigrationReport(db *sql.DB) MigrationReport {
	var raw string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil || raw == "" {
		return MigrationReport{}
	}
	var r MigrationReport
	if err := json.Unmarshal([]byte(raw), &r); err != nil || !r.OK {
		return MigrationReport{}
	}
	return r
}

// migrate 幂等迁移：先升级旧结构（v1→v2→…→v8），再执行内嵌 schema（IF NOT EXISTS 补齐）。
// from/backup 来自调用方（Open 在迁移前读到的版本与自动备份位置）：真实发生过迁移时
// 把「从哪个版本来、备份在哪」写进 meta，界面据此如实说明本机数据被升级过。
func migrate(db *sql.DB, from, backup string) error {
	// law_status 视图引用 law/law_version：任何 12 步重建（v2/v3/v7）的 DROP/RENAME
	// 都会让视图校验失败，迁移链开始前先删除，随后由 schemaSQL 统一重建（幂等）。
	if _, err := db.Exec(`DROP VIEW IF EXISTS law_status`); err != nil {
		return fmt.Errorf("数据库迁移失败（预清理 law_status）: %w", err)
	}
	if err := upgradeToV2(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v1→v2）: %w", err)
	}
	if err := upgradeToV3(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v2→v3）: %w", err)
	}
	if err := upgradeToV4(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v3→v4）: %w", err)
	}
	if err := upgradeToV5(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v4→v5）: %w", err)
	}
	if err := upgradeToV7(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v6→v7）: %w", err)
	}
	if err := upgradeToV8(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v7→v8）: %w", err)
	}
	if err := upgradeToV11(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v10→v11）: %w", err)
	}
	// v15 十二步重建必须在 schemaSQL 之前：此时 law_status 视图已在链首预清理，
	// DROP TABLE law 不会被视图引用卡住；若放在 schemaSQL 之后，视图已重建，DROP 必失败。
	if err := upgradeToV15(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v14→v15）: %w", err)
	}
	// v16 十二步重建与 v15 同理必须在 schemaSQL 之前（law_status 视图已预清理，DROP 不卡）。
	if err := upgradeToV16(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v15→v16）: %w", err)
	}
	// v17 十二步重建同 v15/v16（law_status 视图已预清理，DROP 不卡）。
	if err := upgradeToV17(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v16→v17）: %w", err)
	}
	// v18 十二步重建同 v15–v17（law_status 视图已预清理，DROP 不卡）。
	if err := upgradeToV18(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v17→v18）: %w", err)
	}
	// v19 十二步重建同 v15–v18（law_status 视图已预清理，DROP 不卡）。
	if err := upgradeToV19(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v18→v19）: %w", err)
	}
	// v20 十二步重建同 v15–v19，仅扩一个枚举取值。
	if err := upgradeToV20(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v19→v20）: %w", err)
	}
	// v21 十二步重建 law_version（时效 CHECK 放宽允许同日零区间），同 v15–v20；
	// 视图已在链首预清理，DROP 不卡。
	if err := upgradeToV21(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v20→v21）: %w", err)
	}
	// v22 十二步重建 law（effect_level 加法式扩 NMPA 四类），同 v15–v21；
	// 视图已在链首预清理，DROP 不卡。
	if err := upgradeToV22(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v21→v22）: %w", err)
	}
	// v23 十二步重建 law（effect_level 加法式扩 VN 十四级），同 v15–v22；
	// 视图已在链首预清理，DROP 不卡。
	if err := upgradeToV23(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v22→v23）: %w", err)
	}
	// v24 十二步重建 law（effect_level 加法式扩美国州法两级），同 v15–v23；
	// 视图已在链首预清理，DROP 不卡。
	if err := upgradeToV24(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v23→v24）: %w", err)
	}
	// v25 十二步重建 law（effect_level 加法式扩「总统文书」），同 v15–v24；
	// 视图已在链首预清理，DROP 不卡。
	if err := upgradeToV25(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v24→v25）: %w", err)
	}
	// v26 law_version +version_seq（版本链 版本序）：加法式纯 ALTER + 索引，
	// 不重建表（同 v5/v14 策略）。
	if err := upgradeToV26(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v25→v26）: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}
	// schemaSQL 在新库会建含 group_code/version_stage/law_revision_point 的 v14 结构；
	// 旧库结构迁移后，再以 upgradeToV14 补齐列与表（防御：db.Exec 可能只执行脚本首部，
	// 且只读消费方读 v13 语料时新列缺失由上层如实处理，不在此强制）。
	if err := upgradeToV14(db); err != nil {
		return fmt.Errorf("数据库迁移失败（v13→v14 补齐）: %w", err)
	}
	if _, err := db.Exec(`INSERT INTO meta(key, value) VALUES('schema_version', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, SchemaVersion); err != nil {
		return err
	}
	// 真实发生过迁移（旧版本 → 当前版本）才留迁移报告；空库首建与版本一致都不写。
	if from != "" && from != SchemaVersion {
		raw, err := json.Marshal(MigrationReport{OK: true, From: from, To: SchemaVersion,
			At: time.Now().UTC().Format(time.RFC3339), Backup: backup})
		if err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO meta(key, value) VALUES('migration_report', ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, string(raw)); err != nil {
			return err
		}
	}
	return nil
}

// hasColumn 判断表是否存在某列（表不存在返回 false）。
func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf(`SELECT 1 FROM pragma_table_info('%s') WHERE name = ?`, table), column)
	if err != nil {
		return false, nil // 表不存在等 → 视为无列
	}
	defer rows.Close()
	return rows.Next(), rows.Err()
}

// tableColumns 按定义顺序返回表现有列名（表不存在返回空切片）。
func tableColumns(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf(`SELECT name FROM pragma_table_info('%s') ORDER BY cid`, table))
	if err != nil {
		return nil, nil // 表不存在等 → 无列
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// upgradeToV2 将 v1 库原地升级到 v2（全新库跳过：无 law 表时由 schemaSQL 直接建 v2 结构）。
// SQLite 修改 CHECK 约束须重建表：foreign_keys 关闭 + 建新表 + 拷贝 + 改名（官方 12 步法）。
func upgradeToV2(db *sql.DB) error {
	if ok, _ := hasColumn(db, "law", "law_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v2
	}
	if ok, _ := hasColumn(db, "law", "eli"); ok {
		return nil // 已是 v2
	}
	// MaxOpenConns(1) 保证 PRAGMA 与应用共用同一连接
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`ALTER TABLE law ADD COLUMN eli TEXT`,
		`ALTER TABLE law ADD COLUMN celex TEXT`,
		`CREATE TABLE law_v2 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT
)`,
		`INSERT INTO law_v2 SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v2 RENAME TO law`,
		`ALTER TABLE law_version ADD COLUMN application_date TEXT`,
		`ALTER TABLE law_version ADD COLUMN lang TEXT NOT NULL DEFAULT 'zho'`,
		`ALTER TABLE document ADD COLUMN lang TEXT NOT NULL DEFAULT 'zho'`,
		`CREATE TABLE relation_v2 (
  src_law_id TEXT NOT NULL REFERENCES law(law_id),
  dst_law_id TEXT NOT NULL REFERENCES law(law_id),
  relation_type TEXT NOT NULL CHECK (relation_type IN ('修改','废止','解释','配套','依据')),
  based_on_doc_id TEXT REFERENCES document(doc_id),
  confirm_status TEXT NOT NULL DEFAULT 'pending',
  PRIMARY KEY (src_law_id, dst_law_id, relation_type)
)`,
		`INSERT INTO relation_v2 SELECT src_law_id,dst_law_id,relation_type,based_on_doc_id,confirm_status FROM relation`,
		`DROP TABLE relation`,
		`ALTER TABLE relation_v2 RENAME TO relation`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV3 law.effect_level CHECK 增加「宪法」（SQLite 改 CHECK 须重建表，同 v2 的 12 步法）。
// 判定依据：law 表定义文本是否已含 '宪法'（全新库由 schemaSQL 直接建 v3 结构）。
func upgradeToV3(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库，schemaSQL 直接建 v3
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'宪法'") {
		return nil // 已是 v3
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v3 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT
)`,
		`INSERT INTO law_v3 SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v3 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV4 地域标引列（docs/design-region-write.md §3）：纯加法式 ALTER ADD COLUMN。
// 刻意不加 CHECK、不重建表——v2/v3 改 CHECK 要走 12 步重建，风险高；地域取值合法性
// 放应用层与门禁测试。判定依据：law 是否已有 region_code 列（全新库由 schemaSQL 直接建 v4）。
// region_log 表与索引由随后的 schemaSQL（IF NOT EXISTS）补齐。
func upgradeToV4(db *sql.DB) error {
	if ok, _ := hasColumn(db, "law", "law_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v4 结构
	}
	if ok, _ := hasColumn(db, "law", "region_code"); ok {
		return nil // 已是 v4
	}
	for _, col := range []string{
		"region_code TEXT",
		"region_source TEXT",
		"region_rule TEXT",
		"region_reviewer TEXT",
		"region_reviewed_at TEXT",
	} {
		if _, err := db.Exec(`ALTER TABLE law ADD COLUMN ` + col); err != nil {
			return fmt.Errorf("加列 %s 失败: %w", col, err)
		}
	}
	return nil
}

// upgradeToV5 智能体自审核（docs/design-agent-review.md）：document +confirm_source。
// 纯加法式 ALTER ADD COLUMN；agent_review 表与索引由随后的 schemaSQL（IF NOT EXISTS）补齐。
// 判定依据：document 是否已有 confirm_source 列（全新库由 schemaSQL 直接建 v5）。
func upgradeToV5(db *sql.DB) error {
	if ok, _ := hasColumn(db, "document", "doc_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v5 结构
	}
	if ok, _ := hasColumn(db, "document", "confirm_source"); ok {
		return nil // 已是 v5
	}
	if _, err := db.Exec(`ALTER TABLE document ADD COLUMN confirm_source TEXT`); err != nil {
		return fmt.Errorf("加列 confirm_source 失败: %w", err)
	}
	return nil
}

// upgradeToV7 多法域（docs/design-multi-jurisdiction.md）：law 重建以扩展
// effect_level CHECK（美国类别）并新增 jurisdiction 列（SQLite 改 CHECK 须重建表，
// 同 v2/v3 十二步法；结构迁移前已自动备份，见 backup.go）。
// 判定依据：law 表是否已有 jurisdiction 列（全新库由 schemaSQL 直接建 v7 结构）。
// 回填为机器推断（依据充分、如实标注于注释）：欧盟三类效力或带 eli/celex → EU；
// 其余 → CN（v6 及以前的语料全部来自中国官方渠道与欧盟 Cellar 通道，无美国条目）。
func upgradeToV7(db *sql.DB) error {
	if ok, _ := hasColumn(db, "law", "law_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v7 结构
	}
	if ok, _ := hasColumn(db, "law", "jurisdiction"); ok {
		return nil // 已是 v7
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v7 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  jurisdiction TEXT
)`,
		`INSERT INTO law_v7 (law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,region_code,region_source,region_rule,region_reviewer,region_reviewed_at)
   SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,region_code,region_source,region_rule,region_reviewer,region_reviewed_at FROM law`,
		`UPDATE law_v7 SET jurisdiction='EU' WHERE effect_level IN ('欧盟条例','欧盟指令','欧盟决定') OR COALESCE(eli,'')<>'' OR COALESCE(celex,'')<>''`,
		`UPDATE law_v7 SET jurisdiction='CN' WHERE jurisdiction IS NULL`,
		`DROP TABLE law`,
		`ALTER TABLE law_v7 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV8 要件确认列（OL-2）：element 加法式 +confirm_status，存量一律 pending
// （旧库要件从未有过确认状态记录，按「未确认」如实处理，不得默认视为已确认）。
// 判定依据：element 表是否已有 confirm_status 列（全新库由 schemaSQL 直接建 v8 结构）。
func upgradeToV8(db *sql.DB) error {
	if ok, _ := hasColumn(db, "element", "element_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v8 结构
	}
	if ok, _ := hasColumn(db, "element", "confirm_status"); ok {
		return nil // 已是 v8
	}
	if _, err := db.Exec(`ALTER TABLE element ADD COLUMN confirm_status TEXT NOT NULL DEFAULT 'pending'`); err != nil {
		return fmt.Errorf("加列 confirm_status 失败: %w", err)
	}
	return nil
}

// upgradeToV11 多维标引（docs/design-taxonomy.md §4）：law 加法式 +部门法标引 5 列与
// doc_form。刻意不加 CHECK、不重建表（同 v4 策略）；dict_subject/dict_doc_form/
// subject_log、law_status 视图与索引由随后的 schemaSQL（IF NOT EXISTS）补齐，
// 词表种子经 INSERT OR IGNORE 幂等落库。判定依据：law 是否已有 subject_code 列
// （全新库由 schemaSQL 直接建 v11 结构）。
func upgradeToV11(db *sql.DB) error {
	if ok, _ := hasColumn(db, "law", "law_id"); !ok {
		return nil // 全新库（或空库），schemaSQL 直接建 v11 结构
	}
	if ok, _ := hasColumn(db, "law", "subject_code"); ok {
		return nil // 已是 v11
	}
	for _, col := range []string{
		"subject_code TEXT",
		"subject_source TEXT",
		"subject_rule TEXT",
		"subject_reviewer TEXT",
		"subject_reviewed_at TEXT",
		"doc_form TEXT",
	} {
		if _, err := db.Exec(`ALTER TABLE law ADD COLUMN ` + col); err != nil {
			return fmt.Errorf("加列 %s 失败: %w", col, err)
		}
	}
	return nil
}

// upgradeToV14 沿革组归并与修订点记录：law 加法式 group_code；law_version 加法式 version_stage；
// 新表 law_revision_point/revision_log + 四索引由本函数显式建（CREATE TABLE IF NOT EXISTS，
// 不依赖 schemaSQL 是否完整执行）。判定依据：law 是否已有 group_code 列（全新库由 schemaSQL 直接建 v14 结构）。
func upgradeToV14(db *sql.DB) error {
	lawOK, err := hasColumn(db, "law", "law_id")
	if err != nil {
		return err
	}
	if lawOK {
		if hasGC, _ := hasColumn(db, "law", "group_code"); !hasGC {
			if _, err := db.Exec(`ALTER TABLE law ADD COLUMN group_code TEXT`); err != nil {
				return fmt.Errorf("加列 group_code 失败: %w", err)
			}
		}
		if hasVS, _ := hasColumn(db, "law_version", "version_stage"); !hasVS {
			if _, err := db.Exec(`ALTER TABLE law_version ADD COLUMN version_stage TEXT NOT NULL DEFAULT '正式'`); err != nil {
				return fmt.Errorf("加列 version_stage 失败: %w", err)
			}
		}
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS law_revision_point (
  point_id    INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id      TEXT NOT NULL,
  src_version_id TEXT NOT NULL REFERENCES law_version(version_id),
  dst_version_id TEXT NOT NULL REFERENCES law_version(version_id),
  article_no  TEXT,
  change_type TEXT NOT NULL CHECK (change_type IN ('增设','修改','废止','解释')),
  diff_summary TEXT,
  confirm_status TEXT NOT NULL DEFAULT 'pending' CHECK (confirm_status IN ('confirmed','pending','rejected')),
  reviewer    TEXT,
  reason      TEXT,
  created_at  TEXT NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS idx_revision_point_law ON law_revision_point(law_id)`,
		`CREATE INDEX IF NOT EXISTS idx_revision_point_version ON law_revision_point(dst_version_id)`,
		`CREATE INDEX IF NOT EXISTS idx_revision_point_status ON law_revision_point(confirm_status)`,
		`CREATE TABLE IF NOT EXISTS revision_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  point_id INTEGER NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('confirm','reject','reset')),
  from_status TEXT NOT NULL,
  to_status TEXT NOT NULL,
  source TEXT NOT NULL,
  reviewer TEXT NOT NULL,
  reason TEXT,
  created_at TEXT NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS idx_revision_log_point ON revision_log(point_id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("建 revision 表/索引失败: %w", err)
		}
	}
	return nil
}

// upgradeToV15 TW 法域层级（docs/sources-tw.md §5）：law 重建以扩展 effect_level CHECK
// （SQLite 改 CHECK 须重建表，同 v2/v3/v7 十二步法；结构迁移前已自动备份，见 backup.go）。
// 判定依据：law 表定义文本是否已含 'TW憲法' 枚举（全新库由 schemaSQL 直接建 v15 结构）。
// 拷贝列取现有列交集（动态 PRAGMA table_info）：链中途 law 可能尚无 group_code
// （v13 及以前由后续 upgradeToV14 加法式补齐），不得写死列表丢数据；
// 重建 DDL 含 group_code（超集），使已有该列的库数据保留且 upgradeToV14 跳过 ALTER。
// 存量数据无需回填：本版本只扩枚举，既有行取值不变。
func upgradeToV15(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v15 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'TW憲法'") {
		return nil // 已是 v15
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v15 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v15 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v15 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV16 TW條約協定层级（docs/sources-tw.md §5）：law 重建以扩展 effect_level CHECK
// 枚举加 'TW條約協定'（十二步法同 v15；迁移前自动备份）。判定依据：law 表定义文本是否已含
// 'TW條約協定' 枚举（全新库由 schemaSQL 直接建 v16 结构）。拷贝列取现有列交集（同 v15 策略）。
// 存量数据无需回填：本版本只扩枚举，既有行取值不变。
func upgradeToV16(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v16 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'TW條約協定'") {
		return nil // 已是 v16
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v16 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v16 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v16 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV17 HK法例层级（docs/sources-hk.md §5）：law 重建以扩展 effect_level CHECK
// 枚举加 'HK主法例','HK附屬法例','HK文件'（十二步法同 v15/v16；迁移前自动备份）。判定依据：
// law 表定义文本是否已含 'HK主法例' 枚举（全新库由 schemaSQL 直接建 v17 结构）。
// 拷贝列取现有列交集（同 v15/v16 策略）。存量数据无需回填：本版本只扩枚举，既有行取值不变。
func upgradeToV17(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v17 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'HK主法例'") {
		return nil // 已是 v17
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v17 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v17 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v17 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV18 JP法令层级（docs/sources-jp.md §5）：law 重建以扩展 effect_level CHECK
// 枚举加 'JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則'（十二步法同 v15–v17；
// 迁移前自动备份）。判定依据：law 表定义文本是否已含 'JP憲法' 枚举（全新库由 schemaSQL
// 直接建 v18 结构）。拷贝列取现有列交集（同 v15–v17 策略）。存量数据无需回填：本版本
// 只扩枚举，既有行取值不变。
func upgradeToV18(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v18 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'JP憲法'") {
		return nil // 已是 v18
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v18 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v18 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v18 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV19 VN法令层级（docs/sources-vn.md §5）：law 重建以扩展 effect_level CHECK
// 枚举加 'VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报',
// 'VN联合通报','VN合并文本','VN公函'（十二步法同 v15–v18；迁移前自动备份）。判定依据：
// law 表定义文本是否已含 'VN宪法' 枚举（全新库由 schemaSQL 直接建 v19 结构）。拷贝列取现有列
// 交集（同 v15–v18 策略）。存量数据无需回填：本版本只扩枚举，既有行取值不变。
func upgradeToV19(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v19 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'VN宪法'") {
		return nil // 已是 v19
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v19 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v19 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v19 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV20 VN行政文书（docs/sources-vn.md §5/§7.5）：law 重建以扩展 effect_level CHECK
// 枚举加 'VN行政文书'（十二步法同 v15–v19；迁移前自动备份）。判定依据：law 表定义
// 文本是否已含该枚举（全新库由 schemaSQL 直接建 v20 结构）。存量数据无需回填。
func upgradeToV20(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v20 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'VN行政文书'") {
		return nil // 已是 v20
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v20 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v20 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v20 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV21 时效区间允许同日零区间（拍板 2026-12-02，docs/sources-tw.md §7.6 /
// docs/sources-vn.md §8：同日废止废止时间落到条上，law 级如实零区间入库）：
// law_version 重建以将 CHECK 由 expire_date > effective_date 改为 >=（十二步法同
// v15–v20；迁移前自动备份）。判定依据：law_version 表定义文本是否已含
// "expire_date >= effective_date"（全新库由 schemaSQL 直接建 v21 结构）。拷贝列取
// 现有列交集（同 v15 策略，旧链中途可能尚无 version_stage 列，由 upgradeToV14
// 加法式补齐）。存量零回填：既有行全部满足 > 故也满足 >=，取值不变。
func upgradeToV21(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law_version'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v21 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "expire_date >= effective_date") {
		return nil // 已是 v21
	}
	cols, err := tableColumns(db, "law_version")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law_version 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_version_v21 (
  version_id TEXT PRIMARY KEY,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  version_no TEXT NOT NULL,
  effective_date TEXT NOT NULL,
  expire_date TEXT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  is_gongbao INTEGER NOT NULL DEFAULT 0,
  application_date TEXT,
  lang TEXT NOT NULL DEFAULT 'zho',
  version_stage TEXT NOT NULL DEFAULT '正式' CHECK (version_stage IN ('草案','正式','修订')),
  UNIQUE (law_id, version_no),
  CHECK (expire_date IS NULL OR expire_date >= effective_date)
)`,
		`INSERT INTO law_version_v21 (` + colList + `) SELECT ` + colList + ` FROM law_version`,
		`DROP TABLE law_version`,
		`ALTER TABLE law_version_v21 RENAME TO law_version`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV25 将 v24 库升级到 v25：law.effect_level 加法式扩「总统文书」
// 一级（PPP 通道落地，docs/sources-us.md §6.2）。十二步重建法同 upgradeToV24。
// 判定依据：law 表定义含 '总统文书'。
func upgradeToV25(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v25 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'总统文书'") {
		return nil // 已是 v25
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v25 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约','VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议','规范性文件','公告通告','政策解读','征求意见稿','州法律','州规章','总统文书')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v25 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v25 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV26 将 v25 库升级到 v26：law_version +version_seq（版本链 版本序，
// 拍板 559 选②：同法多版本加版本序与生效区间，检索按版本取——COMPS 同号异文本
// 定档 / EO 同号重刊入账用）。加法式纯 ALTER ADD COLUMN + 索引，无 CHECK 变更
// 不重建表（同 v5/v14 策略）；判定依据：law_version 表定义含 version_seq 列。
func upgradeToV26(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law_version'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v26 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "version_seq") {
		return nil // 已是 v26
	}
	ok, err := hasColumn(db, "law_version", "version_seq")
	if err != nil || ok {
		return err
	}
	if _, err := db.Exec(`ALTER TABLE law_version ADD COLUMN version_seq INTEGER`); err != nil {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_version_law_seq ON law_version(law_id, version_seq)`)
	return err
}

// upgradeToV23 law.effect_level 加法式扩 VN 十四级（拍板 2026-12-06，
// docs/sources-vn.md §7.8：2,314 件未知类型逐类实查，parentCode 多 null 按自署名
// 逐项对应；十二步法同 v15–v22；迁移前自动备份）。判定依据：law 表定义含 'VN敕令'。
// upgradeToV24 将 v23 库升级到 v24：law.effect_level 加法式扩美国州法两级
// 「州法律/州规章」（docs/sources-states.md §1）。十二步重建法同 upgradeToV23。
func upgradeToV24(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v24 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'州法律'") {
		return nil // 已是 v24
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v24 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约','VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议','规范性文件','公告通告','政策解读','征求意见稿','州法律','州规章')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v24 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v24 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

func upgradeToV23(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v23 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'VN敕令'") {
		return nil // 已是 v23
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v23 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约','VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议','规范性文件','公告通告','政策解读','征求意见稿')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v23 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v23 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// upgradeToV22 law.effect_level 加法式扩 NMPA 全生命周期四类（拍板 2026-12-02，
// docs/sources-nmpa.md §4：已废止的也收、征求意见也收、政策解读也收）：law 重建以将
// CHECK IN 列表追加 规范性文件/公告通告/政策解读/征求意见稿 四值（十二步法同
// v15–v21；迁移前自动备份）。判定依据：law 表定义文本是否已含 "'征求意见稿'"（全新库
// 由 schemaSQL 直接建 v22 结构）。拷贝列取现有列交集（同 v15 策略）。存量零回填：
// 既有行取值均在旧枚举内，扩枚举不改任何既有取值。
func upgradeToV22(db *sql.DB) error {
	var tblSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='law'`).Scan(&tblSQL)
	if err == sql.ErrNoRows {
		return nil // 全新库（或空库），schemaSQL 直接建 v22 结构
	} else if err != nil {
		return err
	}
	if strings.Contains(tblSQL, "'征求意见稿'") {
		return nil // 已是 v22
	}
	cols, err := tableColumns(db, "law")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 无 law 表异常形态，交由 schemaSQL 直建
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = `"` + c + `"`
	}
	colList := strings.Join(quoted, ",")
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE law_v22 (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','规范性文件','公告通告','政策解读','征求意见稿')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`,
		`INSERT INTO law_v22 (` + colList + `) SELECT ` + colList + ` FROM law`,
		`DROP TABLE law`,
		`ALTER TABLE law_v22 RENAME TO law`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("%v（语句: %.60s…）", err, s)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

// CheckVersionOverlap 版本时效区间重叠检查（开发文档 13.3）。
// 时效为左闭右开区间 [effective, expire)；expire 为空串表示未失效。
// 若与既有版本区间重叠返回错误——导入器必须拦截，否则同一天会出现两个生效版本。
func (db *DB) CheckVersionOverlap(lawID, effective, expire string) error {
	const far = "9999-12-31"
	rows, err := db.Query(`
		SELECT version_id, version_no, effective_date, COALESCE(expire_date, '')
		FROM law_version
		WHERE law_id = ?
		  AND effective_date < COALESCE(NULLIF(?, ''), ?)
		  AND COALESCE(expire_date, ?) > ?`,
		lawID, expire, far, far, effective)
	if err != nil {
		return fmt.Errorf("区间重叠检查失败: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		var vid, vno, eff, exp string
		if err := rows.Scan(&vid, &vno, &eff, &exp); err != nil {
			return err
		}
		return fmt.Errorf("版本区间重叠: 既有版本 %s(%s) [%s,%s) 与待导入区间 [%s,%s) 冲突",
			vid, vno, eff, orOpen(exp), effective, orOpen(expire))
	}
	return rows.Err()
}

func orOpen(expire string) string {
	if expire == "" {
		return "未失效"
	}
	return expire
}
