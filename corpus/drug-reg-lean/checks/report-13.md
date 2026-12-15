# report-13 — 修法历史（尾批）独立二读收口（item 176，3 件 185 条，抽样 44 行）

## 范围声明

类型化二读是「起草+二读」的判断层，**不是 kernel 证明层**；
证明只覆盖 art_id 实在与恒等式。既有四文件与 rules.jsonl
（20,731 条，分账 19,527 现行 + 1,204 历史）零改动；本批只
新增 checks/typing-*-hist 产物、report-13 并登记册 3 块
append-only 收口（unclaimed→done），起草行不重构。续记
report-12 之后。

## 方法

- 对象＝登记册 3 块 unclaimed 修法历史（item 116 尾批：
  ypfl-2015 104 条 / ypstl-2024 80 条 / ypsd-2024 1 条，
  共 185 条已 1:1 起草、独立二读未做）；
- 复核人＝pi-coding-agent（**异上下文**：185 条起草为
  item 116 会话脚本模式 + LLM 判读，复核人未参与起草；
  异家族复核沿 report-09/11 系谱：复核人≠起草者）；
- 条文分层抽样 44 行（seed 20261217 可复现；件×类型 11 层，
  件配额 24/19/1 按条数比例，ypsd-2024 全量 1 行）；输入仅
  checks/typing-sample-hist.jsonl（不看起草推理，判读表在旁
  不干扰）；
- 判据沿 154/155 波：首段主导功能；段内主导序
  罚则>定义>义务>许可；权能授予/制度宣示归非规则；许可授予
  限发证/经批准类（授权表述「可以出售」不入许可信号）。

## 分件 1:1 计数与二读错率

| 文体族 | 件 | 手标 | 二读行 | 错行 | 分歧 | 行级字段错率 | 成本止损线（>手标一半） | 错率止损线（>16.05%） |
|---|---|---|---|---|---|---|---|---|
| HIST-LAW | ypfl-2015 | 104 | 24 | 2 | 2 | 8.3% | 未触发 | 未触发 |
| HIST-REG | ypstl-2024 | 80 | 19 | 2 | 2 | 10.5% | 未触发 | 未触发 |
| HIST-RULE | ypsd-2024 | 1 | 1 | 0 | 0 | 0.0% | 全量复读 | 未触发 |
| **合计** | 3 件 | **185** | **44** | **4** | **4** | **9.1%** | 未触发 | 未触发 |

- ypsd-2024 全量 1 行：成本线手标一半为 0.5，1 行名义超出，
  系**全量复读无削减空间**，如实记不触发（最低成本即全量）；
- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：
  总体 **9.1%**（4/44 行），介于修法史第二批波 5.8% 与
  B 层波 10.7% 之间的同量级区间；分歧 4 / 片段不忠实 0 /
  依据不足 0，机器稿类型分歧保留、复核并排在案（沿 report-12
  口径）；4 行分歧均系**同文先例可稽**的机器主导信号漏取：

| rule_id | 机器类型 | 起草来源 | 复核类型 | 先例 |
|---|---|---|---|---|
| R-ypstl-2024#A067 | 义务 | rule-pattern | 罚则 | ypstl-2016#A067 同文（155 波：分歧→罚则） |
| R-ypfl-2015#A044 | 义务 | rule-pattern | 非规则 | ypfl-2001#A044 同文（154 波：分歧→非规则） |
| R-ypfl-2015#A021 | 许可 | rule-pattern | 义务 | ypfl-1984#A015 同文（155 波：分歧→义务） |
| R-ypstl-2024#A075 | 义务 | rule-pattern | 罚则 | 处分主导同类（155 波 A067 判法延伸） |

## 错率续记台账（并排不合并）

| 波 | 错率 | 分母 | 口径 | 出处 |
|---|---|---|---|---|
| 续记波 | 32.9% | 27/82 | logic 发现首跑波（82 件全量二读，report-10） | 在案 |
| 续记波 | 50.0% | 2/4 | logic 收尾批（4 件新出发现，report-10 补记） | 在案 |
| 续记波 | 70.6% | 12/17 | logic 新出发现波（17 件，report-10 续记） | 在案 |
| 续记波 | 5.8% | 7/120 | 修法史第二批（120 行三文体族分层，report-12） | 在案 |
| **item 176 尾批** | **9.1%** | 4/44 | 修法历史 3 件 44 行条文分层二读 | 本档 |

五波分母不同（logic 发现件数 82/4/17 与 二读行数 120/44），
**并排续记不合并**；A 层 10.7% 与 B 层 10.7% 类型化波在类型化
台账（typing-second-read-result{,-b}.json）另册在案。

## 机器起草与二读结论并排

| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |
|---|---|---|---|---|---|
| R-ypstl-2024#A055 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A024 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A059 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A029 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A029 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A072 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A008 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A061 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2024#A076 | 罚则 | llm-draft | agree | — | — |
| R-ypfl-2015#A070 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A044 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A019 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A083 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2024#A071 | 罚则 | llm-draft | agree | — | — |
| R-ypfl-2015#A055 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A053 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A087 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2024#A057 | 许可 | llm-draft | agree | — | — |
| R-ypfl-2015#A057 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A079 | 定义 | rule-pattern | agree | — | — |
| R-ypfl-2015#A027 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A067 | 义务 | rule-pattern | disagree | 罚则 | 段内含「承担部分或者全部赔偿费用」追偿处置与「依法给予行政处分」（制裁）信号，按主导序 罚则>义务，主导功能为赔偿追偿与行政处分之罚则性处置——与 ypstl-2016#A067 同文（155 波裁决：分歧→罚则）；机器仅据「应当」判义务，未触及主导处置信号。 |
| R-ypfl-2015#A044 | 义务 | rule-pattern | disagree | 非规则 | 「国务院有权限制或者禁止出口」主语为国务院，系权力授予而非对相对人的行为规范；「禁止」为「有权」的宾语（权能内容），不构成义务信号；沿同文 ypfl-2001#A044 裁决（154 波：分歧→非规则），ZQ 职权配置归非规则。 |
| R-ypstl-2024#A018 | 许可 | rule-pattern | agree | — | — |
| R-ypfl-2015#A020 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2015#A063 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A021 | 许可 | rule-pattern | disagree | 义务 | 首段「可以出售中药材，国务院另有规定的除外」系授权表述，非发证/经批准授予类许可标记；主导信号按序落次段「不得出售中药材以外的药品」之义务，主导序 义务>许可——沿同文 ypfl-1984#A015 裁决（155 波：分歧→义务）。 |
| R-ypfl-2015#A066 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A089 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2024#A080 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2024#A075 | 义务 | rule-pattern | disagree | 罚则 | 首段主导功能为法律责任章之善意免罚处置：没收假药劣药与违法所得（财产性处置）并免除其余处罚，罚则性处置主导，按主导序 罚则处置>「应当」义务表层；机器仅据「应当」判义务，未触及没收/免除主导信号。 |
| R-ypfl-2015#A041 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A025 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A097 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2015#A092 | 义务 | llm-draft | agree | — | — |
| R-ypfl-2015#A094 | 罚则 | llm-draft | agree | — | — |
| R-ypfl-2015#A010 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A039 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2024#A007 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A056 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2015#A068 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2024#A022 | 义务 | rule-pattern | agree | — | — |
| R-ypsd-2024#A001 | 非规则 | llm-draft | agree | — | — |

## 复跑

```sh
python3 scripts/make_typing_sample_hist.py   # 抽样（幂等）
python3 scripts/make_hist_verdicts.py        # 裁决落盘（幂等）
python3 scripts/make_typing_report_hist.py   # 本档+result（幂等）
python3 scripts/build_rules_registry.py      # 登记册收口
python3 scripts/check_rules_typing.py        # 类型化门禁
python3 scripts/check_rules_registry.py      # 登记册门禁
```
