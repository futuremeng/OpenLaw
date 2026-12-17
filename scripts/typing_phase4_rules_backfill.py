#!/usr/bin/env python3
"""阶段四·规则类型化 待类型化批（item 247，分支 phase-rules-typing-backfill）：
B7-YDWC 药典 12 件 17,566 条 + B2-YDWC 药典委公告 7 条（tz-ydwc-02…08，
tz-ydwc-01 已在 178 批 1:1 起草）合 17,573 条 1:1 类型化——两块 unclaimed
认领销项，rules.jsonl 续写至 38,304 条。

纪律沿 116/155 先例（按文体族分族走 116 先例）：
- B7 药典·法定标准 独立文体族（typing_phase4_rules_b.FAMILIES 同名 B7）：
  品种正文 本品为… 定义段主导、通则/凡例 应当/不得/应符合 课予，
  应…课予 补强沿 B4 先例；药典无罚则章 罚则模式不入族；
- B2-YDWC 沿 B2 族口径（tz-ydwc-01 先例）：发布/施行 公告 走 非规则·SX，
  实施 公告 应当执行 课予 由 B2 基座模式捕获；
- 机器起草五类（义务/许可/定义/罚则/非规则）：族模式优先 + LLM 判读补
  无信号条文（B7 判读表 typing-llm-drafts-b7.jsonl 313 条，B2-YDWC 4 条
  追加 判读表 B）；
- 二读抽样 + 止损线（复核成本超一半人工即停报数）：B7-YDWC 120 行分层
  抽样 + B2-YDWC 8 件 全量复核（10b ypsd-2024 全量先例），异上下文复核人
  opencode/Qwen4-35B-A3B（沿 155 复核人系谱），report-14 续记 并排不合并；
- rules.jsonl 续写不重写：保留 20,731 条现行行、追加 17,573 条（分账
  19,527 现行 + 1,204 修法史第二批 + 17,573 待类型化批 = 38,304）；
- 恒等式：块恒等 20,731 → 38,304 不破（登记册重钉）、doc 恒等 2,074 件
  不重不漏、articles 38,311 = 38,304 已类型化 + 7 条 挂账销项批 另册
  （typing-untyped-dump-procbackfill.jsonl，不在本批范围）。

用法：
  python3 scripts/typing_phase4_rules_backfill.py --measure   # 只测信号覆盖
  python3 scripts/typing_phase4_rules_backfill.py             # 起草+更新 manifest
"""
import json, os, sys, hashlib, collections, importlib.util, argparse

HERE = os.path.dirname(os.path.abspath(__file__))
TYPES = ('义务', '许可', '定义', '罚则')
NONRULE = '非规则'


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def ident(C, name):
    p = os.path.join(C, name)
    b = open(p, 'rb').read()
    return {'sha256': sha256_bytes(b), 'bytes': len(b),
            'records': sum(1 for _ in open(p, encoding='utf-8'))}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--measure', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules_b', os.path.join(HERE, 'typing_phase4_rules_b.py'))
    tpb = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tpb)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a
    b7_docs = {k for k, d in docs.items() if d['level'] == '药典'}
    assert len(b7_docs) == 12, 'B7 应 12 件，实为 %d' % len(b7_docs)
    tz_new = ('tz-ydwc-02#S001', 'tz-ydwc-03#S001', 'tz-ydwc-04#S001',
              'tz-ydwc-05#S001', 'tz-ydwc-06#S001', 'tz-ydwc-07#S001',
              'tz-ydwc-08#S001')
    b7_arts = {k: a for k, a in arts.items() if a['doc_id'] in b7_docs}
    tz_arts = {k: arts[k] for k in tz_new}
    assert len(b7_arts) == 17566 and len(tz_arts) == 7

    # 判读表：B7 另册 + 判读表 B（B2-YDWC 4 条 发布/增补本 公告 追加行）
    llm_b7 = {}
    for l in open(os.path.join(C, 'checks', 'typing-llm-drafts-b7.jsonl'),
                  encoding='utf-8'):
        r = json.loads(l)
        assert r['art_id'] not in llm_b7, 'B7 判读表重复：%s' % r['art_id']
        llm_b7[r['art_id']] = r
    llm_b = {}
    for l in open(os.path.join(C, 'checks', 'typing-llm-drafts-b.jsonl'),
                  encoding='utf-8'):
        r = json.loads(l)
        if r['art_id'] in llm_b:
            print('FAIL：判读表 B 重复：%s' % r['art_id']); sys.exit(1)
        llm_b[r['art_id']] = r

    if args.measure:
        stat = collections.defaultdict(collections.Counter)
        for k in sorted(b7_arts):
            stat['B7'][tpb.adjudicate(b7_arts[k], 'B7')[0]] += 1
        for k in sorted(tz_arts):
            stat['B2-YDWC'][tpb.adjudicate(tz_arts[k], 'B2')[0]] += 1
        for fam in sorted(stat):
            print(fam, dict(stat[fam]), 'total', sum(stat[fam].values()))
        return

    def draft(a, fam, llm):
        typ, sig = tpb.adjudicate(a, fam)
        if typ != NONRULE:
            ev = sig.get(typ, '')
            if typ != '义务' or set(sig) <= {'义务'}:
                basis = '规则模式·B族%s·%s（原文标记「%s」）' % (fam, typ, ev)
            else:
                others = sorted(k for k in sig if k != typ)
                basis = '规则模式·B族%s·%s（首段义务标记「%s」%s）' % (
                    fam, typ, ev,
                    ('，另见 %s 信号' % '、'.join(others)) if others else '')
            return {'rule_id': 'R-' + a['art_id'], 'art_id': a['art_id'],
                    'doc_id': a['doc_id'], 'article_no': a['article_no'],
                    'type': typ, 'excerpt': tpb.make_excerpt(a, typ, sig),
                    'signals': sorted(sig), 'draft_source': 'rule-pattern',
                    'draft_basis': basis, 'nonrule_reason': None}
        row = llm.get(a['art_id'])
        if row is None:
            return None
        typ2 = row['decision']
        assert typ2 in TYPES + (NONRULE,), '%s 判读类型非法' % a['art_id']
        return {'rule_id': 'R-' + a['art_id'], 'art_id': a['art_id'],
                'doc_id': a['doc_id'], 'article_no': a['article_no'],
                'type': typ2,
                'excerpt': row.get('excerpt') or a['text'][:160],
                'signals': [], 'draft_source': 'llm-draft',
                'draft_basis': 'LLM 起草（%s）' % (row.get('reason') or '见判读表'),
                'nonrule_reason': row.get('reason') if typ2 == NONRULE else None}

    rows, missing = [], []
    for k in sorted(b7_arts):
        r = draft(b7_arts[k], 'B7', llm_b7)
        (missing.append(k) if r is None else rows.append(r))
    for k in sorted(tz_arts):
        r = draft(tz_arts[k], 'B2', llm_b)
        (missing.append(k) if r is None else rows.append(r))
    if missing:
        print('FAIL：%d 条缺 LLM 判读（先补 判读表）：%s%s' % (
            len(missing), missing[:5], ' …' if len(missing) > 5 else ''))
        sys.exit(1)
    assert len(rows) == 17573, '应 17,573 条，实为 %d' % len(rows)
    rows.sort(key=lambda r: r['rule_id'])

    # 取证：excerpt 必须是原文逐字子串（诚实展示）
    for r in rows:
        assert r['excerpt'] and r['excerpt'] in arts[r['art_id']]['text'], \
            '%s 片段非逐字子串' % r['rule_id']

    # rules.jsonl 续写不重写：保留 20,731 条现行行（逐字）、追加 17,573 条
    rules_path = os.path.join(C, 'rules.jsonl')
    with open(rules_path, encoding='utf-8') as f:
        raw_lines = f.readlines()
    assert len(raw_lines) == 20731, '续写前应保留 20,731 条，实为 %d' % len(raw_lines)
    kept_ids = {json.loads(l)['rule_id'] for l in raw_lines}
    assert not (kept_ids & {r['rule_id'] for r in rows}), 'rule_id 冲突'
    with open(rules_path, 'w', encoding='utf-8') as f:
        for l in raw_lines:
            f.write(l if l.endswith('\n') else l + '\n')
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')

    # 覆盖度 B7（另册）
    cover7 = collections.defaultdict(collections.Counter)
    for r in rows:
        if r['doc_id'] in b7_docs:
            cover7[r['doc_id']][r['type']] += 1
    totals7 = collections.Counter(r['type'] for r in rows
                                  if r['doc_id'] in b7_docs)
    coverage7 = {
        'scope': 'B7-YDWC 药典 12 件（2015/2020/2025 三版 各四部）逐条 '
                 '%d 条 1:1 类型化（item 247 待类型化批；B2-YDWC 7 条 在 '
                 'typing-coverage-b.json 随 B 层口径）' % sum(totals7.values()),
        'per_doc': {d: dict(cover7[d]) for d in sorted(cover7)},
        'totals': dict(totals7),
        'draft_source': dict(collections.Counter(
            r['draft_source'] for r in rows if r['doc_id'] in b7_docs)),
        'articles_typed': sum(totals7.values()),
    }
    json.dump(coverage7, open(os.path.join(C, 'checks', 'typing-coverage-b7.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)

    # 覆盖度 B 随动（B1..B6 含 B2-YDWC 8 件 8 条 重钉；B7 不入本表）
    fam_of_doc = tpb.b_docs(docs)
    all_rules = [json.loads(l) for l in open(rules_path, encoding='utf-8')]
    b_rules = [r for r in all_rules if r['doc_id'] in fam_of_doc
               and fam_of_doc[r['doc_id']] != 'B7']
    cover = collections.defaultdict(collections.Counter)
    for r in b_rules:
        cover[r['doc_id']][r['type']] += 1
    coverage_b_old = json.load(open(os.path.join(C, 'checks',
                                     'typing-coverage-b.json'), encoding='utf-8'))
    coverage = {
        'scope': coverage_b_old.get('scope', 'B 层 1:1 类型化')
                 + '；item 247 随动：B2-YDWC 药典委公告 8 件 8 条 在案'
                   '（B7 药典 12 件 另册 typing-coverage-b7.json）',
        'families': coverage_b_old.get('families',
                                       {c: {'name': n} for c, n, _ in tpb.FAMILIES}),
        'per_doc': {d: dict(cover[d]) for d in sorted(cover)},
        'totals_typed': dict(collections.Counter(r['type'] for r in b_rules)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in b_rules)),
        'articles_typed': len(b_rules),
    }
    json.dump(coverage, open(os.path.join(C, 'checks', 'typing-coverage-b.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)

    # manifest：phase4_typing_backfill 段（分账恒等）+ resync 既有段 rules.jsonl
    mf_path = os.path.join(C, 'manifest.json')
    mf = json.load(open(mf_path, encoding='utf-8'))
    n_rules = ident(C, 'rules.jsonl')
    mf['phase4_typing_backfill'] = {
        'scope_statement': '待类型化批（item 247）：B7-YDWC 药典 12 件 17,566 条'
                           ' + B2-YDWC 药典委公告 7 条 沿「起草+二读」判断层口径'
                           '与文体族模式（B7 法定标准 独立族 / B2-YDWC 沿 B2 族 '
                           'tz-ydwc-01 先例）；证明只覆盖 art_id 实在与恒等式',
        'docs': 20, 'articles_typed': len(rows),
        'split_identity': {
            'current_rules': 19527, 'history2_rules': 1204,
            'backfill_rules': len(rows),
            'rules': n_rules['records'], 'articles': 38311,
            'untyped_remaining': 7,
            'statement': 'rules.jsonl 38,304 条 1:1 分账：现行 19,527'
                         '（A 层 6,540 + B 层 12,802 + 修法历史 185）'
                         ' + 修法史第二批历史 1,204 + 待类型化批 17,573'
                         '（B7 药典 17,566 + B2-YDWC 公告 7）= 38,304；'
                         'articles 38,311 = 38,304 + 挂账销项批 7 条 另册'
                         '（typing-untyped-dump-procbackfill.jsonl，item 170，'
                         '不在本批范围）',
        },
        'files': {
            'rules.jsonl': n_rules,
            'checks/typing-coverage-b7.json': ident(C, 'checks/typing-coverage-b7.json'),
            'checks/typing-coverage-b.json': ident(C, 'checks/typing-coverage-b.json'),
            'checks/typing-llm-drafts-b7.jsonl': ident(C, 'checks/typing-llm-drafts-b7.jsonl'),
            'checks/typing-llm-drafts-b.jsonl': ident(C, 'checks/typing-llm-drafts-b.jsonl'),
        },
        'type_totals': dict(collections.Counter(r['type'] for r in rows)),
    }
    # resync 既有四段 rules.jsonl 恒等式（续写必然改变 sha/字节/行数）+
    # 判读表 B / 覆盖度 B 随动恒等式
    for sec in ('phase4_typing', 'phase4_typing_b', 'phase4_typing_hist',
                'phase4_typing_hist2'):
        if 'rules.jsonl' in mf.get(sec, {}).get('files', {}):
            mf[sec]['files']['rules.jsonl'] = n_rules
    mf['phase4_typing_b']['files']['checks/typing-coverage-b.json'] = \
        ident(C, 'checks/typing-coverage-b.json')
    mf['phase4_typing_b']['files']['checks/typing-llm-drafts-b.jsonl'] = \
        ident(C, 'checks/typing-llm-drafts-b.jsonl')
    json.dump(mf, open(mf_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('待类型化批 17,573 条已续写：rules.jsonl 共 %d 条' % n_rules['records'])
    print('类型 %s；起草 %s' % (
        mf['phase4_typing_backfill']['type_totals'],
        coverage7['draft_source']))


if __name__ == '__main__':
    main()