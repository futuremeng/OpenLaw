# drug-reg-lean — 中国药监法规 Lean 化·语料层

仿 Lexifina 对 US federal law 的 Lean 化路径，把中国药监法规做成
**条文级结构化语料**：统一 条/款/目 编号、逐件溯源、交叉引用索引、
四通道首轮检查。本目录是语料层（JSONL），**不入台账库**；台账侧的
规章文本已由 OpenLaw nbmgzh/govcn 通道入库，本目录的 doc_id 与
`documents.jsonl.openlaw_law_id` 互相对应。

**范围声明（照抄进口径）**：Lean 只保证参照图自洽，不保证抽取忠实。

## 构成（464 件 / 2,264,083 字 / 8,323 条 / 3,930 处交叉引用）

| 层 | 件数 | 来源 |
|---|---|---|
| 法律 | 2 | 药品管理法 2019、疫苗管理法 2019（flk 官方 docx 存量） |
| 行政法规 | 5 | 实施条例 2002/2026 双版本 + 器审 276 号令 + 麻精 442 号令 + 化妆品 727 号令 |
| 部门规章 | 28 | 药品/器械/化妆品注册、生产经营、QMP/GSP、网络销售、召回、不良反应监测等（NMPA 规章栏目 + samr 外链，OpenLaw 台账条文级文本） |
| 指导原则 | 20 | CDE 指导原则专栏（17 件挂征求意见稿 + 3 件现行），全部登记 version_chain |
| 直属单位文件 | 17 | 核查中心 3 / 评价中心 4 / 药审 4 / 器审 3 / 分中心 3（阶段二 ③ 首批，16 家挂账见 report-04） |
| 省级文件 | 392 | 31 省铺开：试点五省 20 件 + 26 省 ×4 件 + 苏粤裁量补 2 件 + 浙江炮制规范 272 品种（阶段二 ①d/②） |

## 编号口径

- **条**：按原文照录（`article_no` = 第X条），`art_index` 为中文数字换算值；
- **款**：中文法无款号，`p_index` 为段内位置序号（1 起）；
- **项/目**：保留原文标记（（一）/1.），`item_index` 为出现序号；款内行首
  项标记归入前款；
- **节**：指导原则与通知类无条结构，按 一、二、… 切分（`art_id` 后缀 S）；
  细则/办法/程序类省级文件探测到条结构则按条切分（`structure: article`）；
  炮制规范品种按【名称】【炮制】…切节（`split_brackets`）；
- 通知+附件合并文允许条号重复（办法与检查细则各一套），`art_id` 带序号后缀区分。

## 文件

- `documents.jsonl` — 每件一条记录：标题、文号、层级、机关、公布/施行/失效、
  有效性、来源 URL、采集日期与方式、全文 sha256、条文数；直属单位文件另带
  `version_chain`（现行/征求意见稿/替代关系）；
- `articles.jsonl` — 条文级：`art_id / doc_id / article_no / art_index / order /
  text / paragraphs[]`（款 → 项）；
- `xrefs.jsonl` — 交叉引用：《X》第Y条、法名+条、本法/本办法、顿号并称、
  同文裸引用五类模式，状态 8 档（resolved / intra-resolved / … / unresolved-thislaw）；
- `CORRECTIONS.md` — 公开修正台账（C-001…，改哪条、新旧值并排、独立复核署名）；
- `checks/errors-01.jsonl` — 首轮 12 条错误（强错误 2 / slips 10），分级与处置；
- `checks/report-01.md` — 首轮检查报告；
- `checks/report-02.md` — 阶段二 ① 遗留五项清账（E-002/S-005 闭合）；
- `checks/report-03.md` — 阶段二 ② 31 省铺开（挂账 6 件 + 归属遗留 88 处）；
- `checks/report-04.md` — 阶段二 ③ 直属单位首批（挂账 16 家）；
- `checks/report-05.md` — 阶段二 ④ lint 首跑（四检 + 归属修正 20 处）；
- `manifest.json` — 恒等式（sha256/字节/记录数）+ 编号口径 + 来源通道。

## 复跑

```sh
export OPENLAW_DATA=/path/to/OpenLawData
python3 scripts/build_drug_corpus.py    # 重建（需 /tmp/drug 与 /tmp/drug2 采集工件）
python3 scripts/lint_drug_corpus.py     # ④ 四检 lint（出 report-05）
python3 scripts/check_drug_corpus.py    # 校验门禁（manifest 恒等式/唯一性/归属/在位）
```

## 挂账总账（阶段二收口时点）

- ② 6 件：贵州② 安徽② 新疆③④ 福建④ 广东④（report-03 表）；
- ③ 16 家：药典委 chp（JS 壳）、中检院（无 A 记录）、执业药师中心、特药检查
  中心、受理中心、三分中心等（report-04 表）；
- 归属遗留 88 处 + 待判 40 处：裁量基准附件表「本法第X条」近邻无法名，
  随 lint 批处（report-03/05）；
- 强错误 E-001（条例 2002 按 2001 法编号）保留为双版本历史证据，错位面已
  由 ④ C 层并排覆盖。

## 已知边界（首轮，详见 checks/）

- 强错误 2 条：条例 2002 按 2001 法编号（23 处引用错位风险，2026 版已并行入库）、
  CDE 扫描版 2 件待 OCR——**阶段二均已闭合**（E-002 OCR 全文替换、E-001 保留
  双版本证据）。