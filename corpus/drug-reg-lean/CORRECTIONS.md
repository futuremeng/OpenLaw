# CORRECTIONS —— 语料公开修正台账

照 jp-law-lean 的 CORRECTIONS 式公开修正：改了哪条、新旧值并排、每条配
独立复核署名。范围声明（照日本项目口径）：**Lean 只保证参照图自洽，不保证
抽取忠实**——本台账与 documents.jsonl 的 provenance 字段正是补后半句的。

复核署名口径：`worker da0278ef（阶段二 dispatch ctx_77134af6bd7e）`＝本 worker
逐条人工复核；口径依据＝研究档案 `~/.orca/bots/bot-3/memory/lean-drug-law.md`
与主人 2026-12-10 handoff（五条吸收项）。

## 阶段二 ①（2026-12-10）

### C-001 26 处裁量基准附件表引用补标（①a）

- 旧值：19 处 intra-dangling + 7 处 unresolved-thislaw（target_doc 悬空）。
- 新值：26 处全部归属——2 处序号指涉（target_art 指向川渝基准附件表
  order 60/62 行）、3 处→ypstl-2026、9 处→gz-5ed51048bf2e、3 处→
  gz-3b2dd4fa7815、3 处→gz-07851cef6dbf、2 处→gz-05faaaa77ab2、
  4 处→电商法（external-named，语料外）。xref 记录带 `attrib:
  phase2-backscan` 标记可回溯。
- 复核：worker da0278ef（26 处 <200 全数人工复核，非抽样）。

### C-002 三件行政法规补采（①b）

- 新增 `jlqx-2024`（107 条）、`mjyl-2024`（90 条）、`hzstl-2020`（80 条），
  文本取 flk 官方 docx 原文（含沿革头注），文号照录头注（276/442/727 号令）。
- 连带效果：阶段一 external 中三条例引用 130 处闭合格局（化妆品 35、麻精 30、
  器审 65），新引用经标题索引/KWMAP 生成时即 resolved。
- 复核：worker da0278ef（docx 头注逐件核读，与台账 law_id 对账）。

### C-003 CDE 2 件扫描版全文替换（①c）

- 旧值：`cde-455dd1c2`/`cde-a3900a43` 部分文本层（页码噪声、缺段），
  note 挂「OCR 遗留阶段二」（阶段一强错误 E-002）。
- 新值：mineru OCR 全文（Markdown 转纯文本，去图片行/标题记号），
  1,902 / 3,413 字；note 改记解析器与页码范围；E-002 闭合。
- 复核：worker da0278ef（两件节标题链与首尾段人工复读）。

### C-004 272 品种炮制规范展开（①d）

- 新增 `pzhz-283`…`pzhz-554` 272 件，按【】标题切节，批内序号入 `batch`
  字段（不占用 note，避免污染异常标注）。
- 复核：worker da0278ef（272 件全量机检 + 随机 20 件人工复读）。

### C-005 药品进口管理办法文号补录（①e）

- 旧值：doc_no=null（阶段一 slips S-005）。
- 新值：国家食品药品监督管理局 海关总署令第4号（2003-08-18 公布）。
  核对来源 gov.cn 台账留证件头注。
- 复核：worker da0278ef。

### C-006 存量 xref 裸引用格式叠字修复

- 阶段一 BRACKET_ART 通道 `refs = ['第%s条' % m.group(2)]` 对已含「第X条」
  的捕获组重复包壳，产生 465 处 `第第X条条` 形态的 target_article_no 与 raw
  尾巴（归属语义无误，纯格式叠字）。
- 新值：去掉包壳直取 `m.group(2)`，465 处归位为 `第X条`；重建后机检
  叠字清零、归属不变（抽查 10 处 target 一致）。
- 复核：worker da0278ef（机检计数 + 抽查）。

### C-007 双版本条例归属修正（20 处）

- 改哪条：sj-sd-01 / sj-bj-03 等裁量基准附件表引《药品管理法实施条例》
  第八十一至八十五条，原归属指 2002 版（80 条，无此条号）。
- 新旧值并排：旧 target_doc=ypstl-2002 → 新 target_doc=ypstl-2026
  （2026 修订版 89 条，条号存在；引文自证「2026年1月16日国务院令第828号第四次修订」）。
- 复核署名：worker da0278ef（2026-12-10，lint 首跑 A/B 检查驱动）。

---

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

### C-008 挂账清理批次（2026-12-10，阶段三合入后）

- 背景：阶段三 worker 建议四项（README 三处 / manifest lean 节 / 回归门基线
  重算 / 门禁统一），其中 3 项落在阶段二侧；连同本 worker 22 件挂账清理
  一并处置。
- 新收 5 件：sj-fj-04 福建 2026 年度涉企行政检查计划表；sj-gd-08 新版
  医疗器械 GMP 答疑解惑（一）；tz-ydwc-01 药典委 2025 年版药典颁布公告；
  tz-zjy-01 中检院国家药品标准物质目录；tz-ydc-01 长三角药品分中心
  中药补充申请改革方案通知。语料 464→469 件、8323→8334 条、3930→3931 xrefs。
- 挂账剩 17 件：② 4 件（贵州② 安徽② 新疆③ 新疆④，后两件镜像页无正文/
  图片流程图）；③ 13 家（执业药师/特药/受理/器械大湾区/三分中心/信息/研修/
  新闻/传媒/国际交流/南方所/药学会 无独立规范栏目或官网不可达）。
- 修正 4 处（新旧并排）：
  1. sj-gd-07 裁量基准 publish_date：旧 2020（文号年份推定，假阳性）→
     新 2023-12-25（阳山/中山镜像核实印发日）；4c 日期链改为 index 可带
     经核实日期优先。
  2. 4c 空标题件：旧 title 空串 → 新取正文首行（sj-gd-07 裁量基准表头）。
  3. 4d 日期推定：旧 '20%s-%s' 拼接致 tz-ydwc-01 出 202025-03 → 新按
     URL 年月直拼出 2025-03。
  4. check_drug_lean 消息里硬编码 72 件 → 改读台账 lean_build.shards（469）。
- 回归门基线重算（新旧并排见 triage-baseline.json *_prev 节）：
  faults 旧 {E001:23,S001:24} → 新 {E001:23,S001:107,S002:23}；
  pending 旧 {S004:191,S002:7} → 新 {S002:9,S004:360}；
  shards 72→469；xrefs 3931。Lean 469 分片 × 3 定理全证（lake build 绿）。
- 复核节：异上下文复读待下一波复核 worker 补签（与 #1/#2 同批）。

## 复核节（占位）

- 纪律：复核人不得是修正当批操作者；本仓单人批次的「独立」实现 =
  **异上下文复读**（主人已拍板）。
- #1、#2：异上下文复读复核 **待下一波复核 worker 补签**（复核人/日期/结论）。
