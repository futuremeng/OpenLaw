# HK 法域法规来源调研与开通设计（sources-hk）

取证日期：2026-11-29（下列全部网络事实均当日实网验证；UA 如实标识
`OpenLawBot/0.1`，未冒充搜索引擎爬虫）。跨法域纪律：法域码 HK 为中性技术标识；
法规名称、机关名、文号、层级名一律照录来源原文；全库不出现以某一法域为中心的
相对表述（见 AGENTS.md「跨法域话术」）。

## 1. 通道总览（已核实）

**主通道 = data.gov.hk CKAN 数据集（律政司 DoJ × 香港电子法例 HKeL 联合出品），
bulk 文件在 resource.data.one.gov.hk。**

| 入口 | 实测结果 | 自动化可用性 |
|---|---|---|
| CKAN `https://data.gov.hk/en-data/api/3/action/package_search?q=legislation` | ✅ 无需鉴权，命中 DOJ/HKeL 数据集 | ✅ 可自动化（注意 CKAN 路径必须带 `/en-data` 前缀，裸 `/api/3/…` 404） |
| CKAN 数据集 `hk-doj-hkel-legislation-current`（现行法例全文，update_frequency=**Weekly**）、`hk-doj-hkel-legislation-past`（历史版本全文）、`hk-doj-hkel-list-of-legislation-current` / `-past`（条目清单） | ✅ 均发布全量 ZIP + 清单 JSON | ✅ bulk 唯一批量路径 |
| bulk 域 `https://resource.data.one.gov.hk/doj/data/<file>` | ✅ 该域**无 robots.txt**（缺省全允许）；支持 Range；Last-Modified 与清单 fileDate 一致 | ✅ 可自动化 |
| HKeL 网页 `https://www.elegislation.gov.hk/` | robots.txt：`User-agent: *` 仅 Allow `/$`、`/sitemap`，其余 `Disallow: /`（仅 Googlebot/Bingbot/Slurp/Baidospider 例外） | ❌ 按 UA 如实纪律**不得自动抓取网页**；sitemapindex.xml 允许（仅可用于 URL 发现，本期用不到） |
| RSS `data.gov.hk/filestore/feeds/data_rss_en.xml` | 仅滚动 14 天，未含 DOJ 数据集 | ❌ 不可依赖 |

**已证伪入口（勿再尝试）**：`api-core.data.gov.hk`、`catalogue.data.gov.hk`
（NXDOMAIN）；`api.data.gov.hk/v2/datasets`（403 需鉴权）；
`data.gov.hk/en/dataset/<id>` 旧式 URL（404）；搜索引擎路（地域化污染/验证码）。

## 2. bulk 包与清单（zh-Hant 全量）

清单 JSON 即索引（约 2 MB / 7 MB），顶层
`{UpdatedDateTime, lang, pointOfTime(c=现行/p=历史), legislationType:ALL, DataSet:[…], Chapter:[…]}`。

### 2.1 现行清单 `hkel_list_c_all_zh-Hant.json`（UpdatedDateTime 2026-11-24）

- **3,173 章**（Chapter 条目）：LegislationType `O`（主法例）840 +
  `S`（附属法例）2271 + `I`（文件/ instruments）62。
- **每章恰一个 Version 条目**（现行合并文本），含
  `VersionDate.statusCategory`：InEffect 2,360 / **NoLongerInEffect 789** /
  NotYetInEffect 24。已废止章标题原文自带「（已廢除）」「（已取消）」后缀；
  未生效章带未来版本日期。**现行清单本身即含已废止与未生效条目**，如实入库。
- 每章 Version 给出 `DataResourceUrl`（所在 ZIP）+ `FileLocation` + `FileName` +
  `VersionDate.value`（版本日期）+ `Web`（HKeL 网页 ELI 式链接，仅作溯源展示）。
- ZIP 四件（DataSet.url 均 `resource.data.one.gov.hk/doj/data/`，fileSize 与 HEAD 实测一致）：
  `hkel_c_leg_cap_1_cap_300` 220,313,029 B / `cap_301_cap_600` 551,861,020 B /
  `cap_601_cap_end` 126,114,087 B / `hkel_c_instruments` 51,049,323 B（Last-Modified
  2026-08-17，明显滞后于 LEG 三件的 2026-11-24）。**zh-Hant 现行压缩全量 ≈ 949 MB**。
  清单另含 fileDate+**sha256（大写 hex）**，下载后可校验。
- `I` 类 62 条为 CapNo `A1`–`A3xx`、CapNoDisplay「文件A1」式条目
  （如《中華人民共和國憲法》，标题照录原文），与主法例同构收录。

### 2.2 历史清单 `hkel_list_p_all_zh-Hant.json`（UpdatedDateTime 2026-11-16）

- **2,925 章 / 15,469 个版本**（2,114 章有多版本）：这是**版本史**数据集
  （每章的全部历史版本，`isCurrentVersion:false` 居多），不是「已失效法规」清单。
  statusCategory：InEffect 15,369（各版本在其时段内有效）/ NoLongerInEffect 54 /
  NotYetInEffect 46；其中 21 章全部版本 NoLongerInEffect（整体已废止）。
- ZIP 四件 LEG + instruments：`hkel_p_leg_cap_1_cap_200` 387,287,032 B /
  `cap_201_cap_400` 1,009,961,157 B / `cap_401_cap_600` 459,977,847 B /
  `cap_601_cap_end` 147,495,496 B / `hkel_p_instruments` 42,565,212 B，
  **压缩全量 ≈ 2,047 MB**。章分界与现行包不同（1–200/201–400/401–600/601–end）。
- en / zh-Hans 语种同构数据集存在（文件名后缀 `_en` / `_zh-Hans`），本次未取证。

## 3. ZIP 内路径与清单映射（已验证）

- LEG zip：条目名 = `FileLocation\FileName`（**反斜杠**分隔；zipfile 读到 `\`，
  入库须归一化）。样本 `cap_1_zh-Hant_c\cap_1_20260731000000_zh-Hant_c.xml`、
  `cap_1A_…` 精确匹配。
- instruments zip：条目名**剥离 `cap_` 前缀**（清单 `cap_A1_zh-Hant_c\cap_A1_….xml`
  → 包内 `A1_zh-Hant_c\A1_--------------_zh-Hant_c.xml`；注意日期段为连字符占位）。
  62/62 条按此规则映射成功。
- **zip 条目数 ≥ 清单版本数**（zip cap_1–300 实测 namelist 1,634 条，对应清单
  1,386 章；zip 内留有额外历史文件）。**采集必须以清单为准**逐条取数，不得按
  zip namelist 遍历入库。zip 为 ZIP64，用 Range+可 seek 包装即可读中央目录，
  无须整包下载即可探查。

## 4. XML 结构（HKeL HKLM schema，已抽样验证）

命名空间 `http://www.xml.gov.hk/schemas/hklm/1.0`。根元素按类型：
主法例 `<ordinance>`、附属法例 `<subLeg>`、文件 `<lawDoc>`（docType=instrument）。
`<meta>` 含 `docName`（第1章 / 第1章，附屬法例A / 第A1章）、`docType`、
`docNumber`、`docStatus`（In effect 等）、`dc:identifier`（`/hk/cap1!zh-Hant-HK`
式 ELI）、`dc:date`（版本日期）、`dc:publisher`（DoJ）、
`dc:rights`（the Government of the Hong Kong Special Administrative Region）。
`<main>` 内层级 `<part>` → `<heading>` → `<section>` → `<subsection>` /
`<paragraph>` / `<subparagraph>` → `<schedule>`，另有 `<longTitle>`；各级带
`name`/`status`/`temporalId`/`startPeriod` 属性（条文级时间戳，可供后续版本比对）。
条文号在 `<num>`、交叉引用在 `<ref>`、定义在 `<def>`。样本 cap 1 解压 237 KB。

## 5. 数据模型映射与实查口径

- 条目粒度：**一章 = 一个 law 条目**（清单 Chapter 即天然 doc 边界），
  XML section 级入 article 表；来源 URL 用 `DataResourceUrl`+条目路径，
  `Web` 字段作 HKeL 原文链接；sha256 走既有 provenance 通道。
- 状态：statusCategory 如实映射版本区间/失效标注（InEffect→现行、
  NoLongerInEffect→已废止并保留条目，与 TW 條約協定「已终止也收」先例一致；
  NotYetInEffect→尚未生效标注）。
- effect_level HK 层级已落地（schema v17）：`HK主法例`（O）/ `HK附屬法例`（S）/
  `HK文件`（I，照录清单自署「文件」表述，不臆造定性）。
- 条目编号口径（hklm1-0.1 解析器，全部照录原文印刷样式）：
  - 正文 section 取印刷 num；name 属性（s12）仅作电子稿定位符，不作标号来源；
    **name="s0" 是结构 marker**，不参与标号（第0條只认印刷 num，实查 123n 空节
    不出条目、116b 决议 leadIn 落空号条目）。
  - 附表内 section 编号逐表重新起算，裸「第N條」必与正文相撞（首轮入库 644 章
    失败即此因）；按原文引用样式作用域标号「附表X第N條」。
  - 同号相撞/空号相撞由兑底补注「X（N）」「（未编号 N）」并记入入库 Notes
    （UNIQUE(version_id, article_no) 所致，属对原样重复的如实标注）。
  - 零条目章（纯附表壳）以「全文」单条落库，不得为零条目章造空数据。

  ## 6. 入库前置拍板点（已拍板 2026-11-30）

  1. 语种：zh-Hant 先行；en/zh-Hans 后置（两文作准，本期不翻倍体积）。
  2. 范围：仅现行清单 c（3,173 章）；历史版本史 p（15,469 版本）后置。
  3. effect_level I 类定名：`HK文件`（照录清单自署表述，不预设立场）。

## 7. 实查记录

- 2026-11-29：CKAN package_search 命中；c/p 清单 JSON 全量下载并解析；
  zip 中央目录经 Range+zipfile 读取（cap_1–300 1,634 条目、instruments 83 条目）；
  cap 1 / cap 1A / A1 三个 XML 样本解包验证根元素与 meta；
  elegislation robots.txt、resource 域无 robots.txt、HEAD/Range 与 Last-Modified
  核对均当日取证。EU 通道同期 429 挂起中，与本线无关。
- 2026-11-30：zh-Hant 现行清单全量入库完成（用户拍板：zh-Hant 先行、仅现行清单、
  I 类照录「HK文件」）：3,173 章全部 ok_inferred（O 840 / S 2,271 / I 62），
  失败 0；首轮 644 章失败根因为附表内逐表重编号与正文相撞（见 §5），
  修解析器后重入库归零。后续第0條清理：正文 name="s0" 结构 marker 不再参与标号
  （此前产生 25 条伪第0條；印刷 num value="0" 的真第0條照录保留）。
- 运维雷坑（诚实记录）：article_fts 的 article_id 为 UNINDEXED，按 version_id 批量
  DELETE article 时每行触发器删除都是全 FTS 扫描（万行级即小时级）。正确姿势：
  DROP 三个触发器 → 批量删 → DROP/重建 article_fts + 全量 INSERT → 重建触发器 →
  integrity-check。绝不可带触发器裸删。
- 运维雷坑二：beginArticle 读 num/@value 后必须 drain num 子树，否则 token 流停在
  节内、父循环在错误 EndElement 退出造成附表作用域泄漏（首轮失败的另一半根因）。
