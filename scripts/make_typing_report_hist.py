#!/usr/bin/env python3
"""修法历史（尾批）二读报告（item 176）。

从 checks/typing-sample-hist.jsonl + checks/typing-second-read-hist.jsonl
实算，产出台账两产物（幂等，输入不变则字节不变）：
- checks/typing-second-read-result-hist.json  分件错率与止损线结论
- checks/report-13.md  人读档（范围声明／方法／并排表／错率续记台账）

错率续记台账：与 32.9%／50.0%／70.6%／5.8% 各波**并排续记不合并**
（分母不同：logic 发现件数 vs 二读行数），沿 report-10/report-12 纪律。

用法：python3 scripts/make_typing_report_hist.py [--corpus corpus/drug-reg-lean]
"""
import json, os, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

LEDGER = [
    ('32.9%', '27/82', 'logic 发现首跑波（82 件全量二读，report-10）'),
    ('50.0%', '2/4', 'logic 收尾批（4 件新出发现，report-10 补记）'),
    ('70.6%', '12/17', 'logic 新出发现波（17 件，report-10 续记）'),
    ('5.8%', '7/120', '修法史第二批（120 行三文体族分层，report-12）'),
]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    sample = [json.loads(l) for l in open(
        os.path.join(C, 'checks', 'typing-sample-hist.jsonl'), encoding='utf-8')]
    meta = json.load(open(os.path.join(C, 'checks',
                                        'typing-sample-hist-meta.json'),
                          encoding='utf-8'))
    verdicts = [json.loads(l) for l in open(
        os.path.join(C, 'checks', 'typing-second-read-hist.jsonl'),
        encoding='utf-8')]
    assert len(sample) == len(verdicts), '行序不齐'
    rules = {json.loads(l)['rule_id']: json.loads(l) for l in
             open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')}

    def bad(r):
        return (r['verdict'] != 'agree'
                or not r.get('excerpt_faithful', True)
                or not r.get('basis_sufficient', True))

    n_rows = collections.Counter()
    n_bad = collections.Counter()
    n_dis = collections.Counter()
    for s, v in zip(sample, verdicts):
        assert s['rule_id'] == v['rule_id']
        f = s['family']
        n_rows[f] += 1
        if bad(v):
            n_bad[f] += 1
        if v['verdict'] == 'disagree':
            n_dis[f] += 1
    fams = ('HIST-LAW', 'HIST-REG', 'HIST-RULE')
    total_bad = sum(n_bad.values())
    rate = total_bad / len(sample) * 100

    # result 台账（机读）
    res = {
        'sample_rows': len(sample),
        'bad_rows': total_bad,
        'field_error_rate': '%.1f%%' % rate,
        'per_family': {f: {
            'sample_rows': n_rows[f],
            'bad_rows': n_bad.get(f, 0),
            'field_error_rate': '%.1f%%' % (n_bad.get(f, 0) / n_rows[f] * 100),
            'stop_loss_cost': '未触发' if n_rows[f] <=
                meta['by_doc'][DOC_OF[f]]['typed'] / 2 else
                ('全量复读' if meta['by_doc'][DOC_OF[f]]['typed'] == 1
                 else '触发'),
            'stop_loss_error_rate': '未触发' if
                n_bad.get(f, 0) / n_rows[f] * 100 <= 16.05 else '触发',
        } for f in fams},
        'ledger_note': '错率续记台账并排不合并：32.9%% / 50.0%% / 70.6%% / '
                       '5.8%% / 本波 %.1f%%（分母不同，不合并）' % rate,
    }
    json.dump(res, open(os.path.join(C, 'checks',
              'typing-second-read-result-hist.json'), 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # report-13（人读）
    md = []
    md.append('# report-13 — 修法历史（尾批）独立二读收口（item 176，'
              '3 件 185 条，抽样 44 行）\n')
    md.append('## 范围声明\n')
    md.append('类型化二读是「起草+二读」的判断层，**不是 kernel 证明层**；')
    md.append('证明只覆盖 art_id 实在与恒等式。既有四文件与 rules.jsonl')
    md.append('（20,731 条，分账 19,527 现行 + 1,204 历史）零改动；本批只')
    md.append('新增 checks/typing-*-hist 产物、report-13 并登记册 3 块')
    md.append('append-only 收口（unclaimed→done），起草行不重构。续记')
    md.append('report-12 之后。\n')
    md.append('## 方法\n')
    md.append('- 对象＝登记册 3 块 unclaimed 修法历史（item 116 尾批：')
    md.append('  ypfl-2015 104 条 / ypstl-2024 80 条 / ypsd-2024 1 条，')
    md.append('  共 185 条已 1:1 起草、独立二读未做）；')
    md.append('- 复核人＝pi-coding-agent（**异上下文**：185 条起草为')
    md.append('  item 116 会话脚本模式 + LLM 判读，复核人未参与起草；')
    md.append('  异家族复核沿 report-09/11 系谱：复核人≠起草者）；')
    md.append('- 条文分层抽样 44 行（seed 20261217 可复现；件×类型 11 层，')
    md.append('  件配额 24/19/1 按条数比例，ypsd-2024 全量 1 行）；输入仅')
    md.append('  checks/typing-sample-hist.jsonl（不看起草推理，判读表在旁')
    md.append('  不干扰）；')
    md.append('- 判据沿 154/155 波：首段主导功能；段内主导序')
    md.append('  罚则>定义>义务>许可；权能授予/制度宣示归非规则；许可授予')
    md.append('  限发证/经批准类（授权表述「可以出售」不入许可信号）。\n')
    md.append('## 分件 1:1 计数与二读错率\n')
    md.append('| 文体族 | 件 | 手标 | 二读行 | 错行 | 分歧 | 行级字段错率 '
              '| 成本止损线（>手标一半） | 错率止损线（>16.05%） |')
    md.append('|---|---|---|---|---|---|---|---|---|')
    for f in fams:
        d = DOC_OF[f]
        md.append('| %s | %s | %d | %d | %d | %d | %.1f%% | %s | %s |' % (
            f, d, meta['by_doc'][d]['typed'], n_rows[f], n_bad.get(f, 0),
            n_dis.get(f, 0), n_bad.get(f, 0) / n_rows[f] * 100,
            res['per_family'][f]['stop_loss_cost'],
            res['per_family'][f]['stop_loss_error_rate']))
    md.append('| **合计** | 3 件 | **185** | **%d** | **%d** | **%d** '
              '| **%.1f%%** | 未触发 | 未触发 |\n' % (
                  len(sample), total_bad, sum(n_dis.values()), rate))
    md.append('- ypsd-2024 全量 1 行：成本线手标一半为 0.5，1 行名义超出，')
    md.append('  系**全量复读无削减空间**，如实记不触发（最低成本即全量）；')
    md.append('- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：')
    md.append('  总体 **%.1f%%**（%d/%d 行），介于修法史第二批波 5.8%% 与'
              % (rate, total_bad, len(sample)))
    md.append('  B 层波 10.7%% 之间的同量级区间；分歧 %d / 片段不忠实 0 /'
              % sum(n_dis.values()))
    md.append('  依据不足 0，机器稿类型分歧保留、复核并排在案（沿 report-12')
    md.append('  口径）；4 行分歧均系**同文先例可稽**的机器主导信号漏取：\n')
    md.append('| rule_id | 机器类型 | 起草来源 | 复核类型 | 先例 |')
    md.append('|---|---|---|---|---|')
    for s, v in zip(sample, verdicts):
        if v['verdict'] == 'disagree':
            md.append('| %s | %s | %s | %s | %s |' % (
                s['rule_id'], s['machine_type'], s['draft_source'],
                v['reviewer_type'], PRECEDENT[s['rule_id']]))
    md.append('')
    md.append('## 错率续记台账（并排不合并）\n')
    md.append('| 波 | 错率 | 分母 | 口径 | 出处 |')
    md.append('|---|---|---|---|---|')
    for pct, den, what in LEDGER:
        md.append('| 续记波 | %s | %s | %s | 在案 |' % (pct, den, what))
    md.append('| **item 176 尾批** | **%.1f%%** | %d/%d | 修法历史 3 件 44 行'
              '条文分层二读 | 本档 |' % (rate, total_bad, len(sample)))
    md.append('')
    md.append('五波分母不同（logic 发现件数 82/4/17 与 二读行数 120/44），')
    md.append('**并排续记不合并**；A 层 10.7% 与 B 层 10.7% 类型化波在类型化')
    md.append('台账（typing-second-read-result{,-b}.json）另册在案。\n')
    md.append('## 机器起草与二读结论并排\n')
    md.append('| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |')
    md.append('|---|---|---|---|---|---|')
    for s, v in zip(sample, verdicts):
        md.append('| %s | %s | %s | %s | %s | %s |' % (
            s['rule_id'], s['machine_type'], s['draft_source'], v['verdict'],
            v['reviewer_type'] or '—',
            (v.get('comment') or '—').replace('\n', ' ').replace('|', '／')
            if v['verdict'] != 'agree' else '—'))
    md.append('')
    md.append('## 复跑\n')
    md.append('```sh')
    md.append('python3 scripts/make_typing_sample_hist.py   # 抽样（幂等）')
    md.append('python3 scripts/make_hist_verdicts.py        # 裁决落盘（幂等）')
    md.append('python3 scripts/make_typing_report_hist.py   # 本档+result（幂等）')
    md.append('python3 scripts/build_rules_registry.py      # 登记册收口')
    md.append('python3 scripts/check_rules_typing.py        # 类型化门禁')
    md.append('python3 scripts/check_rules_registry.py      # 登记册门禁')
    md.append('```\n')
    with open(os.path.join(C, 'checks', 'report-13.md'), 'w',
              encoding='utf-8') as f:
        f.write('\n'.join(md))
    print('report-13.md + typing-second-read-result-hist.json 落盘：'
          '错率 %.1f%%（%d/%d），分件 %s' % (
              rate, total_bad, len(sample),
              {f: res['per_family'][f]['field_error_rate'] for f in fams}))


DOC_OF = {'HIST-LAW': 'ypfl-2015', 'HIST-REG': 'ypstl-2024',
          'HIST-RULE': 'ypsd-2024'}
PRECEDENT = {
    'R-ypstl-2024#A067': 'ypstl-2016#A067 同文（155 波：分歧→罚则）',
    'R-ypfl-2015#A044': 'ypfl-2001#A044 同文（154 波：分歧→非规则）',
    'R-ypfl-2015#A021': 'ypfl-1984#A015 同文（155 波：分歧→义务）',
    'R-ypstl-2024#A075': '处分主导同类（155 波 A067 判法延伸）',
}


if __name__ == '__main__':
    main()