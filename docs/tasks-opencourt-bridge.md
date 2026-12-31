# 任务清单：OpenCourt 对接桥（opencourt-bridge）

OpenCourt 侧盘点（2026-10-28）发现：本仓库已具备的能力大多够用，缺的是**六个契约点**
——其中三个是 OpenCourt 侧越界做了本应由本仓库负责的事（需要本仓库提供正确出口才能
修掉），三个是数据/接口缺口。

边界原则（与 OpenCourt `docs/architecture.md` §跨项目边界 一致）：
**谁拥有语料，谁拥有该语料的索引、检索与语料层校验。** 本仓库回答「这个引用真不真、
当时哪个版本生效、溯源断没断、要件确认了没有」；OpenCourt 回答「在本案里能不能用、
怎么呈现」。本清单不含任何 OpenCourt 侧改动。

## 优先级速览

| # | 任务 | 优先级 | 阻塞什么 |
|---|---|---|---|
| OL-7 | sdk 只读入口 `OpenReadOnly` | **P0**（✅ 2026-10-28 完成） | 一并安装时的数据完整性（隐患 H1） |
| OL-8 | schema 版本协商（不匹配即拒） | **P0**（✅ 2026-10-28 完成） | schema 版本被消费方回写降级（隐患 H2） |
| OL-2 | 构成要件导入 CLI（`openlaw-element`） | **P0**（✅ 2026-11-02 完成：schema v8 element +confirm_status、民间借贷样板端到端） | OpenCourt v0.2 M4 全部（`element` 表当前 **0 行**） |
| OL-1 | 显式 `effect_status` 字段 | **P0**（✅ 2026-11-02 完成：Search/GetArticle/ResolveVersion 三出口） | OpenCourt 停止自行推导法条效力（违例 V1） |
| OL-3 | 要件名封闭候选集查询 | P1（✅ 2026-11-03 完成：`sdk.ListElements` 只出已确认要件） | OpenCourt 阅卷抽取的要件归属（违例 V3） |
| OL-4 | 法名规范化/别名解析 + 候选列表 | P1（✅ 2026-11-03 完成：schema v9 `law_alias` + 四级解析 + OL-1010 候选） | 文书引用核验可用性（简称引用极常见） |
| OL-5 | 程序期限规则查询（带法条引用） | P2 | OpenCourt 程序守护的规则溯源（违例 V4，v0.3） |
| OL-6 | sdk 接口稳定性承诺 | 持续 | OpenCourt 进程内 import 是编译期耦合 |
| OL-9 | 清单采集通道内聚本仓库（browser 包 + `openlaw-govlist`） | **P0**（✅ 2026-10-28 完成） | 独立分发时清单层曾依赖 OpenCourt（违例 V5） |
| OL-10 | 本仓库桌面客户端（Wails v2，对齐 OpenCourt 技术栈；语料状态/确认闸口 UI/采集任务面板） | P1（✅ 2026-10-28 M1–M3 完成：状态+分诊/检索/确认/采集任务/运维 check·pack/设置） | 「自带管理界面与客户端」的边界前提（integration-model.md §1）当前只有 CLI |

> 边界前提（OpenCourt `docs/integration-model.md`）：**代码各自分发，语料只有一份；
> 谁生产语料谁独占写权，消费方一律只读。** OL-7/OL-8 就是把这条纪律写进本仓库的
> 打开路径——现状是任何调用方一打开库就会跑迁移并回写 `schema_version`。

---

## OL-7 sdk 只读入口（P0）

> ✅ 2026-10-28 已实现：`store.OpenReadOnly` + `sdk.OpenReadOnly`（query_only、不
> 迁移、版本协商见 OL-8）；验收单测见 `store/version_test.go`；契约写入 docs/api.md §1。

**现状**：`store.Open()` 的 DSN 是
`file:...?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)`
——**读写打开**，且 `Open()` 无条件执行 `migrate()`。任何调用方（含 OpenCourt）一打开
语料就会写库：这是「消费方修改生产者数据」，与边界纪律冲突（隐患 H1）。

**要求**

- 新增 `sdk.OpenReadOnly(dataDir) (*OpenLaw, error)`：
  - DSN 追加 `_pragma=query_only(1)`；
  - **不执行 migrate**、不写 `meta`；
  - `schema_version` 高于支持范围时直接返回错误（见 OL-8）。
- `sdk.New` 保留给本仓库自己的写入路径（ingest / confirm / pack import / check）。
- 在 `docs/api.md` 明确写：**上层应用必须用 `OpenReadOnly`**；用 `New` 打开他人语料
  属于越权。

> 为什么不用 `mode=ro`：WAL 模式库只读打开仍需 `-shm`/`-wal` 可写，容易失败；
> `query_only` 是按连接生效的 pragma，与 WAL 兼容，且能挡住误写的 SQL。

**验收**：只读入口打开语料后 `md5`/`mtime` 不变；对只读连接执行 `INSERT` 报错；
单测覆盖「只读入口不跑迁移」。

## OL-8 schema 版本协商（P0）

> ✅ 2026-10-28 已实现：`SchemaMin/SchemaMax` 导出、两入口先读后判、超上限拒开且
> 不回写、manifest +producer_version/schema_version（签名覆盖）；验收见
> `store/version_test.go`（v99 标记保持不变）。

**现状**：`migrate()` 末尾执行

```sql
INSERT INTO meta(key, value) VALUES('schema_version', ?)
  ON CONFLICT(key) DO UPDATE SET value = excluded.value
```

把 `meta.schema_version` 无条件写成**内嵌 SDK 的** `SchemaVersion`（当前 `"3"`）。
若语料由更新的 OpenLaw 产出（schema v4），旧 SDK 一打开就把标记**回写成 v3**：
结构仍是 v4，声称却是 v3，后续新版 CLI 会重跑迁移（隐患 H2，数据完整性事故）。

**要求**

- 导出 `SchemaMin` / `SchemaMax`（本 SDK 可读写与可只读的范围）。
- 打开流程改为：先读 `meta.schema_version`（不写）→
  - `> SchemaMax` ⇒ **返回错误**，不迁移、不部分读；
  - `< SchemaMin` ⇒ 返回错误（提示用 OpenLaw 升级语料）；
  - 范围内 ⇒ 写入路径才跑 `migrate()`；只读路径跳过。
- `manifest.json` 增加 `producer_version`（产出该语料的 OpenLaw 版本）与
  `schema_version`，受 Ed25519 签名覆盖；消费方可据此显示来源。
- 错误文案包含两条出路：升级消费方应用 / 用兼容语料包。

**验收**：构造 `schema_version='99'` 的库，旧 SDK 两种入口均报错且**不改动该值**；
`producer_version` 缺失时按「来源未知」处理而非报错。

## OL-1 显式 `effect_status`（P0）

**现状**：`Search` / `GetArticle` / `ResolveVersion` 只返回 `effective_date` 与
`expire_date`，由上层自行推断效力。OpenCourt 目前的做法（`plugins/law_openlaw.go`
的 `openlawStatus()`）是「`expire_date` 非空 → `AMENDED`，否则 `EFFECTIVE`」——
**效力判定发生在语料层之外**，这是越界，且判不出废止（OpenLaw 10 章纪律：机器不自动
判定废止，须 `confirmed` 的 relation 证据）。

**要求**

- `Search` 的每条 hit、`GetArticle` / `ResolveVersion` 的 `Data` 增加
  `effect_status` 字段，取值：

  | 值 | 判定依据 |
  |---|---|
  | `EFFECTIVE` | 版本区间覆盖当下，且无 `confirmed` 的废止/接续关系 |
  | `AMENDED` | 被后续版本接续（`expire_date` 非空）且有 `confirmed` relation |
  | `REPEALED_PENDING` | 存在废止/接续 relation 但 `confirm_status != confirmed` |
  | `UNKNOWN` | 版本链不完整或 relation 缺失 |

- 判定只依据 `law_version` 链 + `relation`（**仅 `confirm_status = confirmed` 可判
  `REPEALED`**），与现有 10 章纪律一致；不确定就返回 `UNKNOWN`，不猜。
- 保留 `effective_date` / `expire_date` 原字段不变（向后兼容）。

**验收**：表驱动单测覆盖四种取值；`relation` 为 `pending` 时绝不出现 `REPEALED`；
`docs/api.md` §3 字段表同步。

## OL-2 构成要件导入 CLI（P0）

**现状**：`element` 表 **0 行**（对比 `law` 27955 / `article` 1334070）。`cmd/` 下
无任何 element 导入工具。`AnalyzeElements` 因此永远返回
「案由无已录入构成要件，请先人工确认并导入要件」——上层要件匹配失去数据基础。

**要求**

- 新增 `cmd/openlaw-element/`：CSV/JSON 导入构成要件到 `element` 表
  （`element_id / article_id / case_type / name / description / how_to_attack`）。
- 默认 `confirm_status = pending`，人工确认后才 `confirmed`；全程 `review_log` 留痕
  （复用 `openlaw-confirm` 的判定与审计语义）。
- `article_id` 必须存在且可溯源；关联不到条文的行**如实拒绝并报告**，不静默丢弃。
- 幂等：重复导入同一 `element_id` 更新而非新增；`-dry-run` 默认，`-apply` 才写库。
- 至少打通一个民事案由（建议民间借贷）作为样板，供 OpenCourt 端到端验证。

**验收**：`make test` 通过；导入 → `AnalyzeElements("民间借贷", facts)` 返回非空
`covered` / `missing_elements`；未确认要件在 `Warnings` 中提示待人工确认。

## OL-3 要件名封闭候选集（P1）

**现状**：OpenCourt 阅卷 prompt 让模型自由填 `related_element`（"可选要件名"），
生成的要件名与 `element.name` 对不上，要件匹配形同虚设。

**要求**：sdk 增加 `ListElements(caseType) Result`，返回该案由下**已确认**要件的
`element_id / name` 列表。用途是作为上层抽取时的封闭候选集（模型只能选其一或留空），
不是让上层自由生成。

**验收**：单测（案由不存在 → `not_found`；无已确认要件 → `ok` + 空列表 + warning）；
`docs/api.md` 接口清单同步。

**✅ 完成（2026-11-03）**：`element.ListConfirmedElements` / `CaseTypeKnown` /
`ConfirmStatusKnown` + `sdk.ListElements(caseType)`。只暴露 `confirm_status=confirmed`
的要件；案由未登记 → `not_found`，已登记但无已确认要件 → `ok` + 空表 + 提示；旧语料
（无确认状态列）一律按待复核处理并如实说明。测试见 `element/loader_test.go`、
`sdk/lawname_test.go`。

## OL-4 法名规范化与别名解析（P1）


**现状**：`CheckCitation(lawName, ...)` / `ResolveVersion(lawName, ...)` 按法规名精确
查找。文书里大量使用简称（《民法典》↔《中华人民共和国民法典》），解析失败直接
OL-1001，核验可用性差。

**要求**

- 维护法名规范化表（全称 ↔ 简称/别名），来源必须是**语料内可溯源**的信息
  （如 `law.name` + 官方文本中的「以下简称」条款），**不得由模型生成别名**。
- 解析不确定时返回**候选列表**（`Data.candidates[]`）而非单值，让上层并列展示交人工，
  不自动采信。
- 解析成功时在 `Data` 标明 `resolved_from`（命中的是全称还是别名），供 UI 显示依据。

**验收**：表驱动单测（全称、简称、带书名号、错字、多候选）；多候选时不返回单一结果。

**✅ 完成（2026-11-03）**：schema v9 新增 `law_alias`（加法式建表，见
`docs/data-dictionary.md`）；`validate.NormalizeLawName` / `ResolveLawName` /
`ResolveNamedVersion` 统一解析入口，`ResolveVersion` / `CheckCitation` /
`sdk.ResolveLawName` 共用同一代码路径。别名来源仅两种：`corpus-short_name`
（镜像 `law.short_name`）与 `corpus-text`（官方文本「以下简称」条款，附出处条文），
另有不入库的确定性名称规则 `name-prefix(R1)`；**无任何模型生成别名**。多候选 →
`need_manual` + OL-1010 + `candidates[]`；同名多法在所给日期只有一部有生效版本时按
时间点唯一收敛，并在 warnings 明示。构建与巡检：`openlaw-alias`（默认试采、`-apply`
写入、`-csv` 出巡检报告、`-stats`/`-lookup` 只读）。

真实语料只读探针（2026-11-03，v8 语料 28,952 部法规 / 1,367,161 条文，**未迁移未写入**）：
含「以下简称」条文 14,768 条，其中「《全称》……以下简称」式可抽取候选 1,453 条；
`law.short_name` 现仅 1 条有值，故 `corpus-text` 是主要来源。真实文本以「术语定义式」
简称为主（如「集中式饮用水水源保护区（以下简称保护区）」），此类不构成法规别名、
按设计不匹配。别名表正式构建（需先把数据目录迁到 v9，将触发迁移前自动备份）留待
人工在真实语料上执行：`openlaw-alias -data data -csv /tmp/alias.csv` 试采巡检后再 `-apply`。


## OL-5 程序期限规则查询（P2，v0.3）

**现状**：OpenCourt 的 `DeadlineRule{Name, Days}` 由调用方手填，无出处——程序性规则
（举证期限、上诉期限、送达回证）本质是**法条内容**，属语料层数据。

**要求**：新增期限规则查询能力（表或 `element` 复用均可），每条规则携带
`article_id`（法条出处）、`days`、`warn_days` 建议值、`confirm_status`。
本仓库只提供数据与出处，**不做日期计算与预警**（那是 OpenCourt 的引擎职责）。

**验收**：规则查询返回带 `article_id` 且可 `DetectBreak` 溯源；未确认规则显式标注。

## OL-6 sdk 稳定性承诺（持续）

OpenCourt 通过 `import github.com/futuremeng/OpenLaw/sdk` 进程内调用（开发期
`replace => ../OpenLaw`），这是**编译期耦合**。按 OpenLaw 10.4 版本语义执行：

- 破坏性变更（字段改名/删除、`Result` 结构变化）⇒ 主版本 + 迁移脚本 + 迁移前自动备份；
- 新增能力 ⇒ 次版本；`sdk.Result` / `Status` 五种 / `OL-100x` 错误码视为稳定契约；
- 上层禁止直连 `data/db`，禁止绕过 sdk。

---

## OL-9 清单采集通道内聚（P0，✅ 2026-10-28 完成）

**违例 V5**：本仓库语料管线的清单层曾依赖 OpenCourt 代码（`cmd/govlistcollect` +
`neutral/govlistassist.go` 驱动 BrowserOS）——独立分发时 OpenLaw 无法自行完成
清单采集，与「各自独立分发」前提冲突；且按「谁拥有语料，谁拥有该语料的索引、
检索与语料层校验」，清单作为本仓库语料输入，采集工具本就归属本仓库。

**修法（已落地）**：`browser` 包（最小 MCP Streamable HTTP 客户端 + BrowserOS neo
客户端，端点回环硬校验、默认离线）+ `cmd/openlaw-govlist`（护栏与 OpenCourt 同源，
真机 1000 页验证过的形态）。OpenCourt 侧入口保留为历史通道不动（同一合规画像），
后续是否退役由 OpenCourt 侧自行决定，不在本清单范围。

## OL-10 桌面客户端（P1，规划）

边界前提（OpenCourt `docs/integration-model.md` §1/§6）：三项目**自带管理界面与
客户端**，OpenLaw 界面负责语料导入、人工确认、关系判定、schema 迁移、更新包生成。
现状只有 CLI——5250 条 pending 的人工确认闸口以 CSV 队列流转，是语料管线最大瓶颈。

定案要点：

- **技术栈统一 Wails v2**（对齐 OpenCourt；本仓库纯 Go 无 CGO，进程内直调
  `ingest/confirm/pack` 同一代码路径，桌面端只是 UI 壳，不新增写入逻辑）。
- 「不暴露监听端口」是 **OpenCourt** 的安全模型约束，不约束本仓库：桌面端可选
  内建回环 serve（per-run token + 发现文件，参照 LocalCases 模式）供远程/无头场景，
  默认仍进程内调用，不默认起服务。
- 面板范围（§6 职责）：语料状态（计数/manifest/producer_version/schema/许可）、
  确认闸口 UI（原文留证对照 + 逐条/批量判定 + review_log）、采集/抓取任务面板
  （含 openlaw-govlist / openlaw-govcn 进度与报告）、pack/check 运维视图。
- 浏览器能力复用 OL-9 的 `browser` 包；确认闸口与采集面板都不得绕过 pending 纪律。

**首版落地（2026-10-28）**：`desktop/`（Wails v2.17.0，与 OpenCourt 同版本）。

- 面板一「语料状态」：计数（法规/版本/条文/文档/三态/govcn/govlocal）、按效力等级
  分布、schema_version 与支持范围、manifest 的 producer_version/许可/生成时间。
- 面板二「人工确认」：pending 队列分页 + 过滤；点选看留证正文（file_path 只读）与
  review_log 审计历史；确认/驳回/重置——署名与依据必填，落判复用
  `ingest.Confirmer.Apply` 的 CSV 语义与事务审计，UI 不另开写路径（pending 纪律
  在代码层而非仅文案）。
- 写入路径 = `store.Open`（桌面端是生产者 UI）；消费方仍必须走 `sdk.OpenReadOnly`。
- 构建：`go build -tags desktop,production -o dist/openlaw-desktop ./desktop`；
  桌面壳需 CGO（webview），已内置 `-framework UniformTypeIdentifiers` 链接指令
  （wails v2.17 darwin 生产构建缺该链接）；核心库保持纯 Go。
- 待建：采集/抓取任务面板（govlist/govcn 进度与报告）、pack/check 运维视图、
  可选回环 serve（per-run token）。

**M1 全功能控制面板改造（2026-10-28）**：六面板导航定型（状态/检索/确认 可用，
采集 M2、运维 M3、设置 M3 置灰）。

- 状态面板增强：`desktop/reports.go` 报告分诊——读 incoming/ 既有报告
  （report_*.csv / batch_report.csv / govlist_report_*.json，只读不发明新格式），
  ok/failed/skip 计数 + 失败原因 top5 直方图（awk 分诊套路 Go 化，缺列如实
  malformed）；最近审计流水（review_log）。
- 检索面板：`search.Search` FTS5 原样透出（无重排）+ 法规名/效力等级补全 +
  留证预览复用 + `validate.CheckCitation` 引用核验（五态语义不粉饰）。
- 确认面板增强：风险标记列（provenance inferred_date 等，TTL 5min 缓存）、
  QueueStats 统计条、批量 dry-run 计数（BulkMatch）→ 署名+依据执行（Bulk），
  前端二次确认。
- 前端拆 `api.js`（绑定层）/`app.js`（面板逻辑）；纪律不变：写操作仅
  Judge/BulkApply 且库层强制审计，前端无直连 DB/网络路径。
- 下一期 M2：任务管理器（单槽互斥/取消/进度事件）+ 采集面板（govcn/govlist
  任务化）；M3 运维（check/pack/manifest）。

**M2 采集任务面板（2026-10-28）**：

- 共享 runner 提取（消除第二写路径）：`ingest.RunGovcnBatch`（清单→抓取→入库→
  CSV 报告逐行落盘，ctx 取消保留已写部分）与 `browser.RunGovListAgent`
  （浏览护栏 + list.json/govlist_report 原子落盘，中断也出 partial 报告）；
  openlaw-govcn / openlaw-govlist CLI 改为薄壳调用同一 runner，
  `RunGovListBrowse` 增加每页 progress 回调（可 nil）。
- `desktop/tasks.go` TaskManager：单槽互斥（运行中第二提交拒绝）、context 取消
  （贯穿到限速点）、状态机 running/done/failed/cancelled、历史环形 20 条、
  每次变化 Wails 事件 "task" 推送前端。
- 采集面板：BrowserOS 通道状态（未配置如实给指引，绝不降级抓取）、清单发现
  （incoming/*/list*.json 下拉）、govcn 导入任务（通道/限速≥2s 钳制/上限/
  dry-run/local）、govlist 浏览任务（分类/页数/起始页续接/间隔≥2000ms/真空页）。
- 测试：TaskManager（互斥/进度/取消/失败详情/环形历史）+ 面板校验
  （非法 source/缺清单/端点未配置拒绝/清单发现排除报告文件）。
- 下一期 M3：运维面板（check/pack/manifest/serve 状态）+ 设置面板。

**M3 运维面板 + 设置面板（2026-10-28）**：六面板全部转正。

- 运维面板（`desktop/ops.go`）：全库体检 = `validate.VerifyManifest` +
  `validate.CheckAllArticles`（openlaw-check 同路径，只读；断链明细前 100 条
  超出如实标注）；manifest 六要素 + 签名状态展示（`LoadManifest`，缺失如实
  给 CLI 指引——当前真实语料即无 manifest，面板如实报告）；
  pack build/verify/import（`pack.Build/Verify/Import` 同路径；build/import
  经任务队列单槽互斥；私钥只经路径引用，内容不进 UI/日志；import 失败保留
  旧数据、成功条目全 pending）。
- 设置面板：语料/schema/产出者只读展示、BrowserOS 通道状态、风险缓存重载。
- 测试：体检无 manifest 如实报告、pack 守门（缺目录/缺私钥/私钥不可读拒绝）、
  风险缓存重载。
- OL-10 主体完成（M1 状态/检索/确认 + M2 采集 + M3 运维/设置）；后续为增强
  （如 serve 状态、更多通道 M4）。
- **UI 改版（2026-10-29，产品名「开源法律法规数据库」）**：面向律师与公众的
  渐进披露双模式。公众模式（默认）：查法规（大搜索框 + 卡片流结果）与按目录
  浏览（类别→法规→条款，修订沿革时间线）；专业模式：库总览（核心数字→行动
  条→覆盖表三层）/法规检索（等级与仅已复核过滤、复制引用格式、引用核对）/
  人工复核/数据采集与更新（渠道状态卡、任务区、采集表单、高级设置折叠）。
  信任层贯穿所有结果与预览（效力等级、复核状态、现行有效/已失效、官方链接、
  pending 警示）。Go 读侧新增 `BrowseLaws/BrowseArticles/LawVersions`、
  Preview/检索补全法规要素与时效、`StatusView.last_fetch`；desktop 层用户
  可见文案全面法言法语化。白话摘要、场景导航、引证追踪、术语提示等依赖内容
  层数据，归 OL-11（当前库无此数据，UI 不渲染假内容）。
- **更新包来源信任门禁（2026-10-29）**：`Verify` 用包内 pubkey.hex 验签属自签自验，
  只能证明内容完整、不能证明签署者。新增 `pack/trust.go`：内置受信发布者名单
  （key ID → 公钥 hex）、`RegisterTrustedPubkey`（发版内置/下游装配/测试）、
  `TrustOf`、`VerifyTrusted`。`Import` 默认走 `VerifyTrusted`——完整性通过但来源
  未受信 = 拒绝且零写入；`ImportAllowUntrusted` 与 CLI `-allow-untrusted` 仅供本地
  自验；`openlaw-pack keygen` 生成密钥对并打印待内置公钥（私钥 0600，仓库外）。
  verify 与桌面校验输出来源信任结论。测试：未受信拒绝且零写入、登记后成功、
  本地通道、名单守门（非法 hex/重复 key ID）。
- **AGENTS.md（2026-10-29）**：根目录新增 AI 代理与协作者约束条文（诚实展示、
  共享 runner、写路径从严、复核署名、离线限速、签名信任、验证门禁、法言法语术语）。
- **绑定契约门禁（2026-10-29）**：修复 RecentReports 参数个数漂移导致库总览整段
  空白（Wails 运行期拒绝调用 + 前端单段 try/catch = 一处失败全屏空白）；新增
  `desktop/binding_test.go` 扫描 app.js 全部 `app().Method(...)` 调用核对实参个数
  与 main.App 导出方法一致——前端↔Go 绑定漂移自此在 `go test` 阶段暴露。

- **地点定位 · 第 1+2 段（2026-10-29）**：`geo` 包（内置 34 省级 + 346 地级行政区与
  近似中心点，离线就近判定，精度边界在注释与测试中如实声明）+ `parse.InferRegion`
  （名称前缀保守推导：省级/地级 + 「××经济特区」别名，判不出留空）；桌面端
  `RegionOptions/CurrentRegion/SetRegion/LocateFromCoords/BrowseStats` 与
  `BrowseLaws(+region)`，侧栏地区栏（定位 / 省·市下拉 / 不限）、浏览页「仅本机地区」
  与未标注计数，法规行显示推导地域；地区偏好存 `meta`。真实语料实测：law 可判
  24,033/28,952（83.0%），地方类 24,030/25,009（96.1%），其余如实显示「地域未标注」。
  **下一段（未做，写路径按高风险变更处理）**：地点标引——`law.region_code`
  （schema v4 加法式 + 迁移前自动备份）、`openlaw-region` CLI（默认试采报告 →
  `-apply` 写库留痕规则号）、桌面「地域标引」面板（BulkPreview 干跑计数 → 人工落判
  署名）；自治县、直辖县级、区级等层级另行对齐。全文检索按地域过滤同样未做
  （FTS5 结果不重排序，只能做过滤，需单独对齐口径）。

- **地点定位 · 第 3 段（2026-10-29，macOS 真实定位链路）**：定位被拒的根因逐条由系统
  日志查实共四处——①裸二进制无 bundle 身份（TCC 不认）；②`.app` 未注册进
  LaunchServices（locationd「not a plugin or an app」+「identity unverified」→ 不弹窗）；
  ③绑定调用占住主线程时 `CLLocationManager` 排不到主队列（Go 侧阻塞轮询会饿死弹窗与
  回调）；④Wails v2.17 的 WKWebView 无定位授权回调，系统侧已 `AuthorizedAlways` 而
  `navigator.geolocation` 仍 `PERMISSION_DENIED`。
  已补：`packaging/macos/`（.app + 定位用途声明 + ad-hoc 签名 + `lsregister -f` 注册 +
  自检，`BUNDLE_ID` 可覆盖以免实测包与正式包共用身份）；`desktop/location_darwin.m`
  的申请授权与单次定位均在主队列发起、结果缓存由前端轮询（`RequestLocationPermission`
  / `LocationPermissionStatus` / `StartLocationFix` / `LocationFixStatus`）；坐标改走原生
  CoreLocation，webview 位置接口只作非 macOS 平台后备。语料目录改为
  `-data` > `OPENLAW_DATA` > 随程序位置 > 当前目录（`dataresolve.go`），来源在日志与
  「库总览」显示——防 `.app` 从访达启动时静默打开空语料库。
  实测已过：CWD=`/` 启动 .app → 目录来源「随程序位置」、`lsof` 打开真实库、bundle id 与
  ad-hoc 签名有效；用户点「允许」后系统侧状态到 `AuthorizedAlways`（日志证实）。
  门禁：`bundle_test.go`（plist 键 / 声明文案如实性 / 可执行名一致性 / 签名自检 /
  shell 中文插值 / bundle id 可覆盖）+ 定位状态映射与非阻塞契约测试。
  **实测已过（2026-10-29）**：点「获取我的位置」→ 允许 → 原生 `didUpdateLocations` 回传坐标
  （精度约 76 m）→ 界面「已判定：北京市（按最近行政中心判定，距中心约 17 km，请核对）」；
  `meta` 记 `user_region=110100`、`user_region_source=auto`、时间戳与日志吻合。

- **地域标引写入路径（F3）· 设计检查点（2026-10-29，待批准）**：方案已成文
  [docs/design-region-write.md](design-region-write.md)——schema v4 加法式（`law.region_code`
  等 5 列 + law 级 `region_log` 审计表）、机器建议与人工落判边界、`openlaw-region` 默认试采
  （dry-run）+ `-apply` + `-undo`、桌面复核面板、浏览过滤由标题前缀切到区划码、包格式扩展。
  检查过程中查实一处缺口：`release-process.md` 承诺「数据模型变更先自动备份 db」，但代码中
  无实现（全仓 grep `backup` 仅命中私钥提示）——故实施第 1 步先补自动备份（`VACUUM INTO`，
  失败即中止迁移），这一步独立有价值。待拍板项见该文档 §9。
- **F3 第 1 步 · 已实施（2026-10-29）**：`SchemaVersion` 3→4——`law` 加法式 5 列
  （`region_code`/`region_source`/`region_rule`/`region_reviewer`/`region_reviewed_at`）+
  law 级审计表 `region_log` + 3 索引；新增 `store/backup.go`：结构迁移前 `VACUUM INTO`
  自动快照到 `data/backups/`，**备份失败即中止迁移**（该缺口此前只有文档承诺、无实现）。
  `SchemaMin` 保持 3（只读方不被迫升级）。真实语料 v3→v4 已实跑核对：快照
  `openlaw-v3-20261029T121439Z.db`（2.0 GB，`schema_version=3`、无地域列）与升级后库逐表计数
  完全一致（law 28,952 / document 36,109 / article 1,367,161 / import_log 55,930 /
  validate_log 36,115，FTS 1,367,161）；`region_code` 已标注 0 条——本步只让列就位，不写值。
  备份 + 迁移 1 分钟内完成，备份落盘后结构变更 1 秒内完成（加法式 `ALTER` 只改元数据）。
  测试：`store/backup_test.go` + `TestMigrateV3ToV4`。**下一步**：`parse/regioninfer.go`
  （R1–R5）与 `openlaw-region` 试采报告（默认 dry-run，人工看过报告再谈 `-apply`）。
- **F3 第 2、3 步 · 已实施（2026-10-29，第 3 步止于试采）**：写侧建议层 `parse.SuggestRegion`
  （读侧 `InferRegion` 未改，界面显示不受影响）+ 新函数 `geo.MatchContained`（机关名命中，
  与 `MatchPrefix` 共用一份匹配实现）。口径：名称前缀 R1/R2 = 高置信可写；机关名 R3 = 中置信，
  **只进报告不写库**；名称与机关互不隶属 = 冲突转人工；判不出留空。库层 runner
  `ingest.RegionMarker`（`Scan` 只读 / `Apply` 只写高置信且未标注、`region_reviewer` 一律留空、
  逐笔 `region_log` + `batch_id` / `Undo` 按批次撤销且不回滚人工落判）+ CLI `openlaw-region`。
  真实语料 28,952 条 dry-run：**高置信 24,033**（与既有名称前缀基线 24,033/28,952=83.0% 逐条一致，
  读写同口径）、中置信 90、冲突 0、无法判定 4,829；试采后 `region_code` 仍 0 条、`region_log`
  仍 0 行。如实记录：`law.issuer` 仅 5,214/28,952（18%）有值，R3 能补的量有限；名称省略「市」字
  （如「兰州经济技术开发区条例」）仍判不出，留空不猜。测试：`parse.TestSuggestRegion`、
  `geo.TestMatchContained`、`ingest/region_test.go`。
  **`-apply` 已执行**（人工核对报告后）：写入前先取快照
  `data/backups/openlaw-v4-preapply-20261029T151600Z.db`；首次写入 24,033 条后一致性自检抓出
  误标——「台湾渔船停泊点边防治安管理办法」（公安部，部门规章）按名称前缀被判 710000 台湾省；
  据此加库层护栏 `nationalEffectLevels`（国家级效力不按名称标地域），**整批撤销
  `region-20261029T151705Z`（24,033 条）后重跑为 `region-20261029T155448Z`（24,032 条）**，
  `region_log` 保留 suggest+undo 完整痕迹。最终：已标注 24,032（83.0%）| 中置信 90 | 冲突 0 |
  国家级不按名称标 2,820 | 无法判定 2,010；逐表计数与快照一致，`region_reviewer` 全空（待复核）。
  另记录语料缺陷：`is_local=0` 却有地域 3,612 条，`is_local` 不可靠，只报告不当护栏。
  **界面尚未切换**：浏览过滤仍走标题前缀，切区划码属第 5 步。
  测试另加 `TestRegionNationalEffectGuard`。
  **第 4 步已落地（2026-10-29）· 桌面「地域标引」复核面板**：
- 库层落判（`ingest/regionreview.go`）：`Review`（confirm 确认/改选、reject 驳回、clear 清除，
  复核人与结论依据必填，写 `region_log(action=…, source='manual', actor=复核人)`）、
  `BulkReviewMatch` 干跑 + `BulkReview` 执行（**执行必须带回预览数**，数变了即中止；
  单次上限 500 条）、`ReviewStats`（待复核/已确认/已驳回留空/未标注）、`ReviewLog`、
  `SuggestOne`。`Scan` 的分类抽成 `classify`，全量与单条共用同一口径。
- **补上一条写路径漏洞**：人工驳回后 `region_code` 留空但署名仍在，原 `Apply` 会把机器建议
  重新填回去、把人工结论顶掉。现 `Apply` 的 WHERE 增加 `region_reviewer IS NULL`，
  `Scan` 把这类行分类为 `rejected` 不再当待判定。测试 `TestRegionRejectedNotRewrittenByMachine`。
- 桌面绑定（`desktop/regionreview.go`）：`RegionReviewStats` / `RegionReviewList` /
  `RegionReviewDetail` / `JudgeRegion` / `RegionBulkPreview` / `RegionBulkApply`，
  全部经 `ingest.RegionMarker`（桌面不是第二写路径）；纳入绑定契约门禁（42 方法 / 51 处调用）。
- 前端面板（专业模式「地域标引」）：统计条 + 队列（机器建议优先）+ 预览（当前标注 / 机器判定 /
  判定依据 / 复核记录）+ 确认·改选·驳回·清除 + 按省批量（先干跑后执行）。状态一律用
  「机器建议 · 待复核」「地域未标注」「已人工复核」，未标注显示「缺失/未知」。
  开发中抓到一处会把未标注显示成已标注的错（详情用机器建议码填 `region_code`），已修并有测试。
- 测试：`ingest/regionreview_test.go`、`desktop/regionreview_test.go`；门禁全过
  （gofmt/build/vet/test、`node --check`、生产与 devtools 桌面构建）。
  **第 5 步之一已落地（2026-10-30）· 浏览过滤切区划码**：
- 过滤：已标注行按 `region_code` 前缀（省级取 2 位、天然含下辖地级；地级取 4 位），
  未标注行回退名称前缀；**已标注行不再回退名称**——码优先，人工落判不被名称推翻
  （代价写入测试：标题写「石家庄市…」而码为 130000 的条目，按市过滤不再命中）。
- 真实语料只读逐省核对（34 个省级单位）：旧口径 24,033 = 新口径 24,033，净增 0、净失 0；
  仅按码 24,032。差的 1 条正是护栏故意不写码的「台湾渔船停泊点边防治安管理办法」（部门规章），
  只有名称回退口径查得到它。如实结论：现有码全部由名称前缀写出，切码当下**等价**；
  价值在人工改选之后——过滤随复核走，且不再依赖名称。
- 显示：`LawRow` 增 `region_code`/`region_source`，前端按来源区别显示——已标注显示
  「××（机器建议 · 待复核 / 已人工复核 / 随更新包携带 · 待复核）」，未标注显示
  「地域未标注（名称推定：××）」，码不在内置区划表显示「区划码 …（不在内置区划表）」。
  `BrowseStats` 的未标注数改按库中码统计（与过滤子句同一口径），统计条如实说明两类匹配各覆盖多少。
- 测试：`desktop/region_test.go` 种子扩到 LR1–LR9（已落码但标题无地区名 / 未落码但标题有地区名 /
  人工落判省级 / 码名不一致 / 码不在表内），断言按码命中、回退命中、码优先于名称、
  `unknown` 码显示、未标注数按码统计。
  **第 5 步之二已落地（2026-10-30）· 更新包携带地域**：
- `changes.csv` v3 表头增 `region_code`/`region_source`；v0/v1/v2 旧表头照常读取，
  缺的列一律留空（= 上游未标注，不用默认值伪造）；陌生表头仍拒绝。
- 导入按 §9.4 只写码：`region_source` 一律改写为 `pack`、`region_reviewer` 留空
  → 接收方界面显示「随包携带 · 待复核」；上游来源（auto/manual）只进 `region_log.reason`，
  `batch_id`=`pack:<generated_at>` 便于按包追溯。守卫：已有码或已人工落判的行不被包推翻
  （既不写码也不留审计）。
- 前端同步：队列徽章区分「机器建议 · 待复核」与「随包携带 · 待复核」，预览显示标注来源。
- 测试：`ingest.TestImportRegionCarried`（署名留空、审计内容、无地域导入不动列、
  人工结论不被包顶掉）、`pack.TestImportPackRegion`（往返 + 来源改写 + 审计）、
  `pack.TestReadChangesLegacyHeaders`（v0–v3 四代表头 + 陌生表头拒绝）。
  **第 5 步之三已落地（2026-10-30）· §6 一致性自检报告**：
- 库层 `ingest.RegionMarker.Audit()`（`ingest/regionaudit.go`）只读扫描全库矛盾项，逐项计数 +
  逐条列出；CLI `openlaw-region -check [-check-report <csv>] [-json]` 出报告，绝不写库、
  绝不自动改数——矛盾项交人工在桌面「地域标引」面板落判。
- 真实语料实测（只读；跑完 `region_log` 仍 72,098 条、库文件未变）：28,952 部中地方类未标地域
  **979**（地方性法规 877 + 地方政府规章 102）、国家级效力却标地域 **0**（R0 护栏有效）、
  效力等级未标注却标地域 **2**（两条「台湾省出席全国人大代表协商选举方案」）、`is_local=1`
  未标地域 877、效力等级属地方级但 `is_local` 未标记 3,711、已标地域但无地方效力依据 2；
  共 4,590 条逐条出 CSV。
- 口径按实测修正（如实记录）：设计稿原写的「`is_local=0` 却有地域」命中 3,611 条，其中 3,609 条
  是地方政府规章——它们本就是地方级，只是 `is_local` 从未置位；照原口径报等于把 `is_local`
  自己的毛病算成地域的毛病，故拆成「效力等级属地方级但 is_local 未标记」与「已标地域但无地方
  效力依据」两条。`is_local` 只作线索，绝不据此改数。
- 测试：`ingest/regionaudit_test.go`（逐项计数、地方政府规章不得虚报为「无地方效力依据」、
  自检前后数据指纹一致 = 只读）。
  **第 5 步三块全部完成。**
  **复核动作已对齐 CLI（2026-10-30）**：`openlaw-region` 增 `-stats`（复核面统计，与面板同口径）、
  `-review <条目编号[,编号…]> -verdict confirm|reject|clear [-code] -reviewer -reason`（逐条落判）、
  `-bulk [-province <码前缀>]`（缺省只计数，执行必须 `-apply -expected <计数>`，计数变了即中止）——
  全部走 `ingest.RegionMarker` 同一入口，桌面与 CLI 都不是第二条写路径；批量只挑「机器建议 · 待复核」，
  人工已落判的行绝不批量推翻。读侧口径同时修正：`region_reviewer` 空串与 NULL 同义，没有署名的行
  不得算「已人工复核」（`ingest.SQLReviewerSet`/`SQLReviewerBlank` 统一统计、队列与批量范围）。
  真实语料实测空署名 0 条，属防御性口径统一，现有计数不变。
  真实语料只读实测：待复核 24,032 / 已人工确认 0 / 已复核留空 0 / 未标注且未复核 4,920；
  按 `13` 前缀计数 870 条待流转（未写入，跑完 `region_log` 仍 72,098 条）。测试：
  `cmd/openlaw-region/review_test.go`、`ingest.TestRegionReviewBlankReviewerIsNotReviewed`、
  `desktop.TestRegionReviewBlankReviewerNotReviewed`。
  **下一步**：面板在打包 `.app` 里的手工冒烟；多法域（美国数据）设计文档。
- **界面语言与渐进披露（2026-10-30，规范成文 + 三页重做）**：新增 `docs/design-ui-language.md`——
  三条硬规则（目标语言、渐进披露、诚实展示）、主视图禁止清单（LIKE 通配符、命令行参数与环境变量名、
  URL/端口、ISO UTC 时间戳、schema 版本号与数据目录路径）、术语替换表与三个页面的信息层级；
  AGENTS.md 引用该规范（违反属设计缺陷）。据此重做三页：
  ① 库总览：行动条改「查看待复核条目」「获取最新法规」，语料目录/启动参数/schema 版本收进
  「技术信息」折叠，获取记录显示本机时间并把 `成功 0` 如实写成「本轮没有新增内容」；
  ② 人工复核：三步层级（找到条目 → 看原文与复核记录 → 署名落判），批量条件改真实来源名下拉
  （新增读侧 `main.App.ConfirmSources()`；`ingest.BulkFilter` 新增 `Source` 精确匹配，
  桌面端不再走 LIKE），未先干跑不得执行、干跑 0 条不得执行；
  ③ 获取最新法规（原「数据采集与更新」）：导航与标题改目标语言，常用参数在前，
  限速/翻页/续接参数进折叠并写明护栏下限（≥2 秒、≥2000 毫秒不得调低），
  BrowserOS 指引拆成白话 `browser.Guidance` 与技术写法 `browser.GuidanceTech`
  （后者只在「技术细节」折叠显示，`BrowserStatus` 新增 `technical` 字段）。
  测试：`browser.TestGuidancePlainLanguage`（指引不得含端点地址/参数名/环境变量名）、
  `ingest.TestConfirmBulkSourceExact`（来源名精确匹配、通配符按字面命中 0）、
  `desktop.TestBrowserStatusAndGovcnLists` 增断言 `technical` 非空。
  ④ 收尾：地域标引页措辞同步（「批量落判」→「批量处理」等）；产品自称与内部说法清理——
  窗口标题与打包显示名统一为「开源法律法规数据库」（开发期旧称退场，新增 `desktop/title_test.go`
  门禁断言两者一致且用户可见文件无旧称），`store`/`sdk`/CLI 提示里的「语料」改
  「法规库数据 / 数据包」，`docs/design-ui-language.md` 新增「产品自称」条。
- **界面重构（2026-10-30，按 `docs/design-ui-language.md` 重做视觉与结构）**：样式层重写为
  设计系统（语义令牌 + 深浅两套主题 + 手动外观切换）；每个面板加页头（处境一句话 + 主行动）；
  侧栏导航挂实时计数（待复核 `#cnt-confirm`、机器建议 `#cnt-region`、运行任务 `#dot-collect`）；
  库总览法规构成改堆叠占比条（精确数字进折叠）；地域标引页按「先选条目 → 再署名结论」重排，
  批量处理进折叠。新增 `desktop/ui_contract_test.go` 四条门禁（类名有样式、面板有页头、
  技术字样只在 `<details>` 内、深色令牌存在）与无浏览器接线冒烟
  `desktop/frontend/wiring_smoke.mjs`（`TestFrontendWiringSmoke` 调用）；`id` 与绑定调用未变（117 个 id 仍全部核对）。
  `docs/design-ui-language.md` 新增「界面结构基线」节。**下一步**：打包 `.app` 内逐页手工冒烟
  （深浅主题、占比条、侧栏计数），以及多法域（美国数据）设计文档。
- **筛选归位（2026-10-30，地区从侧栏挪回筛选层）**：侧栏地区控件被指出「莫名其妙」——
  地区是定位法规的筛选维度，且只服务公众便利，专业用户需要的是多维度指标。据此：
  ① 侧栏不再放筛选控件，只留一行状态；② 「按目录浏览」→「按条件筛选」，两模式共用；
  ③ Go 层新增 `LawFilter` + `BrowseLawList`/`BrowseFacets`（分面计数走 SQL，口径「其余维度
  已生效、本维度不限」，列表与计数共用 `browseWhere`），旧签名委托新方法；④ 前端筛选栏
  芯片挂计数、0 计数禁点、当前筛选回显白话、关键词即时联动；地区作为其中一个维度
  （芯片选省、下拉到地级、「按我的位置」直接套用）；⑤ 检索页对命中就地收窄
  （等级/复核状态，计数按命中统计并声明不重排序）；首页类别卡成为带筛选的入口。
  新增测试 `TestBrowseFacetsLinkage`/`TestBrowseFacetsRegionAndSource`，门禁新增
  `TestBrowseFilterRailIsPrimary`，接线冒烟加 5 项联动断言并修掉「绑定桩丢弃实参」这一
  使联动从未真正被验证的桩缺陷。**下一步**：打包 `.app` 内对筛选栏逐维度手工冒烟
  （窄窗口下三栏布局是否需改为筛选栏可折叠），以及多法域（美国数据）设计文档。
- **桌面端范式对齐（2026-10-30，对照 Oleafly 的桌面端结构）**：筛选归位后界面仍被指出
  「不够到位」。对照 `/Users/futuremeng/github/Oleafly`（shadcn/oklch 中性令牌、1.75rem
  图标工具条 + 发丝分隔、大写微标题分区、可折叠 section、面板头、空态组件）拆出六处差距并补齐：
  ① **顶栏** `#topbar`（面包屑 + 当前筛选摘要 + 法规库总数/待复核/进行中的获取任务/当前地区
  状态徽标 + 外观与密度图标工具）——状态从侧栏上移，任何面板都可见；侧栏改浅色 + 发丝分隔 +
  分组微标题 + 计数徽标 + 选中强调条，移除 `#side-region` 与「界面外观」按钮；
  ② **图标系统**（`app.js` 的 `ICON_PATHS` + `applyIcons()`，HTML 只写 `data-icon`）；
  ③ **面板头** `.pane`/`.panehd`（浏览与检索的列表列、原文列各有其主，如实报「显示 300 /
  共 28,952 部」——取列上限此前不可见）；④ **可折叠分面组**（组头 chevron + 微标题 +
  `已选 X`／`N 项` adornment，`ol-fgrp` 持久化；年代/来源默认收起 + 「显示全部 N 项」）；
  ⑤ **条目行降噪**（缺失合并成一个「未标注 N 项」标记，`title` 给补救去处；待复核左侧强调条）；
  ⑥ **阅读控制与窄窗口**（字号六档、行宽、紧凑密度均持久化且不改数据口径；1180px/860px
  两栏→单列，筛选栏不回流侧栏）。顺带修一处缺陷：字号档位回退用 `Math.max(0, indexOf())`
  把「未记录」压成最小档。新增门禁 `TestTopbarCarriesContextAndStatus`、
  `TestNavAndPanesUseIconChrome`、`TestFacetGroupsAreCollapsible`、`TestRowMetaMergesMissing`；
  接线冒烟报告扩到 36 项（31 项断言 + 5 项观察值），并改为任一断言为 false 即以 `SMOKE_FAIL`
  退出（此前只打印不判负）。
  核对真实语料时发现并修掉一处显示缺陷：`ORDER BY effect_level` 把 NULL 排最前，默认首页
  300 条全是未标注条目（28,952 部中 1,123 部未标注等级、23,738 部未标注发布机关）；改为
  `browseOrder` 把未标注排到最后并在脚注声明，新增 `TestBrowseLawListOrdersUnlabeledLast`。
  **下一步**：打包 `.app` 内逐面板手工冒烟（顶栏状态随获取任务变化、分面折叠记忆、阅读控制
  记忆、浅色/深色两套下的图标与发丝分隔），以及多法域（美国数据）设计文档。
- **三栏重构 · 智能审核（2026-10-30，双智能体自审 → 人工只纠正例外）**：界面改为三栏——
  左列 `#side`（导航 + 筛选栏，仅「按条件筛选」展开）、中列 `main`（顶栏 + 面板列表）、
  右列 `#detail`（共享详情：原文 / 条文核对 / 例外详情，阅读控制移挂详情头，
  「一键纠正」工具条 `#fix-bar` 只在例外详情下出现；窄窗口先收窄再改浮层）。
  「人工复核」面板由「智能审核」`#panel-review` 取代（设计成文 `docs/design-agent-review.md`）：
  双智能体（分类 + 核对）自审，两项置信度都达门槛（`agent.DefaultMinConfidence`=0.85）才
  自动确认（`document.confirm_source=agent`，schema v5），拿不准、调用失败、留痕不合格式
  一律 escalate 进例外队列；人工唯一动作是右列一键确认/驳回（`CorrectDoc`，署名固定
  「本机用户（人工纠正）」、结论依据必填）；每次审核都写 `agent_review` 留痕（原始 JSON）。
  诚实展示：统计与徽章三口径分列——智能体确认（`.badge.agent`）/ 人工确认（`.badge.human`）/
  历史确认（来源未记录，中性徽章，不得冒充）；「需要您纠正」与「尚未审核」分开计数。
  技术操作退出常规界面：复核人/批量落判控件、数据包路径输入（改 `PickUpdatePack` 系统
  文件夹选择器）、构建签名包、重载缓存按钮移除（构建与批量留 CLI）；限速/起始页/连续
  空白页护栏参数由程序固定。门禁同步：`ui_contract_test.go` 的 `TestBrowseFilterRailIsPrimary`
  改为 `TestFilterRailLivesInLeftColumn` 并新增 `TestThreeColumnAgentReviewUI`（旧控件回流
  即失败）；`wiring_smoke.mjs` 改跑智能审核路径（`AgentStatus`/`AgentStats`/`ExceptionList`
  桩，断言统计分开计数、例外队列给出没把握原因、通道回显）。**下一步**：打包 `.app` 内
  手工冒烟智能审核全链路（配置通道 → 开始审核 → 例外纠正 → 徽章与统计联动）。
- **工作区拆分 · 独立维护入口与空库初始化（2026-10-31）**：撤除「公众/专业模式」切换——
  概念冗余且把维护项混进浏览动线。主导航只留查法规（home/browse/search）；左列底部独立
  入口 `#nav-maintain` → 维护工作区：`#nav-group-maintain` 子导航（overview/review/region/
  collect/pack，默认 hidden）+ `#nav-exit-maintain` 出口；工作区状态 `ol-ws` 持久化，
  维护区面包屑根改报「维护法规库」。新增 `#panel-setup` 初始化面板：启动判定 `Status` 可读
  且 laws=0 → 落初始化（读不到不算空库，未知 ≠ 0）；如实报「0 部法规」；路线 A 跳
  `#panel-pack`、路线 B 跳 collect（只指路不重复写路径控件）；`AgentStatus` 通道指引
  （未配置不阻塞）；空库时 `#su-go-home` 禁用。首页 `#h-empty` 空库提示 +「去初始化法规库」。
  离线更新包控件（`btn-pack-pick/verify/import`）从 collect 高级设置折叠升级为独立
  `#panel-pack`（唯一落点；`packWatch` 跟踪导入任务到终态如实回显并刷新计数）。门禁同步：
  `TestThreeColumnAgentReviewUI` 新增工作区 / setup / pack 唯一落点断言与模式控件禁用；
  `wiring_smoke.mjs` 桩元素补 id（面板显隐断言此前在桩内恒失效——桩缺陷而非前端缺陷）、
  新增空库开关与 6 条工作区/初始化断言。**同日修复**：`.nav`/`.nav-group` 自带
  `display:flex` 盖过 UA 的 `[hidden]{display:none}`，收起的维护子导航原样显示在常规
  界面——样式层补全局 `[hidden]{display:none!important}`，`ui_contract_test.go` 补该
  规则的回归断言。**完整切换补全**：`applyWorkspace` 改为两套导航互斥——主导航
  （`MAIN_NAV`：`#nav-group-main/#nav-home/#nav-browse/#nav-search`）在维护态整套收起、
  底部入口 `#nav-maintain` 维护态收起（出口只留子导航首位「返回查法规」），左列任何
  时刻只呈现一套导航；冒烟新增「两套导航完整互斥切换」断言。**入口钉底**：
  `#nav-maintain` 排到左列 DOM 末尾并以 `margin-top:auto` 钉在侧栏最下方（不再跟在
  筛选 chips 后），删除无脚本写入的空壳 `#side-foot`；契约测试补 DOM 顺序与
  margin auto 两条断言。
- **基础包/增量包分发 · 第一步（pack 模型 v2，2026-10-31）**：对齐「安装后空库 →
  选远程数据包（按地域的基础包 + 按日期的增量包）→ 确认加载」的目标模式（分发渠道定为
  GitHub Releases，远程下载通道为后续步骤）。本步落库层与包层：manifest 增可选
  `pack_id/kind/regions/since/until/doc_count`（随签名保护，旧包照常读取）；
  `BuildWithOptions` 按 `law.region_code`（CN=国家级/前缀匹配）与 `document.publish_date`
  窗口切分，`copyTreeFiltered` 只复制清单引用文件；schema v6 新表 `pack_log`
  （包级安装台账：applied=已装完的唯一依据，partial=中断可续跑）；`ImportPack` 幂等
  （台账整包跳过 + 逐条哈希比对跳过 + `ErrDocConflict` 冲突中止转人工），旧包台账主键
  回退 `pack:`+generated_at+内容指纹（修掉同秒两包互相误判的隐患——由冲突测试暴露）。
  CLI `openlaw-pack build` 增 `-pack-id/-kind/-regions/-since/-until`，`import` 输出
  pack_id/kind/total/imported/skipped；桌面 `StartPackImportTask` 如实汇报导入/跳过。
  测试：`pack/split_test.go`（地域切分/日期窗口/台账幂等/旧包回退/冲突中止）+
  `store/migrate_test.go` v5→v6 真实链路。
- **基础包/增量包分发 · 第二、三步（归档目录 + 远程安装，2026-10-31）**：
  `pack/archive.go`（zip 归档/解包：zip-slip 拒绝、拒覆盖半成品）；`pack/catalog.go`
  （index.json+index.sig：与包同一 Ed25519 模型、公钥在签名体内须命中受信名单、
  条目身份取自包内已签名 manifest、旧整包拒入目录）；`pack/fetch.go`（GitHub latest
  API → 目录 → 归档 sha256 复核 → 暂存复用 → `InstallPacks` 基础包先行串行安装，
  中断如实保留、台账续跑）；`pack/official.go`（官方发布者名单内置钩子：空名单 =
  未发版如实拒收）。桌面 `PackCatalogRefresh`/`StartRemoteInstallTask` 绑定 +
  初始化面板改造（目录勾选安装优先，离线导入与逐条获取折叠兜底）；
  `KIND_TEXT` 补「安装数据包」。测试：`pack/catalog_test.go`（归档往返/zip-slip/
  目录门禁/篡改验签失败）、`pack/fetch_test.go`（httptest 端到端：目录拉取、乱序选包
  按基础/增量排序安装、重跑全跳过、哈希不符拒收不留半成品、未受信目录拒收）；
  冒烟补目录渲染两条断言；契约测试补新元素与绑定断言。README/release-process 同步
  发版流水线（GitHub Release 资产 + 公钥内置）。
- **多法域 · 第一~四步（v7 模型 + 界面如实展示 + 美国源核实 + 通道骨架，2026-10-31）**：
  用户报告「法规库维护界面缺欧盟/美国法规库信息，层级缺失」——根因是 v6 及以前法域全靠
  `effect_level` 隐式区分、美国无处表达，且界面从不交代「此处为空」。拍板做完整多法域，
  拆四阶段全部落地：① schema **v7**——law `+jurisdiction`（CN/EU/US，空=未标注，刻意不加
  CHECK 同 v4 地域列策略）+ `effect_level` 扩展美国五级（美国宪法/联邦法律/联邦规章/
  行政命令/联邦条约，改 CHECK 走十二步重建，迁移前自动备份）；存量回填欧盟→EU、其余→CN
  （口径如实注释）；SchemaMin 保持 3。② 写路径：`ingest.DeriveJurisdiction` 按效力等级
  推导（判不出留空不瞎猜，upsert 判不出不清空既有法域）；cellar 显式落 EU；美国联邦各级
  纳入 `nationalEffectLevels` 护栏。③ 界面：库总览「法规库分法域」三行恒常给出、0 如实
  「尚未收录」+ 补救指引；按条件筛选新增「法域」分面（`jurisExpr` 未标注单独成桶）。
  ④ 美国通道：`docs/sources-us.md` 实网核实（govinfo 批量目录 robots 开放并公布 bulkdata
  sitemap；eCFR CAPTCHA 墙 + robots 禁全文端点 → 规章全文改走 govinfo ECFR 批量包；
  uscode.house.gov 批量页 403 未证实不开采；USCODE 无批量包、联邦法律走 Statute
  Compilations beta）+ `docs/design-multi-jurisdiction.md` + 骨架 `ingest.USGovinfo`
  （bulkdata sitemapindex 拉取：robots fail-closed、限速下限 2s、原始留证 + SHA-256、
  import_log 留痕、空清单如实失败）+ `openlaw-us` CLI（只做清单拉取与留证，全文入库
  未开通并如实拒绝）。测试：`store/migrate_test.go` v6→v7 真实链路（回填口径/旧列旧值/
  CHECK 扩展/非法值仍拒/幂等）、`desktop/browse_test.go` 法域分面联动、
  `ingest/usgovinfo_test.go`（httptest 端到端 + robots 拒绝留痕 + 空清单失败 + 限速下限
  不可绕过）、冒烟四条断言 + 契约三条元素两条约定。
  **下一步**：美国全文解析入库（USLM/USC 结构化 → law/law_version/article，写路径高风险
  按阶段带真实链路测试）；`BuildOptions` 加 `Jurisdictions` 支持按法域切分基础包；
  欧盟通道界面接线（现为命令行）。
- **多法域 · 第五步（库总览法域联动重排，2026-10-31）**：用户反馈「法域虽然出来了，
  但跟下面的内容没有形成关联」。根因：分法域三行与法规构成各自独立——构成条不分法域
  混排，欧盟条目（无留证原文）在构成中完全不可见。重排为同一口径联动：
  ① `Status.by_level` 行带 `juris`（GROUP BY 法域+效力等级）、`JurisCount` 带
  `pending`（该法域待复核条文数，与总待复核同口径）；② 法规构成按法域分组渲染
  （中国/欧盟/美国恒常三组：空组如实「尚未收录」；有部数无条文如实「尚无留证原文
  入库」——不得凭空出条，也不得留白）；③ 分法域行升格下钻入口（点击带
  `browseFilter.juris` 进浏览页，未标注桶映射浏览页 `none`），行内展示该法域待复核数；
  ④ 精确数字表增加法域列。首页类别卡片改聚合求和（同等级跨法域多行不误取首行）。
  冒烟 mock 升级为 v7 形态（欧盟 1 部无留证原文的真实处境）+ 四条联动断言；
  契约测试补 `<th>法域</th>`、`bar-group`、`data-juris` 下钻约定；
  design-ui-language.md 库总览层级同步。
- **多法域 · 第六步（分法域与构成合并单区块，2026-10-31）**：第五步复盘仍见重复
  ——法域行与构成组各说一遍法域、欧盟/美国块间大段空白。合并「法规库分法域与构成」：
  一个法域一个块（jgroup），块头 = 法域名 + 部数 + 该法域待复核 + 下钻入口，
  块体 = 该法域构成条（全局归一）；`JurisCount` 补 documents——0 条文法域不得说
  「均已复核」（空话），如实「尚无留证条文」；`.bar i { min-width:3px }` 让极小等级
  （宪法 7 条）不再渲染成不可见。冒烟断言改 jgroup/诚实文案，契约改 jgroup 约定。
- **契约补齐 · OL-1 + OL-2（P0，2026-11-02）**：阶段一两项 P0 契约全部落地。
  ① **OL-1 显式 `effect_status`**：`sdk.EffectStatus`（`sdk/effectstatus.go`）只依据
  law_version 链 + relation 判定五值（EFFECTIVE/AMENDED/REPEALED/REPEALED_PENDING/
  UNKNOWN），仅 `confirmed` 关系参与裁决（10 章：机器不自动判定废止——pending 关系
  一律 REPEALED_PENDING，绝不 REPEALED；到期无关系佐证/尚未生效一律 UNKNOWN，不猜）；
  `Search` 每条命中、`GetArticle`、`ResolveVersion` 的 Data 携带 `effect_status`，
  effective_date/expire_date 原字段保留（向后兼容）；`validate.ResolveVersionRow` 带出
  LawID。OpenCourt 侧违例 V1（上层自行按 expire_date 推导）自此有了正确出口。
  ② **OL-2 构成要件导入**：schema **v8**——element 加法式 +confirm_status（默认
  pending，不加 CHECK；迁移前自动备份，存量要件如实 pending——旧库从未记录确认状态，
  不得默认视为已确认）；库层 `element.Import/Confirm`（`element/import.go`）+
  CLI `openlaw-element import|confirm|stats`（默认 dry-run、`-apply` 写库；CSV 陌生
  表头拒绝、article_id 关联不到条文的行如实拒绝并报告；幂等 upsert——人工已落判的
  confirm_status 不被重导入顶掉；落判必须署名 + 依据，流转与 review_log 原子写入，
  doc_id=要件所依条文文档、reason 带 element/case 前缀）；`AnalyzeElements` 对未确认
  要件给出「待人工确认」warning，covered/missing 携带 confirm_status。民间借贷样板
  端到端打通（导入 → AnalyzeElements 非空 covered/missing → 落判后提示消失）。
  只读消费方读 v7 语料时 `LoadElements` 按「未确认」如实处理（SchemaMin 保持 3，
  不被迫升级）。测试：`store/migrate_test.go` v7→v8 真实链路、`element/import_test.go`
  （干跑不写库/拒绝不可溯源/幂等保人工结论/落判审计与护栏/CSV 表头门禁）、
  `sdk/effectstatus_test.go`（五值表驱动 + 三出口接线 + pending 绝不 REPEALED）、
  `sdk/element_test.go`（样板端到端）、验收测试 FR-05 补未确认提示断言。
  docs/api.md §3 字段表与 effect_status 判定表、§6 CLI 清单同步。**下一步**：
  阶段二（美国全文解析入库、欧盟通道桌面接线、`BuildOptions.Jurisdictions`）。




---
- **多法域 · 第七步（阶段二：美国全文入库 + 欧盟桌面接线 + 法域切分包，2026-11-02）**：
  ① 美国全文解析入库开通：`parse.ParseUSLM`（USLM XML 通用节点树，编号 div
  SECTION/PART/CHAPTER/SUBPART 为条文边界，结构即证据零猜测；零条文如实失败；
  纯标题节点只留 num+head 不造正文）+ 共享 runner `ingest.RunUSLMImport`
  （law.jurisdiction=US 由效力等级经 DeriveJurisdiction 真实推导、
  confirm_status=pending 人工闸口、lang=eng、原始 XML 归档 xml/ 层记 SHA-256、
  生效日期必填来自批量包元数据不得猜、parser_version=openlaw-parse/0.1.0+uslm-us）+
  `openlaw-us -ingest` 全文模式（默认清单模式不变；批量包本体下载仍不代做——
  体积与配额纪律）。测试：`parse/uslm_test.go`（嵌套结构/纯标题节点/零条文拒绝）、
  `ingest/usimport_test.go`（真实链路：dry-run 不写库、缺生效日期拒绝、法域推导、
  pending 闸口、xml 归档、同 doc_id 重导拒绝）。② 欧盟全文通道桌面接线：逻辑收敛到
  共享 runner `ingest.RunEUText`（CLI openlaw-eu-text 改走同一路径；dry-run 绝不多发
  元数据请求的配额纪律保留），桌面 `StartEUTextTask` 经单槽 TaskManager 提交
  （kind=eu-text、限速钳 ≥2s、context 取消贯穿），「获取最新法规」新增
  「获取欧盟官方全文」卡片（编号/语言/先试取；护栏参数程序固定不进界面）；
  法域空态文案改如实指向新入口。`desktop/binding_test.go` 契约门禁保持绿。
  ③ 基础包按法域切分：`BuildOptions.Jurisdictions`（CN/EU/US/none；名单外拒绝
  ErrBadJurisdiction；与 Regions 交集）+ manifest `jurisdictions` 字段（随签名保护）+
  `openlaw-pack build -jurisdictions`。测试 `pack/split_test.go`（EU/US/CN 桶、并集、
  none 空桶如实失败、manifest 身份；US 桶经 importer 真实推导链路）。
  docs/design-multi-jurisdiction.md §5/§6、docs/sources-us.md §5、README 同步。
  **下一步**：阶段三（欧盟限速任务卡 RL-3/RL-5）、阶段四（发版 v0.1.0 信任链路）。

- **欧盟限流任务卡 · RL-3/RL-5/RL-4 骨架（阶段三，2026-11-02）**：
  ① RL-3 抓取内建退避：`getCellar` 包装层（`ingest/backoff.go`）对 429 指数退避
  60s→120s→240s 封顶 3 次、单次等待封顶 10 分钟（绝不无上限等待）、
  `Retry-After` 出现即遵从（`HTTPStatusErr.RetryAfter` 解析 delta-seconds/HTTP-date）、
  退避等待点响应 ctx 取消；每次尝试照常一条 import_log（退避不重复计数）；
  探测改走 `getCellarOnce` 不退避——探测的意义是立刻如实报告窗口状态。
  测试 `ingest/backoff_test.go`（429,429,200 恢复且日志计数正确 / 429×4 封顶失败 /
  Retry-After 遵从 / 退避中取消即时返回 / 策略表 60→120→240+取大+封顶）。
  ② RL-5 限流可观测：`ingest.EUQuotaStats` + `openlaw-stats eu`（只读，绝不联网；
  按日 europa.eu 通道请求数/成功/失败/429 率/字节 + CELEX 归因；对现有 import_log
  出正确报表——2026-10-25 爆发段如实呈现；`ingest/stats_test.go` 合成日志）。
  ③ RL-4 批量骨架：`ingest.RunEUBatch` + `openlaw-eu-text -batch <队列.json>
  [-circuit N] [-report 路径]`——队列 JSON 数组驱动、每部即时原子回写（tmp+rename）、
  重跑只处理 pending、done 零请求、failed 保留待人工不静默重跑、连续 ≥circuit 部
  退避后仍 429 整批熔断中止（剩余如实 pending，退出码 3）、CSV 批次报告、
  语言纪律默认 eng。测试 `ingest/eubatch_test.go`（熔断演练 + 中断-恢复演练 +
  入库 pending 闸口 + done 零请求断言）。**仍待实网**：小样本测速与分批窗口
  （M2 执行期）；RL-1 GDPR pilot 待配额窗口（`-probe` 判窗后执行，代码已就绪）。
  docs/tasks-eu-rate-limit.md 任务卡与编排建议同步。**下一步**：阶段四
  （发版 v0.1.0：签名信任链路 + 分法域基础包发布）。

- **发版 v0.1.0 · 信任链路 + 首发基础包（阶段四，2026-11-03）**：
  ① 官方密钥 ol-2026a 生成（私钥落 `~/OpenLaw-keys/`——仓库与数据目录之外，
  只经路径引用；公钥内置 `pack/official.go` 受信名单，门禁测试
  `pack/official_test.go`：名单非空、命中、名单外拒收）。② 首发基础包
  `base-cn-20261102`（kind=base、jurisdictions=[CN]、36,109 条、108,328 文件、
  zip 约 1.1GB）：build→verify（签名+来源可信）→archive→index/index-verify
  全链绿。EU 桶（GDPR law 无全文文档，RL-1 pilot 待配额窗口）与 US 桶（批量包
  全文未导入）**空桶如实失败不产包**——发版不假装三法域齐备。③ 端到端信任
  安装演练：空库 `openlaw-pack import` → 36,109 条全部 pending（人工闸口）、
  pack_log=applied、FTS 与源库一致、file_path 落 docx/html 双层。演练暴露并
  修复真实缺陷：pack build 原始层清单与导入候选曾漏 html 层（govlist 通道
  产物），含 html 的包导入 partial 中止——`fix(pack)` 补齐并加闭环回归测试。
  ④ 已知边界（如实标注，未擅自扩写路径）：pack 安装后的数据目录不含 manifest
  巡检层；对包巡检用 `openlaw-pack verify`，数据目录 manifest 属生产者流程。
  发布资产在 `dist/packs-20261102/`（zip + index/ + index.sig），GitHub Releases
  上传与 push 由维护人执行（16.2：发布说明含四数——见 CHANGELOG v0.1.0 节）。
  **下一步**：RL-1 pilot 出 EU 包、US 批量包导入出 US 包、P1 契约清理
  （ListElements/法名别名）。


## 阶段进展 · 产品评审落地（2026-11-04）

产品评审给出的 P0/P1/P2 项已按「同一代码路径」原则实施，桌面端仍是 CLI 的壳：

- **P0-2 粘贴即核验**：`validate.VerifyCitationText`（要素识别）→ 复用 `CheckCitation`
  六环节判定；桌面端新增主工作区面板「核验引用」。判定不在界面重做，六态逐态给下一步。
- **P0-1 复核兑现**：`ingest.PriorityLaws`（常用法规参考清单，声明非官方认定）+
  `ingest.ReviewCoverage`（全称→简称→别名三级命中）；「库总览」给出已收录/已复核
  进度并点名缺失。消费方（OpenCourt）若要在 UI 里显示同一口径，应调
  `ingest.ReviewCoverage`，不得自行按名称匹配。
- **P0-3 精简核心包**：`openlaw-pack build -core`（`pack.BuildOptions.Names` 名单过滤，
  与地域/法域取交集，空桶如实失败）。首装分发可只发核心包，全量包作可选。
- **P1-1 发行版分档**：`openlaw-desktop -edition reader|full`。只裁剪桌面入口，
  **不改变 SDK 与 CLI 的能力**——消费方仍必须走 `sdk.OpenReadOnly`（OL-7），
  不得把桌面档位当权限边界。
- **P1-4 检索诚实出路**：`search.SearchGuided`（零命中给原因与可照做的下一步；
  别名指向只取库内事实）。检索仍不重排序、不做语义扩展（见「明确不在本清单内」）。
- **度量体系**：schema **v10** 新增 `usage_event`（本机台账，只记种类与结论）；
  `metrics.ReportFor` 聚合首启漏斗、零命中检索率、人工吞吐、例外积压、断链率。
  只读消费方不写台账；跨机聚合不存在（默认离线纪律不变）。
- **P1-6 迁移留痕**：`meta.migration_report` 由 `store.Open` 在真实迁移时写入，
  `store.LoadMigrationReport` 读出并在库总览展示；schema 版本比较改按数值。

**对消费方的影响**：SDK 接口无变化；v10 是加法式新表，只读入口读 v9 语料不受影响
（`UsageAvailable` 为 false 时界面必须显示「本机尚未记录」而不是 0）。

## 阶段进展 · 僵尸引用审计 P1/P2（2026-11-25）

把 global-law 式「用数据发现可验证问题」的思路落到中文法规语料（设计唯一依据
见 docs/design-stale-ref-audit.md）：

- 新增库层 runner `validate.RunRefCheck`（validate/refcheck.go）与薄壳 CLI
  `cmd/openlaw-refcheck`：在判定日 T 扫现行有效条文中的《X》第N条式跨法引用，
  按目标在 T 的时效分桶（已废止/已改号/缺号/歧义/未入库/状态未知/尚未生效），
  产出 findings.jsonl 证书（带条目编号与 SHA-256，可回官方留证文件反查）；
  `-diff` 报相对上一版增量，新增即红灯。
- T 绝不取本机时间：-T > meta corpus_release_date > 语料内最晚版本生效日，
  依据随报告输出；law_status 视图不可参数化，时效一律 Go 侧按 T 判。
- 默认只读试采不写库；缺陷候选全部 pending，真实缺陷由人工落判；
  unresolved/ambiguous/断链不进缺陷计数。

P2（落库 + 桌面分诊，design §6.4）：

- schema v12 新增 `ref_flag`（候选行 + 落判槽）与 `ref_flag_log`（审计流水）；
  加法式新表、免迁移；flag_id 有意不带外键——撤销批次不得连带删审计历史。
- 新增 `validate/refstore.go`：`RefApply` upsert 重跑不推翻人工结论、带批次号可
  撤销（只删机器写入行）；`RefJudge`/`RefReviewBulk` 库层强制署名+依据，批量先
  干跑计数、执行时数不符即中止；`RefLog` 审计文案白话如实。
- CLI `openlaw-refcheck` 增 `-apply`（落库并给可撤销批次号）与 `-undo <批次号>`
  （不带 -apply 仅干跑计数）；仅此两模式打开可写连接，其余维持只读试采语义。
- 桌面「引用审计」面板（维护工作区）：扫描只读不写库，候选逐条人工落判
  （确认缺陷/预期内/误报/清除），复核人自动记本机用户+依据必填；批量按问题
  类型先干跑解锁、条件一改即作废；侧栏待分诊计数；reader 版不给入口。
- 门禁：条目模板按钮 7→8 处；`desktop/refaudit_test.go` + `validate/refstore_test.go`
  锁住重跑不推翻人工结论、撤销不删已落判行、旧预览数不得再授权。

P3（发布闸口，design §7/§10）：

- 库层 `validate.RefGate`：只数 `-diff` 新增里的缺陷候选（Defect=true）；
  unresolved/ambiguous 新增与断链降级如实列出但不阻断——它们是覆盖与消歧问题。
- CLI 退出码固定为 0=通过 / 2=参数与 IO 错误 / 3=红灯（新增缺陷候选）；
  基准缺失按首次审计全量判定并如实声明；只读语义不变（红灯不写库）。
- HTML 报告新增「问题明细」表：每条带中文类型、引用方条文与引文、被引写法
  （T 日状态）、溯源链、落判状态，并指向引用方/现行版本/末含所引条文版本/归因
  决定留证文件；留证路径按 document.file_path 以报告为基准解相对链接，
  路径不可解析时如实显示条目编号不编链接。
- 发布接线：release-process.md §3 发版流水线插入「引用审计闸口」步（签名前，
  退出码非 0 禁止发布，findings-new 归档为下次基准）；Makefile 新增 `refcheck-gate`。
- 测试：validate 侧 RefGate 只数缺陷、真实布景端到端红灯、明细链接；cmd 侧
  真实语料布景端到端退出码（缺陷新增=3、重跑=0、unresolved=0、首次基准缺失仍
  判定、错误=2）。前端与绑定本轮未动。

真实语料基线与 manifest 纳入 html（2026-11-26，P3 后续）：

- 首跑全量盘点：flag 2,908 = 缺陷候选 314（改号 63 + 缺号 251）+ 歧义 288 +
  覆盖缺口 2,306（指向 900 部库外法规，缺法清单按通道现实分诊：法律 364 部
  因 flk 硬禁抓无自动通道、行政法规 64 部走 gov.cn 浏览导出、部门规章 67 部
  待 govlist BrowserOS 环境，余为司法解释/非法律文本/解析残名待人工）。
- 首跑时 manifest 整库缺失致 314 候选全部降级为证据不足；修复两处后清零：
  ①私钥格式不兼容 pack keygen（fix 另提）；②BuildManifest 扫描面不含 html
  留证层，纳入后真实语料降级 206→0、缺陷候选 108→314；html 防篡改与
  pdf/docx 同权（篡改命中 OL-1007），旧数据→新 manifest 真实链路已验。
- 基线已归档 data/reports/findings-prev.jsonl；发版经 `make refcheck-gate` 判增量。

**对消费方的影响**：SDK 接口无变化；schema v12 为加法式新表（免迁移，旧库自动
补齐）；新命令与面板不参与发布包。

阶段进展 · 行政法规引用对照与 xzfgm 补抓通道（2026-11-26）：

- 61 部被引行政法规逐部对照司法部现行有效索引（61 页逐页浏览去重，1189 个
  LawID）：308 处引用定位——现行匹配 7 部/8 处、近似 7 部/51 处、截断无法
  定位 5 部/27 处、索引未收录（已废止/被取代/非本索引）41 部/222 处；
  台账 data/reports/xzfg-match-20261126.csv（现行版 LawID 经历史沿革 data-time
  逐法核实，不取首次命中的旧版）。
- 新增 xzfgm Kind（方案一）：司法部国家行政法规库作为缺法补抓注册源；
  代码/测试/清单（14 部现行版）备齐，同日实查：站点证书被 CFCA 当日 CRL
  列为已吊销（含 1226 条吊销项），程序侧 TLS 直连 fail-closed 未开任何例外；
  同日补抓实弹走浏览器站内抓取留证通道（真实浏览器同源 fetch →
  incoming/xzfg/，限速 ≥2s，import_log 逐条写明复用原因），14 部入库 pending。
- 补抓结论反转（当日闭环）：逐法核实发现 14 部在语料中已同名收录（flk
  通道，含版本链与条文），非缺法；xzfg_ 重复登记同日机械回退（备份
  backups/openlaw-pre-xzfgundo-*.db，留证保留作复核交叉比对），refcheck 复跑
  确认回到基线、新增缺陷候选 0。教训：「未收录于现行有效索引」≠缺法，
  缺法判定必须基于全语料同名/近似名匹配后再补抓；真正的补抓目标是台账
  未收录的 222 处引用名（多属已废止/被取代/非本索引，逐名人工定性）。
  xzfgm 通道与浏览器留证路径对真缺法补抓可直接复用。

阶段进展 · 引用名逐名定性收口（2026-11-27）：

- 新增 `scripts/missingname_triage.py`（只读、离线、不写库）：对 900 个未解析
  引用名/2,306 处引用逐名定性，产出台账 data/reports/name-triage-20261127.csv，
  每行留判据与证据链（命中方式、参照条目编号、xzfg 对照说明）。
- 四级定性判据与库层解析链同口径（链上只放语料原始名，宽松归一只进近似桶）：
  解析链命中→近似候选→「实施〈X〉办法」母法抽取→xzfg 现行对照与「现行文本」
  再解析。分桶（名/引用）：待人工定性 576/852，近似候选-需人工确认 123/188，
  非法律文本 98/204，已废止或被取代-xzfg对照留证 46/248，已收录-非缺法
  26/108，实施性文件-母法已收录 15/17，解析残留 9/638，承接替代-现行文本
  已收录-非缺法 7/51。
- 关键收口：xzfg 台账「未收录」的7 个原补抓候选经「现行文本: X」再解析全部
  指向在库法规（略写/截断，如革命烈士褒扬条例→烈士褒扬条例），非缺法；
  当前真缺法候选为 0，无补抓目标。后续路径：近似候选 123 部走 law_alias
  批量登记（人工确认后）；待人工 576 部按台账通道分批官方核查；脚本保守不猜，
  宪法类带年份变体等落待人工属正确保守，不在脚本里猜别名。

阶段进展 · 别名表实弹构建与引用审计复跑（2026-11-27）：

- 真实语料首跑 `openlaw-alias`（OL-4 既有工具，本批零代码改动）：扫条文
  14,768 条，抽「以下简称」1,898 处，law_alias 落库 363 条（corpus-text 362、
  corpus-short_name 1，均附出处条文号，零模型生成）；全称反查不到 442 处
  如实不收录（巡检报告 alias-build-dryrun-20261127.csv）。
- refcheck 复跑（T=2026-11-26，只读）：flag 2,908→2,885；unresolved
  2,306→1,558（748 处引用经别名层消解，是覆盖缺口的真实收敛）；ambiguous
  288→1,016（泛用简称首次多候选并列，消歧入口在桌面面板，系统不自动
  采信）；缺陷候选 314→311；对基线 diff 新增 739/消失 762，新增 11 条全部
  为缺陷候选（原悬空引用被解出目标后才能判缺号/改号）→ 发布红灯，
  待人工逐条落判（含别名指向错误→误报出口）；基线 findings-prev 不动，
  findings-20261127.jsonl 归档。
- 900 名定性台账重跑刷新：已收录 26→60（引用 108→856），待人工 576→556，
  xzfg 7 部非缺法结论不变；台账 CSV 已就地更新。
- 「以下简称」反查不到的 303 个唯一全称（442 处）首次进定性台账
  name-triage-alias-fullname-20261127.csv：形态词机分类初筛为证照凭证 92、
  规划方案 40、目录清单 25、条约安排 15、司法解释类 12、法规形式 33、
  其他 86；法规形式 33 部是当前最可信缺法候选（官方点名在语料条文内、
  库内无文本，如统计法实施细则、技术合同法；其中「电力设撞保护条例」
  疑为语料原文 OCR 笔误，列待人工不臆改）；证照/目录/规划类属非法律
  文本，不进补抓通道。
- 近似候选 123 部（引用 188）出人工确认工作表 alias-worksheet-20261127.csv，
  本批 123 条均未登记：`openlaw-alias` 目前只成语料内可溯源抽取，人工确认
  映射的登记入口尚未实现（属解析链写路径新增，按高风险变更另行处理）；
  确认前它们仍属 unresolved，系统不自动采信。

阶段进展 · 法规形式缺法候选逐名定性与 xzfg 现行索引核对（2026-11-27）：

- 形态初筛法规形式 33 部中，除已收录 1 部与已进近似/xzfg留证桶 4 部，
  余 28 部进补抓台账 missinglaw-formal-20261127.csv，并标通道路由：已收录 1、
  行政法规-xzfg核对 10、地方 9（含同一法〈〉/<>两写法各占一行）、法律 7、
  部门规章 1；路由为名称启发式初分，后续由现行索引核对修正。
- xzfg 现行索引全量导出：在用户浏览器同源页内发现检索端点 SearchFront，
  分页浏览 61 页得现行条目 1,189 部（限速 ≥2s/请求；xzfg 为政府公开站点，
  按用户明示指示忽略 robots 限制；程序侧 HTTPS 仍 fail-closed 不直连）→
  xzfg-current-index-20261127.csv。本批未抓任何详情页、未产生留证与 ingest。
- 新脚本 `scripts/missinglaw_formal_verify.py`（只读，与 missingname_triage 同
  规范化口径）：解析链→近似→实施性母法→现行索引 join，并对细则/办法类
  候选附母法与现行形式事实注（只列事实不裁决）。输出
  missinglaw-formal-verify-20261127.csv。
- 定性结论（引用名→处置，与 verify 台账同构）：可补抓 0。近似候选 8（地方
  实施性文件 7 与农药管理条例）均为〈〉/《》书名号样式差异、语料已
  收录→转别名登记候选；已废止承接 4：技术合同法及其实施条例（合同法/
  民法典已收录）、国家建设征用土地/村镇建房用地条例（土地管理法及其
  实施条例已收录）；宪法按带年份变体名已收录；农村人民公社工作条例
  修正案为中央历史文件；电力设撞保护条例疑为笔误（电力设施保护条例
  已收录）。余 13 部现行索引未收录按路由转人工：统计法/森林法实施细则
  已注实现行实施条例在库（待人工确认废止即收口）；医疗机构/电力设施
  保护条例实施细则与国际船舶保安规则疑仍有效部门规章转 gzk 清单；
  上海乘坐规则/唐山市容条例走 govlocal 人工直链；法律渠道 6 部（司法
  鉴定决定、工人退休退职办法、保守国家秘密法实施办法、义务植树实施
  办法、铺设海底电缆实施办法、海关港澳公路办法）走 flk 人工核查。
  xzfgm 教训再验证：「现行索引未收录」≠缺法，必须母法/现行形式
  双向核对后才定性：未收录者再分三种——现行形式已在库（承接/笔误）、
  仍有效但属其它位阶（细则类疑部门规章）、确属缺文；本批无第三种。
- 下一步：别名登记入口（本批 8 部书名号变体与笔误名均候补）、桌面落判解除
  11 条缺陷候选红灯、地方/法律/部门规章三条人工清单建设。

阶段进展 · 引用名人工登记入口与人工确认清单（2026-11-27）：

- 新写路径 `openlaw-alias -register worksheet.csv [-reviewer 姓名] [-apply]`（库层
  `validate.RegisterManualAliases`，CLI 只是薄壳）：承接上批「引用名≠语料名」的
  人工确认结果，登记进 law_alias（source=manual-review）。schema v13 加法式新表
  alias_log（与 ref_flag_log 同构，law_id 不带外键）：未署名 -apply 直接拒绝执行，
  每行登记逐条记 actor 署名 + 结论依据（人工复核纪律在库层强制，机器不代签）。
- 逐行定性：编号不存在/引用名为空拒；与语料既有名称简称相同拒（本法自身=冗余，
  他法=名称冲突误导）；已指向不同名法规拒（不自动改判）；语料同名多法允许并列
  登记（解析层仍并列候选交人工，不静默丢候选）；同一映射幂等跳过。
  默认干跑；写入在单事务，不得出现 law_alias 写了 alias_log 没写的半截状态。
  撤销入口（action='remove'）未做，登记史已在表可追溯。
- 产出：alias-register-candidates-20261127.csv 12 行（书名号变体引用名 10、
  带年份宪法通称 1、电力设撞笔误 1；结论依据预填，确认/复核人列留空由人工填）；
  四条人工清单 missinglaw-queue-flk（6）/govlocal（2）/gzk（3）/xzfg（2，
  现行形式已在库待确认废止即收口）共 13 行，与本批台账同构。真实数据目录
  已随 store.Open 升 v13（迁移前自动备份）；干跑验证 12 行全部「将会新增」、
  写入 0 条——**本批登记实弹数 0**，人工确认发生前机器不代登记任何一行。
- 后续（同日）：用户批准全部 12 行，真实数据目录已以 -register -apply 登记
  （复核人 futuremeng，alias_log 12 行 action=add）；-lookup 验证〈〉变体、宪法通称、
  电力设撞均命中。干跑→批准→登记的顺序完整，机器未代确认任何一行。

阶段进展 · 补抓目标逐名定性收口与重复补抓回退（2026-11-27）：

- 用户指示「由你抓」后，对 verify 台账判「转人工」的 11 个引用名逐名三通道复核：
  在库 name LIKE 全查（不带 LIMIT）、本地盘文件名变体 find、xzfg 现行索引 join；
  产出 missinglaw-11targets-qualify-20261127.csv。**0 部需补抓**：已收录 6
  （司法鉴定决定仅省略制定机关前缀；工人退休暂行办法以批准决议形式收录；
  唐山以变体名收录；海关港澳公路办法与国际船舶保安规则为旧版名在库、新版待人工
  核版本；义务植树实施办法同名同版已收录）；已废止承接已收录 1（保密法实施办法，
  实施条例第四十五条明文废止）；真缺 4 均为部门规章/地方政府规则（海底电缆实施
  办法、上海乘坐规则、医疗机构实施细则、电力设施实施细则），无自动通道，转
  gzk/govlocal 人工清单。
- xzfg 索引命中的义务植树实施办法（LawID 53）经浏览器同源留证试抓（≥2.2s 限速，
  详情页「暂无历史沿革」即现行版；站点证书被 CRL 吊销故程序侧 fail-closed 不直连）；
  办法为「一、二、三」结构无「第X条」，为入库在 openlaw-ingest 薄壳暴露库层既有
  全文即一节模式为 `-whole-text`（同包透传测试）。入库后逐名在库核对发现语料已收录
  同名同版（flk_6f758f15bee5，flk 批量下载存量）——**整行回退**（_undo.sql 同构流程，
  import_log 追加 rolled_back，磁盘留证保留 incoming，manifest 重签）。教训固化：
  在库核对查询不得带 LIMIT 截断——本批即因 LIMIT 6 漏看同名法而差点重复入库，
  重踏 xzfgm 反转覆辙。
- 至此「法规形式」缺法候选收口：28 部定性全部落定（已收录/变体/废止承接/真缺人工），
  补抓入库 0 部；真实缺口集中在部门规章与地方规范性文件，待新通道或人工直链。

阶段进展 · 「旧版名在库」两条目现行版本核实收口（2026-11-27）：

- 用户指示对「海关港澳公路办法」「国际船舶保安规则」两条再核实。结论：**均无缺口，
  库内即现行文本**，此前「旧版名在库、新版待核」定性更正——
  1. 《…公路货运企业及其车辆和驾驶员的管理办法》（引用名）系**修正前旧名**：
     《海关总署关于修改部分规章的决定》（海关总署令第240号，2018-05-29）第十二项
     明文「将规章名称修改为：中华人民共和国海关关于来往香港、澳门公路货运企业及其
     车辆的管理办法」并删去各条「驾驶员」表述。gov.cn 该决定全文留证
     （zhengceku content_5446292，站点直连超时后由浏览器通道取回）；库内
     govcn_bddea54eaec3 落款「根据2018年5月29日海关总署第240号令…第二次修正」即改名
     后现行文本。引用出处系珠澳跨境工业区珠海园区管理办法第三十四条简称句，其落盘
     页（content_5723476，第四次修正文本）系整合稿沿用旧引用名，不构成缺口证据。
     定性收口「已收录-引用名系旧名」；旧名别名已经用户批准登记至
     govcn_bddea54eaec3（worksheet alias-register-b2-20261127.csv，-register -apply
     署名 futuremeng，alias_log 审计行已落，manual-review 来源 12→13；登记前备份
     openlaw-pre-20261127T154407Z-prealias.db；-lookup 验证旧名已可解析）。
  2. 《国际船舶和港口设施保安规则》系库内《中华人民共和国国际船舶保安规则》正文
     第一条所引**ISPS 规则（国际公约附则）中文译名**，非我国部门规章。我国现行规章
     名称修正前后未变：《交通运输部关于修改〈中华人民共和国国际船舶保安规则〉的
     决定》（交通运输部令2019年第15号）原文留证（content_5442806），「修正，重新
     发布」后仍用原名；库内 govcn_31f20f7712d7 文本落款「根据2019年6月3日…决定修正」
     即现行整合文本。定性收口「已收录-引用名系ISPS国际规则译名」，不应登记别名。
- 核实通道：gov.cn 政策文件库检索接口与详情页（robots 允许，限速 ≥2s；curl 对
  规章库索引与旧 zhengceku 永久链接均不可达或超时，由 neo 浏览器 CDP 通道打开
  详情页取回全文）；本地盘 find 六关键词均无文本（仅「国际航行船舶进出口岸检查办法」
  命中，系检查办法，勿混淆）。台账 missinglaw-11targets-qualify / queue-flk /
  formal-verify 相应行已按上述结论更正。

## 阶段进展 · 沿革组归并与修订点（schema v14，2026-11-28）

- 动因：对标外部药品法规库「征求意见稿→正式稿→修订版」归并与修订点标注。底座纪律
  不变——机器只出候选，人工拍板；沿革关系是「关联法规」展示，不参与时效派生
  （law_status 视图口径不变）。
- 数据模型（v14，加法式，store/schema.sql + upgradeToV14）：law.group_code（归并键，
  空=未归并）、law_version.version_stage（草案/正式/修订，存量默认「正式」）、
  law_revision_point（版本间差异候选，default pending）、revision_log（人工落判审计，
  与 ref_flag_log/alias_log 同构；review_log.doc_id 有文档外键，修订点不进）。
- SDK：GroupMembers / LawVersionsWithStage / RevisionPointCandidates /
  ConfirmRevisionPoint（署名+依据+agent|human 来源必填，写 revision_log）。
- 桌面：法规详情「沿革组（同组版本）」面板（从新到旧、阶段徽章、跳该法规）与
  「看修订点」入口；未确认候选一律「待复核」徽章。绑定契约由 binding_test 门禁。
- CLI：openlaw-group-merge 默认 dry-run 出归并候选 CSV（按法规名+机关聚类）；
  -apply 拒绝执行——归并确认必须经人工落判，CLI 不是写路径。
- 未做（如实声明）：草案→正式稿的**自动**归并判据（聚类只是候选，group_code 写入仍需
  人工确认，入口在沿革组候选报告）；条文级 diff 生成器尚未实现（law_revision_point
  由人工或后续工具填充）；版本对比 UI 只读展示已记录修订点。

## 阶段进展 · TW「條約協定」单元纳入收口（schema v16，2026-11-29）

- 用户拍板将 law.moj.gov.tw「條約協定」单元（Y 系列 pcode）纳入正式入库；
  浏览器通道逐组枚举 188 分组对账 3,416 行→去重 3,383（33 行重复挂行，非遗漏），
  清单落盘不入仓。
- 留证：3,383 件齐全（新留证 2,684+复用 697+失败 2 件 rename 报错但文件完好，
  续跑 3,383/3,383 命中缓存、partial=false）。
- 入库（离线只解析留证，幂等）：库内新增 2,945 条（终轮 JSON：ok 1,251、
  ok_inferred 11、skip_dup_db 1,683；生效日推断标注按溯源实数 75；
  skip_no_meta 438 按当时口径 fail-closed 转人工）；全部 level=`TW條約協定`、
  pending、生效日期非空，库内实查核对。
- 订正（2026-11-29 用户拍板）：上述 438 条 fail-closed 口径已订正——已终止
  條約協定走 Y pcode guard + 「終止日期」→expire 分支补录 433 条（ok 1 +
  ok_inferred 432，干跑先行），余 5 条页面时效自相矛盾仍转人工；库内
  `tw_y` 共 **3,378** 条，TW 总计 **8,843** 条。细则见 docs/sources-tw.md
  §5、§7.5。
- 对账、样本实证与缺席补法细则见 docs/sources-tw.md §7.5。

## 阶段进展 · HK 法域全量入库（schema v17，2026-11-30）

- 用户拍板：zh-Hant 先行、仅现行清单（历史版本史 p 后置）、I 类照录清单自署
  「HK文件」；bulk 留证下载 sha256 全验（≈949 MB，data/incoming/hk 留证不入仓）。
- 入库（离线解析留证 XML，幂等重跑）：3,173 章全部 ok_inferred、失败 0
  （HK主法例 840 / HK附屬法例 2,271 / HK文件 62；InEffect 2,360 /
  NoLongerInEffect 789 / NotYetInEffect 24 如实收录，已废止章标题自带
  「（已廢除）」后缀照录）；一律 pending 走人工复核闸口，生效日取版本日期
  推断标注（effective_date_inferred）。
- 条文：92,205 条（零条目章「全文」303、附表作用域「附表X第N條」11,508）；
  首轮 644 章失败根因与修定（作用域标号 + drain bug）、s0 结构 marker
  不标号（伪第0條 25→真第0條 7）、空号兑底补注（空号 17、「未编号」21）
  均如实入 docs/sources-hk.md §5–§7；FTS 重建后与 article 表同数、
  integrity-check OK；批量删 article 必须先 DROP 触发器的雷坑同档 §7。
- CLI 为薄壳（cmd/openlaw-hk，-ingest all/-bulk list 等），与桌面同库层 runner；
  新测试 TestParseHKChapterXMLDupNos / TestParseHKChapterXMLS0Marker，
  提交前全门禁绿（gofmt/build/vet/go test/node --check/双 desktop 构建）。

## 阶段进展 · JP 法域全量入库（schema v18，2026-11-30）

- 来源 e-Gov 法令検索（laws.e-gov.go.jp）：bulk zip 285MB + all_law_list.csv
  （8,995 法）+ API v2 /api/2/laws 枚举（目录 9,579 法）+ law_data 正文补采；
  许可 PDL 1.0 + 出典记载。层级按来源自行归类（CSV 法令種別 × API
  law_type 两源互证，复合自署拆集）入 JP 六级 effect_level；废止侧、
  多版本都收（用户拍板）；未施行版不入库（skip_future + 尾版 expire
  按最早未来施行日截止，施行后补采）。
- 实收：9,102 法/9,112 版/460,882 条全部 pending（jpn），FTS 与 article
  表同数、integrity_check ok；law_data 补采 574 件 0 失败；整法未施行
  14 法逐条列明；failed 0。
- 废止标记版（施行=废止同日，amendment_type 8/3）463 法按 TW 同日废止
  判例 fail-closed 转人工：不臆造次日失效日、不置空 expire 假装仍生效；
  正文留证 lawdata 层作补录候选，机读层无原版正文已 404/枚举实证；
  有前版链时尾版 expire 按该日截止（已在库缺失时幂等补）。
- 坑账：Sentence 子元素丢文、law_data 路径参数与 law_data_response 包装层、
  Extract 属性非摘录信号，均入 docs/sources-jp.md §7；十法夹具 +
  TestJPUnwrapLawData/TestJPLawTypeLevels 离线可跑，提交前全门禁绿。

## 阶段进展 · US 法域 ECFR 现行版全量留证（2026-12-01）

- govinfo 通道从清单骨架升级为两级留证链路：集合清单 → title 清单
  （`FetchTitleSitemap`）→ 现行 XML 包（`FetchPackage`，Range 断点续传，
  `.part` 保进度写完改名正证）；runner `ingest.RunUSBulkEvidence`，
  CLI `openlaw-us -collection ECFR -bulk`（同一代码路径，默认离线）。
- 实数：49 个 title 现行全量 XML 全部留证 `incoming/us/ECFR/`（共
  824,248,197 字节），逐包 sha256 + import_log 留痕；磁盘 49 个正证与
  49 条 success 痕逐一对账，零 part 残留；title-40（154MB）经 5 轮断点
  续传完成。坑账（HTTP/2 长流成流截断、单请求超时长尾）入
  docs/sources-us.md §1；集合名订正 COMPS 收录、SCD（最高法院裁判文书，
  归 LocalCases）剔除，钉住测试 TestUSGovinfoGuards。
- 未入库：US 库内仍 0 法——ECFR 包解析入库属写路径，law 粒度（part/section）
  、效力等级映射、生效日期来源待拍板后实施（带真实链路测试）。（同日已拍板
  并实施，见下节。）

## 阶段进展 · US 法域 ECFR part 级解析入库（2026-12-01）

- 口径拍板：law=part（`us_ecfr_tNN_pX`）、effect_level 一律「联邦规章」、
  生效日取 part 注记（SOURCE/CITA）FR 引用 ≤今日 的最新日期（未来生效注记
  只入 notes）、注记照录原文、一律 pending。同号 part 冲突按源码证据裁决、
  绝不先到先得：HEAD 细编号（如 PART 101-1）各自成法 → `(CONTINUED)` 分段
  并入同一法 → 章级括注（law_id 缀 `_cN`、法名括注章 HEAD 原文）→
  仍不可裁决即 conflict fail-closed 拒入。
- 实收：8,258 法 / 230,271 条 pending 入库（jurisdiction 全 US、
  effect_level 全「联邦规章」、lang eng，FTS 与 article 表一致、integrity ok）；
  Parts 台账 9,708 = ok 8,258 + merged 32 + skip_reserved 1,344（[RESERVED] 占位）
  + skip_no_date 53 + skip_empty 19 + skip_noname 2，conflict 0、failed 0；
  幂等复跑 imported 0、skip_dup_db 8,290，台账恒等式不变。
- 坑账：章级括注终版仅 1 条（40 CFR part 52 跨 CHAPTER I/II，`_p52`/`_p52_c1`）；
  26 CFR part 1 的 15 个 `(CONTINUED)` 分段并入同一法（3,780 条，notes 披露）；
  t15/t24 各一个 N/HEAD 皆空的壳报 skip_noname；part 外附录（22 章级 APPENDIX、
  602 CHAPTER）只如实上报不成法；无日期 53 个多为 [RESERVED]/XXX。细则入
  docs/sources-us.md §5。
- 实现：`parse/ecfr.go`（ECFRPartSlices 带偏移定位、ParseECFRPart、
  ExtractFRDates、ECFRTitleCheck）+ `ingest/ecfrimport.go`（预扫描分桶 → HEAD
  细分 → 分段并入 → 章级括注 → law_id 终检 → 组合并导入，台账恒等式
  Parts==ΣCounts）+ CLI `openlaw-us -ingest-ecfr`（复用 -dry-run 试采，同一
  代码路径，默认离线）；provenance 逐法落 `data/provenance/<doc_id>.json`。
  测试 `ingest/ecfrimport_test.go`（TestRunECFRIngest / …DryRun /
  …TitleMismatch，夹具含 HEAD 细分、CONTINUED、跨章平行、同号附录、无名空壳，
  离线可跑）。

## 阶段进展 · TW 层级 manifest（官方批量 dump）与改标（2026-12-01）

- 来源站页脚自署批量 API（/api/swagger）实查：ChLaw/ChOrder 两个 zip dump 逐件
  自署 LawLevel（憲法/法律/命令），pcode 空间 11,809 ⊆ 留证 11,818（多 9 件
  无层级依据继续 fail-closed）；面包屑「法規類別」实为分类路径，法、令同形
  ——原五院路径→TW法律规则证伪，降为 manifest 缺失退路（§5 订正）。
- 实收：`-relabel` 改标 4,451 行 TW法律→TW法規命令（pending 行才动，幂等，
  import_log 留痕 4,451）；manifest 语义下重跑 `-ingest all` 新入库 2,253；库内
  TW 终态 11,096 = 憲法 8 + 法律 1,028 + 法規命令 6,682 + 條約協定 3,378，全部
  pending；最大人工队列为同日废止 3,410 条（生效日取法待拍板）；行政規則/
  地方法規属 CrossGov 子系统，是否开子通道待拍板。细则见 docs/sources-tw.md §7.6。

## 阶段进展 · VN 收口：正文修复 vn-0.2 与重灌（2026-12-01）

- 解析器 vn-0.1 正文丢失（实页 documentContent 对象包装 + flight 行引用
  `$<hex>` 两重形态未认）修复为 vn-0.2；真实页 7251/132189/179776 →
  rowref:13、14/7/9 条，随机 20 页抽样 articles>0 20/20。
- 重灌：删 vn-0.1 机器 pending 行 378 部重跑，库内 vn 终态 586 法 / 10,125 条
  全 pending；台账恒等式对账通过；全文即一节 378→15（余均纯行政文书）。
- 采集在跑：清单全量 174,958（中央 58,045 + 地方 116,913），留证 714 件仍在涨；
  skip VBHC 14 / TTLT_TW 17 / Lu 19 与 failed 26（initialDoc:null 空壳）均
  fail-closed 转人工待拍板。细则 docs/sources-vn.md。

## 阶段进展 · VN 收口二项：code 变体归级 v20、空壳补采与上限修正（2026-12-01）

- 用户「依次执行」按既定都收+来源自署口径落地：Lu→VN法律、TTLT_TW→VN联合通报
  扩映射；VBHC 设 VN行政文书（schema v20 加法扩枚举，十二步重建+自动备份，
  v19→v20 迁移测试照先例）；重跑 unknown 清零，库内 vn 954 法。
- 空壳页实网复测已正常出数（瞬时态）：27 件旧留证改名挪出通配，重跑自动
  重采；详情页响应上限 8MiB→32MiB（实采 5 件 >8MiB 真实页被误拒）。
- license 实查：无显式开放许可证声明，站方自署司法部运行国家库，如实登载
  待拍板。细则 docs/sources-vn.md §7.5/§7.6。

## 阶段进展 · 2026-12-02 拍板四项与 VN 续采

- 同日废止（TW 3,410 + VN 同类）：拍板「废止时间落到条上」——废止日期按
  来源页面原文落条文记录，不另建「沿革」解析面；law_version 左闭右开区间遇
  同日即零区间，law 级区间最终表示待实施细则确认后落地，落地前入库分支维持
  现状不擅动（细则见 sources-tw.md §7.6）。
- TW CrossGov 子通道：拍板开；实查 CrossGov.aspx 检索词必填、无空词枚举口，
  属跨机关汇聚检索非批量供给；实施前需先定机关轴清单枚举方案（sources-tw §8 订正）。
- VN 出典：无显式开放许可证不阻断入库（「无显式声明都可以入」），按机关原文 +
  URL + 文号原文固定出典式登载；sources-vn.md §8 出典项转入已拍板。
- 机器判不了队列（VN failed/skip 32 件、TW fail-closed 余项）：先留着，不动。
- VN 全量续采：`openlaw-vn -harvest=all` 后台已启（robots 前置、≥2s 限速，
  断点可重跑续采）。

## 阶段进展 · 同日废止 A 案落地（schema v21，2026-12-02）

- 拍板 A 案实施：law_version CHECK 放宽为 expire_date >= effective_date（十二步重建，
  真实库迁移实跑+自动备份）；importer 同日放行、早于仍拒；TW 废止分支同日→零区间
  入库（notes 披露零区间与 UNKNOWN 待人工），早于/条文矛盾仍 fail-closed；sdk
  EffectStatus 零区间无关系佐证→UNKNOWN。测试：v20→v21 迁移、importer 同日/早于、
  TW 零区间入库、effectstatus 零区间表驱动。
- 实跑：TW 重放入库 total 11,818 = ok_inferred 3,353 + skip_dup_db 7,718 + skip_no_body
  684 + skip_no_date 1 + skip_no_meta 62（同日废止最大人工队列就此消化，余 62 件
  属「判不了的先留着」）；库内 TW 终态 14,449（零区间 3,353）；VN 同日批次入库
  +735，库内 vn 2,265；采集后台续跑中。
- 人工队列与待办：VN failed 47+skip_unknown_type 15（新地方切片首批 code 变体）、
  TW 62 件——均按「判不了的先留着」不擅动；VN 采加入库同轮推进，
  库内 vn 2,953。

## 阶段进展 · CrossGov 三轮实查订正与 VN 续批（2026-12-02，neo 人工浏览）

- TW CrossGov 子通道三轮实查（用户环境 BrowserOS neo 就绪，真实浏览器人工浏览，
  无任何程序化抓取）：**CrossGov.aspx 不是 pcode 枚举面**——检索结果页为按机关计数的
  全文命中清单，条目链接指向各机关法规共用系统页（如 glrs.moi.gov.tw）及其
  StockPage.ashx 缓存副本，均非 LawAll.aspx?pcode 详情；中央法规浏览页头自署
  「含憲法、法律及法規命令，如欲查询行政規則请利用跨机关检索」，TY 分类树不含
  行政規則；综合查询类型轴无行政規則/地方法規枚举轴；Service/LawData.aspx 权威声明
  检索范围含行政規則（两类）与地方法規——库内存在、站内无 pcode 浏览面。二轮
  「拿到 pcode 即可复用链路」的假设订正为：pcode 清单面缺失，CrossGov 补不上。
  候选面 data.gov.tw 已照线索实查：搜「全國法規」见法务部出版者数据集多为统计/
  简介类（历年收录数量统计、网站使用说明等），未见带 pcode 的现行有效法源批量
  清单；出版者树下 6 数据集因站点交互未展开、未逐个开验（站点搜索直达 URL 一度
  500）。定案待拍板：pcode 面是否走 data.gov.tw 逐集开验或按机关法规共用系统另开
  通道；本轮未动代码。细则 sources-tw.md §7.6 三轮订正。
- VN 采加入库续批（-ingest，留证 3,611 页）：新入库 ok=124 + 既有 skip_dup_db 3,363
  + failed 77 + skip_unknown_type 48，恒等式对账相符；库内 VN 终态 **3,564**
  （whole_text 90）。failed 构成：74 件 PageID 为空（空壳瞬时态，照拍板留人工）
  + 3 件条文写入约束失败已回滚（fail-closed 留人工，如实照登）；skip_unknown_type
  48 件全部为 docType.code「CThi」新变体——按「来源自署扩枚举须先问」纪律不擅扩
  VNEffectLevels，整批留人工队列待拍板。

## 阶段进展 · CThi 归级实装与 data.gov.tw 开验收口（2026-12-02）

- VN CThi 拍板落地：用户拍板「schema 加法扩枚举照 v20 先例」；实查源页
  docType 自署 name「Chỉ thị」/parentCode「VBQPPL」，与既有级 VN指示（CT）
  同源——枚举值已在（v19 既有），按 §7.5 归既有级先例仅加 code 映射一行，
  无需 schema 重建（与拍板差异已如实记录 sources-vn §7.7）。实装后台账：
  pages 4,360 = 新入库 153 + 既有 4,113 + 转人工 88 + 未定型 6 恒等式相符；
  CThi 48 件全部入库，库内 VN 终态 **4,266**（VN指示 51）。新小块变体
  L-CTN×1、LVBM-TTLB×2、NQLT×3 未成规模照登留人工。
- TW data.gov.tw a 案逐个开验收口：法务部资讯处目录法规类仅中英文法律/命令
  四 dump（与 swagger 同供给）与机关端领用清单，无行政規則/地方法規带 pcode
  批量清单——a 案穷尽；b 案主供给面 glrs.moi.gov.tw 本机直连拒绝（真实
  浏览器亦拒，疑地域限制），需代理出口复测后再定方案，robots 未能预检
  （sources-tw §7.6 三轮订正）。

## 阶段进展 · NMPA 来源实查入档（2026-12-02，用户指定 URL）

- 国家药监局 nmpa.gov.cn 真实浏览器实查入档（docs/sources-nmpa.md）：
  法律/行政法规/部门规章已由 gov.cn 系通道覆盖；缺口为行政规范性文件
  （≈100 件）、公文通知/批复（≈3,100 件）、公告通告（≈2.6 万条，多非规范）、
  政策解读（≈1k）与 datasearch 数据服务（行政结果数据）；nbmgzh 60 件与库内
  药监 issuer 30+ 行差额待对账（疑已废止令）。通道约束：robots.txt 实返 403
  （WAF）→程序化路径 fail-closed 不可行，适用 govlist BrowserOS 先例。
  四项待拍板见 sources-nmpa §4，本轮未动代码未采一件。

## 阶段进展 · NMPA 拍板落账 + schema v22（2026-12-02）

- NMPA 四项全部拍板（sources-nmpa §4）：**全生命周期**口径——已废止的也收、
  征求意见也收、政策解读也收；datasearch 数据服务库**不采、暂时不动**。
- schema **v22**：law.effect_level 加法式扩 CN 四值 规范性文件/公告通告/
  政策解读/征求意见稿（十二步重建照 v15–v21 先例；公文不另设，面包屑自署即
  规范性文件；四值入 nationalEffectLevels 护栏，DeriveJurisdiction → CN）。
  真实链路迁移已验：备份 openlaw-v21-20261202T080722Z.db，meta 留痕
  from=21→to=22；迁移测试 TestMigrateV21ToV22 + 护栏测试入库。
- NMPA 通道代码（BrowserOS list runner：留证+解析+入库）体量另轮开工；
  本轮未采一件。VN 采集器已用 v22 二进制重启续采。

## 阶段进展 · NMPA 通道实装（2026-12-02）

- browser/ingest/cmd 三层实装（方案 sources-nmpa §5.1）：八栏目清单浏览
  （静态分页 index_N.html 直开 + location.href 硬核验 + WAF fail-fast）、
  详情 outerHTML 分块留证（gzip 只进不改）、离线解析入库（层级/日期缺失
  fail-closed 转人工，入库一律 pending）；限速下限 2s 不可绕过。
- 真实链路全部实跑验收（zhqyj）：清单页落盘 → 详情新采 4 失败 0 →
  台账恒等式 files=4=入库 4；库内 law 69,027（CN +4），4 条均
  effect_level=征求意见稿、pending 待复核；详情回传截断根因已修
  （evaluate_in_page maxChars 握手探测 + 32768 单元分块 + 同偏移半块
  自适应回退，TestNMPAHarvestChunkAdaptive）。
- browseros.go 脚本工具兼容：evaluate / evaluate_in_page 两形态握手解析，
  能力判定不锁单一工具名。
- 未采 ggtg 全量（公告通告全收仍为推定，实采前待用户确认）；desktop
  接线另轮（binding_test 门禁）；nbmgzh 差额对账、TW 机关轴代理出口
  复测同列后续。

## 阶段进展 · 数据目录迁出至 OpenLawData（2026-12-02，用户指令）

- OpenLaw/data（71G）整体移至同机平级仓库 OpenLawData 根目录，原路径改为
  软链接；代码零改动（-data/OPENLAW_DATA 透明），迁移前后经软链接验证
  台账 law 行数一致（70,497）。
- 入数据仓库 git：台账库 + 语料正文 + 留证 + 溯源约 19G；不入 git：
  backups/（52G 整库快照，可再生）、*.log、SQLite wal/shm。
- OpenLaw 侧：删除 data/ 目录骨架（7 个 .gitkeep），.gitignore 改 /data，
  README/AGENTS 接线说明同步。VN 采集器停机后续采重启。

## 阶段进展 · NMPA ggtg 公告通告全收拍板并启动实采（2026-12-02）

- 用户确认 ggtg 约 2.6 万件全收（推定转拍板，sources-nmpa §4）；非规范
  类公文如实标注不排除不裁决；datasearch 维持不采。
- 分批实采后台启动：清单全页浏览（index_N.html，限速 ≥2s/页）→ 详情
  留证（已采自动跳过可续采；WAF 命中即停整批如实标 partial）。
- 待采集完成后：-ingest -section ggtg 入库（层级=公告通告，一律待复核），
  数据仓库补提留证提交。
- 首轮实采实况（2026-12-02/03）：清单浏览全量完成（26,238 件入
  list.json）；详情首批 49 件采成后命中 WAF 特征页，整批即停如实
  partial（失败 1 件入报告，不硬闯），隔日续采重启并自动跳过已采。
- 二轮实况（2026-12-03/04）：新采 18,392 + 复用 106 + 失败 399 后熔断
  停在归档段；浏览器实访确认失败件实为 HTTP 404 已删页非拦截；
  探测改 waf/dead 两态（dead 不计熔断，sources-nmpa §5.1），余约 7.3k
  件续采中；留证库内 ggtg 已 18,441 件。
  已采 49 件入库首轮：恒等式 files=49=入库 41+跳过 8；8 件为三级日期
  回退皆缺的 skip_no_date 转人工（ggtg 详情页无 meta，属设计内如实
  路径非缺陷）；41 件层级=公告通告、机关自署原文照录、一律待复核。
- VN 6 件巨型件补采收口与实入库（2026-12-06，用户拍板「提高响应上限」）：
  详情页响应上限 32→128MiB 后 6 件全落盘（清单 163,079 收口）；实入库
  恒等式 163,079 = ok 2（158714 VN政令/中央、186826 VN决议/地方河内，
  均 pending，条文 10）+ failed 624（含 4 件新空壳 PageID 空留人工 +
  306 写入路径重试同因回滚）+ skip_dup 160,131 + empty 8 + unknown 2,314；
  台账 224,112。归属实查坐实走 provenance notes（抽切片 2/19/25 皆对，
  is_local 列 VN 全库 0 属既有口径）。数据仓 7cda22e04e 已推；代码仓
  018a2cc（上限修复）已推。ggtg 采集仍在进行（约 24.4k/26.2k），采完后
  收口另报。
- ggtg 全量采集收口与 24,732 件入库（2026-12-06）：采集 26,238 =
  复用 18,500 + 新采 7,738 零失败（partial=false）；399 件历史 404
  与 7 件误报件复跑全部恢复照采（抽检为真实公告正文）；59 对 slug
  碰撞 → 26,179 留证；入库恒等式 26,179 = 24,732 + 1,013 跳过 +
  434 失败（容器缺失/过短，2016–2019 归档段为主，转人工）；写入
  路径 0 失败；台账 248,844，公告通告 24,773 全 pending。sources-nmpa
  §5.2 同步；数据仓提交随 OpenLawData 推送。
- TW 机关轴代理出口复测（2026-12-06）：全局代理 127.0.0.1:15236 对照
  正常（data.gov.tw 200/301），glrs 经同一出口仍拒——443 读 ClientHello
  即断（curl/openssl/headless Chrome 带指纹一致，排除 TLS 指纹过滤）、
  80 口源站 503 空体；不带代理浏览器仍 ERR_CONNECTION_CLOSED。定论：
  出口 IP/地域级封锁，robots 预检不可行；待用户换出口位置（如 TW 境内）
  复测或拍板挂起。本轮未动代码（sources-tw §7.6-5 同步）。

- VN 未知类型 2,314 件扩表实装（2026-12-07，用户拍板「可以扩表」）：17 类
  code 逐类实查，parentCode 多 null 改按自署名逐项对应——归既有级 2 类 +
  新设十四级（schema v23 十二步重建，迁移前自动备份）+ 自署未定 5 件留人工；
  实跑 163,079 恒等式相符，入库 2,302（新级全落位全 pending），台账 251,146；
  写入失败 313（306 历史同因 + 7 新增）与解析失败 318 均与历史同源，逐条可转
  人工。sources-vn §7.9 同步。

- nbmgzh 差额对账 + 分页 0 偏移修正（2026-12-07）：对账 46 件 = 库内 38 +
  真缺 8（现行 6 + 已废止 2；「疑已废止令」对 2 件成立，差额主体为历史
  前身机关令）；清单多数条目链向 samr.gov.cn（总局接管），全采需 host
  扩展待拍板。对账途中实测坐实分页 0 偏移缺陷（ggtg 实漏 20 件、nbmgzh
  漏 2007 件）：nmpaPageURL 改 index_(N-1) + 专项门禁；ggtg 补件 25 件
  0 失败入库 19（台账 251,165，公告通告 24,792 全 pending）；nbmgzh 清单
  46 件、栏目码入表。全量清单重枚举与 8 件补齐待拍板（§7）。

- lexifina 上游吸收（2026-12-08，用户指定学习轮）：git-for-law 矩阵与
  lean-us-law 形式化全量摸清；吸收决策七条落档（docs/upstream-lexifina.md），
  生成式台账已实装 cmd/openlaw-coverage（coverage.csv 单一事实源，双恒等式
  内置）；日期证据字段/版本链/独立提取器三条缓议带触发条件；对照矩阵印证：
  TW 行政規則两边都缺（机关轴价值重估）、部站停与 NMPA 同源、VN 互补。

- nbmgzh 自建 3 件补齐（2026-12-08）：栏目码首采首入 0 失败（台账 251,168）；
  随修 <title> 转义标签清洗 + 2 行脏名删旧重入；8 件真缺剩 5 件 samr 外链
  待拍板（host 扩展/白名单/另路/挂起四选项，§7.3）。neo 带代理旁路重启
  （TW 节点堵中国站，系统旁路需管理员权）。

- samr 外链 a 案实斡（2026-12-09）：host 白名单 + samr 异构解析，43 件
  全入库（5 新增 + 38 同题异键），8 件真缺 8/8 闭合，台账 251,211；
  4 件渲染抢跑删留证重采即中（§7.4）。遗留：38 行同题异键待版本链收口。

## 阶段进展 · 阶段五修法历史底座（2026-12-14，item 112）

- predictive power 复算底座落地（成文 docs/predictive-power.md）：新收
  3 件（ypfl-2015 / ypstl-2024 / ypsd-2024），语料 2,031 件 19,527 条
  7,581 xrefs；documents 加法式版次字段 + formalisation history 节
  （现有 sources 不动）；check_drug_corpus 新增第九段（段号避让 110 第八段 figureSlip 两检）；复算样板三流转
  跑通（含实施条例 10 年命中 0.1304 实信号）。缺口（ypfl 1984/2001/
  2013 本文、ypstl 2002/2016 本、部门规章修改决定）如实挂账。
  脚本：scripts/build_law_history.py、scripts/predictive_power.py。

## 阶段进展 · 阶段五 logic 族检查开检（2026-12-16，item 111）- 阶段五·logic 族检查开检（2026-12-16，item 111）：五族映射 logic 族六
  kind 首检——`scripts/check_logic_family.py` 机检器（clause 切分先行 +
  增量落盘断点续跑），A 层全语料 2,028 件跑通；首跑 82 发现按强错/slip
  分级（强错 18 / slip 64）出 `checks/report-10.md` +
  `checks/logic-findings-01.jsonl`；circular 2 例、gap 6 例全真，
  conflictingDefinition 59 例（4 强错全真），contradiction/impossibleRule
  两通道语义盲区（主语归属/表格并段）首跑精度 0 并排在案，invertedRule
  判据入档不开检（`checks/logic-kinds-criteria.md`）。二读 82/82 全量
  错率 32.9%（续记阶段四 10.7% 口径不合并）。seed-L1…L4 埋错捕获 4/4，
  门禁第十段 logic 合法性 + 内置负控制（段号避让 110 第八段 / 112 第九段）。docs/standards-alignment.md
  缺口 ③ 销项。双推 phase-logic-family 不开 PR。

- 阶段四·规则类型化 1:1 收口（item 116，2026-12-15，分支 phase4-rules-b）：
  B 层 1,939 件 12,802 条按文体分六族全量类型化（续写 rules.jsonl 至
  19,342 条＝全语料 1:1），四类+非规则如实登记；异上下文复核人 150 行
  行号键控五轮二读，分族错率 B1 13.0/B2 10.7/B3 0.0/B4 20.0/B5 0.0/B6
  15.0（总体 10.7% 与 A 层持平），止损线按族设均未触发；续记 report-11。
  详见 CHANGELOG 批 1–6 与收口条。

- 规则块登记册（item 148，2026-12-15，分支 phase-rules-registry，主人
  12-15 拍板顺序第 3 条）：rules.jsonl 19,527 条按 文体族×制度主题 分
  48 块立完成度台账（lean-canadian-law 登记册模式适配：A 层 7 块 + B1-B6
  共 38 块（B2 按直属单位 3 块、B4 按省 31 块）+ 修法历史 3 块）；状态
  done 45 / verified 0 / unclaimed 3（修法历史 185 条已起草未二读）；
  认领纪律照加拿大版 FIFO 记功；双档 checks/rules-registry.{jsonl,md}；
  生成器 scripts/build_rules_registry.py（幂等）+ 独立门禁
  scripts/check_rules_registry.py（恒等/不重不漏/状态合法/二读标记与
  result 文件一致/负控制），既有段零改动零回归；零语料扰动（rules.jsonl
  与四文件只读）。双推不开 PR，main 不动。

- C 监测层（item 149，2026-12-16，分支 phase-c-monitoring，主人 12-15
  拍板顺序第 4 条）：原设计 C 参考监测层缺口补齐——690 件指导原则
  版本更替关系 + 药典/标准失效检查。`checks/monitoring/
  guideline-versions.jsonl`：doc 行 690 件 1:1 + relation 368 条（征求→
  现行 46 / 待转正 1 / 前驱 unknown 201 / 转载 5 / 部分系列 2 / 公告指向
  111 / 药典版次 2）；状态 current 578 / draft 112 / superseded 0。
  僵尸引用 25 条分级不裁决（强 1 / 中 4 / 弱 20）＋ superseded 报警
  20 件现行件引 2020年版药典不静默；药典 2015/2020/2025 三版监测，
  2020→2025 confirmed（证据 2025年第32号）、2015→2020 前驱缺档、
  三缺口如实。门禁 scripts/check_monitoring.py（恒等/方向复算/计数
  对账/负控制 3 例）＋生成器 scripts/build_monitoring.py（幂等）；
  零语料扰动（四文件与 rules/registry 只读，manifest 挂 monitoring 段），
  既有门禁零回归。双推不开 PR，main 不动。

## 阶段进展 · 阶段五收尾批（2026-12-15，item 143，分支 phase5-closure）

三笔处置（report-10 收尾批补记）：① 合并提交 d608dfd 遗留在
report-10.md 的未解决冲突标记修复（phase4 侧重复尾部与 report-11.md
逐行一致，去重零丢失）；② 合并态新增 4 件发现（LOG-CONF-060…063）
异上下文独立二读裁决 2 right / 2 wrong（裁量基准真异文销项、药品
零售企业截断候补误报记判据，发现并排保留；错率 50.0% 与 82 件波
32.9% 并排续记不合并）；③ 公示稿 272 件按 S-006 口径 DRAFT 登记
（417 件带 doc_status/doc_status_reason，现行态无字段；恒等式现行
计数口径不随动，manifest draft_registry 节另立，results DRAFT 行
145→417，门禁新增第十一段验三方恒等 + 内置负控制）。standards-
alignment 缺口 ⑤ 销项。复跑链 register→standards→check 全段绿，
生成器组装段同源字节一致已验。双推 phase5-closure 不开 PR。
剩余挂账：contradiction/impossibleRule 语义盲区待 rules 层建表、
invertedRule 待形式化开检、二读 unsure 2 例、predictive power 待圈
范围不动。
## 阶段进展 · 阶段六办事流程结构层（2026-12-15，item 146）

- 阶段六·办事流程结构层（item 146，2026-12-15，分支 phase-procedural-structure）：
  sj-* 码系「办事指南/流程文件」70 件 227 条三块收口——①门户残留清洗：49 件
  50 条（闭集规则 scripts/procedural_common.py，逐字忠实删行剩余），4 件纯
  残留例外如实保留（bj-12/hn-11/sx-13/sx-14）；②事项级结构化：matters.jsonl
  70 条 1:1（structured 13/partial 45/unknown 12），时限 4 档＋公示期档如实
  记（可解析 40/42），依据法条 115 处事项级内嵌（xrefs 恒等式不动）；
  ③时限算术：法定≤承诺 成对 3 对 0 违例。独立门禁 check_procedural.py 全绿，
  既有门禁段零回归（复算改判 1 条：R-sj-ha-18#S001 义务→许可，判定载体为页脚
  残留）；CORRECTIONS C-016/C-017 新旧并排，checks/procedural-report.md 在案。
  挂账如实：容器/例外 12 件与残片 8 件正文补采、sd-15 答复期限数字补录。

## 明确不在本清单内（不扩散）

- 类案检索、裁判文书语料：归 LocalCases，本仓库不参与。
- 案件管理、事实五态、门禁、脱敏强制关口、审计、推演：归 OpenCourt。
- 相关性重排、语义扩展检索：本仓库与 LocalCases 均不做（语料层保持可复现）。
- 脱敏：OpenCourt 的 `core/redact` 是唯一强制关口，本仓库 `Desensitize` 只是自身语料
  的可选预处理，不承担上层合规责任。

## 阶段进展 · 修法史第二批 补圈+扩样（2026-12-15，item 144，分支 phase-law-history-2）

- 待圈版本补圈 9 件：ypfl 1984/2001/2013 本文 + 2013/2015 决定、ypstl
  2002/2016 本 + 2016/2019 决定（C-016）。官方源：gov.cn 公报 + npc.gov.cn；
  1984 镜像替代、2013 百科转写如实标源（C-019）。
- 部门规章修改决定 12 件：37/86/28 号令决定 + 五办法 2017 修正本 +
  三办法制定本 + 进口/GSP 制定本（C-017）；在档 6 件挂版次记录（进口/
  GSP 生效日版次链更正）。NMPA 412 反爬经带 UA curl + neo 双通道核对。
- 扩样复算：流转 3→19（新增 16 ≥ 十条），命中口径不变（C-018）。
- 语料恒等 2,055 件 / 20,731 条 / 7,848 xrefs；history 源 27 件钉死
  （C-020）；回归门基线重算 + lake 2,055×3 全证（C-021）。
- 残留缺口：互联网办法 2021 修正决定未钉、蛋白同化/食品许可三办法修正本
  未采（语料外）、84 号附则未单采、其余部门规章修改决定未逐件排查。

## 阶段进展 · 挂账批两臂统一合入 main（2026-12-16，item 151，分支 merge-item-151-two）

- 合并图：main e50bb58（含 148 登记册 / 149 监测层）→ 并 phase5-closure
  f50a96a（item 143）→ 并 phase-law-history-2 526b587（item 144）。
  冲突三处并集处置（C-022）：CHANGELOG/tasks 只追加；manifest 三节
  并立，documents.jsonl 恒等按合并态实算重钉。
- 并册口径：修法史第二批 24 件入 HIST2 另册（沿阶段五版本文档纪律），
  1,204 条待类型化如实登记；登记册 48→72 块（HIST2 24 块 unclaimed，
  done 45 不随动）；恒等式重钉 20,731 = 19,527 + 1,204。
- 合并态门禁全绿：backfill→reconcile→build_standards 链 + check_drug_corpus
  全段 + check_logic_family 全语料（86 件零丢失 + 新出 17 件续记
  report-10）+ check_rules_typing / registry / monitoring + test_recall_seeded
  + lake 2,055 件 × 3 定理。双推不开 PR。
- 剩余挂账（并集不丢）：修法史第二批 1,204 条待类型化（FIFO 认领）、
  新出 17 件 logic 发现二读未做、144 原缺口（互联网办法 2021 修正决定
  等）与 143 原挂账（contradiction/impossibleRule 语义盲区等）不动。

## 阶段进展 · 17 件 logic 新发现二读（2026-12-16，item 154，分支 phase-logic-read2-item154）

- 挂账「新出 17 件发现二读未做」销项：LOG-CONF-064…080 异上下文独立
  二读（复核者不参与 151 起草；输入仅 logic-second-read-sample-3.jsonl
  + criteria 判据），产物 checks/logic-second-read3.jsonl +
  logic-second-read-result.json 续记_item154 节。
- 裁决分布：5 right / 12 wrong / 0 unsure（错率 70.6%）。真错销项 5 件
  （药品簇 064–066 真异文 + 裁量基准 079/080 与 143 波裁决一致），slip
  分级在案、发现并排保留；误报 12 件判据逐行入档（批发/零售企业截断候补，
  tz-ypdwq-467 定义内断行截尾）。
- 口径：三波并排续记不合并（82 件 32.9%、4 件 50.0%、17 件 70.6%）；
  全库 103 件发现二读覆盖 103/103。id 复用注记入档：151 defs 重置使
  41 个 id 重钉新内容，前两波裁决文件 id→内容对应部分失配，逐行重钉
  对账列为剩余挂账。
- 门禁：check_drug_corpus 第十段并入二读裁决文件校验（id/kind 恒等 +
  verdict 枚举 + 判据必填 + 82+4+17 行数并集恒等 + 负控制），全段绿。
- 剩余挂账：前两波裁决文件 id 重钉对账、二读 unsure 2 例、
  contradiction/impossibleRule 语义盲区、invertedRule 待形式化、
  predictive power 剩余待圈范围不动。

## 阶段进展 · 修法史第二批类型化收口（2026-12-16，item 155，分支 phase-rules-history）

- 机器起草：HIST2 24 件 1,204 条按四类型+非规则 1:1 类型化，沿阶段四
  同口径——母法族模式优先（复用 A 层 typing_phase4_rules 段级信号与首段
  主导；义务含推荐性技术课予判法照抄 B 层波）+ LLM 判读补 240 条
  （无信号 235 + 修改决定覆写 5，判读表 typing-llm-drafts-h2.jsonl）；
  修改决定 7 件沿 ypsd-2024#A001 先例覆写非规则·SX。类型 义务 803 /
  许可 50 / 定义 28 / 罚则 154 / 非规则 169；起草 模式 964 / LLM 240。
- 独立二读：异上下文复核人（opencode/Qwen4-35B-A3B，与 A/B 同一复核人），
  三文体族分层抽样 120 行 24 件全覆盖（seed 20261216）；行级字段错率
  总体 5.8%（低于 B 层波 10.7%），分族 H2-LAW 11.4% / H2-REG 2.8% /
  H2-RULE 4.1%；两道止损线（成本一半 / 错率 16.05% 即 B 波 1.5 倍）均未
  触发；机器稿修一轮（修改决定取证锚回正文 + 理由键 JS→SX）后 8 行
  复二读全 agree，续记 report-12；7 行类型分歧机器稿保留并排在案。
- 登记册：HIST2 24 块 append-only 收口 done（72 块格式不重构，done
  45→69 / unclaimed 3 修法历史），恒等式重钉 20,731 分账；与 148 登记册
  结构层改动并集合并。
- 门禁：check_rules_typing 扩 HIST2 口径（§10 恒等钉 19,527/20,731、
  §11 改 1:1+分账+二读+report-12 并排）、check_rules_registry 同步 H2
  二读口径；check_monitoring / check_drug_lean / check_logic_family 零回归。
  双推 phase-rules-history 不开 PR，main 不动。
- 剩余挂账：修法历史 3 块二读未做（FIFO 认领）、二读 7 行分歧待全量复核、
  144/143 原挂账不动。

## 阶段进展 · 「要」批两臂统一合入 main（2026-12-15，item 168，分支 merge-yao-arms-to）

- 合并图：main b808e71（含 146 办事流程结构层）→ 并 154 臂 ed2b974
  （无冲突）→ 并 155 臂 c2d86f6；合并期间 main 侧 147 指南引法验实
  lint 先行落 main（a8f8ae4），跟随并入（脚本/台账/门禁新增面，与
  两臂零文件交叠，CHANGELOG/tasks 追加式并集）。冲突三文件并集处置：CHANGELOG 与
  tasks 台账只追加；manifest 五段冲突并集——三处 rules.jsonl 恒等与
  登记册两文件按合并态实算重钉，146 procedural 段与 155
  phase4_typing_hist2 段并立；rules.jsonl / rules-registry 自动并集
  核验保住 146 复算改判（B6 义务→许可 1 条）与 155 HIST2 收口两侧。
- 恒等式最终口径：2,055 件 / 20,731 条 1:1 分账（19,527 现行 + 1,204
  历史），登记册 72 块 done 69 / unclaimed 3（修法历史 3 块）。
- 合并态门禁全绿：backfill→reconcile→build_standards 链 +
  check_drug_corpus 全段（含第十段三份裁决文件并集校验）+
  check_logic_family + check_rules_typing + check_rules_registry +
  test_recall_seeded + lake 2,055 件 × 3 定理 + go 套件。双推不开 PR。
- 合并态 147 锚重钉：lint-spec-guide-2026-12-15 五文件字节锚中
  rules.jsonl 按合并态实算重钉（155 臂合法续写 19,527→20,731 条，
  其余四文件锚不变），lint_guide_anchors 复跑重产 guide-lint 台账
  （仅内嵌 rules 锚两行变化），check_guide_lint 复绿含三 spec 回归。
- 剩余挂账（并集不丢）：154 挂账（前两波裁决文件 id 重钉对账、
  contradiction/impossibleRule 语义盲区等）+ 155 挂账（修法历史 3 块
  二读、二读 7 行分歧待全量复核）+ 144/143 原挂账不动。

## 阶段进展 · 指南引法验实 lint（2026-12-16，item 147，分支 phase-guide-lint）

- 对象：sj-* 码系办事流程 70 件（matters 1:1），指南档 13 件（信息公开
  指南 10 件＋受理/申报类 3 件：sj-fj-12 申报指南／sj-gz-17 申报公告／
  sj-sh-15 工作指南）。模板：议案 lint（item 96 泛化）推广到指南类。
- 新建 `scripts/lint_guide_anchors.py`：spec 驱动（`checks/lint-spec-guide-
  2026-12-15.json` 版本锚＝五文件字节恒等，任一不符整体重跑）；G1-G10
  复用＋G11 依据法条锚点验实（115 处逐处验：在档 68 处通过 67、效力记档
  1 处、语料外照录 47 处，条/归属 0 缺失）＋G12 材料-依据对应（13 件材料
  29 项，书名号引法 13 项无锚点 9 项记 gap 不硬判）。全程对 documents/
  articles/xrefs/rules/matters 只读，零扰动经门禁字节锚证明。
- 引法验实双口径：70 件主口径 53 处（归属族 49）悬空/效力/归属全零；
  参照族＝sj 码系全量 6,889 处（含 277 件省级文件）悬空 31、效力异常 41
  （条例 2002 已修改 38＋征求意见中 3）、归属存疑 7（sj-sd-01 简称缺
  「监督」二字）——发现分级不裁决（cn-law-lean 691 僵尸援引同族）。
- 僵尸援引分级：70 件主口径 L1-L4 全零＋已废止文号命中 0＋文号照录 13 件
  ＋容器页 12 件程序正文挂账（沿 item 146，采到后复跑）；参照族分级
  L1 31／L2 41／L3 7 记档。裸条号 1 处（sj-gz-17 第三条）未处置-人工。
- 产出 `checks/guide-lint-report.md`＋`checks/guide-lint.json` 台账；
  独立门禁 `scripts/check_guide_lint.py`（五文件零扰动恒等／分级对账 21
  项＋口径钉死 21 项／负控制 N1 依据改指不存文档・N2 台账计数篡改・N3
  条表挖洞全检出）。既有三 spec 回归产出台账字节恒等零变化；
  check_procedural／check_drug_corpus／check_rules_typing 零回归。
- 门禁登记 AGENTS.md 验证门禁段＋语料 README 复跑段。双推不开 PR，
  main 不动。挂账：归属存疑 7 处、材料无锚点 9 项、裸条号 1 处、
  容器页 12 件程序正文采集（采到后复跑本 lint 销 L4 输入面）。

## 阶段进展 · 排队两项统一合 main（2026-12-23，item 179，分支 merge-queue-179）

- 排队两臂按序合入 main 最新态 ef70408（含 171 指南 lint 销项、553f604
  xrefs 补钉、150 双语对读；170 办事流程补采未落 main，不随动）：
  先并 175 臂 74a8aa9（7e811b8），再并 176 臂 0b7ee3b（b0d52c6），
  末恒等重钉 9e0e1bd。双推 github+gitea 不开 PR，只碰自己的新工作区。
- 冲突处置清单：①CHANGELOG 两臂均只追加，三段并存（175／171＋150／
  176）；②tasks 台账同只追加，四节并存；③CORRECTIONS 撞号避让：
  171 已先行占用 C-023 并钉入 lint-spec 字节锚不可动，175 臂条目
  顺延为 C-024 并移册尾（编号避让随条记档）；④report-10（175 三波
  错率续记）与 report-13（176 修法历史尾批续记）并排不合并；
  ⑤manifest 自动并集（176 的 rules_registry 段＋phase_hist_second_read
  挂段与恒等式段零交叠）无手工冲突。
- 合并态恒等重钉两枚（复跑时检出，均为 main 先carry 而非合并引入）：
  ①manifest.procedural.matters 重钉为实算 sha 0139d7d3…／101,597 B
  （171 改 matters 后 553f604 只重钉了 xrefs，check_procedural 在 main
  上已红）；②bilingual-spec-2026-12-15.json xrefs 字节锚重钉为
  97f1f9ed…／2,272,793 B（150 的零扰动锚先于 171 落盘，check_bilingual
  在 main 上已红）。两锚均按合并态字节实算，既有段零改动。
- 恒等式口径：2,055 件 / 20,731 条（19,527 现行 + 1,204 历史）分账
  核对；xrefs 7,848、rules 19,527 条 1:1 不破；170 未落 main 故无新
  语料口径随动。
- 合并态门禁全绿：backfill（幂等零扰动）→reconcile→build_standards 链
  ；check_drug_corpus 全段；check_logic_family（103 件复现）；
  check_rules_typing（含 176 扩 §10b）；check_rules_registry（72 块
  done／unclaimed 0）；check_monitoring／check_procedural（重钉后绿）；
  check_guide_lint（22 项对账＋负控制 N1-N3）；议案 lint（hard 0）＋
  指南 lint（强错误 0／slips 0）；check_bilingual（重钉后绿）；
  test_recall_seeded；lake 2,055 件 × 3 定理全证（check_drug_lean）；
  gofmt／go build／go vet／go test 全绿；node --check；桌面双构建
  （production／devtools）成功。链复跑后工作树零脏（两 lint 台账重产
  字节恒等）。

## 阶段进展 · 指南 lint 挂账销项批（2026-12-22，item 171，分支 phase-guide-backlog）

- 对象：item 147 指南引法验实 lint 的三档人工挂账一次销项（7+9+1）。
  基线 main 9ef7cb0（含 a8f8ae4 与 item 168 合并态），双推不开 PR。
- 归属存疑 7 处＝**简称补全**销项：sj-sd-01 原文 7 处简称缺「监督」，
  同文他处以全称引同法同条号互证（67-73 条等），target_title 补全为
  《药品经营和使用质量监督管理办法》全称、7 条条号核实全在档，raw 照录
  不动＋attrib 记 item171-简称归属销项；别名映射不选（简称与全称非子串，
  互含判定机械不通过）。CORRECTIONS C-023 并排记新旧。
- 材料书名号引法无锚 9 项＝**材料事项级锚**销项：sj-bj-13×2/sj-cq-12/
  sj-gd-14×2/sj-hn-12/sj-sd-15/sj-sn-15/sj-sx-12 共 7 件 9 项，逐处在
  指南原文显名引法定位（命中 1-7 处/项，evidence 逐处摘录入档），
  matters.jsonl 加法式新字段 material_anchors（锚＝指南自身文档）；
  附 1 处照录差异（sj-sx-12 附件号正文 vs 附件清单）。
- 裸条号 1 处（sj-gz-17 第三条）＝沿 3-3 先例双层处置：法名级**补归属**
  销项（spec cited_laws 登记遴选方案→sj-gz-18 印发载体在档，G6 复跑 0），
  条文级**照录挂账**（sj-gz-18 全文 6,251 字无第三条条文，方案正文未采，
  xrefs 行 external 照录不动）。
- 复跑与门禁：lint_guide_anchors 强错误 0／slips 0／13 缺口全绿（G6/G12
  由 slip 转绿）；check_guide_lint 口径钉死 22 项更新（g10_attr_doubt 7→0、
  新增 g12_cited_no_anchor=0 对账），负控制 N1/N2/N3 沿用全检出；既有三
  spec 回归产出台账字节恒等；五文件中 documents/articles/rules 三文件
  字节锚不动，xrefs/matters 重钉入 spec 版本锚。
- 残留如实（不属本批 7+9+1）：依据效力记档 1 处（sj-nx-11，G8/G9 分级
  不裁决）＋程序正文采集挂账 12 件（沿 item 146，采到后复跑销 L4 输入面）
  ＋容器页例外 12 件。
## 阶段进展 · 双语对读试点（2026-12-15，item 150，分支 phase-bilingual-reading）

- 对象：药品管理法实施条例 2002 双版本——ypstl-2002-1（2002 制定本，
  86 条）vs ypstl-2002（2019 第二次修改本，80 条）。主人 12-15 拍板顺序
  第 5 条；方法＝hk/macau 双语对读法（lean-law-family-1214：找引用错位、
  判 unknown 不硬判）。语料元数据认定原版＝ypstl-2002-1、ypstl-2002
  为 2019 修改本（任务书标签出入如实记档）；2016 修订本 ypstl-2016
  全文用作修法归因中间证据。
- 对读恒等：86＝80 配对＋6 删条（666 号决定第三十条：删 32/48/49/50/51/75，
  33→32、42→41，33-47 位移 -1、52-74 位移 -5、76-86 位移 -6；709 号
  仅删第四十三条一款短语，条数不变）。映射逐条按文本相似度＋决定文本
  双向验证。
- 分级结果：全文一致 69／技术性 2（标点 1、门户页面残留 1）／实质性 15
  （含删条 6；2016 证照分离删句 4、生产许可/经营认证程序重构 2、补充申请
  与再注册分权 2、价格管理条族删 5）／unknown 0；条号漂移 49 条；
  引法错位 0 例——内引本条例 6 处全闭合（第二十一条→第二十条同号稳定；
  原七十五条内引 48-52 随条同删），外引《药品管理法》/《价格法》跨版
  条号集合一致。修法归因 2016×14、2019×1。
- xrefs 标注：目标指向本条例各版的 65 条（ypstl-2002×39、ypstl-2026×16、
  ypstl-2002-1×7、ypstl-2016×2、ypstl-2024×1）按对读结果标「新版适用 57／
  仅历史 8」，记档 comparison-ledger.jsonl 不改 xrefs 本体。任务书 84 条
  与现语料 65 条口径差未复现，如实记档待主人核对；tz-ypdwq-385 按名引
  79 条目标解析到别档，不在本次范围。
- 产出：`checks/comparison-ledger.jsonl`＋`checks/bilingual-report.md`＋
  `checks/bilingual-spec-2026-12-15.json`，三件全部由
  `scripts/make_bilingual_ledger.py` 从语料生成（只读，逐字节可复现）；
  门禁 `scripts/check_bilingual.py`：四文件零扰动字节锚／对读恒等 1:1
  覆盖＋映射规则复算／四方分级对账 14 项／负控制 N1 删台账行・N2 翻分级
  全检出。既有门禁链（go 套件＋桌面双构建＋议案/指南 lint＋
  check_guide_lint）全绿零回归。双推 github+gitea 不开 PR，main 不动。
- 挂账：2019→2026 与 2024→2026 条号映射未判（2026 现行本 89 条未纳入
  对读）；84 vs 65 口径差待核；实质性内部分档（删句轻重）如需三档可扩。
## 阶段进展 · 办事流程 挂账 销项 批（2026-12-15，item 170，分支 phase-proc-backfill）

- 挂账 销项：12 容器/例外 件 事项 正文 采集 + 8 残片 整页 正文 补采 经
  四路 入库——子页 补采（sj-ah-11/gx-12/ha-17/ha-18/jl-12/nm-17/xz-13 七件
  作为 #S002 新增 条文 入库）、图片 正文 双引擎 OCR 转写（sj-xj-12/13/14
  三件 新疆 站 图片 正文 经 Vision 主 + tesseract chi_sim 交叉 参照 转写，
  逐页 视觉 核读 定稿）、附件 全文 随动 入库（sj-xj-15/17 两件 征求意见 件
  的 工作程序 附件 全文 + 反馈表 随动 拼接，沿 sj-gd-03#S010 先例）、
  例外 替换 重洗（sj-hn-11/bj-12/sx-13/sx-14 四件 纯残留 例外 经 子页 补采
  后 新 文本 含 事项 正文 替换 重洗，清洗 不再 清空 取证 文本）。
- 4 例外 件 清零：PURE_RESIDUE_EXCEPTIONS 4→0（4 件 替换 后 达 清洗 恒等，
  历史 4 件 见 CORRECTIONS C-016 例外表 与 C-018 新旧 并排 表）。
- 3 缺口 维持 原状 如实 记：sj-nm-19 维持 unknown（栏目 渲染 后 仍 无 事项
  正文，BrowserOS 回访 采全 整页 无 列表 条目）、sj-xj-19 维持 partial（质量
  公告 正文 区 渲染 后 真空，附件 下载 区 空）、sj-sc-14 维持 partial（培训
  课件 正文 为 视频 无 文本 可采）。
- sd-15 期限 补录：sj-sd-15 依申请 答复 期限 20 工作日 可 延长 20 补录 入
  matters 时限 档 statutory 的 依申请 答复 元素（raw 照录 原页 （三）申请办理
  的 有关 说明 段 整页 文本）；语料 条文 sj-sd-15#S003 采集 时 截断 未 含 该
  段，文本 缺口 如实 记 note（补救 指引 在案）。
- matters 升档 如实：structured 13→20、partial 45→49、unknown 12→1；
  7 新增 件 的 新条 待类型化 另册 登记（checks/typing-untyped-dump-procbackfill.jsonl，
  rules.jsonl 4,033 sj rules / 19,527 现行 + 1,204 历史 零扰动）。
- 恒等式 重钉 按 `\n` 数：articles 20,731→20,738、documents 2,055 件 恒等 不变、
  xrefs 7,848 处 不变、manifest counts/files/phase4_typing_hist/split_identity/
  procedural 节 随动 更新（matters sha256 7bd1af8b…/bytes 108519/records 70）。
- 既有门禁 零回归：check_procedural 绿（70 件 恒等 + 0 例外 + 6 对 时限 算术
  0 违例）、check_drug_corpus 绿（2055/20738/7848 恒等）、check_rules_typing 绿
  （19527+1204 1:1 + 7 待类型化 另册）、check_guide_lint 绿（口径 随动 131/70 +
  负控制 N1-N3 全检出 + 三 spec 回归 零变化）、gofmt/build/vet/test 全绿、
  桌面 双构建 绿、node --check app.js 绿。
- 取源 通道 记录：curl 直取 成功 12 件（官网原页 文本 层 可采；sj-jl-12 带
  浏览器 UA 后 curl 通；新疆 站 curl 已 解封）；BrowserOS neo 走 JS 渲染 / 反爬
  4 件（sx13/sx14 山西 办事大厅 事项子页 经 dept 筛选 + 七 板块 标签 逐 tab
  捕获、bj12 事项子页 经 neo 辅助、sj-xj 系 图片 正文 双引擎 OCR）。
- 产出：CORRECTIONS C-018 新旧 并排 表 17 件 逐件 登记 + procedural-report
  §6 挂账 销项 记录 + checks/typing-untyped-dump-procbackfill.jsonl 另册 7 条。
- 复核：worker d6ee6e45（item 170 挂账 销项 批 dispatch ctx_806b0991f0ec）
  逐件 核读 转写/整页 文本 比对 原文，清洗 闭集 命中 行 逐件 核读 确认 残留 行
  复查 0。双推 不开 PR，main 不动。

## 阶段进展 · logic 二读裁决 defs 重钉对账（2026-12-16，item 175，分支 phase-logic-defs-repin）

- 挂账「前两波裁决文件 id 重钉对账」（151/154 登记）销项：逐行对账
  失配 43 行＝41 件真重钉（LOG-CONF-023…063 整体换簇）+ 005/006 字面
  重导（截断候补标注）；按重钉后内容对照条文原文逐簇重裁
  right 34 / wrong 9（误报 9＝括号转录差 3 + 断行截尾 4 + 截尾碎片
  与定语伪影 2）；005 严重伤害裁决变更 unsure→wrong（9 字短形严格
  前缀命中 ≥8 字截断候补），006 维持 wrong。
- 并集纪律：旧 43 行归档 checks/logic-second-read-repin-archive.jsonl
  （right 29 / wrong 12 / unsure 2）；三裁决文件就地覆盖失配行，
  行数恒等 82/4/17 不变；复跑脚本 scripts/repin_logic_verdicts.py；
  对账报告 checks/logic-repin-reconcile-report.md；CORRECTIONS C-024
  （171 已先行占用 C-023，撞号避让顺延）。
- 错率（三波并排不合并）：82 件 32.9%→31.7%、4 件 50.0%→0.0%、
  17 件 70.6% 不变；全库 103 件 65 right / 38 wrong / 0 unsure；
  conflictingDefinition 通道 80 件 57/23/0（旧 52/26/2 并排入档）。
- 门禁：check_logic_family 全新跑复现 103 件（findings/stats sha256
  字节恒等，自稳）＋check_drug_corpus 第十段三裁决文件校验全绿。
  语料 / rules.jsonl / registry 零改动。
- 剩余挂账：contradiction/impossibleRule 语义盲区待 rules 层建表；
  invertedRule 待形式化开检；predictive power 剩余待圈范围不动；
  新盲区如实：短于 8 字门槛的断行截尾不获机检标注，靠二读兜底。

## 阶段进展 · 修法历史尾批二读收口（2026-12-17，item 176，分支 phase-history-read-accept）

- 挂账「修法历史 3 块二读未做（unclaimed）」销项：item 116 尾批 3 件
  185 条（ypfl-2015 104 / ypstl-2024 80 / ypsd-2024 1）异上下文独立
  二读（复核人 pi-coding-agent，复核人≠起草者——起草为 item 116 会话
  脚本模式＋LLM 判读），件×类型 条文分层抽样 44 行（seed 20261217，
  ypfl-2015 24 / ypstl-2024 19 / ypsd-2024 全量 1），产物
  checks/typing-second-read-hist.jsonl＋report-13.md＋
  typing-second-read-result-hist.json 续记 report-12 之后。
- 行级字段错率总体 9.1%（4/44），分件 LAW 8.3% / REG 10.5% /
  RULE 0.0%，成本与错率两道止损线未触发（ypsd-2024 全量复读如实记）。
  4 行分歧均**同文先例可稽**的机器主导信号漏取（ypstl-2024#A067≡
  ypstl-2016#A067 罚则、ypfl-2015#A044≡ypfl-2001#A044 非规则、
  ypfl-2015#A021≡ypfl-1984#A015 义务、ypstl-2024#A075 处分主导
  罚则），机器稿类型分歧保留、复核并排在案。
- 错率续记台账五波并排不合并（分母不同）：82 件 32.9%（27/82）、
  4 件 50.0%（2/4）、17 件 70.6%（12/17）、120 行 5.8%（7/120）、
  44 行 9.1%（4/44，本波）；A/B 层类型化 10.7% 两波另册在案。
- 登记册 3 块 append-only 认领销为 done（done 69→72 / unclaimed 0，
  格式不重构；FIFO 认领台账首登 order 1-3，认领写回 claim 四字段）。
  门禁扩口径：check_rules_typing 新增 §10b（样本/meta 恒等、类型与
  LLM 保底、悬空/逐字、行序对齐、verdict 合法、result 实算一致、
  report-13 并排表与续记台账校验）、check_rules_registry 扩 HIST 二读
  口径（44 行恒等＋悬空＋manifest.phase_hist_second_read 段校验＋
  负控制增修法历史伪造未覆盖 1 例），既有段零回归；零语料扰动
  （rules.jsonl 与四文件只读，manifest 恒等式段不动，只动
  rules_registry 段＋新增挂段）。脚本：make_typing_sample_hist /
  make_hist_verdicts / make_typing_report_hist（三脚本幂等）。
  双推 origin+github 不开 PR。剩余挂账：二读 4 行类型分歧机器稿保留
  并排待全量复核、前波裁决文件 id 重钉对账不动。

## 阶段进展 · 药典三缺口取源批（2026-12-15，item 178，分支 phase-pharmacopoeia-sources）

- 三缺口 收口 并排 落盘（CORRECTIONS C-028）：2025年版 官方电子稿
  front-api 全目录 6,337 条 100% 命中 零失败（一 2290 / 二 2786 / 三 391 /
  四 870）；2020年版 PPRC 镜像 docx 4 件 5,556 条（一 2196 / 二 2435 /
  三 295 / 四 630，OCR 噪声 如实 保留）；公告 6 件（2015年第67/105号、
  2018年第41号 增补本〔新发现〕、2020年第78/80号、2023年第126号）。
  documents 2,069 / articles 32,637 / xrefs 64,575。
- 类型化 零扰动：rules 20,731 不动，11,899 条 待类型化 另册
  （typing-untyped-dump-ydwc.jsonl）；B7 药典·法定标准 只挂 家族 表。
  恒等式 重钉 按 `\n` 数；spec 版本锚 两枚 随动；Lean 台账 随批 重算
  2,069 件 × 3 定理 全证。
- 监测 随动：药典 版次 2015→2020 更替 转 confirmed；僵尸引法 逐条锚定
  2020 在档条目 后 重分级（中 4→1，未锚 正文 3 处 降 弱）；superseded
  alerts 附 引称锚。
- 缺口 4 项 如实 记（2015 正文 五册 无 官方 电子稿 通道 / 增补本 正文 与
  目录 附件 未采 / 2020 镜像 OCR 噪声 致 标题级 比对 受限 / 公告 附件 未采）；
  任务指针 memory/drug-report-draft-1215.md 工作区/数据仓/git 三处 未寻得。
- 剩余 挂账：2015 正文 五册 与 两版 增补本 正文 待 人工 或 后续 源 通道；
  11,893 药典条 待类型化 待 全量 复核 批。

## 阶段进展 · 合态门禁销项批（2026-12-17，item 186，分支 phase-pharmacopoeia-sources）

- 挂账 销项：178 取源批 落盘 后 合态 两门禁 红 一次 销——①
  check_rules_registry（178 新采 14 件 未归族 建块：doc 并集 差 14 件、
  文体族件数口径不齐）；② check_drug_corpus 第十段（logic 机检 并集
  恒等 失配，二读 未随动）。
- ① 归族建块：build_rules_registry classify 随动扩——药典 8 件 →
  新文体族 B7 药典·法定标准 建块 B7-YDWC（沿 typing FAMILIES 同名
  B7）；药典委 公告 7 件（tz-ydwc-01…07）→ B2 族 新块 B2-YDWC（自
  B2-QT 按机构前缀 分出）。两块 unclaimed 待认领（11,893 药典条 +
  6 公告条 待类型化 另册 在案、1:1 起草 与 二读 未做；tz-ydwc-01
  1 条 已 1:1 起草 随 B2 族口径 在案）。登记册 72→74 块 / done 72 /
  unclaimed 2；块恒等式 20,731 不破、doc 恒等 2,069 件 不重不漏、
  文体族口径 A 89 / B 1,953 / HIST 3 / HIST2 24 随动 齐；负控制 四例
  沿用 全检出；复跑 幂等（输入 不变 产物 字节 不变）。
- ② logic 随动：check_logic_family 全新跑 2069 件 语料 复现 248 件
  发现（103→248，复跑 字节恒等 自稳）；+145 件（引文环 24 全部 药典
  四位码 内部 互引、数值矛盾 3 药典、定义冲突 118 中药典 99 + 旧
  19）。二读 三波 103 行 恒等 不破；145 件 待二读 如实 另册登记
  checks/logic-second-read-pending.jsonl（复核人 未署名——登记 非
  裁决），不补假裁决；第十段 并集恒等 扩 两段口径（103+145=248）+
  另册行合法性 + 负控制 沿用 增例 二枚；脚本 make_logic_pending_ledger.py
  幂等。失配 挂账：178 语料 新定义簇 令 CONF id 全段 重排，80 行 裁决
  finding 文本 失配（175 先例 再失配），挂账 待 对账 重裁 不补裁，台账
  钉 result 续记_item186 段（实算 恒等 门禁 校验）。CORRECTIONS C-029、
  report-10 续记 并案。
- 门禁：check_rules_registry / check_drug_corpus 双绿；check_rules_typing /
  check_monitoring / check_procedural / check_guide_lint / check_bilingual
  零回归；三 lint 回归例 + 双语 门禁 全绿。语料 / rules.jsonl 零扰动
  （registry 与 台账 层 销项，B7/B2-YDWC 新块 0 新增 rules）。
- 剩余 挂账：80 行 CONF 失配 对账 重裁（175 方法 80 行 49 簇）；
  145 件 待二读；B7 / B2-YDWC 两块 待认领（11,899 条 待类型化 沿
  178 挂账 不动）。双推 github+gitea 不开 PR。

## 阶段进展 · 药典残留 2 处 补采批（2026-12-18，item 193，分支 phase-pharmacopoeia-backfill）

- 背景：药典 缺口 台账 残留 2 处——① 2025年版 2025年 颁布 公告 2 件 未 齐
  （29号 在档 tz-ydwc-01 而 32号 实施 仅 分中心 转载件 在档）；② 2015年版
  一/二/三部 正文 未采（官网 下架，item 178 探查 无 官方 电子稿 通道）。
- ① 公告 2 件 齐：front-api 通道 逐路 探实 无 公告 节点（indexBooks 4 部
  与 6,337 条 目录 条目 零 命中、构建顺序v1 entry docid code 500、
  directoryTree/announcements/noticeList 等 404）——公告 走 官网 取源。
  29号 即 在档 tz-ydwc-01 核验 销项（正文 与 nmpa 官网 原件 恒等 核验 过，
  残次 门户 文本 如实 保留 零扰动）；32号 新采 1 件 tz-ydwc-08（nmpa 官网
  实采，BrowserOS neo 反爬 绕行，十一条 1,651 字符 完整）。公告 引法 5 条
  入 xrefs 全 resolved。
- ② 2015年版 正文 4 部 入库：GitHub yijieshi/ChP-2015-Scrapy-Spider 转录
  实采 5,673 条（yaobiaozhun.com 死站 存档 转录），目标 一/二/三部 3 件 之外
  四部 随批 第 4 件 入库（采到即入库 纪律；四位码 引法 因 四部 在档 而
  可指）。双源核对 过：67号 公告 官方 目录 附件 本批 nmpa 官网 附采 解析
  四位码 码表 311 条 逐名 对账（一部 2,158 全数 1:1；二部 53 全角/半角
  异体 归一 全数 对应；三部 1 简称 vs 全称；四部 通则 3 异名 补码 + 19
  指导原则 可稽）+ 2025 电子稿 恒等 抽验 4,717 对 匹配。截断/空文 40 条
  如实 保留（益血生胶囊 空文 标题 兜底；2020 镜像 可稽 22 条 未 混版 补录）。
  缺口 如实 在案：卷首/索引 未采；三部 通则 167 条 目录 未列 而 正文 在档；
  增补本 品种 正文 未采。
- 数字：documents 2,069→2,074 / articles 32,637→38,311 / xrefs 64,575→
  90,548（净 +25,973；四位码 引法 25,965 行 实指 25,789 悬空 176 去重 后 计）/
  rules 20,731 零扰动 / matters 70 不动；level 药典 8→12、直属单位文件
  633→634；待类型化 另册 typing-untyped-dump-backfill193.jsonl 5,674 行。
  恒等式 重钉 按 `\n` 数（沿 178 口径）。
- 随动：登记册 B7-YDWC 8→12 件 17,566 条 / B2-YDWC 7→8 件 7 条 待类型化
  待认领，块恒等式 不破，文体族 A 89 / B 1,958 / HIST 3 / HIST2 24；
  logic 机检 随动 findings 248→704 件（+456 全部 2015 语料 随动 互引 环 等），
  待二读 另册 145→601 行 波次 193 分记 与 186 并排，并集恒等 103+601=704 过；
  监测 2015 版次 in_corpus partial→true 正文 4 部 入链、tz-ydwc-08 入链；
  台账 基线 重算 新旧 并排 链 续记（2,069 挂账 入 C-030 段，S001 1,664→1,673
  待采 1,207→1,382 悬空 如实，S002 208 恒等）。
- 门禁：check_drug_corpus / check_rules_registry / check_monitoring 三绿 +
  负控制 沿用 全检出；check_drug_lean 2,074 件 × 3 定理 全证 绿；三 lint
  回归例 + 双语 门禁 零回归。CORRECTIONS C-030 在案。
- 剩余 挂账：456 件 待二读 波次 193 另册 在案；40 截断 22 条 可稽 未 混版
  补录；2015/2025 增补本 品种 正文 未采；2015 卷首 未采；B7/B2-YDWC 两块
  待认领。双推 github+gitea 不开 PR。

## 阶段进展 · logic 二读 161 件 收尾（2026-12-19，item 291，分支 phase-logic-read2-close）

- 挂账「161 件 logic 待二读」收尾销项：56 件 246 波（① 批 defs 重排 致
  失配 挂账，175/143 波 发现的 193 态内容）+ 105 件 186 波（引文环 24 +
  数值矛盾 3 + 定义冲突 78）异上下文复读裁决——复核人 pi/Claude dispatch
  worker（非 186/246 起草系谱），逐簇 实核 条文原文 + 判据对照：
  right 67 / wrong 94 / unsure 0，错率 58.4% 超 50% 止损线，沿 193 波
  教训 先怀疑机检，止损报数 不停摆。
- 裁决 明细：引文环 24 件 皆 right——自引 7 件 xrefs 现态 解析 回 本文
  自指（沿 193 波 真自引 判例）、引用环 17 件 现态 逐跳 复核 闭合（四位码
  通则 互引 真环，沿 首跑 判例），186 波 快照 早于 193 引法 重钉 而 现态
  复现，非 193 波 自引 伪影 同类；数值矛盾 3 件 异主语异量 盲区 误报
  wrong（沿 193 波 S031/S032 同文 异采集 判例）；定义冲突 134 件 28 簇：
  真异文 11 簇 43 件 right（对检测限而言 / 国家生物参考品 / 国家生物标准品 /
  制剂的规格 / 以上时 / 一二三级靶向 / 加盟·直营门店 沿 ① 批 / 标注项下），
  机检捕获 伪影 17 簇 91 件 wrong（OCR 形近/异体字/全半角/尾点 转录差 71 件
  + 截断候补/条款附加 20 件）。
- 随动：161 件 销项落盘 checks/logic-second-read5.jsonl；待二读 另册
  161→0 行（make_logic_pending_ledger 随动 五份 sr files 复跑 幂等）；
  门禁 第十段 二读 文件列表 扩为 五份 82+4+17+440+161=704 行二读 + 0 行
  待二读 ＝ 704 件 findings 并集恒等（两段口径 恒立 第二段 归零），负控制
  沿用；台账 续记_item291、判据文档 续记、对账报告 续记 并案。语料 /
  rules.jsonl 零扰动（纯 checks 层 销项）。二读脚本 second_read291_wave.py。
- 门禁：check_drug_corpus 语料段 全绿（manifest 恒等 + 第十段 704 行
  并集恒等）；Lean 门禁 4060/4065 在证 挂账——三 worker 同机 抢 CPU
  两轮 3600s 超时（语料 恒等 不由 Lean 尾行 扛），剩 Gz849442 重模块
  单写者 在证（孤儿 重复 证明 已杀）+ root 收尾，挂账 待 lake 完
  复跑 盖章（二轮 缓存 秒级）；check_rules_registry / check_rules_typing /
  check_monitoring / check_procedural / check_guide_lint / check_bilingual
  零回归；三 lint 回归例 全绿；gofmt / build / vet / test / node --check /
  desktop 双 build 全绿。
- 剩余 挂账：161 件 待二读 就此 收口（全库 704 件 二读 覆盖 704/704）；
  Lean 门禁 尾行 超时 挂账（4060/4065 在证，Gz849442 重模块 待 lake 完
  复跑 盖章）；沿 193 批 挂账 不动——40 截断 22 条 可稽 未混版 补录；
  2015/2025 增补本 品种 正文 未采；2015 卷首 未采；B7/B2-YDWC 两块
  待认领；193 批 circular 通道快照失配 393 件 如实记 不动；语义盲区
  待 rules 层 建表。双推 github+gitea 不开 PR。
## 阶段进展 · 待类型化批类型化（2026-12-24，item 247，分支 phase-rules-typing-backfill）

- 背景：登记册 74 块中 2 块 unclaimed 待认领——B7-YDWC 药典 12 件 17,566 条
  （item 178 三缺口取源 8 件 + item 193 补采 2015 年版 4 件）与 B2-YDWC 药典委
  公告 8 件（tz-ydwc-01 已 1:1 起草 在 B 层 12,802 口径内；新采 7 条 待类型化）。
- 起草（沿 116/155 先例·文体族模式 + LLM 判读表）：B7 药典·法定标准 独立成族
  （B7_DEF_ADD 本品为/系 定义段、B7_OBL 应符合/需符合 课予、B7_OBL_YING 应…
  课予 沿 B4 先例；罚则/许可 不入族）；修一轮 如实记录——首轮二读 5 行 许可
  抽样 4 误中 1 改判义务（方可使用 系 试剂/仪器 保存老化时限操作时序、可用于
  系 方法适用性 描述，非发证/经批准 授予形态），许可 模式 移出 B7 族后 重抽样
  全量复跑 收口。B2-YDWC 沿 B2 族口径，发布/增补本 公告 4 条 手工判读 非规则·SX
  追加 判读表 B。LLM 判读表 B7 319 条 另册（理由键 QY/PZ/JS/DX），无信号 750→
  319（应…课予 补强 870+239 命中 与 技术课予 类 销项）。17,573 条 1:1 续写
  rules.jsonl（续写不重写，首 20,731 行 字节恒等 核验 过）。
- 二读：异上下文复核人 opencode/Qwen4-35B-A3B（沿 155 复核人系谱；8 行 空回
  降级 opencode/deepseek-v4.1-flash-free 如实 记录），B7-YDWC 分层抽样 120 行 +
  B2-YDWC 8 件 全量复核 8 行（10b 全量先例），seed 20261224 可复现。行级字段
  错率 总体 12.5%（16/128）：B7 13.3% / B2 0.0%，低于 16.05% 止损线；成本线
  未触发（B7 120 行 ≪ 8,783 行 半标）。分歧 14（定义→义务 11 / 义务→非规则 3）
  机器稿保留、复核并排在案。错率台账 六波 并排续记 不合并（32.9 / 50.0 / 70.6 /
  5.8 / 9.1 / 12.5）。
- 数字：rules.jsonl 20,731→38,304（分账 现行 19,527 + 修法史第二批 1,204 +
  待类型化批 17,573【B7 17,566 + B2-YDWC 7】）；类型合计 义务 16,578 / 定义
  672 / 非规则 323（许可 0 / 罚则 0 如实：药典 无 授予语境 与 罚则章）；
  起草来源 规则模式 17,250 / LLM 起草 323。documents 2,074 件 / articles 38,311
  恒等 不破（7 条 挂账销项批 另册 不在本批）；登记册 74 块 全 done /
  unclaimed 0，两块 FIFO 认领 销项（order 4/5，复核人≠起草者）。
- 门禁：check_rules_typing 新 §12 段（1:1/判读表 对账/覆盖度 复算/行序 键控/
  report-14 并排 与 止损线/负控制 沿用）+ check_rules_registry 待类型化批 段
  （块合计 与 result 对账 / 块外 悬空 / 认领 在案 / 台账 ≥ 六波 / 负控制 增例
  二枚）双绿；生成脚本 四枚 幂等 复跑 字节恒等 核验 过；go 三件套 /
  node --check / 桌面 双构建 / 三 lint 回归例 / 双语 / monitoring /
  procedural 全绿；check_drug_corpus 语料 本体 绿（2074 docs / 38311
  articles / 90548 xrefs 恒等 与 序 全绿），Lean 串跑 未 收口 如实 挂账：
  四 worktree 争用（load 510/12 核）下 首/二轮 lake 撞 3600s 上限、
  check-only 撞 120s 上限（静机 上 193 能过）；三轮 后 olean 缓存
  2,030/2,031，Sjbj03 已证 在案，Gz849442b3ec21 孤儿 续证 中（11.6
  CPU 分 在烧），收口 后 补跑 check_drug_corpus 一轮 报数 随动。
- 剩余 挂账：7 条 挂账销项批（item 170 另册）仍 另册；logic 待二读 456 件
  波次 193 另册 不动；B7 块 verified 升格 待 全量复核 议题。双推
  github+gitea 不开 PR。

- logic 机检 对照 如实 挂账（不随动 本批）：本批 输入 四文件（documents/
  articles/xrefs/matters）字节 零 扰动，逻辑 台账 恒等 704 件 保持 193 在案
  口径（二读 103 + 待二读 另册 601 并集 恒等 不破）。对照 复跑（全新跑 语义）
  实算 findings 232 件（环 30 / 冲突 176 / 矛盾 14 / 缺口 6 / 不可能 6）与 704
  差 472 件——大头 系 2015-4 自引 观察 行 390 与 定义冲突 82 的 断点 残数 在
  全新跑 下 未 再现（沿 151 复跑 86→149 膨胀 先例 的 镜像：彼波 残数 膨胀、
  此波 残数 未 再现）；对照 复跑 并 重置 了 本地 断点 暂存（该暂存 不在 git）。
  处置：findings/stats 恢复 193 在案 704 口径，472 件 差异 挂账 此段 如实
  记录 不 补 裁决；次波 logic 随动（语料 扩量 波）时 以 全新跑 对账 一并
  处置 失配 挂账 台账 续记。
## 阶段进展 · 取源收尾批（2026-12-17，item 292，分支 phase-source-close）

- 背景：取源收尾批 四 子项——① 40 截断 条 销项；② 2015 卷首 采补；
  ③ 2015/2025 增补本 品种 正文 取源；④ 201 修订版 前驱 取源。
- ① 截断 40 条 销项 10 补录 30 残留 升级：40 条 实 分解 为 四部 辅料
  见二部 品种 正文 互引 19 条（转录 设计 非 截断）+ 目录 页 2 + 空文
  1 + 品名 截断 19。品名 截断 19 中 10 条 2020 镜像 可稽 精确 锚
  （六甲蜜胺 片/胶囊、盐酸纳美芬 注射液、硝普钠 注射用硝普钠、
  注射用硫酸普拉睾酮钠、氯贝丁酯、硼砂——全 二部 品种，未 混版 补录
  在位 文本 重写）；余 9 条 镜像 不可锚 如实 记 残留 升级。
- ② 2015 卷首 采不到 残留 升级：2015 年版 无 专档 源（2020 镜像 卷首
  属 2020 混版 禁；官网 下架 无 官方 电子稿 通道）——采不到 如实 记。
- ③ 增补本 品种 正文 双轨 镜像 取源 入库 2 件 1,437 条：2015 第一增补本
  1,203 品种（2015 一/二部 在 而 2020 一/二部 不在 双验 1,742,225 字符）
  + 2020 第一增补本 234 品种（2025 在 而 2020 一/二部 不在 416,630 字符）
  = 1,437 条 新采 无 重复 品名（ydwc-2015-supp1 / ydwc-2020-supp1，
  恒等 按 \n 计，level 药典）。2018年第41号 增补本 公告 在档 为 参照 锚。
  目录 附件 未 采 如实 记 残留（gap 在案）。
- ④ 201 修订版 前驱 采不到 残留 升级：201 条 predecessor_unknown 关系
  经 官网 寻源 无 公开 电子稿 通道——采不到 如实 记。
- 数字：documents 2,074→2,076 / articles 38,311→39,748 / xrefs 90,548
  恒等（增补本 引法 随 B7 待类型化 另册 不 入 rules）/ rules 20,731 零扰动 /
  matters 70 不动；level 药典 12→14；待类型化 另册
  typing-untyped-dump-source-close292.jsonl 1,437 行。
- 随动：登记册 B7-YDWC 12→14 件 19,003 条 / B2-YDWC 8 件 7 条 不变，
  块恒等式 不破，文体族 A 89 / B 1,958 / HIST 3 / HIST2 24；
  logic 机检 随动 findings 704→314 件（环 缩——增补本 入库 + 截断 补录
  令 互引环 重排，二读4 的 440 行 中 390 行 CIRC 裁决 对象 随 环 缩 永久
  消失——沿 175/246 先例 不 补假裁决，result 台账 续记_item292 段 声明
  失配 390 行 已 对账（裁决 在案 对象 已 换 389 wrong + 1 right），并集
  恒等 改为 sr_in 153 + pend 161 = 314 过；监测 2015 版次 增补本 入链、
  guideline 690 件 1:1 不破；台账 基线 重算 新旧 并排 链 续记
  （2,074 挂账 入 C-031 段，shards 2074→2076，S001 1,673 恒等 待采 1,382
  恒等 S002 208 恒等）。
- 门禁：check_drug_corpus / check_rules_registry / check_monitoring 三绿 +
  负控制 沿用 全检出；check_drug_lean 2,076 件 × 3 定理 全证 绿；三 lint
  回归例 + 双语 门禁 零回归。CORRECTIONS C-031 在案。
- 剩余 挂账：40 截断 余 30 条 再 寻源 残留 升级（互引 19 / 目录 2 / 空文 1 /
  不可锚 9 品名）；2015 卷首 无 专档 源 残留 升级；201 修订版 前驱 无档
  残留 升级；161 件 待二读 另册 在案；B7/B2-YDWC 两块 19,003 + 7 条
  待类型化 待认领。双推 github+gitea 不开 PR。
## 阶段进展 · 880 待采分族处置批（2026-12-17，item 293，分支 phase-backlog-families）

- 背景：待采台账 1,382 处（880 口径 出自 item 94 C-012 挂账 169 法 880 处 如实
  记台账 不硬凑）。划界 292（phase-source-close）在 2015 截断/卷首/增补本/201 条
  无档 四块 领地——本批 避开，撞 manifest 恒等 则 292 交者 重钉。
- 分族（scripts/make_backlog_families.py 只读 分族器 → checks/backlog-families.json
  恒等 1,382）：A 挂账主体 745 处/58 法、B 修法史 134 处/1 法（292 划界 不碰）、
  C 实名 非省级 167 处/56 法、D 省级 后加 158 处/76 法（880 台账 外 并册 不采）、
  E 四位码 176 处/1 法（292 划界 不碰）、F backscan 2 处/1 法。
- 逐族 处置（scripts/collect_backlog293.py → checks/batch-ledger293.json）：
  采 22 法 1,256 条（flk 9 法：互联网信息服务管理办法 等 官方 docx 通道；官网
  13 法：企业投资项目核准和备案管理办法 等，文号/令号/施行日期 双源 核对 在案
  OFFICIAL_SOURCES 表；取件 一律 curl 防 chunked 截断；注册消防工程师管理规定
  mem.gov.cn 页 未闭合 script 吞 正文 修复后 81 处 第X条 全出）；语料内同名闭合
  3 法 4 处；复用 并册 4 法 20 处（异名 同源 归一 基底名 不重采）；豁免 28 法
  （CERT_EXEMPT 在案）；残留 56 法 129 处 如实 记台账（宗教事务 办法 sara 官网
  附件 404 云防护 页 正文 未 在档，不 硬闭）。
- 数字：documents 2,074→2,096 / articles 38,311→39,567 / xrefs 90,548 恒等
  （闭合 617 处 归属 重写：external 1,391→774 / internal 89,157→89,774）/ rules
  20,731 零扰动；level 法律 47→50 / 行政法规 29→32 / 部门规章 43→56；待类型化
  另册 typing-untyped-dump-backlog293.jsonl 1,256 行 在案（沿 178/193 先例 不 入
  rules 1:1，1:1 起草 未做 如实 记 缺口）。
- 随动：登记册 归族 89→111 件 入 既有 块，74 块 恒等式 不破，done 72 /
  unclaimed 2 不变；A 层 类型化 圈定 89 件 口径 不破（BACKLOG293_UNTYPED_IDS
  另册 圈定外 沿 112 先例）；台账 基线 重算 新旧 并排 续记（待采 1,382→765 /
  S002 208→261 为 闭合目标 条文级 待核 入册 / 待采 索引 423→360 / 分片
  2,074→2,096）；formalisation sources 2,037→2,059 逐件 映射；双语 spec 五锚 与
  lint-spec 四锚 字节 随动 重钉；split_identity 扩 articles 39,567 另册 四批 并案；
  指南 lint 口径 钉死 三项 随动 重钉（g3 45→96 闭 后 实指 新采 文档 条号 部分
  悬空 如实 计 / g4 41→42 / g10 5,459→6,072 归属族 分母 扩），台账 PASS 重生成。
- 门禁：check_rules_typing / check_rules_registry / check_monitoring /
  check_procedural / check_bilingual / check_guide_lint 六绿 负控制 沿用 全检出；
  check_drug_corpus 复算 恒等 全绿（OK 2096 docs）+ 回归门/Lean 段 见 提交 报数。

## 阶段进展 · US 法域整合收口：COMPS 联邦法律 + FR 行政命令（2026-12-28）

- 分支 `usa-comps-fr-integration`（只留分支，owner 放行前不推 main）；
  数据仓 OpenLawData main 直提（与 12-01 ECFR 落地同式）。
- 实核订正（docs/sources-us.md §6）：COMPS 一包 = 一部 Public Law 编纂
  文本（非 U.S. Code 按 title）；2011 起 FR 年度 zip 不再进 sitemap 树。
- 实跑：COMPS 留证 1,118 包 / 533,623,481 字节（1 包 404 挂账）→ 入库
  **1,094 法 / 49,744 条**（联邦法律，全 pending；挂账 24：跨包撞号 14 /
  无现代节构 9 / 无日期 1；同号节 51 法 2,822 块并入并披露）；FR 2024–2026
  年度 zip 435,475,503 字节 → 入库 **330 令 / 330 条**（行政命令，全
  pending；挂账 3：同号修订 1 / Decision 类 2）。两通道幂等复跑 0 新增。
- 实现：`parse/comps.go`、`parse/frpres.go`（含 EXECORD 原文字节切片）、
  `ingest/compsimport.go`、`ingest/frimport.go`、
  `ingest.RunFRAnnualEvidenceYears`（-fr-years 分批）；CLI
  `openlaw-us -ingest-comps / -ingest-fr-eo`；usPackageMaxBytes 256→512MB。
- 挂账：FR 2000–2023 年度 zip（≈2.9GB）、COMPS-9543 重跑、EO 节级拆分、
  PPP 8 卷、USCODE 旁路、eCFR API 条款确认。
- 门禁：gofmt / build / vet / go test ./... 全绿；desktop 双构建绿；
  四 lint 门禁绿；新增测试 7 个（离线夹具）。

## item 495 小尾巴清零批（2026-12-30，C-033，分支 phase-tail-clear）

- ① 292 ① 余 30 截断 销项：9 品名 截断 全销——5 条 2025 官方 镜像 补录 +
  4 条 蒲标网 同源 上游 补全（益血生胶囊/盐酸氮卓斯汀 原料药/片/鼻喷雾剂，
  转录源 yaobiaozhun 与 蒲标网 ouryao 同 id 空间 上游 完整 文本）。目录 2 条
  残留 升级 记档；互引 19 条 抽 3 复核 记档。
- ② 2015 卷首 残留 升级 记档（flk 无 药典 / 国务院公报 DNS 不通）。
- ③ 201 修订版 前驱 试采：医疗器械监督管理条例 2017 修订 本 入册 修法史 层
  （flk 官方 docx 80 条 14,131 字符）；2000/2014 本 残留 升级 记档。
- ④ 增补本 目录附件 2 件 采到 入库（41 号 .doc / 126 号 .pdf 官网 直链 实采）。
- ⑤ 9 件 外挂账 入 checks/backlog-ledger.json 台账（来源/渠道/状态 三列）。
- ⑥ 7 件 待二读 裁决 归档 + 续裁 3 件 同族 行（全 wrong）。
- 恒等 随动 重钉：documents 2,098→2,101 / articles 41,004→41,086 / xrefs
  90,548 恒等 / rules 38,304 行 恒等。CORRECTIONS C-033 在案。

## 阶段进展 · 472 断点残数对账收口（2026-12-30，item 496，分支 496-breakpoint-residual-reconcile）

- 背景：247 波挂账——逻辑检查在文件态 704 件 findings、fresh 语义对照复跑
  只得 232 件，472 件断点残数（含 2015-4 自引观察行 390）未再现，沿 151
  先例挂到语料扩量波；292/293 已两波扩量（语料现态 2,098 件 / 41,004 条），
  本棒对账收口。划界：只动 checks/ 逻辑对账件与另册（495 动 corpus 取源与
  manifest）；CHANGELOG 冲突按并集解、编号顺延（495 占 C-033，本棒 C-034）。
- 现态 fresh 复跑：check_logic_family --fresh 实算 321 件（环 30 / 冲突 263 /
  矛盾 16 / 缺口 6 / 不可能 6），与仓内 findings 字节恒等（自稳核验）。
- 472 逐件三态对账（产物 checks/logic-residual-reconcile472.json，
  scripts/reconcile_residual472.py 可复跑 幂等 字节恒等 核验 过）：
  - 自引观察 390 行 全数 已闭合：704 在案 circular 420 行 中 401 行 系
    自引观察 断点暂存 累积 行（159 唯一引用、含重复行），193 波 已记 393 件
    伪影 系 快照态 产物；现态 xrefs 逐件 实核 151 引用 皆 无 自环（条文
    全 在案），fresh 自引观察 8 件 全数 再现；292 波 已声明 390 行 裁决对象
    已 换 在案。
  - 定义冲突 82 件 残数位：247 波 复跑 漏算 系 其 断点暂存 事故（暂存 不在
    git、复跑 产出 未入 git——247 自己 登记 了 这一点）；247 态语料 LFS 重构
    复跑 实得 314 件，704 的 258 件 CONF 全数 再现（id+文本 字节恒等）。
    现态 258 件 全量 实核：247 件 full-signature 再现（已闭合 于 再现）+
    11 件 文本漂移 失配 逐件 点名 续记 不硬裁（及时改正 5→6 处 / 裁量权
    4处3种→5处4种 / 裁量基准 2→3 处——底层 冲突 现态 仍被 fresh 捕获，
    统计 随 292/293 扩量 漂移，沿 292/293 先例 裁决在案 对象已换 不硬裁）。
  - 真残数 0 件：472 逐件 实核 无 一 件 满足「文本未变 且 问题真 且 fresh
    未捕获」——另册 待二读 无新增（保持 293 波 7 行），沿 151 先例 异上下文
    裁 待 未来 真残数。
  - 恒等 三档 双账 并排 不覆盖（CORRECTIONS 纪律）：① 247 挂账在案
    704 = 232 + 472；② 现态 实算 704 = 300 再现 + 404 未再现（404 = 393
    自引 伪影 + 11 CONF 漂移；现态 侧 321 = 300 对应 + 21 新发现：3 环 +
    16 冲突 + 2 矛盾）；③ 472 分解 已闭合 461 + 失配 11 + 真残数 0 = 472
    （保守端 报数；δ = 82∩11 交集 不可 从 git 复原，已闭合 472−δ / 失配 δ /
    真残数 0 恒，δ∈[0,11] 如实 记 区间）。
- 归因更正 续记：292 波 环缩 归因「增补本 入库+截断 补录 令 互引环 重排」
  与 实核 不符——247 态 语料 完整 fresh 复跑 环 已 30 件（自环 8 件 与 现态
  恒等），390 自引 残数行 的 消失 早于 292 语料 变化，系 193 波 已记 的
  快照态 伪影；新旧 归因 并排 如实 续记 不改 旧账。
- 产物：checks/logic-residual-reconcile472.json（三态 账 472 件 逐件）；
  result 台账 续记_item496 段（失配 11 行 续记 声明）；对账脚本
  scripts/reconcile_residual472.py（离线 可复跑 幂等）；CORRECTIONS C-034。
- 门禁：check_drug_corpus 第十段 随动 扩 472 对账 节（台账 恒等三档 自洽 +
  result 段 对账 + 真残数 0 → 另册 无 496 系行 + 负控制 二枚）全绿，
  语料段 与 Lean 段 全绿（2,098 件 × 3 定理 全证）；语料 / rules / 另册 7 行
  零扰动（git status 可证）。双推 github+gitea 不开 PR。

## 阶段进展 · P4 联邦侧小尾巴清零（2026-12-31，item 497，分支 p4-federated-tail-cleanup）

- 对象：PPP 8 卷取源与入库 + COMPS 挂账 24 包逐包实核（主人 2026-01-11 批
  「要」第四档）；分支 base origin/main，不合 main 等放行；数据仓只推
  gitea，代码仓双远端。
- PPP 8 卷（2009–2016 Public Papers of the Presidents）：8 年度 zip 采证齐
  21,950,521 字节零失败（RunPPPEvidenceYears 主机根 /bulkdata/ 直取专用
  通道，实核 2008/2017 404、8 卷之外无卷、sitemapindex 0 字节症如实记）；
  16 册 5,775 文书逐份实核——一总统文书一法入库 5,664（effect_level
  总统文书＝schema v25 加法扩一级，法域推导 → US，nationalEffectLevels
  护栏；生效日 = item-date ISO 原文照录；全文即一节显式打标同 EO 口径；
  文书原文字节切片归档 xml/ 层；一律 pending），111 附录/索引类无日期
  如实上报（不猜）。例外条款机器确认 5,664 零例外（us-govinfo-ppp 通道
  登记，四判据逐件实核）；幂等复跑 imported 0 / skip_dup_db 5,664。
- COMPS 挂账 24 包逐包处置：8 法销账入库——无节构 7 包透传兜底全文
  （新通道：零编号 section 时逐透传块成篇，条号=来源标题照录，无题/重号
  显式打标）+ 77777777 替代制定日（包内脚注 4 处一致 1944-07-01，
  1,212 篇入库，披露照录）；17683 导文壳入库 pending（govinfo 空壳仅
  导文一段，正文源缺挂账待补件复跑）；18092 真重复销账（与 10429 字节差
  仅 fileId/processedDate 两行）；15 包同号异文本定档（9 法：SSA 六卷、
  多 title 分篇、10406/5107 同公法异卷而孪生 13661/10282 已入库——
  留证在案不造第二版本，待人工裁决版本链）。COMPS-9543 复测仍 404 定档
  服务器缺件。
- 恒等式重算：COMPS 1,118 留证 = 1,102 法 + 1 真重复 + 15 定档（联邦法律
  1,094→1,102 / 条文 49,744→51,016）；PPP 8 卷 = 5,775 文书 = 5,664 实入 +
  111 无日期挂账；FR 1,297 令零扰动。机器确认累计：例外条款新确认 5,671
  （PPP 5,664 + COMPS 7；17683 例外 pending 人工）。
- 新机制：parse 透传块兜底 + 替代制定日通道 + PPPBookSlices 原文切片器；
  parse/ppp.go、ingest/pppimport.go、RunPPPEvidenceYears；autoconfirm 登记
  us-govinfo-ppp；schema v24→v25 加法（十二步重建 law，迁移前自动备份，
  真实链路 1,094 法零扰动实测）；CLI -ingest-ppp / -collection PPP -bulk /
  -ppp-years。
- 门禁：gofmt / build / vet / go test ./... 全绿；desktop 双构建绿；
  四 lint 门禁绿；新增测试 9 个（PPP 解析 3、透传 2、替代日 1、PPP 入库
  1、v25 迁移 1，全离线夹具）。双推 origin+github 不开 PR；数据仓直提
  推 gitea。剩余挂账：COMPS 15 包同号异文本定档、17683 导文壳待补件、
  9543 服务器缺件、PPP 附录类 111 件、总统文书法源性分层待拍板。

## 阶段进展 · P4 版本链落地（2026-12-31，item 498，分支 p4-federated-tail-cleanup）

- 对象：主人 559 拍板选②建版本链——schema 加版本链 + 15 包同号异文本
  定档入账 + EO 同号重刊 3 例入账 + 18092 真重复不进链；边界：只做
  law/law_version 侧，不碰 546 那棒 EO 节级结构字段与派生层。
- schema v25→v26 加法式：law_version 加 `version_seq INTEGER`（NULL=
  未编序，仅版本链内法编 1..n）+ 索引 idx_version_law_seq；生效区间沿用
  既有 effective_date/expire_date 左闭右开（NULL=至现行），version_no
  唯一约束不动；upgradeToV26 双护栏（缺表跳过/列已存在跳过）+ 幂等重开。
  迁移零扰动验法照 v24→v25：TestMigrateV25ToV26 构造 v25 形态库验列
  存在、存量行 NULL、计数与区间恒等、编序可写可查、幂等重开。
- 检索侧：LawVersions/LawVersionDetail 时间线带 version_seq（0=未编序
  如实不伪装），前端 seq-badge 仅编序法显示；按生效日（时间线区间）与按
  最新版本（BrowseArticles effective_date 降序取首）双出口已就绪。
- COMPS 15 定档包版本链入账（compsversion.go 独立文件不碰 546 派生层）：
  修订链=SSA 六卷（标题同源特判）链式闭合序 2–7 末卷至现行；并行篇=
  分篇/孪生异卷（标题异源）序 2 至现行区间重叠放行；真重复 18092 销账
  保持不进链；快照日依据①currentThrough 在库解出②processedDate 照录
  标注；干跑 13661 误伤修正（已入库本包先判 skip_dup_db 再撞号）；干跑
  逐包处置清单落盘 docs/reports/comps-versionchain-dryrun-2026-12-31.md。
- EO 同号重刊 3 例（frversion.go）：13526/13719/14388 刊期日异+签署日同
  → 重刊同文，序 1 闭合于重刊刊期日、序 2 生效=重刊日至现行，doc_id
  `_r2`，判据照录 provenance。
- 恒等式复算（实跑实测 2026-12-31）：COMPS 联邦法律 1,102 法不漂；条文
  51,016→51,355（+339 版本链新版本条文）；版本 1,102→1,117（+15 定档包）；
  EO 行政命令 1,297 令不漂。15 定档包全数入账（SSA 六卷修订链序 2–7 链式
  闭合末卷至现行；并行篇 9 法序 2 至现行；真重复 18092 销账不进链）；EO
  3 例重刊入账（序 1 闭合于重刊刊期日、序 2 至现行）。108_199 首跑
  SQLITE_BUSY（546 WAL 未 checkpoint）checkpoint 后重试入账，如实记。
- 门禁：gofmt / build / vet / go test ./... 全绿；desktop 双构建绿；四
  lint 门禁绿；新增测试 5 个（修订链/并行篇/真重复/干跑判据/EO 重刊，
  全离线夹具）。双推 origin+github 不开 PR；数据仓直提推 gitea。

## 2026-12-31 P3 子工作树（USCODE 旁路 + 节级拆分，task_14cb0f225914）

- 实跑：EO 节级拆分 1,300 = 1,234 重建 + 64 不可拆保持全文 + 2 重刊第二份
  SkipAlreadySplit；行政命令条文 1,297 全文 → 8,937 条实库（①重建
  8,871=节 7,637+序言 1,234 ②保持全文 63 ③重刊第二份 3；实跑度量
  8,885 含 14 条重计重叠，逐笔对账 OpenLawData/reports/
  eo-article-count-reconciliation-20261231.md）；恒等自检 0 失；
  auto-confirm 后 1,300 令全 confirmed（复核记录 1,300 行）。
- 事故账：dropSameDayDoc 外键缺口（775 法半态）+ 与 P4 版本链批并发撞锁
  （14075）+ 14388 序 1 区间重叠——修复后复跑收敛，回归例钉住。
- USCODE 旁路：releasepoint 全量 XML 留证 + 抽样 33 法 41 title 92 对；
  分型演化 45 文本差 → 6（脚本三类缺陷修正，真文本差抽样内 0 例）。
- 挂账：27 份非 EO 总统文书四方案已提待拍板；14388 版本链由 P4 落地。
- 门禁全绿；代码仓 735125f 双推，数据仓 1b0ce54132 直提 gitea。

## 2027-01-01 item 584：FR 总统文书 27 份归档执行（拍板方案①）＋续裁②③④收口

- 三分层落地：14 有编号归「总统文书」档（独立通道 us-govinfo-fr-presdocs）
  ＋ 9 无编号按公布日＋序位显式打标 ＋ 4 真 EO 归 EO 通道；恒等
  27＝14＋9＋4 逐份恰一态闭合（报告 OpenLawData/reports/
  fr-presdoc-archive-20270101.json）。
- 文书类型分层：dict_doc_form 加法登记 US-MO/US-PROCL/US-PDET/US-NDOC
  （词表种子幂等）；EO 层存量回填 US-EO 1,295 件；通道登记册增
  us-govinfo-fr-presdocs，fr 通道增派生形态 fr-us-ident-relaxed。
- 恒等表（写死一处，2027-01-01 协调人续裁后口径）：
  - **546 棒口径**：1,327 EXECORD ＝ 1,300 库内（1,297 签署本＋3 同号
    重刊）＋ 27 未成令——这里的 27 是未成令 EXECORD 计数；
  - **584 棒口径**：27 份未成令的归档分账 ＝ 14 归档 ＋ 9 打标 ＋ 4 变体。
    4 变体逐份：13739（缺 of，放宽解析入库 us_fr_eo13739）；**13494×2**
    （两 EXECORD：目录行＋首刊签署本，归一挂账：拍板 2027-01-01 定档
    挂账 skip_no_date 不硬判，续裁③ 刊期日回退入库不取如实记）；13516 更正件（同号版本链 us_fr_eo13516_r2）；
    13523 更正件（**别名子项**：13523 系 15323 误印号，同一份文书印错号
    非新文书，不另立法只挂别名，判据：误印号、与 15323 同文、来源同一份
    EXECORD；更正件挂 us_fr_eo15323 版本 2）。
  - 两棒报告的 27 不再指同一件事的两种写法：一为未成令 EXECORD 计数，
    一为归档分账。
- 续裁②③④落地（2027-01-01，经拍板追记收敛）：② 13523 保别名不另立法；
  ③ 13494 引文检查前置订正保留（首刊签署本不误挂版本链），但入库判例
  依拍板＝挂账 skip_no_date 定档 EO 通道（方案①拍板原文明说，不硬判；
  续裁③ 刊期日回退入库不取）；④ 4 布告
  （9198/9215/9216/9527）刊期日照录不标推断，订正复跑销标重建后转
  机器确认（四件所引皆为首刊签署日/首刊刊期日，与本件生效日不同角色，
  无冲突，不保 pending）。节级拆分护栏同步认放宽形态全文件（13494/13739
  不误报 failed）。度量修 546 搭棒 cherry-pick 至本分支（d7f2a97）。
- 实库收口（2027-01-01 拍板后复跑实核）：27 份逐份恰一态（imported 24＋版本链 2
  ＋别名 1，挂账 1 零失败）；机器确认 26 份文书全部 confirmed（4 布告照录
  判例入机器确认；4 例外之一为既有 COMPS 挂账 us_comps_pl118_82，非本棒）。
  件数对账：总统文书档 5,664→5,687（+23 全部 confirmed）；行政命令档
  1,297→1,298（+13739；13494 挂账无文书）；EO 条文 8,937→8,940（+13739/
  13516_r2/15323_r2 各 1，逐件可解释）；度量修新旧对照 8,885→8,937 已在
  d7f2a97 钉住。
- 代码仓分支 item-584-fr-presdoc-archive（自 p3-child-worktree 9af4df7），
  门禁全绿；数据仓入库提交推 gitea。
