# 办事流程结构层报告（procedural-report，item 146，阶段六）

分支 phase-procedural-structure，2026-12-15。复核：worker cc012b88
（dispatch ctx_645d9ea9afdb）。对象：sj-* 码系「办事指南/流程文件」70 件
227 条。三块工作：门户残留清洗（CORRECTIONS C-016）、事项级结构化
（matters.jsonl，C-017）、时限算术检查（本报告 §3）。门禁：
`scripts/check_procedural.py`（独立脚本，不动既有门禁段）。

## 1. 门户残留清洗（第 1 块，已随 C-016 落盘）

- 清洗规则闭集成文 `scripts/procedural_common.py`：头部锚裁除＋残留行注册表
  ＋逐件家具区块＋逐件行集＋单行拼接件行内页脚截断＋空行收束；闭集外一律
  保留（宁留勿删）。
- 结果：49 件 50 条清洗（逐字忠实：清洗后文本＝原文删除若干整行或行内截断
  后的剩余，零改写零重排）；4 件纯残留例外如实保留原文不清洗
  （sj-bj-12 / sj-hn-11 / sj-sx-13 / sj-sx-14，整件抓取文本即页面残留，
  清空将失去唯一取证文本）。
- 恒等复查：66 件非例外件 clean_text 幂等＋残留行复查 0（sj-sc-22 行内截断
  件为闭集内容错、行内页脚已截，如实登记）；4 件例外件原文未动。
- 随动：documents full_text/chars/sha 逐件重算；35 条 rules excerpt 取清洗后
  文本逐字片段；1 条复算改判（R-sj-ha-18#S001 义务→许可：原判定信号载体为
  页脚「未经许可禁止转载」残留）；typing-coverage-b 与 manifest 恒等重钉。
  既有门禁段（check_drug_corpus / check_rules_typing）零回归。

## 2. 事项级结构化（第 2 块，matters.jsonl，70 条 1:1）

事项记录与 70 件文档 1:1（每件一条，`#MT01` 后缀）。逐件核读抽取，抽不出的
字段如实 null 并给补救指引（诚实展示纪律）。

- 结构三档：**structured 13 / partial 45 / unknown 12**。
  - structured 13 件＝信息公开指南 10 件（sj-bj-13 / sj-cq-12 / sj-fj-11 /
    sj-gd-14 / sj-ha-16 / sj-hl-12 / sj-hn-12 / sj-sd-15 / sj-sn-15 /
    sj-sx-12）＋申报指南（sj-fj-12）＋申报公告（sj-gz-17）＋工作指南
    （sj-sh-15）：材料清单、步骤序列、时限 4 档、依据引法四类结构齐抽。
  - partial 45 件＝公告/通告/公示/方案/细则/通知类 37 件＋单行列表入口
    残片 8 件（sj-xj 系 6 件、sj-sc-14、sj-xz-15）：事项名称可抽，
    材料/时限/步骤按原文有无如实记（公示期 30 天 2 件入 publicity 档、
    缴费 5 工作日、报名截止、通关单 1 工作日等数字时限照录）。
  - unknown 12 件＝容器页/栏目列表页 8 件＋纯残留例外 4 件：无单一事项，
    补救指引＝回访 source_url 采集事项正文后重抽。
- 字段面：materials 13 件、steps 14 件、conditions 1 件（sj-fj-12 受理条件）、
  依据引法 33 件 115 处。
- 依据法条引用解析（事项级内嵌 matters.jsonl，**不动 xrefs.jsonl 恒等式**——
  条文级 6,889 处 sj 引法已覆盖同批引文，事项级另立记录属冗余）：
  简称还原→条文级 xrefs 组合解析照抄→法名标题对照→语料外名称。
  状态分布：resolved-alias 39 / resolved 29 / external-named 36 / external 11。
- 时限档元素结构 {scope, days|null, date|null, unit, raw, note}：非数字时限
  （当场答复、受理起始日 2009-01-01 / 2018-11-01、窗口截止日 2026-11-16 /
  2026-01-22）如实记 raw/date，days 置 null，不硬凑数字。

## 3. 时限算术检查（第 3 块）

- 时限元素共 42 条：acceptance 12 / statutory 24 / promised 3 / completion 1 /
  publicity 2；其中数字/日期可解析 40 条，纯文字时限如实记 2 条
  （sj-sd-15 依申请答复缺失注记 1 条、sj-bj-13 当场答复非数字 1 条）。
- **法定≤承诺 算术**：成对可比 3 对（sj-cq-12 20≤20 同源、sj-hl-12 15≤20
  自设加严、sj-sx-12 15≤20 自设加严），违例 0。
- 指南 13 件 4 档覆盖：statutory 11/13 有值（sj-fj-12 无数字时限如实空、
  sj-gz-17 仅有窗口截止日入 acceptance 档）；promised 3/13（其余 10 件机关
  未另立承诺时限，如实 missing，不假造）；acceptance 9/13；completion 0/13
  （信息公开类无全流程办结时限概念，属语义缺失非抽取缺陷）；
  publicity 2/13（公示期 30 天 2 件）。
- 结论：可解析率 40/42＝95.2%（余 2 条为如实登记的纯文字/缺失时限）；
  违检 0 项；缺失一律如实标 missing/空并带补救指引。

## 4. 门禁与恒等

- `scripts/check_procedural.py` 全绿：matters 1:1 70 件、事项记录结构与状态
  档合法、清洗恒等 66 件＋例外 4 件、manifest procedural 节恒等
  （cleaned_documents=49 ≤ 达恒等 66 件，覆盖恒等 66+4=70）、
  时限算术 3 对比对 0 违例。
- 既有门禁零回归：check_drug_corpus.py OK（2031/19527/7581 恒等）、
  check_rules_typing.py OK（19527 条 1:1，四类计数与清洗前同源，
  仅 R-sj-ha-18#S001 判定随动改 1 条）。
- manifest 新增：procedural 节（清洗登记＋matters 恒等式 sha256/bytes/
  records/结构分布/复核署名）。

## 5. 挂账（如实）

- 12 件容器页/例外件的事项正文采集（回访 source_url 重抽）挂账待采。
- 8 件单行列表残片的正文补采（sj-xj 系 6 件、sj-sc-14、sj-xz-15）。
- sj-sd-15 依申请答复期限数字缺失：补救＝依《条例》第二十九条复核补录。
- 4 件纯残留例外件的原文保留是取证性保留，若后续采得正文应替换重洗。