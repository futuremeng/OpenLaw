#!/usr/bin/env python3
"""阶段四·规则类型化 修法历史 3 件（item 116 尾批）：ypfl-2015 / ypstl-2024 /
ypsd-2024 共 185 条 1:1 类型化，全语料 19,527 条收口。

纪律沿 A 层（typing_phase4_rules.py 的模式/裁决/取证函数直接复用）：
历史版本件文体沿其母法族——ypfl-2015 沿 ypfl-2019（法律）、
ypstl-2024 沿 ypstl-2002（行政法规）、ypsd-2024 为修改废止决定（正文
主导功能，附件改条文混入信号在 LLM 判读表里显式覆写）。

- 模式裁决：A 层 段级信号 + 首段主导（复用 adjudicate）；
- LLM 判读：无信号 29 条 + 覆写 1 条，逐条登记理由（母法同承的注明
  沿哪条母法条），写 checks/typing-llm-drafts-hist.jsonl；
- rules.jsonl 续写不重写：剔这 3 件旧行、保留其余、追加 185 条；
- manifest：新增 phase4_typing_hist 段 + 全语料 1:1 声明 19,527 条，
  并 resync phase4_typing / phase4_typing_b 的 rules.jsonl 恒等式。

用法：
  python3 scripts/typing_phase4_rules_hist.py --measure
  python3 scripts/typing_phase4_rules_hist.py --dump-untyped
  python3 scripts/typing_phase4_rules_hist.py            # 起草+更新 manifest
"""
import json, os, sys, hashlib, collections, importlib.util, argparse

HERE = os.path.dirname(os.path.abspath(__file__))
HIST_IDS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
TYPES = ('义务', '许可', '定义', '罚则')
NONRULE = '非规则'


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def load_a_module():
    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules', os.path.join(HERE, 'typing_phase4_rules.py'))
    tp = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tp)
    return tp


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--measure', action='store_true')
    ap.add_argument('--dump-untyped', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    tp = load_a_module()

    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'),
                                        encoding='utf-8')]
    hist = [a for a in arts if a['doc_id'] in HIST_IDS]
    assert len(hist) == 185, '修法历史件应为 185 条，实为 %d' % len(hist)

    llm = {}
    llm_path = os.path.join(C, 'checks', 'typing-llm-drafts-hist.jsonl')
    if os.path.exists(llm_path):
        for l in open(llm_path, encoding='utf-8'):
            r = json.loads(l)
            llm[r['art_id']] = r

    def draft(a):
        """LLM 判读表优先（可覆写模式裁决），否则模式裁决；无信号必须有判读。"""
        r = llm.get(a['art_id'])
        typ, sig, _ = tp.adjudicate(a)
        if r:  # 判读覆写（无信号登记 或 复判覆写）
            typ = r['decision']
            assert typ in TYPES + (NONRULE,), '%s 判读类型非法' % a['art_id']
            excerpt = r.get('excerpt') or tp.make_excerpt(a, typ, sig) \
                if sig else (r.get('excerpt') or a['text'][:160])
            return {'rule_id': 'R-' + a['art_id'], 'art_id': a['art_id'],
                    'doc_id': a['doc_id'], 'article_no': a['article_no'],
                    'type': typ, 'excerpt': excerpt, 'signals': sorted(sig) if not r else [],
                    'draft_source': 'llm-draft',
                    'draft_basis': 'LLM 起草（%s）' % (r.get('reason') or '见判读表'),
                    'nonrule_reason': r.get('reason') if typ == NONRULE else None}
        if typ == NONRULE:
            return None  # 缺判读
        ev = sig.get(typ, '')
        if typ != '义务' or set(sig) <= {'义务'}:
            basis = '规则模式·%s（原文标记「%s」）' % (typ, ev)
        else:
            others = sorted(k for k in sig if k != typ)
            basis = '规则模式·%s（首段义务标记「%s」%s）' % (
                typ, ev, ('，另见 %s 信号' % '、'.join(others)) if others else '')
        return {'rule_id': 'R-' + a['art_id'], 'art_id': a['art_id'],
                'doc_id': a['doc_id'], 'article_no': a['article_no'],
                'type': typ, 'excerpt': tp.make_excerpt(a, typ, sig),
                'signals': sorted(sig), 'draft_source': 'rule-pattern',
                'draft_basis': basis, 'nonrule_reason': None}

    if args.measure:
        cnt = collections.Counter()
        for a in hist:
            r = llm.get(a['art_id'])
            typ, sig, _ = tp.adjudicate(a)
            cnt[(a['doc_id'], r['decision'] if r else typ)] += 1
        for k in sorted(cnt):
            print(k, cnt[k])
        print('合计', sum(cnt.values()))
        return

    rows = []
    for a in hist:
        r = draft(a)
        if r is None:
            rows.append(('MISSING', a['art_id']))
        else:
            rows.append(r)
    missing = [t[1] for t in rows if isinstance(t, tuple)]

    if args.dump_untyped:
        out = os.path.join(C, 'checks', 'typing-untyped-dump-hist.jsonl')
        with open(out, 'w', encoding='utf-8') as f:
            for a in hist:
                typ, sig, _ = tp.adjudicate(a)
                if typ == NONRULE and a['art_id'] not in llm:
                    f.write(json.dumps({
                        'art_id': a['art_id'], 'article_no': a['article_no'],
                        'text': a['text']}, ensure_ascii=False) + '\n')
            if 'ypsd-2024#A001' not in llm:
                a = next(x for x in hist if x['art_id'] == 'ypsd-2024#A001')
                f.write(json.dumps({
                    'art_id': a['art_id'], 'article_no': a['article_no'],
                    'text': a['text'], 'pattern_would_say': '罚则（附件混入信号）'},
                    ensure_ascii=False) + '\n')
        print('导出待判读 → %s' % out)
        return

    if missing:
        print('FAIL：%d 条缺 LLM 判读（先 --dump-untyped 再补 '
              'checks/typing-llm-drafts-hist.jsonl）：%s' % (len(missing), missing))
        sys.exit(1)
    rows = [r for r in rows if isinstance(r, dict)]
    rows.sort(key=lambda r: r['rule_id'])

    # 取证：excerpt 必须是原文逐字子串（诚实展示）
    by_aid = {a['art_id']: a for a in hist}
    for r in rows:
        assert r['excerpt'] and r['excerpt'] in by_aid[r['art_id']]['text'], \
            '%s 片段非逐字子串' % r['rule_id']

    # rules.jsonl 续写不重写：剔 3 件旧行、保留其余、追加 185 条
    rules_path = os.path.join(C, 'rules.jsonl')
    kept = [l for l in open(rules_path, encoding='utf-8')
            if json.loads(l)['doc_id'] not in HIST_IDS]
    assert len(kept) == 19342, '续写前应保留 19,342 条（A+B 层），实为 %d' % len(kept)
    with open(rules_path, 'w', encoding='utf-8') as f:
        for l in kept:
            f.write(l if l.endswith('\n') else l + '\n')
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')

    if args.dump_untyped:
        out = os.path.join(C, 'checks', 'typing-untyped-dump-hist.jsonl')
        with open(out, 'w', encoding='utf-8') as f:
            for a in hist:
                typ, sig, _ = tp.adjudicate(a)
                if typ == NONRULE and a['art_id'] not in llm:
                    f.write(json.dumps({
                        'art_id': a['art_id'], 'article_no': a['article_no'],
                        'text': a['text']}, ensure_ascii=False) + '\n')
            if 'ypsd-2024#A001' not in llm:
                a = by_aid['ypsd-2024#A001']
                f.write(json.dumps({
                    'art_id': a['art_id'], 'article_no': a['article_no'],
                    'text': a['text'], 'pattern_would_say': '罚则（附件混入信号）'},
                    ensure_ascii=False) + '\n')
        print('导出待判读 → %s' % out)
        return

    # 覆盖度表
    cover = collections.defaultdict(collections.Counter)
    for r in rows:
        cover[r['doc_id']][r['type']] += 1
    totals = collections.Counter(r['type'] for r in rows)
    coverage = {
        'scope': '修法历史 3 件（ypfl-2015 / ypstl-2024 / ypsd-2024，'
                 '阶段五版本文档沿母法族），逐条 %d 条' % len(rows),
        'per_doc': {d: dict(cover[d]) for d in sorted(HIST_IDS)},
        'totals': dict(totals),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in rows)),
    }
    cov_path = os.path.join(C, 'checks', 'typing-coverage-hist.json')
    json.dump(coverage, open(cov_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # manifest：phase4_typing_hist 段 + 全语料 1:1 声明 + resync rules.jsonl 恒等式
    mf_path = os.path.join(C, 'manifest.json')
    mf = json.load(open(mf_path, encoding='utf-8'))

    def ident(name):
        b = open(os.path.join(C, name), 'rb').read()
        return {'sha256': sha256_bytes(b), 'bytes': len(b),
                'records': sum(1 for _ in open(os.path.join(C, name), encoding='utf-8'))}

    n_rules = ident('rules.jsonl')
    mf['phase4_typing_hist'] = {
        'scope_statement': '修法历史 3 件沿 A 层「起草+二读」判断层口径与母法族'
                           '文体；证明只覆盖 art_id 实在与恒等式',
        'docs': len(HIST_IDS), 'articles_typed': len(rows),
        'mother_law': {'ypfl-2015': 'ypfl-2019', 'ypstl-2024': 'ypstl-2002',
                       'ypsd-2024': 'ypsd（修改废止决定，正文主导）'},
        'files': {'rules.jsonl': n_rules,
                  'checks/typing-coverage-hist.json': ident('checks/typing-coverage-hist.json'),
                  'checks/typing-llm-drafts-hist.jsonl': ident('checks/typing-llm-drafts-hist.jsonl')},
        'type_totals': dict(totals),
    }
    # 全语料 1:1 声明（item 116 尾批收口）
    mf['phase4_typing_hist']['full_corpus_identity'] = {
        'rules': n_rules['records'], 'articles': 19527,
        'statement': 'rules.jsonl 19,527 条 = 全语料 1:1'
                     '（A 层 6,540 + B 层 12,802 + 修法历史 185）'}
    # resync 既有两段里 rules.jsonl 恒等式（续写后字节变）
    mf['phase4_typing']['files']['rules.jsonl'] = n_rules
    mf['phase4_typing_b']['files']['rules.jsonl'] = n_rules
    json.dump(mf, open(mf_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('修法历史 185 条已续写：rules.jsonl 共 %d 条；类型 %s；起草 %s' % (
        n_rules['records'], dict(totals), coverage['draft_source']))
    print('manifest.phase4_typing_hist 已更新（全语料 1:1 声明 19,527）')


if __name__ == '__main__':
    main()