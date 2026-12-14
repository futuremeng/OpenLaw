# report-10 — 阶段五缺口清理批（item 110，分支 phase5-gaps）

对齐日 2026-12-14，承接 docs/standards-alignment.md「缺口」节六项中的
①②④ 与本批顺带两项。语料快照 2,028 件 / 19,342 条 / 7,523 处交叉引用。
复跑入口：`scripts/backfill_phase5_gaps.py` → `scripts/reconcile_sources.py --write`
→ `scripts/build_standards_outputs.py` → `scripts/check_drug_corpus.py`。

## 一、取源台账缺口（缺口 ①，1,936 件无台账逐件留证）

处置：能补的全部补，补不了的兜底定案成文，两档都无的缺口清零。

| 档 | 件数 | 依据 |
|---|---|---|
| 台账三法命中（URL/sha256/doc_id 尾段） | 92 | 台账顶层 provenance 258,743 件（含部门规章 28 件 sha 补录后命中） |
| 语料留证回补·三件套档 | 1,659 | source_url + retrieved_at + source_sha256 齐，回补落盘 OpenLawData/provenance/corpus/ |
| 语料留证回补·兜底档 | 277 | full_text_sha256 兜底，兜底理由按通道成文（见下） |
| 缺口（两档都无） | **0** | 对账 checks/source-reconciliation.json evidence_gap = 0 |

兜底 277 件按层级：指导原则 20（CDE 附件直下件，采集工件 /tmp/drug/cde/
未持久化，源附件 sha 无从复算；文本层含 2 件 mineru OCR 替换已钉
full_text_sha256）+ 省级 127 / 直属 119 / 办事流程 11（官网实采 curl
innerText / BrowserOS 渲染，源为动态页面无离线文件形态，源 sha 本无从
复算，full_text_sha256 钉住实际持有文本，为该通道最强逐件证据）。

**兜底策略定案（何时 full_text_sha 够用 / 何时必须补）**：

1. 源文件在位（本地留证 / 台账 docx）且 sha 未钉 → **必须补**（可复算，
   部门规章 28 件即此例，已补）；
2. 源文件不在位但采集时已钉 sha256 → 三件套留证即逐件证据，**够用**；
3. 通道无离线源文件形态（实采 innerText / 动态页渲染）→ full_text_sha256
   钉住的是「我们实际持有的文本」，**够用**（277 件兜底档）；
4. 上游附件仍在且需逐字节核对（如再版排查）→ **补采复算**，不留兜底。

成文位置：source-reconciliation.json `fallback_policy` 字段 +
docs/standards-alignment.md 缺口节；formalisation.json sources 同步
（277 件 sha 记 null 附兜底口径，2,027 件去重源）。

## 二、源文件 sha256 缺失 305 件（缺口 ②）

- **补 28 件**（部门规章，nbmgzh/govcn 通道）：27 件留证
  `incoming/nmpa/nbmgzh/<hex>.html.gz` 在位 → 解压按源 html 字节复算；
  1 件（gz-7d8c6b46703f，gov.cn 通道）留证 gzip 未在位，台账
  `provenance/govcn_5713746.json` 有逐件留证 sha256 → 照录，retrieval
  字段同步改指台账留证（原指向的 gzip 文件名未在位，属登记勘误）。
- **277 件走兜底定案**（上节第 3 条），不硬凑。
- 生成器复跑对齐：build_drug_corpus.py 组装段新增同源代码
  `_phase5_sha_backfill`（留证在位复算 / 台账留证照录），复跑产物与本批
  已落盘语料一致；manifest.json files.documents.jsonl 恒等随动 + phase5 段登记。

sha256_missing 305 → 277（全部为兜底档，分档恒等入
source-reconciliation.json sha256_missing_by_level）。

## 三、条例 2002 条数差额（缺口 ④，语料 80 vs 「施行文本 84」）

对官方文本逐条核对，**销项**，且挂账数字本身勘正：

1. 语料 80 条 vs flk 官方文本（OpenLawData/docx/flk_be36947e4530_20190302.docx，
   2002 公布 + 2016 一次修订 + 2019 二次修订合文本）逐条核对：**80/80 全绿**
   （每条例文首尾片段在官方文本原样在位，条号集一一对应无缺无余）。
2. 2002 原文实测为 **86 条**（国家行政法规库 xzfg.moj.gov.cn LawID=937 历史
   版本，第八条…第八十六条，第八十六条 = 施行条款）——挂账所记「施行文本
   84 条」为**误计**，勘正为 86。
3. 差额定案：2016 年第一次修订（国务院令第 666 号第三十项）**删去 6 条**
   （原第三十二、四十八、四十九、五十、五十一、七十五条，gov.cn
   content_5047849 修正决定原文可核）→ 86 − 6 = 80；2019 二次修订、2024
   三次修订均 80 条不动；2026 新修订 89 条另档（ypstl-2026 已入库）。
4. 结论：4 条（实为 6 条）差额是**版本间正常删条**，非语料缺口——
   designationGap 挂账销项，CORRECTIONS #2 的 84 数字随 C-013 勘正。

## 四、figureSlip 语义盲区（缺口 ②第 5 条第 2 项）

处置：能机械化查的两检入门禁，查不了的写清盲区边界 + 人工抽样口径。

**已入门禁**（check_drug_corpus.py 第 8 段，`_figureslip_check`，
可 `--figureslip-only` 单跑）：

1. **改指一致检**：已解析族引用（intra/resolved/resolved-alias 且目标存在，
   6,335 处）raw 可解析条号集必须包含 target_article_no——seeded seed-D
   （已解析引用改指另一存在条号）由此捕获，figureSlip 召回 0/1 → **1/1**
   （test_recall_seeded.py 已同步，Lean 参照图仍漏检，语料门禁兜住）；
2. **量纲存在检**：raw 并称/区间内每个可解析条号，目标文档在语料且有
   条表时必须真存在（条号超出目标可解析条数 = 量纲不符）。

现行语料两检 **0 违例**（6,335 处全查）。

配套修复（test_recall_seeded.py，单独 fix 提交 84a97c0）：负控制两处
潜在失效——find_module 误选空声明清单模块（item 94 新增 Bcfl 码系分片
字母序在前）、删除正则强制尾逗号在单条模块上无可改，NC-2 由恒绿转真红。

**盲区边界（查不了的）**：raw 与目标条号自洽、但义项非原指的语义错引
（抽取时引文本身错、归属对而语境错）——机械两检均不可见，需 rules 层
语义比对（与 logic 族同待开检，缺口 ③）。

**人工抽样口径（成文）**：每语料批次，从已解析族引用分层随机抽 100 处
（seed 固定可复现），人工复读「引用语境 ↔ 目标条号义项」并记 verdict；
首轮已跑：checks/figureslip-sample.csv（seed=110，100 处，100 right，
复核署名 worker phase5-gaps）。

## 五、顺带两项

1. **条例 23 处法名裸引归属改法（C-010 定案为归属非销项）**——核实
   **已执行**：现势 xrefs 实测 ypstl-2002 → tz-ydc-222 共 23 处全部
   resolved 且 raw 照录（2001→2019 语义错位为保留项，双版本历史证据
   不动）。C-011 小挂账核验已记，本批复核实毕，挂账销项。
2. **器审长三角审评资讯 63 件不入库**——定案理由入档（C-013 已记
   「资讯类非发文」销项，本批扩写成文）：
   ① 资讯类页面件（审评动态/新闻），非发文，无文号、无规范力、无条结构；
   ② 与 ydcdei 16 件短正文转载件同挂账族（转载短页，正文不具语料价值）；
   ③ 处置定案：**不入库**，挂账转定案；如未来开「资讯档」level，按批次
   口径补收即可（ALLOWED_DOC_LEVELS 加法式扩展路径已留）。
   登记：本报告第五节 + README 挂账总账（挂账转定案注记）。

## 六、收尾恒等

- 生成器可复跑：backfill_phase5_gaps.py（幂等）→ reconcile_sources.py
  --write → build_standards_outputs.py → check_drug_corpus.py 全链绿；
- 台账侧：OpenLawData/provenance/corpus/ 回补 1,936 件留证（三件套 1,659 +
  兜底 277），台账顶层不动（md_path 必填属入库通道，语料件不经其中转）；
- 缺口节更新为已处置状态：docs/standards-alignment.md（①②④ 处置，
  ③ logic 族、⑤ 公示稿 272 件、⑥ predictive power 三项不动如实保留）。