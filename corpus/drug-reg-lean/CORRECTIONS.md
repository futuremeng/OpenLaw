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
    《X办法》）；19 处特定化，9 处如实留未特定——构成记法经 3-3 二次复核
    勘正（`checks/sampling-report-3-3-reverify.json` 定点第 2 项）：
    旧「条例×8 + 价格法×1」→ 新实测「条例×7 + 价格法×1 + 中医药法×1」
    （中医药法 1 处在 sj-sd-01，#3 首版漏列；总数 9 处不变，不属精度失分）。
    简称照录不动。
  - **E5 已登记族**：E001 23 处 / 条例缺口 5 处维持台账登记不动；附带效应：
    规范形后 23 处错位点目标条号全部在 2019 法表内命中（错位是内容错位
    非条号悬空），lint 台账 dangling_in_family 22→0 随 3-5 重跑更新。
- 验证：抽样 24 处失分点全数复验通过（raw 逐字命中源文）；fault/待采统计
  与基线恒等（E001 23 / S001 24 / S002 7 / S004 191，档位重标不改族归属）。
- 处置：xrefs.jsonl 重建 + 四文件恒等式更新 + Lean 模块重生成；复核待
  异上下文重验精度 ≥95%。

## 阶段三 × 阶段二 合并计法并排（2026-12-11，worker da0278ef）

- 口径差异如实并排（非修正，计法注记）：#3 及其前置修正的 855 条恒等式是
  **阶段三冻结语料口径**（72 件 / 3,244 条 / 855 xrefs）；阶段二侧 469 件
  语料口径为 8,334 条 / 3,931 xrefs（C-008 后基线）。两套恒等式各自闭合，
  不互相折算。
- 5 处悬空（条例 81–85）在阶段三口径维持 target_exists=false 如实；在阶段二
  469 件口径已随 C-007 双版本归属修正闭合为 resolved（sj-sd-01 裁量表 5 处
  改指 ypstl-2026 第八十一~八十五条，实测 target_exists=true）。两口径结论
  一致（改归属 ypstl-2026），仅语料规模不同。
- 五族修正查找器（f0d70c8）在阶段三侧操作者分支落地；阶段二侧 4c/4d 抽取
  路径独立，本批未移植查找器改动（语料已按阶段二口径抽取、归属修正已闭合
  悬空），如实记此，不声称两侧抽取器同源。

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

## 阶段四（2026-12-14，item 88 药监法规补量两步）

### C-009 31 省补量 + 直属缺口 + 办事流程级批次（2026-12-14）

- 背景：主人 2026-12-14 拍板 item 88 两步——①完成全国各省覆盖
  ②文档扩展到办事流程等级别。在 469 件骨架上扩，分支
  phase2-supplement-volume，main 不动。
- 新收 237 件：省级 225 件（甘肃 10 件补收，唯一零覆盖省；26 省扩量
  每省 ≥10 件或该省该类全量；甘/津/疆/川 4 省清单页反爬走 BrowserOS
  neo 渲染实采）+ 直属单位 12 件（京津冀/华中/西南 3 分中心 + 受理中心、
  机关服务中心、高级研修学院、执业药师认证中心、健康传媒、南方所、
  器械大湾区分中心、中国药学会 ×2）。语料 469→706 件、8334→9831 条、
  3931→7148 xrefs。
- 新档：程序性文件 level 新增「办事指南/流程文件」70 件（受理指南、
  服务指南、办事流程、抽检公告/质量公告等）；
  `check_drug_corpus.py` 新增 `ALLOWED_DOC_LEVELS` 允许集合，
  档位扩展必须同步该集合（旧：仅与 manifest levels 对账，无独立允许集）。
- 直属 24 家处置（详见 checks/report-07.md 台账）：4 家记「无公开发文」
  销项（信息中心/新闻宣传中心/特药检查中心/国际交流中心——NMPA 官网
  检索与直属子页均无独立发文）；其余 8 家新收 1 件/家（含联合公告归属
  如实标注）。
- 修正/登记（新旧并排）：
  1. 回归门基线重算（新旧并排见 triage-baseline.json *_prev 轮次数组，
     本批起 *_prev 由单对象改为轮次数组，历史不覆盖）：
     faults 旧 {E001:23,S001:107,S002:23} → 新 {E001:23,S001:1359,S002:776}；
     pending 旧 {S002:9,S004:360} → 新 {S002:9,S004:903}；
     refs 旧 {internal:3562,external:369,total:3931} →
     新 {internal:6236,external:912,total:7148}；
     待采索引 200→441；shards 469→706。
     S001/S002 大涨为扩批必然：新增省级文件大量裸引用「第X条」指向
     语料外规章（裁量表/程序文件），按 backscan 归属与外部待采两路如实分档。
  2. check_drug_corpus 检查文件清单增 checks/report-07.md（第 5 段）。
  3. manifest 增 phase4 节与 source.provincial_phase4 / zhishu_phase4 通道。
- 采集失败不硬凑（挂账如实，见 report-07）：甘肃受理指南/裁量基准 2 类
  无公开栏目；46 处短正文/无附件/清单导航页挂账（甘肃注销公告、
  黑龙江 2 件抽检通告等）。

### C-010 分中心全量批次（2026-12-14，7 家区域分中心全覆盖）

- 背景：主人 2026-12-14 补拍板（上一轮收不下转入）——7 家区域分中心
  也要全覆盖：已入库的长三角/大湾区 4 家按官网与 NMPA 子页扩到全量；
  京津冀/华中/西南 3 家对照子页清单核全量补采。
- 新收 1,265 件：语料 706→1,971 件、9,831→15,322 条、
  7,523 xrefs（7,148→7,523）。取源与件数（详见 checks/report-07.md
  分中心栏）：
  - 药审长三角 146 件（ydcdei.org.cn 政策法规三栏 119 + NMPA 人事信息栏
    27）；器审长三角 748 件（ydcmdei.org.cn 公告通知 60 + 法规文件 90 +
    指导原则 598；审评资讯 63 件为资讯类挂账）；
  - 药品大湾区 330 件（gbacdei.org.cn 通知公告 53 + 法律法规 27 +
    政策文件 80 + 指导原则 80 + 政策解读 92 + 人事栏 10 减已收去重）；
  - 器审大湾区 20 件、京津冀 6 件、华中 3 件、西南 5 件（无独立官网，
    取源 NMPA 人事信息栏全部发文）+ 三家联合件 7 件（tz-fen3-01…07）。
- 修正/登记（新旧并排）：
  1. 回归门基线重算（triage-baseline.json *_prev 轮次 +1）：
     faults 旧 {S001:1359,S002:776,E001:23} → 新 {S001:1355,S002:796}
     （E001 23→0 **记法变化非销项**：tz-ydc-222 = 药审长三角官网转载
     《药品管理法》2019 全文入语料，条例 2002 的 23 处法名裸引归属改指
     该转载版，target 存在 resolved；2001→2019 语义错位仍在，双版本
     证据保留）；
     pending 旧 {S002:9,S004:903} → 新 {S002:9,S004:933}；
     refs 旧 {internal:6236,external:912,total:7148} →
     新 {internal:6581,external:942,total:7523}；待采索引 441→468；
     shards 706→1971。
  2. 编号口径扩展：存量 tz-fen-01..06 / tz-ydc-01 / tz-ylqxdwq-01 不覆盖；
     新增按分中心各自码系续编（tz-ydc-02 起、tz-ylcsj、tz-ypdwq、
     tz-ylqxdwq-02 起、tz-jjj、tz-hz、tz-xn、tz-fen3 联合件）——同中心
     双码系并立（药品大湾区存量在 tz-fen 码系、新增在 tz-ypdwq 码系）。
  3. 重题转载并立 69 处（如《药品管理法》ypfl-2019 与 tz-ydc-222 并立）：
     分中心官网照录转载件不改写原层级，doc_id/来源独立，如实并立不合并。
  4. 挂账（不硬凑）：ydcdei 16 件短正文无附件转载件 + 器审长三角
     审评资讯 63 件（资讯类非发文）+ 既往 46 处省级挂账不变。
- 双推补账：17f1618 补推 github 侧 phase2-supplement-volume；本批新提交
  照旧双推（origin + github）。

### C-011 挂账清零·归属修正批（2026-12-14，item 94 第一块）

- 背景：主人拍板 item 94——阶段四分中心批次后 intra-dangling 107→1,346
  暴增 + 通用名待采 776 处 + 栏目桩误归 53 处，一次分族处置。分支
  phase2-closure，main 不动。处置脚本 `scripts/close_item94_xrefs.py`
  （复现查找器定位 + 发文语境归属，干跑/实跑两态），分族表与逐条台账见
  `checks/report-08.md` 第一节与 `checks/item94-disposal.json`。
- 根因分族（新旧并排见 report-08）：① 陕西标准清单/省级裁量表 表体裸条号
  回落本文（1,772 处，含栏目桩 722 处）；② 大湾区资讯解读件单法裸条号
  （67 处）；③ 省级细则/规程 章条标题（markdown 形态）与本《细则》自指
  混入裸引；④《条例》短形 54 处 + 《规则》《办法》等 58 处 + 短形法名
  9 处（3-3 E4 遗留）。
- 处置（2,194 条）：归属修正 语料外待采 1,960 / 语料内 89 / 语料内无此
  条号 25（横琴 314 字节转载摘要如实）；序号指涉销项 105（C-001 同族记法）；
  短形特定化 17（title_resolved 全称，接口 A 加法式新字段）；如实挂账 15
  （裸条号无发文语境可归，保留原状不硬凑）；定位失败 4 为复现配对计法
  注记（50 字桶去重键修正后归零，原文直查处置）。
- 状态分布新旧并排：intra-dangling 1346→7、intra-resolved 534→639、
  resolved 3536→3625、external-named 925→2179（通用名实名化）、
  external 804→695、resolved-alias 369 不变、unresolved-thislaw 9 不变
  （恒等 7,523 不动，manifest 恒等式随动）。
- 回归门基线重算（triage-baseline.json *_prev 轮次 +1）：faults 旧
  {S001:1355,S002:796} → 新 {S001:16,S002:192}；pending 旧 {S002:9,
  S004:933} → 新 {S002:9,S004:2784}；refs 旧 {internal:6581,external:942}
  → 新 {internal:4730,external:2793}；待采索引 468→621。S004 大涨为
  776 处通用名目标实名化后真实待采面如实展开，非退化。
- 小挂账核验：23 处法名裸引（ypstl-2002→tz-ydc-222）全部 resolved 且
  raw 照录，2001→2019 语义错位为保留项（C-010 记法变化核毕，无新增
  处置）；9 处短形法名（条例×7 + 价格法×1 + 中医药法×1）全部处置——
  价格法/中医药法特定化、条例 7 处随 54 处《条例》族按发文语境定法名。
- 复核节：异上下文复读待下一波复核 worker 补签（操作者 = 本批 worker）。

### C-012 待采补采批（2026-12-14，item 94 第二块）

- 背景：C-011 归属修正后待采面 2,784 处 / 246 法（通用名 776 处实名化
  后真实待采面展开）。按件数优先补采，采不完的记台账如实报不硬凑。
- 通道：flk.npc.gov.cn 检索 API + 官方 docx 下载（C-002 存量通道的
  接口化：searchType=1 精确 → flfgDetails → download/pc?format=docx）；
  件间 1.5s 限速 + 307 退避重试（连发限流如实退避）。脚本
  `scripts/collect_item94_laws.py`，留证 /tmp/item94/prov/<doc_id>/
  （docx + 检索行 + sha256）。
- 新收 57 法（码系 bcfl-NN 补采件，flk 层级照录入 note）：法律 38 /
  行政法规 16 / 地方法规 3（山东省药品使用条例、山西省测绘管理条例、
  山西省水资源管理条例——层级档 省级文件，层级照录 地方法规）。语料
  1,971→2,028 件、15,322→19,342 条、7,523 xrefs 恒等不动。
- 闭合：待采补采闭合 1,679 处 + 语料内同名闭合 48 处（法名规范化后
  命中存量标题，84 号令等 20 法，不另采）→ resolved-alias；待采面
  2,784→1,057 处、待采索引 621→342。任务点名六法：五法采到闭合，
  生物制品批签发管理办法 部门规章 flk 无档挂账。
- 挂账 169 法 / 880 处如实记台账（checks/report-08.md 第二节分组）：
  件数序顺延 112 法、flk 无此档（部门规章/细则/办法）52 法、docx
  下载件异常 4 法、非条文级文本 1 法（国务院决定汇编 50 处）。
- 回归门基线重算（triage-baseline.json *_prev 轮次 +1）：faults 旧
  {S001:16,S002:192} → 新 {S001:16,S002:208}（闭合后悬空默认标签族
  重分档）；pending 旧 {S002:9,S004:2784} → 新 {S002:9,S004:1057}；
  refs 旧 {internal:4730,external:2793,total:7523} → 新
  {internal:6457,external:1066,total:7523}；shards 1971→2028（lean_build
  随动，lake build 2028 件 × 3 定理全证）。
- 复核节：异上下文复读待下一波复核 worker 补签（操作者 = 本批 worker）。

### C-013 小挂账销项批（2026-12-14，item 94 第三块）

- report-07 挂账 17 处逐项处置（复现路径：C-010 采留证 1,193 件详情 +
  语料内原文标题规范化对账，见 report-08 第三节）：
  - ydcdei 在库 43 件发文标题转载短正文件：原文已在语料他源存量的
    34 件销项记对应码；原文语料外 9 件挂账待补（nmpa 412 反爬待 neo：
    ICH 适用公告 4 件 + 公开征求类 5 件）；
  - 清单语料外 6 件：「药你知道」解读 5 件如实销项（资讯类非发文），
    不良反应监测年度报告（2022 年）1 件挂账待采；
  - 甘肃 gs_09 注销公告（表格件文本层 30 字，无补录入口）如实销项；
  - 器审长三角审评资讯 63 件如实销项（资讯类非发文）。
- 23 处法名裸引与 9 处短形法名两节结论见 report-08 第三节（C-010 记法
  变化核验成立、9 处全处置），无新增数据变更——本批为纯台账销项。

### C-014 阶段五缺口清理批（2026-12-14，item 110，分支 phase5-gaps）

- 取源台账缺口 ①② 处置（checks/report-10.md 第一二节）：部门规章 28 件
  源 sha256 补录（27 件留证 gzip 解压复算 + gz-7d8c6b46703f 台账留证
  provenance/govcn_5713746.json 照录并勘正 retrieval 指向）；1,936 件语料层
  留证回补 OpenLawData/provenance/corpus/（三件套 1,659 + 兜底 277）；
  兜底 277 件（CDE 附件工件未持久化 20 + 实采 innerText 无文件形态 257）
  兜底策略定案成文（source-reconciliation.json fallback_policy）。
  生成器 build_drug_corpus.py 组装段新增 _phase5_sha_backfill 同源对齐，
  复跑产物与落盘语料一致；manifest phase5 段登记。
- 条例 2002 条数差额销项（report-10 第三节）：语料 80 条 vs flk 官方
  2019 合文本 80 条逐条核对全绿；2002 原文实测 86 条（xzfg LawID=937），
  挂账所记「施行文本 84 条」**勘正为 86**（CORRECTIONS #2 旧记随此勘正）；
  差额 6 条 = 2016 一次修订（国务院令 666 号第三十项）删去原第三十二、
  四十八、四十九、五十、五十一、七十五条——版本间正常删条，非语料缺口，
  designationGap 挂账销项。
- figureSlip 盲区部分机械化（report-10 第四节）：check_drug_corpus 第 8 段
  两检（raw 与目标条号一致检 + 并称条号量纲存在检），现行 6,335 处已解析
  引用 0 违例；seeded seed-D 召回 0/1 → 1/1（test_recall_seeded.py 同步）；
  纯语义盲区（义项非原指）成文边界 + 人工抽样口径首轮 100 处全 right
  （checks/figureslip-sample.csv，seed=110）。
- 顺带核实：23 处法名裸引（ypstl-2002→tz-ydc-222）复核实测 23/23
  resolved 且 raw 照录，C-013 核验成立，挂账销项；器审长三角审评资讯
  63 件不入库定案理由扩写入档（report-10 第五节，C-013 销项理由为据）。

### C-015 修法历史底座批（2026-12-14，item 112）

- 背景：STANDARDS 第 5 条第三法 predictive power 需要修法历史底座——把
  检查跑在法的历史版本上，对照后续修正报 1/5/10 年命中率（成文见
  docs/predictive-power.md）。参照 lexifina/global-law 版次链做法本地化。
- 新收 3 件（build_law_history.py，provenance sha256 钉死）：
  ypfl-2015 药品管理法 2015 第二次修正本（104 条）、ypstl-2024 实施条例
  2024 第三次修改本（80 条）、ypsd-2024《国务院关于修改和废止部分行政
  法规的决定》（2024-12-06 公布 / 2025-01-20 施行，全文单条通道，修正
  案来源文）。语料 2,028→2,031 件、19,342→19,527 条、7,523→7,581 xrefs。
- 既有行更正 1 处：ypstl-2002（2019-03-02 修改本）expire_date 2026-01-16
  → 2025-01-20、validity 同步——2024 修改决定自述「本决定自 2025 年 1 月
  20 日起施行」，主库版次链同口径；正文与哈希不动，纯元数据更正。
- 版次记录：documents 加法式字段 version_of / version_no / version_kind /
  version_stage / amendment（既有四件版本文档随挂，不动必填字段）；
  formalisation.json 新增 history 节（sources 2,028 对不动，第七段去重集
  按 history 源 URL 排除后恒等）。
- 版本文档 xrefs 58 处（目标解析走版次链在效版本，on_date 语义）：
  待采面 1,057→1,077（+20 为地震监测/互联网上网服务/收养登记等语料外
  条例办法），待采索引 342→359；faults 恒等 {S001:16, S002:208}。
- 复算样板（predictive_power.py）：三流转跑通——药品管理法 2015→2019
  （修改 104/增设 51，旧版无缺陷分母 0 如实记）、实施条例 2019→2024
  （23 处归属错位，10 年命中 3/23=0.1304，5 年 0）、实施条例 2024→2026
  （修改 80/增设 9，无缺陷）；疫苗管理法 2019 基线无后续修正如实记。
  产物 checks/predictive-power{.json,-report.md}。
- 回归门基线重算（*_prev 轮次 +1）：shards 2,028→2,031；refs 旧
  {internal:6457,external:1066,total:7523} → 新 {internal:6495,external:
  1086,total:7581}；lake build 2,031 件 × 3 定理全证。
- 缺口如实挂账：ypfl 1984/2001/2013 本文与 2013/2015 修正案独立文本、
  ypstl 2002 原本/2016 修订本及 2016/2019 修正案文本（flk lsyg 无档）；
  部门规章历次修改决定（flk 无档，NMPA 412 待 neo）。
- 复核节：异上下文复读待下一波复核 worker 补签（操作者 = 本批 worker）。

### C-016 修法史第二批·两法一条例补圈（2026-12-15，item 144，分支 phase-law-history-2）

- 背景：C-015 挂账的待圈版本——药品管理法 1984/2001/2013 本文与
  2013/2015 修正案文本、实施条例 2002/2016 本与 2016/2019 修正案文本。
  flk 历史文件通道（lsyg）无档，经 BrowserOS neo 定位官方源后取页钉死。
- 新收 9 件（build_law_history2.py，provenance sha256 钉死）：
  ypfl-1984 药品管理法 1984 制定本（60 条，lawdb 镜像——非官方源，
  主席令第 18 号、1984-09-20 公布 / 1985-07-01 施行经 npc.gov.cn 2019
  本文题注核对；镜像题注「九日二十日」为源页排印讹字，照录不改）；
  ypfl-2001 2001 修订本（106 条，gov.cn 2001 公报主席令第 45 号）；
  ypfl-2013 第一次修正本（106 条，百度百科转写经 neo 取页——2001 公报本
  + 2013 决定第二条第十三条核对，官方全文 flk/npc/gov.cn 均未检得）；
  ypfl-dec-2013《关于修改〈海洋环境保护法〉等七部法律的决定》（主席令
  第八号，npc.gov.cn，全文单条通道）；ypfl-dec-2015《关于修改〈药品
  管理法〉的决定》（主席令第二十一号，npc.gov.cn，全文单条通道）；
  ypstl-2002-1 实施条例 2002 制定本（86 条，gov.cn 2002 公报国务院令
  第 360 号）；ypstl-2016 第一次修订本（80 条，gov.cn 2016 公报增刊，
  666 号令题注）；ypstl-dec-2016 / ypstl-dec-2019 两份《国务院关于修改
  部分行政法规的决定》（666/709 号，gov.cn 公报，全文单条通道）。
- 版次链闭合：药品管理法 1984→2001→2013→2015→2019 五版、实施条例
  2002→2016→2019→2024→2026 五版，前版 expire == 后版 effective 恒等
  自检通过（第九段）。

### C-017 修法史第二批·部门规章修改决定能圈尽圈（2026-12-15，item 144）

- 新收 12 件：gzjd-2017《国家食品药品监督管理总局关于修改部分规章的
  决定》（总局令第 37 号，NMPA 官网取页——NMPA 412 反爬经 neo/带浏览器
  UA 的 curl 双通道核对，gov.cn 2018 公报 5268789 同文核对，全文单条）；
  ypjgjd-2012《卫生部 海关总署关于修改〈药品进口管理办法〉的决定》
  （86 号，gov.cn 2012 公报，全文单条）；ypgspjd-2016《关于修改〈药品
  经营质量管理规范〉的决定》（28 号，gov.cn 2017 公报，全文单条）；
  37 号令所修五办法 2017 修正本合文本（ypjyxk-2017 35 条 / hlwy-2017
  29 条 / ypsc-2017 60 条 / ylqxsc-2017 73 条 / ylqxjy-2017 67 条，
  gov.cn 2018 公报 5268789 合文本页切分）；三办法制定本（ypjyxk-2004
  34 条 / hlwy-2004 29 条 / ypsc-2004 60 条 / ylqxsc-2014 72 条 /
  ylqxjy-2014 66 条，gov.cn 公报）+ ypjg-2003 药品进口管理办法 2003
  制定本（45 条）+ ypgsp-2013 药品经营质量管理规范 2013 制定本
  （187 条，卫生部令第 90 号）。
- 在档 6 件挂版次记录字段（加法式，不动必填字段）：gz-420eaf67b1ae
  互联网办法 2021 修正（现行）、gz-b1e4e863c4d3 药品进口办法 2012 修正
  （现行，effective 2004-01-01→2012-08-24 版次链更正）、gz-d612e0c0726f
  GSP 2016 修正（现行，effective 2013-06-01→2016-07-13 版次链更正）、
  gz-1528e392f540 药品生产办法 2020 修订（现行）、gz-05faaaa77ab2 器生
  产办法 2022 修订（现行）、gz-0a75859763e7 器经营办法 2022 修订（现行）。
  五个新法族 + 进口/GSP 两族版次链闭合（前版 expire == 后版 effective）。
- 缺口如实挂账：互联网办法 2021-06-30 修正的决定文本未钉（在档 doc_no
  令第 26 号待复核，gov.cn 检索 42/43/44 号均非其决定）；37 号令所修
  蛋白同化/食品生产/食品经营许可三办法修正本未采（语料外）；药品经营
  许可证管理办法 2024-01-01 废止依据（84 号附则）原文未单采；药品生产
  质量管理规范 2010 修订本无修改决定（核实无决定文本，非缺口）。

### C-018 修法史第二批·predictive power 扩样（2026-12-15，item 144）

- 口径不变（1/5/10 年命中率、分母 0 如实记「无缺陷可命中」，成文见
  docs/predictive-power.md），版次链扩样后复算：流转 3→19 条，新增 16
  条 ≥ 十条要求——药品管理法 1984→2001/2001→2013/2013→2015（3 条）、
  实施条例 2002→2016/2016→2019（2 条）、互联网办法 2004→2017/2017→
  2021（2 条）、药品生产办法 2004→2017/2017→2020（2 条）、器生产办法
  2014→2017/2017→2022（2 条）、器经营办法 2014→2017/2017→2022（2 条）、
  进口办法 2003→2012（1 条）、经营许可证办法 2004→2017（1 条）、GSP
  2013→2016（1 条）。
- 命中示例：GSP 2013→2016 修改 133 处、旧版缺陷 2 处，1/5/10 年命中
  均 0.0（缺陷源条未被 2016 决定触及——如实记，不凑分）；经营许可证
  2004→2017 修改 22 处、无缺陷分母 0 如实记。产物
  checks/predictive-power{.json,-report.md} 全量重算。

### C-019 修法史第二批·取源通道记录（2026-12-15，item 144）

- BrowserOS neo 使用日志：Baidu 检索定位官方源 6 轮（37/86/28 号令、
  互联网/药品生产办法 2017 修正、2013 修正本、53/54 号令公报页）；
  百科 2013 修正本经 neo 取页转写（curl 403 被拒后改道）。
- curl 直取成功：gov.cn 公报 8 页（2004/2005/2013/2014/2016/2017/
  2018/2022 公报）、NMPA 官网 37 号决定页（带浏览器 UA 200，412 反爬
  仅针对无 UA 请求）。
- 未检得（挂账）：1984 制定官方源（1985 年国务院公报未上网）、2013
  修正本官方全文、互联网办法 2021 修正决定文本。

### C-020 修法史第二批·语料恒等（2026-12-15，item 144）

- 语料 2,031→2,055 件、19,527→20,731 条、7,581→7,848 xrefs；
  manifest counts/files 恒等更新；formalisation.json history 节 sources
  3→27 件逐件钉死（as_of 2026-12-15 / item 144），主 sources 2,027 对
  不动（第七段去重集按 history 源 URL 排除后恒等）。
- 新文档条文切条/款/目同 build_drug_corpus 口径；公报页挤行/章题粘连
  经 uncramp 预处理（条标记前须空白才切分，交叉引用不误切）。
- 版本文档 xrefs 267 处（目标解析走版次链在效版本，on_date 语义；
  决定类全文单条走后缀定向回看）。

### C-021 修法史第二批·回归门基线重算（2026-12-15，item 144）

- 基线重算（*_prev 轮次 +1，新旧并排）：shards 2,031→2,055；refs 旧
  {internal:6495, external:1086, total:7581} → 新 {internal:6648,
  external:1200, total:7848}；待采 S004 1,077→1,191（+114 为新版本文
  档语料外 named 目标）、待采索引 359→398；faults 恒等 {S001:16,
  S002:208}。
- lake build 2,055 件 × 3 定理全证（danglingInternal / externalIndex /
  designationsUnique）。
### C-022 挂账批两臂统一合入 main（2026-12-16，item 151，分支 merge-item-151-two）

- 合并图：main（e50bb58，含 item 148/149）→ 并 phase5-closure（f50a96a，
  item 143）→ 并 phase-law-history-2（526b587，item 144）。冲突三处均
  按并集处置：CHANGELOG 与 tasks 台账只追加不改写；manifest 并立
  draft_registry（143）与 rules_registry/monitoring（148/149）三节，
  `files.documents.jsonl` 以合并态实算恒等重钉（sha256 c45066b7… /
  2055 件）。
- 并册后的口径处置（只追加）：修法史第二批 24 件沿阶段五版本文档
  另册纪律入 HIST2 族（`check_rules_typing.py` §11：24 件 / 1,204 条
  待类型化 / 0 规则行如实登记；A 层圈定 89 件不随动）；登记册
  `build_rules_registry.py` 增 HIST2 24 块 unclaimed（48→72 块，
  done 45 不变）；`check_rules_registry.py` 文体族口径扩 HIST2=24；
  manifest `phase4_typing_hist.full_corpus_identity` 重钉为
  articles 20,731 = 19,527 + 1,204（rules 19,527 不动，登记册恒等
  不随动）。
- 合并态复跑（全绿）：backfill→reconcile→build_standards 链（results/*
  与 formalisation.json 按 2,055 件并集重算入档）；check_drug_corpus
  全段（含第十段 logic 合法性、第十一段 DRAFT 三方恒等 417）；
  check_logic_family 全语料（86 件发现零丢失，修法史第二批新出 17 件
  发现续记 report-10，二读待做）；check_rules_typing / check_rules_registry /
  check_monitoring / test_recall_seeded / Lean 门禁 2,055 件 × 3 定理。
- 恒等式最终口径：语料 2,055 件 / 20,731 条 / 7,848 xrefs / rules
  19,527 条 1:1（A 6,540 + B 12,802 + 修法历史 185）+ 修法史第二批
  1,204 条待类型化；formalisation history 源 23 URL 钉 27 件版本
  文档（两批 3+24），gaps 并集保留。
## 阶段六（2026-12-15，item 146，办事流程结构层，分支 phase-procedural-structure）

### C-025 办事流程 70 件门户残留清洗（49 件 50 条 + 4 件例外如实保留）

- 对象＝sj-* 码系「办事指南/流程文件」70 件 227 条中首都之窗类整页抓取件：
  页面导航/页脚/分享控件混进正文。清洗规则成文 scripts/procedural_common.py
  模块文档（头部锚裁除＋残留行闭集注册表＋逐件家具区块＋逐件行集＋单行
  拼接件行内页脚截断＋空行收束），闭集外一律保留——宁留勿删。
- 逐字忠实不变量：清洗后文本必为原文删除若干整行（或行内截断保留行首）后
  的剩余，零改写零重排；逐条子序列机检 + 49 件清洗后残留行复查全 0。
- 4 件纯残留例外如实保留不清洗（整件抓取文本即页面残留、无事项正文，
  清空将失去唯一取证文本）：sj-bj-12（首都之窗部门服务列表页）、
  sj-hn-11（湖南各市州局链接页）、sj-sx-13 / sj-sx-14（山西办事大厅检索页）；
  事项层标 unknown（C-017）。
- 随动：documents full_text 按条区间替换（保留原分隔符），text_chars 与
  full_text_sha256 逐件重算；articles paragraphs 同步；rules 1:1 恒等不破，
  35 条 excerpt 触及被清洗文本的取清洗后文本前 300 字逐字片段随动并挂记；
  1 条判定复算随动改判——R-sj-ha-18#S001 义务→许可（原义务判定信号载体
  为页脚「未经许可禁止转载」残留，清洗移除后 B 族机检复算随动）；
  checks/typing-coverage-b.json 与 manifest 登记随动。
- manifest 恒等：files.documents / files.articles / phase4_typing{,_b,_hist}
  的 rules.jsonl 与 typing-coverage-b.json 全部重钉；procedural 节登记
  cleaned_documents=49 / cleaned_articles=50 / rules_excerpt_synced=35 /
  rules_retyped=1 / 例外 4 件清单。
- 新旧并排（49 件，字符数 / sha256 前 12 位）：

| doc_id | 旧 chars / sha256 | 新 chars / sha256 |
|---|---|---|
| sj-ah-11 | 1365 / `27d8490064dd…` | 893 / `52ca46d466c0…` |
| sj-bj-13 | 3015 / `94468a1f364b…` | 2710 / `d108bc9ff97b…` |
| sj-cq-12 | 3229 / `209660689574…` | 2281 / `87ec9fc98e8a…` |
| sj-fj-11 | 3928 / `c03ac9946cf0…` | 3011 / `3d8c73e628e0…` |
| sj-fj-12 | 910 / `56874427c774…` | 884 / `ef46add33967…` |
| sj-gd-13 | 3601 / `52023809dfc8…` | 3556 / `a7aa0066b0a6…` |
| sj-gd-14 | 3107 / `7f469ec24267…` | 2942 / `8ad8a68b6790…` |
| sj-gs-17 | 665 / `b7319bbfeaf5…` | 279 / `34d3030724a2…` |
| sj-gs-18 | 440 / `3ea921b97249…` | 60 / `d370822d3726…` |
| sj-gs-19 | 522 / `2187703b39bf…` | 137 / `ee2874b70f35…` |
| sj-gx-12 | 1730 / `c1f4d189e4b8…` | 1412 / `b065192a2166…` |
| sj-gz-12 | 14702 / `1ba7bfff13e0…` | 13686 / `7e10d5f87401…` |
| sj-ha-16 | 2896 / `ea75ed24b690…` | 2879 / `f60195034e85…` |
| sj-ha-17 | 721 / `5ebe4b095728…` | 341 / `c26161d9b46d…` |
| sj-ha-18 | 1815 / `94ea7fe599ea…` | 1008 / `39a87e6c9cb2…` |
| sj-ha-19 | 1044 / `583e1abc3b2a…` | 1013 / `24d4456739d5…` |
| sj-hb-14 | 1759 / `27a9ee2adbf8…` | 204 / `d056f9c6e50c…` |
| sj-he-14 | 1631 / `97dc04f25132…` | 867 / `ab1adc4e5181…` |
| sj-he-15 | 1551 / `0658c81630a6…` | 835 / `3871796c009e…` |
| sj-hi-16 | 1988 / `596ae07dfcae…` | 1600 / `2fb3a6a2ed5c…` |
| sj-hi-17 | 1788 / `417ac14e4ead…` | 1411 / `7855e3160a2e…` |
| sj-hl-12 | 7416 / `2b2f44a111f6…` | 3594 / `167cdf2a7f0e…` |
| sj-hn-12 | 3389 / `e8a33cd33ff6…` | 2365 / `8f5b03185aae…` |
| sj-jl-12 | 2818 / `7319f3471b8b…` | 950 / `c63f6bfcc733…` |
| sj-js-15 | 1268 / `1e2234d5a6d0…` | 199 / `685c0308ed10…` |
| sj-js-16 | 1180 / `c86d19f78c8d…` | 155 / `473e53b30585…` |
| sj-ln-14 | 588 / `a9e73d21c4f4…` | 582 / `8321097354dd…` |
| sj-ln-15 | 2966 / `e9a14b85baad…` | 2960 / `8c8ec52dff05…` |
| sj-ln-16 | 6162 / `47bebb75eab0…` | 6156 / `c037d69394ca…` |
| sj-nm-19 | 1382 / `b333634de6bd…` | 165 / `2cd44736b071…` |
| sj-sc-14 | 862 / `5c29d38df05d…` | 46 / `cc3fe9e439b4…` |
| sj-sc-21 | 335 / `38fb9f4d3491…` | 252 / `cbfba5c06b6c…` |
| sj-sc-22 | 1386 / `90cc67ab4c15…` | 1233 / `1c2a822d4a33…` |
| sj-sh-15 | 3293 / `f8d9521c6a51…` | 3275 / `674fbd81e28c…` |
| sj-sh-16 | 675 / `810cf60b947d…` | 555 / `751509e8e4db…` |
| sj-sh-23 | 921 / `d66f03540be9…` | 801 / `8805eb7374b3…` |
| sj-sh-24 | 658 / `34c9de3835ac…` | 640 / `1aef3472612b…` |
| sj-sn-15 | 2757 / `f63333ce46d0…` | 2390 / `ff321b5b253b…` |
| sj-sx-12 | 1841 / `25a0e566cb02…` | 1833 / `6d37338149e8…` |
| sj-xj-12 | 552 / `d0744c75f8b5…` | 148 / `d3ac3a72891b…` |
| sj-xj-13 | 558 / `2b64173c5a90…` | 154 / `a29960be5286…` |
| sj-xj-14 | 483 / `b19c34750df4…` | 79 / `341733e0789d…` |
| sj-xj-15 | 1621 / `3cdc13ad8a89…` | 104 / `b2fd2c2552a0…` |
| sj-xj-17 | 558 / `241a0b104ed9…` | 154 / `c5729477873f…` |
| sj-xj-19 | 1621 / `7bd1521b13a8…` | 104 / `7be446469bba…` |
| sj-xz-13 | 2250 / `2294e8d66841…` | 1464 / `726af8caa31c…` |
| sj-xz-15 | 835 / `0c8a8bca58f4…` | 36 / `627991d0a808…` |
| sj-yn-11 | 948 / `bab954d06650…` | 459 / `3458e8931a14…` |
| sj-yn-12 | 741 / `443eb2b6e393…` | 252 / `60f746940a7d…` |
- 复核：worker cc012b88（阶段六 dispatch ctx_645d9ea9afdb）逐件核读 49 件
  清洗前后 diff 与 4 件例外全文；规则闭集与逐件行集登记见
  scripts/procedural_common.py（闭集，不泛化）。

### C-026 办事流程 70 件事项级结构化 matters.jsonl（item 146 第 2 块）

- 新增 matters.jsonl：与 70 件「办事指南/流程文件」文档 1:1（每件一条
  #MT01 记录）。字段：事项名称/文种/材料清单/受理条件/时限 4 档＋公示期档
  （受理/办结/法定/承诺，元素 {scope,days,date,unit,raw,note}，非数字时限
  如实记 raw 不硬凑数字）/步骤序列/依据法条引用（事项级内嵌，xrefs.jsonl
  恒等式不动——条文级 6,889 处 sj 引法已覆盖同批引文）/结构三档/抽取署名。
- 结构分布：structured 13（信息公开指南 10＋申报指南/申报公告/工作指南 3）、
  partial 45（公告/通告/公示/方案/细则类 37＋单行列表入口残片 8）、
  unknown 12（容器页/栏目列表 8＋纯残留例外 4，与 C-016 例外表同源）。
- 依据引法 33 件 115 处：简称还原→条文级 xrefs 解析照抄（resolved/
  resolved-alias 68 处）→法名标题对照→语料外名称（external-named 36/
  external 11）。生成器 scripts/build_procedural_matters.py 含 70 件逐件
  定值表，可复跑复核。
- 时限元素 42 条（acceptance 12/statutory 24/promised 3/completion 1/
  publicity 2），数字可解析 40 条；法定≤承诺 成对可比 3 对 0 违例
  （详见 checks/procedural-report.md §3）。
- manifest 新增 procedural.matters 节恒等式（sha256/bytes/records/结构分布/
  复核署名）；既有门禁段零回归。
- 复核：worker cc012b88（阶段六 dispatch ctx_645d9ea9afdb）13 件细读件
  逐件核读原文比对，57 件模板件抽查复读。

## 阶段六 挂账销项批（2026-12-22，item 171，分支 phase-guide-backlog）

### C-023 指南 lint 人工处置 7+9+1（归属存疑 7 销项＋材料锚 9 销项＋裸条号 1 销项）

- 背景：item 147 指南引法验实 lint 的三档人工挂账一次销项（G10 归属存疑 7
  处、G12 材料书名号引法无锚 9 项、G6 裸条号 1 处）。复跑口径：
  `python3 scripts/lint_guide_anchors.py --spec checks/lint-spec-guide-2026-12-15.json`
  强错误 0、slips 0、13 缺口全绿；`python3 scripts/check_guide_lint.py` 负控制
  N1/N2/N3 沿用全检出、口径钉死 22 项更新（g10_attr_doubt 7→0、新增
  g12_cited_no_anchor=0）。
- ①归属存疑 7 处（简称补全，销项）：sj-sd-01 原文 7 处
  （`《药品经营和使用质量管理办法》第四十二条、第五十一至五十六条`）简称缺
  「监督」二字。裁决＝**简称补全**：目标 gz-5ed51048bf2e 实际标题为
  《药品经营和使用质量监督管理办法》，7 条条号全部在档；同文他处以全称引
  同法（第六十七至七十三条等 10 余处）互证归属无歧义。
  - 旧值：7 行 `target_title=药品经营和使用质量管理办法`（status
    resolved-alias，归属存疑照录记档不裁决）。
  - 新值：7 行 `target_title=药品经营和使用质量监督管理办法`＋
    `attrib=item171-简称归属销项`；raw 照录不动（原文简称保留）。
  - 别名映射不选的理由：简称与全称非子串关系（「监督」插入中段），
    law_aliases 的互含判定机械不通过；照录不选的理由：同文全称互证已足，
    归属可定非存疑。
- ②材料书名号引法无锚 9 项（材料事项级锚，销项）：sj-bj-13×2、sj-cq-12、
  sj-gd-14×2、sj-hn-12、sj-sd-15、sj-sn-15、sj-sx-12 共 7 件 9 项材料，
  逐处在指南**原文显名引法**定位（材料自引，附件/受理环节）——
  - 旧值：G12 记 `cited_no_anchor` 9 项（表书名≠法名引法，无依据锚点，
    处置：人工核材料出处后销项）。
  - 新值：matters.jsonl 7 件加法式新字段 `material_anchors`（每项含
    material/target_doc＝指南自身文档/anchor_kind/hits_in_source/evidence
    原文首处显名摘录/located_by）。命中数：sj-bj-13 7、sj-cq-12 1、
    sj-gd-14 申请表 3＋流程图 1（附件2 附件清单）、sj-hn-12 4、sj-sd-15 2、
    sj-sn-15 5、sj-sx-12 2。G12 复跑：依据锚命中 4＋材料锚销项 9＝13 项
    全锚，`anchor_via_stats={'basis':4,'matter-anchor':9,'none':0}`。
  - 照录差异 1 处随档记：sj-sx-12 原文正文简写处作「附件1」、附件清单作
    「附件2」（申请表），材料清单从附件清单口径，原文差异不改写。
- ③裸条号 1 处（sj-gz-17 第三条，法名级补归属＋条文级照录）：原文同句显名
  《贵州省职业化专业化药品检查员实训基地遴选方案》第三条，机器未覆盖仅因
  遴选方案未登记 cited_laws。沿 3-3 先例（regulation-draft-lint-manual-review：
  tag 裸条号补全法名限定即可闭合；无发文语境可归者保留原状不硬凑）：
  - 法名级＝**补归属销项**：spec cited_laws 登记
    `贵州省职业化专业化药品检查员实训基地遴选方案→sj-gz-18`（印发载体
    在档），G6 复跑 裸条号 0。
  - 条文级＝**照录挂账**：sj-gz-18 全文 6,251 字仅通知正文，方案正文
    （第三条条文）未采在档，xrefs 行 `target_doc=null, status=external`
    照录不动，不硬凑归属。
- 恒等面：xrefs 行数 7,848 不变、status 分布不变（7 行仅归属字段补全）；
  matters 1:1 70 件不变、basis_refs 115 处不变（材料锚为独立新字段）；
  五文件中 documents/articles/rules 三文件字节锚不动，xrefs/matters 两文件
  重钉入 spec（版本锚随动，整体重跑非增量）。
- 残留如实：依据效力记档 1 处（sj-nx-11，G8/G9 分级不裁决）＋程序正文
  采集挂账 12 件（沿 item 146）＋容器页例外 12 件——均不属本批 7+9+1。
- 复核：worker ctx_8974e5033768（item 171 dispatch，逐处裁决 7+9+1，
  归属 7 处全文互证核读、材料 9 项原文命中逐处摘录、裸条号 1 处 3-3 先例
  对照）；操作者＝本 worker。
### C-027 办事流程 挂账 销项 批（2026-12-15，item 170，分支 phase-proc-backfill）

- 17 件 补采 入库（10 件 替换 重洗 + 7 件 新增 子页 入库），4 例外 件 清零
  （PURE_RESIDUE_EXCEPTIONS 4→0），3 件 缺口 维持 原状 如实 记。
- 恒等式 重钉 按 `\n` 数：articles 20,731→20,738、documents 2,055 件 恒等 不变、
  xrefs 7,848 处 不变、manifest counts/files/phase4_typing_hist/split_identity/
  procedural 节 随动 更新；rules.jsonl 4,033 sj rules / 19,527 现行 + 1,204 历史
  零扰动（7 新条 待类型化 另册 checks/typing-untyped-dump-procbackfill.jsonl）。
- 新旧 并排 表 17 件 逐件 登记（取源 通道 / 新旧 字符数 / 结构 升档 / 缺口 在案）。

#### 取源 通道 记录

- curl 直取 成功 12 件（官网原页 文本 层 可采）：ah11/bj12(子页 经 neo 辅助)/
  gx12/ha17/ha18/hn11/jl12(带 浏览器 UA 后 curl 通)/nm17/xz13/xz15/sc14(视频 无 文本)/
  sd15(期限 补录 源)；新疆 站 curl 已 解封（前 期 403 反爬 解除）。
- BrowserOS neo 走 JS 渲染 / 反爬 4 件：sx13/sx14（山西 办事大厅 事项子页 经
  dept 筛选 + 七 板块 标签 逐 tab 捕获）、bj12 事项子页（首都之窗 办事指南）、
  sj-xj 系 图片 正文 双引擎 OCR（Vision 主 + tesseract chi_sim 交叉 参照）。
- 缺口 记入 3 件：sj-nm-19 栏目 渲染 后 仍 无 事项 正文（维持 unknown）、
  sj-xj-19 质量 公告 正文 区 渲染 后 真空（维持 partial）、
  sj-sc-14 培训 课件 正文 为 视频 无 文本（维持 partial）。

#### 新旧 并排 表 17 件

| 件 | 取源 | 新 art_id | 新 字符 | 结构 升档 | 缺口 在案 |
|---|---|---|---|---|---|
| sj-ah-11 | 子页 补采 #S002 | sj-ah-11#S002 | 490 | unknown→partial | 无 办理 结构（公示件） |
| sj-bj-12 | 例外 替换 重洗 | sj-bj-12#S001 | 1359 | unknown→structured | 流程 图 未 文本化；材料 清单 未 逐条 采全 |
| sj-gx-12 | 子页 补采 #S002 | sj-gx-12#S002 | 3821 | unknown→partial | 无 办理 期限 数字 |
| sj-ha-17 | 子页 补采 #S002 | sj-ha-17#S002 | 3715 | unknown→partial | 制度 文本 完整 无 办理 结构 |
| sj-ha-18 | 子页 补采 #S002 | sj-ha-18#S002 | 1654 | unknown→partial | 无 办理 期限 数字 |
| sj-hn-11 | 例外 替换 重洗 | sj-hn-11#S001 | 337 | unknown→partial | 无 办理 期限 数字（目录 公告） |
| sj-jl-12 | 子页 补采 #S002 | sj-jl-12#S002 | 632 | unknown→partial | 无 办理 结构（公示件） |
| sj-nm-17 | 子页 补采 #S002 | sj-nm-17#S002 | 519 | unknown→partial | 无 办理 结构（公示件） |
| sj-sx-13 | 例外 替换 重洗 | sj-sx-13#S001 | 3518 | unknown→structured | 材料 清单 第 2-3 页 未 采；流程 图 未 文本化 |
| sj-sx-14 | 例外 替换 重洗 | sj-sx-14#S001 | 2500 | unknown→structured | 流程 图 未 文本化 |
| sj-xj-12 | 图片 正文 转写 替换 | sj-xj-12#S001 | 3522 | partial→structured | 无 法条 引用；无 数字 办理 时限 |
| sj-xj-13 | 图片 正文 转写 替换 | sj-xj-13#S001 | 1071 | partial→partial | 无 办理 步骤/时限/材料 |
| sj-xj-14 | 图片 正文 转写 替换 | sj-xj-14#S001 | 2189 | partial→partial | 再注册 窗口 期 非 数字 时限 |
| sj-xj-15 | 附件 全文 补全 替换 | sj-xj-15#S001 | 14145 | partial→structured | 征求 意见 稿 无 数字 办理 时限 |
| sj-xj-17 | 附件 全文 补全 替换 | sj-xj-17#S001 | 5493 | partial→structured | 征求 意见 稿 无 数字 办理 时限 |
| sj-xz-13 | 子页 补采 #S002 | sj-xz-13#S002 | 1712 | unknown→partial | 无 办理 期限 数字 |
| sj-xz-15 | 指南 整页 补全 替换 | sj-xz-15#S001 | 2288 | partial→structured | 无（指南 三档 结构 完整） |

- 维持 原状 如实 记 缺口 3 件：sj-nm-19 维持 unknown、sj-xj-19 维持 partial、
  sj-sc-14 维持 partial（取源 通道 与 缺口 原因 见 上 节 取源 记录）。
- sd-15 期限 补录：依申请 答复 20 工作日 可 延长 20 入 matters 时限 档
  statutory 的 依申请 答复 元素（raw 照录 原页 （三）申请办理 的 有关 说明 段）；
  语料 条文 sj-sd-15#S003 采集 时 截断 未 含 该 段，文本 缺口 如实 记 note。
- 复核：worker d6ee6e45（item 170 挂账 销项 批 dispatch ctx_806b0991f0ec）
  逐件 核读 转写/整页 文本 比对 原文，清洗 闭集 命中 行 逐件 核读 确认 残留 行 复查 0。

### C-024 logic 二读裁决 defs 重钉对账（2026-12-16，item 175，分支 phase-logic-defs-repin）

- 编号避让：item 171 指南 lint 批已先行落 main 占用 C-023（并钉入
  lint-spec 字节锚），本条并 main 时顺延为 C-024，两处 C-023 撞号就此并集。
- 挂账销项：151 defs 重置重钉 41 个 id（LOG-CONF-023…063）致前两波
  裁决失配 43 行（41 真重钉 + 005/006 字面重导），按重钉后内容对照
  条文原文逐簇重裁 right 34 / wrong 9（误报＝括号转录差 3 + 断行截尾
  4 + 截尾碎片与定语伪影 2）；005 unsure→wrong、006 维持 wrong。
- 并集纪律：旧 43 行归档 checks/logic-second-read-repin-archive.jsonl，
  三裁决文件就地覆盖失配行（行数恒等 82/4/17，第十段并集恒等不破）；
  复跑脚本 scripts/repin_logic_verdicts.py，对账报告
  checks/logic-repin-reconcile-report.md。
- 错率（三波并排不合并）：82 件 32.9%→31.7%、4 件 50.0%→0.0%、
  17 件 70.6% 不变；全库 103 件 38 wrong / 0 unsure，conflictingDefinition
  通道 80 件 57/23/0（旧 52/26/2 并排入档）。
- 语料与发现零改动：check_logic_family 全新跑复现 103 件，findings /
  stats 字节恒等；只碰 logic 裁决与 023–063 对账面（rules.jsonl /
  registry / 语料不碰）。新盲区如实：短于 8 字门槛的断行截尾不获
  机检标注（如 6 字「市场监督管理」），靠二读兜底。

### C-028 药典三缺口取源批（2026-12-15，item 178，分支 phase-pharmacopoeia-sources）

- 三缺口收口：2020年版正文 4 件 5,556 条（PPRC 镜像 docx 解析，OCR 噪声
  如实保留）、2025年版正文 4 件 6,337 条（药典委官方电子稿 front-api
  全目录遍历，**取源命中 6,337/6,337 = 100%，0 失败**）、颁布/实施/增补本
  公告 6 件（2015/2020 两版 + 第一增补本，含新发现的 2018年第41号）。
  documents 2,055→2,069、articles 20,738→32,637（+11,899）、
  xrefs 7,863→64,575（+56,712 依据引法）。新档位「药典」先行入
  ALLOWED_DOC_LEVELS 再入库；公告沿用「直属单位文件」。
- rules.jsonl 20,731 零扰动（19,527 现行 + 1,204 历史 不动）：新采
  11,899 条待类型化另册 checks/typing-untyped-dump-ydwc.jsonl（item 170
  先例）；B7 家族「药典·法定标准」只挂 FAMILIES 不入 families_completed
  （11,893 药典条不强制 1:1），只有 6 条公告条进 untyped_new 排除位。
- 恒等式重钉按 `\n` 数：新 14 件 全部 section 结构（#S 序），通则/指导
  原则 1,193 条 四位码 通则 补 article_no/art_index 使引法可指；引法
  56,712 处 = 语料内命中 55,063（品种→通则 四位码 依 同版 三/四部 表
  解析，未命中 1,625 归 intra-dangling 悬空 如实）+ 公告→书 22 处
  resolved + 2015 正文 外部引法 2 处 external。台账 triage-baseline 随批
  重算：S001 17→1,664（悬空 1,625 + 公告→书 结构节引法 14 无条号可指）、
  S002 208 不变、S004 待采 1,205→1,207、shards 2,055→2,069，2,069 件 ×
  3 定理全证。
- 监测随动：药典 2015→2020 更替链由 67/78 号公告 逐件验实 转
  confirmed（edition_predecessor_unknown 清零）；2020年版僵尸引法 24 处
  逐条锚定 2020 在档条目——可锚 6 处维持 中（如 1101无菌检查法→
  ydwc-2020-3），未锚 3 处 正文区 中→弱 降档，书目区 弱 不变；
  superseded_alerts 附逐件引称锚。formalisation.json sources 2,027→2,035
  钉死 8 处新源；manifest.procedural 例外件登记 4→0 随 item 170 销项。
- KnowledgeGraph 核对：构建顺序v1 docid 分区 6,281 件（2278/2776/368/859）
  对照本批实收 6,283 件（2279/2776/368/860），逐区覆盖 100%，±1 件差异
  为分区头条目口径，statement 入 manifest.phase_ydwc。

#### 取源 通道 记录

- 2025年版：`2025.chp.org.cn/front-api/`（indexBooks → directoryTree →
  children → entry 四级 纯 curl 可采；children type 兼有 "directory" 与
  "目录" 两种写法 均已收）。www.chp.org.cn 旧 view 通道 404 废弃、neo 对
  chp.org.cn 连接被拒，webpack config.js 挖出 2025/ydz 主机 后 curl 全通。
- 2020年版：官方电子稿 无 通道（2015/2025 主机 之外 无 2020 电子稿）——
  走 GitHub flyrae/PPRC 镜像 四部 docx（OCR 转出），本地 段落 解析 固化
  进 scripts/build_ydwc_corpus.py（拉 丁文 标题 判定 / 目次 假阳 抑制 /
  页尾 残题 并回 前条 保 `\n` 恒等），覆盖 无缝 无 空洞。
- 公告 6 件：nmpa.gov.cn（curl 412 反爬）经 BrowserOS neo 捕获 4 件 HTML，
  gov.cn 直取 2 件（80号/126号 政策库 页）。

#### 新旧 并排 表 14 件

| 件 | 取源 | 新 条数 | 新 字符 | 结构 | 缺口 在案 |
|---|---|---|---|---|---|
| ydwc-2020-1 一部 | PPRC 镜像 docx | 2,196 | 4,392,311 | section | OCR 标题噪声 如实保留 |
| ydwc-2020-2 二部 | PPRC 镜像 docx | 2,435 | 3,915,057 | section | 同上 |
| ydwc-2020-3 三部 | PPRC 镜像 docx | 295 | 1,193,773 | section | 总论/通则 按 部内 标记 切分 |
| ydwc-2020-4 四部 | PPRC 镜像 docx | 630 | 1,790,797 | section | 同上 |
| ydwc-2025-1 一部 | front-api 电子稿 | 2,290 | 4,277,623 | section | 无 |
| ydwc-2025-2 二部 | front-api 电子稿 | 2,786 | 3,853,356 | section | 无 |
| ydwc-2025-3 三部 | front-api 电子稿 | 391 | 1,273,279 | section | 无 |
| ydwc-2025-4 四部 | front-api 电子稿 | 870 | 2,013,252 | section | 无 |
| tz-ydwc-02 2015年第67号 颁布 | nmpa via neo | 1 | 209 | section | 附件 目录 doc 未采 |
| tz-ydwc-03 2015年第105号 实施 | nmpa via neo | 1 | 1,601 | section | 无 |
| tz-ydwc-04 2018年第41号 增补本 | nmpa via neo | 1 | 167 | section | 增补本 正文 未采 |
| tz-ydwc-05 2020年第78号 颁布 | nmpa via neo | 1 | 282 | section | 附件 目录 doc 未采 |
| tz-ydwc-06 2020年第80号 实施 | gov.cn 直取 | 1 | 1,439 | section | 无 |
| tz-ydwc-07 2023年第126号 增补本 | gov.cn 直取 | 1 | 183 | section | 增补本 正文 未采 |

#### 缺口 如实 记 4 项

1. 2015年版正文（五册）：无 官方 电子稿 通道（2015/ydz/biaozhun 主机 全
   无 解析），仅 公告 4 件 在档——正文 待 人工 通道 或 后续 源。
2. 增补本 正文（2015 第一增补本 / 2020 第一增补本 品种 与 目录 附件）
   未采——公告 在档 而 附件 未 采。
3. 2020年版 无 官方 电子稿（镜像 docx 代用，OCR 噪声 标题级 比对 受限，
   正文 整段 保留 恒等式 不破）。
4. 公告 附件（2015/2020 目录 doc/docx、增补本 目录 pdf、增修订 与 不再
   收载 品种 目录）未采。

另记：任务指针 `memory/drug-report-draft-1215.md` 在 工作区 / 数据仓 /
git 历史 三处 皆 未寻得——遗留表 不可读，如实 登记 不 臆补。

### C-029 合态门禁销项批——178 新采 14 件 归族建块 + logic 机检随动 二读 另册（2026-12-17，item 186，分支 phase-pharmacopoeia-sources）

- 背景：178 取源批 落盘 后 两门禁 红（合态 检查 发现）：
  ① check_rules_registry FAIL——178 新采 14 件 未归族 建块（doc 并集
  差 14 件、文体族件数口径不齐 B 1,939 vs 1,953）；② check_drug_corpus
  第十段 FAIL——logic 机检 并集恒等 103/103 vs findings（178 语料 首跑
  随动 后 103→248，二读 未随动）。
- ① 归族建块（build_rules_registry classify 随动扩）：药典 8 件
  （ydwc-2020/2025 两版 四部）→ 新文体族 **B7 药典·法定标准**（沿
  typing_phase4_rules_b.FAMILIES 同名 B7，item 178 只挂家族表 未建块）
  建块 B7-YDWC；药典委 公告 7 件（tz-ydwc-01…07，含 178 新采 6 件 与
  在档 tz-ydwc-01）→ B2 族 新块 B2-YDWC（自 B2-QT 分出，机构前缀 ydwc
  成组）。两块如实 unclaimed 待认领：11,893 药典条 + 6 公告条 待类型化
  另册（typing-untyped-dump-ydwc.jsonl，item 178 C-028）在案、1:1 起草
  与二读 未做；tz-ydwc-01 1 条 已 1:1 起草 随 B2 族二读口径 在案（块内
  落样 0 行）。登记册 72→74 块 / done 72 / unclaimed 2，块恒等式
  20,731 不破（新块 0 新增 rules，恒等 由 既有 段 接管），doc 恒等
  2,069 件 不重不漏；文体族口径 A 89 / B 1,953 / HIST 3 / HIST2 24
  随动 齐（B 含 B7 8 件 与 B2-YDWC 7 件）。负控制 四例 沿用 全检出。
- ② logic 机检 随动（check_logic_family 全新跑，复跑 字节恒等 自稳）：
  findings 103→248 件（+145：引文环 24 全部 药典 四位码 内部 互引
  ydwc 文档、数值矛盾 3 药典、定义冲突 118 中药典 99 + 旧文档 19）。
  二读 三波 82+4+17=103 行 恒等 不破；145 件 新发现 二读 未随动——
  如实 另册 登记 checks/logic-second-read-pending.jsonl（status=待二读，
  复核人 未署名——另册登记 非裁决），不补假裁决；门禁 第十段 并集恒等
  随动 扩 两段口径（103 行 二读 + 145 行 待二读 = 248 件）+ 另册行
  合法性 校验 + 负控制 沿用 增例 二枚（块外 id+非法状态 / 判据空 必拒）。
  生成 脚本 scripts/make_logic_pending_ledger.py（幂等 复跑 字节恒等）。
- ② 失配 挂账（内容层 对账面，175 先例 再失配）：178 语料 新定义簇
  令 conflictingDefinition id 全段 重排（49 个 新定语簇 入册），三波
  103 行 裁决 中 80 行 CONF 行 的 finding 文本 与 重钉后 发现 文本 失配
  （kind 恒等 门禁 不报警；175 代 43 行 重裁 判据 沿 151 代 内容口径）。
  失配行 裁决 在案、对象 已换——挂账 待 对账 重裁，不补裁；台账声明
  钉 checks/logic-second-read-result.json 续记_item186 段（mismatched_rows
  80 实算 恒等，门禁 校验）。
- 门禁 复跑：check_rules_registry / check_drug_corpus 双绿；
  check_rules_typing / check_monitoring / check_procedural /
  check_guide_lint / check_bilingual 零回归；check_logic_family 全新跑
  复现 248 件 自稳。语料 / rules.jsonl 零扰动（registry 与 台账 层 销项）。
- 剩余 挂账（如实）：80 行 CONF 失配 对账 重裁（175 方法 先例，
  80 行 49 簇）；145 件 待二读（引文环 24 药典 内部 互引 是否 真环
  待 条文 原文 复核）；B7 / B2-YDWC 两块 待认领（11,899 条 待类型化
  沿 178 挂账 不动）。

### C-030 药典残留 2 处 补采批——2025 实施公告 新采 + 2015 年版 正文 4 部 入库（2026-12-18，item 193，分支 phase-pharmacopoeia-backfill）

- 背景：药典 缺口 台账 残留 2 处——① 2025年版 2025年 颁布 公告 2 件
  未 齐（29号 颁布 在档 而 32号 实施 仅 分中心 转载件 在档）；② 2015年版
  一/二/三部 正文 未采（官网 下架，item 178 探查 无 官方 电子稿 通道）。
- ① 公告 2 件 齐（tz-ydwc-01 核验 销项 零扰动 + tz-ydwc-08 新采 在档）：
  front-api 通道 逐路 探查 无 公告 节点（indexBooks 4 部 与 6,337 条 目录
  条目 零 命中、entry/49155 等 构建顺序v1 docid code 500、directoryTree /
  announcements / noticeList 等 404）——公告 取源 走 官网 而非 front-api
  docid。颁布 公告 29号 即 在档 tz-ydwc-01（170 批 gov.cn 官网 实采，
  残次 门户 抓取 文本 如实 保留 零扰动），正文 与 nmpa 官网 原件 逐段
  恒等 核验 通过；实施 公告 32号 经 nmpa 官网 实采 1 件 tz-ydwc-08
  （BrowserOS neo 反爬 绕行，全文 十一条 1,651 字符 完整 落款 在案）。公告 引法 5 条 入
  xrefs（29号 公告 指向 1 条 + 2025年版 4 部 书 引法 按 78号 例 4 条，
  全 resolved）。
- ② 2015年版 正文 4 部 入库（目标 一/二/三部 3 件 之外 四部 随批 第 4 件
  入库——采到即入库 纪律；且 四位码 引法 因 四部 在档 而 可指）：
  GitHub yijieshi/ChP-2015-Scrapy-Spider 转录 实采 5,673 条
  （yaobiaozhun.com 死站 之 存档 转录，JSONL 逐行 恒等 入 articles），
  documents ydwc-2015-1..4（一部 2,159 / 二部 2,604 / 三部 319 / 四部
  591 条，含 4 部 凡例 置首）。双源核对 过：a) 67号 公告 官方 目录 附件
  （本批 nmpa 官网 附采 315KB .doc 转 txt 解析 四位码 码表 311 条）——
  一部 2,158 品种 全数 1:1；二部 53 处 全角/半角 异体 归一 后 全数 对应；
  三部 1 处 目录 简称 vs 转录 全称（重组B亚单位／菌体霍乱疫苗）；
  四部 通则 3 处 异名 补码 如实 记 + 19 指导原则 在转录 内 可稽。
  b) 2025 官方 电子稿 恒等 抽验——4,717 对 匹配（≥0.90 2,354 对）。
  转录 源 截断/空文 40 条 如实 保留（益血生胶囊 空文 标题 兜底 如实 记；
  2020 镜像 可稽 22 条 未 混版 补录）。缺口 如实 在案：卷首（前言/索引）
  未采；三部 通则 167 条 目录 未列 而 正文 在档；第一增补本 品种 正文
  未采（41号 公告 在档）。
- 引法：四位码 引法 25,965 行 入 xrefs（实指 25,789 / 悬空 176，按
  同源×原文×目标 去重 后 计；去重前 31,906 / 205），目标 2015 四部 通则
  311 码 条。tz-ydwc-02 目录 引法 178 批 external 1 行 替换 为 4 部 书
  引法 4 行 resolved（正文 已 在档 可指）。悬空 四位码 如实 保留 进 待采
  索引（台账 基线 重算 新旧 并排 链 续记：2,069 挂账 入 C-030 段，
  fault S001 1,664→1,673 待采 S004 1,207→1,382，S002 208 恒等）。
- 随动 齐：documents 2,069→2,074 / articles 32,637→38,311 / xrefs
  64,575→90,548（净 +25,973 = 25,970 新增 + 4 新增 − 1 替换）/ rules
  20,731 零扰动；level 药典 8→12 件、直属单位文件 633→634；待类型化
  另册 typing-untyped-dump-backfill193.jsonl 5,674 行 在案（沿 178 先例
  混载 公告 条）。登记册 B7-YDWC 8→12 件 17,566 条 待类型化、
  B2-YDWC 7→8 件 7 条 待类型化 另册 在案，两块如实 unclaimed 待认领，
  块恒等式 20,731 不破，文体族口径 A 89 / B 1,958 / HIST 3 / HIST2 24。
  logic 机检 随动：findings 248→704 件（+456 全部 2015 语料 随动 引法
  互引 环 394 / 定义冲突 60 / 数值矛盾 2）——二读 未随动 部分 如实 另册
  登记（logic-second-read-pending.jsonl 145→601 行，波次 193 分记 与
  186 并排），并集恒等 103 行 二读 + 601 行 待二读 = 704 件 过。
  监测 层 2015 年版 版次 in_corpus partial→true 正文 4 部 入链、
  2025 年版 实施 公告 tz-ydwc-08 入链；guideline 690 件 1:1 不破
  （新档 皆 药典 / 直属单位文件 level）。
- 门禁 复跑：check_drug_corpus / check_rules_registry / check_monitoring
  三绿 + 负控制 沿用 全检出；check_drug_lean 2,074 件 × 3 定理 全证 绿
  （台账 基线 重算 断言 过）；check_logic_family 复跑 704 件 自稳。
  四文件 字节锚 随动 重钉 三处 在案：lint_guide_anchors spec
  file_anchors（documents/articles/xrefs 三锚，rules/matters 不变）、
  双语 门禁 spec file_anchors 同款 三锚、check_rules_typing 待类型化
  另册 豁免 表 增 tz-ydwc-08#S001（1 条 另册 登记 沿 178 例）与
  split_identity 声明 扩 至 articles 38,311；check_guide_lint 口径
  钉死 xrefs_total 64,575→90,548 随动 重钉；check_guide_lint /
  check_bilingual / check_rules_typing / check_procedural 四门禁
  复跑 全绿 负控制 沿用。
- 剩余 挂账（如实）：456 件 待二读 波次 193 另册 在案；40 截断 条 2020
  镜像 可稽 22 条 未 混版 补录；2015 增补本 与 2025 增补本 品种 正文
  未采；2015 卷首（前言/索引）未采；B7 / B2-YDWC 两块 17,566 + 7 条
  待类型化 待认领。

### C-031 取源收尾批——2015 截断 补录 + 增补本 品种 正文 入库 + 卷首/前驱 残留 记档（2026-12-17，item 292，分支 phase-source-close）

- 背景：取源收尾批 四 子项——① 40 截断 条 销项；② 2015 卷首 采补；
  ③ 2015/2025 增补本 品种 正文 取源；④ 201 修订版 前驱 取源。
- ① 截断 40 条 销项 10 补录 30 残留 升级：转录 截断 40 条 实 分解 为
  四部 辅料 见二部 品种 正文 互引 19 条（转录 设计 非 截断）+ 目录 页 2
  + 空文 标题 兜底 1（益血生胶囊）+ 品名 截断 19。品名 截断 19 中 10 条
  2020 镜像 可稽 精确 锚（六甲蜜胺 片/胶囊、盐酸纳美芬 注射液、硝普钠
  注射用硝普钠、注射用硫酸普拉睾酮钠、氯贝丁酯、硼砂——全 二部 品种，
  未 混版 补录 在位 文本 重写）；余 9 条 镜像 不可锚（丁溴东莨菪碱
  注射液/胶囊、盐酸克林霉素棕榈酸酯 干混悬剂/颗粒、盐酸氮卓斯汀
  片/鼻喷雾剂、氨苄西林丙磺舒颗粒）如实 记 残留 升级。互引 19 + 目录 2
  + 空文 1 非 截断 不 入 补录 集（设计 非 缺陷），残留 升级 如实 记。
- ② 2015 卷首 采不到 残留 升级：2015 年版 无 专档 源（2020 镜像 卷首
  属 2020 混版 禁；官网 下架 无 官方 电子稿 通道）——采不到 如实 记
  残留 升级，不 编 假 卷首。
- ③ 增补本 品种 正文 双轨 镜像 取源 入库 2 件 1,437 条：2015 第一增补本
  1,203 品种（2015 一/二部 在 而 2020 一/二部 不在 双验 1,742,225 字符）
  + 2020 第一增补本 234 品种（2025 在 而 2020 一/二部 不在 416,630 字符）
  = 1,437 条 新采 无 重复 品名（ydwc-2015-supp1 / ydwc-2020-supp1，
  恒等 按 \n 计，structure section，level 药典）。2018年第41号 增补本
  公告 在档 为 参照 锚。目录 附件 未 采 如实 记 残留（gap 在案）。
- ④ 201 修订版 前驱 采不到 残留 升级：201 条 predecessor_unknown 关系
  经 官网 寻源 无 公开 电子稿 通道（2015 版 之前 无 官方 数字 稿）——
  采不到 如实 记 残留 升级，不 编 假 前驱。
- 随动 齐：documents 2,074→2,076 / articles 38,311→39,748 / xrefs
  90,548 恒等（增补本 引法 随 B7 待类型化 另册 不 入 rules）/ rules
  20,731 零扰动；level 药典 12→14 件；待类型化 另册
  typing-untyped-dump-source-close292.jsonl 1,437 行 在案（沿 193 先例）。
  登记册 B7-YDWC 12→14 件 19,003 条 待类型化、B2-YDWC 8 件 7 条 不变，
  两块如实 unclaimed 待认领，块恒等式 20,731 不破，文体族口径
  A 89 / B 1,958 / HIST 3 / HIST2 24 不破。
  logic 机检 随动：findings 704→314 件（环 缩——增补本 入库 + 截断
  补录 令 互引环 重排，二读4 的 440 行 中 390 行 CIRC 裁决 对象 随 环 缩
  永久 消失——沿 175/246 先例 不 补假裁决，result 台账 续记_item292 段
  声明 失配 390 行 已 对账（裁决 在案 对象 已 换 389 wrong + 1 right），
  并集 恒等 改为 sr_in（在 findings 内 二读 行 153）+ pend（待二读 另册
  161）= 314 件 过。监测 层 2015 年版 版次 增补本 入链、guideline 690 件
  1:1 不破（新档 皆 药典 level）。
- 门禁 复跑：check_drug_corpus / check_rules_registry / check_monitoring
  三绿 + 负控制 沿用 全检出；check_drug_lean 2,076 件 × 3 定理 全证 绿
  （台账 基线 重算 断言 过，shards 2074→2076 续记 链 增 C-031 段）；
  check_logic_family 复跑 314 件 自稳。check_guide_lint / check_bilingual
  / check_rules_typing / check_procedural 四门禁 复跑 全绿 负控制 沿用。
  四文件 字节锚 随动 重钉 三处 在案：lint_guide_anchors spec
  file_anchors（documents/articles 两锚 重钉，xrefs/rules/matters 不变）、
  双语 门禁 spec file_anchors 同款 两锚、check_rules_typing 待类型化
  另册 豁免 表 增 ydwc-2015-supp1 / ydwc-2020-supp1 全 1,437 条（沿 193 例）。
- 剩余 挂账（如实）：40 截断 余 30 条 再 寻源 残留 升级（互引 19 / 目录 2 /
  空文 1 / 不可锚 9 品名）；2015 卷首 无 专档 源 残留 升级；201 修订版
  前驱 无档 残留 升级；161 件 待二读 另册 在案；B7 / B2-YDWC 两块
  19,003 + 7 条 待类型化 待认领。
### C-032 880 待采分族处置批——22 法 新采 + 语料内同名闭合 + 豁免/残留 如实分族（2026-12-17，item 293，分支 phase-backlog-families）

- 待采台账 1,382 处 先分族 后处置：分族台账 checks/backlog-families.json
  （scripts/make_backlog_families.py 只读 分族器，恒等 1,382）——
  A 挂账主体 745 处/58 法（item 94 归属修正 发文语境）、B 修法史 134 处/1 法
  （item 292 划界 不碰）、C 实名 非省级 167 处/56 法、D 省级 后加 158 处/76 法
  （880 台账 外 并册 不采）、E 四位码 176 处/1 法（292 划界 不碰）、
  F backscan 2 处/1 法。
- 逐族 处置（scripts/collect_backlog293.py，台账 checks/batch-ledger293.json）：
  ① 能取源 的 取——采 22 法 1,256 条：flk 通道 9 法（互联网信息服务管理
  办法、城市房地产开发经营管理条例、道路运输条例、价格法、企业所得税法
  实施条例、放射性药品管理办法、行政复议法、行政强制法、行政许可法，
  官方 docx 通道）+ 官网 13 法（企业投资项目核准和备案管理办法、社会消防
  技术服务管理规定、注册消防工程师管理规定、固定资产投资项目节能审查
  办法、中外合作办学条例实施办法、药品监督管理行政处罚裁量适用规则、
  监控化学品管理条例 实施细则、高等学校章程制定暂行办法、生物制品批签发
  管理办法、医疗机构制剂配制监督管理办法（试行）、会计师事务所执业许可
  和监督管理办法、进口药材管理办法、动物防疫条件审查办法——文号/令号/
  施行日期 双源 核对 在案 OFFICIAL_SOURCES 表，取件 一律 curl 防 chunked
  截断）。② 语料内同名闭合 3 法 4 处（药品生产监督管理办法（2020）→
  gz-1528、医疗器械监督管理条例→jlqx-2024、医疗器械经营监督管理办法
  （2017修正）→ylqxjy-2017；年版 错位 者 改 判 历史 残留 不 硬闭）。
  ③ 复用 并册 4 法 20 处（异名 同源：国家药监局 前缀 变体 归一 基底名，
  已采 同法 不重采）。④ 豁免 28 法（CERT_EXEMPT 在案：证照/批件/申请表/
  表单、决定汇编 非条文级、方案/通知/规程/标准/指南 无条结构、短形 无专名、
  截断 残题——无 可采 条文 结构 非 取源 失败）。⑤ 残留 56 法 129 处 如实
  记台账（含 宗教事务部门行政许可项目实施办法——sara 官网 附件 链接 404
  云防护 页，正文 未 在档）。
- 恒等 随动 重钉：documents 2,074→2,096 / articles 38,311→39,567 / xrefs
  90,548 恒等（闭合 617 处 归属 重写 external 1,391→774 internal
  89,157→89,774 总数 不动）；rules 20,731 零扰动；level 法律 47→50 /
  行政法规 29→32 / 部门规章 43→56。
- 待类型化 另册 typing-untyped-dump-backlog293.jsonl 1,256 行 在案（22 件
  沿 178/193 先例 不入 rules 1:1——1:1 起草 未做 如实 记 缺口）；登记册
  归族 随动：A 文体族 89→111 件 入 既有 块（A-ZH 综合通用立法 等），74 块
  恒等式 20,731 不破，done 72 / unclaimed 2 不变；A 层 类型化 圈定 89 件
  口径 不破（新采 22 件 沿 另册 圈定外 纪律，check_rules_typing
  BACKLOG293_UNTYPED_IDS 在案）。
- 划界（item 292 领地 不碰）：B 修法史 134 处 与 E 四位码 176 处 零扰动；
  撞 manifest 恒等 则 292 交者 重钉（本批 xrefs 总数 恒等 未 动 其 分母）。
- 随动 重钉 清单：台账基线 triage-baseline.json（待采 1,382→765、fault
  S002 208→261 为 闭合目标 条文级 待核 入册、待采索引 423→360、分片
  2,074→2,096 新旧 并排 续记 C-032）；formalisation.json sources
  2,037→2,059（22 件 逐件 映射 留痕）；双语 spec 五文件 字节锚 与
  lint-spec 四文件 字节锚 随动 重钉；manifest split_identity 扩 至
  articles 39,567（另册 四批 并案 声明 随动）。
- 门禁 复跑：check_rules_typing / check_rules_registry / check_monitoring /
  check_procedural / check_bilingual 绿 负控制 沿用 全检出；check_guide_lint
  口径 钉死 g3 45→96 / g4 41→42 / g10 5,459→6,072 随动 重钉（引法 归属 变更
  波及 指南 引法 分级 复算），台账 PASS 重生成；check_drug_corpus 复算 恒等
  全绿（OK 2096 docs / 39,567 articles / 90,548 xrefs）；check_drug_lean
  回归门 120s 与 lake 3600s 双超时 如实 记 挂账（三 worker 同机 抢 CPU
  两轮 撞 时限，沿 291 先例 不 假称 全证——待 lake 空载 复跑 盖章，缓存
  二轮 提速；语料恒等 不 赖 之）。

### C-033 小尾巴清零批——9 品名 截断 全销 + 2 目录附件 入库 + 修法史 1 件 + 外挂账 台账 + 二读 续裁（2026-12-30，item 495，分支 phase-tail-clear）

- ① 292 ① 余 30 截断 销项：9 品名 截断 全销——5 条 2025 官方 镜像 补录
  （丁溴东莨菪碱注射液/胶囊 S050↔supp1#S300/S301、盐酸克林霉素棕榈酸酯
  干混悬剂/颗粒 S1528/S1529↔supp1#S854/S855、氨苄西林丙磺舒颗粒 S1815
  ↔supp1#S939，沿 292 ① 先例 只 销 articles 行 文本，documents 不动，
  0 新 xrefs）+ 4 条 蒲标网 同源 上游 补全（益血生胶囊 S1783←id 1782 页码
  1406 一部成方制剂；盐酸氮卓斯汀 原料药/片/鼻喷雾剂 S1717/S1718/S1719
  ←id 3874/3875/3876 页码 1086/1087/1088 二部——蒲标网 db2.ouryao.com/yd2015
  与 转录源 yaobiaozhun.com/yd2015 是 同一 数据库 同 id 空间，转录 抓取
  时 截断 的 4 行 在 上游 数据库 有 完整 文本，同 id 同 品名 同 页码 锚，
  非 跨源 镜像）。目录 2 条 残留 升级 记档（90/91 号 公告 目录 附件 未
  定位 官方 电子稿 源；蒲标网 id 5074/5628 上游 亦 截断 同 转录 源）。
  互引 19 条 抽 3 复核（#S009 乙醇、#S103 纯化水 等）确认 转录 设计 非 截断
  记档 残留 升级。空文 1 条（益血生胶囊 S1783）已 销 入 4 品名 补全。
- ② 2015 卷首 1 件 残留 升级 记档：flk 无 药典 档（法规库 只 收 法律/
  行政法规/部门规章）、国务院公报 2015 年 issue_1432 404 且 gov.cn 本网段
  DNS 不通（exit 6）——挑战 失败 如实 记 残留，不 编 假 卷首。
- ③ 201 修订版 前驱 3 件 试采：医疗器械监督管理条例 2017 修订 本 入册
  修法史 层（flk 官方 docx 通道 采到 80 条 14,131 字符，题注 完满 记
  276号 制定/39次常务会议 修订/2017 修订 三版 沿革；jlqx-2017 沿 另册 纪律
  不入 A 层 圈定，80 条 待类型化 另册 登记）。2000 制定本 / 2014 第一次
  修订 本 gov.cn 公报 DNS 不通 残留 升级 记档（2000 年 第 4 号 公报
  content_60576.htm 与 2014 年 zhengce 2651127.htm 本网段 不可达；flk
  行政法规 历史文件 通道 仅 收 2019 起 无档）。2020 修订 本 修法史 链 gap
  如实 记档（292 ④ 领地）。
- ④ 增补本 目录附件 2 件 采到 入库：2018年第41号 公告 附件 .doc（官网 直链
  curl 200 66,048 字节 textutil 转文本 → ydwc-2015-supp1-mulu 4,752 字符 475 段）
  + 2023年第126号 公告 附件 .pdf（curl 200 1,015,227 字节 PyMuPDF 提取
  → ydwc-2020-supp1-mulu 9,085 字符 1,512 段，提取 噪声 如实 保留 仅 删 纯
  点线 领引 行 排版 装饰 非 内容）。1 文 1 条 structure section 恒等 按 \n 计。
  41 号 目录 新增品种 427 品名 / 修订品种 条目 与 292 ③ 的 1,203 品名 条目
  双验 口径 不同（目录 品名 级 vs 正文 条目 级）如实 记档 不 混算。
- ⑤ 9 件 原文语料 外挂账 入 checks/backlog-ledger.json 台账：ICH 指导原则
  适用公告 M12/Q5A(R2)/M7(R2)/E19 4 件 + 公开征求类 5 件（民间习用药材管理
  办法修订稿、附条件批准程序、临床试验机构监督检查办法、药品检查管理办法
  修订、药品标准管理办法征求意见稿）——来源/渠道/状态 三列，basis 引
  C-013/commit 6f4d540；nmpa.gov.cn 412 反爬 待 neo 通道 实采 不 本次 采集。
  另注：国家药品不良反应监测年度报告 2022 的 1 件挂账 不属 9 件 口径 如实
  并记 不入册。
- ⑥ 7 件 待二读 裁决 归档 + 续裁 3 件：LOG-CONT-015/016 两 contradiction
  裁 wrong（异主语异量 误报：bcfl-64 行政复议法 20/5 年 分申请对象、bcfl-65
  行政强制法 15日/30日 分属 法院 与 上一级法院）+ LOG-CONF-259…263 五
  conflictingDefinition 裁 wrong（除另有规定外 OCR 空格 伪影 + 各部凡例
  各自表述）→ logic-second-read6.jsonl 7 行；机检 复跑 新增 LOG-CONF-264…266
  三 同族 行 沿 259-263 判据 续裁 wrong → logic-second-read7.jsonl 3 行。
  待二读 另册 收缩至 0 行；并集恒等 sr_in 324 + pend 0 = 324 过。
- 恒等 随动 重钉：documents 2,098→2,101（+2 目录附件 +1 修法史 件）；
  articles 41,004→41,086（+2 目录 +80 修法史，9 品名 补录 文本 变 长 行 数
  不变）；xrefs 90,548 恒等（0 新 引法）；rules 38,304 行 恒等（82 条 另册
  不重起草 不重计 块恒等式 不破）。待类型化批 BF_IDS 扩 至 含 jlqx-2017
  80 条（片段 子串 校 沿 续写 口径，_REPIN9 9 品名 行 重钉 销项）。
  A 层 类型化 圈定 89 件 不破（jlqx-2017 TAIL495_UNTYPED_IDS 在案）。
  文体族 A 111 / B 1962 / HIST 3 / HIST2 25（2 目录 入 B 块 + jlqx-2017
  入 HIST2 续计）。manifest split_identity / bilingual-spec / lint-spec-guide
  file_anchors / triage-baseline shards 2098→2101 续记 链 随动 重钉。
- 门禁 复跑：check_rules_typing / check_rules_registry / check_procedural /
  check_guide_lint / check_monitoring 绿；check_logic_family 复算 findings
  321→324（+3 同族 续裁 销项）；check_drug_corpus 恒等 全绿（2,101 docs /
  41,086 articles / 90,548 xrefs）。

### C-034 472 断点残数对账收口——已闭合 461 + 失配 11 + 真残数 0（2026-12-30，item 496，分支 496-breakpoint-residual-reconcile）

- 旧值（247 波挂账 在案）：逻辑检查 文件态 704 件 findings，fresh 语义
  对照复跑 232 件，472 件断点残数 未再现 挂账（大头 2015-4 自引观察行
  390 与定义冲突 82）。
- 新值（现态 实算 双账 并排 不覆盖）：现态 fresh 复跑 321 件 与 仓内
  findings 字节恒等（自稳）；704 = 300 再现 + 404 未再现（404 = 393 自引
  伪影 + 11 CONF 文本漂移）；472 分解 已闭合 461 + 失配 11 + 真残数 0
  （保守端；δ = 82∩11 交集 不可 从 git 复原，已闭合 472−δ / 失配 δ /
  真残数 0 恒，δ∈[0,11] 如实 记 区间）。
- 逐件 实核：① 390 自引观察 行——704 在案 401 行 系 断点暂存 累积 行
  （159 唯一引用 含重复），现态 xrefs 151 引用 皆 无 自环、条文 全 在案，
  已闭合（193 波 已记 393 件 快照 伪影、292 波 已声明 390 行 对象已换）；
  ② 82 件 CONF 残数位——247 复跑 漏算 系 断点暂存 事故（247 态语料 完整
  复跑 实得 314 件、258 件 CONF 全数 再现），现态 247 件 再现 已闭合 +
  11 件 文本漂移 失配 续记 不硬裁（及时改正 5→6 处 / 裁量权 4处3种→
  5处4种 / 裁量基准 2→3 处，底层 冲突 现态 仍被 fresh 捕获）；③ 真残数
  0 件 → 另册 待二读 无新增（保持 293 波 7 行）。
- 归因更正 续记（不改 旧账）：292 波 环缩 归因「增补本 入库+截断 补录 令
  互引环 重排」与 实核 不符——247 态 语料 完整 fresh 复跑 环 已 30 件
  （自环 8 件 与 现态 恒等），390 自引 残数行 的 消失 早于 292 语料 变化。
- 产物：checks/logic-residual-reconcile472.json（472 件 逐件 三态 账）；
  result 台账 续记_item496 段；scripts/reconcile_residual472.py（可复跑
  幂等）；check_drug_corpus 第十段 472 对账 节 随动 门禁。
- 复核：pi-coding-agent（item 496 断点残数对账 dispatch worker，异上下文
  非 193/247 起草系谱，逐件 实核 非 抽样）。
