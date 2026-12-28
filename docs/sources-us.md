# 美国官方数据源调研（sources-us）

> 实网核实日期：2026-10-31。**州法域另册**：49 州 + DC 取源普查与纽约州通道实核
> 见 **docs/sources-states.md**（2026-12-28，NY 州法最小集已落地：
> `openlaw-us -ny-collect / -ny-ingest`，schema v24 州法两级）。联邦/州分野：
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
