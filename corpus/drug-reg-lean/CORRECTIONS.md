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

## #3 3-3 退回单：查找器五族错模式修正（raw 照录优先）

- 背景：异上下文复核 worker 抽样 129 条精度 81.4% < 95% 门槛，失分全在 raw
  照录轴；错模式清单 `checks/sampling-report-3-3.json`（归复核 worker，分支
  review-stage3-cross-context）。
- 新旧对照（查找器 `scripts/build_drug_corpus.py`，重建后 855 条恒等式不变）：
  - **E1 本法族改写 188 处**：旧 raw 合成「本法+条号」→ 新照录原文：
    并称首项带原文前缀（「本办法第十四条」），非首项为「第X条」逐字片段
    （相邻改写 149 + 本法族并称拆分 38 + 非本法族并称 1）。
  - **E2 壳伪影 465 处 + 陈旧 target_exists 290 处**：旧首项包壳「第第X条条」
    写入 raw 与 target_article_no、存在性按壳形误判 → 新逐字捕获组规范形，
    target_exists 按规范形计算（285 处 false→true 归位）；余 5 处 false 如实
    （条例 81–85 悬空，#2 同族 4 条差额待核，合并时随 C-007 改归属 ypstl-2026）。
  - **E3 档位错标 55 处**：法名已特定且语料外 → external-named（旧误标
    resolved-alias 49 + 本文条号回落 intra-resolved 6）。档位分布新旧：
    intra-resolved 238→232 / resolved-alias 158→109 / external-named 9→64，
    其余 4 档不变。
  - **E4 短形法名 28 处**：新字段 `title_resolved`（接口 A 只加不改，条件附加）
    按上下文补特定化全称，限同后缀族（《条例》→ 最近《X条例》，不跨到
    《X办法》）；19 处特定化，9 处如实留未特定（条例×8 + 价格法×1，
    上下文无全称）；简称照录不动。
  - **E5 已登记族**：E001 23 处 / 条例缺口 5 处维持台账登记不动；附带效应：
    规范形后 23 处错位点目标条号全部在 2019 法表内命中（错位是内容错位
    非条号悬空），lint 台账 dangling_in_family 22→0 随 3-5 重跑更新。
- 验证：抽样 24 处失分点全数复验通过（raw 逐字命中源文）；fault/待采统计
  与基线恒等（E001 23 / S001 24 / S002 7 / S004 191，档位重标不改族归属）。
- 处置：xrefs.jsonl 重建 + 四文件恒等式更新 + Lean 模块重生成；复核待
  异上下文重验精度 ≥95%。

## 运转记录

- 2026-12-10（阶段三 3-4，worker fb7890b0）：
  - 修正纪律运转：#1、#2 两批修正 100% 带新旧并排与处置行；独立复核节
    按异上下文复读实现，#1、#2 待 3-3 同波复核 worker 补签（占位保留）。
  - 埋错固定项进固定门禁顺序：seeded 3 例（删引用 / 改故障标签 /
    去 art_id 后缀）作为 scripts/check_drug_lean.py 第五段 e) 内置，
    固定 a→e 顺序执行，3 例必全抓；入口：python3 scripts/check_drug_lean.py。
  - 3-5 草案 lint 落地：《药品管理法实施条例（修订草案征求意见稿）》
    （国家药监局综合司 2022-05-09，FGWJ-2022-10066）锚点验实 100%：
    181 条条号连续、引法 36 处全验实、2002 条例 80 条锚点全存在，
    十缺口清单 checks/regulation-draft-lint-report.md（强错误 0，
    slips 2：tag 裸条号 1 处 + 置换对应 80 条待人工抽样）。本批不产生
    修正。版本纪律：草案版本号锚定于 scripts/lint_regulation_draft.py
    常量 + 台账 sha256，版本变动整体重跑不增量；原件 .doc 与逐字文本
    留证于 checks/regulation-draft-2022-05-09.{doc,txt}。

- 2026-12-11（阶段三 3-3 退回单，worker fb7890b0）：五族错模式修正落查找器
  （#3 新旧对照），xrefs 重建 855 条恒等式不变，Lean 重生成后基线恒等
  （fault/待采统计不动），README 第 36 行 8 档→7 档落实（#1 处置行补实）；
  3-5 草案 lint 按新 xrefs 整体重跑；精度重验交异上下文复核 worker。

## 复核节（占位）

- 纪律：复核人不得是修正当批操作者；本仓单人批次的「独立」实现 =
  **异上下文复读**（主人已拍板）。
- #1、#2：异上下文复读复核 **待下一波复核 worker 补签**（复核人/日期/结论）。