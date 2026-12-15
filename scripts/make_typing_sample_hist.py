#!/usr/bin/env python3
"""修法历史（尾批）独立二读抽样（item 176）。

对登记册 3 块 unclaimed 的修法历史（item 116 尾批：ypfl-2015 104 条 /
ypstl-2024 80 条 / ypsd-2024 1 条，共 185 条）按 件×类型 条文分层
抽取 44 条，附条文全文供复核人在**不看起草推理**的前提下独立重判
（异上下文二读，沿 H2 155 波 120 行机制与 report-12 纪律）。

分层纪律（HIST 口径）：
- 三件按层级即三文体族：HIST-LAW 法律历史版本（ypfl-2015 104 条）/
  HIST-REG 行政法规历史版本（ypstl-2024 80 条）/
  HIST-RULE 部门规章修改决定（ypsd-2024 1 条，全量复抄 1 行）；
- 件配额按件内条数比例（44 = 24 + 19 + 1，最大余数法），ypsd-2024
  仅 1 条走全量；
- 件内 件×类型 层简单随机（seed 可复现）；
- 类型保底：义务≥12 / 许可≥2 / 定义≥1 / 罚则≥7 / 非规则≥5
  （按 185 条总体 113/9/4/38/21 等比缩至 44 行取整），
  LLM 起草行 ≥8（总体 30 条，不足从池内补换）；
- 止损线两道：①按块记成本（块内二读行数 ≤ 该块手标条数的一半，
  沿加拿大版；ypsd-2024 全量 1 行如实记「全量复读」）；
  ②按块记错率（> B 层波 10.7% 的 1.5 倍即 16.05% 停该件查因，
  沿 155 波任务卡预设）。

产出：
- checks/typing-sample-hist.jsonl      复核输入（rule_id/family/type/excerpt/原文全文）
- checks/typing-sample-hist-meta.json  抽样口径（n、seed、分件计数、止损基数）

用法：python3 scripts/make_typing_sample_hist.py [--n 44] [--seed 20261217]
"""
import json, os, argparse, collections, random, sys

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
FLOORS = {'义务': 12, '许可': 2, '定义': 1, '罚则': 7, '非规则': 5}
LLM_MIN = 8
# B 层波总体行级字段错率 10.7%（typing-second-read-result-b.json 16/150），
# 1.5 倍 16.05% 为止损线（沿 155 波任务卡预设，分母同口径）。
BWAVE_RATE = 10.7
STOP_RATE = BWAVE_RATE * 1.5

# 文体族：修法历史 3 件按层级划分（沿 H2 三文体族口径）
FAM_OF = {
    'ypfl-2015': 'HIST-LAW',   # 法律历史版本（2015 修正版沿 2019 母法文体）
    'ypstl-2024': 'HIST-REG',  # 行政法规历史版本（2024 修订版）
    'ypsd-2024': 'HIST-RULE',  # 部门规章修改决定（ypfl 修改决定）
}
HIST_IDS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--n', type=int, default=44)
    ap.add_argument('--seed', type=int, default=20261217)
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    hist = [r for r in rules if r['doc_id'] in HIST_IDS]
    assert len(hist) == 185, len(hist)
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a

    rng = random.Random(args.seed)
    typed_per_doc = collections.Counter(r['doc_id'] for r in hist)

    # 件配额：最大余数法按件内条数比例；ypsd-2024 全量 1 行保底
    n_target = min(args.n, len(hist))
    raw = {d: typed_per_doc[d] * n_target / len(hist) for d in HIST_IDS}
    quota = {d: int(raw[d]) for d in HIST_IDS}
    quota['ypsd-2024'] = min(1, typed_per_doc['ypsd-2024'])
    rem = n_target - sum(quota.values())
    order = sorted((d for d in HIST_IDS if d != 'ypsd-2024'),
                   key=lambda d: -(raw[d] - int(raw[d])))
    i = 0
    while rem > 0:
        quota[order[i % len(order)]] += 1
        rem -= 1
        i += 1

    sample, seen_ids = [], set()

    def take(pool, k):
        got = 0
        for r in pool:
            if got >= k:
                break
            if r['rule_id'] in seen_ids:
                continue
            seen_ids.add(r['rule_id'])
            sample.append(r)
            got += 1
        return got

    # 件内 件×类型 分层简单随机
    for did in HIST_IDS:
        doc_rules = [r for r in hist if r['doc_id'] == did]
        rng.shuffle(doc_rules)
        got = take(doc_rules, quota[did])
        if got < quota[did]:
            print('FAIL：%s 池不足（%d < %d）' % (did, got, quota[did]))
            sys.exit(1)

    # 类型保底（小层被随机抹零的兜底）
    def type_counts():
        return collections.Counter(r['type'] for r in sample)
    for typ, floor in FLOORS.items():
        while type_counts()[typ] < floor:
            cand = [r for r in hist if r['type'] == typ
                    and r['rule_id'] not in seen_ids]
            if not cand:
                break
            r = rng.choice(cand)
            seen_ids.add(r['rule_id'])
            sample.append(r)
    # 回收：超出 n 的行从最大类型配额中减（保类型保底）
    while len(sample) > n_target:
        cnt = type_counts()
        donor = max(FLOORS, key=lambda t: cnt[t] - FLOORS[t])
        cand = [idx for idx, r in enumerate(sample) if r['type'] == donor
                and cnt[donor] > FLOORS[donor]]
        if not cand:
            break
        idx = rng.choice(cand)
        seen_ids.discard(sample[idx]['rule_id'])
        sample.pop(idx)

    # LLM 起草行 ≥8 补换
    llm_rows = sum(1 for r in sample if r['draft_source'] == 'llm-draft')
    attempts = 0
    while llm_rows < LLM_MIN and attempts < 8000:
        attempts += 1
        pool = [r for r in hist if r['draft_source'] == 'llm-draft'
                and r['rule_id'] not in seen_ids]
        if not pool:
            break
        cand = rng.choice(pool)
        cnt = type_counts()
        for j, s in enumerate(sample):
            if (s['draft_source'] != 'llm-draft'
                    and s['type'] in ('义务', '非规则')
                    and cnt[s['type']] > FLOORS[s['type']]):
                seen_ids.discard(s['rule_id'])
                sample[j] = cand
                seen_ids.add(cand['rule_id'])
                llm_rows += 1
                break
    if llm_rows < LLM_MIN:
        print('FAIL：LLM 起草行只补到 %d（可换行不足）' % llm_rows)
        sys.exit(1)

    rng.shuffle(sample)
    out = os.path.join(C, 'checks', 'typing-sample-hist.jsonl')
    with open(out, 'w', encoding='utf-8') as f:
        for r in sample:
            a = arts[r['art_id']]
            f.write(json.dumps({
                'rule_id': r['rule_id'],
                'art_id': r['art_id'],
                'family': FAM_OF[r['doc_id']],
                'doc': docs[r['doc_id']]['title'],
                'article_no': r['article_no'],
                'machine_type': r['type'],
                'machine_excerpt': r['excerpt'],
                'draft_source': r['draft_source'],
                'draft_basis': r['draft_basis'],
                'article_text': a['text'],
            }, ensure_ascii=False) + '\n')

    meta = {
        'n': len(sample), 'seed': args.seed, 'universe': len(hist),
        'item': 176, 'basis': 'item 116 尾批修法历史 3 件 185 条',
        'by_family': {f: {'typed': sum(typed_per_doc[d] for d in HIST_IDS
                                        if FAM_OF[d] == f),
                          'sample': sum(1 for r in sample
                                        if FAM_OF[r['doc_id']] == f)}
                      for f in ('HIST-LAW', 'HIST-REG', 'HIST-RULE')},
        'by_doc': {d: {'typed': typed_per_doc[d],
                       'sample': sum(1 for r in sample if r['doc_id'] == d)}
                   for d in HIST_IDS},
        'by_type': dict(collections.Counter(r['type'] for r in sample)),
        'draft_source': dict(collections.Counter(r['draft_source']
                                                 for r in sample)),
        'docs_covered': len({r['doc_id'] for r in sample}),
        'strata': len({(r['doc_id'], r['type']) for r in hist}),
        'stop_loss_per_block': {d: {
            'second_read_rows': sum(1 for r in sample if r['doc_id'] == d),
            'half_manual': typed_per_doc[d] / 2,
            'note': ('全量复读（1 条，无削减空间，如实记）'
                     if typed_per_doc[d] == 1 else None),
            'triggered_cost': sum(1 for r in sample if r['doc_id'] == d)
                              > typed_per_doc[d] / 2,
        } for d in HIST_IDS},
        'stop_loss_error_rate': {
            'basis': 'B 层波总体 10.7%（16/150）',
            'threshold_pct': STOP_RATE,
            'rule': '件行级字段错率 > 16.05% 即停该件查因（沿 155 波预设）'},
        'floors': FLOORS, 'llm_min': LLM_MIN,
    }
    json.dump(meta, open(os.path.join(C, 'checks', 'typing-sample-hist-meta.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('修法历史（尾批）抽样 %d 条（覆盖 %d 件 / %d 层）→ checks/typing-sample-hist.jsonl'
          % (meta['n'], meta['docs_covered'], meta['strata']))
    print('by_doc=%s' % {d: v['sample'] for d, v in meta['by_doc'].items()})
    print('by_type=%s draft_source=%s' % (meta['by_type'], meta['draft_source']))


if __name__ == '__main__':
    main()