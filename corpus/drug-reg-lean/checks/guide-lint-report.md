# 指南引法验实 lint 报告（guide-lint，item 147，阶段六）

分支 phase-guide-lint，2026-12-16。模板：议案 lint（item 96 泛化）推广到指南类＋僵尸援引分级（cn-law-lean 同族）。
对象：sj-* 码系「办事指南/流程文件」70 件（matters 1:1），指南档 13 件（信息公开指南 10 件＋受理/申报类 3 件）。
spec：checks/lint-spec-guide-2026-12-15.json（版本锚；五文件字节恒等校验通过）。

## 结论

- 强错误 0，slips 3；verdict PASS
- 引法验实双口径：70 件主口径 68 处（归属族 50 处）悬空 14、效力异常 0、归属存疑 0；参照族（sj 码系全量 6904 处，含 277 件省级文件）悬空 45、效力异常 41、归属存疑 7——分级记档不裁决
- 事项级依据 131 处（43 件）逐处验实：在档 71 处通过 70 处（效力记档 1 处）、语料外照录 60 处；条/归属 0 缺失
- 僵尸援引分级：70 件主口径 L1 悬空 14 ／ L2 效力 0 ／ L3 归属 0 ／ L4 已废止文号命中 0（文号照录 16 件）；参照族分级（L1 45 ／ L2 41 ／ L3 7）记档
- 既有三 spec 回归：产出台账字节恒等，零变化
- 五文件（documents/articles/xrefs/rules/matters）零扰动：字节锚恒等

## 缺口清单（G1-G10 复用＋G11/G12 指南特有＋Z 分级）

| # | 缺口类 | 状态 | 数字/处置 |
|---|--------|------|-----------|
| 1 | G1-条号连续 | 绿 | scope=70 件流程件有 article_no 的条（77 条），断档/重号件 0; bad_docs=[]; articles_without_no=157; disposition=无条号条（S/P 段式）157 条如实记档不硬判 |
| 2 | G2-条头结构 | 绿 | scope=13 件指南件原文结构（段式 一、二、…（一）（二）…）; disposition=指南件无条头属结构常态（40 条全段式），议案模板条头 tag 档在指南语境记 略，不判 |
| 3 | G3-引法存在 | slips | scope=70 件主口径引法 68 处（法名归属族 50 处）；参照族＝sj 码系全量 6904 处; refs_70=68; dangling_70=14; refs_family=6904; dangling_family=45; disposition=70 件悬空 0；参照族悬空 45 处与 Z-L1 同源分级记档，发现分级不裁决 |
| 4 | G4-引法有效性 | 绿 | anomalies_70=0; targets_family={'ypstl-2002': 38, 'sj-sc-03': 2, 'sj-jl-02': 1}; anomalies_family=41; disposition=70 件效力异常 0；参照族 41 处（已修改/征求意见中）与 Z-L2 同源记档 |
| 5 | G5-内部引用 | 绿 | intra_resolved=351; intra_dangling=6; unresolved_thislaw=9; disposition=本法内悬空 6 处＋本法未解 9 处如实记档 |
| 6 | G6-裸条号 | slips | count=1; items=[{'source_doc': 'sj-gz-17', 'article_no': '第三条', 'context': '单位）应符合《贵州省职业化专业化药品检查员实训基地遴选方案》第三条规定的基本条件：⏎（一）为依照中华人民共和国相关法律法规合法设立并规范运作'}]; disposition=机器不猜归属，逐条列上下文待人工复核 |
| 7 | G7-目标现行法锚点 | 绿 | doc_id=bcfl-11; articles=56; anchor_missing=[]; validity=现行有效 |
| 8 | G8-新旧对账 | 绿 | bridge_doc=ypstl-2026; links={'ypstl-2002': {'count': 38, 'successor_in_corpus': 'ypstl-2026'}, 'sj-sc-03': {'count': 2, 'successor_in_corpus': None}, 'sj-jl-02': {'count': 1, 'successor…; disposition=药品管理法实施条例 2002（国务院令第360号）已修改（2025-01-20 第三次修改决定施行）；2026-01-16 国务院令第 828 号第四次修订（89 条保号式）现行版见 ypstl-2026。sj 引法 38 处与事项级依据 1 处（sj-nx-11）指向旧版＝新旧并存记档，分级不裁决 |
| 9 | G9-新旧冲突 | 绿 | conflicts=[{'matter_id': 'sj-nx-11#MT01', 'raw': '《中华人民共和国药品管理法实施条例》', 'target_doc': 'ypstl-2002', 'validity': '已修改（2025-01-20 第三次修改决定施行）', 'enacted_successor': 'ypstl…; disposition=依据引法指向旧版且施行版在档 1 处，新旧并存记档不裁决 |
| 10 | G10-台账族处置 | 绿 | code=G10; family=5459; expected=5459; dangling=25; attr_doubt=7; attr_doubt_items=[{'source_art': 'sj-sd-01#S001', 'target_title': '药品经营和使用质量管理办法', 'target_doc': 'gz-5ed51048bf2e'}, {'source_art': 'sj-sd-01#S001', 'target_title': '药品经营和使用质…; scope_70=70 件归属族 50 处，存疑 0 处（items 无）; disposition=归属族 5458 处：悬空 25 处（与 G3 同源）、归属存疑 7 处（sj-sd-01 简称「药品经营和使用质量管理办法」缺「监督」二字，照录记档不裁决）；归属判定含换行/空格容错与《中华人民共和国》前缀剥离 |
| 11 | G11-依据法条锚点验实 | 绿 | total=131; matters=43; in_corpus=71; out_of_corpus=60; passed=70; doc_missing=0; article_missing=0; validity_flags=[{'matter_id': 'sj-nx-11#MT01', 'target_doc': 'ypstl-2002', 'validity': '已修改（2025-01-20 第三次修改决定施行）', 'raw': '《中华人民共和国药品管理法实施条例》'}]; attr_doubt=[]; disposition=语料外引法 60 处照录不机验；效力记档 1 处分级不裁决 |
| 12 | G12-材料-依据对应 | slips | matters=13; materials_total=29; cited_no_anchor=[{'matter_id': 'sj-bj-13#MT01', 'material': '《北京市政府信息公开申请表》（申请人为公民）', 'in_basis_anchors': False}, {'matter_id': 'sj-bj-13#MT01', 'material': '《北京市政府信息公开申请表》（…; uncited_items=[{'matter_id': 'sj-fj-12#MT01', 'material': '申请表'}, {'matter_id': 'sj-fj-12#MT01', 'material': '医疗器械相关资料'}, {'matter_id': 'sj-fj-12#MT01', 'material': '医疗器械使…; disposition=材料名书名号引法 13 项（表书名≠法名引法），无依据锚点记 gap 不硬判；无引法 16 项如实列出 |
| 13 | Z-僵尸援引分级 | 绿 | scope_70=L1 悬空 14 ／ L2 效力 0 ／ L3 归属 0 ／ L4 已废止文号命中 0（文号照录 16 件）——70 件主口径; family_L1_dangling=45; family_L2_validity_anomaly=41; family_L3_attr_doubt=7; L4_repealed_docno_hits=0; L4_docno_files_transcribed=16; disposition=发现分级不裁决（cn-law-lean 691 僵尸援引同族）：70 件主口径全零；参照族（sj 码系 277 件省级文件）L1 45／L2 41／L3 7 记档；L4 已废止文号 0 命中＋文号照录 13 件＋程序正文挂账 12 件如实 |

## 未处置-人工项

裸条号引用 1 处（机器不猜归属，逐条列上下文待人工复核）：

- sj-gz-17 第三条 ｜ 单位）应符合《贵州省职业化专业化药品检查员实训基地遴选方案》第三条规定的基本条件：⏎（一）为依照中华人民共和国相关法律法规合法设立并规范运作

- 归属存疑 7 处（G10 台账族，简称缺字照录，处置：人工定简称归属后销项）
- 依据效力记档 1 处：
  - sj-nx-11#MT01 《中华人民共和国药品管理法实施条例》 → ypstl-2002 效力「已修改（2025-01-20 第三次修改决定施行）」，处置见 G8/G9 文案
- 材料书名号引法无依据锚点 9 项（表书名≠法名引法，记 gap 不硬判，处置：人工核材料出处后销项）
- 容器页/例外 12 件程序正文采集挂账（沿 item 146，L4 程序级僵尸检查的输入面，采到后复跑本 lint）

## 既有三 spec 回归

| spec | 复跑退出码 | 产出恒等 | 变化项 |
|------|-----------|----------|--------|
| lint-spec-regulation-draft-2022-05-09.json | 0 | 是 | 无 |
| lint-spec-yqxwl-draft-2026-07-27.json | 0 | 是 | 无 |
| lint-spec-zypfy-draft-2026-09-01.json | 0 | 是 | 无 |

## 恒等式（台账自证面）

- procedural_1to1：绿
- guide_subset_of_procedural：绿
- sj_xref_status_sum：绿
- sj_xref_plus_others：绿
- g11_total_sum：绿
- g10_family_matches_spec：绿
- g3_eq_l1：绿
- g4_eq_l2：绿
