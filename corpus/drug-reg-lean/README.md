# drug-reg-lean — 中国药监法规 Lean 化·语料层

仿 Lexifina 对 US federal law 的 Lean 化路径，把中国药监法规做成
**条文级结构化语料**：统一 条/款/目 编号、逐件溯源、交叉引用索引、
四通道首轮检查。本目录是语料层（JSONL），**不入台账库**；台账侧的
规章文本已由 OpenLaw nbmgzh/govcn 通道入库，本目录的 doc_id 与
`documents.jsonl.openlaw_law_id` 互相对应。

**范围声明（照抄进口径）**：Lean 只保证参照图自洽，不保证抽取忠实。

## 构成（2,074 件 / 43,434,359 字 / 20,731 条 / 90,548 处交叉引用）

（合并态 2026-12-16 口径：含 112 修法历史底座新收 ypfl-2015 / ypstl-2024 /
ypsd-2024 三件与 144 修法史第二批 24 件（HIST2 另册）；类型化 1:1 已收口至
20,731 条＝全语料（分账 19,527 现行 + 1,204 历史，item 155，report-12）；
另 417 件公示/征求意见态已按 DRAFT 登记，见挂账总账 item 143；
item 178 三缺口取源批 新采 14 件 + item 193 残留 2 处 补采批 新采 5 件
（药典 2015 年版 4 部 与 2025 实施公告），恒等 重钉 见 CORRECTIONS
C-028/C-030）

| 层 | 件数 | 来源 |
|---|---|---|
| 法律 | 40 | 药品管理法 2019、疫苗管理法 2019（flk 官方 docx 存量）+ item 94 待采补采 38 法（bcfl 码系，flk 检索 API + 官方 docx） |
| 行政法规 | 21 | 实施条例 2002/2026 双版本 + 器审 276 号令 + 麻精 442 号令 + 化妆品 727 号令 + item 94 补采 16 法（含地方法规 3 件层级照录） |
| 部门规章 | 28 | 药品/器械/化妆品注册、生产经营、QMP/GSP、网络销售、召回、不良反应监测等（NMPA 规章栏目 + samr 外链，OpenLaw 台账条文级文本） |
| 指导原则 | 690 | CDE 指导原则专栏 20 件 + 分中心全量批次 670 件（器审长三角 598 + 药品大湾区 80 等，含附件全文离线解析，见 report-07 分中心栏） |
| 直属单位文件 | 634 | 核查中心 3 / 评价中心 4 / 药审 4 / 器审 3 / 分中心 4（含挂账清理批次补收 3 件）+ 阶段四 12 件（4 家记「无公开发文」）+ 分中心全量批次 595 件（7 家分中心官网栏目 + 人事栏全量）+ 药典委 公告 8 件（tz-ydwc-01…08，item 178/193） |
| 药典 | 12 | 2025年版 4 部 6,337 条（front-api 官方电子稿，item 178）+ 2020年版 4 部 5,556 条（PPRC 镜像 docx，item 178）+ 2015年版 4 部 5,673 条（GitHub 转录 实采 + 67号 目录 双源核对，item 193）——新档位 药典 先行入 check_drug_corpus 允许集合；待类型化 另册 在案 |
| 省级文件 | 552 | 31 省铺开：试点五省 20 件 + 26 省 ×4 件 + 苏粤裁量补 2 件 + 浙江炮制规范 272 品种 + 挂账清理批次补收 2 件 + 阶段四 155 件（甘肃 10 件补采 + 26 省扩量 ≥10 件/省）+ item 94 地方法规 3 件（层级照录） |
| 办事指南/流程文件 | 70 | 阶段四新档：受理指南 / 服务指南 / 办事流程 / 抽检公告、检查结果通告等程序性文件（新 level 档已同步 check_drug_corpus 允许集合） |

## 编号口径

- **条**：按原文照录（`article_no` = 第X条），`art_index` 为中文数字换算值；
- **款**：中文法无款号，`p_index` 为段内位置序号（1 起）；
- **项/目**：保留原文标记（（一）/1.），`item_index` 为出现序号；款内行首
  项标记归入前款；
- **节**：指导原则与通知类无条结构，按 一、二、… 切分（`art_id` 后缀 S）；
  细则/办法/程序类省级文件探测到条结构则按条切分（`structure: article`）；
  炮制规范品种按【名称】【炮制】…切节（`split_brackets`）；
- 通知+附件合并文允许条号重复（办法与检查细则各一套），`art_id` 带序号后缀区分。

## 文件

- `documents.jsonl` — 每件一条记录：标题、文号、层级、机关、公布/施行/失效、
  有效性、来源 URL、采集日期与方式、全文 sha256、条文数；直属单位文件另带
  `version_chain`（现行/征求意见稿/替代关系）；公示/征求意见态 417 件带
  `doc_status: DRAFT` + `doc_status_reason` 登记字段（现行态无字段，以字段
  有无区分；item 143，恒等式现行计数口径不随动）；
- `articles.jsonl` — 条文级：`art_id / doc_id / article_no / art_index / order /
  text / paragraphs[]`（款 → 项）；
- `xrefs.jsonl` — 交叉引用：《X》第Y条、法名+条、本法/本办法、顿号并称、
  同文裸引用五类模式，状态 7 档（resolved / intra-resolved / … / unresolved-thislaw，新旧并排见 CORRECTIONS.md #1）；
- `CORRECTIONS.md` — 公开修正台账（C-001…，改哪条、新旧值并排、独立复核署名）；
- `checks/errors-01.jsonl` — 首轮 12 条错误（强错误 2 / slips 10），分级与处置；
- `checks/report-01.md` — 首轮检查报告；
- `checks/report-02.md` — 阶段二 ① 遗留五项清账（E-002/S-005 闭合）；
- `checks/report-03.md` — 阶段二 ② 31 省铺开（挂账 6 件 + 归属遗留 88 处）；
- `checks/report-04.md` — 阶段二 ③ 直属单位首批（挂账 16 家）；
- `checks/report-05.md` — 阶段二 ④ lint 首跑（四检 + 归属修正 20 处）；
- `checks/report-06.md` — 挂账清理批次（阶段三合入后，5 件补收 / 17 件挂账，见 CORRECTIONS C-008）；
- `checks/report-07.md` — 阶段四（item 88：31 省补量 + 直属缺口 24 家逐项处置 + 办事流程级 70 件，见 CORRECTIONS C-009）；
- `checks/report-08.md` — 挂账清零 + 待采闭环（item 94：intra-dangling 1,346 分族处置 + 待采闭环 + 小挂账逐项，见 CORRECTIONS C-011/C-012）；
- `checks/report-09.md` — 阶段四规则类型化二读并排报告（item 95/101）；
- `checks/report-10.md` — 阶段五缺口清理批（item 110：取源台账处置 + 条例 2002 差额销项 + figureSlip 机械化两检，见 CORRECTIONS C-014）+ logic 族开检（item 111）与合并态复跑补记 + 阶段五收尾批（item 143：四件发现二读裁决 + 公示稿 272 件 DRAFT 登记 + 冲突标记修复）；
- `checks/report-11.md` — 阶段四规则类型化 B 层（item 116：1,939 件 12,802 条六族 1:1 + 分族二读 150 行）；
- `checks/figureslip-sample.csv` — figureSlip 盲区人工抽样首轮 100 处（seed=110，口径成文见 report-10 第四节）；
- `manifest.json` — 恒等式（sha256/字节/记录数）+ 编号口径 + 来源通道；
- `checks/fault-family-mapping.json` — 五族故障映射表（item 97，STANDARDS 0.1 对齐的
  单一事实源：产出器与门禁第七段共读）；
- `checks/source-reconciliation.json` — 取源钉死对账（formalisation sources × 台账 + 语料留证回补分档；阶段五后兜底策略定案 fallback_policy 在案）；
- `results/faults.{csv,jsonl}` + `summary.json` + `checked-sample.csv` — STANDARDS §4/§5
  统一产出（故障登记 / family×basis 计数 / 分层抽样核对单）。
- `rules.jsonl` — 阶段四规则类型化（item 95）：A 层 35 件逐条 1:1 四类
  规则层（rule_id / type / 来源 art_id / 原文片段 / 起草依据；义务/许可/
  定义/罚则 + 如实登记的非规则）；既有四文件语义零改动，恒等式走
  manifest.phase4_typing 新增段；范围声明：类型化是「起草+二读」的判断层，
  不是 kernel 证明层；
- `checks/typing-*` — 类型化产物：llm-drafts 判读表（477 条无信号条文）、
  coverage 覆盖度表、sample 二读抽样（140 条，seed 可复现）、
  second-read 异家族复核结论（opencode/Qwen4-35B）、report-09 并排报告；
- `checks/logic-findings-01.jsonl` + `checks/report-10.md` — 阶段五 logic 族
  首跑发现（合并态 86 行 = 82 + 4，强错 18 / slip 68，family=logic + kind +
  severity 字段）与并排报告；`checks/logic-kinds-criteria.md` 为六 kind 判据与
  盲区边界入档（含 invertedRule 不可机检判据）；`checks/logic-second-read*.{jsonl,json}`
  为二读产物（82 件首跑波错率 32.9%；item 143 续记波 logic-second-read2.jsonl
  4 件 2 right / 2 wrong，错率 50.0% 并排续记不合并）；

## 复跑

```sh
export OPENLAW_DATA=/path/to/OpenLawData
python3 scripts/build_drug_corpus.py    # 重建（需 /tmp/drug、/tmp/drug2 与 /tmp/drug3 采集工件）
python3 scripts/lint_drug_corpus.py     # ④ 四检 lint（出 report-05）
python3 scripts/check_drug_corpus.py    # 校验门禁（manifest 恒等式/唯一性/归属/在位）
# 阶段三新增入口（Lean 证明层）：
python3 scripts/gen_lean_corpus.py      # 语料→Lean 生成器（重算 fault 统计）
python3 scripts/check_drug_lean.py      # Lean 层独立门禁（台账/回归门/lake build）
python3 scripts/test_seeded_faults.py   # seeded 埋错测试（删条→回归门红等 3 例）
# 标准对齐入口（item 97）：
python3 scripts/build_standards_outputs.py  # formalisation.json + results/* 产出
python3 scripts/test_recall_seeded.py       # 埋错召回率按 kind + 负控制 4 例
OPENLAW_DATA=/path/to/OpenLawData python3 scripts/reconcile_sources.py  # 取源对账（阶段五后含语料留证分档）
OPENLAW_DATA=/path/to/OpenLawData python3 scripts/backfill_phase5_gaps.py  # 阶段五：sha 补录 + 留证回补（幂等）
python3 scripts/register_draft_corpus.py      # 阶段五收尾（item 143）：公示稿 272 件 DRAFT 状态登记（幂等，生成器组装段同源）
python3 scripts/check_drug_corpus.py --figureslip-only  # figureSlip 机械化两检单跑（seeded 用）
# item 94 挂账清零与待采闭环入口：
python3 scripts/close_item94_xrefs.py   # item 94 归属修正批（干跑 --dry-run / 实跑）
python3 scripts/collect_item94_laws.py  # item 94 待采补采批（flk 通道，按件数序）

# 阶段四规则类型化（item 95，独立门禁脚本，不改动上面既有段）：
python3 scripts/gen_typing_llm_drafts.py  # LLM 判读表（477 条无信号条文）
python3 scripts/typing_phase4_rules.py    # 机器起草 + 覆盖度 + manifest.phase4_typing
python3 scripts/make_typing_sample.py     # 二读抽样（140 条，seed 固定）
python3 scripts/make_typing_report.py     # report-09 并排报告（二读交付后）
python3 scripts/check_rules_typing.py     # 类型化独立门禁
# 阶段五 logic 族检查（item 111，不改动上面既有段）：
python3 scripts/check_logic_family.py    # logic 六 kind 机检（出 logic-findings-01；增量落盘断点续跑）
# 阶段六·指南引法验实 lint（item 147，不改动上面既有段，五文件只读）：
python3 scripts/lint_guide_anchors.py --spec corpus/drug-reg-lean/checks/lint-spec-guide-2026-12-15.json  # 指南 lint（出 guide-lint.{json,md}，内嵌三 spec 回归复跑）
python3 scripts/check_guide_lint.py    # 指南 lint 独立门禁（恒等／分级对账／负控制 N1-N3）
# 阶段六·双语对读试点（item 150，不改动上面既有段，语料只读）：
python3 scripts/make_bilingual_ledger.py  # 双版本对读（出 checks/comparison-ledger.jsonl＋bilingual-report.md＋spec，可复跑）
python3 scripts/check_bilingual.py      # 双语对读独立门禁（零扰动／对读恒等／分级对账／负控制 N1-N2）
```

## 挂账总账（挂账清理批次后 2026-12-10；阶段四后 2026-12-14；阶段五收尾后 2026-12-15）

- ② 4 件：贵州② 安徽② 新疆③（镜像页无正文）新疆④（正文为图片流程图）；
  福建④ 广东④ 已于清理批次补收；阶段四无变化；
- ③ 原 13 家：执业药师中心、受理中心、器械大湾区分中心、三分中心
  （京津冀/华中/西南）、研修中心、健康传媒、南方所、药学会 8 家已于
  阶段四补收；特药检查中心、信息中心、新闻宣传中心、国际交流中心
  4 家记「无公开发文」销项（见 report-07 第四节）；③ 清零；
- 阶段四新增挂账（46 处）：各省短正文/无附件/清单导航页候选
  （贵州 10、黑龙江 4、江西 6、广东 5 等），另有甘肃受理指南/裁量
  基准 2 类无公开栏目记「无公开发文」（见 report-07 第六节）；
  分中心全量批次新增挂账 17 处（ydcdei 短正文转载件 16 + 另 1 处），
  另有器审长三角审评资讯 63 件为资讯类非发文未入（见 report-07 分中心栏）
  ——**阶段五定案**：不入库（资讯类非发文、无文号无规范力无条结构，
  定案理由成文见 report-10 第五节），挂账转定案；
- 归属遗留 130 处 slips 级（含挂账清理批次新增 2 处悬空）：裁量表/附件表
  「本法第X条」近邻无法名，随 lint 批处（report-03/05/06）；
- **item 94 归属修正批后（2026-12-14）**：intra-dangling 1,346→7（分族
  处置 2,194 条，见 report-08 第一节 / CORRECTIONS C-011）；余 7 处 +
  通用名族 15 处 如实挂账（裸条号无发文语境可归）；待采面实名化后
  2,874 处 / 265 目标，按件数优先补采见 report-08 第二节；
- **item 94 待采补采批后（2026-12-14）**：补采 57 法 + 语料内同名闭合
  20 法，待采 2,784→1,057 处、索引 621→342（C-012）；余 169 法 / 880 处
  如实挂账（顺延 112 / flk 无档 52 / 下载件异常 4 / 非条文级 1）；
- 强错误 E-001（条例 2002 按 2001 法编号）保留为双版本历史证据，错位面已
  由 ④ C 层并排覆盖。
- **阶段五收尾（item 143，2026-12-15）**：两笔挂账销项——① 合并态新增
  4 件发现（LOG-CONF-060…063）异上下文独立二读裁决 2 right / 2 wrong
  （发现并排保留，误报判据入档）；② 公示稿 272 件按 S-006 口径 DRAFT
  登记（417 件带 doc_status 字段，恒等式现行计数口径不动，门禁第 11 段
  验三方恒等）；另修复合并提交 d608dfd 遗留在 report-10.md 的冲突标记
  （phase4 侧重复尾部与 report-11.md 逐行一致，去重无丢失）。剩余挂账：
  contradiction/impossibleRule 语义盲区待 rules 层建表、invertedRule 待
  形式化开检、二读 unsure 2 例、predictive power 剩余待圈范围不动。
- **阶段五（item 110，2026-12-14，C-014 / report-10）**：条例 2002 条数
  差额销项——语料 80 条 vs flk 官方 2019 合文本 80 条逐条核对全绿；
  2002 原文实测 86 条（旧记 84 勘正），差额 6 条 = 2016 一次修订删条
  （版本间正常删条非语料缺口）。取源台账 1,936 件留证回补 + 277 件
  兜底定案；figureSlip 机械化两检入门禁第 8 段。

## 已知边界（首轮，详见 checks/）

- 裁量表 → 条例 2002 第八十一~八十五条 5 处悬空（阶段三 72 件语料下新发现，
  出自 CORRECTIONS.md #2；阶段二 ④ 已按「2002 无此条号而 2026 有」改指
  2026 修订版 20 处，见 CORRECTIONS C-007）；条例 2002 语料 80 条 vs
  施行文本差额——**阶段五销项**（C-014：2002 原文 86 条实测，2016 修订
  删 6 条后 80 条，语料与官方合文本逐条对齐，旧记 84 勘正）；
- 强错误 2 条：条例 2002 按 2001 法编号（23 处引用错位风险，2026 版已并行入库）、
  CDE 扫描版 2 件待 OCR——**阶段二均已闭合**（E-002 OCR 全文替换、E-001 保留
  双版本证据）。23 处法名裸引归属改指 tz-ydc-222 转载版——**阶段五核实
  已执行**（C-014：23/23 resolved 且 raw 照录）。