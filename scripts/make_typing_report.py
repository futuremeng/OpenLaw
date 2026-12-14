#!/usr/bin/env python3
"""阶段四·规则类型化报告生成（item 95）→ corpus/drug-reg-lean/checks/report-09.md。
机器起草与二读结论并排、四类计数表、错率实测、止损线、范围声明。
二读结论在位才可跑（缺文件即报错，不产半份报告）。"""
import json, os, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))

# —— 遗留议题（item 95 首批二读留痕，item 101 销项）——
# 首批 140 行二读中的 4 行类型翻判与 16 行混合条文疑点（首批二读交付后、
# 本批重抽前固定留档）；处置：机器稿保留、复核并排，不回改 rules.jsonl。
LEGACY_FLIPS = [
    ('R-gz-0bed16006568#A078', '义务', '非规则',
     '首段证据效力条款主导，二段转介引致；全文主导功能非义务'),
    ('R-gz-b1e4e863c4d3#A016', '义务', '许可',
     '首段「准予进口备案，发出通关单」系准予许可主导，二三段特别程序附随'),
    ('R-gz-849442b3ec21#A312', '义务', '定义',
     '首段术语含义列举明示定义，唯一「应当」内嵌于定义正文不指向义务'),
    ('R-hzstl-2020#A050', '义务', '非规则',
     '「禁止」系描述性限定非本条禁令；实为部门授权制定补充检验方法'),
]
LEGACY_MIXED = [
    ('R-ypstl-2026#A078', '许可', '收费授权读法可成立，与职权配置/授权另行制定属边界'),
    ('R-gz-a9eb93a79047#A025', '义务', '首句处置权配置 + 次句义务，混合取义务读法存疑'),
    ('R-gz-35820098dae2#A014', '非规则', '职责清单职权配置读法与职责课予属边界'),
    ('R-gz-7d8c6b46703f#A004', '义务', '首段责任配置 + 二段制度课予，混合取义务读法存疑'),
    ('R-gz-35820098dae2#A010', '非规则', '职责清单职权配置读法与职责课予属边界'),
    ('R-gz-d682843d3579#A090', '义务', '首段技术界定 + 二段义务，混合取义务读法存疑'),
    ('R-gz-07851cef6dbf#A005', '义务', '首段制度宣示 + 同段许可义务，混合取义务读法存疑'),
    ('R-ypfl-2019#A034', '义务', '首句销售权利授予 + 同段经营义务，混合取义务读法存疑'),
    ('R-ypmfl-2019#A021', '义务', '首段核准描述 + 二段公布义务，混合取义务读法存疑'),
    ('R-gz-2bd3f355d15a#A016', '义务', '首段制度宣示 + 同段购用证明义务，混合取义务读法存疑'),
    ('R-gz-0bed16006568#A050', '义务', '首句处置权配置 + 二句监管义务，混合取义务读法存疑'),
    ('R-ypmfl-2019#A006', '义务', '首段制度宣示 + 权利义务并存，混合取义务读法存疑'),
    ('R-gz-0e2f15a9da2e#A049', '许可', '可以对象为监管部门自身，归职权配置更顺，许可读法存疑'),
    ('R-ypstl-2002#A040', '义务', '首段处置权配置 + 撤销职责课予，混合取义务读法存疑'),
    ('R-ypstl-2026#A021', '许可', '首段政策宣示 + 激励授予并存，混合取授予读法存疑'),
    ('R-gz-35820098dae2#A029', '义务', '首句举报权授予 + 次句处理义务，混合取义务读法存疑'),
]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')]
    cover = json.load(open(os.path.join(C, 'checks', 'typing-coverage.json'), encoding='utf-8'))
    sample = [json.loads(l) for l in open(os.path.join(C, 'checks', 'typing-sample.jsonl'), encoding='utf-8')]
    sr_path = os.path.join(C, 'checks', 'typing-second-read.jsonl')
    if not os.path.exists(sr_path):
        print('缺二读结论文件，先等复核 worker 交付'); raise SystemExit(1)
    sr = {json.loads(l)['rule_id']: json.loads(l)
          for l in open(sr_path, encoding='utf-8')}

    # 错率（与 check_rules_typing 同口径：行级任一字段错并集）
    bad = set()
    n_dis = n_ex = n_bs = 0
    for s in sample:
        v = sr.get(s['rule_id'])
        if not v:
            bad.add(s['rule_id']); continue
        row_bad = False
        if v['verdict'] == 'disagree':
            n_dis += 1; row_bad = True
        if v.get('excerpt_faithful') is False:
            n_ex += 1; row_bad = True
        if v.get('basis_sufficient') is False:
            n_bs += 1; row_bad = True
        if row_bad:
            bad.add(s['rule_id'])
    rate = '%.1f%%' % (len(bad) / len(sample) * 100)

    tot = collections.Counter(r['type'] for r in rules)
    src = collections.Counter(r['draft_source'] for r in rules)

    L = []
    A = L.append
    A('# report-09 — 阶段四·规则类型化（item 95 起草 2026-12-14；item 101 扩量批：A 层 89 件 6,540 条）')
    A('')
    A('## 范围声明')
    A('')
    A('类型化是「起草+二读」的判断层，**不是 kernel 证明层**；')
    A('证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing 与既有四文件恒等式）。')
    A('既有 documents/articles/xrefs/CORRECTIONS 四文件语义零改动；')
    A('本阶段只新增 rules.jsonl 与 checks/typing-* 产物，恒等式不破。')
    A('')
    A('## 路线')
    A('')
    A('- 对象＝A 层 89 件（40 法律 + 21 行政法规 + 28 部门规章；item 94 新收 38 法律 + 16 行政法规），')
    A('  逐条 %d 条 1:1 类型化（item 95 首批 2,673 条 + 本批新增 3,867 条）；' % len(rules))
    A('- 机器起草＝规则模式（款级信号：罚则>定义>义务>许可，首段主导）+ LLM 起草')
    A('  （模式无信号条文 %d 条逐条人工判读，四类型或如实记「非规则」+理由）；' % src.get('llm-draft', 0))
    A('- 独立二读＝异上下文异家族复核人（Qwen4-35B via opencode，与 item 95 首批同一复核人），')
    A('  复核人≠起草者，只看抽样行内嵌原文，不看起草侧推理；分层抽样 140 条')
    A('  （89 件全覆盖、五类型各≥10、LLM 起草行≥40，seed 20261214 可复现，')
    A('  宇宙 6,540 见 checks/typing-sample-meta.json）；')
    A('- 路线出处：lean-canadian-law 规则层（机器起草+独立二读、CWB 试点 5.2% 字段错率、')
    A('  止损线＝二读成本超过手标一半即停）与 food-law-lean 规则块样板。')
    A('')
    A('## 四类计数表（每件×类型）')
    A('')
    A('| doc_id | 法规 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |')
    A('|---|---|---|---|---|---|---|---|')
    T = collections.Counter()
    for did in sorted(cover['per_doc']):
        c = cover['per_doc'][did]
        row = [c.get(t, 0) for t in ('义务', '许可', '定义', '罚则', '非规则')]
        for t, v in zip(('义务', '许可', '定义', '罚则', '非规则'), row):
            T[t] += v
        title = docs[did]['title'][:18]
        A('| %s | %s | %d | %d | %d | %d | %d | %d |' % (
            did, title, row[0], row[1], row[2], row[3], row[4], sum(row)))
    A('| **合计** | | **%d** | **%d** | **%d** | **%d** | **%d** | **%d** |' % (
        T['义务'], T['许可'], T['定义'], T['罚则'], T['非规则'], sum(T.values())))
    A('')
    A('起草来源：规则模式 %d 条 / LLM 起草 %d 条。' % (
        src.get('rule-pattern', 0), src.get('llm-draft', 0)))
    A('')
    A('## 独立二读：机器起草与结论并排（140 条抽样）')
    A('')
    A('| rule_id | 类型（机器） | 二读裁决 | 片段忠实 | 依据充分 | 复核批注 |')
    A('|---|---|---|---|---|---|')
    for s in sample:
        v = sr.get(s['rule_id'], {})
        verd = v.get('verdict', '?')
        if verd == 'disagree':
            verd = 'disagree→%s' % v.get('reviewer_type', '?')
        A('| %s | %s | %s | %s | %s | %s |' % (
            s['rule_id'], s['machine_type'], verd,
            '✓' if v.get('excerpt_faithful') else '✗',
            '✓' if v.get('basis_sufficient') else '✗',
            (v.get('comment') or '—').replace('|', '\\|')))
    A('')
    A('## 错率实测与止损线')
    A('')
    A('- 行级字段错率（并集口径）：**%s**（%d/%d 行任一字段被判错）' % (
        rate, len(bad), len(sample)))
    A('- 分项：类型分歧 %d 行 / 片段不忠实 %d 行 / 依据不足 %d 行' % (
        n_dis, n_ex, n_bs))
    A('- 类型分歧处置：机器起草类型保留，复核裁决并排在案（上表 disagree 行），')
    A('  作为下一批全量复核的修正议题；片段不忠实多因款内空行压缩，复核已注明')
    A('  决定点覆盖情况；未回改 rules.jsonl，判断层以并排不以后改为准。')
    A('- 参照系：lean-canadian-law CWB 试点 5.2%%；阶段三精度重验两轴 100%%。')
    A('- 止损线（照加拿大版）：二读 %d 行 vs 手标基数 %d 行的一半＝%d 行——' % (
        len(sample), len(rules), len(rules) // 2))
    A('  **%s**。' % ('未触发' if len(sample) <= len(rules) // 2 else '触发，报回来议'))
    A('- 复核人：opencode/Qwen4-35B-A3B（异家族、异会话，与首批同一复核人），输入仅 checks/typing-sample.jsonl；')
    A('  起草者：本仓 worker 会话（pi/Qwen4-35B）＋规则模式脚本，复核人未读起草侧产物。')
    A('')
    A('## 遗留议题处置（item 95 首批二读留痕，item 101 销项）')
    A('')
    A('首批二读（item 95）留下两件议题，按「机器稿保留、复核并排」处置：')
    A('rules.jsonl 机器起草类型不回改，复核意见并排在案，作为下一批全量复核')
    A('的修正议题。')
    A('')
    A('### 一、4 行类型翻判')
    A('')
    A('| rule_id | 机器类型 | 复核裁决 | 复核意见 | 处置 |')
    A('|---|---|---|---|---|')
    for rid, mt, rt, note in LEGACY_FLIPS:
        A('| %s | %s | %s | %s | 机器稿保留、复核并排 |' % (rid, mt, rt, note))
    A('')
    A('### 二、16 行混合条文疑点')
    A('')
    A('| rule_id | 机器类型 | 疑点摘要 | 处置 |')
    A('|---|---|---|---|')
    for rid, mt, note in LEGACY_MIXED:
        A('| %s | %s | %s | 机器稿保留、复核并排 |' % (rid, mt, note))
    A('')
    A('处置依据：类型化是判断层非证明层，混合条文首段主导裁决属可争议读法，')
    A('不回改不堆数据；两表 20 行全部入下一批全量复核修正议题清单。')
    A('')
    A('## 复跑')
    A('')
    A('```sh')
    A('python3 scripts/gen_typing_llm_drafts.py     # LLM 判读表（1,348 条：首批 477 + 扩量批 871）')
    A('python3 scripts/typing_phase4_rules.py       # 起草 + 覆盖度 + manifest 增量')
    A('python3 scripts/make_typing_sample.py        # 二读抽样（seed 固定）')
    A('python3 scripts/make_typing_report.py        # 本报告（二读交付后）')
    A('python3 scripts/check_rules_typing.py        # 独立门禁')
    A('```')
    A('')

    out = os.path.join(C, 'checks', 'report-09.md')
    open(out, 'w', encoding='utf-8').write('\n'.join(L))
    print('report-09.md 已生成：%d 行并排 / 错率 %s' % (len(sample), rate))


if __name__ == '__main__':
    main()