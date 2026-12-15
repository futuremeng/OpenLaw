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

## 阶段五收尾批补记（item 143，2026-12-15，分支 phase5-closure）

合并态并集后的两笔挂账收尾销项 + 一处合并残留修复。

### 一、合并残留修复：report-10.md 冲突标记

合并提交 d608dfd 把 phase4-rules-b 侧的 report-10（item 116 B 层报告）
与本侧 report-10（item 110/111 报告）并置成未解决冲突标记，随提交入库。
核验：phase4 侧正文与 `report-11.md` 逐行一致（仅标题行编号差异，
report-11 本体已在位），故本文件按 HEAD 侧保留（item 110/111 叙事），
冲突标记与重复尾部删除。既有报告内容零丢失。

### 二、LOG-CONF-060…063 四件发现独立二读（销上节挂账）

- 复核人：opencode/Qwen4-35B-A3B（异上下文异会话，与 82 件首跑波同一
  复核人系谱）；输入仅 `checks/logic-second-read-sample-2.jsonl`
  （4 行，条文原文内嵌）+ `checks/logic-kinds-criteria.md`
  conflictingDefinition 判据（共享规则书，未读起草侧推理）。
- 裁决：**2 right / 2 wrong**（行级错率 50.0%，与 82 件波 32.9% 并排
  续记不合并——分母不同）：
  - LOG-CONF-062/063（裁量基准，sj-hl-01/sj-xj-01）**真错销项**：两处
    完整定义互不为前缀、指同一概念、非同形异词，发现成立（findings 在案）；
  - LOG-CONF-060/061（药品零售企业）**误报记判据**：短形为长形严格前缀
    （16 字 ≥ 8 字门槛），命中截断候补规则，tz-ypdwq-467 定义内部断行
    系采集截尾非真异文。
  - 4 件发现并排保留不销（与前波 contradiction/impossibleRule 处置同一纪律）。
- 产物：`checks/logic-second-read2.jsonl`、result 续记节
  `logic-second-read-result.json.续记_item143`。conflictingDefinition 通道
  两波合计 63 件二读：47 right / 14 wrong / 2 unsure。

### 三、公示稿 272 件 DRAFT 登记（standards-alignment 缺口 ⑤ 销项）

浙江炮制规范公示批 272 件（validity=公示稿）按 S-006 口径扩登记：

- **状态字段**：documents.jsonl 417 件（公示稿 272 + 征求意见中 128 +
  修订中 17）带 `doc_status: "DRAFT"` + `doc_status_reason`（登记理由按
  批次成文）；现行态**无字段**，以字段有无与 DRAFT 态可区分；
- **恒等式口径**：manifest `counts.*` 现行计数口径**不动**（documents
  2,031 全量含 DRAFT 态，现行有效 1,611 件不混入 DRAFT 计数）；新增顶层
  `draft_registry` 节登记分档计数（272/128/17，total 417）；
  `files.documents.jsonl` sha/bytes 恒等随动；
- **results 随动**：`build_standards_outputs.py` D 节 DRAFT 行 145 → 417
  （explanation 取逐件登记理由），ERR-S-006 复核注记同步 417；
  映射表 S-006 note 随动（19 件 → 417 件沿革成文）；
- **生成器同源**：`scripts/build_drug_corpus.py` 组装段新增
  `_phase5_draft_status`（与 `scripts/register_draft_corpus.py` 同源，
  字段插 full_text 之前）——对 HEAD 版 documents.jsonl 套用同源函数与
  已落盘语料**字节一致**（已验）；
- **门禁第 11 段**：`check_drug_corpus.py` 验 DRAFT 三方恒等
  （documents 字段 ↔ manifest draft_registry ↔ results DRAFT 行 417）+
  内置负控制两例（应带未带 / 理由空必须拒）；
  `results/checked-sample.csv` 随池更新如实记：分层池 149→421 后
  同 seed 重抽，76 行旧 DRAFT 样本行（item 97 波自动复核，verdict 全
  right）被新公示稿样本行替换，精度样本 403 行全 right 口径不动。

### 四、收尾复跑与剩余挂账

复跑链：`register_draft_corpus.py`（幂等）→ `build_standards_outputs.py`
→ `check_drug_corpus.py` 全段绿（含第十段 logic 合法性 + 第十一段 DRAFT
恒等 + Lean 门禁 2,031 件 × 3 定理）。`build_drug_corpus.py` 全量重建
仍需 /tmp 采集工件（README 复跑节口径），同源代码保证未来重建对齐。

剩余挂账（如实）：contradiction/impossibleRule 语义盲区待 rules 层
建表（S-009 同源）；invertedRule 不可机检待形式化开检；二读 unsure
2 例保留；predictive power 剩余待圈范围（ypfl/ypstl 本文与部门规章
修改决定 flk 无档）不动。

## 挂账批合并态复跑续记（item 151，2026-12-16，两臂统一合入 main 后）

- 合并图：main（含 item 148/149）→ phase5-closure（item 143）→
  phase-law-history-2（item 144）。并册后 `check_logic_family.py` 对
  全语料 2,055 件复跑：既有 86 件发现**零丢失**（并集保留），修法史
  第二批 24 件（HIST2 另册）新出 17 件发现（LOG-CONF-064 起，
  findings_total 86→103，slip 85 / 强错误 18），入
  `checks/logic-findings-01.jsonl` 与 `logic-check-stats.json` 自动续记。
- 新出 17 件发现二读未做——沿本报告独立二读口径挂账（与 143 波
  4 件、82 件首跑波并排续记不合并）。

## 17 件新发现独立二读续记（item 154，2026-12-16，分支 phase-logic-read2-item154）

- 挂账「新出 17 件发现二读未做」**销项**：LOG-CONF-064…080 走异上下文
  独立二读（复核者 pi/Claude dispatch worker，异会话，不参与 151 起草；
  输入仅 `checks/logic-second-read-sample-3.jsonl` + criteria 判据），
  产物 `checks/logic-second-read3.jsonl` + result `续记_item154` 节。
- 裁决分布（17 件，全 conflictingDefinition slip）：**5 right / 12 wrong /
  0 unsure**，错率 70.6%。真错 5 件销项：药品簇 064–066（短形出
  sj-gz-12#A002 完整定义带自释条款、与 ypfl 三件长形互不为前缀，真异文）
  + 裁量基准 079/080（与 143 波 062/063 裁决一致）；误报 12 件判据逐行
  入档：批发企业 067–072（10 字短形）与零售企业 073–078（16 字短形）
  均为 tz-ypdwq-467 定义内断行采集截尾，截断候补命中 ≥8 字门槛。
  发现并排保留不销，slip 分级在案。
- 错率三波并排续记不合并：82 件 32.9%（27/82）、4 件 50.0%（2/4）、
  17 件 70.6%（12/17）。conflictingDefinition 通道三波合计 80 件发现
  全数二读：52 right / 26 wrong / 2 unsure。全库 103 件发现二读覆盖
  103/103，参考合计 41/103 = 39.8%（分母不同不并算）。
- **id 复用注记（如实）**：151 defs 重置将 41 个 id（023–063）重钉新
  内容，前两波（82 件 / 4 件）裁决文件的 id→内容对应就此部分失配
  （kind 仍恒等，门禁 id/kind 校验不报警）。内容层面本波 079/080 即
  143 波原 062/063、073–078 含原 060/061（4 处扩至 6 处），本波按现态
  内容独立二读、4 件同源件与 143 波裁决一致。前两波裁决文件的逐行
  重钉对账列为剩余挂账。
- 门禁：第十段并入二读裁决文件合法性校验（三份 verdict 文件 id ⊆
  findings + kind 恒等 + verdict 枚举 + 判据必填 + 并集恒等 82+4+17=103
  + 内置负控制），全绿。
- 剩余挂账（更新后如实）：前两波裁决文件 id 重钉对账；二读 unsure
  2 例保留；contradiction/impossibleRule 语义盲区待 rules 层建表；
  invertedRule 待形式化开检；predictive power 剩余待圈范围不动。

## 续记 · defs 重钉对账（item 175，2026-12-16，分支 phase-logic-defs-repin）

- 挂账「前两波裁决文件 id 重钉对账」销项：失配 43 行（41 件真重钉
  023–063 + 005/006 字面重导）逐行按重钉后内容重裁 right 34 / wrong 9；
  005 严重伤害裁决变更 unsure→wrong（9 字短形严格前缀命中截断候补）。
- 三波错率 31.7% / 0.0% / 70.6%；全库 103 件 38 wrong / 0 unsure；
  conflictingDefinition 通道 80 件 57 right / 23 wrong / 0 unsure。
  旧 43 行归档 logic-second-read-repin-archive.jsonl（并集纪律），
  对账报告 logic-repin-reconcile-report.md，发现与语料零改动
  （复跑 findings/stats sha256 恒等）。

## 续记 · 178 语料随动机检与二读另册（item 186，2026-12-17，分支 phase-pharmacopoeia-sources）

- 挂账销项：178 取源批（documents 2,055→2,069）后 首跑 全新机检——
  check_logic_family 全新跑 复现 248 件 发现（103→248，复跑 字节恒等
  自稳）。新增 145 件 分布：引文环 24（全部 药典 四位码 内部 互引：
  2020 三部/四部 与 2025 三部/四部 品种↔通则 互引 成 2-环/3+-环）、
  数值矛盾 3（药典 2020 三部 / 2025 三部）、定义冲突 118（药典 99 +
  旧文档 19）。
- 二读 处置（诚实展示纪律：未验证项 如实 保留，不补假裁决）：三波
  82+4+17=103 行 裁决 恒等 不破；145 件 新发现 二读 未随动——如实
  另册 登记 checks/logic-second-read-pending.jsonl（status=待二读，
  复核人 未署名——另册登记 非裁决），并集恒等 103+145=248 件 入门禁
  第十段 两段口径（负控制 沿用 增例 二枚）。生成 脚本
  scripts/make_logic_pending_ledger.py（幂等）。
- 失配 挂账（175 先例 的内容层 对账面 再失配）：178 语料 新定义簇
  令 conflictingDefinition id 全段 重排（49 个 新定语簇 入册），103 行
  裁决 中 80 行 CONF 行 的 finding 文本 与 重钉后 发现 文本 失配
  （43 行 175 代 重裁 判据 沿 151 代 口径；kind 恒等 门禁 不报警）。
  失配行 裁决 在案、对象 已换——挂账 待 对账 重裁 不补裁；台账声明
  钉 logic-second-read-result.json 续记_item186 段（mismatched_rows 80
  实算 恒等 门禁 校验）。
- 错率 台账 不动 并排 在案：82 件 31.7%（26/82）、4 件 0.0%（0/4）、
  17 件 70.6%（12/17）沿 175 口径——80 行 失配 挂账 在案，错率 数字
  对 重钉后 对象 未经验证（如实 注记，待 对账 后 续记）。
- 剩余 挂账（更新后 如实）：80 行 CONF 失配 对账 重裁；145 件 待二读；
  contradiction/impossibleRule 语义盲区 待 rules 层建表；invertedRule
  待 形式化 开检；predictive power 剩余 待圈 范围 不动（沿 前波 登记）。
