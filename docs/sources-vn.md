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

实收 code 变体（§7.5 实查，按来源自署名归既有级或设新级）：

| code | 越文名（原文照录） | docGroup/parentCode | 归级 |
|------|--------------------|---------------------|------|
| Lu | Luật | VBQPPL | VN法律（既有级，v20 扩映射） |
| TTLT_TW | Thông tư liên tịch | VBQPPL | VN联合通报（既有级，v20 扩映射） |
| VBHC | Văn bản hành chính liên quan | VBHC（来源自置非规范树） | VN行政文书（v20 新枚举，TW行政規則先例同口径） |

平铺历史归类 17 类（§7.9 实查，2026-12-06 拍板「可以扩表」；这批 code 的
parentCode 几乎全 null——来源平铺库非规范树，「同源同级」不能直接套，改按
自署名逐项对应：同称归既有级、异称设新级 v23 扩枚举十四级）：

| code | 越文名（原文照录） | 件数 | 归级 |
|------|--------------------|------|------|
| LVBM-CV | Công văn | 732 | VN公函（既有级，与 CV 同称） |
| LVB-VBLQ | Văn bản liên quan | 43 | VN行政文书（既有级，行政文书自署同族简式） |
| LVB-SLe | Sắc lệnh | 981 | VN敕令（v23 新级） |
| L-CTN | Lệnh | 370 | VN令（v23 新级） |
| LVB-CTr | Chương trình | 41 | VN规划（v23 新级） |
| NQLT | Nghị quyết liên tịch | 34 | VN联合决议（v23 新级，TTLT 联合通报同构） |
| LVBM-HD | Hiệp định | 24 | VN协定（v23 新级） |
| VBHTH | Văn bản hệ thống hóa | 23 | VN汇编文本（v23 新级，与 VBHN 合并文本同族异称） |
| LVBM-CU | Công ước | 16 | VN公约（v23 新级） |
| LVB-VBK | Văn bản khác | 16 | VN其它文书（v23 新级） |
| LVBM-TB | Thông báo | 11 | VN通知（v23 新级；自署异于 TT Thông tư，不设并级） |
| LVBM-TTLB | Thông tư liên bộ | 7 | VN部际通报（v23 新级） |
| LVBM-SL | Sắc luật | 4 | VN敕律（v23 新级） |
| LVBM-NDT | Nghị định thư | 4 | VN议定书（v23 新级） |
| LVBM-BGN | Bản ghi nhớ | 2 | VN备忘录（v23 新级） |
| LVBM-TT | Thỏa thuận | 1 | VN协议（v23 新级） |
| CHUA_XAC_DINH | Chưa xác định | 5 | 不入表——自署「未定」，不猜，持续 fail-closed 转人工 |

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
- skip_unknown_type 分布：VBHC 14、TTLT_TW 17、Lu 19——后经 §7.5 实查拍板，
  已全部归级入库，unknown 清零。
- failed 26：`initialDoc:null` 空壳页，PageID 无从构造，fail-closed 转人工
  （后续处置见 §7.6）。

### 7.5 code 变体实查与归级拍板（2026-12-01，用户「依次执行」按既定都收+自署口径落地）

- 留证逐件解 initialDoc.docType 对象实查：Lu name「Luật」docGroup VBQPPL；
  TTLT_TW name「Thông tư liên tịch」docGroup VBQPPL——两者自署名即既有级同名，
  扩 VNEffectLevels 映射归既有级，无需新枚举；
- VBHC name「Văn bản hành chính liên quan」，docGroup/parentCode 均为 VBHC，
  由来源自置于非规范文件树（非 VBQPPL）；按来源自行归类设 VN行政文书
  （schema v20 加法扩枚举，十二步重建同 v15–v19；TW行政規則 v15 先例同口径：
  非规范层级入枚举、不进地域列）。实收首批：Lu 27、VBHC 18（含重跑新采）、
  TTLT_TW 并入 VN联合通报。
- 重跑台账：981 页 = 368 imported + 586 skip_dup_db + 27 failed ✓，
  unknown_types 清零；库内 vn 升至 954 法。

### 7.6 空壳页补采、响应上限修正与 license 实查（2026-12-01）

- 空壳页复测：抽验 110644 实网回 200/130KB 且 initialDoc 已完整——
  `initialDoc:null` 是来源瞬时态非永久缺失。处置：把 27 件旧留证改名为
  `<id>.html.nullshell.bad.gz` 挪出通配（审计痕迹保留，不入库）；复用规则
  「已存在正证即复用」会自动重采缺件。
- 响应上限修正：采集侧另有 5 件（import_log 留痕 8 行含重试）因详情页
  >8MiB 被拒——大附件通报/VBHN 合并文本真实存在，`vnPageMaxBytes` 8MiB→32MiB，
  护栏语义保留（超限仍失败不截断）；随重跑自动重试。
- license/出典实查：首页与常见路径（/dieu-khoan-su-dung /huong-dan /faq 均 404）
  未找到专门数据开放/使用条款页（/gioi-thieu 存在但内容为配置壳）；站方首页 ld+json 自署：
  「Cơ sở dữ liệu quốc gia về pháp luật được xây dựng và vận hành bởi Bộ Tư pháp」
  （司法部建设运行的国家法律数据库，提供越南法律法规完整准确信息）——
  **无显式开放许可证声明**，属官方库而未声明重授权利，如实登载待拍板（§8）。

### 7.7 code 变体 CThi 归级实装与新一批小块变体留人工（2026-12-02）

- CThi 实查：来源详情页 initialDoc.docType 自署 `name「Chỉ thị」/
  code「CThi」/parentCode「VBQPPL」`——自署名与既有 code CT（VN指示）同源，
  来源置于规范文件树；照 §7.5 Lu/TTLT_TW 先例（自署名与既有级同源→归既有级）
  归 VN指示。用户拍板「schema 加法扩枚举照 v20 先例」——实装发现枚举值
  VN指示已存在（v19 既有，v20 是 VBHC 无同级才设新级的先例），故按归既有级
  处理：仅 VNEffectLevels 加 code 映射一行，**无需 schema 十二步重建**，
  映射表规模门禁测试同步；非绕过拍板而是先例的另一支。
- 实装后台账（同库重放）：pages 4,360 = imported 153 + skip_dup_db 4,113 +
  failed 88 + skip_unknown_type 6，恒等式相符；CThi 48 件全部入库，库内
  VN指示 51 件（含原 CT 3 件），库内 VN 终态 **4,266**。
- skip_unknown_type 余 6 件为三个新小块变体 L-CTN×1、LVBM-TTLB×2、NQLT×3，
  未成规模且无先例可依，按「判不了的先留着」照登留人工；failed 88 = 85 件
  PageID 为空（空壳瞬时态）+ 3 件条文写入约束失败已回滚，均 fail-closed 留人工。

### 7.8 响应上限 32MiB→128MiB 与 6 件巨型件补采（2026-12-06，用户拍板「提高响应上限」）

- 实采 163,073 件中 6 件超 32MiB 被拒（158714/155207/185731/186826/185618/
  156173；大附件通报/VBHN 合并文本，§7.6 8MiB→32MiB 先例同类——LimitReader
  在上限处截断，报告只能如实记「33554432+」，真实尺寸未知）。用户 2026-12-06
  拍板提高上限：`vnPageMaxBytes` 32MiB→128MiB，护栏语义保留（超限仍失败不截断）。
- 重跑补采：VN 通道走纯 HTTP 代理出口（HTTPS_PROXY，不经 neo 浏览器），与
  ggtg 采集不争会话；sitemap index/切片留证复用 + 已采件按 slug 跳过，网络
  成本仅 6 件详情。6 件全部采落（gz 1.0–3.0MB），清单 163,079 = 163,073 + 6
  收口；新 6 件经 -ingest 入库（干跑→实入库，2026-12-06 同日）：干跑
  163,079 = 308+318+160,131+8+2,314，实入库 163,079 = ok 2（158714 →
  VN政令/中央、186826 → VN决议/地方河内，均 pending，条文 10）+ failed 624
  + skip_dup 160,131 + empty 8 + unknown 2,314；4 件新空壳（155207/185731/
  185618/156173，PageID 空，§7.7 85 件同类）留人工；failed 624 = 318 干跑
  检查 + 306 写入路径重试（UNIQUE 冲突/日期倒挂，同前轮因）；台账 224,112。
- 归属口径实查坐实：中央/地方归属写入 provenance notes（归属 + 切片号），
  切片 14–36 经注释 carry-forward 继承「Địa phương」段（抽切片 2/19/25 三处
  皆对）；is_local 列 VN 全库为 0——VN 归属走 provenance 非 DB 列（既有
  口径，非本轮新发现缺陷）。

### 7.9 平铺历史归类 2,314 件扩表实装（2026-12-06/07，用户拍板「可以扩表」）

- 实查：入库 2,314 件 skip_unknown_type 逐类聚为 17 类 code（§5 表）。留证逐类
  抽检 parentCode：除 VBHTH 自指树外几乎全 null——历史平铺归类（多 1950–1990
  年代文书：敕令 68/SL、協定 171 等），不在来源任何规范/非规范树内，CThi 的
  「同源同级」先例不能直接套。处置按自署名逐项对应：同称归既有级 2 类
  （LVBM-CV/LVB-VBLQ），异称设新级 14 类，自署「未定」的 5 件不入表留人工。
- 实装：schema v23 十二步重建 law（effect_level 加法式扩 VN 十四级，迁移前
  自动备份 openlaw-v22-20261207T075448Z.db）；VNEffectLevels 加 16 行；
  DeriveJurisdiction/nationalEffectLevels 同步；门禁：TestVNEffectLevelsTable、
  TestMigrateV22ToV23（降级构造 + 十四级可写 + 存量保真 + 幂等）。
- 实跑恒等式：163,079 = 入库 2,302 + 跳过 160,133 + 解析失败 318（315 无
  PageID + 3 结构不符，与历史同数）+ 写入失败 313（306 历史同因回滚件原样
  仍在 + 7 新增：3 公函 UNIQUE 条文、4 日期倒挂）+ 未知 5（CHUA_XAC_DINH）。
  台账 251,146 = 248,844 + 2,302 ✓；新十四级全数落位（敕令 978/令 370/规划 41/
  联合决议 34/协定 23/汇编文本 23/公约 16/其它文书 16/通知 11/部际通报 7/
  敕律 4/议定书 4/备忘录 2/协议 1；与预期差额 7 件即上列新增失败，逐级吻合），
  全部 pending。
- 写入失败 313 件两形态（UNIQUE 条文碰撞 / 失效日早于生效日）与历史同源，
  逐条在入库报告可转人工；本轮不另动写入链路。

## 8. 明确不做 / 待拍板

- **不做**：相关性重排、语义检索（全局纪律）；层级由 UI 文案改写（层级名仅
  技术标识，显示取越文原文）；正文清洗（照录原文 HTML）；空壳页不猜补录。
- **已拍板**：
  1. 全量跑满（中央 58,045 + 地方 116,913，≈100h+ 限速后台续跑；
     2026-12-02 用户「继续」，`-harvest=all` 已后台续采）；
  2. code 变体归类见 §5/§7.5（Lu→VN法律、TTLT_TW→VN联合通报、VBHC→VN行政文书
     v20）；
  3. 空壳页补采路径见 §7.6；
  4. 出典标注口径（2026-12-02 用户拍板「无显式声明都可以入」）：站点无显式开放
     许可证声明（§7.6 实查）不阻断入库；出典按「机关原文 + URL + 文号原文」
     固定出典式如实登载（入库侧 Notes/SourceURL/Issuer 已具备，§7.6 结论保留、
     不再作为准入条件）。
  5. 同日废止/失效状态呈现（与 TW sources-tw.md §7.6 同口径）：废止时间落到
     条上，零区间如实入库（schema v21，sdk 效力状态 UNKNOWN 待人工）；
     VN 侧 eff_to == 生效日的条目经同一放宽自动受益，无需 VN 专属改动。
