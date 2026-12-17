#!/usr/bin/env python3
"""待类型化批独立二读抽样（item 247）。
按块分层抽取 128 条规则（B7-YDWC 120 行 + B2-YDWC 8 件 全量 8 行），
附条文全文供复核人在**不看起草推理**的前提下独立重判（异上下文二读，
沿 H2 120 行机制与 report-12 纪律）。

分块纪律（待类型化批口径）：
- 两块：B7-YDWC 药典 12 件 17,566 条 / B2-YDWC 药典委公告 8 件 8 条；
- B7-YDWC 分层抽样 120 行：块内先保件覆盖（12 件每件至少 1 行），余量走
  件×类型 层内简单随机；
- B2-YDWC 全量复核 8 行（10b ypsd-2024 全量先例：块小全量成本低于
  抽样+补换往返；成本止损线对全量块豁免，按 typed/2 只对抽样块设）；
- 类型保底 义务≥60 / 定义≥25 / 非规则≥25；许可 0 如实不设底（修一轮
  后 药典 无授予语境：二读 5 行 4 误中 1 改判义务，许可模式 不入
  B7 族，见 typing_phase4_rules_b 注释）；罚则 0 同理（药典无罚则章）；
  LLM 起草行 ≥15（不足从池内补换）；
- 止损线两道：①按块记成本（抽样块 二读行数 ≤ 该块手标条数的一半）；
  ②按块记错率（块行级字段错率 > 16.05% 即停该块查因，沿 155 任务卡
  预设——B 层波 10.7% 的 1.5 倍）。

产出：
- checks/typing-sample-backfill.jsonl      复核输入
- checks/typing-sample-backfill-meta.json  抽样口径（n、seed、分块计数、止损基数）

用法：python3 scripts/make_typing_sample_backfill.py [--n 120] [--seed 20261224]
"""
import json, os, argparse, collections, random, sys

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
FLOORS = {'义务': 60, '定义': 25, '非规则': 25}
# 许可/罚则 0 如实不设底（药典 无授予语境与罚则章，修一轮后 typed 0）
LLM_MIN = 15
BWAVE_RATE = 10.7
STOP_RATE = BWAVE_RATE * 1.5


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--n', type=int, default=120)
    ap.add_argument('--seed', type=int, default=20261224)
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a

    def block_of(doc_id):
        if docs[doc_id]['level'] == '药典':
            return 'B7-YDWC'
        if doc_id.startswith('tz-ydwc-'):
            return 'B2-YDWC'
        return None

    batch = [r for r in rules if block_of(r['doc_id']) in ('B7-YDWC', 'B2-YDWC')]
    # 17,574 = 待类型化 17,573 + tz-ydwc-01 已起草 1 条（178 批 随 B2 族
    # 口径在案）；B2-YDWC 块 全量复核 8 行含该条
    assert len(batch) == 17574, '待类型化批应 17,574 条（含 tz-ydwc-01 已起草 1 条），实为 %d' % len(batch)

    rng = random.Random(args.seed)
    typed_per_block = collections.Counter(block_of(r['doc_id']) for r in batch)
    sample, seen = [], set()

    # —— B2-YDWC 全量 8 行 ——
    tz_rules = sorted((r for r in batch if block_of(r['doc_id']) == 'B2-YDWC'),
                      key=lambda r: r['rule_id'])
    assert len(tz_rules) == 8
    sample.extend(tz_rules)
    seen.update(r['rule_id'] for r in tz_rules)

    # —— B7-YDWC 分层抽样（配额仅对 B7 计，tz 8 行不占配额）——
    q = min(args.n, typed_per_block['B7-YDWC'])
    b7_rules = [r for r in batch if block_of(r['doc_id']) == 'B7-YDWC'
                and r['rule_id'] not in seen]
    by_doc = collections.defaultdict(list)
    for r in b7_rules:
        by_doc[r['doc_id']].append(r)
    assert len(by_doc) == 12

    def n_have(pred):
        return sum(1 for r in sample if pred(r))

    # 先保件覆盖：每件取一条（件内随机）
    for did in sorted(by_doc):
        pool = [r for r in by_doc[did] if r['rule_id'] not in seen]
        rng.shuffle(pool)
        if pool:
            sample.append(pool[0])
            seen.add(pool[0]['rule_id'])

    # 类型保底与 LLM 保底：从池内补（配额封顶 q）
    def fill(type_want=None, src_want=None, until=None):
        added = 0
        pool = [r for r in b7_rules
                if r['rule_id'] not in seen
                and (type_want is None or r['type'] == type_want)
                and (src_want is None or r['draft_source'] == src_want)]
        rng.shuffle(pool)
        for r in pool:
            if len(sample) - len(tz_rules) >= q:
                break
            if type_want is not None and \
                    n_have(lambda r, t=type_want: r['type'] == t) \
                    >= FLOORS.get(type_want, 0):
                break
            sample.append(r)
            seen.add(r['rule_id'])
            added += 1
        return added

    for t in ('义务', '定义', '非规则'):
        while n_have(lambda r, t=t: r['type'] == t) < FLOORS[t] \
                and len(sample) - len(tz_rules) < q:
            if not fill(type_want=t):
                break
    have_llm = n_have(lambda r: r['draft_source'] == 'llm-draft')
    while have_llm < LLM_MIN and len(sample) - len(tz_rules) < q:
        if not fill(src_want='llm-draft'):
            break
        have_llm += 1
    # 余量随机补足到配额（义务主导如实随总体，少量定义/非规则 补采）
    while len(sample) - len(tz_rules) < q:
        if not fill():
            break

    sample.sort(key=lambda r: r['rule_id'])
    # 复核输入行（行序键控：复核人按行序回判，不看起草推理）
    out_path = os.path.join(C, 'checks', 'typing-sample-backfill.jsonl')
    with open(out_path, 'w', encoding='utf-8') as f:
        for r in sample:
            a = arts[r['art_id']]
            f.write(json.dumps({
                'rule_id': r['rule_id'], 'art_id': r['art_id'],
                'family': block_of(r['doc_id']), 'doc': docs[r['doc_id']]['title'],
                'article_no': r['article_no'], 'machine_type': r['type'],
                'machine_excerpt': r['excerpt'], 'draft_source': r['draft_source'],
                'draft_basis': r['draft_basis'], 'article_text': a['text'],
            }, ensure_ascii=False) + '\n')

    typed_per_fam = collections.Counter(block_of(r['doc_id']) for r in batch)
    s_block = collections.Counter(block_of(r['doc_id']) for r in sample)
    meta = {
        'n': len(sample), 'seed': args.seed, 'universe': len(batch),
        'by_block': {b: {'typed': typed_per_fam[b], 'sample': s_block[b],
                         'full': b == 'B2-YDWC'} for b in sorted(typed_per_fam)},
        'by_type': dict(collections.Counter(r['type'] for r in sample)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in sample)),
        'docs_covered': len({r['doc_id'] for r in sample}),
        'stop_loss_per_block': {
            b: {'second_read_rows': s_block[b],
                'half_manual': typed_per_fam[b] // 2,
                'full_coverage_exempt': b == 'B2-YDWC',
                'triggered_cost': (False if b == 'B2-YDWC'
                                   else s_block[b] > typed_per_fam[b] // 2)}
            for b in sorted(typed_per_fam)},
        'stop_loss_error_rate': {
            'basis': 'B 层波总体 10.7%（16/150）',
            'threshold_pct': STOP_RATE,
            'rule': '块行级字段错率 > 16.05% 即停该块查因（沿 155 预设）'},
        'floors': FLOORS, 'llm_min': LLM_MIN,
    }
    json.dump(meta, open(os.path.join(C, 'checks',
                'typing-sample-backfill-meta.json'), 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('二读抽样 %d 行（B7-YDWC %d / B2-YDWC 全量 %d，%d 件覆盖）→ %s' % (
        len(sample), s_block['B7-YDWC'], s_block['B2-YDWC'],
        meta['docs_covered'], out_path))
    print('类型 %s / 起草 %s' % (meta['by_type'], meta['draft_source']))
    for b in sorted(typed_per_fam):
        sl = meta['stop_loss_per_block'][b]
        print('止损线 %s：%d 行 vs 半量 %d → %s%s' % (
            b, sl['second_read_rows'], sl['half_manual'],
            '触发' if sl['triggered_cost'] else '未触发',
            '（全量豁免）' if sl['full_coverage_exempt'] else ''))


if __name__ == '__main__':
    main()