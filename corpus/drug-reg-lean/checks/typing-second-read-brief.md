# 独立二读任务：法规库规则类型化抽样复核（阶段四 item 95 起草、item 101 扩量批二读）

你是**独立复核人**，不是起草者。起草方（规则模式 + LLM 起草会话）已完成 A 层
89 件（40 法律 + 21 行政法规 + 28 部门规章）法规逐条类型化的机器起草；你只对
固定抽样做异上下文二读，判字段对错。本批宇宙 6,540 条，抽样仍 140 条、89 件
全覆盖（item 95 首批 35 件的二读已由你做过，口径不变，不重读旧批）。

## 输入（只读这一个文件）

`corpus/drug-reg-lean/checks/typing-sample.jsonl` — 140 行，每行一条 JSON：
- `article_text`：该条原文全文（你的裁决依据**只有它**）
- `machine_type`：机器起草的类型（义务 / 许可 / 定义 / 罚则 / 非规则）
- `machine_excerpt`：机器起草的原文片段
- `draft_basis`：起草依据（模式命中或 LLM 判读理由）
- `rule_id / art_id / doc / article_no / draft_source`：标识

**不要**去读 rules.jsonl、typing-coverage.json、typing-llm-drafts.jsonl 或
git 历史——那些是起草侧的产物，看了就不是异上下文了。

## 每行的三个判字段

1. **类型裁决** `verdict`：按你对 `article_text` 的独立理解，
   `machine_type` 对不对。取值 `agree` / `disagree`；`disagree` 时必须填
   `reviewer_type`（你的类型，同一集合：义务 / 许可 / 定义 / 罚则 / 非规则）。
   类型口径：
   - 义务＝课予主体作为/不作为义务（应当、必须、不得、禁止、职责课予）；
   - 许可＝授予资格/权利/豁免（经批准可以、准予、有权、可以…销售、免予）；
   - 定义＝界定术语/情形内涵（所称…是指、下列用语的含义、…为…产品）；
   - 罚则＝法律后果（罚款、没收、吊销、责令改正+罚、处分、刑事引致、减免）；
   - 非规则＝立法目的/依据/适用范围/职权配置/政策宣示/制度宣示/授权另行
     制定/施行废止/技术条款等不课罚不授权的条文。
   混合条文按**首段主导功能**裁决。拿不准就 `agree` 并在 comment 写疑点，
   不要硬翻。
2. **片段忠实** `excerpt_faithful`：`machine_excerpt` 是否为 `article_text`
   的**逐字子串**且落在该条的决定性内容上。截取范围偏差但逐字且覆盖决定点
   算 true；拼接、改写、或决定点根本没被截到算 false。
3. **依据充分** `basis_sufficient`：`draft_basis` 说的信号在原文里是否真实
   存在且指向其宣称的类型。true / false。

## 输出

写 `corpus/drug-reg-lean/checks/typing-second-read.jsonl`，140 行、行序与
输入一致，每行 JSON：
```json
{"rule_id": "...", "verdict": "agree|disagree", "reviewer_type": null|"<类型>",
 "excerpt_faithful": true|false, "basis_sufficient": true|false,
 "comment": "<一句话，disagree/false 时必填>"}
```
**只写这一个文件，不要提交 git、不要改其他任何文件。**

## 汇报（worker_done 里报）

- 三字段错率：行级任一字段错率 = disagree 行 + excerpt_faithful false 行 +
  basis_sufficient false 行去重后的并集行数 / 140（百分比，一位小数）；
- 各字段分项错率；disagree 行的 rule_id 与你判的类型清单；
- 你的会话总耗时（分钟）。