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

- **已核实**：批量下载页对自动抓取返回 403/404（UA/会话限制）——与 flk 同类
  待遇。批量 XML 下载在官方页面对人工浏览开放；自动化通道未证实前**不开采集**，
  联邦法律现行文本以 govinfo Statute Compilations 为主。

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
- **PPP**：批量仓库仅 2009–2016 共 8 个年度卷（Public Papers of the
  Presidents），本轮登记未实跑，挂账。

### 6.2.1 2000–2023 全段补采（2026-12-30/31 实跑，主人放行 P5 压箱底）

- **先量后采（逐年度取源清单）**：2000–2023 共 24 个年度 zip 全部
  实核存在（bulkdata 路径 `…/bulkdata/FR/<y>/FR-<y>.zip`，逐包 Range
  实取字节，2026-12-30 实核）：2000–2010 在 FR sitemap 树年度清单
  在册，2011–2023 不在册、走 bulkdata 直取（坑账 6.4⑤，专用 runner
  两形态通吃）。字节合计 **3,191,150,377（≈3.04GB）**，逐年度
  119.4/108.0/115.8/117.6/119.0/119.4/125.6/123.7/136.8/117.1/
  139.6/146.2/139.3/143.5/143.8/149.5/176.3/111.2/120.0/129.7/
  156.2/131.8/141.8/160.1 MB。现库覆盖核对：330 令全部落
  2024/2025/2026（18/239/73），2000–2023 全缺——缺口逐笔记账成立。
- **实采**：`openlaw-us -collection FR -bulk -fr-years 2000,…,2023`
  （本轮实测链路 ~1MB/s，远好于 12-28 的 ~100KB/s 级）：**24 包全部
  采齐，下载 24 / 复用 0 / 失败 0**，共 3,043.3MB 落
  `incoming/us/FR/`，逐包 sha256 留痕 + import_log 逐包留痕
  （2xx 采证全在案）。日报 **6,730 期**（27 包含 2024–2026 旧包），
  EXECORD 节点 **1,327 份**。
- **实跑入库**：**967 令新入库**（effect_level 行政命令，新条目一律
  pending），逐年度 41/63/33/40/46/27/26/33/30/41/36/34/38/21/32/
  28/40/63/35/47/67/93/29/24（2000→2023，合计恒等 967）。
- **恒等式闭合**：1,327 EXECORD = 967 新入库 + 333 库内已存在
  （2024–2026 旧 330 + 同号重刊 3：EO 13526（2010）与
  13719（2016）修订重刊为本轮新挂，EO 14388 为旧账，均先后
  入库、后者 skip_dup_db，实核各同号恰 2 份）+ 27 未成令
  （标识行非「Executive Order … of 日期」形态）。行政命令总件数
  恒等 **1,297 = 330（旧）+ 967（新）**，逐年度可对账。
- **未成令 27 份如实挂账**（不硬凑不造名，逐条
  `reports/fr-eo-2000-2023-rerun.json`）：2000–2023 内 25 份 +
  2025/2026 旧账 2 份。实核成因（FR-2010 六份全检 + 2001 抽检）：
  均为**非 EO 总统文书**——Military Order（2001 军事令）、
  Proclamation（公告）、Presidential Determination（总统决定）等，
  标识行照录原文但解不出 EO 编号；分布 2001×2、2003×1、2009×3、
  2010×6、2012×1、2013×3、2014×3、2016×4、2020×2。EO 与其他总统
  文书在 FR 内自成一档（行政命令），文书归类粒度挂账 6.5 待拍板。
- **机器自动确认**：`openlaw-us -auto-confirm` 例外条款追溯执行——
  967 件新令四判据全过（官方结构化源 + 采证全 2xx + 结构校验过 +
  零冲突零未决注记），**机器确认 967 / 例外 0**；EO 通道累计机器
  confirmed 1,297 件。
- **幂等复跑**：复跑 imported 0 / skip_dup_db 1,300（可解析 1,300 =
  1,297 已入库 + 3 重刊）；未成令 27 照旧逐条上报。
- **体积账**：磁盘增量 3,043.3MB（24 年度 zip 留证）+ 派生层新增
  967 份逐令 provenance json 1.1MB + 967 份 xml/ 层 EXECORD 原文切片
  10.2MB（EO 通道累计 1,297 份/21.2MB）；下次整库备份（只备语料
  不含 .git）体量增量在 GB 级，备份纪律不变。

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

### 6.5 剩余挂账（截至本轮实跑，2026-12-28）

- COMPS 挂账 24 包（跨包撞号 14 / 拨款与早期公法无现代节构 9 /
  approvedDate 不合法 1，逐条见 `openlaw-us -ingest-comps -json`）；
  另 COMPS-9543 留证 404（清单在册、服务器无包）待 govinfo 修复后重跑。
- ~~FR 2000–2023 年度 zip 未采~~ **已销项（2026-12-30/31，§6.2.1）**；
  EO 14388 修订重刊（同号第二本）挂账待人工裁决版本链。
- 非 EO 总统文书 25 份（2000–2023：Military Order / Proclamation /
  Presidential Determination 等，标识行解不出 EO 编号，逐条见
  reports/fr-eo-2000-2023-rerun.json）挂账待文书归类粒度拍板。
- 「Decision」类总统文书（非 EO/ proclamation）不成令，挂账待拍板粒度。
- 行政命令节级拆分（FP 节标记跨年格式待实核）。
- FR 日报全文：年度 zip 采到的年度即有全文留证，逐日级解析未做。
- PPP 8 个年度卷未实跑。
- USCODE bulk 旁路（未出现）；eCFR API 条款人工确认（§2）；SCD 归
  LocalCases（§1）。
