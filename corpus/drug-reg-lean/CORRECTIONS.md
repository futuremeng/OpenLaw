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

## 复核节（占位）

- 纪律：复核人不得是修正当批操作者；本仓单人批次的「独立」实现 =
  **异上下文复读**（主人已拍板）。
- #1、#2：异上下文复读复核 **待下一波复核 worker 补签**（复核人/日期/结论）。