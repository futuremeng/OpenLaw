# report-12 — 修法史第二批类型化（item 155，2026-12-16 起草；24 件 1,204 条全量）

## 范围声明

类型化是「起草+二读」的判断层，**不是 kernel 证明层**；
证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_hist2 与既有
四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件
语义零改动；本批只新增 rules.jsonl 修法史第二批段（续写不重写）与
checks/typing-*-h2 产物，恒等式不破。续记 report-11 之后。

## 路线

- 对象＝修法史第二批 24 件（历史版本 17 件 + 修改决定 7 件），逐条
  1,204 条 1:1 类型化；rules.jsonl 达 20,731 条＝全语料 1:1
  （**分账：现行 19,527 + 历史 1,204**）；
- 机器起草＝母法族模式优先（复用 A 层 typing_phase4_rules 的段级信号
  与首段主导裁决；义务含推荐性技术课予判法照抄 B 层波）+ LLM 判读补
  （无信号 235 条 + 修改决定覆写 5 条 = 240 条逐条登记理由；判读表
  checks/typing-llm-drafts-h2.jsonl）；修改决定 7 件沿 ypsd-2024#A001
  先例，正文主导功能覆写为非规则·SX；
- 独立二读＝异上下文异家族复核人（opencode/Qwen4-35B-A3B，与 A/B 层
  同一复核人），输入仅 checks/typing-sample-h2.jsonl；三文体族分层
  抽样 120 行（seed 20261216 可复现，宇宙 1,204 见 meta）；
- 机器稿修一轮后定稿：①修改决定 7 件取证片段锚回正文主导功能行
  （首轮二读 flagged 附件混入行）；②ypsc-2004#A060 理由键 JS→SX 修正；
  修后 8 受影响行复二读全 agree。行号键控产出；2 行复核人转录
  rule_id 笔误以批输入行号为准（verdict 对正确行成立）。

## 分族 1:1 计数表

| 族 | 文体 | 件 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |
|---|---|---|---|---|---|---|---|---|
| H2-LAW | 法律历史版本+法律修改决定（ypfl 系 5 件） | 5 | 157 | 17 | 4 | 55 | 41 | 274 |
| H2-REG | 行政法规版本+修改决定（ypstl 系 4 件） | 4 | 109 | 4 | 6 | 33 | 16 | 168 |
| H2-RULE | 部门规章版本+修改决定（15 件） | 15 | 537 | 29 | 18 | 66 | 112 | 762 |
| **合计** | | **24** | **803** | **50** | **28** | **154** | **169** | **1204** |

起草来源：规则模式 964 条 / LLM 起草 240 条。

## 独立二读：分族错率实测与止损线

| 族 | 手标 | 二读行 | 错行 | 行级字段错率 | 成本止损线（二读>手标一半） | 错率止损线（>16.05%%） |
|---|---|---|---|---|---|---|
| H2-LAW | 274 | 35 | 4 | 11.4% | 未触发 | 未触发 |
| H2-REG | 168 | 36 | 1 | 2.8% | 未触发 | 未触发 |
| H2-RULE | 762 | 49 | 2 | 4.1% | 未触发 | 未触发 |
| **合计** | **1204** | **120** | **7** | **5.8%** | 未触发 | 未触发 |

- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：总体
  **5.8%**（7/120 行），低于 B 层波 10.7% 水平；
  分歧 7 / 片段不忠实 1 / 依据不足 1，机器稿类型分歧保留、
  复核并排在案（沿 report-11 口径）。
- 止损线两道按族设：①成本线（二读成本超过手标一半即停，沿加拿大版）
  三族全部**未触发**（最大 H2-RULE 49 行 ≪ 381 行）；②错率线
  （item 155 任务卡预设：族错率超 B 层波 10.7%% 的 1.5 倍即 16.05%%
  停该族查因）三族**未触发**（最高 H2-LAW 11.4%%）。

## 分账恒等

| 段 | 条数 | 状态 |
|---|---|---|
| 现行（A 层 6,540 + B 层 12,802 + 修法历史 185） | 19,527 | 1:1 在位 |
| 修法史第二批历史（item 144 另册认领收口） | 1,204 | 1:1 本批收口 |
| **rules.jsonl 合计** | **20,731** | **= 全语料 articles 1:1** |

## 机器起草与二读结论并排

| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |
|---|---|---|---|---|---|
| R-hlwy-2004#A023 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A007 | 义务 | rule-pattern | agree | — | — |
| R-ypjyxk-2017#A011 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2016#A053 | 许可 | rule-pattern | agree | — | — |
| R-ypfl-2013#A050 | 义务 | rule-pattern | disagree | 定义 | 首句「列入国家药品标准的药品名称为药品通用名称」系「X为Y」式定义句，与次句「不得」义务信号同段并存；依主导序 定义>义务，主导类型应判定义，机器仅取次级义务标记 |
| R-ypfl-2013#A063 | 非规则 | llm-draft | agree | — | — |
| R-gzjd-2017#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A086 | 非规则 | llm-draft | agree | — | — |
| R-ypsc-2004#A056 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2016#A004 | 义务 | rule-pattern | agree | — | — |
| R-ypsc-2017#A058 | 非规则 | llm-draft | agree | — | — |
| R-ypjg-2003#A033 | 罚则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A035 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2013#A096 | 罚则 | llm-draft | agree | — | — |
| R-ypfl-1984#A049 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2016#A077 | 定义 | rule-pattern | agree | — | — |
| R-ypjg-2003#A030 | 义务 | rule-pattern | agree | — | — |
| R-ypjyxk-2004#A034 | 非规则 | llm-draft | agree | — | — |
| R-ypjg-2003#A032 | 义务 | rule-pattern | agree | — | — |
| R-ylqxjy-2014#A066 | 非规则 | llm-draft | agree | — | — |
| R-ypgsp-2013#A103 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A069 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A056 | 非规则 | llm-draft | agree | — | — |
| R-ylqxjy-2017#A067 | 非规则 | llm-draft | agree | — | — |
| R-ypgspjd-2016#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2016#A027 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A084 | 罚则 | rule-pattern | agree | — | — |
| R-ypgsp-2013#A187 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2013#A035 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A059 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2016#A061 | 罚则 | rule-pattern | agree | — | — |
| R-ypjyxk-2004#A014 | 义务 | rule-pattern | agree | — | — |
| R-ypsc-2017#A059 | 非规则 | llm-draft | agree | — | — |
| R-ylqxjy-2014#A005 | 非规则 | llm-draft | agree | — | — |
| R-ypjgjd-2012#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A064 | 罚则 | rule-pattern | agree | — | — |
| R-ypfl-2001#A028 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2013#A088 | 罚则 | rule-pattern | agree | — | — |
| R-ylqxsc-2017#A073 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A021 | 许可 | rule-pattern | agree | — | — |
| R-ypfl-2001#A013 | 许可 | rule-pattern | agree | — | — |
| R-ypstl-2016#A017 | 义务 | rule-pattern | agree | — | — |
| R-ypsc-2017#A015 | 定义 | rule-pattern | agree | — | — |
| R-ypfl-2001#A072 | 义务 | rule-pattern | agree | — | — |
| R-hlwy-2017#A006 | 许可 | llm-draft | agree | — | — |
| R-ypjg-2003#A045 | 非规则 | llm-draft | agree | — | — |
| R-ylqxsc-2014#A071 | 非规则 | llm-draft | agree | — | — |
| R-ypjyxk-2004#A012 | 义务 | rule-pattern | agree | — | — |
| R-hlwy-2004#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A106 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2016#A045 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A044 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A032 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2013#A101 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A043 | 许可 | rule-pattern | disagree | 非规则 | 首段「国家实行药品储备制度」系制度宣示（非规则），第二段「可以紧急调用」为许可授予信号但非首段主导；依首段主导功能应判非规则，机器摘录落在第二段许可行而非首段主导信号行。 |
| R-ypstl-2016#A065 | 罚则 | rule-pattern | agree | — | — |
| R-ypfl-2001#A081 | 罚则 | rule-pattern | agree | — | — |
| R-hlwy-2017#A029 | 非规则 | llm-draft | agree | — | — |
| R-hlwy-2004#A029 | 非规则 | llm-draft | agree | — | — |
| R-ypsc-2017#A013 | 非规则 | llm-draft | agree | — | — |
| R-ypgsp-2013#A036 | 义务 | rule-pattern | agree | — | — |
| R-ylqxsc-2014#A035 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A064 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2016#A069 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A039 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A044 | 义务 | rule-pattern | disagree | 非规则 | 首段『国务院有权限制或者禁止出口』主语为国务院，系权力授予而非对相对人的行为规范；「禁止」为「有权」的宾语（权能内容），不构成义务信号；ZQ 职权配置归非规则。 |
| R-ypfl-1984#A015 | 许可 | rule-pattern | disagree | 义务 | 首段『可以出售…国家另有规定的除外』为授权表述，不在许可信号清单（发证/核发类）内；首段主导信号按序为次段『不得出售中药材以外的药品』之义务，主导序义务>许可，应判义务。 |
| R-ypsc-2004#A060 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A038 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A016 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2016#A080 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2016#A034 | 义务 | rule-pattern | agree | — | — |
| R-ypsc-2017#A060 | 非规则 | llm-draft | agree | — | — |
| R-ylqxsc-2014#A047 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A058 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2013#A011 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-1984#A010 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A093 | 罚则 | llm-draft | agree | — | — |
| R-ypstl-2016#A068 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2016#A009 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-dec-2016#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A037 | 义务 | rule-pattern | agree | — | — |
| R-ylqxjy-2014#A062 | 定义 | rule-pattern | agree | — | — |
| R-ylqxsc-2014#A072 | 非规则 | llm-draft | agree | — | — |
| R-ypjyxk-2017#A034 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A037 | 非规则 | llm-draft | agree | — | — |
| R-ypjyxk-2017#A007 | 许可 | llm-draft | agree | — | — |
| R-ypsc-2004#A024 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A013 | 义务 | rule-pattern | agree | — | — |
| R-ypgsp-2013#A087 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2013#A090 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2016#A067 | 义务 | rule-pattern | disagree | 罚则 | 段内含「责令」与「依法给予行政处分」（制裁）等罚则信号，按主导序 罚则>义务，主导功能为赔偿追偿与行政处分之罚则性处置；machine_type 仅据「应当」判义务，未触及罚则主导信号。 |
| R-ypjyxk-2017#A013 | 定义 | rule-pattern | agree | — | — |
| R-ypjyxk-2004#A033 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2002-1#A082 | 罚则 | llm-draft | agree | — | — |
| R-hlwy-2017#A010 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2016#A035 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-2001#A102 | 定义 | rule-pattern | agree | — | — |
| R-ypfl-dec-2015#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A014 | 义务 | rule-pattern | agree | — | — |
| R-ypfl-dec-2013#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2013#A106 | 非规则 | llm-draft | agree | — | — |
| R-ylqxsc-2017#A061 | 罚则 | llm-draft | agree | — | — |
| R-hlwy-2017#A002 | 定义 | rule-pattern | agree | — | — |
| R-ypjg-2003#A029 | 许可 | rule-pattern | disagree | 义务 | 「可以申请复验」非许可授予标记（无发证/经批准授予），第二行「应当…作出复验结论」为明确义务信号，按主导序 义务>许可，主导功能为复验处理义务而非许可授予。 |
| R-ypfl-1984#A060 | 非规则 | llm-draft | agree | — | — |
| R-ypstl-2016#A016 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-dec-2019#A001 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2001#A025 | 义务 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A018 | 许可 | rule-pattern | agree | — | — |
| R-ypsc-2004#A002 | 定义 | rule-pattern | agree | — | — |
| R-ypfl-2001#A100 | 罚则 | rule-pattern | agree | — | — |
| R-ypstl-2016#A042 | 义务 | rule-pattern | agree | — | — |
| R-ypjyxk-2017#A035 | 非规则 | llm-draft | agree | — | — |
| R-ypfl-2013#A019 | 义务 | rule-pattern | agree | — | — |
| R-ylqxjy-2014#A065 | 许可 | llm-draft | disagree | 非规则 | 主导功能为经营范围按分类目录核定之技术程序记载（JS），「核定」「确定」非许可授予标记，machine_type 许可不成立；draft_basis 以「核定」论证许可授予，标记与类型不匹配，不足以复现裁决。 |
| R-ypfl-2001#A075 | 罚则 | rule-pattern | agree | — | — |
| R-hlwy-2004#A002 | 定义 | rule-pattern | agree | — | — |
| R-ypstl-2002-1#A078 | 义务 | rule-pattern | agree | — | — |

## 复跑

```sh
python3 scripts/typing_llm_decisions_hist2.py     # 判读表 H2
python3 scripts/typing_phase4_rules_hist2.py      # 起草+续写+manifest
python3 scripts/make_typing_sample_h2.py          # 二读抽样（幂等）
python3 scripts/make_typing_report_h2.py          # 本档
python3 scripts/check_rules_typing.py             # 类型化门禁（HIST2 口径）
```
