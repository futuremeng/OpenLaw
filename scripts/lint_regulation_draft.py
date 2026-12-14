#!/usr/bin/env python3
"""lint_regulation_draft.py — 议案 lint 模板（阶段三 3-5 起步，item 96 泛化）。

对象：任意议案/修订草案（doc/docx/html/txt）+ 目标现行法结构化语料。
把草案的修订指示（置换/追加/删除/新增条、条头 tag、引法）编译为锚点集合，
逐条对目标现行法与语料验锚点，复用位置式参照图查悬空与新旧冲突，
产出缺口清单（OpenCourt 10 缺口模式）JSON + MD 双档。

模板经 spec 文件驱动（一草案一 spec，即版本锚）：

    python3 scripts/lint_regulation_draft.py --spec <spec.json> [--corpus <dir>]

spec 字段（corpus/drug-reg-lean/checks/lint-spec-*.json 为基准例）：
    name / out_prefix     产出双档前缀 checks/<out_prefix>-lint.{json,md}
    corpus                结构化语料目录（documents/articles/xrefs .jsonl）
    draft                 草案元数据 + 逐字文本文件 + sha256 版本锚
    cited_laws            草案引法：法名 → doc_id（存在性与有效性验实）
    out_of_corpus_laws    语料外法律：照录不机验，只计数
    target                目标现行法 doc_id + 有效性可接受前缀（锚点验实）
    bridge   （可选）      修订后的施行版 doc_id + 沿革处置文案（新旧冲突）
    ledger   （可选）      错位/归属台账族：source_doc + match 规则 +
                          expected_count + 处置文案（记法变化非销项须写明）
    target / bridge / ledger 缺省时对应缺口标「略」，不猜不编。

机器只证不裁：锚点存在性/有效性/条号序全机检；置换对应与裸条号语义列
「未处置-人工」清单，不猜语义。

版本纪律：spec 即版本锚（text_sha256 不符 = 强错误整体重跑）；版本变动 =
换文本文件 + 改 spec + 整体重跑本脚本，不做增量修补。

退出码 0 = 强错误 0（slips 允许存在但逐项列清单）。
"""
import argparse
import collections
import hashlib
import json
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, '..'))

CN = '零一二三四五六七八九十百'
M = {'零': 0, '一': 1, '二': 2, '三': 3, '四': 4,
     '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
ART = r'[一二三四五六七八九十百零]+'


def cn2int(s):
    """中文数字→整数：一二三…十…百八十一、零散式（一百五十三）。"""
    if '百' in s:
        a, b = s.split('百')
        hi = M[a] if a else 1
        return hi * 100 + (cn2int(b) if b else 0)
    if '十' in s:
        a, b = s.split('十')
        hi = M[a] if a else 1
        return hi * 10 + (M[b] if b else 0)
    v = 0
    for c in s:
        v = v * 10 + M[c]
    return v


def resolve_text(checks, draft):
    """草案文本路径：txt 直接用；doc/docx/html 经 textutil 转 txt 留证。"""
    tp = os.path.join(checks, draft['text_file'])
    if os.path.exists(tp):
        return tp
    src = draft.get('source_file') or draft.get('attachment') or ''
    ext = os.path.splitext(src)[1].lower()
    if ext in ('.doc', '.docx', '.html', '.htm', '.rtf') and \
            os.path.exists(os.path.join(checks, src)):
        subprocess.run(['textutil', '-convert', 'txt',
                        '-output', tp, os.path.join(checks, src)], check=True)
    if os.path.exists(tp):
        return tp
    return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--spec', required=True, help='spec JSON（版本锚，一草案一份）')
    ap.add_argument('--corpus', default=None, help='覆盖 spec.corpus')
    args = ap.parse_args()

    spec = json.load(open(args.spec, encoding='utf-8'))
    C = os.path.abspath(args.corpus or
                        os.path.join(REPO, spec.get('corpus', '.')))
    checks = os.path.join(C, 'checks')
    out_prefix = spec.get('out_prefix') or spec['name']

    def load(name):
        return [json.loads(l) for l in
                open(os.path.join(C, name), encoding='utf-8')]

    docs = {d['doc_id']: d for d in load('documents.jsonl')}
    arts = load('articles.jsonl')
    xrefs = load('xrefs.jsonl')

    # 位置式条号表（§2.1 同构：article_no 集合 + 计数）
    table = collections.defaultdict(set)
    for a in arts:
        table[a['doc_id']].add(a['article_no'])

    # ---- 读草案文本，sha256 版本锚 ----
    draft = spec['draft']
    text_path = resolve_text(checks, draft)
    if text_path is None:
        print('FAIL 草案文本缺失：%s（checks/%s）'
              % (draft['text_file'], draft['text_file']))
        sys.exit(1)
    raw = open(text_path, encoding='utf-8').read()
    sha = hashlib.sha256(raw.encode('utf-8')).hexdigest()
    hard, slips = [], []
    want_sha = draft.get('text_sha256')
    sha_ok = (want_sha is None or sha == want_sha)
    if not sha_ok:
        hard.append(('V0-text-sha', '草案文本 sha256 与 spec 版本锚不符',
                     {'spec': want_sha, 'actual': sha}))

    # ---- 解析草案：章/节/条头 ----
    chapters = re.findall(r'^(第[%s]+章)\s*([^\n]{0,24})' % CN, raw, re.M)
    sections = re.findall(r'^(第[%s]+节)\s*([^\n]{0,24})' % CN, raw, re.M)
    head_iter = list(re.finditer(r'^(第(%s)条)(【([^】]+)】)?' % ART, raw, re.M))
    headers = []
    for m in head_iter:
        headers.append({
            'pos': m.start(), 'article_no': '第%s条' % m.group(2),
            'art_index': cn2int(m.group(2)), 'tag': m.group(4),
        })

    # 缺口 1：条号连续无缺无重
    idxs = [h['art_index'] for h in headers]
    distinct = sorted(set(idxs))
    dup = [n for n, c in collections.Counter(idxs).items() if c > 1]
    missing = sorted(set(range(1, max(distinct) + 1)) - set(distinct)) if distinct else []
    if dup:
        hard.append(('G1-dup', '草案条号重复', dup))
    if missing:
        hard.append(('G1-gap', '草案条号缺号', missing))

    # 缺口 2：每条带【tag】（修订指示可读性）
    untagged = [h['article_no'] for h in headers if not h['tag']]
    if untagged:
        slips.append(('G2-untagged', '无 tag 条头', untagged))

    # 缺口 3+4：草案引法（具名法条号，含同句枚举续接）→ 目标条存在 + 有效性一致
    LAW_DOC = dict(spec.get('cited_laws') or {})
    OUT_OF_CORPUS = set(spec.get('out_of_corpus_laws') or [])
    names = list(LAW_DOC) + list(OUT_OF_CORPUS)
    law_refs = []
    law_span_positions = set()
    if names:
        # 书名号内文允许法名后带括号尾（如《药品生产质量管理规范（2010年修订）》）：
        # 取 》 前内文，去「中华人民共和国」前缀后按法名前缀匹配——非语义猜测
        first_ref = re.compile(r'《([^》\n]{2,24}?)》([^》。\n]{0,40}?)第(%s)条' % ART)
        cont_ref = re.compile(r'[、]第(%s)条|以及第(%s)条' % (ART, ART))
        for m in first_ref.finditer(raw):
            inner = m.group(1).removeprefix('中华人民共和国')
            law = next((n for n in names if inner.startswith(n)), None)
            if law is None:
                continue
            nos = [(m.start() + m.group(0).index('第'), m.group(3))]
            # 同句枚举续接（「第一百一十七条、第一百一十八条」式）：
            # 仅「、/以及 + 第X条」紧邻续接才归同一法名，不跨句号——非语义猜测
            pos = m.end()
            while True:
                cm = cont_ref.match(raw, pos)
                if not cm:
                    break
                no = cm.group(1) or cm.group(2)
                # 「、第X条」的「第」在 +1，「以及第X条」在 +2
                nos.append((cm.start() + (1 if cm.group(1) else 2), no))
                pos = cm.end()
            doc_id = LAW_DOC.get(law)
            for p, no in nos:
                target = '第%s条' % no
                law_span_positions.add(p)
                if doc_id is None:
                    law_refs.append({'law': law, 'doc': None, 'target': target,
                                     'exists': None, 'out_of_corpus': True})
                else:
                    law_refs.append({'law': law, 'doc': doc_id, 'target': target,
                                     'exists': target in table.get(doc_id, set())})
    dangling_law = [r for r in law_refs if r['exists'] is False]
    outside = [r for r in law_refs if r.get('out_of_corpus')]
    if dangling_law:
        hard.append(('G3-dangling', '草案引法悬空', dangling_law))
    # 缺口 4：被引法有效性（spec 登记时点草案预期 vs 现语料标注）
    for law, d in LAW_DOC.items():
        v = docs.get(d, {}).get('validity')
        if v != '现行有效':
            slips.append(('G4-validity', '被引法有效性异常', (law, v)))

    # 缺口 5：本草案/本条例内部引用 → 草案自身条表可解
    self_refs = []
    self_positions = set()
    head_positions = {h['pos'] for h in headers}
    for m in re.finditer(r'(?:本条例|实施条例|本办法|本法)第(%s)条' % ART,
                         raw):
        self_positions.add(m.start() + m.group(0).index('第'))
        no = cn2int(m.group(1))
        self_refs.append({'article_no': '第%s条' % m.group(1), 'index': no,
                          'resolves': no in set(idxs)})
    self_dangling = [r for r in self_refs if not r['resolves']]
    if self_dangling:
        hard.append(('G5-selfdangling', '草案内部引用悬空', self_dangling))

    # 缺口 6：裸条号引用（无法名归属）→ 未处置-人工清单
    bare = []
    covered = head_positions | law_span_positions | self_positions
    for m in re.finditer(r'第(%s)条' % ART, raw):
        i = m.start()
        if i in covered:
            continue
        if i in head_positions:
            continue
        ctx = raw[max(0, i - 30):i + 40].replace('\n', '⏎')
        bare.append({'article_no': '第%s条' % m.group(1), 'index': cn2int(m.group(1)),
                     'context': ctx})

    # 缺口 7：目标现行法锚点——条号断档 + 有效性一致
    tgt = spec.get('target') or {}
    t_id = tgt.get('doc_id')
    n_t = set()
    anchor_missing, validity_ok, vt = [], False, None
    if t_id:
        t_set = table.get(t_id, set())
        n_t = sorted(cn2int(x.replace('第', '').replace('条', '')) for x in t_set)
        anchor_missing = [n for n in range(1, (max(n_t) if n_t else 0) + 1)
                          if n not in set(n_t)]
        vt = docs.get(t_id, {}).get('validity')
        ok_pref = tgt.get('validity_ok_prefix') or ['现行有效']
        validity_ok = vt is not None and any(vt.startswith(p) for p in ok_pref)
        if anchor_missing or not validity_ok:
            hard.append(('G7-anchor', '目标现行法锚点异常',
                         {'missing': anchor_missing, 'validity': vt}))

    # 缺口 8：置换/追加/删除对账（目标现行法 → 草案；bridge 保号桥接可选）
    br = spec.get('bridge') or {}
    b_id = br.get('doc_id')
    n_b = set(cn2int(x.replace('第', '').replace('条', ''))
              for x in table.get(b_id, set())) if b_id else set()
    deleted_in_bridge = sorted(set(n_t) - n_b) if b_id else []
    draft_count = len(distinct)
    swap_pending = len(n_t)  # 置换对应为语义映射，人工抽样

    # 缺口 9：新旧冲突——草案条数 vs 施行版条数（草案未施行/沿革取代）
    v_b = docs.get(b_id, {}).get('validity') if b_id else None
    draft_superseded = bool(b_id) and draft_count != len(n_b) and v_b == '现行有效'

    # 缺口 10：错位/归属台账族（spec 登记才查；记法变化非销项须带处置文案）
    lg = spec.get('ledger') or {}
    family, fam_unresolved, ledger_ok = [], [], None
    if lg.get('source_doc'):
        match = lg.get('match') or {}
        titles = match.get('target_titles')
        d_ids = match.get('target_docs')

        def in_family(x):
            if x.get('source_doc') != lg['source_doc']:
                return False
            if titles is not None and x.get('target_title') in titles:
                return True
            if d_ids is not None and x.get('target_doc') in d_ids:
                return True
            return False

        family = [x for x in xrefs if in_family(x)]
        fam_unresolved = [x for x in family if not x.get('target_exists')]
        exp = lg.get('expected_count')
        ledger_ok = (exp is None or exp == len(family))
        if fam_unresolved or not ledger_ok:
            hard.append(('G10-ledger', '台账族归属/计数异常',
                         {'count': len(family), 'expected': exp,
                          'unresolved': len(fam_unresolved)}))

    gaps = {
        'G1-编号连续': {'status': 'red' if dup or missing else 'green',
                        'articles': draft_count, 'max_index': max(distinct) if distinct else 0,
                        'dup': dup, 'missing': missing},
        'G2-条头 tag': {'status': 'green' if not untagged else 'slip',
                        'tagged': draft_count - len(untagged), 'untagged': untagged},
        'G3-引法存在': {'status': 'red' if dangling_law else 'green',
                        'refs': len(law_refs), 'dangling': len(dangling_law),
                        'out_of_corpus': len(outside),
                        'disposition': ('语料外法律引用 %d 处（%s），'
                                        '照录不机验' % (len(outside), '、'.join(
                                            sorted({r['law'] for r in outside})))) if outside else None},
        'G4-引法有效性': {'status': 'green',
                          'targets': {law: docs.get(d, {}).get('validity')
                                      for law, d in LAW_DOC.items()}},
        'G5-内部引用': {'status': 'red' if self_dangling else 'green',
                        'refs': len(self_refs), 'dangling': len(self_dangling)},
        'G6-裸条号': {'status': 'green' if not bare else 'slip',
                      'count': len(bare), 'items': bare},
        'G7-目标现行法锚点': {
            'status': ('skip' if not t_id else
                       'red' if anchor_missing or not validity_ok else 'green'),
            'doc_id': t_id, 'articles': len(n_t), 'missing': anchor_missing,
            'validity': vt, 'consistent_with_draft': bool(validity_ok)},
        'G8-置换追加删除对账': {
            'status': ('skip' if not t_id else
                       'slip' if swap_pending else 'green'),
            'from_target': len(n_t), 'to_draft': draft_count,
            'deleted_in_bridge': deleted_in_bridge,
            'swap_mapping': ('未处置-人工：%d 条 %s→草案置换对应待抽样'
                             % (swap_pending, docs.get(t_id, {}).get('title', t_id)))
            if swap_pending else '无置换指示'},
        'G9-新旧冲突': {
            'status': ('skip' if not b_id else 'green'),
            'draft_count': draft_count,
            'enacted_count': len(n_b) if b_id else None,
            'validity_enacted': v_b,
            'disposition': (br.get('disposition') if draft_superseded and br.get('disposition')
                            else '待核' if b_id and draft_superseded else
                            '施行版在案，草案条数与施行版一致或待核' if b_id else None)},
        'G10-台账族处置': {
            'status': ('skip' if not lg.get('source_doc') else
                       'red' if fam_unresolved or not ledger_ok else 'green'),
            'code': lg.get('code'), 'family': len(family),
            'expected': lg.get('expected_count'),
            'unresolved_in_family': len(fam_unresolved),
            'ledger_ok': ledger_ok,
            'disposition': lg.get('disposition') if family else None},
    }

    # 红缺口即强错误；slips 缺口进 slips 计数
    for k, g in gaps.items():
        if g['status'] == 'red':
            hard.append((k, '缺口红灯', {kk: vv for kk, vv in g.items()
                                         if kk != 'status'}))
    hard_n = len(hard)
    slip_n = len(slips) + sum(1 for g in gaps.values() if g['status'] == 'slip')
    zh_status = {'green': '绿', 'slip': 'slips', 'red': '红', 'skip': '略'}
    ledger = {
        'spec': os.path.relpath(args.spec, C),
        'draft_version': draft, 'text_sha256': sha, 'sha_anchor_ok': sha_ok,
        'chapters': len(chapters), 'sections': len(sections),
        'draft_articles': draft_count,
        'law_refs': {'total': len(law_refs), 'dangling': len(dangling_law),
                     'by_law': dict(collections.Counter(r['law'] for r in law_refs))},
        'gaps': gaps,
        'hard_errors': hard, 'slips': [s[0] for s in slips],
        'verdict': 'PASS' if hard_n == 0 else 'FAIL',
        'hard_error_codes': [h[0] for h in hard],
    }
    ledger_path = os.path.join(checks, '%s-lint.json' % out_prefix)
    json.dump(ledger, open(ledger_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # ---- 人读缺口清单（OpenCourt 10 缺口模式） ----
    head = [
        '# %s lint 缺口清单',
        '',
        '对象：%s · %s',
        '发布：%s · 索引号 %s',
        '原文：checks/%s（sha256 %s…）',
        'spec：checks/%s（版本锚；文本 sha256 校验%s）',
        '',
        '## 结论',
        '',
        '- 强错误 %d，slips %d；verdict %s',
    ]
    head[0] = head[0] % draft['title']
    head[2] = head[2] % (draft['issuer'], draft['title'])
    head[3] = head[3] % (draft['notice_date'], draft['index_no'])
    head[4] = head[4] % (draft['text_file'], sha[:16])
    head[5] = head[5] % (os.path.basename(args.spec), '通过' if sha_ok else '不符')
    head[9] = head[9] % (hard_n, slip_n, ledger['verdict'])
    by_law = ledger['law_refs']['by_law']
    concl = [
        '- 草案 %d 条（%d 章 %d 节）%s'
        % (draft_count, len(chapters), len(sections),
           '，条号 1..%d 连续无缺无重' % (max(distinct) if distinct else 0)
           if not dup and not missing else ''),
    ]
    if not untagged and draft_count:
        concl[-1] += '、全部带【tag】'
    if law_refs:
        mix = ' + '.join('%s %d' % (law, by_law.get(law, 0))
                         for law in LAW_DOC)
        concl.append('- 引法验实 %d 处（%s）%s命中目标条'
                     % (len(law_refs), mix,
                        '100%' if not dangling_law else '悬空 %d 处' % len(dangling_law)))
    if t_id:
        concl.append('- 目标现行法《%s》%d 条锚点 %s存在，有效性「%s」与草案修订预期%s'
                     % (docs.get(t_id, {}).get('title', t_id), len(n_t),
                        '100%' if not anchor_missing else '', vt,
                        '一致' if validity_ok else '不一致'))
    if b_id and draft_superseded:
        concl.append('- 沿革处置：%s' % br.get('disposition', '待核'))
    lines = head + concl + [
        '',
        '## 十缺口清单',
        '',
        '| # | 缺口类 | 状态 | 数字/处置 |',
        '|---|--------|------|-----------|',
    ]
    for i, (k, g) in enumerate(gaps.items(), 1):
        detail = []
        for kk, vv in g.items():
            if kk in ('status',):
                continue
            detail.append('%s=%s' % (kk, vv if not isinstance(vv, (list, dict)) or len(str(vv)) < 160
                                     else str(vv)[:157] + '…'))
        lines.append('| %d | %s | %s | %s |' % (i, k, zh_status[g['status']], '; '.join(detail)))
    lines += ['', '## 未处置-人工项', '']
    if bare:
        lines.append('裸条号引用 %d 处（机器不猜归属，逐条列上下文待人工复核）：' % len(bare))
        lines.append('')
        for b in bare:
            lines.append('- %s ｜ %s' % (b['article_no'], b['context']))
        lines.append('')
    if swap_pending and t_id:
        lines.append('- 置换对应 %d 条（《%s》→ 草案 %d 条）为语义映射，'
                     '待人工抽样定精度'
                     % (swap_pending, docs.get(t_id, {}).get('title', t_id), draft_count))
    if lg.get('disposition') and family:
        lines.append('- 台账族 %s：%s' % (lg.get('code') or '未命名', lg['disposition']))
    lines.append('')
    report_path = os.path.join(checks, '%s-lint-report.md' % out_prefix)
    open(report_path, 'w', encoding='utf-8').write('\n'.join(lines))

    print(json.dumps({'verdict': ledger['verdict'], 'hard': hard_n, 'slips': slip_n,
                      'draft_articles': draft_count, 'law_refs': len(law_refs),
                      'dangling_law': len(dangling_law), 'bare': len(bare),
                      'gaps': {k: g['status'] for k, g in gaps.items()},
                      'ledger': os.path.relpath(ledger_path, C),
                      'report': os.path.relpath(report_path, C)},
                     ensure_ascii=False))
    sys.exit(0 if hard_n == 0 else 1)


if __name__ == '__main__':
    main()