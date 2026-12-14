#!/usr/bin/env python3
"""阶段四·规则类型化：独立二读抽样。
从 rules.jsonl 按 件×类型 分层抽取固定数量规则，附条文全文供复核人在
**不看起草推理**的前提下独立重判（异上下文二读，加拿大版规则层路线）。

产出：
- checks/typing-sample.jsonl      复核输入（rule_id/type/excerpt/原文全文）
- checks/typing-sample-meta.json  抽样口径（n、seed、分层计数、止损线基数）

用法：python3 scripts/make_typing_sample.py [--n 140] [--seed 20261214]
"""
import json, os, argparse, collections, random

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--n', type=int, default=140)
    ap.add_argument('--seed', type=int, default=20261214)
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')]
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a

    # 分层：doc_id × type；层内简单随机；再按 llm-draft 占比补足 LLM 起草行 ≥40
    rng = random.Random(args.seed)
    strata = collections.defaultdict(list)
    for r in rules:
        strata[(r['doc_id'], r['type'])].append(r)
    keys = sorted(strata)

    # 配额：按层规模比例分配（无每层下限——层数可超 n），余数按小数部分轮询
    n_total = len(rules)
    n_target = min(args.n, n_total)
    exact = {k: len(strata[k]) * n_target / n_total for k in strata}
    quota = {k: int(exact[k]) for k in exact}
    # 每件保底 1 条（取该件规模最大的层的配额抬到 1），剩余按小数轮询。
    # item 101 扩量后 A 层 89 件（每件保底 2 条需 178 行 > n=140，改每件 1 条，
    # 89 件全覆盖仍成立）。
    per_doc = collections.defaultdict(list)
    for k in keys:
        per_doc[k[0]].append(k)
    for did in sorted(per_doc):
        for k in sorted(per_doc[did], key=lambda k: -len(strata[k]))[:1]:
            if quota[k] < 1:
                quota[k] = 1
    rem = args.n - sum(quota.values())
    for k in sorted(exact, key=lambda k: -(exact[k] - int(exact[k]))):
        if rem <= 0:
            break
        if quota[k] < len(strata[k]):
            quota[k] += 1
            rem -= 1
    # 类型保底：四类型+非规则各 ≥ 10 条（小层被比例分配抹零的兜底），
    # 超出部分从最大类型（义务）的配额中回收，保持总数 ≤ args.n
    by_type_q = collections.Counter()
    for k, q in quota.items():
        by_type_q[k[1]] += q
    for typ in ('义务', '许可', '定义', '罚则', '非规则'):
        while by_type_q[typ] < 10:
            cand = [k for k in keys if k[1] == typ
                    and quota[k] < len(strata[k])]
            if not cand:
                break
            k = max(cand, key=lambda k: len(strata[k]))
            quota[k] += 1
            by_type_q[typ] += 1
            by_type_q[k[1]] = sum(q for kk, q in quota.items() if kk[1] == k[1])
    donor = max(('义务', '非规则'), key=lambda t: by_type_q[t])
    while sum(quota.values()) > args.n and by_type_q[donor] > 10:
        cand = [k for k in keys if k[1] == donor and quota[k] > 1]
        if not cand:
            break
        k = max(cand, key=lambda k: quota[k])
        quota[k] -= 1
        by_type_q[donor] -= 1
    n_target = sum(quota.values())

    sample = []
    for k in keys:
        pool = strata[k]
        take = rng.sample(pool, min(quota[k], len(pool)))
        for r in take:
            a = arts[r['art_id']]
            sample.append({
                'rule_id': r['rule_id'],
                'art_id': r['art_id'],
                'doc': docs[r['doc_id']]['title'],
                'article_no': r['article_no'],
                'machine_type': r['type'],
                'machine_excerpt': r['excerpt'],
                'draft_source': r['draft_source'],
                'draft_basis': r['draft_basis'],
                'article_text': a['text'],
            })
    rng.shuffle(sample)

    # LLM 起草行占比不足则从池内补换。item 101 修复：原结构把 else 挂在
    # 「候选已在样本内」分支上，抽中在样本内的候选即放弃补换（新宇宙下
    # 首发抽中即卡在 21 行）；改为抽中重抽＋尝试上限，并在补换不够时
    # 如实报错退出。
    llm_rows = sum(1 for s in sample if s['draft_source'] == 'llm-draft')
    attempts = 0
    while llm_rows < 40 and attempts < 5000:
        attempts += 1
        pool = [r for r in rules if r['draft_source'] == 'llm-draft']
        cand = rng.choice(pool)
        if any(s['rule_id'] == cand['rule_id'] for s in sample):
            continue  # 候选已在样本内：重抽
        # 找一条非 llm 行替换（保类型保底配额；item 101 加护：被换行
        # 所在件仍须有其余样本行、被换类型仍 ≥ 11，防补换打掉 89 件
        # 覆盖或类型保底）
        doc_cnt = collections.Counter(
            s['art_id'].split('#')[0] for s in sample)
        typ_cnt = collections.Counter(s['machine_type'] for s in sample)
        for j, s in enumerate(sample):
            if (s['draft_source'] != 'llm-draft'
                    and s['machine_type'] in ('义务', '非规则')
                    and doc_cnt[s['art_id'].split('#')[0]] > 1
                    and typ_cnt[s['machine_type']] > 10):
                a = arts[cand['art_id']]
                sample[j] = {
                    'rule_id': cand['rule_id'], 'art_id': cand['art_id'],
                    'doc': docs[cand['doc_id']]['title'],
                    'article_no': cand['article_no'],
                    'machine_type': cand['type'],
                    'machine_excerpt': cand['excerpt'],
                    'draft_source': cand['draft_source'],
                    'draft_basis': cand['draft_basis'],
                    'article_text': a['text'],
                }
                llm_rows += 1
                break
    if llm_rows < 40:
        import sys
        print('FAIL：LLM 起草行只补到 %d（可换行不足）' % llm_rows)
        sys.exit(1)

    out = os.path.join(C, 'checks', 'typing-sample.jsonl')
    with open(out, 'w', encoding='utf-8') as f:
        for s in sample:
            f.write(json.dumps(s, ensure_ascii=False) + '\n')

    meta = {
        'n': len(sample), 'seed': args.seed,
        'universe': n_total,
        'strata': len(keys),
        'by_type': dict(collections.Counter(s['machine_type'] for s in sample)),
        'draft_source': dict(collections.Counter(s['draft_source'] for s in sample)),
        'docs_covered': len({s['art_id'].split('#')[0] for s in sample}),
        'stop_loss_basis': {
            'manual_label_rows': n_total,
            'half_manual': n_total // 2,
            'second_read_rows': len(sample),
        },
    }
    json.dump(meta, open(os.path.join(C, 'checks', 'typing-sample-meta.json'), 'w',
                        encoding='utf-8'), ensure_ascii=False, indent=1)
    print('抽样 %d 条（覆盖 %d 件 / %d 层）→ checks/typing-sample.jsonl' % (
        len(sample), meta['docs_covered'], meta['strata']))
    print('by_type=%s draft_source=%s' % (meta['by_type'], meta['draft_source']))


if __name__ == '__main__':
    main()