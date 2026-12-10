# CORRECTIONS — drug-reg-lean 公开修正记录

纪律（lean-canadian-law ④）：修正**不覆盖历史**，新旧数字并排；每批修正配
独立复核；本目录 report-01.md 等历史报告保持原文照录，修正只记在这里。

## #1 xref 状态档位：8 档 → 7 档

- 位置：README.md「文件」节 xrefs.jsonl 行
- 旧：**状态 8 档**（resolved / intra-resolved / … / unresolved-thislaw）
- 新：**状态 7 档**
- 原因：README 笔误。实数据 distinct status = 7
  （external / external-named / intra-dangling / intra-resolved / resolved /
  resolved-alias / unresolved-thislaw），门禁 `ALLOWED_XREF_STATUS` 亦为 7。
- 处置：README 现行文案已改；report-01 未涉及此数，不动。

## #2 首轮报告「其余 829 处全部归属」→ 824 归属 + 5 悬空

- 位置：checks/report-01.md §一「悬空引用」段
- 旧：悬空 19 + 7 = 26 处，**其余 829 处全部归属**
- 新：悬空 **31** 处（19 intra-dangling + 7 unresolved-本法 + **5 处新发现**），
  归属 **824** 处
- 5 处新发现：sj-sd-01 裁量基准 → ypstl-2002《药品管理法实施条例》
  第八十一~八十五条，target_doc 已归属但语料内悬空——**条例 2002 语料 80 条，
  施行文本 84 条，4 条差额待核**（另有第八十五条确属语料外？阶段二按施行
  文本逐条比对后定）。首轮按 target_doc 归属即计「已归属」，未做语料内核检，
  属检查通道盲区。
- 处置：report-01 原文照录不动；5 处进 Lean 悬空清单（S001 标签，
  triage-baseline F-表格归属族），条例 2002 截断待核挂阶段二。

## 复核节（2026-12-11 补签）

- 纪律：复核人不得是修正当批操作者；本仓单人批次的「独立」实现 =
  **异上下文复读**（主人已拍板，docs/phase3-design.md §2.4）。
- 复核人：**阶段三异上下文复核 worker**（Orca session
  777dc60e-576d-465e-a54c-a98f5fee2655，分支 review-stage3-cross-context）；
  复核人 ≠ 3-1/3-2 操作者（操作者在 design-lean-phase-3 会话）。
- 复核日期：**2026-12-11**。

### #1 状态档位 8 档 → 7 档：复核结论 = 属实

- 结论依据（异上下文独立重算）：xrefs.jsonl 855 条 distinct status 实测 7 档
  （intra-resolved 238 / resolved 297 / external 127 / resolved-alias 158 /
  external-named 9 / unresolved-thislaw 7 / intra-dangling 19）；
  `check_drug_corpus.py` 的 `ALLOWED_XREF_STATUS` 亦为 7 档。新旧并排记法如实。
- 附带发现（挂报协调人，不属修正行本身）：处置行「README 现行文案已改」
  **未落实**——`corpus/drug-reg-lean/README.md` 第 36 行在 main /
  lean-drug-law-phase2 / design-lean-phase-3 / 本分支四处均为「状态 8 档」，
  未见随本修正改写。待操作者补改或下批修正并账。

### #2 「其余 829 处全部归属」→ 824 归属 + 31 悬空：复核结论 = 属实

- 结论依据（异上下文独立重算）：恒等式 855 = 19（intra-dangling）+ 7
  （unresolved-本法）+ 5（新发现）+ 824（归属）对账通过；5 处新发现逐条核实为
  sj-sd-01 裁量表 → ypstl-2002 第八十一~八十五条（status=resolved 归属路、
  target_exists=false 语料内悬空）；**80 vs 84 差额记法如实**——语料侧
  ypstl-2002 实测 80 条（第一条…第八十条），84 为施行文本主张（离线不可全验，
  与 raw 引至八十五、「第八十五条或属语料外」的存疑记法相容），阶段二按施行
  文本逐条比对后定。
- 附核：sj-sd-01 → 条例共 7 处引用，其中第七十九/八十条 2 处 raw 含壳伪影
  （「第第七十九条条」），规范形（gen_lean_corpus 成文规则）在语料内可解析，
  计入 824 归属、不入 5 处新发现——与恒等式一致。

### 复核结论汇总

- #1 属实、#2 属实；#1 附带发现 1 项（README 处置行未落实，挂报）。
- 同批 3-3 精度抽样结论（详见 `checks/sampling-report-3-3.json`）：129/855
  = 15.1% 分层随机（seed 20261210），合并精度 **81.4% < 95%** 门槛，归属轴
  100%、raw 照录轴 81.4% 失分（24 条全部为 本法/本办法/本细则 统一改写或
  顿号并称拆分合成），退回错模式清单，本批语料与查找器不修。

### 2026-12-11 二次补签：3-3 五族修正重验（对应操作者分支 CORRECTIONS #3）

- 复核人：**阶段三异上下文复核 worker**（Orca session
  777dc60e-576d-465e-a54c-a98f5fee2655，分支 review-stage3-cross-context），
  与首次复核同人（退回单归属方自验修复，异上下文于操作者的
  design-lean-phase-3 修正会话）；复核日期：**2026-12-11**。
- 重验对象：修后 855 条 xrefs（design-lean-phase-3 分支 f0d70c8/e5159e2，
  恒等式 855 不变，新旧差异 666/855 条）。
- 重验结论：**PASS — 合并精度 100%（129/129）≥ 95% 门槛，过关**。
  口径：与上轮同 seed（20261210）同分层同法换批重抽 129 条（修后行序
  内容有变，实为换批），逐条对照原文两轴判定：raw 照录轴 129/129 全部
  逐字命中（壳规范形/规整命中 0 条）、归属轴 129/129 无一判错。
  补充：上轮 24 处失分点逐条复验 24/24 修复；全库 855 条扫描 raw 照录
  100%、归属严格一致 850 + 如实标注 5，零真异常。
  逐条判定见 `checks/sampling-report-3-3-reverify.json`。
- 定点三项复核：
  1. 条例 81-85 悬空 5 处——**如实成立**（target_exists=false 恰 5 处，
     79/80 两处 E2 修复归位 true，与 CORRECTIONS #2/#3 台账一致）；
  2. 短形法名 9 处未特定——**总数相符，构成记法一处微差**：实测
     条例×7 + 价格法×1 + 中医药法×1，#3 写作「条例×8 + 价格法×1」；
     不属精度失分，建议 #3 构成记法勘正（挂报，不退回）；
  3. G6/G8 人工判定记录（e4f4eaa）——**无矛盾**（修后 target=124 条
     的 7 处 xrefs 全部指向 ypfl-2019，与 G6 归属判定一致；2002 条例
     80 条与 81-85 悬空在修后语料维持原值，40 条置换映射判定继续有效）。
- 结论依据：异上下文独立重跑分层抽样与全库扫描（脚本口径与首次报告
  同构），逐条判定在档；语料与脚本零改动。