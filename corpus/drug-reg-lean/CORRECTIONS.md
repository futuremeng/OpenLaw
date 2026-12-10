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