# 美国官方数据源调研（sources-us）

> 实网核实日期：2026-10-31。**州法域另册**：49 州 + DC 取源普查与纽约州通道实核
> 见 **docs/sources-states.md**（2026-12-28/29，NY 州法已全量落地 102 法
> 39,364 条：`openlaw-us -ny-collect-full / -ny-ingest-full`，schema v24
> 州法两级）。联邦/州分野：
> 本文只记联邦通道；州法层级登记见 docs/design-multi-jurisdiction.md §2。本文只记录**已核实**事实；未核实项如实标注，
> 不得据以开工。版权前提：美国联邦政府作品不受版权保护（17 U.S.C. §105），
> govinfo/eCFR 均为官方开放程序化入口——与 flk「禁止自动化」性质相反。

## 1. govinfo.gov（GPO，主通道）

- **robots.txt 已核实**：对 `*` 未禁止 `/content/`、`/bulkdata/` 路径（只禁
  `/app/search/*`、 Drupal 内部路径等），并公布全套 sitemap 索引，含
  `USCODE / STATUTE / CFR / ECFR / FR / PLAW / USREPORTS / USCOURTS` 与
  **bulkdata 子 sitemap**（`/sitemap/bulkdata/{CFR,ECFR,FR,STATUTE,PLAW,…}/sitemapindex.xml`）。
  即：批量数据目录对自动化抓取开放（骨架即以 sitemapindex 为已验证入口）。
- **Bulk Data Repository 已核实**（https://www.govinfo.gov/bulkdata/）：机器可读
  XML 批量仓库，收录（2026-10-31 页面实况）：
  - Code of Federal Regulations（Annual Edition）——联邦规章年度版
  - Electronic Code of Federal Regulations（ECFR）——联邦规章现行版
  - Statutes at Large（xml uslm beta）——法律原始文本（会期法）
  - Statute Compilations（xml uslm beta）——法典化条文（US Code 性质，beta）
  - Public and Private Laws（xml uslm beta）、Federal Register、Public Papers 等
  注意：**USCODE 集合不在批量仓库清单内**（站内可浏览、sitemap 有，但无 bulk 包）；
  联邦法律现行文本以 Statute Compilations（beta）承载，格式稳定性待观察。
- 2026-11-30 集合名实查订正：官方 slug 以 bulkdata 落地页为准——
  Statute Compilations = **COMPS**（sitemapindex 实得 **1,097** 条编纂清单；
  早期骨架误记为 SCD，已订正）；**SCD = Supreme Court Decisions 1937–1975
  （FLITE）**，属裁判文书，按 AGENTS 纪律归 LocalCases，本通道集合名单已
  剔除；ECFR 每 title 一个**现行全量 XML**（非 zip、无每日快照入 sitemap，
  实得 49 个 title）；STATUTE sitemapindex 实得 138 条；PLAW 实得 10 届国会；
  robots 当日实况复查对 `*` 无 /bulkdata、/content 的 Disallow。
- 2026-12-01 ECFR 全量留证实跑收口：49 个 title 现行 XML 全部落
  `incoming/us/ECFR/`（共 824,248,197 字节 / 磁盘 804MB，逐包 sha256 +
  import_log 留痕，49 条 success 痕与磁盘文件逐一对账）。
  坑账两条：① 大包在长链接上会被中间链路成流截断（HTTP/2 stream
  INTERNAL_ERROR，title-40/154MB 级反复发生），包下载已改为 Range 断点续传
  （`.part` 保进度、写完改名正证，带同包测试 TestUSGovinfoPackageResume）；
  title-40 实跑 5 轮续传完成。② 单请求超时需要长尾（默认 30s 对 MB 级包
  必然成片失败；实跑用 30m 预算，每轮仅补缺口）。
- 每个集合目录含 Resources（XML schema、XSLT、用户指南）——解析器实现前必须先
  按 schema 校验样例，不得凭猜解析。

## 2. eCFR（ecfr.gov）

- **实况已核实**：HTML 页面对自动化访问有 CAPTCHA 墙（明示「程序化访问仅限
  开发者 API」）；robots.txt 对 `*` 禁 `/api/versioner/v1/full/` 与
  `/api/renderer/v1/content/`（搜索引擎护栏）。
- 官方立场与 robots 护栏存在张力：API 是官方指定的程序化入口，但全文端点被
  robots 禁抓。本项目按 fail-closed 纪律处理：**规章现行全文改走 govinfo ECFR
  批量包**（robots 开放、无 CAPTCHA）；eCFR API 仅在不触碰被禁路径
  （如 titles/structure 元数据）且遵守官方 API 条款时可用——接入前需人工确认条款。

## 3. uscode.house.gov（OLRC）

- ~~批量下载页对自动抓取返回 403/404~~ **已订正（2026-12-31 实核）**：新版站
  批量下载走 `download.html` 的 releasepoint 目录（唯一 releasepoint
  119/162not155），curl 默认可达；旧 403 是对旧 `browse/`、`view.xhtml`
  路径的探测（新站全部 404）。逐包 zip（58 title + 全量 All，108MB，
  USLM 1.0.15 XML，逐节带 sourceCredit 公法节号引用）已采入库，
  实核详见 §7。联邦法律现行文本仍以 COMPS/govinfo 为主力，USCODE
  作旁路核对通道（已登记可用）。

## 4. Federal Register（federalregister.gov）

- 官方开发者 API 存在（HTML 有 CAPTCHA 墙、API 为官方程序化入口，同 eCFR）；
  行政命令（Executive Orders）亦有 govinfo FR/PPP 批量旁路。本期未实装，仅登记。

## 5. 通道决策（骨架所依）

1. 联邦规章 → govinfo ECFR 批量包（robots 开放；每 title 一个现行 XML，
   只收现行版——快照非法定版本，沿革另行处理）。用户拍板 2026-11-30。
2. 联邦法律 → govinfo COMPS = Statute Compilations（beta，格式观察期，
   集合名订正见 §1）；USCODE 批量旁路若出现再切换。
3. 行政命令 → govinfo FR/PPP 批量（后续）。
4. ECFR **part 级解析入库已实施并实跑**（2026-12-01，`openlaw-us -ingest-ecfr -data data`，
   默认离线，`-dry-run` 试采）：law=part（`us_ecfr_tNN_pX`），effect_level 一律
   **联邦规章**，生效日取 part 注记（SOURCE/CITA）FR 引用中 ≤今日 的最新日期，
   未来生效注记只入 notes 不取为生效日；注记照录原文；新条目一律 pending。
   同号 part 冲突按**源码证据裁决、绝不先到先得**：HEAD 细编号（如 PART 101-1）
   各自成法 → `(CONTINUED)` 分段并入同一法 → 章级括注（law_id 缀 `_cN`、法名括注
   章 HEAD 原文）→ 仍不可裁决即 conflict fail-closed 拒绝入库。实数：Parts 台账
   9,708 = 入库 ok 8,258（230,271 条）+ merged 32（分段并入成员）+ skip_reserved
   1,344（[RESERVED] 占位）+ skip_no_date 53 + skip_empty 19 + skip_noname 2；
   conflict 0、failed 0；幂等复跑 imported 0、skip_dup_db 8,290。章级括注终版仅
   1 条：40 CFR part 52 跨卷（CHAPTER I/II 平行各成一行 `…_p52` / `…_p52_c1`，
   法名括注章 HEAD 原文）；part 外附录（22 章级 APPENDIX、
   602 CHAPTER）只如实上报不成法。留证与解析共用同一 runner 纪律，
   provenance 逐法落 `data/provenance/<doc_id>.json`。
5. 留证链路已实装两级（`openlaw-us -collection ECFR` 清单模式；
   `-bulk` 留证模式：集合清单 → 逐 title 拉 title 清单 → 逐包下载现行 XML，
   落 `incoming/us/<COL>/`；留证存在即复用（不请求不写痕），单点失败不停摆、
   中断 = partial 如实，重跑自动补缺口）。大包实测经代理链路速度不稳定，
   单请求超时需要长尾（实跑教训：默认 30s 对 MB 级包必然成片失败，
   40MB 级包实测需 ≥10 分钟预算）。全文解析入库已开通（写路径从严，
   带真实链路测试）：`openlaw-us -ingest <批量包解出的 USLM XML> -doc-id … -effective …`，
   新条目一律待复核（见 design-multi-jurisdiction.md §6）。
6. 限速 ≥2s/请求、robots 前置 fail-closed、原始响应落 `incoming/` 留证、
   每次访问进 import_log——与中国/欧盟通道同一纪律。

## 6. 2026-12-28 整合轮（COMPS 联邦法律 + FR 行政命令）

本案在 12-01 ECFR 落地基础上补齐 USA 面剩余通道：联邦法律（COMPS =
Statute Compilations）与行政命令（FR 日报内的 EXECORD）。分支
`usa-comps-fr-integration`，与 `openlawdata-usa-federal-consolidation`
同源。实跑数字与坑账见 6.4/6.5，实跑结论以本节为准。

### 6.1 COMPS 实核与全量实跑

- **形态订正（实核，2026-12-28）**：一包 = 一部公法（Public Law）的编纂
  文本，**不是** U.S. Code 按 title 的编纂——根元素 `<statuteCompilation>`
  （小写 USLM 家族），`<meta>` 携带 citableAs / docNumber / congress /
  approvedDate / currentThroughPublicLaw / processedDate /
  containsShortTitle；`<main>` 下顶层 `<section>`（num + heading +
  content，内嵌 subsection/paragraph/quotedContent）。§1 底稿「Statute
  Compilations 承载联邦法律现行文本」订正为：承载的是每部公法的**现行
  编纂文本**（as-amended through 形式），USCODE 按 title 编纂仍无 bulk 旁路。
- **清单实核**：sitemapindex 实得 **1,119** 条卷级清单（每卷一份
  `…/COMPS/<fileId>/sitemap.xml`，内恰一包 `bulkdata/COMPS/COMPS-<fileId>.xml`），
  较 11-30 登记的 1,097 增 22 条（GPO 持续上新，留证以当日实拉为准）。
  其中 **COMPS-9543 实核 404**（清单在册、服务器无包，govinfo 侧缺件）——
  留证报告如实 failed 1 条，挂账待重跑。
- **体量盘点**：逐包 Range 盘点（1,118 包实得 + 1 包 404），实采
  **533,623,481 字节（508.9MB）**——与 ECFR（804MB）同量级或更小，
  按拍板纪律全量实跑，不分批。
- **schema 校验（① 前置，先于解析器实现）**：样例 COMPS-16988 与
  COMPS-16976 经 `uslm-2.0.10.xsd`（官方声明版）xmllint 全项校验通过。
  导入侧缺件四处，见 6.4 坑账①。
- **入库**：`openlaw-us -ingest-comps -data data`（默认离线，支持 -dry-run）。
  law = 公法（`us_comps_pl<届>_<号>`，无届号回退 `us_comps_<fileId>`），
  effect_level 一律**联邦法律**；条文 = 顶层 `<section>`（嵌套 subsection
  全文照录并入外层 content，零重复纪律同 ParseUSLM）；生效日 = meta
  approvedDate（元数据原文，不从正文猜）；修订截至 currentThroughPublicLaw、
  GPO 转换日、同包短标题清单照录 notes；一律 pending；幂等复跑
  skip_dup_db；dc:title 缺失 skip_noname 不造名。
- **实跑（2026-12-28）**：**1,094 法 / 49,744 条入库**（全部 pending，
  jurisdiction=US 真实推导），台账恒等式 1,118 = ok 1,094 + 挂账 24：
  跨包撞号 14（同一公法多包编纂，如 SOCIAL SECURITY ACT 独占 6 包，
  源码证据不足以裁决先后，fail-closed 转人工）、无 section 9（拨款案
  `<division>/<title>` 结构与 1902/1916 早期公法 DTD 透传形态，非现代
  节构）、approvedDate 不合法 1（元数据原文 "--"）。同号 section 源码
  事实 51 法（如两处 SEC. 297A）按原文顺序并入同一条号行共 2,822 块，
  溯源 notes 逐法披露；幂等复跑 imported 0 / skip_dup_db 1,094。

- **挂账 24 包处置续记（2026-12-31，P4 小尾巴清零批）**：逐包实核后
  补两通道——① 无编号节构透传兜底（无节构 9 包）：顶层零编号 section
  时取每个顶层 `<foreign role="passthroughContent">` 与 `<section
  class="inline" role="undesignated-level">` 块为一篇，篇号 = 块内首个
  header/heading 照录，无题/重号以「透传块 N」「（续 N）」显式打标；
  7 包全文入库（11570/11978/16903/17488/3061/5317 等），17683 导文壳
  入库 pending（govinfo 空壳仅导文一段，正文源缺挂账待补件），10406/
  5107 实为同公法异卷编纂（孪生包 13661/10282 已入库 → skip_dup_db 转
  同号异文本定档）。② 替代制定日通道：meta approvedDate 缺失/不合法时，
  包内脚注点名本法（dc:title 大小写不敏感同名）且「which was enacted
  月日年」各 occurrence 一致时取用并照录披露——仅 77777777 命中（脚注
  4 处一致 July 1, 1944，1,212 篇入库，生效日 1944-07-01）。不猜：脚注
  点名别法或日期不唯一即不取，照旧 skip_no_date。

### 6.2 FR / PPP 行政命令

- **FR 批量仓库实核**：年度 zip 形态（`bulkdata/FR/<year>/FR-<year>.zip`），
  收录 2000–2026 共 27 个年度包，实测 100–188MB/包、合计 ≈3.5GB。
  集合 sitemapindex **逐年混列**嵌套索引（`<year>/sitemapindex.xml`，内为
  月级索引）与年度清单（`<year>/sitemap.xml`）。实核（坑账 6.4⑤）：
  **2000–2010 年度清单在册逐包列年度 zip；2011 起年度 zip 不再进
  sitemap 树**，只剩嵌套索引——通用 RunUSBulkEvidence 会把嵌套索引
  当包下载错切，故设专用 runner `ingest.RunFRAnnualEvidenceYears`：
  在册年度走清单，不在册年度按 bulkdata 路径直取年度 zip（形态由
  在册清单 + 4 个年度 Range 实核钉住），`-fr-years` 限定年度分批实跑，
  未跑年度挂账如实。
- **行政命令形态实核**（FR-2025-01-24 期样例 + 2024–2026 全量盘点）：
  `<PRESDOCS><PRESDOCU><EXECORD>`；标识行
  `<EXECORDR>Executive Order 14145 of January 19, 2025</EXECORDR>`
  （编号与签署日照录可解，注意用**月份全称**，与 FR 引用的缩写不同，
  见 6.4 坑账③）；标题取首个 `<HD SOURCE="HED">`；正文 FP/P 块。
  实核两事：① 多数日子无总统文书——零 EXECORD 是常态不算失败，
  根元素非 FEDREG 才 fail-closed；② 同一份 EO 在期内的 `<PTITLE>` 头
  副本用「编号—标题」破折号形态且无签署日（如
  `Executive Order 14390—Combating Cybercrime…`），**不在 EXECORD 节点
  内**——解析器只走 EXECORD 节点，天然避开头副本（实核 2024–2026 全部
  333 份 EXECORD 正文标识行均为「of 日期」形态，无一例外）。
- **入库**：`openlaw-us -ingest-fr-eo -data data`。law = 令
  （`us_fr_eo<NNNNN>`），effect_level 一律**行政命令**，生效日 =
  EXECORDR 签署日，刊期日入 publish_date，卷期与刊期原文照录 notes/md；
  节级拆分本轮不做（FP 节标记跨 26 年格式漂移未实核，全文即一节显式
  打标，挂账 6.5）；EXECORD 原文字节切片经 Importer 归档 xml/ 层
  （哈希可回溯日报原字节）；一律 pending；标识行解不出的 EXECORD
  skip_unparsed 逐条上报不静默丢。
- **本轮实跑（2026-12-28）**：FR-2024/2025/2026 三个年度 zip 全部采齐
  （187,899,366 + 101,376,982 + 146,199,155 = **435,475,503 字节**，
  unzip 完整性逐一校验），日报 743 期，EXECORD 333 份。2000–2023
  挂账（≈2.9GB，链路速度实测 ~100KB/s 级，预算内跑不完不硬撑；
  runner 已就绪，复跑即续）。
- **实跑入库**：**330 令 / 330 条入库**（全部 pending，effect_level
  行政命令，生效日 = 签署日，刊期日入 publish_date），台账恒等式
  333 = ok 330 + 撞号 1（EO 14388 修订重刊同号，先后入库、修订本
  skip_dup_db 挂账）+ 未成令 2（「Decision of October 6, 2025」类总统
  文书非行政命令，标识解不出不成令，如实上报）；幂等复跑 imported 0
  / skip_dup_db 331。
- **PPP（2026-12-31 实核＋实跑，P4 小尾巴清零批）**：批量仓库 2009–2016
  共 8 个年度卷（Public Papers of the Presidents）——逐年度目录页列年度
  zip（2.2–3.2MB）与两册 book XML（2008/2017 实核 404，8 卷之外无卷）；
  集合清单 sitemapindex 为 0 字节 200（同 6.4① xsd 缺件症），年度目录页
  为在册核对基准。每卷 zip 采证走专用 runner `ingest.RunPPPEvidenceYears`
  （主机根 /bulkdata/ 直取，同 6.4⑤ 口径；robots/限速/断点续传/sha256
  同一护栏），实采 8 卷 21,950,521 字节零失败。形态实核：每卷两册，根
  元素 `<XML>`（GovInfo 早年 XML 家族，非 USLM）；文书边界 =
  `<item-head>` + `<item-date>`（月份全称日年，如 "January 20, 2009"），
  正文为 `<para>` 段落直至下一 item-head；书前冠与附录条目可无
  item-date（附录清单类 111 件，如实 skip_no_date 不猜）；head 与 date
  之间可隔 PRTPAGE 页码标记（实核 2009 book1 7 处，解析器容忍）。
- **PPP 入库口径**（2026-12-31 实跑）：一总统文书一法（同 FR 行政命令
  「一令一法」），effect_level 一律**总统文书**（schema v25 加法扩一级，
  法域推导 → US）；law_id = `us_ppp<年度>_b<册>_<4 位序>`；生效日 =
  item-date 解析 ISO，原文照录 notes；全文即一节显式打标（同 EO 纪律）；
  文书原文字节切片经 Importer 归档 xml/ 层；一律 pending；幂等复跑
  skip_dup_db。实跑：**5,664 法入库**（恒等式 5,775 = 5,664 实入 +
  111 附录/索引类无日期），例外条款机器确认 5,664（us-govinfo-ppp 通道
  登记，四判据逐件实核；17683 式无正文例外零命中）。

### 6.3 可见面

- `openlaw-coverage` 逐层级报表为通用查询，联邦法律/行政命令随新条目
  入库自动成行（无需改码）；`openlaw-element stats` 空库零输出的修复
  （03cc8da）不受本轮影响（element 与 US 通道无交集）。

### 6.4 坑账（订正与新增，2026-12-28）

① govinfo schema 导入侧缺件四处：bulkdata `<COL>/Resources/` 下的
   dc.xsd（COMPS）与 FRMergedXML.xsd（FR）等一律 200 且 0 字节，
   `/schemas/` 对应路径 404；实跑降级方案——xml.xsd 用 w3.org 官方原件、
   dc.xsd 与 xhtml-datatypes-1.xsd 按引用类型名单本地钉住替身校验，
   COMPS 两样例在替身齐备后全项通过。
② FR 的 schema 校验降级为 well-formedness + 结构校验（FEDREG 根、
   PRESDOCS 层、EXECORDR 标识行、EXECORD 起止配平 fail-closed）。
③ EXECORDR 用月份全称（"January 19, 2025"），ExtractFRDates 的 FR 引用
   用缩写（"Mar. 16, 1999"）——月份映射两张名单各取所需，名单外一律
   解不出、不猜。
④ FR 年度 zip 实测最大 188MB（FR-2024），usPackageMaxBytes 从 256MB
   上调至 512MB（防逐年增长顶到上限）。
⑤ **2011 起年度 zip 不再进 FR sitemap 树**（只剩嵌套索引）：专用 runner
   对不在册年度按 bulkdata 路径直取 zip（形态由 2000–2010 在册清单与
   4 个年度 Range 实核钉住，逐包 sha256 留痕纪律不降级）；首版按
   sitemap 形态写的过滤在 2024–2026 上零命中，已修并带回归测试
   `TestRunFRAnnualEvidenceNestedOnly`。
⑥ 同号 section 与同号 EO 均为源码事实：COMPS 侧 51 法含同号节
   （按原文顺序并入同一条号行）；FR 侧 EO 修订重刊复用同号（14388 ×2，
   先后入库、修订本挂账）；两侧都绝不先到先得、不造第二 law_id。

### 6.5 剩余挂账（截至 2026-12-31 P4 小尾巴清零批）

- COMPS 挂账 24 包已处置（2026-12-31 逐包实核）：8 法销账入库（无节构
  7 包透传全文 + 77777777 替代日 1944-07-01）；17683 导文壳入库 pending
  （正文源缺挂账，待 govinfo 补件后复跑）；18092 真重复销账（与 10429
  字节差仅 fileId/processedDate 两行）；15 包同号异文本定档（10 法：
  74–531 Social Security Act 六卷编纂、103–236/86–645/85–500/90–483 多
  title 分篇编纂、118–15、111–8、102–90，及 10406/5107 同公法异卷）——
  2026-12-31 版本链批已按版本链入账（修订链/并行篇判据见
  docs/reports/comps-versionchain-dryrun-2026-12-31.md）。恒等式 1,118 =
  1,102 法 + 1 真重复 + 15 定档。另 COMPS-9543 留证 404 于 2026-12-31
  复测仍 404，定档：服务器缺件（清单在册、服务器无包，多日未修复）。
- PPP 附录/索引类 111 件无日期条目挂账（附录清单类非文书，留证在案）。
- FR 2000–2023 年度 zip 未采（行政命令 2000–2023 随挂；runner 就绪）。
- 版本链批实跑恒等式（2026-12-31）：COMPS 1,102 法不漂 / 条文 51,355 /
  版本 1,117；EO 1,297 令不漂。15 定档包全数版本链入账；EO 3 例重刊入账。
- ~~EO 14388 修订重刊（同号第二本）挂账待人工裁决版本链~~ 2026-12-31
  版本链批已入账：13526/13719/14388 三例同号重刊均按版本链入账（刊期日
  异+签署日同→重刊同文，序 1 闭合于重刊刊期日、序 2 生效=重刊日至现行，
  doc_id `_r2`）——P3 方案（三）甲案由此落地（§7.3）。
- ~~「Decision」类总统文书（非 EO/proclamation）不成令，挂账待拍板粒度
  （27 份非 EO 总统文书实核与两方案已提，§7.3，待拍板）。~~ **已做
  （2027-01-01 拍板方案①归档执行，§7.4，item 584）**：恒等 27＝14＋9＋4；
  13494 一份签署日解不出挂账定档（拍板不硬判），4 份无签署日布告生效日
  刊期日照录机器确认（续裁④＋拍板追记 2027-01-01）。
- ~~行政命令节级拆分~~ **已做（2026-12-31，§7.2）**：1,232 令重建为节级
  形态，恒等自检逐件通过，复跑幂等；拆分期与 P4 版本链批并发写入的
  两例处置（14075 锁冲突半态、14388 序 1 区间重叠）已修复复跑。
- 总统文书法源性分层（PPP 文书中消息/公告类与演说/声明类的法源属性
  区分）待人工拍板（机器确认仅证忠实于官方源，不裁决法源属性）。
- FR 日报全文：年度 zip 采到的年度即有全文留证，逐日级解析未做。
- ~~USCODE bulk 旁路（未出现）~~ **已实核可用（§7）**；eCFR API 条款
  人工确认（§2）；SCD 归 LocalCases（§1）。

## 7. 2026-12-31 P3 轮（USCODE 官方旁路实核 + 行政命令节级拆分）

### 7.1 USCODE 官方旁路（只读核对通道，不采入库）

- 通道实核：`uscode.house.gov` 新版站可达，批量下载 = releasepoint
  目录逐包 zip；`xml_uscAll@119-162not155.zip`（108,778,152 B，
  sha256 8f51ac31…，留证 `incoming/us/USCODE/`）为 58 title 全量
  USLM 1.0.15 XML，逐节 `<sourceCredit>` 节级引用公法节号——官方
  crosswalk 底账。逐条探测记录：
  `OpenLawData/reports/uscode-channel-probe-20261231.json`。
- 抽样核对（`scripts/uscode_sampling_check.py`，seed=20261231）：
  总体 756 法可映射（COMPS 已入库 1,094 法中官方 credit 能按公法号
  命中者）；抽 33 法覆盖 41 个不同 USC title；92 对文本核对。
- 分型演化与 10 例人工判定：
  `OpenLawData/reports/uscode-sampling-classification-evolution-20261231.md`。
  结论：初版 45 文本差里主导的是脚本三类缺陷（官方嵌套结构只取首
  `<content>` 丢 chapeau；修正指令口径差未分型；行内标记/标题行/边注
  残留），修脚本后终态 文本差 6（均为官方编纂编辑差）；真实文本差
  抽样内 0 例。**不修语料**；注记 23 条全部落实比对分型。

### 7.2 行政命令节级拆分（已完成，重建路径）

- 拆分层在 `parse/frpres.go`（同源解析器派生粒度，版本
  `openlaw-parse/0.1.0+fr-us-sec` 进 autoconfirm 通道谱系登记，不弱化
  判据③）；重建 runner `ingest/frsplit.go`（CLI `openlaw-us -eo-split`，
  同源离线 zip，同 law_id/版本链/留证切片，恒等自检 `VerifyIdentity`
  逐件门控，复跑幂等）。
- 实跑恒等式：**1,300 = 1,232 重建 + 65 不可拆保持全文 + 3 同号异文
  已拆跳过**（拆前干跑：1,300 解析成令，27 未成令不入库；重建后
  行政命令条文 1,297 全文 → 约 8,9xx 节级条）。拆分不造新号：序言
  条号「序言」、各节「SEC. <节号>.」，拼接逐字节还原 Body()。
- 报告：`OpenLawData/reports/eo-split-dryrun-20261231.json`（干跑）与
  实跑 `-json` 输出（见任务回报）。
- 事故账（诚实保留）：首跑在 775 法处批量失败——`dropSameDayDoc` 早期
  未断 `review_log`/`agent_review` 的 document 外键（已确认文档均有
  复核记录行），条文已清而重导未成；修复后复跑收敛，回归例
  `TestRunFROSectionSplitConfirmedDoc` 钉住。

### 7.3 挂账 27 份实核与两方案（待拍板，不代决）

> 2027-01-01 已拍板方案①并执行完毕，落地记录见 §7.4（item 584）。

实核报告 `OpenLawData/reports/eo-unparsed-27-audit-20261231.json`：
27 份 EXECORDR 不成令 = **23 份非 EO 总统文书** + **4 份真 EO 标识行
变体**（13494 无日期、13739 缺 of、13516/13523 为同号更正件）。

**方案（一）4 份真 EO 变体**：标识行正则放宽（日期可选、of 可选）→
13739 回 EO 通道入库；13494 无日期如实挂 `skip_no_date`；13516/13523
归入方案（三）版本链。依据：EXECORD 节点自署 Executive Order，类型
字段不需发明；只放宽解析不造日期。

**方案（二）14 份有编号非 EO**（1 军令 + 6 通告 + 7 总统决定）：
- 甲：并入 EO 通道 + 文书类型字段——但通告/总统决定与 EO 是**两套独立
  编号空间**（Proc 8485 与 EO 8485 非同一文书），今日未撞不保证永不撞。
- 乙（建议）：独立通道 `us_fr_` 前缀 + 档级「总统文书」——P4 已把 PPP
  5,664 总统文书归入该档级（schema v25），FR 非 EO 文书同语义归同档，
  引证以「文书类型 + 编号」区分，与 P4 先例一致。

**方案（三）同号重刊版本链**（EO 13526 更正件 / 13719 重刊 / 14388 重刊）：
- 甲（建议）：同 law_id 双版本走 law_version 链——第二本以重刊日为新
  版本（版本链机制现成，NY 已用），引证可指向具体版本；三例均为真实
  文本修订（已字节级核实），不属重复。
- 乙：两 document 槽 + relation 关联——需新 relation 类型且引证分散，
  不取。

**方案（四）9 份无编号文书**（2 封缜 + 3 CFIUS + 2 指定 + 1 通知 + 1 决定）：
- 甲（建议）：以「公布日 + 序位」定位入库，显式标注「无编号文书」，
  不造文号；引证可达。
- 乙：维持挂账不入库——零风险但引证不可达。

以上四案待拍板后执行；本次只落方案与实核依据，不动库。

### 7.4 挂账 27 份归档执行（2027-01-01 拍板方案①落地，item 584）

- 拍板＝四案并取：14 份有编号非 EO 走方案②乙（独立通道
  `us-govinfo-fr-presdocs` + 档级「总统文书」，引证以文书类型＋编号
  区分）；9 份无编号走方案④甲（公布日＋该期序位定位入库，显式打标
  「无编号文书」，不造文号）；4 份真 EO 标识行走方案①（13739 缺 of
  回 EO 通道入库；13494 签署日解不出如实挂账定档；13516/13523 更正件
  按方案③甲版本链）。恒等式 27＝14＋9＋4 逐份恰一态闭合。
- 文书类型分层（schema/登记册）：`dict_doc_form` 加法登记 US-MO 军令 /
  US-PROCL 通告 / US-PDET 总统决定 / US-NDOC 无编号文书（词表种子
  幂等随 schemaSQL 落地，无需结构迁移，同 88c834e 先例）；EO 层存量
  回填 US-EO（行政命令法 doc_form 为空者，幂等报数）。通道登记册
  （ingest/autoconfirm.go）新增 `us-govinfo-fr-presdocs` 一条；fr 通道
  增补派生形态 `fr-us-ident-relaxed`（标识行放宽：of/签署日可缺，
  日期尾锚定编号后——13523 尾文「December 24, 2009」是休业日非签署日，
  实核钉住不误读）。
- 版本链两例：13516 同号更正件挂 `us_fr_eo13516` 版本 2；13523 首刊以
  误印号 15323 入库（来源 XML 自署，非语料差），更正件按「正文所引
  首刊刊期日唯一命中」挂 `us_fr_eo15323` 版本 2（改号照录），并登记
  别名 13523（source=corpus-text，出处＝更正件正文可溯源）。两例生效日
  取重刊刊期日（拍板方案③甲），签署日照录缺失不猜。
- 4 份布告（9198/9215/9216/9527）标识行无签署日：首跑以刊期日承载
  标推断转人工；**续裁④＋拍板追记（2027-01-01）改刊期日照录不标推断**
  ——刊期日即公布日、有官方刊载实据，不算推断（刊即生效），布告类
  无签署日，四件所引日期皆为首刊签署日或首刊刊期日，与本件生效日
  不同角色无冲突（若有冲突则保 pending 逐件记因）；订正复跑销标重建
  后转机器确认。**13494 另案：依拍板仍挂账 skip_no_date 定档 EO 通道**
  （方案①拍板原文明说，不硬判；续裁③ 刊期日回退入库不取）。
- 续裁②③（2027-01-01）：13523 保别名不另立法——系 15323 误印号，
  同一份文书印错号非新文书，判据（误印号、与 15323 同文、来源同一份
  EXECORD）写入恒等表 4 变体之别名子项；13494 挂账销掉——引文检查
  前置（正文无可引首刊刊期日的不是更正件而是首刊签署本），生效日＝
  刊期日照录回退入库（刊即生效，不造签署日），复跑误挂的版本链第二本
  自愈销记；13494 两 EXECORD（目录行＋首刊签署本）归一法。实库收口：
  27 份逐份恰一态，机器确认全 confirmed；行政命令档 1,299 令，总统文书档
  5,687 件，EO 条文 8,941（+4 逐件可解释）。
- 执行入口：`openlaw-us -ingest-fr-presdocs`（默认离线读年度 zip 留证，
  批先 -dry-run 试采再执行，复跑幂等）。恒等报告：
  `OpenLawData/reports/fr-presdoc-archive-20270101.json`。
