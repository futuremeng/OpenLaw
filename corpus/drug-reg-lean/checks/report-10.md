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
门禁第八段内置非法 kind 负控制 ✅。

## 门禁（check_drug_corpus.py 第八段）

- logic 发现行合法性：family 必为 logic、kind 必在映射表 logic 允许集合、
  basis/severity 合法；citation 溯源在位。
- 恒等：logic-check-stats.json findings_total == 发现行数。
- 内置负控制：伪造非法 kind 行必须被拒（拒绝=第八段实作有效）。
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
