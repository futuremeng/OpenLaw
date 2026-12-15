#!/usr/bin/env python3
"""办事流程 70 件门户残留清洗落盘（item 146 第 1 块）。

对 articles/documents/rules 三文件做行级清洗随动：
- articles：text 与 paragraphs[].text 逐条 clean_text（逐字忠实：只删行）；
- documents：full_text 按条在位区间替换（保留原分隔符），text_chars 与
  full_text_sha256 随动重算；
- rules：1:1 规则行 excerpt 若不再是新文本子串，取新文本前 300 字
  逐字片段随动，draft_basis 挂「清洗随动」标记；
- manifest：files.documents/articles 与 phase4_typing* 的 rules.jsonl
  恒等式随动，procedural 节登记清洗件数与恒等。

用法：python3 scripts/apply_procedural_cleaning.py [--corpus ...] [--dry-run]
"""
import json, os, sys, hashlib, argparse

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from procedural_common import (clean_text, residue_hits,  # noqa: E402
                              PURE_RESIDUE_EXCEPTIONS)


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = [json.loads(l) for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')]
    manifest = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))

    proc_docs = {d['doc_id'] for d in docs if d.get('level') == '办事指南/流程文件'}
    by_doc = {}
    for a in arts:
        if a['doc_id'] in proc_docs:
            by_doc.setdefault(a['doc_id'], []).append(a)

    # 0. 清洗前原文基线（full_text 定位用）
    for did, lst in by_doc.items():
        for a in lst:
            _ORIG[(did, a['art_id'])] = [a['text']]

    # 1. 条文清洗（纯残留例外件跳过，如实保留原文）
    cleaned_arts = {}
    n_art = 0
    for did, lst in by_doc.items():
        for a in lst:
            if a['art_id'] in PURE_RESIDUE_EXCEPTIONS:
                continue
            new = clean_text(a['text'], a['art_id'])
            if new == a['text']:
                continue
            n_art += 1
            cleaned_arts[a['art_id']] = new
            a['text'] = new
            for p in a.get('paragraphs', []):
                pt = clean_text(p.get('text', ''), a['art_id'])
                p['text'] = pt
    assert not residue_hits('\n'.join(cleaned_arts.values()))

    # 2. documents.full_text 按条区间替换（保留原分隔符）
    n_doc = 0
    for did in sorted(proc_docs):
        d = next(x for x in docs if x['doc_id'] == did)
        changed = [a for a in sorted(by_doc.get(did, []), key=lambda x: x['order'])
                   if a['art_id'] in cleaned_arts]
        if not changed:
            continue
        ft = d['full_text']
        pos = 0
        for a in changed:
            old = None
            # 原文本片段从清洗前语料找回：清洗只删行，old 文本 = 删除行后的
            # 逆推不可行，直接用替换：以 order 顺序在 full_text 中定位
            # （条文文本原样在位），替换为清洗后文本。
            old_texts = _original_texts(did, a['art_id'])
            found = False
            for t in old_texts:
                i = ft.find(t, pos)
                if i >= 0:
                    ft = ft[:i] + cleaned_arts[a['art_id']] + ft[i + len(t):]
                    pos = i + len(cleaned_arts[a['art_id']])
                    found = True
                    break
            assert found, '%s 条文 %s 未在 full_text 定位' % (did, a['art_id'])
        d['full_text'] = ft
        d['text_chars'] = len(ft)
        d['full_text_sha256'] = sha256_bytes(ft.encode('utf-8'))
        n_doc += 1

    # 3. rules excerpt 随动
    art_text = {a['art_id']: a['text'] for a in arts}
    n_rule = 0
    for r in rules:
        if r['art_id'] not in cleaned_arts:
            continue
        new_text = art_text[r['art_id']]
        if r['excerpt'] and r['excerpt'] in new_text:
            continue
        frag = new_text[:300]
        r['excerpt'] = frag
        r['draft_basis'] = (r.get('draft_basis') or '') + '；清洗随动（excerpt 取清洗后文本逐字片段）'
        n_rule += 1

    # 3b. 判定复算随动：清洗可能移走原判定的信号载体（如页脚「未经许可
    # 禁止转载」），对清洗条重跑 B 族机检复算，漂移处随动并挂记。
    import importlib.util
    tpb_path = os.path.join(HERE, 'typing_phase4_rules_b.py')
    spec_b = importlib.util.spec_from_file_location('tpb', tpb_path)
    tpb = importlib.util.module_from_spec(spec_b)
    spec_b.loader.exec_module(tpb)
    doc_map = {d['doc_id']: d for d in docs}
    fam_of_doc = tpb.b_docs(doc_map)
    rules_by_art = {r['art_id']: r for r in rules}
    art_map = {a['art_id']: a for a in arts}
    n_retype = 0
    for aid, new_text in cleaned_arts.items():
        r = rules_by_art.get(aid)
        if not r or r.get('draft_source') != 'rule-pattern':
            continue
        typ, sig = tpb.adjudicate(art_map[aid], fam_of_doc[r['doc_id']])
        if typ == r['type']:
            continue
        r['type'] = typ
        r['signals'] = list(sig)
        r['draft_basis'] = ((r.get('draft_basis') or '')
                            + '；清洗随动改判（原判定信号载体被清洗移除，'
                              '复算随动为「%s」）' % typ)
        n_retype += 1

    # 3c. 覆盖度表 B 随动（type 改判时 per_doc/totals 与 manifest 登记随动）
    if n_retype:
        cov_path = os.path.join(C, 'checks', 'typing-coverage-b.json')
        cov = json.load(open(cov_path, encoding='utf-8'))
        b_fams = set(tpb.b_docs(doc_map))
        rules_by_art2 = {r['art_id']: r for r in rules if r['doc_id'] in b_fams}
        per = {}
        for r in rules_by_art2.values():
            per.setdefault(r['doc_id'], {})
            per[r['doc_id']][r['type']] = per[r['doc_id']].get(r['type'], 0) + 1
        cov['per_doc'] = {d: per[d] for d in sorted(per)}
        tot = {}
        for r in rules_by_art2.values():
            tot[r['type']] = tot.get(r['type'], 0) + 1
        cov['totals_typed'] = tot
        raw_cov = json.dumps(cov, ensure_ascii=False, indent=1)
        open(cov_path, 'w', encoding='utf-8').write(raw_cov)
        manifest['phase4_typing_b']['type_totals'] = tot
        manifest['phase4_typing_b']['files']['checks/typing-coverage-b.json'] = {
            'sha256': sha256_bytes(raw_cov.encode('utf-8')),
            'bytes': len(raw_cov.encode('utf-8')),
            'records': sum(1 for _ in open(cov_path, encoding='utf-8')),
        }

    # 4. manifest 恒等随动
    for name in ('documents.jsonl', 'articles.jsonl'):
        raw = _dump(docs if name.startswith('documents') else arts)
        meta = manifest['files'][name]
        meta['sha256'] = sha256_bytes(raw.encode('utf-8'))
        meta['bytes'] = len(raw.encode('utf-8'))
    raw_rules = _dump(rules)
    for sec in ('phase4_typing', 'phase4_typing_b', 'phase4_typing_hist'):
        f = manifest.get(sec, {}).get('files', {})
        if 'rules.jsonl' in f:
            f['rules.jsonl']['sha256'] = sha256_bytes(raw_rules.encode('utf-8'))
            f['rules.jsonl']['bytes'] = len(raw_rules.encode('utf-8'))
    manifest['procedural'] = {
        'cleaned_documents': n_doc,
        'cleaned_articles': n_art,
        'rules_excerpt_synced': n_rule,
        'rules_retyped': n_retype,
        'pure_residue_exceptions': sorted(PURE_RESIDUE_EXCEPTIONS),
        'cleaned_at': '2026-12-15',
        'rule_reference': 'CORRECTIONS C-016 / scripts/procedural_common.py',
    }

    if args.dry_run:
        print('dry-run: docs=%d arts=%d rules=%d' % (n_doc, n_art, n_rule))
        return

    def w(name, rows):
        raw = _dump(rows)
        open(os.path.join(C, name), 'w', encoding='utf-8', newline='').write(raw)
    w('documents.jsonl', docs)
    w('articles.jsonl', arts)
    w('rules.jsonl', rules)
    open(os.path.join(C, 'manifest.json'), 'w', encoding='utf-8').write(
        json.dumps(manifest, ensure_ascii=False, indent=1))
    print('applied: cleaned docs=%d articles=%d rules-synced=%d retyped=%d' % (n_doc, n_art, n_rule, n_retype))


_ORIG = {}


def _original_texts(did, art_id):
    """清洗前该条的原文文本（含 BOM/分隔差异容错）。"""
    return [t for t in _ORIG.get((did, art_id), []) if t]


def _load_original(corpus):
    path = os.path.join(corpus, '.cleaning-baseline.jsonl')
    if os.path.exists(path):
        for l in open(path, encoding='utf-8'):
            r = json.loads(l)
            _ORIG[(r['doc_id'], r['art_id'])] = r['texts']


def _dump(rows):
    return ''.join(json.dumps(r, ensure_ascii=False) + '\n' for r in rows)


if __name__ == '__main__':
    main()
