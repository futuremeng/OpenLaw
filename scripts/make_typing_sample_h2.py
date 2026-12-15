#!/usr/bin/env python3
"""修法史第二批独立二读抽样（item 155）。
按文体族分层抽取 120 条规则，附条文全文供复核人在**不看起草推理**的
前提下独立重判（异上下文二读，沿 B 层 150 行机制与 report-11 纪律）。

分族纪律（HIST2 口径）：
- 三文体族按层级划分：H2-LAW 法律历史版本+法律修改决定（ypfl 系 5 件
  274 条）/ H2-REG 行政法规版本+修改决定（ypstl 系 4 件 168 条）/
  H2-RULE 部门规章版本+修改决定（15 件 762 条）；
- 每族保底 15 行，余量按族内条数比例分配；
- 族内先保件覆盖（24 件每件至少 1 行），余量走 件×类型 层内简单随机；
- 类型保底 义务≥25 / 许可≥10 / 定义≥8 / 罚则≥15 / 非规则≥30，
  LLM 起草行 ≥30（不足从池内补换，补不够如实报错）；
- 止损线两道：①按族记成本（族内二读行数 ≤ 该族手标条数的一半，沿
  加拿大版）；②按族记错率（族行级字段错率 > B 层波 10.7% 的 1.5 倍
  即 16.05% 时停该族查因，item 155 任务卡预设）。

产出：
- checks/typing-sample-h2.jsonl      复核输入（rule_id/family/type/excerpt/原文全文）
- checks/typing-sample-h2-meta.json  抽样口径（n、seed、分族计数、止损基数）

用法：python3 scripts/make_typing_sample_h2.py [--n 120] [--seed 20261216]
"""
import json, os, argparse, collections, random, sys

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
FLOORS = {'义务': 25, '许可': 10, '定义': 8, '罚则': 15, '非规则': 30}
FAM_FLOOR = 15
LLM_MIN = 30
# B 层波总体行级字段错率 10.7%（typing-second-read-result-b.json 16/150），
# 1.5 倍 16.05% 为 HIST2 分族止损线（item 155 任务卡预设）。
BWAVE_RATE = 10.7
STOP_RATE = BWAVE_RATE * 1.5

# 文体族：按层级（与 build_rules_registry.HIST2 母法族口径一致）
FAM_OF = {
    'ypfl-1984': 'H2-LAW', 'ypfl-2001': 'H2-LAW', 'ypfl-2013': 'H2-LAW',
    'ypfl-dec-2013': 'H2-LAW', 'ypfl-dec-2015': 'H2-LAW',
    'ypstl-2002-1': 'H2-REG', 'ypstl-2016': 'H2-REG',
    'ypstl-dec-2016': 'H2-REG', 'ypstl-dec-2019': 'H2-REG',
}
FAM_DEFAULT = 'H2-RULE'  # 其余 15 件部门规章


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--n', type=int, default=120)
    ap.add_argument('--seed', type=int, default=20261216)
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    h2 = [r for r in rules
          if r['doc_id'] in ('ypfl-1984', 'ypfl-2001', 'ypfl-2013',
                             'ypfl-dec-2013', 'ypfl-dec-2015',
                             'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016',
                             'ypstl-dec-2019', 'gzjd-2017', 'ypjyxk-2017',
                             'hlwy-2017', 'ypsc-2017', 'ylqxsc-2017',
                             'ylqxjy-2017', 'ypjyxk-2004', 'hlwy-2004',
                             'ypsc-2004', 'ylqxsc-2014', 'ylqxjy-2014',
                             'ypjg-2003', 'ypgsp-2013', 'ypjgjd-2012',
                             'ypgspjd-2016')]
    assert len(h2) == 1204
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a

    rng = random.Random(args.seed)
    typed_per_fam = collections.Counter(FAM_OF.get(r['doc_id'], FAM_DEFAULT)
                                        for r in h2)
    fams = sorted(typed_per_fam)

    # 配额：每族保底 15，余量按族规模比例
    n_target = min(args.n, len(h2))
    quota_fam = {f: min(FAM_FLOOR, typed_per_fam[f]) for f in fams}
    rem = n_target - sum(quota_fam.values())
    while rem > 0:
        exact = {f: typed_per_fam[f] * rem / sum(typed_per_fam.values()) for f in fams}
        for f in sorted(fams, key=lambda f: -(exact[f] - int(exact[f]))):
            if rem <= 0:
                break
            quota_fam[f] += 1
            rem -= 1

    # 族内分层：件×类型；先件覆盖，再层内随机补足
    strata = collections.defaultdict(list)
    for r in h2:
        strata[(FAM_OF.get(r['doc_id'], FAM_DEFAULT), r['doc_id'], r['type'])].append(r)
    sample, seen_ids = [], set()

    def take(pred_pool, k):
        got = 0
        for r in pred_pool:
            if got >= k:
                break
            if r['rule_id'] in seen_ids:
                continue
            seen_ids.add(r['rule_id'])
            sample.append(r)
            got += 1
        return got

    for fam in fams:
        q = quota_fam[fam]
        fam_rules = [r for r in h2 if FAM_OF.get(r['doc_id'], FAM_DEFAULT) == fam]
        by_doc = collections.defaultdict(list)
        for r in fam_rules:
            by_doc[r['doc_id']].append(r)
        pool = []
        for did in sorted(by_doc):
            big = max(by_doc[did], key=lambda r: r['rule_id'])
            pool.append(big)
        take(pool, q)
        rng.shuffle(fam_rules)
        take(fam_rules, q)

    # 类型保底（小层被比例分配抹零的兜底）
    def type_counts():
        return collections.Counter(r['type'] for r in sample)
    for typ, floor in FLOORS.items():
        while type_counts()[typ] < floor:
            cand = [r for r in h2 if r['type'] == typ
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
        cand = [i for i, r in enumerate(sample) if r['type'] == donor
                and cnt[donor] > FLOORS[donor]]
        if not cand:
            break
        i = rng.choice(cand)
        seen_ids.discard(sample[i]['rule_id'])
        sample.pop(i)

    # LLM 起草行 ≥30 补换
    llm_rows = sum(1 for r in sample if r['draft_source'] == 'llm-draft')
    attempts = 0
    while llm_rows < LLM_MIN and attempts < 8000:
        attempts += 1
        pool = [r for r in h2 if r['draft_source'] == 'llm-draft'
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
    out = os.path.join(C, 'checks', 'typing-sample-h2.jsonl')
    with open(out, 'w', encoding='utf-8') as f:
        for r in sample:
            a = arts[r['art_id']]
            f.write(json.dumps({
                'rule_id': r['rule_id'],
                'art_id': r['art_id'],
                'family': FAM_OF.get(r['doc_id'], FAM_DEFAULT),
                'doc': docs[r['doc_id']]['title'],
                'article_no': r['article_no'],
                'machine_type': r['type'],
                'machine_excerpt': r['excerpt'],
                'draft_source': r['draft_source'],
                'draft_basis': r['draft_basis'],
                'article_text': a['text'],
            }, ensure_ascii=False) + '\n')

    meta = {
        'n': len(sample), 'seed': args.seed, 'universe': len(h2),
        'by_family': {f: {'typed': typed_per_fam[f], 'sample': sum(
            1 for r in sample if FAM_OF.get(r['doc_id'], FAM_DEFAULT) == f)}
            for f in fams},
        'by_type': dict(collections.Counter(r['type'] for r in sample)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in sample)),
        'docs_covered': len({r['doc_id'] for r in sample}),
        'strata': len(strata),
        'stop_loss_per_family': {f: {
            'second_read_rows': sum(1 for r in sample
                                    if FAM_OF.get(r['doc_id'], FAM_DEFAULT) == f),
            'half_manual': typed_per_fam[f] // 2,
            'triggered_cost': sum(1 for r in sample
                                  if FAM_OF.get(r['doc_id'], FAM_DEFAULT) == f)
                              > typed_per_fam[f] // 2,
        } for f in fams},
        'stop_loss_error_rate': {
            'basis': 'B 层波总体 10.7%（16/150）',
            'threshold_pct': STOP_RATE,
            'rule': '族行级字段错率 > %.2f%% 即停该族查因（任务卡预设）' % STOP_RATE},
        'floors': FLOORS, 'llm_min': LLM_MIN,
    }
    json.dump(meta, open(os.path.join(C, 'checks', 'typing-sample-h2-meta.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('修法史第二批抽样 %d 条（覆盖 %d 件 / %d 层）→ checks/typing-sample-h2.jsonl' % (
        meta['n'], meta['docs_covered'], meta['strata']))
    print('by_family=%s' % {f: v['sample'] for f, v in meta['by_family'].items()})
    print('by_type=%s draft_source=%s' % (meta['by_type'], meta['draft_source']))


if __name__ == '__main__':
    main()
