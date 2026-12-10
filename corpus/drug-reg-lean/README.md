# drug-reg-lean — 中国药监法规 Lean 化·阶段一语料层

仿 Lexifina 对 US federal law 的 Lean 化路径，把中国药监法规做成
**条文级结构化语料**：统一 条/款/目 编号、逐件溯源、交叉引用索引、
四通道首轮检查。本目录是语料层（JSONL），**不入台账库**；台账侧的
规章文本已由 OpenLaw nbmgzh/govcn 通道入库，本目录的 doc_id 与
`documents.jsonl.openlaw_law_id` 互相对应。

## 构成（72 件 / 847,401 字 / 2,927 条 + 317 节 / 855 处交叉引用）

| 层 | 件数 | 来源 |
|---|---|---|
| 法律 | 2 | 药品管理法 2019、疫苗管理法 2019（flk 官方 docx 存量） |
| 行政法规 | 2 | 药品管理法实施条例 2002（2019 修订文本）+ 2026（现行） |
| 部门规章 | 28 | 药品/器械/化妆品注册、生产经营、QMP/GSP、网络销售、召回、不良反应监测等（NMPA 规章栏目 + samr 外链，OpenLaw 台账条文级文本） |
| 指导原则 | 20 | CDE 指导原则专栏（17 件挂征求意见稿 = 修订中优先 + 3 件现行） |
| 省级文件 | 20 | 苏/粤/鲁/川/浙各 4 件：许可办法与验收细则、裁量基准、检查工作程序、专项通知 |

## 编号口径

- **条**：按原文照录（`article_no` = 第X条），`art_index` 为中文数字换算值；
- **款**：中文法无款号，`p_index` 为段内位置序号（1 起）；
- **项/目**：保留原文标记（（一）/1.），`item_index` 为出现序号；款内行首
  项标记归入前款；
- **节**：指导原则与通知类无条结构，按 一、二、… 切分（`art_id` 后缀 S）；
  细则/办法/程序类省级文件探测到条结构则按条切分（`structure: article`）；
- 通知+附件合并文允许条号重复（办法与检查细则各一套），`art_id` 带序号后缀区分。

## 文件

- `documents.jsonl` — 每件一条记录：标题、文号、层级、机关、公布/施行/失效、
  有效性、来源 URL、采集日期与方式、全文 sha256、条文数；
- `articles.jsonl` — 条文级：`art_id / doc_id / article_no / art_index / order /
  text / paragraphs[]`（款 → 项）；
- `xrefs.jsonl` — 交叉引用：《X》第Y条、法名+条、本法/本办法、顿号并称、
  同文裸引用五类模式，状态 7 档（resolved / intra-resolved / … / unresolved-thislaw）；
- `checks/errors-01.jsonl` — 首轮 12 条错误（强错误 2 / slips 10），分级与处置；
- `checks/report-01.md` — 首轮检查报告（结构 / 脚本模式 / 双读 / 文本层）；
- `manifest.json` — 恒等式（sha256/字节/记录数）+ 编号口径 + 来源通道。

## 复跑

```sh
python3 scripts/build_drug_corpus.py    # 重建（需 /tmp/drug 采集工件与 OPENLAW_DATA）
python3 scripts/check_drug_corpus.py    # 校验门禁（manifest 恒等式/唯一性/归属）
```

## 已知边界（首轮，详见 checks/）

- 强错误 2 条：条例 2002 按 2001 法编号（23 处引用错位风险，2026 版已并行入库）、
  CDE 扫描版 2 件待 OCR；
- 26 处裁量基准表内条引用主法名跨行未归属；127 处外部引用待阶段二补采
  （器械条例/麻精条例/化妆品条例三件可闭合大半）。