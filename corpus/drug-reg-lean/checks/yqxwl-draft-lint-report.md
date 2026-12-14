# 医疗器械网络销售监督管理办法（修订草案征求意见稿） lint 缺口清单

对象：国家药监局综合司 · 医疗器械网络销售监督管理办法（修订草案征求意见稿）
发布：2026-07-27 · 索引号 FGWJ-2026-10066
原文：checks/yqxwl-draft-2026-07-27.txt（sha256 e1a7d180eb12b0af…）
spec：checks/lint-spec-yqxwl-draft-2026-07-27.json（版本锚；文本 sha256 校验通过）

## 结论

- 强错误 0，slips 3；verdict PASS
- 草案 64 条（6 章 0 节），条号 1..64 连续无缺无重
- 引法验实 3 处（医疗器械监督管理条例 2）100%命中目标条
- 目标现行法《医疗器械网络销售监督管理办法》50 条锚点 100%存在，有效性「现行有效」与草案修订预期一致

## 十缺口清单

| # | 缺口类 | 状态 | 数字/处置 |
|---|--------|------|-----------|
| 1 | G1-编号连续 | 绿 | articles=64; max_index=64; dup=[]; missing=[] |
| 2 | G2-条头 tag | slips | tagged=0; untagged=['第一条', '第二条', '第三条', '第四条', '第五条', '第六条', '第七条', '第八条', '第九条', '第十条', '第十一条', '第十二条', '第十三条', '第十四条', '第十五条', '第十六条', '第十七条', '第十八条', '第十九条', '第二十条', '第二十一条… |
| 3 | G3-引法存在 | 绿 | refs=3; dangling=0; out_of_corpus=1; disposition=语料外法律引用 1 处（电子商务法），照录不机验 |
| 4 | G4-引法有效性 | 绿 | targets={'医疗器械监督管理条例': '现行有效'} |
| 5 | G5-内部引用 | 绿 | refs=2; dangling=0 |
| 6 | G6-裸条号 | 绿 | count=0; items=[] |
| 7 | G7-目标现行法锚点 | 绿 | doc_id=gz-18aeb9aa13e7; articles=50; missing=[]; validity=现行有效; consistent_with_draft=True |
| 8 | G8-置换追加删除对账 | slips | from_target=50; to_draft=64; deleted_in_bridge=[]; swap_mapping=未处置-人工：50 条 医疗器械网络销售监督管理办法→草案置换对应待抽样 |
| 9 | G9-新旧冲突 | 略 | draft_count=64; enacted_count=None; validity_enacted=None; disposition=None |
| 10 | G10-台账族处置 | 略 | code=None; family=0; expected=None; unresolved_in_family=0; ledger_ok=None; disposition=None |

## 未处置-人工项

- 置换对应 50 条（《医疗器械网络销售监督管理办法》→ 草案 64 条）为语义映射，待人工抽样定精度
