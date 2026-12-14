# 《药品生产质量管理规范（2010年修订）》中药饮片附录（征求意见稿） lint 缺口清单

对象：国家药监局综合司 · 《药品生产质量管理规范（2010年修订）》中药饮片附录（征求意见稿）
发布：2026-09-01 · 索引号 FGWJ-2026-10072
原文：checks/zypfy-draft-2026-09-01.txt（sha256 fd34580227fa30f9…）
spec：checks/lint-spec-zypfy-draft-2026-09-01.json（版本锚；文本 sha256 校验通过）

## 结论

- 强错误 0，slips 1；verdict PASS
- 草案 62 条（10 章 0 节），条号 1..62 连续无缺无重、全部带【tag】
- 目标现行法《药品生产质量管理规范（2010年修订）》313 条锚点 100%存在，有效性「现行有效」与草案修订预期一致

## 十缺口清单

| # | 缺口类 | 状态 | 数字/处置 |
|---|--------|------|-----------|
| 1 | G1-编号连续 | 绿 | articles=62; max_index=62; dup=[]; missing=[] |
| 2 | G2-条头 tag | 绿 | tagged=62; untagged=[] |
| 3 | G3-引法存在 | 绿 | refs=0; dangling=0; out_of_corpus=0; disposition=None |
| 4 | G4-引法有效性 | 绿 | targets={'药品生产质量管理规范': '现行有效'} |
| 5 | G5-内部引用 | 绿 | refs=0; dangling=0 |
| 6 | G6-裸条号 | 绿 | count=0; items=[] |
| 7 | G7-目标现行法锚点 | 绿 | doc_id=gz-849442b3ec21; articles=313; missing=[]; validity=现行有效; consistent_with_draft=True |
| 8 | G8-置换追加删除对账 | slips | from_target=313; to_draft=62; deleted_in_bridge=[]; swap_mapping=未处置-人工：313 条 药品生产质量管理规范（2010年修订）→草案置换对应待抽样 |
| 9 | G9-新旧冲突 | 略 | draft_count=62; enacted_count=None; validity_enacted=None; disposition=None |
| 10 | G10-台账族处置 | 略 | code=None; family=0; expected=None; unresolved_in_family=0; ledger_ok=None; disposition=None |

## 未处置-人工项

- 置换对应 313 条（《药品生产质量管理规范（2010年修订）》→ 草案 62 条）为语义映射，待人工抽样定精度
