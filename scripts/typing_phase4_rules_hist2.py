#!/usr/bin/env python3
"""阶段四·规则类型化 修法史第二批（item 155）：ypfl-1984 等 24 件 1,204 条
1:1 类型化，rules.jsonl 收口至 20,731 条＝全语料 1:1（分账：现行 19,527 +
历史 1,204）。

纪律沿修法历史 3 件（typing_phase4_rules_hist.py，item 116 尾批）：
24 件文体沿其母法族——法律历史版本沿 ypfl 法律模式、条例沿行政法规、
部门规章沿部门规章；修改决定 7 件正文主导功能在判读表显式覆写
（沿 ypsd-2024#A001 先例）。四类型（义务/许可/定义/罚则）+非规则；
义务含推荐性技术课予判法照抄 B 层波（B1 宜/建议 判例 由 LLM 判读表承接）。

- 模式裁决：A 层 段级信号 + 首段主导（复用 typing_phase4_rules.adjudicate）；
- LLM 判读：无信号 235 条 + 覆写 5 条，逐条登记理由
  （checks/typing-llm-drafts-h2.jsonl，生成器 typing_llm_decisions_hist2.py）；
- rules.jsonl 续写不重写：保留 19,527 条现行行、追加 1,204 条；
- manifest：新增 phase4_typing_hist2 段（分账恒等 19,527+1,204=20,731）
  并 resync phase4_typing / phase4_typing_b / phase4_typing_hist 的
  rules.jsonl 恒等式（续写必然改变其 sha/字节/行数）。

用法：
  python3 scripts/typing_phase4_rules_hist2.py --measure
  python3 scripts/typing_phase4_rules_hist2.py --dump-untyped
  python3 scripts/typing_phase4_rules_hist2.py            # 起草+更新 manifest
"""
import json, os, sys, hashlib, collections, importlib.util, argparse

HERE = os.path.dirname(os.path.abspath(__file__))
H2_IDS = (
    'ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013', 'ypfl-dec-2015',
    'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016', 'ypstl-dec-2019',
    'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017', 'ypsc-2017',
    'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004', 'hlwy-2004', 'ypsc-2004',
    'ylqxsc-2014', 'ylqxjy-2014', 'ypjg-2003', 'ypgsp-2013',
    'ypjgjd-2012', 'ypgspjd-2016')
DEC_IDS = ('ypfl-dec-2013', 'ypfl-dec-2015', 'ypstl-dec-2016',
           'ypstl-dec-2019', 'gzjd-2017', 'ypjgjd-2012', 'ypgspjd-2016')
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
    hist2 = [a for a in arts if a['doc_id'] in H2_IDS]
    assert len(hist2) == 1204, '修法史第二批应为 1,204 条，实为 %d' % len(hist2)

    llm = {}
    llm_path = os.path.join(C, 'checks', 'typing-llm-drafts-h2.jsonl')
    if os.path.exists(llm_path):
        for l in open(llm_path, encoding='utf-8'):
            r = json.loads(l)
            llm[r['art_id']] = r

    def draft(a):
        """LLM 判读表优先（可覆写模式裁决），否则模式裁决；无信号必须有判读。"""
        r = llm.get(a['art_id'])
        typ, sig, _ = tp.adjudicate(a)
        if r:  # 判读覆写（无信号登记 或 修改决定复判覆写）
            typ = r['decision']
            assert typ in TYPES + (NONRULE,), '%s 判读类型非法' % a['art_id']
            excerpt = r.get('excerpt') or tp.make_excerpt(a, typ, sig) \
                if sig else (r.get('excerpt') or a['text'][:160])
            return {'rule_id': 'R-' + a['art_id'], 'art_id': a['art_id'],
                    'doc_id': a['doc_id'], 'article_no': a['article_no'],
                    'type': typ, 'excerpt': excerpt,
                    'signals': sorted(sig) if not r else [],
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
        for a in hist2:
            r = llm.get(a['art_id'])
            typ, _, _ = tp.adjudicate(a)
            cnt[(a['doc_id'], r['decision'] if r else typ)] += 1
        for k in sorted(cnt):
            print(k, cnt[k])
        print('合计', sum(cnt.values()))
        return

    if args.dump_untyped:
        out = os.path.join(C, 'checks', 'typing-untyped-dump-h2.jsonl')
        n = 0
        with open(out, 'w', encoding='utf-8') as f:
            for a in hist2:
                typ, _, _ = tp.adjudicate(a)
                if typ == NONRULE and a['art_id'] not in llm:
                    f.write(json.dumps({
                        'art_id': a['art_id'], 'article_no': a['article_no'],
                        'doc_id': a['doc_id'], 'text': a['text']},
                        ensure_ascii=False) + '\n')
                    n += 1
                elif a['doc_id'] in DEC_IDS and a['art_id'] not in llm:
                    f.write(json.dumps({
                        'art_id': a['art_id'], 'article_no': a['article_no'],
                        'doc_id': a['doc_id'], 'text': a['text'],
                        'pattern_would_say': typ}, ensure_ascii=False) + '\n')
                    n += 1
        print('导出待判读 %d 条 → %s' % (n, out))
        return

    rows = []
    missing = []
    for a in hist2:
        r = draft(a)
        if r is None:
            missing.append(a['art_id'])
        else:
            rows.append(r)
    if missing:
        print('FAIL：%d 条缺 LLM 判读（先 --dump-untyped 再补 '
              'checks/typing-llm-drafts-h2.jsonl）：%s' % (len(missing), missing))
        sys.exit(1)
    rows.sort(key=lambda r: r['rule_id'])

    # 取证：excerpt 必须是原文逐字子串（诚实展示）
    by_aid = {a['art_id']: a for a in hist2}
    for r in rows:
        assert r['excerpt'] and r['excerpt'] in by_aid[r['art_id']]['text'], \
            '%s 片段非逐字子串' % r['rule_id']

    # rules.jsonl 续写不重写：保留 19,527 条现行行、追加 1,204 条
    rules_path = os.path.join(C, 'rules.jsonl')
    kept = [l for l in open(rules_path, encoding='utf-8')
            if json.loads(l)['doc_id'] not in H2_IDS]
    assert len(kept) == 19527, '续写前应保留 19,527 条（现行口径），实为 %d' % len(kept)
    with open(rules_path, 'w', encoding='utf-8') as f:
        for l in kept:
            f.write(l if l.endswith('\n') else l + '\n')
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')

    # 覆盖度表
    cover = collections.defaultdict(collections.Counter)
    for r in rows:
        cover[r['doc_id']][r['type']] += 1
    totals = collections.Counter(r['type'] for r in rows)
    coverage = {
        'scope': '修法史第二批 24 件（历史版本 17 件 + 修改决定 7 件，'
                 'item 144 另册），逐条 %d 条' % len(rows),
        'per_doc': {d: dict(cover[d]) for d in sorted(H2_IDS)},
        'totals': dict(totals),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in rows)),
    }
    cov_path = os.path.join(C, 'checks', 'typing-coverage-h2.json')
    json.dump(coverage, open(cov_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # manifest：phase4_typing_hist2 段（分账恒等）+ resync rules.jsonl 恒等式
    mf_path = os.path.join(C, 'manifest.json')
    mf = json.load(open(mf_path, encoding='utf-8'))

    def ident(name):
        b = open(os.path.join(C, name), 'rb').read()
        return {'sha256': sha256_bytes(b), 'bytes': len(b),
                'records': sum(1 for _ in open(os.path.join(C, name), encoding='utf-8'))}

    n_rules = ident('rules.jsonl')
    mf['phase4_typing_hist2'] = {
        'scope_statement': '修法史第二批 24 件沿 A 层「起草+二读」判断层口径'
                           '与母法族文体；证明只覆盖 art_id 实在与恒等式',
        'docs': len(H2_IDS), 'articles_typed': len(rows),
        'mother_law': '历史版本沿母法文体（ypfl 沿法律 / ypstl 沿行政法规 / '
                      '部门规章沿规章）；修改决定 7 件正文主导功能，'
                      '沿 ypsd-2024#A001 覆写先例',
        'files': {'rules.jsonl': n_rules,
                  'checks/typing-coverage-h2.json': ident('checks/typing-coverage-h2.json'),
                  'checks/typing-llm-drafts-h2.jsonl': ident('checks/typing-llm-drafts-h2.jsonl')},
        'type_totals': dict(totals),
    }
    # 分账恒等（19,527 现行 1:1 + 1,204 历史 1:1）
    mf['phase4_typing_hist2']['split_identity'] = {
        'current_rules': 19527, 'history2_rules': len(rows),
        'rules': n_rules['records'], 'articles': 20731,
        'statement': 'rules.jsonl 20,731 条 1:1 分账：现行 19,527'
                     '（A 层 6,540 + B 层 12,802 + 修法历史 185）'
                     ' + 修法史第二批历史 1,204 = 全语料 20,731 条 1:1'}
    # resync 既有三段里 rules.jsonl 恒等式（续写后字节变）
    mf['phase4_typing']['files']['rules.jsonl'] = n_rules
    mf['phase4_typing_b']['files']['rules.jsonl'] = n_rules
    mf['phase4_typing_hist']['files']['rules.jsonl'] = n_rules
    json.dump(mf, open(mf_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('修法史第二批 1,204 条已续写：rules.jsonl 共 %d 条；类型 %s；起草 %s' % (
        n_rules['records'], dict(totals), coverage['draft_source']))
    print('manifest.phase4_typing_hist2 已更新（分账恒等 19,527 + 1,204 = 20,731）')


if __name__ == '__main__':
    main()
