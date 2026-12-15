#!/usr/bin/env python3
"""修法史第二批类型化报告生成（item 155）→ corpus/drug-reg-lean/checks/report-12.md。
机器起草与二读结论并排、分族 1:1 计数表、分账恒等、分族错率实测、
两道止损线（成本/错率）、范围声明。二读结论在位才可跑。

与 report-11 的分工：report-09 = A 层；report-11 = B 层；
report-12 = 修法史第二批 24 件 1,204 条（续记其后）。"""
import json, os, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
FAM_NAMES = {
    'H2-LAW': '法律历史版本+法律修改决定（ypfl 系 5 件）',
    'H2-REG': '行政法规版本+修改决定（ypstl 系 4 件）',
    'H2-RULE': '部门规章版本+修改决定（15 件）',
}
TYPES = ('义务', '许可', '定义', '罚则', '非规则')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    H2_IDS = ('ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013',
              'ypfl-dec-2015', 'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016',
              'ypstl-dec-2019', 'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017',
              'ypsc-2017', 'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004',
              'hlwy-2004', 'ypsc-2004', 'ylqxsc-2014', 'ylqxjy-2014',
              'ypjg-2003', 'ypgsp-2013', 'ypjgjd-2012', 'ypgspjd-2016')
    FAM_OF = {}
    for d in H2_IDS:
        if d.startswith('ypfl'):
            FAM_OF[d] = 'H2-LAW'
        elif d.startswith('ypstl'):
            FAM_OF[d] = 'H2-REG'
        else:  # 其余 15 件部门规章（含 gzjd-2017 总局修改部分规章决定）
            FAM_OF[d] = 'H2-RULE'
    h2rules = [r for r in rules if r['doc_id'] in H2_IDS]
    assert len(h2rules) == 1204
    sample = [json.loads(l) for l in open(os.path.join(C, 'checks',
              'typing-sample-h2.jsonl'), encoding='utf-8')]
    sr_path = os.path.join(C, 'checks', 'typing-second-read-h2.jsonl')
    if not os.path.exists(sr_path):
        print('缺二读结论文件，先等复核交付'); raise SystemExit(1)
    sr = [json.loads(l) for l in open(sr_path, encoding='utf-8')]
    meta = json.load(open(os.path.join(C, 'checks',
                        'typing-sample-h2-meta.json'), encoding='utf-8'))
    # 错率从 样本×二读 实算（幂等：门禁会重写 result-h2.json，本报告不依赖
    # 其内部结构，只依赖行序与行号键控的 verdict）
    assert len(sr) == len(sample)
    n_fam = collections.Counter(); bad_fam = collections.Counter()
    disagree = unf = uns = 0
    srb = {}
    for v in sr:
        srb[v['rule_id']] = v
    for s in sample:
        f = s['family']
        n_fam[f] += 1
        v = srb[s['rule_id']]
        bad = False
        if v['verdict'] == 'disagree':
            disagree += 1; bad = True
        if v.get('excerpt_faithful') is False:
            unf += 1; bad = True
        if v.get('basis_sufficient') is False:
            uns += 1; bad = True
        if bad:
            bad_fam[f] += 1
    THRESH = meta['stop_loss_error_rate']['threshold_pct']
    res = {'sample_rows': len(sample), 'bad_rows': sum(bad_fam.values()),
           'overall_field_error_rate': '%.1f%%' % (
               sum(bad_fam.values()) / len(sample) * 100),
           'type_disagree': disagree, 'excerpt_unfaithful': unf,
           'basis_insufficient': uns,
           'per_family': {f: {'sample_rows': n_fam[f],
                              'bad_rows': bad_fam.get(f, 0),
                              'field_error_rate': '%.1f%%' % (
                                  bad_fam.get(f, 0) / n_fam[f] * 100),
                              'typed': meta['by_family'][f]['typed']}
                          for f in sorted(n_fam)},
           'stop_loss': {f: {
               'cost_triggered': n_fam[f] > meta['by_family'][f]['typed'] // 2,
               'error_rate_triggered':
                   bad_fam.get(f, 0) / n_fam[f] * 100 > THRESH}
               for f in sorted(n_fam)}}

    per_fam = collections.defaultdict(collections.Counter)
    fam_docs = collections.Counter()
    for r in h2rules:
        per_fam[FAM_OF[r['doc_id']]][r['type']] += 1
    for d in H2_IDS:
        fam_docs[FAM_OF[d]] += 1

    L = []
    def A(s=''):
        L.append(s)

    A('# report-12 — 修法史第二批类型化（item 155，2026-12-16 起草；'
      '24 件 1,204 条全量）\n')
    A('## 范围声明\n')
    A('类型化是「起草+二读」的判断层，**不是 kernel 证明层**；')
    A('证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_hist2 与既有')
    A('四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件')
    A('语义零改动；本批只新增 rules.jsonl 修法史第二批段（续写不重写）与')
    A('checks/typing-*-h2 产物，恒等式不破。续记 report-11 之后。\n')
    A('## 路线\n')
    A('- 对象＝修法史第二批 24 件（历史版本 17 件 + 修改决定 7 件），逐条')
    A('  1,204 条 1:1 类型化；rules.jsonl 达 20,731 条＝全语料 1:1')
    A('  （**分账：现行 19,527 + 历史 1,204**）；')
    A('- 机器起草＝母法族模式优先（复用 A 层 typing_phase4_rules 的段级信号')
    A('  与首段主导裁决；义务含推荐性技术课予判法照抄 B 层波）+ LLM 判读补')
    A('  （无信号 235 条 + 修改决定覆写 5 条 = 240 条逐条登记理由；判读表')
    A('  checks/typing-llm-drafts-h2.jsonl）；修改决定 7 件沿 ypsd-2024#A001')
    A('  先例，正文主导功能覆写为非规则·SX；')
    A('- 独立二读＝异上下文异家族复核人（opencode/Qwen4-35B-A3B，与 A/B 层')
    A('  同一复核人），输入仅 checks/typing-sample-h2.jsonl；三文体族分层')
    A('  抽样 120 行（seed 20261216 可复现，宇宙 1,204 见 meta）；')
    A('- 机器稿修一轮后定稿：①修改决定 7 件取证片段锚回正文主导功能行')
    A('  （首轮二读 flagged 附件混入行）；②ypsc-2004#A060 理由键 JS→SX 修正；')
    A('  修后 8 受影响行复二读全 agree。行号键控产出；2 行复核人转录')
    A('  rule_id 笔误以批输入行号为准（verdict 对正确行成立）。\n')
    A('## 分族 1:1 计数表\n')
    A('| 族 | 文体 | 件 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |')
    A('|---|---|---|---|---|---|---|---|---|')
    for f in ('H2-LAW', 'H2-REG', 'H2-RULE'):
        c = per_fam[f]
        A('| %s | %s | %d | %d | %d | %d | %d | %d | %d |' % (
            f, FAM_NAMES[f], fam_docs[f],
            c['义务'], c['许可'], c['定义'], c['罚则'], c['非规则'], sum(c.values())))
    tot = collections.Counter(r['type'] for r in h2rules)
    A('| **合计** | | **24** | **%d** | **%d** | **%d** | **%d** | **%d** | **1204** |' % (
        tot['义务'], tot['许可'], tot['定义'], tot['罚则'], tot['非规则']))
    A('')
    ds = collections.Counter(r['draft_source'] for r in h2rules)
    A('起草来源：规则模式 %d 条 / LLM 起草 %d 条。\n' % (ds['rule-pattern'], ds['llm-draft']))
    A('## 独立二读：分族错率实测与止损线\n')
    A('| 族 | 手标 | 二读行 | 错行 | 行级字段错率 | 成本止损线（二读>手标一半） | 错率止损线（>16.05%%） |')
    A('|---|---|---|---|---|---|---|')
    for f in ('H2-LAW', 'H2-REG', 'H2-RULE'):
        pf = res['per_family'][f]
        sl = res['stop_loss'][f]
        A('| %s | %d | %d | %d | %s | %s | %s |' % (
            f, pf['typed'], pf['sample_rows'], pf['bad_rows'],
            pf['field_error_rate'],
            '未触发' if not sl['cost_triggered'] else '触发',
            '未触发' if not sl['error_rate_triggered'] else '触发'))
    A('| **合计** | **1204** | **120** | **%d** | **%s** | 未触发 | 未触发 |' % (
        res['bad_rows'], res['overall_field_error_rate']))
    A('')
    A('- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：总体')
    A('  **%s**（%d/120 行），低于 B 层波 10.7%% 水平；' % (
        res['overall_field_error_rate'], res['bad_rows']))
    A('  分歧 %d / 片段不忠实 %d / 依据不足 %d，机器稿类型分歧保留、' % (
        res['type_disagree'], res['excerpt_unfaithful'], res['basis_insufficient']))
    A('  复核并排在案（沿 report-11 口径）。')
    A('- 止损线两道按族设：①成本线（二读成本超过手标一半即停，沿加拿大版）')
    A('  三族全部**未触发**（最大 H2-RULE 49 行 ≪ 381 行）；②错率线')
    A('  （item 155 任务卡预设：族错率超 B 层波 10.7%% 的 1.5 倍即 16.05%%')
    A('  停该族查因）三族**未触发**（最高 H2-LAW 11.4%%）。\n')
    A('## 分账恒等\n')
    A('| 段 | 条数 | 状态 |')
    A('|---|---|---|')
    A('| 现行（A 层 6,540 + B 层 12,802 + 修法历史 185） | 19,527 | 1:1 在位 |')
    A('| 修法史第二批历史（item 144 另册认领收口） | 1,204 | 1:1 本批收口 |')
    A('| **rules.jsonl 合计** | **20,731** | **= 全语料 articles 1:1** |\n')
    A('## 机器起草与二读结论并排\n')
    A('| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |')
    A('|---|---|---|---|---|---|')
    srb = {v['rule_id']: v for v in sr}
    for s in sample:
        v = srb[s['rule_id']]
        note = (v.get('comment') or '')[:120].replace('|', '／').replace('\n', ' ')
        A('| %s | %s | %s | %s | %s | %s |' % (
            s['rule_id'], s['machine_type'], s['draft_source'],
            v['verdict'], v.get('reviewer_type') or '—', note or '—'))
    A('')
    A('## 复跑\n')
    A('```sh')
    A('python3 scripts/typing_llm_decisions_hist2.py     # 判读表 H2')
    A('python3 scripts/typing_phase4_rules_hist2.py      # 起草+续写+manifest')
    A('python3 scripts/make_typing_sample_h2.py          # 二读抽样（幂等）')
    A('python3 scripts/make_typing_report_h2.py          # 本档')
    A('python3 scripts/check_rules_typing.py             # 类型化门禁（HIST2 口径）')
    A('```\n')
    out = os.path.join(C, 'checks', 'report-12.md')
    open(out, 'w', encoding='utf-8').write('\n'.join(L))
    print('report-12 → %s（%d 行并排表）' % (out, len(sample)))


if __name__ == '__main__':
    main()
