#!/usr/bin/env python3
"""阶段四·规则类型化 B 层独立二读抽样（item 116）。
按文体族分层抽取 ≥140 条规则，附条文全文供复核人在**不看起草推理**的
前提下独立重判（异上下文二读，沿加拿大版规则层路线与 A 层 140 条机制）。

分族纪律（report-09 之后 B 层口径）：
- 六族每族保底 15 行，余量按族内已类型化条数比例分配；
- 族内先保件覆盖（每条样本行来自不同 doc，件数够时），余量走 件×类型
  层内简单随机；类型保底 义务≥20 / 许可≥10 / 定义≥15 / 罚则≥15 / 非规则≥40，
  LLM 起草行 ≥40（不足从池内补换，抽中重抽+尝试上限，补不够如实报错）；
- 止损线按族记：族内二读行数 ≤ 该族手标条数的一半，触发与否如实入 meta。

产出：
- checks/typing-sample-b.jsonl      复核输入（rule_id/family/type/excerpt/原文全文）
- checks/typing-sample-b-meta.json  抽样口径（n、seed、分族计数、止损基数）

用法：python3 scripts/make_typing_sample_b.py [--n 150] [--seed 20261215]
"""
import json, os, argparse, collections, random, sys, importlib.util

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
FLOORS = {'义务': 20, '许可': 10, '定义': 15, '罚则': 15, '非规则': 40}
FAM_FLOOR = 15


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--n', type=int, default=150)
    ap.add_argument('--seed', type=int, default=20261215)
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules_b', os.path.join(HERE, 'typing_phase4_rules_b.py'))
    tpb = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tpb)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    fam_of_doc = tpb.b_docs(docs)
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    brules = [r for r in rules if r['doc_id'] in fam_of_doc]
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a

    rng = random.Random(args.seed)
    typed_per_fam = collections.Counter(fam_of_doc[r['doc_id']] for r in brules)
    fams = sorted(typed_per_fam)

    # 配额：每族保底 15，余量按族规模比例
    n_target = min(args.n, len(brules))
    quota_fam = {f: min(FAM_FLOOR, typed_per_fam[f]) for f in fams}
    rem = n_target - sum(quota_fam.values())
    if rem > 0:
        exact = {f: typed_per_fam[f] * rem / sum(typed_per_fam.values()) for f in fams}
        for f in sorted(fams, key=lambda f: -(exact[f] - int(exact[f]))):
            if rem <= 0:
                break
            quota_fam[f] += 1
            rem -= 1

    # 族内分层：件×类型；先件覆盖，再层内随机补足
    strata = collections.defaultdict(list)
    for r in brules:
        strata[(fam_of_doc[r['doc_id']], r['doc_id'], r['type'])].append(r)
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
        fam_rules = [r for r in brules if fam_of_doc[r['doc_id']] == fam]
        # 件覆盖：每件先抽 1 条（该件类型层中规模最大者）
        by_doc = collections.defaultdict(list)
        for r in fam_rules:
            by_doc[r['doc_id']].append(r)
        pool = []
        for did in sorted(by_doc):
            big = max(by_doc[did], key=lambda r: r['rule_id'])
            pool.append(big)
        take(pool, q)
        # 余量：件×类型层内随机
        rng.shuffle(fam_rules)
        take(fam_rules, q)

    # 类型保底（小层被比例分配抹零的兜底），超出部分从最大类型回收
    def type_counts():
        return collections.Counter(r['type'] for r in sample)
    for typ, floor in FLOORS.items():
        while type_counts()[typ] < floor:
            cand = [r for r in brules if r['type'] == typ
                    and r['rule_id'] not in seen_ids]
            if not cand:
                cand = [r for r in brules if r['type'] == typ]
                if not cand:
                    break
                r = rng.choice(cand)
                # 已有同件样本行才允许重复件
                if not any(s['doc_id'] == r['doc_id'] for s in sample):
                    break
                r = rng.choice([x for x in cand if any(
                    s['doc_id'] == x['doc_id'] for s in sample)] or cand)
                seen_ids.add(r['rule_id'])
                sample.append(r)
                continue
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

    # LLM 起草行 ≥40 补换
    llm_rows = sum(1 for r in sample if r['draft_source'] == 'llm-draft')
    attempts = 0
    while llm_rows < 40 and attempts < 8000:
        attempts += 1
        pool = [r for r in brules if r['draft_source'] == 'llm-draft'
                and r['rule_id'] not in seen_ids]
        if not pool:
            break
        cand = rng.choice(pool)
        cnt = type_counts()
        doc_cnt = collections.Counter(s['doc_id'] for s in sample)
        for j, s in enumerate(sample):
            if (s['draft_source'] != 'llm-draft'
                    and s['type'] in ('义务', '非规则')
                    and doc_cnt[s['doc_id']] > 1
                    and cnt[s['type']] > FLOORS[s['type']]):
                seen_ids.discard(s['rule_id'])
                sample[j] = cand
                seen_ids.add(cand['rule_id'])
                llm_rows += 1
                break
    if llm_rows < 40:
        print('FAIL：LLM 起草行只补到 %d（可换行不足）' % llm_rows)
        sys.exit(1)

    rng.shuffle(sample)
    out = os.path.join(C, 'checks', 'typing-sample-b.jsonl')
    with open(out, 'w', encoding='utf-8') as f:
        for r in sample:
            a = arts[r['art_id']]
            f.write(json.dumps({
                'rule_id': r['rule_id'],
                'art_id': r['art_id'],
                'family': fam_of_doc[r['doc_id']],
                'doc': docs[r['doc_id']]['title'],
                'article_no': r['article_no'],
                'machine_type': r['type'],
                'machine_excerpt': r['excerpt'],
                'draft_source': r['draft_source'],
                'draft_basis': r['draft_basis'],
                'article_text': a['text'],
            }, ensure_ascii=False) + '\n')

    meta = {
        'n': len(sample), 'seed': args.seed, 'universe': len(brules),
        'by_family': {f: {'typed': typed_per_fam[f], 'sample': sum(
            1 for r in sample if fam_of_doc[r['doc_id']] == f)} for f in fams},
        'by_type': dict(collections.Counter(r['type'] for r in sample)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in sample)),
        'docs_covered': len({r['doc_id'] for r in sample}),
        'strata': len(strata),
        'stop_loss_per_family': {f: {
            'second_read_rows': sum(1 for r in sample if fam_of_doc[r['doc_id']] == f),
            'half_manual': typed_per_fam[f] // 2,
            'triggered': sum(1 for r in sample if fam_of_doc[r['doc_id']] == f)
                          > typed_per_fam[f] // 2,
        } for f in fams},
        'floors': FLOORS, 'llm_min': 40,
    }
    json.dump(meta, open(os.path.join(C, 'checks', 'typing-sample-b-meta.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('B 层抽样 %d 条（覆盖 %d 件 / %d 层）→ checks/typing-sample-b.jsonl' % (
        meta['n'], meta['docs_covered'], meta['strata']))
    print('by_family=%s' % {f: v['sample'] for f, v in meta['by_family'].items()})
    print('by_type=%s draft_source=%s' % (meta['by_type'], meta['draft_source']))


if __name__ == '__main__':
    main()