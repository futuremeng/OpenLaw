#!/usr/bin/env python3
"""阶段四·规则类型化：A 层 89 件（40 法律 + 21 行政法规 + 28 部门规章）逐条
机器起草四类规则（义务 / 许可 / 定义 / 罚则），产出 rules.jsonl 规则层。

路线（照 lean-canadian-law 规则层：机器起草 + 独立二读）：
- 规则模式起草：条文款级信号（罚则/定义/义务/许可标记）按「首段主导 +
  段内 罚则>定义>义务>许可 优先」裁决主类型，证据片段随行记录；
- LLM 起草：模式无信号条文走 checks/typing-llm-drafts.jsonl（逐条人工
  会话判读：归入四类之一，或如实记「非规则」+ 理由）。

设计纪律：
- 既有四文件（documents/articles/xrefs/CORRECTIONS）语义不动：本脚本只读
  语料三件 + LLM 判读表，只写 rules.jsonl 与 manifest 的 phase4_typing 新增段；
- 恒等式不破：manifest.counts 不动，phase4_typing 自带 sha256/字节/记录数；
- 范围声明：类型化是「起草 + 二读」的判断层，不是 kernel 证明层；证明只
  覆盖 art_id 实在与恒等式（README 与本段口径一致）。

用法：
  python3 scripts/typing_phase4_rules.py                 # 起草 + 更新 manifest
  python3 scripts/typing_phase4_rules.py --dump-untyped  # 导出无信号条文供 LLM 判读
"""
import json, os, re, sys, hashlib, argparse, collections, random

HERE = os.path.dirname(os.path.abspath(__file__))
TYPES = ['义务', '许可', '定义', '罚则']
NONRULE = '非规则'

# —— 规则模式（款级信号，全部锚定原文子串以取证）——
PEN = re.compile(r'(处[^。；\n]{0,30}(?:罚款|警告|没收|吊销|责令|拘留|罚金)'
                 r'|并处[^。；\n]{0,20}(?:罚款|警告|没收|吊销)'
                 r'|单处[^。；\n]{0,20}罚款'
                 r'|可以[^。；\n]{0,15}并处'
                 r'|给予(?:警告|处分|记过|记大过|降级|撤职|开除)'
                 r'|没收违法所得'
                 r'|吊销[^。；\n]{0,12}(?:许可证|批准文号|证书|资格)'
                 r'|给予处罚|予以处罚|从重处罚|给予治安管理处罚|追究刑事责任'
                 r'|依法处理|取消其[^。；\n]{0,14}资格|收缴'
                 r'|有权[^。；\n]{0,30}行政处罚)')
DEF = re.compile(r'(所称[^，。；\n]{1,40}[，]?\s*(?:是指|系指|指)'
                 r'|下列用语的含义|用语含义|用语的含义|下列术语的含义|术语的含义'
                 r'|是指|系指)')
OBL = re.compile(r'(应当|必须|不得|禁止|负有)')
GRANT = re.compile(r'(经[^。；\n]{0,40}(?:批准|同意|许可|核准|准予)[^。；\n]{0,25}(?:可以|方可|发给|核发|予以|免予)'
                   r'|准予[^。；\n]{0,25}(?:注册|许可|批准|生产|经营|配制)'
                   r'|可以[^。；\n]{0,30}(?:申请|从事|经营|生产|配制|进口|委托|出售|销售|使用|自行|调剂|附条件批准|紧急调用)'
                   r'|免予[^。；\n]{0,12}(?:批签发|审批|备案)'
                   r'|方可[^。；\n]{0,25}'
                   r'|有权[^。；\n]{0,20}(?:申请|要求))')
PATTERNS = [('罚则', PEN), ('定义', DEF), ('义务', OBL), ('许可', GRANT)]
PARA_PRIORITY = ['罚则', '定义', '义务', '许可']  # 段内同现时的主导裁决序

HEADING = re.compile(r'^第[一二三四五六七八九十百]+[章节]')  # 抽取残留在条文尾部的节名


def paragraphs_of(art):
    ps = [p['text'].strip() for p in art.get('paragraphs', []) if p.get('text', '').strip()]
    return [p for p in ps if not HEADING.match(p)]


def para_signals(p):
    """返回该段的 {类型: 证据子串} 信号表。"""
    sig = {}
    for name, pat in PATTERNS:
        m = pat.search(p)
        if m:
            sig[name] = m.group(0)
    return sig


def adjudicate(art):
    """条文级裁决：首段主导；首段无信号则顺延到有信号的段；
    段内多类型按 罚则>定义>义务>许可。返回 (type, signals, evidence_para)。"""
    paras = paragraphs_of(art)
    all_sig = [para_signals(p) for p in paras]
    for sig in all_sig:
        if sig:
            top = next(t for t in PARA_PRIORITY if t in sig)
            return top, sig, None
    return NONRULE, {}, None


def make_excerpt(art, typ, sig):
    """原文片段：在**原文全文**（非款归一化文本）上定位主导信号，
    取证据所在行首起截 160 字——保证是原文的逐字子串（诚实展示：
    不拼接、不改写；款与原文分隔符差异不影响子串性）。"""
    text = art['text']
    ev = sig.get(typ) or next(iter(sig.values()), '')
    if ev and ev in text:
        i = text.find(ev)
        start = text.rfind('\n', 0, i) + 1
        seg = text[start:start + 160]
        if len(text) > start + 160:
            seg = seg.rstrip()
        return seg
    return text[:160]


def sha256_bytes(b): return hashlib.sha256(b).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dump-untyped', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    A_IDS = sorted(k for k, d in docs.items()
                   if d['level'] in ('法律', '行政法规', '部门规章'))
    assert len(A_IDS) == 89, 'A 层应为 89 件（item 94 扩量后），实为 %d' % len(A_IDS)

    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    arts = [a for a in arts if a['doc_id'] in A_IDS]

    # LLM 判读表（起草者=判读会话；复核=独立二读 worker）
    llm_path = os.path.join(C, 'checks', 'typing-llm-drafts.jsonl')
    llm = {}
    if os.path.exists(llm_path):
        for l in open(llm_path, encoding='utf-8'):
            r = json.loads(l)
            llm[r['art_id']] = r

    rules, untyped = [], []
    for a in arts:
        typ, sig, _ = adjudicate(a)
        if typ == NONRULE:
            untyped.append(a)
            continue
        ev = sig.get(typ, '')
        if typ != '义务' or set(sig) <= {'义务'}:
            basis = '规则模式·%s（原文标记「%s」）' % (typ, ev)
        else:
            others = sorted(k for k in sig if k != typ)
            basis = '规则模式·%s（首段义务标记「%s」%s）' % (
                typ, ev, ('，另见 %s 信号' % '、'.join(others)) if others else '')
        rules.append({
            'rule_id': 'R-' + a['art_id'],
            'art_id': a['art_id'],
            'doc_id': a['doc_id'],
            'article_no': a['article_no'],
            'type': typ,
            'excerpt': make_excerpt(a, typ, sig),
            'signals': sorted(sig),
            'draft_source': 'rule-pattern',
            'draft_basis': basis,
        })

    if args.dump_untyped:
        out = os.path.join(C, 'checks', 'typing-untyped-dump.jsonl')
        with open(out, 'w', encoding='utf-8') as f:
            for a in untyped:
                f.write(json.dumps({
                    'art_id': a['art_id'], 'article_no': a['article_no'],
                    'text': a['text'],
                    'llm_decision': llm.get(a['art_id'], {}).get('decision'),
                }, ensure_ascii=False) + '\n')
        print('导出无信号条文 %d 条 → %s' % (len(untyped), out))
        return

    # 无信号条文：一律取 LLM 判读（缺判读即报错，不许静默漏条）
    missing = [a['art_id'] for a in untyped if a['art_id'] not in llm]
    if missing:
        print('FAIL：%d 条无信号条文缺 LLM 判读（先 --dump-untyped 再补 '
              'checks/typing-llm-drafts.jsonl）：%s%s' % (
                  len(missing), missing[:5], ' …' if len(missing) > 5 else ''))
        sys.exit(1)
    for a in untyped:
        r = llm[a['art_id']]
        typ = r['decision']
        assert typ in TYPES + [NONRULE], '%s 判读类型非法：%s' % (a['art_id'], typ)
        rules.append({
            'rule_id': 'R-' + a['art_id'],
            'art_id': a['art_id'],
            'doc_id': a['doc_id'],
            'article_no': a['article_no'],
            'type': typ,
            'excerpt': r.get('excerpt') or a['text'][:160],
            'signals': [],
            'draft_source': 'llm-draft',
            'draft_basis': 'LLM 起草（%s）' % (r.get('reason') or '见判读表'),
            'nonrule_reason': r.get('reason') if typ == NONRULE else None,
        })

    rules.sort(key=lambda r: r['rule_id'])
    rules_path = os.path.join(C, 'rules.jsonl')
    raw = '\n'.join(json.dumps(r, ensure_ascii=False) for r in rules) + '\n'
    assert b'\r' not in raw.encode()
    open(rules_path, 'w', encoding='utf-8').write(raw)

    # 类型覆盖度（每件每类计数）→ checks/typing-coverage.json
    cover = collections.defaultdict(collections.Counter)
    for r in rules:
        cover[r['doc_id']][r['type']] += 1
    coverage = {
        'scope': 'A 层 89 件（40 法律 + 21 行政法规 + 28 部门规章），逐条 %d 条' % len(arts),
        'per_doc': {d: dict(cover[d]) for d in A_IDS},
        'totals': dict(collections.Counter(r['type'] for r in rules)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in rules)),
    }
    cov_path = os.path.join(C, 'checks', 'typing-coverage.json')
    json.dump(coverage, open(cov_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # manifest 追加 phase4_typing 段（既有 counts 不动）
    mf_path = os.path.join(C, 'manifest.json')
    mf = json.load(open(mf_path, encoding='utf-8'))
    def ident(name):
        b = open(os.path.join(C, name), 'rb').read()
        return {'sha256': sha256_bytes(b), 'bytes': len(b),
                'records': sum(1 for _ in open(os.path.join(C, name), encoding='utf-8'))}
    mf['phase4_typing'] = {
        'scope_statement': '类型化是「起草+二读」的判断层，不是 kernel 证明层；'
                           '证明只覆盖 art_id 实在与恒等式',
        'docs': len(A_IDS), 'articles_typed': len(arts),
        'files': {n: ident(n) for n in ('rules.jsonl', 'checks/typing-coverage.json',
                                        'checks/typing-llm-drafts.jsonl')
                  if os.path.exists(os.path.join(C, n))},
        'type_totals': coverage['totals'],
    }
    json.dump(mf, open(mf_path, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)

    print('rules.jsonl：%d 条（类型 %s；起草 %s）' % (
        len(rules), coverage['totals'], coverage['draft_source']))
    print('覆盖度表 → checks/typing-coverage.json；manifest.phase4_typing 已更新')


if __name__ == '__main__':
    main()