# 美国州法域取源普查（sources-states）

> 实核日期：2026-12-28 首测；**2026-12-30 换网复测（C 档 25 法域 + UT 补记 +
> RI 复验，见 §2.1；现行分档以 §2.1 为准）**。本文只记录**已核实**事实；探得而未深核的一律如实标注
> 「未核实/待复核」，不得据以开工。配套总纲见 docs/sources-us.md（联邦通道）与
> docs/design-multi-jurisdiction.md §2（州法层级「州法律/州规章」登记表）。
>
> 核实方法（当日实况）：对每法域官方现行法典入口做两项探测——robots.txt 获取
> 与入口页 GET（UA 如实标识 `OpenLawResearch/0.1`，超时 20s，跟随重定向）。
> **探测网络为本开发机所在网络（非美国）**：约半数州议会站点对该网络 TCP 层
> 直接不可达（含系统代理旁路复测），这些法域一律记「本网络未核实」，不等于
> 「无官方通道」——换网络复测后更新，不得反向推定。
>
> 纽约州（NY）为本期落地法域，深核结论见 §1；其余 49 州 + DC 按三档普查（§2）。

## 0. 三档判据

| 档 | 判据 | 含义 |
|---|---|---|
| **A 可自动化** | 官方程序化入口（API/批量/静态页）本网络实测可达，robots 无禁 | 可直接进采集通道（仍须限速 ≥2s、留证、fail-closed 同一纪律） |
| **B 人工可达** | 官方入口存在且人工/浏览器可达，但程序化访问被 JS 壳/Cloudflare 挑战/验证码拦截 | 采集需浏览器环境（govlist 通道同类），或等官方 API/批量旁路 |
| **C 本网络未核实** | 该网络下 TCP 层不可达（含代理复测），入口存在性未经本机证实 | 待换网络复测；不推定「无通道」 |

版权口径（州法 ≠ 联邦 §105，如实记录）：美国联邦政府作品依 17 U.S.C. §105 不受
版权保护；**州法无联邦式公共域条款**。已核实的自署口径：NY Open Legislation API
自署「free for any purpose, including commercial use」，来源为纽约州议会
Bill Drafting Commission 系统的官方转载（API 自署「republished from official
sources… isn't an official source itself」）。其余各州的版权自署未逐州核实，
入库前按通道逐一补核。

## 1. 纽约州（本期落地，实核 2026-12-28）

任务书中三个入口的实核结果（含订正）：

1. **legislation.nysenate.gov（Open Legislation，NY State Senate 自建）——A 档，本期主通道。**
   - 官方 JSON API：`https://legislation.nysenate.gov/api/3`，覆盖 bills、resolutions、
     **laws**（现行 + 历史快照 + 已废止）、committee agendas、calendars、members、transcripts。
   - **robots.txt 已实核**：`User-agent: * / Allow: /`（全开放），附 sitemap。
   - **程序化已实核**：无 Cloudflare 挑战（本网络 curl 直连 200，与 www.nysenate.gov
     相反）；免费 API key 制（注册即发，邮箱投递），限速 10 req/s、并发 ≤4、无日配额
     （2026-12-01 起的官方条款，已实核文档）。
   - Laws API 形态（官方文档实核）：`/api/3/laws` 法典清单（实核当日 134 部、
     采证当日 2026-12-28 复测 137 部，lawId 三字母码 +
     lawType CONSOLIDATED/UNCONSOLIDATED/COURT_ACTS/RULES/MISC；注意 Family Court
     Act 的 lawId 是 **FCT** 而非 FCA，PEN 无 3.xx 分级——少年司法条文在
     FCT/CPL，采证实测 404 后订正），`/api/3/laws/{lawId}`
     法典结构树（CHAPTER/TITLE/ARTICLE/SECTION 层级，`?full=true` 带全文；
     子级在 `documents.items` 并带 `size` 对账，结构树 size==items 无分页），
     `/api/3/laws/{lawId}/{locationId}` 单文档（含 `activeDate` 现行修订日、
     `text` 全文、parent 链）；`date=` 历史快照（自 2014-10 起）；updates 更新轮询
     （周批）。响应为 JSON envelope，结构零猜测。
   - 版权与官方性：API 自署 free for any purpose（含商用）；文本转载自州议会
     Bill Drafting Commission 系统，API 自署非官方源——**定位：官方通道转载的
     官方文本**，入库溯源照录该自署。
   - 代码仓：nysenate/OpenLegislation（GitHub，BSD/GPL v3，Java，活跃维护，
     2026-12-19 仍有推送）。
2. **www.nysenate.gov/legislation/laws（NYS Open Legislation 网页版）——B 档。**
   - 官方 HTML 逐条页（如 /legislation/laws/PEN/270.00），robots.txt 已实核为 Drupal
     标准文件，`/legislation/` 对 `*` 无禁。
   - 但**程序化被 Cloudflare 管理式挑战拦截**（本网络 curl 一律 403 挑战页，浏览器
     可过）：自动化需浏览器环境。人工可达，已实核页面含逐条全文、层级注记与
     历史修订日。
3. **public.leginfo.state.ny.us（NY Consolidated Laws 老系统）——本网络不可达。**
   - DNS 正常解析（161.11.129.131），80/443 本网络 TCP 三次 40s 超时（直连与系统
     代理旁路均超时）。两院官网的法条检索均仍指向该主机（nyassembly.gov /leg/ 的
     唯一法典链接）。可达性与形态**待换网络复测**，不据本机超时判死。
4. **任务书所列 nysla.gov：域名不解析（无 A 记录）**——订正：官方 Senate 站点是
   www.nysenate.gov（见 2），官方 Assembly 站点是 **nyassembly.gov**（robots 仅禁
   GPTBot，本网络 curl 200 可达，但其法条检索是指向 leginfo 的外跳链接，自身不承载
   法典文本）。
5. **Court Rules（22 NYCRR）：www.nycourts.gov/rules——B 档，人工可达。**
   - 法院规则库（Court Rules Library）实核在活：按 Chief Judge（#1–81）、
     Chief Admin（#100–161）、Trial Courts（#200–221）、Court of Appeals（#500–540）、
     Appellate Division（#600–1500）分栏 + Search Rules。
   - robots.txt 已实核为 Drupal 标准文件（规则页路径对 `*` 无禁）；但程序化被
     Cloudflare 挑战拦截（curl 403，浏览器间歇可过）。22 NYCRR 程序化旁路未证实。
   - 州规章层级（effect_level「州规章」）的取源挂账：待浏览器通道或 API 覆盖。

**纽约州法入库通道决策（2026-12-28 拍板依据）**：主通道 = legislation.nysenate.gov
Laws API（A 档、结构零猜测、留证 = 逐文档原始 JSON 落 `incoming/us/NY/`）；
nysenate.gov HTML 与 22 NYCRR 记 B 档备用；leginfo 记 C 档待复测。

**落地实核（2026-12-28 实采，非待办）**：key 已注册实取；梁案最小集 16 条
采证全部 200 实核（PEN 10 条：攻击 120.00/.05/.10/.15/.55 + 杀人分级
125.15/.20/.25/.27；CPL 2 条：1.20 少年定义 + 130.20 传票法院；FCT 5 条：
115/301.2/302.1/310.1/353.5 家庭法院管辖与 Raise the Age），逐条标题以 API
detail 实核（如 120.55 Gang assault、125.25 Murder in the second degree、
301.2 Definitions 含 young adult 18-20）；留证 139 KB 入
`OpenLawData/incoming/us/NY/`，入库 3 法 16 条全部「州法律/待复核」，复跑
skip_dup_db 零写入，FTS 检索实核可中。初版清单的 PEN 3.00/3.10 与 FCA 301/302
四条实采 404 订正为 FCT 实号（失败与订正过程均留 import_log 在案）。

### 1.1 全量升格（2026-12-28 主人指认 16 条不反映 NY 应有体量，2026-12-29 落地）

盘点实核（Laws API 全量枚举，137 部逐部结构树实数）：

- 法典类型分布：CONSOLIDATED 94 + COURT_ACTS 8 + UNCONSOLIDATED 32 +
  RULES 2 + MISC 1 = 137 部。**法典型（现行合并法典）= 102 部**，实数
  结构树叶子 39,371 个（docType 分布 PART/TITLE/ARTICLE/SECTION 逐层 size==items
  无分页截断，全量实核零截断）。
- 实采（`-ny-collect-full`，2026-12-29 采集日 UTC 跨日如实记 29 日）：102 部
  整树 `?full=true` 全部 200，留证 148.8 MB 入 `incoming/us/NY/trees/`；
  带正文 SECTION 节点 39,364 个（叶子 39,371 中 7 个无正文如实跳过并在
  逐法 notes 计数）；采后即验（整树可解析且有条文才算采成）。
- 入库（`-ny-ingest-full`）：102 法 39,364 条全部「州法律/待复核」，法名照录
  来源 info.name；29 日文档为现行版，28 日最小集 3 法文档经 AutoExpirePrior
  闭合为一日历史区间（16 条原行不动，FTS 中 16 节新旧两版共存如实）；复跑
  skip_dup_db 102 零写入；coverage 州法律行 102 法 39,364 条待复核，台账
  恒等式 252,737 闭合。
- 挂账 35 部非合并型：UNCONSOLIDATED 32（单行法/历史，非现行合并承载）、
  RULES 2（法院规则类，22 NYCRR 旁的 API 承载，州规章层级取源挂账一并销）、
  MISC 1。不是缺采，是另一种承载；是否入库待人工定口径。
  **（2026-12-29 主人拍板口径已定并落地，见 §1.2）**
- 版本语义：同日重建逻辑（dropSameDayDoc）已建并过门禁测试，但本次实采跨日
  未触发（28/29 两日自然成链）；机制保留待后续同日场景。

### 1.2 非合并型 35 部口径（2026-12-29 主人拍板，参照家族 us-law「流」层/加拿大仓规则块/本仓 ECFR 半口径）

逐部实核（Laws API 元数据，2026-12-29）：**35/35 树根 repealed=false，零整体
废止**——历史/已失效承载类为零（分类账：现行 33 + 无正文挂账 2，见下）。

- **UNCONSOLIDATED 32 部＝「流」层口径**：现行未编纂承载入库，effect_level
  州法律，doc_form 记 US-UNC（dict_doc_form 加法登记），与 102 部法典型并列
  不混层。实采 2026-12-29 UTC：35 部逐法整树 200 留证同一目录 trees/（只追加）；
  **LEH/NNY 两部整树无带正文节点（空壳 fail-closed 拒入）→ 无正文例外挂账
  转人工**（留证在案，非缺采）。实入 30 部。
- **RULES 2 部（CMA 议会规则 / CMS 参院规则）＝「州规章」通道**：schema v24
  预留层级直接用不扩 schema，effect_level 州规章，doc_form 记 US-RUL，
  实入 2 部 155 条（Assembly 70 + Senate 85，逐 SECTION 节点无 text 节点跳过如实）。
- **MISC 1 部（CNS 纽约州宪法）**：现行入库，州法律，doc_form 记 US-CON，
  201 条（逐条 activeDate 照录）。
- 关系不硬拉：slip→codified 对应节段在来源无显式映射证据，relation 零写入
  （如实留空不猜）。确认走例外条款（机器自动 confirmed 33 件，零例外）。
- 恒等式：35 = 实入 33（UNCONS 30 + RULES 2 + MISC 1）+ 无正文挂账 2；
  条文 1,234 = 878（UNCONS 30）+ 155（RULES 2）+ 201（CNS）——逐类闭合。

- **22 NYCRR 试点批（B.3 落地，程序化旁路证实）**：nycourts.gov 规则页
  curl 403（B 档 Cloudflare 实证）但自署链接 Cornell LII 的 22 NYCRR HTML
  承载，LII 可程序化直取（curl 200、robots 开放）→ 采证改走 HTTP（浏览器
  通道降为旁路验证）。试点批 500–540 与 600–1500 两栏逐节采证：目录枚举
  在册 **925 节**，实采 839 节 24.8 MB 入 incoming/us/NY/rules22/（只追加），
  采后验拒入 86 节空壳（内容区 9 字节，无正文例外，留证在案）。入库
  **84 part 839 节**（州规章/US-RUL，逐节最晚修订日照录 notes），机器确认
  84 件零例外。全量 81/100/200 栏待采挂账（runner 就绪，复跑即续）。

## 2. 其余 49 州 + DC 三档普查

> **2026-12-30 换网复测后本节 §2 的三档表为 2026-12-28 首测底账，现行分档以
> §2.1 复测表为准**（C 档 25 法域已逐个复测；另有底账漏记的 UT 补记与 RI 复验，
> 见 §2.1）。首测底账保留不改，作历史对照。

入口 URL 为各州官方现行法典发布者的通行入口；「本网络」列如实记录当日探测
（robots / 入口页状态码）。**A 档 = 本网络实测可自动化；B 档 = 可达但被 JS 壳/挑战
拦截或形态未证实；C 档 = 本网络 TCP 不可达，待换网络复测。**

### A 档（本网络实测可自动化，10 个法域）

| 法域 | 官方入口 | 实核 | 备注 |
|---|---|---|---|
| NY | legislation.nysenate.gov/api/3 | robots 200 全开放 / 入口 200 | 本期落地，§1 |
| MN | revisor.mn.gov | robots 真文件（仅禁 /alpha/ /beta/ 与检索参数）/ 入口 200 | statutes HTML 逐条可达（/statutes/cite/609.05 实核 200）；XML 旁路未证实 |
| VA | law.lis.virginia.gov | robots 200 / 入口 200 | Code of Virginia 静态 title 页实核 200（/vacode/title18.2/ 31KB）；批量旁路未证实（/dataset/ 404） |
| DE | delcode.delaware.gov | robots 404（无 robots 文件）/ 入口 200 | Delaware Code Online 静态承载 |
| WY | wyoleg.gov | robots 404 / 入口 200 | Legislative Service Office 官方承载 |
| AZ | azleg.gov | robots 200 / 入口 200（104KB 静态） | 法规文本承载形态待深核 |
| CO | leg.colorado.gov | robots 200 / 入口 200（55KB 静态） | 法典文本路径待深核 |
| DC | lims.dccouncil.gov | robots 200 / 入口 200 | DC Legislation Information Management System 官方承载 |
| ME | mainelegislature.org | robots 真文件（禁检索参数与 LawMakerWeb）/ 入口 200 | 首页实核 200；法典入口 /legis/statutes/ 静态承载（待深核逐条形态） |
| WV | wvlegislature.gov | robots 404（无 robots 文件）/ 入口 200（24KB 静态） | 法规文本路径待深核 |

### B 档（人工可达 / 程序化被拦或形态未证实，15 个法域）

| 法域 | 官方入口 | 实核 | 拦截形态 |
|---|---|---|---|
| AL | alison.legislature.state.al.us → **alaleg.gov** | 308 跳转新站 / 入口 200 | 新站为 Next.js 应用（自曝 GraphQL 端点 alaleg.gov/graphql、robots.txt 404 且 meta robots=all）；程序化形态待深核 |
| TX | statutes.capitol.texas.gov | robots 200 但返回应用壳 / 入口 200 | Angular SPA：任意路径均回 250KB 应用壳，条文经 JS 加载；批量旁路未证实 |
| GA | legis.ga.gov | robots 未获取 / 入口 200（1.5KB 壳） | 应用壳，形态未证实 |
| IN | iga.in.gov | robots 200 / 入口 200（691B 壳） | 应用壳，形态未证实 |
| SD | sdlegislature.gov | robots 200 / 入口 200「Loading…」 | JS 应用壳 |
| IA | legis.iowa.gov | robots 503 / 入口 500 + WAF 拦截页 | 可达但被拦（「URL blocked」页） |
| CA | leginfo.legislature.ca.gov | robots 200 / 入口 403 | 入口 403（UA/会话限制类），待深核 |
| KS | kslegislature.gov | robots 403 / 入口 403 | 403 拦截 |
| NV | leg.state.nv.us | robots 403 / 入口 403 | 403 拦截 |
| NH | gencourt.state.nh.us | robots 403 / 入口未获取 | 403 拦截 |
| SC | scstatehouse.gov | robots 403 / 入口 403 | 403 拦截 |
| TN | state.tn.us | robots 302 / 入口 403 | 403 拦截 |
| AK | akleg.gov | robots 200 / 入口 403 | 403 拦截 |
| RI | rilegislature.gov | robots/入口 未获取 | 本网络不可达且未获响应，按保守归 B（复测后再定档） |
| NC | ncleg.gov | robots 403（Cloudflare 挑战页）/ 入口 403 | Cloudflare 拦截，浏览器可达性待复验 |

### C 档（本网络 TCP 不可达，待换网络复测，25 个法域）

以下 25 个法域当日 robots 与入口均无响应（TCP 层超时，含代理复测）：

MA（malegislature.gov）、IL（ilga.gov）、NJ（njleg.state.nj.us）、CT（cga.ct.gov）、
MI（legislature.mi.gov）、MD（mgaleg.maryland.gov）、MO（moga.mo.gov）、MS（leg.ms.gov）、
MT（leg.mt.gov）、NE（nebraskalegislature.gov）、NM（nmlegislature.gov）、ND（leginfo.nd.gov）、
OR（oreleg.gov）、OK（statutes.oklegislature.gov）、PA（websites.pacli.org）、
OH（codes.ohio.gov）、WA（app.leg.wa.gov）、WI（docs.legis.wisconsin.gov）、
FL（laws.myflorida.com）、AR（arkleg.state.ar.us）、KY（apps.legislature.ky.gov）、
LA（lawserver.legis.la.gov）、HI（law.capitol.hawaii.gov）、ID（legislature.idaho.gov）、
VT（legislature.vermont.gov）。

C 档各法域的官方入口均为该州议会/法典编算机构的通行官网（表中括号主机），
**入口存在性与程序化形态一律未经本机证实**，复测后升档或降档，不得提前据表开工。

> 计账：A 10 + B 15 + C 25 = 50 州 + DC 在内共 51 法域（NY 计入 A，RI 保守归 B）。
> 其中 NY 已落地（§1），其余 50 法域为普查底账。
> **（2026-12-30 复测订正：首测底账实列 49 州 + DC = 50 法域，UT 漏记；
> 复测后现行分档见 §2.1，计账 28 + 22 + 1 = 51 闭合。）**

### 2.1 换网复测（2026-12-30，第二档；C 档 25 法域 + UT 补记 + RI 复验）

复测日 2026-12-30（UTC 跨日如实记：探测执行于 12-30T15:2x–16:4xZ 区间，
主表取 `scripts/recheck_state_tier_c.py` 2026-12-30T16:42:59Z 整轮运行输出）。
网络为**第二网络**（换网后，仍非美国本地；与首测网络不同出口）。
探测口径同首测：UA 如实标识 `OpenLawResearch/0.1`，跟随重定向；本网络到
部分州站延迟高于首测网络，**超时默认 60s**（首测 20s），入口探测对传输中断/
超时重试 1 次后仍失败才记 000。**复跑纪律**：`python3 scripts/recheck_state_tier_c.py`
可复跑出同样的三态与响应码表（耗时列为当次如实实测，随网络波动；三态/
响应码为可复现结论）。只探测不入库。

**三态判定**：① 可达且有结构化源（入口/robots 实测 2xx，承载形态深核为
服务端渲染页面或批量承载，程序化可取）；② 可达但仅网页/被拦（有 HTTP 响应
但挑战拦截/承载故障/JS 壳/postback 导航，需浏览器通道或深核）；③ 仍不可达
（DNS/TCP/TLS 层无响应，记成因）。

| 法域 | 三态 | robots | 入口 | 成因/备注（含域名订正与深核状态） |
|---|---|---|---|---|
| MA 马萨诸塞 | ① | 200 | 200 | 节级深核：GeneralLaws 逐节页 200 服务端渲染（PartI/TitleI/Ch1/§1 实核 73KB）；G.L. 总量待深核 |
| IL 伊利诺伊 | ① | 200 | 200 | 节级深核：ILCS Fulltext 实核 200 服务端渲染全文；底账入口 /Legislation/ILCS 实为 404，现入口 Chapters 页；ILCS 总量待深核 |
| NJ 新泽西 | ① | 200 | 200 | NovaLIS 网关（lis.njleg.state.nj.us）default.htm 200 服务端渲染；文档级待深核 |
| CT 康涅狄格 | ① | 200 | 200 | 法规检索 search.cga.state.ct.us/r/statute/ 200 服务端渲染；LCO statutes-index 200；文档级待深核 |
| MI 密歇根 | ① | 200 | 200 | MCL ChapterIndex 200 服务端渲染；GetObject 文档接口 400，文档级待深核 |
| MD 马里兰 | ① | 404（无 robots 文件） | 200 | StatuteText 页 200 服务端渲染；section 参数走表单，文档级待深核 |
| MO 密苏里 | ③ | 000 | 000 | **仍不可达，成因 TLS**：DNS 正常（168.166.54.17），TCP 可连但 TLS 握手 EOF（HTTP/1.1 与 tlsv1.2 均失败）；moga.mo.gov 服务端/链路问题，非本网络全断 |
| MS 密西西比 | ② | 404 | 200/403 | 订正：leg.ms.gov 已 NXDOMAIN，现官方 = legislature.ms.gov（Cloudflare）；法典路径 /Laws/ 被 CF 403 挑战，浏览器通道待验 |
| MT 蒙大拿 | ② | 200 | 200 | leg.mt.gov 首页 2MB JS 壳（VLY 框架）；MCA 文本在 archive.legmt.gov 亦为壳；静态表在 static.legmt.gov；程序化形态待深核，需浏览器通道 |
| NE 内布拉斯加 | ① | 200 | 200 | 节级深核：statutes.php?statute=1-101 实核 200 含正文；总量待深核 |
| NM 新墨西哥 | ② | 200 | 200/403 | 订正：nmlegislature.gov 已 NXDOMAIN，现官方 = nmlegis.gov；Checkpoint 防火墙 UserCheck 403 挑战页（19KB），浏览器 UA 亦 403，浏览器通道待验 |
| ND 北达科他 | ① | 200 | 200 | 订正：leginfo.nd.gov 已 NXDOMAIN，现官方 = ndlegis.gov（Cloudflare）；深核：NDCC 索引 3.95MB HTML 实核 200，**537 章逐章 PDF**（/cencode/tXXcYY.pdf 实核 200 application/pdf），批量承载已证；载体为 PDF 需文本抽取；索引列 26 个 title 前缀，t27–t50 直探存在，全量待深核 |
| OR 俄勒冈 | ① | 200 | 200 | 订正：oreg.gov 已 NXDOMAIN，现官方 = oregonlegislature.gov（OLIS 旁路 olis. 子域为 242B 壳）；ORS 落地页 bills_laws/Pages/ORS.aspx 200 服务端渲染 288KB；文档级待深核 |
| OK 俄克拉荷马 | ② | 200 | 200 | 订正：statutes.oklegislature.gov 已 NXDOMAIN，现官方 = oklegislature.gov；robots 真文件但**对 \* 全禁**；法规导航走 WebForms postback（osStatuesTitle.aspx），无静态深链（/laws/statutes/cap01 为软 404）；需浏览器通道或 postback 深核 |
| PA 宾夕法尼亚 | ② | 200 | 200 | 订正：websites.pacli.org 已 NXDOMAIN，现官方 = pacodeandbulletin.gov；robots 真文件但对 \* 全禁；首页/Home 200 服务端渲染，但 /Display/pacode 深链**服务端 500**（curl 与真实浏览器均 500）；承载故障待修复后深核 |
| OH 俄亥俄 | ① | 200 | 200 | 节级深核：ORC section-2901.01 实核 200 服务端渲染含正文；ORC 总量待深核 |
| WA 华盛顿 | ① | 403 | 200 | RCW 页 app.leg.wa.gov/rcw 200 服务端渲染 130KB，章页 ?cite=9.08 实核 200 含正文；robots 403（未获取，逐条禁令待核对）；首页 403 与 RCW 页 200 并存，形态如实记 |
| WI 威斯康星 | ① | 200 | 200 | 章级深核：/statutes/statutes/990 实核 200 服务端渲染含正文；总量待深核 |
| FL 佛罗里达 | ① | 200 | 200 | 订正：laws.myflorida.com 已 NXDOMAIN（leg.state.fl.us 老站 000），现官方 = flsenate.gov/Laws/Statutes/；**深核最完整**：robots 真文件且 /Laws/ 无禁；TOC→章→节服务端渲染，节页 0001.01 实核 200 含全文；**49 titles / 638 chapters 索引枚举实核**；节级总量估 10⁴（未核实） |
| AR 阿肯色 | ① | 200 | 200 | /Acts 与 /ArkansasLaw 200 服务端渲染（带 JS 提示横幅但内容直出）；文档级待深核 |
| KY 肯塔基 | ① | 404（无 robots 文件） | 200 | /law/statutes/ 索引 200 服务端渲染 110KB，chapter.aspx 章页 200；statute.aspx 文档页待深核 |
| LA 路易斯安那 | ① | 404（无 robots 文件） | 200 | 订正：lawserver.legis.la.gov SERVFAIL/无解析，现官方 = legis.la.gov；LawSearch 与 Laws_Toc 目录 200 服务端渲染；法规文档级待深核 |
| HI 夏威夷 | ② | 404 | 200/403 | 订正：law.capitol.hawaii.gov 已 NXDOMAIN，现官方 = capitol.hawaii.gov（Cloudflare）；入口与 HRS（/hrsall/）均 CF 403 挑战，浏览器通道待验 |
| ID 爱达荷 | ① | 200 | 200 | 章级深核：statutesrules/idstat/Title19/T19CH1 实核 200 服务端渲染含正文；总量待深核 |
| VT 佛蒙特 | ① | 200 | 200 | 节级深核：/statutes/section/01/001/00001 实核 200 服务端渲染含正文（1 V.S.A.  repealed 注记照录）；总量待深核 |
| UT 犹他（补记） | ② | 200 | 200/403 | **底账漏记补测**：首测底账实列 49 州 + DC，UT 未入档，现补记入 B。首探 TCP 超时，复测翻为可达：首页 200；robots 200 真文件（Crawl-delay 10，法规路径无禁）；但 /xcode/ 对脚本 UA **403**、浏览器 UA 200 仅 247B 壳 → UA 限制/壳，形态待深核 |
| RI 罗得岛（复验） | ② | 200 | 200 | 首测保守归 B 悬置；复测翻为可达：首页 200 服务端渲染 117KB；robots 200 真文件且法规路径无禁（仅禁委员会 PDF）；法规路径待深核（/Laws/GeneralLaws 404，首页无法规直链）→ **维持 B 档**（不再悬置） |

计账：**① 18 ＋ ② 8 ＋ ③ 1 = 27 法域实核**（25 主测 + UT 补记 + RI 复验）；
并入首测存量后现行分档：**A 档 28**（首测 10 + 复测升档 18）、**B 档 22**
（首测 15 含 RI 维持 + 复测新入 7：MS/MT/NM/OK/PA/HI/UT 补记）、**C 档 1**
（MO 仍不可达，成因 TLS）= 50 州 + DC = 51 法域闭合。

**网络波动如实记**：第二网络到部分州站高延迟/丢包，单次探测可失败（首探
UT/RI 超时、复测翻为可达；MO 两次 TLS EOF 一致，判为服务端/链路问题而非
波动）。脚本对入口探测重试 1 次后仍失败才记 000；复跑同表指三态与响应码，
耗时列如实波动。

**域名订正 9 处**（首测底账 NXDOMAIN/SERVFAIL，2026-12-30 以搜索引擎与现官网
双向实核）：MS leg.ms.gov→legislature.ms.gov；NM nmlegislature.gov→nmlegis.gov；
ND leginfo.nd.gov→ndlegis.gov；OR oreg.gov→oregonlegislature.gov；OK
statutes.oklegislature.gov→oklegislature.gov；PA websites.pacli.org→
pacodeandbulletin.gov；HI law.capitol.hawaii.gov→capitol.hawaii.gov；FL
laws.myflorida.com→flsenate.gov；LA lawserver.legis.la.gov→legis.la.gov。

**A 档增补 18 州的取源形态与量级**（先量后采，均未开采）：

| 法域 | 承载形态 | 量级估计（实核/估） |
|---|---|---|
| FL | 服务端渲染 TOC→章→节全文页 | 49 titles / 638 chapters 索引枚举实核；节级估 10⁴（未核实） |
| ND | 逐章 PDF 批量 + 3.95MB HTML 索引 | 537 章 PDF 实核；全量 title 数待深核（索引列 26，t27–t50 存在） |
| MA | 服务端渲染逐节页 | 待深核（估 10⁴ 节） |
| IL | 服务端渲染 ILCS Fulltext | 待深核 |
| OH | 服务端渲染 ORC 节页 | 待深核 |
| WI | 服务端渲染章页 | 待深核 |
| NE | 服务端渲染 statutes.php 节页 | 待深核 |
| ID | 服务端渲染 idstat 章页 | 待深核 |
| VT | 服务端渲染 section 页 | 待深核 |
| WA | 服务端渲染 RCW 章/节页（robots 403 待核对） | 待深核 |
| KY / MI / NJ / CT / MD / AR / LA / OR | 服务端渲染索引/目录/检索页，文档级待深核 | 待深核 |

robots 禁令核对状态：FL/ND 已逐条实核（无内容路径禁）；MD/KY/LA 无 robots
文件（同 DE/WY 先例）；WA robots 403 未获取；其余 14 州 robots 200 但**逐条
禁令未核对**，入库前补核。

## 3. 挂账

- ~~C 档 25 法域换网络复测~~ **已结（2026-12-30，§2.1）**：复测脚本
  `scripts/recheck_state_tier_c.py` 可复跑；遗留：MO 下次换网续测（TLS 成因），
  ① 档 18 州的文档级深核与 robots 逐条禁令核对、UT/RI 法规路径深核（入库前置，
  §2.1 表已逐州标注）。
- A 档 8 法域中 AZ/CO/DC/DE/WY/MN/VA 的逐条文本形态与批量旁路深核（入库前置）。
- AL GraphQL 端点、TX SPA 数据接口、CA 403 成因、NC 浏览器复验待深核（B→A 升档候选；RI 已移出 B）。
- B 档新入 7 州（MS/MT/NM/OK/PA/HI/UT）与 RI 维持的浏览器通道验证与形态深核（§2.1）；
  PA /Display/pacode 服务端 500 修复跟踪。
- 22 NYCRR（州规章）程序化取源：待浏览器通道或 Laws API RULES/COURT_ACTS 类覆盖核实。
- 各州版权自署逐州补核（州法无联邦 §105 公共域，入库前逐通道确认）。

## 4. 第二州法域候选排序（2026-12-30，建议排序，不实施）

排序依据 = 取源易度（三态×深核状态）× 条目量级（实核/估）× 与梁案（刑事：
攻击/杀人分级/少年司法）与工亡（工伤保险法典）两线的用处。章节指认仅限把握
高者，余者入库前深核。

| 序 | 法域 | 档 | 理由 |
|---|---|---|---|
| 1 | FL | ①（深核最完整） | 服务端渲染 49 titles/638 chapters 实核，节级估 10⁴；F.S. ch.440 工亡（全美最详之一）+ ch.782 杀人等刑事齐备——两线用处最高、易度最高 |
| 2 | MA | ① | 逐节服务端渲染实核；G.L. c.152 工亡（详）+ c.265/272 刑事；量级估 10⁴ 节 |
| 3 | IL | ① | ILCS Fulltext 实核；820 ILCS 40 工亡 + 720 ILCS 5 刑事；大体量州 |
| 4 | OH | ① | ORC 节页实核；ORC 4123 工亡 + ORC 29 刑事 |
| 5 | WI | ① | 章页实核；ch.102 工亡 + ch.940 刑事 |
| 6 | PA | ②（升档潜力最大） | 量级 10⁴；77 P.S. 工亡 + 18 Pa.C.S. 刑事；唯 /Display 500 待修 + robots 全禁，修复后即为强 A 档 |
| 7 | MI | ①（文档级待深核） | MCL 418 工亡 + 750 刑事；ChapterIndex 服务端渲染已证 |
| 8 | KY | ①（文档级待深核） | KRS 500–525 刑事 + 工亡章待深核；索引/章页已证 |
| 9 | MD/CT/NJ/NE/WA/ID/VT/AR/LA/OR | ①（文档级待深核） | 服务端渲染索引/目录/检索页已证，文档级深核后按量级与两线章节逐个定序；MD 工亡（Labor & Empl. §3-901 系）与 CT/NJ 体量值得靠前 |
| 10 | ND | ①（PDF 载体） | 537 章 PDF 批量已证但需文本抽取，抽取成本抵易度；体量中小 |
| 11 | MS/HI/NM/OK/MT/UT/RI | ② | 浏览器通道待验或形态待深核（CF 挑战/防火墙/postback/壳/UA 限制）；OK 28 titles 体量中等，UT robots 无禁但 /xcode 待深核，RI 法规路径待深核，MS/HI/NM/MT 体量中小 |
| 12 | MO | ③ | 仍不可达（TLS EOF，两次一致），待下次换网或代理；MO 的 10⁴ 级体量与两线章节值得优先续测 |

两线用处说明：梁案线看刑事法典的完整度与逐节可达（FL ch.782、MA c.265、IL
720 ILCS 5、OH 29、WI 940、PA 18 Pa.C.S.、MI 750 均为强承载）；工亡线看工伤保险
法典的细密度（FL 440、MA 152、IL 820/40、OH 4123、WI 102、PA 77 P.S.、MI 418
为已知强章）。FL 两线兼具且深核最完整，列首。