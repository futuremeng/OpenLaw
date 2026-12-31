# 美国州法域取源普查（sources-states）

> 实核日期：2026-12-28。本文只记录**已核实**事实；探得而未深核的一律如实标注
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
  当轮 LEH/NNY 两部判空壳 fail-closed 拒入（实入 30 部，2 部挂账）。
  **2026-12-30 实核反转：两部并非空壳**——整部正文在树根 CHAPTER 节点
  text 字段里（LEH 单 Section 单章法 54,741 字节 / NNY 4,784 字节），子节点
  为零；当轮拒入系 ParseUNYTreeResponse 只走 SECTION 节点（官方结构化源
  可得，是另一种承载形态）。解析器加根节点承载回退（条文=根节点正文
  一条，定位号取 docLevelId 照录，修订日取根 activeDate 照录，
  parser 版本 +root 后缀区分），两部采齐入库机器确认，挂账销项，
  实入 32 部。
- **RULES 2 部（CMA 议会规则 / CMS 参院规则）＝「州规章」通道**：schema v24
  预留层级直接用不扩 schema，effect_level 州规章，doc_form 记 US-RUL，
  实入 2 部 155 条（Assembly 70 + Senate 85，逐 SECTION 节点无 text 节点跳过如实）。
- **MISC 1 部（CNS 纽约州宪法）**：现行入库，州法律，doc_form 记 US-CON，
  201 条（逐条 activeDate 照录）。
- 关系不硬拉：slip→codified 对应节段在来源无显式映射证据，relation 零写入
  （如实留空不猜）。确认走例外条款（机器自动 confirmed 33 件，零例外）。
- 恒等式（2026-12-29 首批）：35 = 实入 33（UNCONS 30 + RULES 2 + MISC 1）+
  无正文挂账 2；条文 1,234 = 878（UNCONS 30）+ 155（RULES 2）+ 201（CNS）。
  **2026-12-30 销项后闭合：35 = 实入 35（UNCONS 32 + RULES 2 + MISC 1）+ 挂账 0；
  条文 1,236 = 880（UNCONS 32，含 LEH/NNY 单章法各 1 条）+ 155 + 201**——
  逐类闭合，无尾数。

- **22 NYCRR 试点批（B.3 落地，程序化旁路证实）**：nycourts.gov 规则页
  curl 403（B 档 Cloudflare 实证）但自署链接 Cornell LII 的 22 NYCRR HTML
  承载，LII 可程序化直取（curl 200、robots 开放）→ 采证改走 HTTP（浏览器
  通道降为旁路验证）。试点批 500–540 与 600–1500 两栏逐节采证：目录枚举
  在册 **925 节**，实采 839 节 24.8 MB 入 incoming/us/NY/rules22/（只追加），
  采后验拒入 86 节空壳（内容区 9 字节，无正文例外，留证在案）。入库
  **84 part 839 节**（州规章/US-RUL，逐节最晚修订日照录 notes），机器确认
  84 件零例外。全量 81/100/200 栏待采挂账（runner 就绪，复跑即续）。
- **22 NYCRR 全量（2026-12-30 挂账清零）**：枚举起点订正为 title-22 整树
  （四个副标题——试点批只从 subtitle-B 起枚举，1-81/100-161/200-221 三栏
  因此零命中；**起点错而非 LII 缺页**：title-22 全树实枚举 377 目录页 0 失败，
  试点两栏在册数 925 逐节吻合 105+820）。全树在册 **211 part 1,926 节**，
  采齐 **1,768 节 52.2 MB**（新采 929 + 复用缓存 839，恒等式 1,926 = 1,768 采成
  + 158 采后验拒入空壳逐节在案），逐栏分档记账（恒等式 Σ栏 == 全量）：

  | 栏 | part | 在册节 | 采成节 | 空壳 |
  |---|---|---|---|---|
  | 首席法官规则 #1–81 | 35 | 136 | 121 | 15 |
  | 首席管理员规则 #100–161 | 50 | 298 | 272 | 26 |
  | 审判法院规则 #200–221 | 15 | 411 | 398 | 13 |
  | 上诉法院规则 #500–540 | 10 | 105 | 105 | 0 |
  | 上诉司规则 #600–1500 | 81 | 820 | 734 | 86 |
  | 栏外（out_of_range 单独归档） | 20 | 156 | 138 | 18 |

  入库 **200 part 1,768 节**（试点两栏 84 part 839 节采缓存即续，新栏与
  栏外 116 part 929 节——与下载数 929 逐节吻合；211 部中 11 部全空壳无
  可入节，如实）。试点批 20261229 文档经 AutoExpirePrior 闭合为一日历史
  区间（新旧两版共存如实）；机器确认 200 件零例外，复跑 skip_dup_db 200
  零写入。逐栏新旧对照：court_appeals 10 part 105 节、appellate_division
  74 part 734 节（试点批原样新版），chief_judge 33/121、chief_admin 48/272、
  trial_courts 15/398、out_of_range 20/138（新增）。采证侧另加瞬时重试
  （LII 偶发连接被掐实核：重试即 200；404 不重试）。挂账销项。

## 2. 其余 49 州 + DC 三档普查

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

## 3. 挂账

- C 档 25 法域换网络复测（robots + 入口 + 程序化形态），复测后更新本表；RI 悬置复验。
- A 档 8 法域中 AZ/CO/DC/DE/WY/MN/VA 的逐条文本形态与批量旁路深核（入库前置）。
- AL GraphQL 端点、TX SPA 数据接口、CA 403 成因、NC/RI 浏览器复验四项待深核（B→A 升档候选）。
- ~~22 NYCRR（州规章）程序化取源：待浏览器通道或 Laws API RULES/COURT_ACTS
  类覆盖核实。~~ **2026-12-30 销项**：LII 承载 title-22 全树程序化直取，
  211 part 1,926 节全量采证入库 200 part 1,768 节（见 §1.2 全量表）；
  浏览器通道保持旁路验证定位。
- 各州版权自署逐州补核（州法无联邦 §105 公共域，入库前逐通道确认）。