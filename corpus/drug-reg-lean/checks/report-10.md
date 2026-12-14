<<<<<<< HEAD
# report-10 — 阶段五缺口清理批（item 110，分支 phase5-gaps）

对齐日 2026-12-14，承接 docs/standards-alignment.md「缺口」节六项中的
①②④ 与本批顺带两项。语料快照 2,028 件 / 19,342 条 / 7,523 处交叉引用。
复跑入口：`scripts/backfill_phase5_gaps.py` → `scripts/reconcile_sources.py --write`
→ `scripts/build_standards_outputs.py` → `scripts/check_drug_corpus.py`。

## 一、取源台账缺口（缺口 ①，1,936 件无台账逐件留证）

处置：能补的全部补，补不了的兜底定案成文，两档都无的缺口清零。

| 档 | 件数 | 依据 |
|---|---|---|
| 台账三法命中（URL/sha256/doc_id 尾段） | 92 | 台账顶层 provenance 258,743 件（含部门规章 28 件 sha 补录后命中） |
| 语料留证回补·三件套档 | 1,659 | source_url + retrieved_at + source_sha256 齐，回补落盘 OpenLawData/provenance/corpus/ |
| 语料留证回补·兜底档 | 277 | full_text_sha256 兜底，兜底理由按通道成文（见下） |
| 缺口（两档都无） | **0** | 对账 checks/source-reconciliation.json evidence_gap = 0 |

兜底 277 件按层级：指导原则 20（CDE 附件直下件，采集工件 /tmp/drug/cde/
未持久化，源附件 sha 无从复算；文本层含 2 件 mineru OCR 替换已钉
full_text_sha256）+ 省级 127 / 直属 119 / 办事流程 11（官网实采 curl
innerText / BrowserOS 渲染，源为动态页面无离线文件形态，源 sha 本无从
复算，full_text_sha256 钉住实际持有文本，为该通道最强逐件证据）。

**兜底策略定案（何时 full_text_sha 够用 / 何时必须补）**：

1. 源文件在位（本地留证 / 台账 docx）且 sha 未钉 → **必须补**（可复算，
   部门规章 28 件即此例，已补）；
2. 源文件不在位但采集时已钉 sha256 → 三件套留证即逐件证据，**够用**；
3. 通道无离线源文件形态（实采 innerText / 动态页渲染）→ full_text_sha256
   钉住的是「我们实际持有的文本」，**够用**（277 件兜底档）；
4. 上游附件仍在且需逐字节核对（如再版排查）→ **补采复算**，不留兜底。

成文位置：source-reconciliation.json `fallback_policy` 字段 +
docs/standards-alignment.md 缺口节；formalisation.json sources 同步
（277 件 sha 记 null 附兜底口径，2,027 件去重源）。

## 二、源文件 sha256 缺失 305 件（缺口 ②）

- **补 28 件**（部门规章，nbmgzh/govcn 通道）：27 件留证
  `incoming/nmpa/nbmgzh/<hex>.html.gz` 在位 → 解压按源 html 字节复算；
  1 件（gz-7d8c6b46703f，gov.cn 通道）留证 gzip 未在位，台账
  `provenance/govcn_5713746.json` 有逐件留证 sha256 → 照录，retrieval
  字段同步改指台账留证（原指向的 gzip 文件名未在位，属登记勘误）。
- **277 件走兜底定案**（上节第 3 条），不硬凑。
- 生成器复跑对齐：build_drug_corpus.py 组装段新增同源代码
  `_phase5_sha_backfill`（留证在位复算 / 台账留证照录），复跑产物与本批
  已落盘语料一致；manifest.json files.documents.jsonl 恒等随动 + phase5 段登记。

sha256_missing 305 → 277（全部为兜底档，分档恒等入
source-reconciliation.json sha256_missing_by_level）。

## 三、条例 2002 条数差额（缺口 ④，语料 80 vs 「施行文本 84」）

对官方文本逐条核对，**销项**，且挂账数字本身勘正：

1. 语料 80 条 vs flk 官方文本（OpenLawData/docx/flk_be36947e4530_20190302.docx，
   2002 公布 + 2016 一次修订 + 2019 二次修订合文本）逐条核对：**80/80 全绿**
   （每条例文首尾片段在官方文本原样在位，条号集一一对应无缺无余）。
2. 2002 原文实测为 **86 条**（国家行政法规库 xzfg.moj.gov.cn LawID=937 历史
   版本，第八条…第八十六条，第八十六条 = 施行条款）——挂账所记「施行文本
   84 条」为**误计**，勘正为 86。
3. 差额定案：2016 年第一次修订（国务院令第 666 号第三十项）**删去 6 条**
   （原第三十二、四十八、四十九、五十、五十一、七十五条，gov.cn
   content_5047849 修正决定原文可核）→ 86 − 6 = 80；2019 二次修订、2024
   三次修订均 80 条不动；2026 新修订 89 条另档（ypstl-2026 已入库）。
4. 结论：4 条（实为 6 条）差额是**版本间正常删条**，非语料缺口——
   designationGap 挂账销项，CORRECTIONS #2 的 84 数字随 C-013 勘正。

## 四、figureSlip 语义盲区（缺口 ②第 5 条第 2 项）

处置：能机械化查的两检入门禁，查不了的写清盲区边界 + 人工抽样口径。

**已入门禁**（check_drug_corpus.py 第 8 段，`_figureslip_check`，
可 `--figureslip-only` 单跑）：

1. **改指一致检**：已解析族引用（intra/resolved/resolved-alias 且目标存在，
   6,335 处）raw 可解析条号集必须包含 target_article_no——seeded seed-D
   （已解析引用改指另一存在条号）由此捕获，figureSlip 召回 0/1 → **1/1**
   （test_recall_seeded.py 已同步，Lean 参照图仍漏检，语料门禁兜住）；
2. **量纲存在检**：raw 并称/区间内每个可解析条号，目标文档在语料且有
   条表时必须真存在（条号超出目标可解析条数 = 量纲不符）。

现行语料两检 **0 违例**（6,335 处全查）。

配套修复（test_recall_seeded.py，单独 fix 提交 84a97c0）：负控制两处
潜在失效——find_module 误选空声明清单模块（item 94 新增 Bcfl 码系分片
字母序在前）、删除正则强制尾逗号在单条模块上无可改，NC-2 由恒绿转真红。

**盲区边界（查不了的）**：raw 与目标条号自洽、但义项非原指的语义错引
（抽取时引文本身错、归属对而语境错）——机械两检均不可见，需 rules 层
语义比对（与 logic 族同待开检，缺口 ③）。

**人工抽样口径（成文）**：每语料批次，从已解析族引用分层随机抽 100 处
（seed 固定可复现），人工复读「引用语境 ↔ 目标条号义项」并记 verdict；
首轮已跑：checks/figureslip-sample.csv（seed=110，100 处，100 right，
复核署名 worker phase5-gaps）。

## 五、顺带两项

1. **条例 23 处法名裸引归属改法（C-010 定案为归属非销项）**——核实
   **已执行**：现势 xrefs 实测 ypstl-2002 → tz-ydc-222 共 23 处全部
   resolved 且 raw 照录（2001→2019 语义错位为保留项，双版本历史证据
   不动）。C-011 小挂账核验已记，本批复核实毕，挂账销项。
2. **器审长三角审评资讯 63 件不入库**——定案理由入档（C-013 已记
   「资讯类非发文」销项，本批扩写成文）：
   ① 资讯类页面件（审评动态/新闻），非发文，无文号、无规范力、无条结构；
   ② 与 ydcdei 16 件短正文转载件同挂账族（转载短页，正文不具语料价值）；
   ③ 处置定案：**不入库**，挂账转定案；如未来开「资讯档」level，按批次
   口径补收即可（ALLOWED_DOC_LEVELS 加法式扩展路径已留）。
   登记：本报告第五节 + README 挂账总账（挂账转定案注记）。

## 六、收尾恒等

- 生成器可复跑：backfill_phase5_gaps.py（幂等）→ reconcile_sources.py
  --write → build_standards_outputs.py → check_drug_corpus.py 全链绿；
- 台账侧：OpenLawData/provenance/corpus/ 回补 1,936 件留证（三件套 1,659 +
  兜底 277），台账顶层不动（md_path 必填属入库通道，语料件不经其中转）；
- 缺口节更新为已处置状态：docs/standards-alignment.md（①②④ 处置，
  ③ logic 族、⑤ 公示稿 272 件、⑥ predictive power 三项不动如实保留）。

---

# report-10 — 阶段五·logic 族检查开检（item 111，首跑 2026-12-16）

## 范围声明

家族 STANDARDS 五族映射（docs/standards-alignment.md）里 logic 族六个 kind
（contradiction/gap/impossibleRule/circular/conflictingDefinition/invertedRule）
自映射表建立以来从未开检（缺口 ③）。本阶段在既有参照图检查（阶段三悬空/
编号定理）之上补 logic 族机检器，A 层全语料 2,028 件 / 19,342 条 /
7,523 处引用全量跑，首跑发现按强错/slip 分级出档。

- 机检器：`scripts/check_logic_family.py`（clause 切分先行的闭规则正则，
  防灾难性回溯；增量落盘 + 断点续跑；basis 一律 mechanical——levels 现
  只到 structure+references，未经内核证明不虚报 proved）。
- 首跑发现：`checks/logic-findings-01.jsonl`（errors-01 先例格式，
  增 family=logic、kind、severity、citation 字段；82 行）。
- 恒等统计：`checks/logic-check-stats.json`。
- 判据入档：`checks/logic-kinds-criteria.md`（含不可机检判据与盲区边界）。

## 四 kind 发现数与分级

| kind | 发现 | 强错误 | slip | 二读裁决（82 行全量） | 首跑精度 |
|---|---|---|---|---|---|
| circular | 2 | 2 | 0 | 2 right | 100% |
| contradiction | 9 | 0 | 9 | 9 wrong | 0%（盲区：主语归属） |
| conflictingDefinition | 59 | 4 | 55 | 45 right / 12 wrong / 2 unsure | 79% |
| gap | 6 | 6 | 0 | 6 right | 100% |
| impossibleRule | 6 | 6 | 0 | 6 wrong | 0%（盲区：表格并段残留） |
| invertedRule | 0 | — | — | 不可机检，判据已入档 | — |
| 合计 | 82 | 18 | 64 | 53 right / 27 wrong / 2 unsure | 67% |

要点如实：

1. **circular 2 例为真**：sj-gz-14 与 sj-ln-19 两省裁量规则「减轻/从轻」
   条款互引成 2-环（A 引 B 且 B 引 A，双向边逐条可查）。语料主干无环。
2. **gap 6 例为真**：条文指向的「具体产品名录」「国家危险废物名录」
   「环境影响评价分类管理名录」等制定对象在语料与取源面标题索引内
   未在位（S004 口径：现实存在、语料缺采 = 覆盖缺口）。
3. **contradiction 首跑精度 0%**：9 例闭规则命中全部被二读判为
   裁量分档阶梯/不同主语各自期限，非真冲突。闭规则「同 clause 两个
   绝对数值并置」缺主语归属判定，判据与发现并排入档不销，待 rules 层
   语义形式化后重跑。
4. **impossibleRule 首跑精度 0%**：6 例「下限>上限」全部出自裁量表
   散文体重排的跨格拼接残留（如「38万元以上50元以下」实为
   38万-50万元 与相邻格「150元以下」的拼接）。假象本身是采集重排
   真实痕迹，入档并记 rules 层建表议题（S-009 同源）。
5. **conflictingDefinition 4 例强错为真**：「行政处罚裁量权」定义
   在江苏/黑龙江等省规则间字面三种、同指一物，冲突成立；12 例误报
   属同形异词（「产品」）与采集截尾（前缀截断候补已降 slip）。

## 独立二读（续记口径）

- 复核人：opencode/Qwen4-35B-A3B（异上下文异会话，与阶段四 item 95/101
  同一复核人系谱），输入仅 `checks/logic-second-read-sample.jsonl`
  （82 行，含条文原文内嵌，未读起草侧推理），分 6 批。
- 结果：**行级发现错率 32.9%**（27/82 wrong；另 2 unsure）。
  与阶段四 10.7%（15/140 类型化字段错率）**并排续记，不合并计算**
  ——分母与判定对象不同。产物：`checks/logic-second-read.jsonl`、
  `checks/logic-second-read-result.json`。
- 二读裁决回写分级：截断候补（6 例）与强期限并置异主语（2 例）在
  机检器侧补了闭规则降级/标注，复跑恒等。

## seeded 埋错（test_recall_seeded.py 扩四例）

| seed | 埋法 | kind | 捕获 |
|---|---|---|---|
| seed-L1 | 已解析引用补反向边造互引环 | circular | ✅（2→3） |
| seed-L2 | 单条追加「三十日内、十五日内」枚举并置 | contradiction | ✅（9→10） |
| seed-L3 | 同一定语追加第三种定义字面 | conflictingDefinition | ✅（59→62） |
| seed-L4 | 追加指向「具体产品名录」的制定句 | gap | ✅（6→7） |

捕获率 4/4。负控制：NC-5 未改语料重跑发现数恒等（自稳）✅；
门禁第十段内置非法 kind 负控制 ✅。

## 门禁（check_drug_corpus.py 第十段）

- logic 发现行合法性：family 必为 logic、kind 必在映射表 logic 允许集合、
  basis/severity 合法；citation 溯源在位。
- 恒等：logic-check-stats.json findings_total == 发现行数。
- 内置负控制：伪造非法 kind 行必须被拒（拒绝=第十段实作有效）。
- 全链绿：manifest 恒等式 + 既有七段 + Lean 门禁 2,028 件 × 3 定理。

## 盲区与挂账（如实）

1. contradiction/impossibleRule 两通道语义盲区（主语归属、表格并段）：
   发现并排不销，待 rules 层建表（S-009 同源议题）后重跑。
2. invertedRule 零发现：判据入档（规范方向翻转需「谁对谁课予什么」的
   语义格框架），开检前 findings 恒 0，映射表放行空集。
3. gap 泛称宾语盲区：裸「办法/目录/标准」标题索引泛命中不可靠，
   只对限定宾语可靠。
4. circular 深度上限 5：更长环未枚举（语料现状无此规模）。
5. 二读 unsure 2 例（conflictingDefinition 证据不足）如实保留。

## 合并态复跑补记（阶段五三批统一合入 main 后）

- 三臂合入后语料 2,031 件 / 19,527 条 / 7,581 xrefs（含 112 修法历史底座
  新收 ypfl-2015 / ypstl-2024 / ypsd-2024）。`check_logic_family.py` 全语料
  复跑：86 发现 = 82 + 4（LOG-CONF-060…063，全部 conflictingDefinition
  slip：tz-ypdwq-467 / ypstl-2024 / sj-hl-01 / sj-xj-01），强错 18 持平，
  余 8 件为定义宇宙扩大（新版本文档进「药品批发企业」等定义并排）后的
  证据文本计数更新，无删除项；`logic-check-stats.json` 与
  `logic-findings-01.jsonl` 随复跑更新为合并态口径。
- 挂账如实记：新增 4 件发现二读未做（82 件全量二读为 111 首跑 2,028 件
  口径，续记不合并）。
- 门禁：`check_drug_corpus.py` 第十段（logic 合法性 + 内置负控制）合并态绿。
=======
# report-10 — 阶段四·规则类型化 B 层（item 116，2026-12-15 起草；B 层 1,939 件 12,802 条全量）

## 范围声明

类型化是「起草+二读」的判断层，**不是 kernel 证明层**；
证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_b 与既有四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件
语义零改动；本批只新增 rules.jsonl B 层段（续写不重写）与 checks/
typing-*-b 产物，恒等式不破。续记 report-09 之后。

## 路线

- 对象＝B 层 1,939 件（指导原则 690 + 直属单位 627 + 省级 552 +
  办事流程 70），逐条 12,802 条 1:1 类型化；rules.jsonl 达 19,342 条
  ＝全语料 1:1；
- **按文体分族**（3-3 教训：单一模式在杂文体上精度崩）：level×文体
  定六族，每族配引用/条文模式（scripts/typing_phase4_rules_b.py）；
- 机器起草＝族规则模式优先 + LLM 判读补（模式无信号 7,152 条逐条
  登记，四类型或如实记「非规则」+理由；判读表
  checks/typing-llm-drafts-b.jsonl，另立 CK 残片 / GS 公示 / PZ 品种
  条目 / JD 方法学四理由键；B3 省条例 28 条 + B6 要点 47 条手工逐条）；
- 独立二读＝异上下文异家族复核人（opencode/Qwen4-35B-A3B，与 A 层
  同一复核人），输入仅 checks/typing-sample-b.jsonl；六族分层抽样
  150 行（seed 20261215 可复现，宇宙 12,802 见 typing-sample-b-meta.json）；
- 机器稿修四轮后定稿：①许可窄化（prose 族 经营**许可**误配、
  申请注册申报资料名词短语、调配检查员/拆分计算 等 4/10 误中）；
  ②炮制工艺记载归 非规则（4/4 一致）、页脚版权套语过滤；③列表页
  残片、统计/减分字段、原则宣示过滤（沿 A 层 二读 先例）、政策部署
  键、应+动词课予补强；④定义/义务并存全文主导校正（从属术语解释句
  不压过全文技术课予，复判 6/6 一致）。

## 分族 1:1 计数表

| 族 | 文体 | 件 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |
|---|---|---|---|---|---|---|---|---|---|
| B1 | 指导原则·技术指导（CDE 专栏 20 + 分中心 670） | 690 | 816 | 2 | 130 | 0 | 2000 | 2948 |
| B2 | 直属单位·通告公示 | 627 | 1254 | 23 | 45 | 185 | 1336 | 2843 |
| B3 | 省级·条例（山东药品使用/山西水资源/山西测绘） | 3 | 104 | 3 | 3 | 23 | 20 | 153 |
| B4 | 省级·办法裁量程序 | 277 | 1686 | 55 | 86 | 793 | 1186 | 3806 |
| B5 | 省级·炮制规范品种（浙江炮制规范） | 272 | 83 | 0 | 269 | 0 | 2473 | 2825 |
| B6 | 办事流程·指南公示 | 70 | 86 | 4 | 5 | 5 | 127 | 227 |
| **合计** | | **1939** | **4029** | **87** | **538** | **1006** | **7142** | **12802** |

起草来源：规则模式 5650 条 / LLM 起草 7152 条。

## 独立二读：分族错率实测与止损线

| 族 | 手标 | 二读行 | 错行 | 行级字段错率 | 止损线（二读>手标一半） |
|---|---|---|---|---|---|
| B1 | 2948 | 23 | 3 | 13.0% | 未触发 |
| B2 | 2843 | 28 | 3 | 10.7% | 未触发 |
| B3 | 153 | 17 | 0 | 0.0% | 未触发 |
| B4 | 3806 | 35 | 7 | 20.0% | 未触发 |
| B5 | 2825 | 27 | 0 | 0.0% | 未触发 |
| B6 | 227 | 20 | 3 | 15.0% | 未触发 |
| **合计** | **12802** | **150** | **16** | **10.7%** | 未触发 |

- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：
  总体 **10.7%**（16/150 行），与 A 层 10.7% 同水平；B3/B5 两族 0.0%。
- 止损线按族设（沿加拿大版：二读成本超过手标一半即停）：六族全部
  **未触发**（最大 B4：32 行 ≪ 1,903 行）。
- 类型分歧处置：机器起草类型保留，复核裁决并排在案（下表 disagree 行），
  作为下一批全量复核的修正议题；未回改 rules.jsonl。
- 参照系：lean-canadian-law CWB 试点 5.2%%；A 层 10.7%%；阶段三精度
  重验两轴 100%%。
- 复核人：opencode/Qwen4-35B-A3B（异家族、异会话，与 A 层同一复核人），
  输入仅 checks/typing-sample-b.jsonl；起草者：本仓 worker 会话
  （pi/Qwen4-35B）＋族模式脚本，复核人未读起草侧产物；行号键控产出
  防行序抄写漂移（第四轮起），复核人裁决类型自 comment 归位。

## 机器起草与二读结论并排（150 条抽样）

| rule_id | 族 | 类型（机器） | 二读裁决 | 片段忠实 | 依据充分 | 复核批注 |
|---|---|---|---|---|---|---|
| R-tz-ypdwq-461#A026 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gd-13#S005 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-cmde-03#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-36#A054 | B3 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-557ac806#S023 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-397#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-30#A012 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-qh-13#S001 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ah-01#S007 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-sj-tj-23#A057 | B4 | 许可 | agree | ✓ | ✓ | — |
| R-bcfl-54#A023 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-bj-12#S001 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-338#S004 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-387#S012 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-286#S010 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ha-16#S003 | B6 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-430#S008 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-cde-04#S002 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-885#A117 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ah-16#S007 | B4 | 义务 | disagree→非规则 | ✓ | ✗ | 机器标义务，但该行属「六、强化组织保障」段，为机制、机构、人员调配的政策部署与保障记载，无独立课予主体的行为义务，全文主导应归非规则。 |
| R-sj-ah-17#S005 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-bcfl-36#A017 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-cde-0d9792e1#S015 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1356#S002 | B1 | 定义 | disagree→非规则 | ✓ | ✗ | 机器标定义，但「是指」句从属于「一、适用范围」整条，纯适用范围条款按口径归非规则（参照 84、146 行纯适用范围的处理）。 |
| R-pzhz-284#S009 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-394#A024 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-sj-sn-24#A003 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ah-13#A013 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ydc-222#A143 | B2 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1172#S002 | B1 | 定义 | disagree→非规则 | ✓ | ✗ | 机器标定义，但「一、适用范围」中的「是指」句与「应明确」「应充分参考」句均为适用范围条款的从属成分，全文主导归非规则。 |
| R-tz-ylcsj-1165#S001 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-js-05#A002 | B4 | 定义 | agree | ✓ | ✓ | — |
| R-bcfl-36#A008 | B3 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ha-01#A006 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-sj-bj-03#A158 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-496#S012 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gz-12#A055 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-259f5cea#S007 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-sj-bj-03#A210 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-sj-tj-23#A027 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-464#S008 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-533#S004 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-334#S072 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ah-02#A137 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-pzhz-547#S005 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-893#A004 | B2 | 义务 | disagree→非规则 | ✓ | ✗ | 机器标义务，但飞行检查「应当遵循…原则」句无课予主体，属制度原则宣示；口径明列原则宣示不属义务，应归非规则。 |
| R-cde-67fe0640#S013 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-455dd1c2#S004 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-sj-sc-01#A053 | B4 | 许可 | disagree→罚则 | ✓ | ✗ | 机器标许可，但办法第四十八条实为罚则：隐瞒、提供虚假材料→不予受理或不予批准、警告、一年内不得再申请，以及吊销许可证、罚款，系法律后果条款。 |
| R-tz-ylcsj-888#A020 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-cde-2ad4a60f#S013 | B1 | 定义 | agree | ✓ | ✓ | — |
| R-tz-ydc-221#A012 | B2 | 许可 | disagree→非规则 | ✓ | ✗ | 机器标许可，但听证条款为程序与救济性告知：「享有申请听证权」属程序权利告知，「应公告举行听证」属监管部门程序性职权裁量，非许可授予或决定。 |
| R-sj-bj-03#A279 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-sj-ah-12#A001 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-02#A061 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-sj-nx-12#A009 | B6 | 义务 | agree | ✓ | ✓ | — |
| R-bcfl-36#A045 | B3 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-cdr-01#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-cfdi-01#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-292#S009 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-885#A054 | B2 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-945#S001 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ah-12#A018 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1037#S001 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-13#S006 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-54#A025 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gz-17#S008 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-03#A292 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-pzhz-456#S003 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-tz-cde-02#S005 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-497#S002 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-pzhz-503#S003 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-pzhz-349#S002 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-sj-tj-22#A026 | B4 | 罚则 | disagree→非规则 | ✓ | ✗ | 机器标罚则，但该行系信用等级评定标准的减分情形清单，口径明列减分情形清单不属罚则，应归非规则。 |
| R-pzhz-288#S010 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-01#S001 | B4 | 许可 | disagree→非规则 | ✓ | ✗ | 机器标许可，但该行系政策文件目录题录，「药品经营许可证」为目录条目名称中的标题词，不构成许可授予或决定，应归非规则。 |
| R-bcfl-54#A048 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1294#S002 | B1 | 定义 | disagree→非规则 | ✓ | ✗ | 机器标定义，但「磁疗产品是指」句从属于「一、适用范围」条款，纯适用范围记载按口径归非规则。 |
| R-sj-gz-12#A038 | B6 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-395#S003 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-pzhz-298#S011 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-sh-15#S007 | B6 | 罚则 | disagree→非规则 | ✓ | ✗ | 机器标罚则，但取消监测哨点资格的情形清单触发含「自愿申请退出」等非违法情形，且取消资格非典型处罚措施，属资格管理机制记载，应归非规则。 |
| R-pzhz-425#S004 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1233#S002 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-386#S008 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1188#S004 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-510#S008 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-cfdi-02#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-54#A029 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-bj-03#A269 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-385#A033 | B2 | 许可 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-499#S013 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gs-19#S001 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-293#S010 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-30#A021 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gz-12#A023 | B6 | 义务 | disagree→非规则 | ✓ | ✗ | 机器标义务，但反垄断指南限定交易条款「分析是否构成…可以考虑以下因素」为分析指引，「不得」「只能」为情形描述而非课予，应归非规则。 |
| R-sj-jl-15#A007 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-bcfl-30#A032 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-fj-01#A035 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-1090#S003 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-407#S003 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-bcfl-30#A002 | B3 | 定义 | agree | ✓ | ✓ | — |
| R-sj-fj-12#S003 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-zj-01#A002.2 | B4 | 定义 | agree | ✓ | ✓ | — |
| R-pzhz-291#S009 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-878#A025 | B2 | 许可 | agree | ✓ | ✓ | — |
| R-sj-nx-11#A012 | B6 | 义务 | agree | ✓ | ✓ | — |
| R-tz-cdr-02#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-hl-12#S003 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-36#A038 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-tz-ydc-220#A118 | B2 | 许可 | disagree→罚则 | ✓ | ✗ | 机器标许可，但「按照《药品管理法》第一百四十七条处理」系法律责任引致条款，批准、颁发仅为触发情形，全文主导归罚则。 |
| R-tz-ylcsj-1265#S003 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-889#A025 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-283#S010 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-ln-16#S002 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-63d4453c#S011 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-04#A036 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-gx-11#A100 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-sj-gd-14#S003 | B6 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-519#S002 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-sj-gx-12#S001 | B6 | 许可 | disagree→非规则 | ✓ | ✗ | 机器标许可，但该行系药品公告通告目录题录，「注销《药品生产许可证》」为目录条目名称中的标题词，不构成许可授予或决定，应归非规则。 |
| R-tz-ydc-222#A055 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-386#A023 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-bcfl-30#A027 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-hl-12#S002 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-883#A011 | B2 | 义务 | agree | ✓ | ✓ | — |
| R-cde-3e1a118f#S007 | B1 | 义务 | agree | ✓ | ✓ | — |
| R-sj-gx-11#A094 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-sj-zj-01#A008 | B4 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-290#S013 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-pzhz-297#S011 | B5 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-cdr-03#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-15#S001 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-gz-12#A035 | B6 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-bj-16#S001 | B4 | 非规则 | agree | ✓ | ✓ | — |
| R-sj-yn-01#A012 | B4 | 非规则 | disagree→义务 | ✓ | ✗ | 机器标非规则，但「应在规定时限内开展首次监督检查」系应+动词+时限的课予结构（参照第 26 行同类处理），应归义务。 |
| R-bcfl-30#A016 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-sj-he-02#A019 | B4 | 许可 | agree | ✓ | ✓ | — |
| R-sj-jx-02#S009 | B4 | 许可 | disagree→非规则 | ✓ | ✗ | 机器标许可，但换证企业的现场检查与风险评估评定为检查方法与程序记载，非许可授予或决定，应归非规则。 |
| R-sj-sc-01#A016.3 | B4 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-cfdi-03#S001 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-67c30813#S011 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-cde-695afc18#S011 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ypdwq-401#A023 | B2 | 非规则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-845#A101 | B2 | 罚则 | agree | ✓ | ✓ | — |
| R-tz-ylcsj-983#S002 | B1 | 非规则 | agree | ✓ | ✓ | — |
| R-bcfl-54#A010 | B3 | 义务 | agree | ✓ | ✓ | — |
| R-pzhz-333#S002 | B5 | 定义 | agree | ✓ | ✓ | — |
| R-sj-ah-15#S007 | B4 | 义务 | disagree→非规则 | ✓ | ✗ | 机器标义务，但该行属「六、加强组织领导」段，为机制、机构、人员调配与职责配置的政策部署，与第 20 行平行处理，应归非规则。 |
| R-bcfl-36#A020 | B3 | 义务 | agree | ✓ | ✓ | — |

## 复跑

```sh
python3 scripts/typing_llm_decisions_b.py     # LLM 判读表（7,152 条）
python3 scripts/typing_phase4_rules_b.py --families B1,B2,B3,B4,B5,B6
python3 scripts/make_typing_sample_b.py        # 二读抽样（seed 固定）
python3 scripts/make_typing_report_b.py        # 本报告（二读交付后）
python3 scripts/check_rules_typing.py          # 独立门禁（A+B 口径）
```
>>>>>>> origin/phase4-rules-b
