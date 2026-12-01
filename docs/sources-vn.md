# VN 法域法规来源调研与开通设计（sources-vn）

越南国家法规库 vbpl.vn（越南司法部 Portal）通道调研与实查记录。
纪律与 govcn/jp/hk/tw/us/eu 同源：默认离线、留证可复现、fail-closed 不猜。
话术口径按全局拍板（2026-11-28）：不预设法域立场，机关名/文号/层级名取来源
原文照录；VN宪法…VN公函等带前缀值是**技术标识**（避撞既有 effect_level 取值），
UI 按来源原文（越文 docType.name）展示。

## 1. 现状（库内实查 2026-12-01 收口时点，后台采集仍在进行）

- 库内 vn 法 **586**（VN通报 312 / VN合并文本 132 / VN政令 113 / VN决议 16 /
  VN决定 12 / VN法令 1），条文 **10,125**，全部 `pending`（机器导入一律待复核）。
- 解析器 `openlaw-parse/vn-0.2`：早期 vn-0.1 有正文丢失 bug（见 §7.3），
  378 法机器 pending 行已删除重灌，重灌台账与验证见 §7.3。
- 详情页留证 **714 件**（`data/incoming/vn/van-ban/<id>.html.gz`，仍在涨）；
  sitemap 切片 **36 片**已落盘（`incoming/vn/sitemap/<n>.xml` + index）。
- 清单全量实数 **174,958**（Trung ương 中央 58,045 + Địa phương 地方 116,913；
  片 0.xml 为静态页分组，跳过）。按 ≥2s 限速跑满约 100h+；是否收满地方 116,913
  还是先收中央待拍板（§8）。
- 入库台账恒等式（`RunVNIngest`）：pages == imported + dry_run + Σskip_ + failed。
  收口重灌实跑：660 = 407 imported + 179 skip_dup_db + 48 skip_unknown_type +
  26 failed ✓。

## 2. 来源与 robots（实查 2026-11-30）

- 来源站：`https://vbpl.vn`（Cổng thông tin điện tử văn bản quy phạm pháp luật
  — 越南司法部国家法规数据库）。主机锁死仅此一站。
- robots.txt：`Allow: /`；`Disallow: /api/`、`Disallow: /Pages/`；声明
  `Sitemap: https://vbpl.vn/sitemap.xml`。详情页在 `/van-ban/` 路径下，无 Disallow。
- sitemap index 以 XML 注释分三组：「Trang tĩnh」（静态页，片 0，跳过）、
  「Trung ương」（中央）、「Địa phương」（地方）。片号归属按注释文本判定，
  不硬编码号段。
- 详情页 URL 形态三式（清单内实查）：
  1. `/van-ban/chi-tiet/<slug>-<数字id>`（现行主流，slug 尾数字即 PageID）；
  2. `/van-ban/chi-tiet/<纯数字id>`（实查 200，现行形态）；
  3. `/van-ban/chi-tiet/<PageID-uuid>`（行政文书类）。
  legacy 形态（`vnLegacySuffixRe`/`vnLegacyBareRe` 两式）实查 18/18 全部 404
  死链，清单内遇到即转人工，不猜 URL。
- 边缘 WAF 对 curl 默认 UA 回 403；通道 UA
  `openlaw/<versionTag> (local legal research; read-only)` 实测可通。

## 3. 通道纪律（ingest/vn.go）

- 默认离线：采集只在用户显式跑 `openlaw-vn -harvest` 时联网；`-ingest` 全程
  离线，只解析已留证文件，绝不发请求。
- robots 前置 fail-closed：启动即取 robots.txt，取不到（含 404/网络错误）或
  对 `/van-ban/` 有 Disallow 即拒绝任务——比「无 robots = 无限制」惯例更严。
- ≥2s 礼貌限速地板（`vnMinIntervalFloor`）不可绕过，参数低于下限一律抬到下限；
  限速休眠点贯穿 ctx 取消。逐请求写 import_log 留痕。
- 留证布局（相对 dataDir）：`incoming/vn/sitemap.xml`、`incoming/vn/sitemap/<n>.xml`、
  `incoming/vn/van-ban/<id>.html.gz`（页面原始字节只经 gzip，绝不再加工）、
  `incoming/vn/index.tsv`（id \t 片号 \t url）。已存在正证即复用（不请求、不重留痕），
  可中断续跑；中断/部分失败 → partial 报告，已获取部分如实保留。
- 响应体上限从严（详情页实查约 300KB），超限失败不截断入库。

## 4. CLI（cmd/openlaw-vn，薄壳，同一库层 runner）

```sh
openlaw-vn -data data -harvest all --json      # 联网采集（须显式触发；central|local|all|片号）
openlaw-vn -data data -ingest --json           # 离线解析入库已留证文件
openlaw-vn -data data -ingest -dry-run         # 只解析计数不入库
```

`-max` 限条数、`-interval` 调间隔（不得低于 2s 地板）。联网需环境代理时由环境
变量提供（本仓库不内置代理配置）。

## 5. 数据模型与层级映射（已落 schema v19）

- `law_id = doc_id = vn_vbpl_<PageID>`；lang `vie`；不进地域列
  （与 JP/HK/TW/US/EU 同口径，DeriveJurisdiction → VN）。
- 层级唯一裁决源 = 来源页 initialDoc.docType.code，按来源自行归类（用户拍板
  2026-11-30），code 不在下表 fail-closed 转人工，绝不猜：

| code | 越文名（原文照录） | effect_level（技术标识） |
|------|--------------------|--------------------------|
| HP | Hiến pháp | VN宪法 |
| BL | Bộ luật | VN法典 |
| L | Luật | VN法律 |
| PL | Pháp lệnh | VN法令 |
| NQ | Nghị quyết | VN决议 |
| NĐ | Nghị định | VN政令 |
| QĐ | Quyết định | VN决定 |
| CT | Chỉ thị | VN指示 |
| TT | Thông tư | VN通报 |
| TTLT | Thông tư liên tịch | VN联合通报 |
| VBHN | Văn bản hợp nhất | VN合并文本 |
| CV | Công văn | VN公函 |

- 日期纪律：生效日优先 EffFrom（来源明载，非推断）→ 缺则 IssueDate 推断并标注
  → 皆无不入库；只认 `YYYY-MM-DD` 前缀，解析不出留空不造数。
- 无 prov-article 结构的页（纯行政文书）走全文即一节模式并如实记 whole_text 计数；
  正文来源逐篇记 `BodySource`（inline / ref:<chunk> / rowref:<chunk> / absent），
  absent 即正文缺失如实入台账，不产空壳。

## 6. 界面与更新包（**未开通**）

本通道骨架期不进桌面界面与更新包；界面开通时按 docs/design-ui-language.md
渐进披露，层级显示取越文原文。

## 7. 实查记录

### 7.1 通道首查与骨架试采（2026-11-30，用户显式触发并拍板「都收」）

robots/sitemap/详情页 RSC 结构实查通过；试采 68 法（VN政令 31、VN通报 37）入库。
用户拍板：中央+地方都收；层级按来源 docType.code 自行归类。

### 7.2 RSC 双源实查

页面正文与元数据在 `self.__next_f.push([1,"…"])` 解码串内。主源
`initialDoc` JSON 对象（花括号配平截取），兜底源 schema.org Legislation
ld+json；两源皆缺 = 结构不符，报错不产空壳。元数据 initialDoc 优先，
ld+json 只补空缺。

### 7.3 正文丢失 bug 与重灌（2026-12-01 收口，vn-0.1 → vn-0.2）

- 症状：vn-0.1 入库 378 法全部「全文即一节」、正文 52–779 字符片段——正文
  实际全部 absent 走了全文兜底，属解析器 bug 非数据问题。
- 根因一：实页 `documentContent` 为**对象包装**
  `{"id":"7251","title":null,"content":"$2b"}`，vn-0.1 只认字符串形态，
  vnString 遇 map 得空 → BodySource=absent。`$2b` 是 flight 行引用
  （`$<hex>`），**不是** `$L<n>` chunk 引用。
- 根因二：正文 chunk 唯一定位扫描用精确子串 `class="prov-article"`，
  漏掉多 class 形态 `class="MsoNormal prov-article"`（179776 实查）——
  改用条文结构正则（与 Articles() 口径一致）。
- 修复（vn-0.2）：对象解包取 content；行引用按「恰 1 个含 prov-article 结构
  的 chunk」唯一扫描解引用，记 `rowref:<chunk>`；歧义/落空仍 absent 不猜。
- 真实页实测：7251 → rowref:13、14 条；132189 → rowref:13、7 条；
  179776 → rowref:13、9 条；随机 20 页抽样 articles>0 20/20。
- 重灌：删除 vn-0.1 机器 pending 行 378 部（article/document/law_version/law
  四表，import_log 保留），重跑 `-ingest`；md/provenance 派生文件由重灌覆盖。
  重后台账见 §1；正文长度分布恢复正常（平均 1,484 字符/条，最长 545,524），
  全文即一节 378 → 15（余下 15 条正文 85–240 字符，均为无条文结构的
  纯行政文书，如实）。

### 7.4 收口时对账实数（2026-12-01）

- dry-run 台账 677 页：skip_dup_db 586、skip_unknown_type 50、failed 26、
  dry_run 15（未入库样张）✓。
- skip_unknown_type 分布：VBHC 14（Văn bản hành chính liên quan）、
  TTLT_TW 17（Thông tư liên tịch 的又一 code 变体）、Lu 19（docType.name
  「Luật」的 code 变体，与 L 同名不同码，parentCode VBQPPL）——均 fail-closed
  转人工，归类待拍板（§8）。
- failed 26：`initialDoc:null` 空壳页，PageID 无从构造，fail-closed 转人工。

## 8. 明确不做 / 待拍板

- **不做**：相关性重排、语义检索（全局纪律）；层级由 UI 文案改写（层级名仅
  技术标识，显示取越文原文）；正文清洗（照录原文 HTML）。
- **待拍板**：
  1. 地方清单 116,913 条是否跑满（≈100h+ 限速），还是先收中央 58,045；
  2. VBHC / TTLT_TW / Lu 三个来源 code 变体的归类（Lu 疑即 VN法律同名变体，
     不猜，等拍板扩映射表）；
  3. 26 页 `initialDoc:null` 空壳的补录路径（来源站是否仍有等价页面）；
  4. license/出典记载：vbpl.vn 站内数据开放声明**未核实**，收录条目的出典
     标注口径待定；
  5. 同日废止/失效状态（effstatus）在库内的呈现方式。
