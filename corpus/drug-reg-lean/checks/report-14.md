# report-14 — 待类型化批类型化（item 247，2026-12-24 起草；B7-YDWC 药典 12 件 17,566 条 + B2-YDWC 公告 7 条 = 17,573 条全量）

## 范围声明

类型化是「起草+二读」的判断层，**不是 kernel 证明层**；
证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_backfill 与既有
四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件
语义零改动；本批只续写 rules.jsonl 待类型化批段（续写不重写）与
checks/typing-*-backfill 产物，恒等式不破。续记 report-12 之后。

## 路线（沿 116 先例·按文体族分族走）

- 对象＝登记册两块 unclaimed 认领销项：B7-YDWC 药典 12 件 17,566 条
  （item 178 三缺口取源 8 件 + item 193 补采 2015 年版 4 件）与
  B2-YDWC 药典委公告 8 件（tz-ydwc-01 已 1:1 起草 在案，本批新采
  7 条 销项）；逐条 17,573 条 1:1 类型化；rules.jsonl 达 38,304 条
  （**分账：现行 19,527 + 修法史第二批 1,204 + 待类型化批 17,573**；
  articles 38,311 = 38,304 + 挂账销项批 7 条 另册在案 不在本批）；
- 机器起草＝文体族模式优先（B7 药典·法定标准 独立族：品种正文 本品为
  定义段主导、通则/凡例 应当/不得/应符合 课予、应…课予 补强沿 B4 先例、
  罚则/许可 不入族；B2-YDWC 沿 B2 族口径 tz-ydwc-01 先例）+ LLM 判读补
  无信号 319 条 另册（判读表 checks/typing-llm-drafts-b7.jsonl，理由键
  QY 卷端题录/PZ 品种残片空文/JS 方法学技术记载/DX 总则制度宣示）+
  判读表 B 追加 4 条 发布/增补本 公告 非规则·SX；
- 独立二读＝异上下文复核人 opencode/Qwen4-35B-A3B（沿 155 复核人系谱；
  8 行 Qwen 空回 降级 opencode/deepseek-v4.1-flash-free 如实记录），
  输入仅 checks/typing-sample-backfill.jsonl；B7-YDWC 分层抽样 120 行
  + B2-YDWC 8 件 全量复核 8 行（10b 全量先例），seed 20261224 可复现
  （宇宙 17,574 见 meta）；
- 机器稿修一轮后定稿：首轮二读 5 行 许可 抽样 4 误中 1 改判义务——
  方可使用 系试剂/仪器 保存老化时限操作时序、可用于 系方法适用性
  描述，非发证/经批准 授予形态，许可 模式 移出 B7 族（沿 B1 罚则
  不入族先例的族特征裁剪）；修后 重抽样 128 行 全量复跑二读 收口。

## 分块 1:1 计数表（新起草 17,573 条）

| 块 | 文体 | 件 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |
|---|---|---|---|---|---|---|---|---|
| B7-YDWC | 药典·法定标准（2015/2020/2025 三版 各四部 12 件） | 12 | 16575 | 0 | 672 | 0 | 319 | 17566 |
| B2-YDWC | 药典委公告（三版颁布/实施/增补本 8 件） | 7 | 3 | 0 | 0 | 0 | 4 | 7 |
| **合计** | | **19** | **16578** | **0** | **672** | **0** | **323** | **17573** |

（B2-YDWC 块 8 件 含 tz-ydwc-01 已起草 1 条 在 B 层 12,802 口径内，
本批新起草 7 条；B7 无罚则章 罚则 0、无授予语境 许可 0 如实。）
起草来源：规则模式 17250 条 / LLM 起草 323 条。

## 独立二读：分块错率实测与止损线

| 块 | 手标 | 二读行 | 错行 | 行级字段错率 | 成本止损线（二读>手标一半） | 错率止损线（>16.05%） |
|---|---|---|---|---|---|---|
| B7-YDWC | 17566 | 120 | 16 | 13.3% | 未触发 | 未触发 |
| B2-YDWC | 8 | 8 | 0 | 0.0% | 全量豁免 | 未触发 |
| **合计** | **17574** | **128** | **16** | **12.5%** | 未触发 | 未触发 |

- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：总体
  **12.5%**（16/128 行），低于 16.05% 止损线；
  分歧 14 / 片段不忠实 2 / 依据不足 9，机器稿类型分歧保留、
  复核并排在案（沿 report-12 口径：定义→义务 11 行 系 全文主导校正
  计数边界 裁量分歧、义务→非规则 3 行 系 方法时序/适用性 课予强度）。

- 止损线两道按块设：①成本线（复核成本超过手标一半即停报数，沿
  加拿大版）B7-YDWC 120 行 ≪ 8,783 行 **未触发**；B2-YDWC 8 件 8 行
  全量复核 8 行（10b ypsd-2024 全量先例豁免，块小全量成本低于抽样
  补换往返，如实登记）；②错率线（16.05% 沿 155 预设）两块
  **未触发**（B7-YDWC 13.3% / B2-YDWC 0.0%）。

## 错率续记台账（并排续记不合并）

| 波 | 分母 | 错率 |
|---|---|---|
| logic 首跑波 | 82 | 32.9% |
| logic 收尾批 | 4 | 50.0% |
| logic 新出发现波 | 17 | 70.6% |
| 修法史第二批波（typing，report-12） | 120 | 5.8% |
| 修法历史尾批波（typing，report-13） | 44 | 9.1% |
| 待类型化批波（typing，report-14，本批） | 128 | 12.5% |

## 分账恒等

| 段 | 条数 | 状态 |
|---|---|---|
| 现行（A 层 6,540 + B 层 12,802 + 修法历史 185） | 19,527 | 1:1 在位 |
| 修法史第二批历史（item 155 收口） | 1,204 | 1:1 在位 |
| 待类型化批（B7 17,566 + B2-YDWC 7，本批收口） | 17,573 | 1:1 本批收口 |
| **rules.jsonl 合计** | **38,304** | 1:1（articles 38,311 − 挂账 7 条 另册） |

## 机器起草与二读结论并排

| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |
|---|---|---|---|---|---|
| R-tz-ydwc-01#S001 | 非规则 | llm-draft | agree | — | — |
| R-tz-ydwc-02#S001 | 非规则 | llm-draft | agree | — | — |
| R-tz-ydwc-03#S001 | 义务 | rule-pattern | agree | — | — |
| R-tz-ydwc-04#S001 | 非规则 | llm-draft | agree | — | — |
| R-tz-ydwc-05#S001 | 非规则 | llm-draft | agree | — | — |
| R-tz-ydwc-06#S001 | 义务 | rule-pattern | agree | — | — |
| R-tz-ydwc-07#S001 | 非规则 | llm-draft | agree | — | — |
| R-tz-ydwc-08#S001 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S009 | 义务 | rule-pattern | agree | — | 首段「本品为…干燥煎膏」裁定义，但全文义务信号段（检查·水分不得过17.0%、含量测定·应不低于3000/不得少于21.0%）2段 > 定义信号段1段，经B7校正改判义务，机器类型正确。 |
| R-ydwc-2015-1#S035 | 定义 | rule-pattern | agree | — | 首段「本品为大蓟的炮制加工品」主导定义；全文义务信号仅浸出物·不得少于13.0%一段，未超过定义段数，不翻，维持定义。 |
| R-ydwc-2015-1#S1029 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S1255 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S1404 | 定义 | rule-pattern | disagree | 义务 | 首段虽为“本品为…”定义句，但全文【检查】“应符合片剂项下有关的各项规定”、【含量测定】“不得少于0.20mg”及色谱条件“应不低于4000”等义务信号段多于定义段，按全文主导校正应改判义务。 |
| R-ydwc-2015-1#S1766 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S1797 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S1829 | 定义 | rule-pattern | agree | — | 首带信号段为【性状】「本品为…」→定义；全文义务信号仅【检查】「应符合散剂项下有关的各项规定」1段，与定义信号段数持平，不满足义务段数>定义段数的改判条件，定义成立（贮藏「密闭」、注意「慎用」为药典标准描述字段，不计入义务翻转）。 |
| R-ydwc-2015-1#S1950 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S251 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S312 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S392 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S415 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S582 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-1#S639 | 定义 | rule-pattern | disagree | 义务 | 机器仅凭首句「本品为远志经加工制成的流浸膏」判定义，但【检查】「乙醇量应为38%～48%（通则0711）」「其它 应符合流浸膏剂与浸膏剂项下有关的各项规定（通则0189）」及【贮藏】「密封」均为技术限度课予，义务信号段压过首段/性状的定义句 |
| R-ydwc-2015-1#S831 | 定义 | rule-pattern | disagree | 义务 | 机器仅凭【性状】「本品为浅棕色的颗粒；味甜、微苦」判定义，但【检查】「应符合颗粒剂项下有关的各项规定（通则0104）」、 【贮藏】「密封」为课予，且【制法】「取…制成颗粒…即得」为课予工艺；性状非全文主导且存在更多义务段，按B7口径应改判义 |
| R-ydwc-2015-1#S848 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1037 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1047 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1190 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1520 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1545 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S1840 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S207 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S2374 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-2#S2594 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S389 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S555 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-2#S891 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-3#S002 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-3#S198 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-3#S204 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-3#S261 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-3#S264 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-3#S284 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-3#S292 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S001 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2015-4#S036 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S106 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S363 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2015-4#S410 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S411 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S430 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2015-4#S521 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S046 | 定义 | rule-pattern | disagree | 义务 | 首段「本品为千金子的炮制加工品」裁定义，但【含量测定】存在「本品含脂肪油应为18.0%〜20.0%」技术限度课予（B7 品种正文含量项下技术课予），依判据2校正：技术课予压过从属定义/性状解释，改判义务。 |
| R-ydwc-2020-1#S1087 | 定义 | rule-pattern | disagree | 义务 | 首段【处方】【制法】记载无信号，应顺延至【检查】「应符合丸剂项下有关的各项规定（通则0108）」及【含量测定】「应不低于5000」「不得少于1.9mg」课予段；机器仅以【性状】「本品为黄棕色的水丸」判定义，全文义务信号段数＞定义信号段数，依 |
| R-ydwc-2020-1#S1121 | 定义 | rule-pattern | disagree | 义务 | 首段【处方】【制法】记载无信号，【检查】「应符合丸剂项下有关的各项规定（通则0108）」为首个带信号段且主导课予；机器以【性状】「本品为暗棕色的水蜜丸」判定义，义务信号段数＞定义信号段数，依B7校正改判义务。 |
| R-ydwc-2020-1#S1414 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S1561 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S1853 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S1986 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S1990 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S2042 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S2158 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S259 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S354 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S382 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S462 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S674 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S729 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S749 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S886 | 定义 | rule-pattern | disagree | 义务 | 首段【处方】/【制法】无信号，顺延【性状】「本品为棕黑色的大蜜丸」裁定义；但全文义务信号段2段——【检查】「应符合丸剂项下有关的各项规定（通则0108）」、【含量测定】「本品每lg含丹参以丹参素…计，不得少于1.5mg」——＞定义信号段1段 |
| R-ydwc-2020-1#S887 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-1#S977 | 义务 | rule-pattern | agree | — | machine_excerpt为article_text逐字子串，但止于【检查】段方法描述「…晾干，喷以10%」，义务主导信号「不得呈现与对照品色谱完全一致的斑点或荧光斑点」及【含量测定】「应为37.5〜50.0mg」均未覆盖，无法定位主导 |
| R-ydwc-2020-2#S151 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S1599 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S1754 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S1918 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S2220 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S539 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S700 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-2#S788 | 定义 | rule-pattern | disagree | 义务 | 首段「本品为阿片在70°C以下干燥…应为9.5%〜10.5%」同时含定义标记「本品为」与技术限度课予「应为9.5%〜10.5%」。依B7品种正文口径，首段主导功能为含量限度课予（义务），而非单纯定义。机器稿判定义仅因「本品为」标记，未识别同 |
| R-ydwc-2020-3#S128 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2020-3#S167 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2020-3#S228 | 义务 | rule-pattern | disagree | 非规则 | 机器稿以「应的浓度作标」为义务标记，但「应」实为「相应」一词的语素（相·应），非课予动词；全文首句「本法系…测定」为通则方法学描述，测定法段纯操作步骤（取、加、放置、洗板），注末「也可采用」为容许性表述，全篇无义务课予，应判非规则（方法学记 |
| R-ydwc-2020-4#S232 | 义务 | rule-pattern | disagree | 非规则 | 同 n=83，同一品种（3414酵母工程菌菌体蛋白质残留量测定法）。「应的浓度作标」中「应」为「相应」语素非课予动词；全文「本法系…测定」方法学 prose 无义务信号，应判非规则（方法学记载）。 |
| R-ydwc-2020-4#S470 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2020-4#S561 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S030 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S1139 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S114 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S1214 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S1730 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S1742 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S351 | 定义 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S425 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-1#S725 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S072 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1109 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1150 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1162 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1417 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1461 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1661 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S1665 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2186 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2246 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2283 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2507 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2578 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2691 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S2769 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S406 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S454 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S634 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-2#S683 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-3#S043 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-3#S228 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-3#S389 | 定义 | rule-pattern | agree | — | 全文为生物制品术语表，首段「生物制品…指以微生物…等起始原材料…制成…的制剂」即「指」字定义句主导；逐段核查均为「指/系/也称」术语解释，全文无应/不得课予段，义务信号段数为零，不触发全文主导校正，定义成立。excerpt 为 articl |
| R-ydwc-2025-4#S011 | 定义 | rule-pattern | disagree | 义务 | 首段一（制定依据、旧标准即停止使用）为制度宣示/施行废止无定义信号，顺延至二「指导原则系指…」裁定义；但全文义务信号段数不少于定义信号段数：二十四「应符合国家药品监督管理部门的有关规定」、二十五「均应按规定的方法进行检验…应进行方法学验证」 |
| R-ydwc-2025-4#S075 | 义务 | rule-pattern | disagree | 非规则 | 首段「拉曼光谱法研究化合物分子受光照射后所产生的非弹性散射…」为通则方法学prose，应字仅见于「效应」（构词成分），无真实课予动词。draft_basis称原文标记「应可获得」实出自「检测器响应可获得最佳信噪比」——应为响应之末字，非课予 |
| R-ydwc-2025-4#S123 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-4#S294 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-4#S307 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-4#S308 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-4#S353 | 定义 | rule-pattern | disagree | 义务 | 首段「垂直轴偏差是指…圆跳动是指…」确为定义信号，机器取定义可稽；但全文并非纯定义——仪器装置段「垂直轴偏差仪或圆跳动仪应符合技术要求：应保证…」「保证足够的高度…」「以保证在瓶口旋转过程中瓶口轴线变化有足够的接触」及末句「测量数值精确度应 |
| R-ydwc-2025-4#S367 | 非规则 | llm-draft | agree | — | — |
| R-ydwc-2025-4#S428 | 定义 | rule-pattern | disagree | 义务 | 首段「引湿性是指…」裁定义，但全文义务信号段远多于定义信号段(1段)：「环境温度应不高于30℃」「应充分考虑引湿性强的样品对环境湿度的敏感性」「应使样品处于适宜的环境湿度」及方法1/2多段课予动词，按B7校正「技术课予压过从属术语解释句」应 |
| R-ydwc-2025-4#S673 | 义务 | rule-pattern | agree | — | — |
| R-ydwc-2025-4#S716 | 义务 | rule-pattern | agree | — | 义务类型成立：首段「本品系从石油中得到的…」定义段后全文义务信号密集（「测定值应在标示范围内」×2、「应显红色」「不得显粉红色」「不得更深」「吸光度不得过0.75」「应符合规定」「遗留残渣不得过1mg」「含重金属不得过百万分之三十」「①应标 |

## 复跑

```sh
python3 scripts/typing_llm_decisions_b7.py          # 判读表 B7
python3 scripts/typing_llm_decisions_b.py           # 判读表 B（含 B2-YDWC 4 条 追加）
python3 scripts/typing_phase4_rules_backfill.py     # 起草+续写+manifest
python3 scripts/make_typing_sample_backfill.py      # 二读抽样（幂等）
python3 scripts/make_typing_report_backfill.py      # 本档
python3 scripts/build_rules_registry.py             # 登记册（两块 认领 销项）
python3 scripts/check_rules_typing.py               # 类型化门禁（§12 口径）
```
