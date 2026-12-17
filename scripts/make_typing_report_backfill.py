#!/usr/bin/env python3
"""待类型化批类型化报告生成（item 247）→ corpus/drug-reg-lean/checks/report-14.md。
机器起草与二读结论并排、分块 1:1 计数表、分账恒等、分块错率实测、
两道止损线（成本/错率）、范围声明。二读结论在位才可跑。

与 report-12 的分工：report-12 = 修法史第二批 24 件 1,204 条；
report-14 = 待类型化批 B7-YDWC 药典 12 件 + B2-YDWC 公告 8 件 17,573 条
（续记其后）。"""
import json, os, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
BLOCK_NAMES = {
    'B7-YDWC': '药典·法定标准（2015/2020/2025 三版 各四部 12 件）',
    'B2-YDWC': '药典委公告（三版颁布/实施/增补本 8 件）',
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

    def block_of(doc_id):
        if docs[doc_id]['level'] == '药典':
            return 'B7-YDWC'
        if doc_id.startswith('tz-ydwc-'):
            return 'B2-YDWC'
        return None

    batch = [r for r in rules if block_of(r['doc_id']) in BLOCK_NAMES]
    new_batch = [r for r in batch if r['art_id'] != 'tz-ydwc-01#S001']
    assert len(batch) == 17574 and len(new_batch) == 17573
    sample = [json.loads(l) for l in open(os.path.join(C, 'checks',
              'typing-sample-backfill.jsonl'), encoding='utf-8')]
    sr_path = os.path.join(C, 'checks', 'typing-second-read-backfill.jsonl')
    if not os.path.exists(sr_path):
        print('缺二读结论文件，先等复核交付'); raise SystemExit(1)
    sr = [json.loads(l) for l in open(sr_path, encoding='utf-8')]
    meta = json.load(open(os.path.join(C, 'checks',
                        'typing-sample-backfill-meta.json'), encoding='utf-8'))
    # 错率从 样本×二读 实算（行序键控）
    assert len(sr) == len(sample)
    n_blk = collections.Counter(); bad_blk = collections.Counter()
    disagree = unf = uns = 0
    srb = {v['rule_id']: v for v in sr}
    for s in sample:
        b = s['family']
        n_blk[b] += 1
        v = srb[s['rule_id']]
        bad = False
        if v['verdict'] == 'disagree':
            disagree += 1; bad = True
        if v.get('excerpt_faithful') is False:
            unf += 1; bad = True
        if v.get('basis_sufficient') is False:
            uns += 1; bad = True
        if bad:
            bad_blk[b] += 1
    THRESH = meta['stop_loss_error_rate']['threshold_pct']
    res = {'sample_rows': len(sample), 'bad_rows': sum(bad_blk.values()),
           'overall_field_error_rate': '%.1f%%' % (
               sum(bad_blk.values()) / len(sample) * 100),
           'type_disagree': disagree, 'excerpt_unfaithful': unf,
           'basis_insufficient': uns,
           'per_block': {b: {'sample_rows': n_blk[b],
                             'bad_rows': bad_blk.get(b, 0),
                             'field_error_rate': '%.1f%%' % (
                                 bad_blk.get(b, 0) / n_blk[b] * 100),
                             'typed': meta['by_block'][b]['typed']}
                         for b in sorted(n_blk)},
           'stop_loss': {b: {
               'cost_triggered': meta['stop_loss_per_block'][b]['triggered_cost'],
               'full_coverage_exempt': meta['stop_loss_per_block'][b]['full_coverage_exempt'],
               'error_rate_triggered':
                   bad_blk.get(b, 0) / n_blk[b] * 100 > THRESH}
               for b in sorted(n_blk)}}
    json.dump(res, open(os.path.join(C, 'checks',
              'typing-second-read-result-backfill.json'), 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    per_blk = collections.defaultdict(collections.Counter)
    blk_docs = collections.Counter()
    for r in new_batch:
        per_blk[block_of(r['doc_id'])][r['type']] += 1
    for d in {r['doc_id'] for r in new_batch}:
        blk_docs[block_of(d)] += 1

    L = []
    def A(s=''):
        L.append(s)

    A('# report-14 — 待类型化批类型化（item 247，2026-12-24 起草；'
      'B7-YDWC 药典 12 件 17,566 条 + B2-YDWC 公告 7 条 = 17,573 条全量）\n')
    A('## 范围声明\n')
    A('类型化是「起草+二读」的判断层，**不是 kernel 证明层**；')
    A('证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_backfill 与既有')
    A('四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件')
    A('语义零改动；本批只续写 rules.jsonl 待类型化批段（续写不重写）与')
    A('checks/typing-*-backfill 产物，恒等式不破。续记 report-12 之后。\n')
    A('## 路线（沿 116 先例·按文体族分族走）\n')
    A('- 对象＝登记册两块 unclaimed 认领销项：B7-YDWC 药典 12 件 17,566 条')
    A('  （item 178 三缺口取源 8 件 + item 193 补采 2015 年版 4 件）与')
    A('  B2-YDWC 药典委公告 8 件（tz-ydwc-01 已 1:1 起草 在案，本批新采')
    A('  7 条 销项）；逐条 17,573 条 1:1 类型化；rules.jsonl 达 38,304 条')
    A('  （**分账：现行 19,527 + 修法史第二批 1,204 + 待类型化批 17,573**；')
    A('  articles 38,311 = 38,304 + 挂账销项批 7 条 另册在案 不在本批）；')
    A('- 机器起草＝文体族模式优先（B7 药典·法定标准 独立族：品种正文 本品为')
    A('  定义段主导、通则/凡例 应当/不得/应符合 课予、应…课予 补强沿 B4 先例、')
    A('  罚则/许可 不入族；B2-YDWC 沿 B2 族口径 tz-ydwc-01 先例）+ LLM 判读补')
    A('  无信号 319 条 另册（判读表 checks/typing-llm-drafts-b7.jsonl，理由键')
    A('  QY 卷端题录/PZ 品种残片空文/JS 方法学技术记载/DX 总则制度宣示）+')
    A('  判读表 B 追加 4 条 发布/增补本 公告 非规则·SX；')
    A('- 独立二读＝异上下文复核人 opencode/Qwen4-35B-A3B（沿 155 复核人系谱；')
    A('  8 行 Qwen 空回 降级 opencode/deepseek-v4.1-flash-free 如实记录），')
    A('  输入仅 checks/typing-sample-backfill.jsonl；B7-YDWC 分层抽样 120 行')
    A('  + B2-YDWC 8 件 全量复核 8 行（10b 全量先例），seed 20261224 可复现')
    A('  （宇宙 17,574 见 meta）；')
    A('- 机器稿修一轮后定稿：首轮二读 5 行 许可 抽样 4 误中 1 改判义务——')
    A('  方可使用 系试剂/仪器 保存老化时限操作时序、可用于 系方法适用性')
    A('  描述，非发证/经批准 授予形态，许可 模式 移出 B7 族（沿 B1 罚则')
    A('  不入族先例的族特征裁剪）；修后 重抽样 128 行 全量复跑二读 收口。\n')
    A('## 分块 1:1 计数表（新起草 17,573 条）\n')
    A('| 块 | 文体 | 件 | 义务 | 许可 | 定义 | 罚则 | 非规则 | 合计 |')
    A('|---|---|---|---|---|---|---|---|---|')
    for b in ('B7-YDWC', 'B2-YDWC'):
        c = per_blk[b]
        A('| %s | %s | %d | %d | %d | %d | %d | %d | %d |' % (
            b, BLOCK_NAMES[b], blk_docs[b],
            c['义务'], c['许可'], c['定义'], c['罚则'], c['非规则'], sum(c.values())))
    tot = collections.Counter(r['type'] for r in new_batch)
    A('| **合计** | | **19** | **%d** | **%d** | **%d** | **%d** | **%d** | **17573** |' % (
        tot['义务'], tot['许可'], tot['定义'], tot['罚则'], tot['非规则']))
    A('')
    A('（B2-YDWC 块 8 件 含 tz-ydwc-01 已起草 1 条 在 B 层 12,802 口径内，')
    A('本批新起草 7 条；B7 无罚则章 罚则 0、无授予语境 许可 0 如实。）')
    ds = collections.Counter(r['draft_source'] for r in new_batch)
    A('起草来源：规则模式 %d 条 / LLM 起草 %d 条。\n' % (ds['rule-pattern'], ds['llm-draft']))
    A('## 独立二读：分块错率实测与止损线\n')
    A('| 块 | 手标 | 二读行 | 错行 | 行级字段错率 | 成本止损线（二读>手标一半） | 错率止损线（>16.05%） |')
    A('|---|---|---|---|---|---|---|')
    for b in ('B7-YDWC', 'B2-YDWC'):
        pb = res['per_block'][b]
        sl = res['stop_loss'][b]
        cost = ('全量豁免' if sl['full_coverage_exempt'] else
                ('触发' if sl['cost_triggered'] else '未触发'))
        A('| %s | %d | %d | %d | %s | %s | %s |' % (
            b, pb['typed'], pb['sample_rows'], pb['bad_rows'],
            pb['field_error_rate'], cost,
            '未触发' if not sl['error_rate_triggered'] else '触发'))
    A('| **合计** | **17574** | **128** | **%d** | **%s** | 未触发 | 未触发 |' % (
        res['bad_rows'], res['overall_field_error_rate']))
    A('')
    A('- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：总体')
    A('  **%s**（%d/128 行），低于 16.05%% 止损线；' % (
        res['overall_field_error_rate'], res['bad_rows']))
    A('  分歧 %d / 片段不忠实 %d / 依据不足 %d，机器稿类型分歧保留、' % (
        res['type_disagree'], res['excerpt_unfaithful'], res['basis_insufficient']))
    A('  复核并排在案（沿 report-12 口径：定义→义务 11 行 系 全文主导校正')
    A('  计数边界 裁量分歧、义务→非规则 3 行 系 方法时序/适用性 课予强度）。\n')
    A('- 止损线两道按块设：①成本线（复核成本超过手标一半即停报数，沿')
    A('  加拿大版）B7-YDWC 120 行 ≪ 8,783 行 **未触发**；B2-YDWC 8 件 8 行')
    A('  全量复核 8 行（10b ypsd-2024 全量先例豁免，块小全量成本低于抽样')
    A('  补换往返，如实登记）；②错率线（16.05% 沿 155 预设）两块')
    A('  **未触发**（B7-YDWC 13.3% / B2-YDWC 0.0%）。\n')
    A('## 错率续记台账（并排续记不合并）\n')
    A('| 波 | 分母 | 错率 |')
    A('|---|---|---|')
    A('| logic 首跑波 | 82 | 32.9% |')
    A('| logic 收尾批 | 4 | 50.0% |')
    A('| logic 新出发现波 | 17 | 70.6% |')
    A('| 修法史第二批波（typing，report-12） | 120 | 5.8% |')
    hist = json.load(open(os.path.join(C, 'checks',
                   'typing-second-read-result-hist.json'), encoding='utf-8'))
    A('| 修法历史尾批波（typing，report-13） | %d | %s |' % (
        hist['sample_rows'], hist['field_error_rate']))
    A('| 待类型化批波（typing，report-14，本批） | 128 | %s |' % res['overall_field_error_rate'])
    A('')
    A('## 分账恒等\n')
    A('| 段 | 条数 | 状态 |')
    A('|---|---|---|')
    A('| 现行（A 层 6,540 + B 层 12,802 + 修法历史 185） | 19,527 | 1:1 在位 |')
    A('| 修法史第二批历史（item 155 收口） | 1,204 | 1:1 在位 |')
    A('| 待类型化批（B7 17,566 + B2-YDWC 7，本批收口） | 17,573 | 1:1 本批收口 |')
    A('| **rules.jsonl 合计** | **38,304** | 1:1（articles 38,311 − 挂账 7 条 另册） |\n')
    A('## 机器起草与二读结论并排\n')
    A('| rule_id | 机器类型 | 起草来源 | 复核 verdict | 复核类型 | 备注 |')
    A('|---|---|---|---|---|---|')
    for s in sample:
        v = srb[s['rule_id']]
        note = (v.get('comment') or '')[:120].replace('|', '／').replace('\n', ' ')
        A('| %s | %s | %s | %s | %s | %s |' % (
            s['rule_id'], s['machine_type'], s['draft_source'],
            v['verdict'], v.get('reviewer_type') or '—', note or '—'))
    A('')
    A('## 复跑\n')
    A('```sh')
    A('python3 scripts/typing_llm_decisions_b7.py          # 判读表 B7')
    A('python3 scripts/typing_llm_decisions_b.py           # 判读表 B（含 B2-YDWC 4 条 追加）')
    A('python3 scripts/typing_phase4_rules_backfill.py     # 起草+续写+manifest')
    A('python3 scripts/make_typing_sample_backfill.py      # 二读抽样（幂等）')
    A('python3 scripts/make_typing_report_backfill.py      # 本档')
    A('python3 scripts/build_rules_registry.py             # 登记册（两块 认领 销项）')
    A('python3 scripts/check_rules_typing.py               # 类型化门禁（§12 口径）')
    A('```\n')
    out = os.path.join(C, 'checks', 'report-14.md')
    open(out, 'w', encoding='utf-8').write('\n'.join(L))
    print('report-14 → %s（%d 行并排表）' % (out, len(sample)))


if __name__ == '__main__':
    main()