# STANDARDS 对齐（item 97）—— 药监法规语料 × awesome-formal-law 家族共享标准 0.1

对象标准：lexifina/awesome-formal-law `STANDARDS.md`（家族共享标准草案 0.1，
2026-12 快照，共 7 条）。对齐日 2026-12-14，语料快照 2,028 件 / 19,342 条 /
7,523 处交叉引用（as_of 同日；阶段五 item 110 缺口清理批更新）。

单一事实源：`corpus/drug-reg-lean/checks/fault-family-mapping.json`（五族映射
表）——产出器 `scripts/build_standards_outputs.py` 与门禁
`scripts/check_drug_corpus.py` 第七段共读它；映射表里没有的 family/kind 不放行。

复跑：

```sh
python3 scripts/build_standards_outputs.py     # formalisation.json + results/*
python3 scripts/check_logic_family.py          # 阶段五 logic 族六 kind 机检（→ checks/logic-findings-01.jsonl）
python3 scripts/test_recall_seeded.py          # 埋错召回率 + 负控制（含阶段五 seed-L1…L4）
python3 scripts/check_drug_corpus.py           # 门禁（含第七段对齐校验 + 第八段 figureSlip 两检 + 第九段修法历史 + 第十段 logic 合法性）
# 取源对账（阶段五后含语料留证分档；回补脚本幂等）：
OPENLAW_DATA=/path/to/OpenLawData python3 scripts/backfill_phase5_gaps.py
OPENLAW_DATA=/path/to/OpenLawData python3 scripts/reconcile_sources.py
```

## 一、已映射

七条标准逐一落地情况：

| # | 标准 | 落地 |
|---|---|---|
| 1 | 项目自述 | 仓根 `formalisation.json`：jurisdiction `CN`；scope `["statutes","regulations"]`（词表无 guidance/notices 项，指导原则 690、直属单位 627、省级 549、办事流程 70 件为规章的实施性/程序性文件，随 regulations 档，scope_note 如实说明）；as_of 2026-12-14；sources 2,027 件（去重后；逐件映射自 documents.jsonl provenance 字段，阶段五后 277 件 sha 记 null 附兜底口径）；levels `["structure","references"]`（按实际——rules 层已抽取建表但未经内核证明，不虚报）；prover `lean 4.36.0`（与 lean/lean-toolchain 同源，门禁互校）；results 指向 `corpus/drug-reg-lean/results/`；licence 代码 Apache-2.0 / 数据 CC-BY-4.0（官方文本公有领域，见 DATA-LICENSE.md） |
| 2 | 五族故障映射 | 见下表与映射表 `ledger` 节 |
| 3 | basis 标注 | proved / mechanical / reading 三档，口径写死在映射表 `basis_rules`；**reading 永不 proved**（门禁卡两道：行级不得挂 kernel 声明 + 汇总级无混格） |
| 4 | 统一产出 | `results/faults.csv` + `faults.jsonl`（3,665 行）+ `summary.json`，11 列齐（id,family,kind,basis,citation,official_url,words,target_citation,explanation,lean_decl,as_of）；生成器可复跑，不手改语料 |
| 5 | 精度/召回/负控制 | 见下文三节数字 |
| 6 | 信任基线 | 见下文 |
| 7 | 取源钉死 | 见下文对账 |

### 五族映射（errors-01 十二错 + 挂账各条）

自有 kind 按 STANDARDS §2 保留并映射到族；映射不了的单列（未映射节）。

| 台账 | 族 / kind | basis | 说明 |
|---|---|---|---|
| E-001 版本错位 | reference / wrongReference | mechanical | 目标条存在但 2019 重排号后非原指（自有标签 E001，Lean 闭规则 versionAligned）；根因属 outdated 已注记。C-010 后 23 处归属迁至 tz-ydc-222 转载版，E001 现行计数 0，双版本历史证据保留 |
| S-001 裸引悬空 | reference / danglingRef | mechanical | 裁量表/附件悬空（自有标签 S001）；26 处归属复核见 CORRECTIONS C-001 |
| S-002 本法归属失败 | reference / danglingRef | mechanical | 语料内悬空路 basis=proved（内核 decide），外部待采路 basis=mechanical（无表可查） |
| S-003 合并文重复条号 | numbering / duplicateDesignation | mechanical | 已带 .数字 后缀处置，designationsUnique 定理内核复核（实例行 basis=proved） |
| S-004 语料外待采 | reference / danglingRef | mechanical | 目标现实存在、语料缺采——覆盖缺口而非文本故障 |
| S-006 草案状态 | outdated / **draftStatus**（自有 kind） | mechanical | 标准 expired/staleName 均不确贴，自有 kind 归 outdated 族；征求意见中 128 + 修订中 17 + 公示稿 272（item 143 扩登记）= 417 件 |
| S-008 并称省写法名 | wording / missingWord | **reading** | 缺词义仍清晰，人工复读发现（reading 永不 proved 的活例） |

标准 kind 未用到的：refToInactive（悬空目标均为「编号错位/缺采」非「废止迁移」话术）、
wrongWord/extraWord/punctuation、staleName/heldUnconstitutional。
（logic 族六 kind 已于阶段五 item 111 开检，见下文缺口 ③ 销项。)

### family×basis 计数（results/summary.json 同源）

| family × basis | 行数 | 构成 |
|---|---|---|
| reference × proved | 2,151 | 语料内悬空 S001 1,355 + S002 796（内核 decide 证「被引条号不在目标条序表中」；前提抽取忠实，人工抽样兜底） |
| reference × mechanical | 946 | 外部待采 942（S002 9 + S004 933）+ 台账 4 行 |
| numbering × proved | 313 | 合并文重复条号带后缀实例（designationsUnique） |
| numbering × mechanical | 2 | designationGap 1（条例 2002 差额）+ 台账 S-003 行 |
| outdated × mechanical | 147 | 草案状态 145 + expired 1（条例 2002 被替代）+ 台账 1 行 |
| wording × reading | 1 | 台账 S-008 行 |
| logic × any | 0 | results/faults.jsonl 未入行；阶段五首跑发现在 `checks/logic-findings-01.jsonl`（82 行，basis 全 mechanical），并入 faults 待下批生成器批次 |
| （未映射）× mechanical | 5 | 未映射台账行 |

## 二、未映射（单列）

| 台账 | 原因 | 处置状态 |
|---|---|---|
| E-002 扫描版文本层缺失 | 采集类（语料完整性，非法律文本故障） | C-003 已 OCR 闭合 |
| S-005 文号缺失 | 采集类（documents 元数据缺口） | C-005 已补录闭合 |
| S-007 压缩包未展开 | 采集类（语料完整性） | C-004 已展开 272 品种闭合 |
| S-009 罚则倍数口径 | 非故障类（rules 层建表原料） | 已确认，建表待做 |
| S-010 列举+兜底特征 | 非故障类（结构特征登记） | 已确认，建表待做 |

口径：五族回答「读者对法律文本故障的提问」；采集完整性与建表原料不进故障
登记，留台账与 CORRECTIONS。未映射行在 faults.jsonl 中 family 留空、门禁按
映射表 unmapped 名单放行。

## 三、缺口（阶段五三批统一合入后；①②④ 已处置（110），③ 已开检销项（111），⑤ 如实保留，⑥ 底座已建（112）、剩余待圈挂账）

1. ~~**取源对账缺口**（第 7 条）~~ **已处置（阶段五，C-014 / report-10 第一二节）**：
   原 1,936 件无台账逐件留证——处置后分档：台账三法命中 92 件（含部门规章
   28 件 sha 补录后命中）+ 语料留证回补 1,936 件（三件套 1,659 / 兜底 277，
   回补落盘 OpenLawData/provenance/corpus/）+ 缺口 0。**兜底策略定案**：
   ① 源文件在位且 sha 未钉 → 必须补（可复算）；② 采集时已钉 sha → 三件套
   够用；③ 通道无离线源文件形态（实采 innerText）→ full_text_sha256 钉住
   实际持有文本，够用；④ 上游仍在需逐字节核对 → 补采复算。成文在
   source-reconciliation.json `fallback_policy`。formalisation.json sources
   同步（生成器复跑）。明细：`checks/source-reconciliation.json`。
2. ~~**figureSlip 语义盲区**（第 5 条）~~ **已部分机械化（阶段五，report-10 第四节）**：
   已解析族 6,335 处入门禁第 8 段两检（raw 与目标条号一致检 + 并称条号
   量纲存在检，现行 0 违例）；seeded seed-D 召回 0/1 → 1/1。**剩余盲区边界**：
   raw 与目标自洽但义项非原指的语义错引（需 rules 层，与 ③ 同待开检）；
   人工抽样口径：每批次分层随机 100 处复读「语境 ↔ 目标条号义项」，首轮
   100/100 right（`checks/figureslip-sample.csv`，seed=110）。
3. ~~**logic 族未开检**~~ **已开检销项（阶段五，item 111 / report-10）**：四优先 kind
   （circular/contradiction/conflictingDefinition/gap）+ impossibleRule 机检子集
   已落 `scripts/check_logic_family.py`，首跑 82 发现按强错/slip 分级出
   `checks/report-10.md`（强错 18 / slip 64），二读错率 32.9%（续记
   阶段四 10.7% 口径，不合并）；判据与盲区边界入档
   `checks/logic-kinds-criteria.md`。残留：contradiction/impossibleRule
   两通道语义盲区（主语归属/表格并段）精度 0 并排在案，invertedRule
   不可机检判据已入档，均待 rules 层语义形式化后重跑。
4. ~~**条例 2002 条数差额**~~ **已销项（阶段五，report-10 第三节 / C-014）**：
   语料 80 条 vs flk 官方 2019 合文本 80 条逐条核对全绿；2002 原文实测 86 条
   （xzfg 历史版本，旧挂账「84 条」勘正），差额 6 条 = 2016 一次修订删去
   原第三十二、四十八、四十九、五十、五十一、七十五条——版本间正常删条
   非语料缺口，designationGap 挂账销项。
5. ~~**公示稿 272 件未入 DRAFT 登记**~~ **已销项（阶段五收尾，item 143 /
   report-10 收尾批补记）**：浙江炮制规范公示批 272 件按 S-006 口径扩登记
   （生成器过滤集扩充 + 逐件 doc_status/doc_status_reason 字段，417 件
   DRAFT 态与现行态以字段有无区分；恒等式现行计数口径不随动，
   manifest draft_registry 节另立登记，门禁第 11 段验三方恒等）。
6. ~~**predictive power 未做**~~ **底座已建（阶段五，item 112 / C-015 /
   `docs/predictive-power.md`）**：global-law 式「每修法一提交」历史底座
   落地（documents 版次链 + formalisation history 节，门禁第九段验恒等），
   复算样板三流转跑通（实施条例 10 年命中 0.1304 实信号）。**剩余待圈
   范围挂账**（ypfl 1984/2001/2013 本文、ypstl 2002/2016 本、部门规章
   修改决定 flk 无档）。

**阶段五顺带销项**：条例 23 处法名裸引归属改指 tz-ydc-222 转载版——核实
已执行（C-014：23/23 resolved 且 raw 照录，C-010 归属定案/C-013 核验成立）；
器审长三角审评资讯 63 件不入库——定案理由成文（report-10 第五节，
资讯类非发文，挂账转定案）。

## 精度（第 5 条，checked-sample.csv 同源）

分层随机抽样（seed=97，每层上限 100、不足全取）：

| 层 | 池 | 抽 | 判定 |
|---|---|---|---|
| reference × proved | 2,151 | 100 | 100 right（独立复核：按 citation 重放 xrefs、目标条序表重算悬空） |
| reference × mechanical | 946 | 100 | 100 right |
| numbering × proved | 313 | 100 | 100 right（后缀在位复核） |
| numbering × mechanical | 2 | 2 | 2 right（人工：CORRECTIONS #2 在案） |
| outdated × mechanical | 147 | 100 | 100 right（validity/expire 字段复核） |
| wording × reading | 1 | 1 | 1 right（人工复读） |

**精度 403/403 = 1.000，Wilson 95% 区间 [0.991, 1.000]**。台账 12 行 + GAP 行
人工逐条核对（worker 读 errors-01.jsonl、CORRECTIONS.md、report-01~07 与语料
实况后写入静态判定表），全部 right。另人工抽读 3 条 REF 行复读源条文含
raw 片段确认。核对方法与署名在 checked-sample.csv 逐行。

## 召回（第 5 条，test_recall_seeded.py 同源）

seeded 埋错（复制语料按已知方式破坏）各 kind 捕获率：

| kind | 埋法 | 捕获 | 率 |
|---|---|---|---|
| danglingRef | 删被引条（ypfl-2019 第五十二条） | ✅ 回归门红 | 1/1 |
| danglingRef | 悬空引用改指存在条号 | ✅ S001 1355→1354 | 1/1 |
| duplicateDesignation | 合并文 art_id 去后缀 | ✅ designationsUnique 定理红 | 1/1 |
| figureSlip | 已解析引用改指异条 | ✅ 语料门禁第 8 段 raw 与条号一致检红（阶段五后捕获；Lean 参照图仍漏检） | 1/1 |

负控制（内置错误声明，内核必须拒绝）4/4 全红：NC-1 declared 故障清单删一条、
NC-2 待采索引删一条、NC-3 declared 标签改错、NC-4 无后缀重复条号。

## 信任基线（第 6 条）

- 工具链：`leanprover/lean4:v4.36.0`（corpus/drug-reg-lean/lean/lean-toolchain；
  formalisation.json prover 同源，门禁互校）。
- **native_decide：未用**。三定理（danglingInternal / externalIndex /
  designationsUnique）全部 `by decide`，内核解释器归约，不经过编译代码。
- **sorry：0**（生成器产物无 sorry；`grep -w sorry` 仅命中根注释「无 sorry」字样）。
- `#print axioms`（Ypfl2019 实测，生成器同构适用于全部分片）：
  `danglingInternal / externalIndex / designationsUnique` 均依赖
  `[propext, Classical.choice, Quot.sound]` —— 标准三 axiom，无 sorryAx、
  无自定义 axiom。
- 范围声明不变：**Lean 只保证参照图自洽，不保证抽取忠实**；忠实性由
  checked-sample 抽样与 CORRECTIONS 复核署名兜底。

## 对账命令（第 7 条）

```sh
OPENLAW_DATA=/path/to/OpenLawData python3 scripts/reconcile_sources.py --write
```

台账缺失时（离线/无姊妹仓）报缺失 + 指引，不静默跳过；已落盘的对账结果
`checks/source-reconciliation.json` 随仓分发，门禁只核其自洽。