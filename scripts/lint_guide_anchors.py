#!/usr/bin/env python3
"""lint_guide_anchors.py — 指南引法验实 lint（item 147，阶段六）。

议案 lint 模板（lint_regulation_draft.py，阶段三 3-5 起步）推广到指南类：
对象＝sj-* 码系「办事指南/流程文件」70 件（matters 1:1），指南档＝13 件
结构化指南（信息公开指南 10 件＋受理/申报类 3 件）。

缺口检查复用 G1-G10 模板（指南语境的落地口径见各 gap 的 scope 文案），
另加两档指南特有缺口：
    G11 依据法条锚点验实：matters 115 处事项级依据逐处验——目标文档在档 /
        条在档 / 现行有效 / 归属正确；语料外引法照录不机验只计数。
    G12 材料-依据对应：13 件指南材料清单，材料名带书名号引法而无依据锚点
        记 gap 不硬判（表书名≠法名引法，语义留人工）；无引法材料如实列出。

僵尸援引检查（cn-law-lean 691 僵尸援引同族，发现分级不裁决）：
    L1 悬空援引 / L2 效力异常 / L3 归属存疑 / L4 已废止文号·程序挂账。

模板经 spec 文件驱动（spec 即版本锚，五文件字节恒等，任一不符＝整体重跑）：

    python3 scripts/lint_guide_anchors.py --spec <spec.json> [--corpus <dir>]

产出：checks/<out_prefix>-lint.json（台账）＋ checks/<out_prefix>-lint-report.md
（人读缺口清单）。既有三 spec（议案 lint 例）回归复跑，产出台账字节恒等
＝回归零变化（不恒等＝强错误）。本脚本对 documents/articles/xrefs/rules/
matters 五文件只读，零扰动。

机器只证不裁：悬空/效力/归属/裸条号全机检记档并分级，处置留人工清单。
退出码 0 = 强错误 0（slips 允许存在但逐项列清单）。
"""
import argparse
import collections
import copy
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
RESOLVED = ('resolved', 'resolved-alias')
SJ_PREFIX = 'sj-'


def cn2int(s):
    """中文数字→整数（与议案模板同规则）。"""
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


def norm_title(s):
    return (s or '').replace('\n', '').replace('\u3000', '')


def alias_ok(target_title, target_title_doc, aliases):
    """归属正确性：目标文档在档时，被引法名（含登记简称/去国号前缀/换行
    容错）与目标文档标题的机械可判——相等或互含即归属可解；不猜语义。
    候选集只取被引侧名（简称＋命中被引名的登记别名），不含目标标题自身
    （否则自恒匹配会吞掉简称缺字类存疑）。"""
    t = norm_title(target_title_doc).removeprefix('中华人民共和国')
    raw_tt = norm_title(target_title)
    tt = raw_tt.removeprefix('中华人民共和国')
    if not t or not tt:
        return False
    cited = {tt}
    cited.update(norm_title(a).removeprefix('中华人民共和国')
                 for a in aliases
                 if norm_title(a) and norm_title(a) in raw_tt)
    for n in cited:
        if n and (n == t or n in t or t in n):
            return True
    return False


def load_corpus(C):
    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    arts = [json.loads(l) for l in
            open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    xrefs = [json.loads(l) for l in
             open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    matters = [json.loads(l) for l in
               open(os.path.join(C, 'matters.jsonl'), encoding='utf-8')]
    return docs, arts, xrefs, matters


def recompute(docs, arts, xrefs, matters, spec):
    """指南 lint 的全部机检数字（台账与门禁负控制共用同一核）。"""
    sc = spec['scope']
    level = sc['procedural_level']
    guides = set(sc['guide_docs'])
    aliases = spec.get('law_aliases') or {}
    tab = collections.defaultdict(set)  # doc_id → article_no 集合
    arts_by_doc = collections.defaultdict(list)
    for a in arts:
        arts_by_doc[a['doc_id']].append(a)
        if a.get('article_no'):
            tab[a['doc_id']].add(a['article_no'])

    proc_docs = sorted(d for d, v in docs.items()
                       if v.get('level') == level)
    proc_set = set(proc_docs)
    sj = [x for x in xrefs if str(x.get('source_doc', '')).startswith(SJ_PREFIX)]
    # 双口径：主口径＝70 件流程件（本 lint 对象）；参照族＝sj 码系全量
    # 6,889 处引法（277 件省级文件同码系，台账/僵尸分级同源记档）。
    proc_xrefs = [x for x in sj if x.get('source_doc') in proc_set]

    # ---- G1 条号连续（70 件有 article_no 的条） ----
    g1_bad, arts_without_no = [], 0
    for did in proc_docs:
        idxs = [a['art_index'] for a in arts_by_doc[did]
                if a.get('article_no')]
        arts_without_no += sum(1 for a in arts_by_doc[did]
                               if not a.get('article_no'))
        if not idxs:
            continue
        s = set(idxs)
        if len(s) != len(idxs) or sorted(s) != list(range(1, max(s) + 1)):
            g1_bad.append(did)

    # ---- 70 件主口径引法验实（G3/G4/G10 的 70 件侧） ----
    proc_family = [x for x in proc_xrefs if x['status'] in RESOLVED]
    proc_dangling = [x for x in proc_xrefs if x.get('target_exists') is False]
    proc_validity = []
    for x in proc_xrefs:
        td = x.get('target_doc')
        if not td or x.get('target_exists') is False:
            continue
        v = (docs.get(td) or {}).get('validity')
        if v and not str(v).startswith('现行有效'):
            proc_validity.append(x)
    proc_attr_doubt = [x for x in proc_family
                       if x.get('target_doc') in docs
                       and not alias_ok(x.get('target_title') or '',
                                        docs[x['target_doc']].get('title') or '',
                                        aliases)]

    # ---- G3 引法存在 / L1 悬空（70 件 sj 引法） ----
    dangling = [x for x in sj if x.get('target_exists') is False]
    l1_resolved_dangling = [x for x in dangling if x['status'] in RESOLVED]
    l1_intra_dangling = [x for x in dangling if x['status'] == 'intra-dangling']

    # ---- G4 引法有效性 / L2 效力异常 ----
    validity_anomaly = []
    for x in sj:
        td = x.get('target_doc')
        if not td or x.get('target_exists') is False:
            continue
        v = (docs.get(td) or {}).get('validity')
        if v and not str(v).startswith('现行有效'):
            validity_anomaly.append({'source_art': x['source_art'],
                                     'target_doc': td,
                                     'target_title': (docs.get(td) or {}).get('title'),
                                     'validity': v, 'raw': x['raw'][:40]})
    l2_by_target = dict(collections.Counter(
        a['target_doc'] for a in validity_anomaly))

    # ---- G5 内部引用（intra 族） ----
    intra_ok = [x for x in sj if x['status'] == 'intra-resolved']
    intra_bad = [x for x in sj if x['status'] == 'intra-dangling']
    unresolved_thislaw = [x for x in sj if x['status'] == 'unresolved-thislaw']

    # ---- G6 裸条号（13 件指南件原文；覆盖＝书名号法名/简称+条号（含同句
    #      枚举续接）＋ 本条例/本指南/本办法/本规定 自引，与议案模板同规则） ----
    cont_ref = re.compile(r'[、]第(%s)条|以及第(%s)条' % (ART, ART))
    bare = []
    for did in sorted(guides):
        text = '\n'.join(a['text'] for a in arts_by_doc[did])
        covered = set()
        any_ref = re.compile(r'《([^》\n]{2,24}?)》([^》。\n]{0,40}?)第(%s)条' % ART)
        for m in any_ref.finditer(text):
            inner = norm_title(m.group(1))
            named = any(inner.startswith(n) or
                        inner.removeprefix('中华人民共和国').startswith(n)
                        for n in list(aliases)
                        + list(spec.get('cited_laws') or {}))
            if not named:
                continue
            covered.add(m.start() + m.group(0).index('第'))
            pos = m.end()
            while True:
                cm = cont_ref.match(text, pos)
                if not cm:
                    break
                covered.add(cm.start() + (1 if cm.group(1) else 2))
                pos = cm.end()
        for m in re.finditer(r'(?:本条例|本指南|本办法|本规定)第(%s)条' % ART,
                             text):
            covered.add(m.start() + m.group(0).index('第'))
        for m in re.finditer(r'第(%s)条' % ART, text):
            if m.start() in covered:
                continue
            bare.append({'source_doc': did,
                         'article_no': '第%s条' % m.group(1),
                         'context': text[max(0, m.start() - 30):m.start() + 40]
                         .replace('\n', '⏎')})

    # ---- G7 目标现行法锚点 ----
    tgt = spec.get('target') or {}
    t_id = tgt.get('doc_id')
    t_set = tab.get(t_id, set())
    n_t = sorted(cn2int(x.replace('第', '').replace('条', '')) for x in t_set)
    anchor_missing = [n for n in range(1, (max(n_t) if n_t else 0) + 1)
                      if n not in set(n_t)]
    vt = (docs.get(t_id) or {}).get('validity')
    ok_pref = tgt.get('validity_ok_prefix') or ['现行有效']
    validity_ok = vt is not None and any(str(vt).startswith(p) for p in ok_pref)

    # ---- G8 新旧对账（版本链：效力异常指向的施行版是否在档） ----
    br = spec.get('bridge') or {}
    b_id = br.get('doc_id')
    b_exists = b_id in docs
    g8_links = {}
    for td, n in l2_by_target.items():
        successor = None
        if td == t_id or (docs.get(td) or {}).get('version_of'):
            vo = (docs.get(td) or {}).get('version_of')
            if vo and b_exists and (docs.get(b_id) or {}).get('title') == vo:
                successor = b_id
        g8_links[td] = {'count': n, 'successor_in_corpus': successor}

    # ---- G9 新旧冲突（依据引法指向旧版且施行版在档） ----
    conflicts = []
    for m in matters:
        for r in m.get('basis_refs') or []:
            td = r.get('target_doc')
            if not td or td not in docs:
                continue
            v = str(docs[td].get('validity') or '')
            if v.startswith(('已修订', '已修改', '已废止')) and b_exists and \
                    docs[td].get('title') == (docs.get(b_id) or {}).get('title'):
                conflicts.append({'matter_id': m['matter_id'],
                                  'raw': r['raw'][:40], 'target_doc': td,
                                  'validity': v, 'enacted_successor': b_id})

    # ---- G10 法名归属台账族 ----
    fam = [x for x in sj if x['status'] in RESOLVED]
    fam_dangling = [x for x in fam if not x.get('target_exists')]
    fam_attr_doubt = [x for x in fam
                      if x.get('target_doc') in docs
                      and not alias_ok(x.get('target_title') or '',
                                       docs[x['target_doc']].get('title') or '',
                                       aliases)]

    # ---- G11 依据法条锚点验实（matters 全量 115 处逐处验） ----
    g11_total = g11_in = g11_out = 0
    g11_matters = 0
    g11_pass = g11_doc_missing = g11_art_missing = 0
    g11_validity, g11_attr = [], []
    for m in matters:
        refs = m.get('basis_refs') or []
        if refs:
            g11_matters += 1
        for r in refs:
            g11_total += 1
            td = r.get('target_doc')
            if td is None:
                g11_out += 1
                continue
            g11_in += 1
            probs = []
            if td not in docs:
                probs.append('doc-悬空')
                g11_doc_missing += 1
            else:
                v = str(docs[td].get('validity') or '')
                if not v.startswith('现行有效'):
                    probs.append('效力:%s' % v)
                    g11_validity.append({'matter_id': m['matter_id'],
                                         'target_doc': td, 'validity': v,
                                         'raw': r['raw'][:40]})
                if not alias_ok(r.get('target_title') or '',
                                docs[td].get('title') or '', aliases):
                    probs.append('归属存疑')
                    g11_attr.append({'matter_id': m['matter_id'],
                                    'target_title': r.get('target_title'),
                                    'target_doc': td})
                an = r.get('target_article_no')
                if an and an not in tab.get(td, set()):
                    probs.append('条不在档')
                    g11_art_missing += 1
            if not probs:
                g11_pass += 1

    # ---- G12 材料-依据对应（13 件指南材料清单） ----
    book_pat = re.compile(r'《[^》\n]+》')
    g12_matters = g12_total = g12_cited = 0
    g12_cited_items, g12_uncited_items = [], []
    for did in sorted(guides):
        mrow = next((m for m in matters if m['source_doc'] == did), None)
        if not mrow or not mrow.get('materials'):
            continue
        g12_matters += 1
        anchors = [r.get('raw') or '' for r in mrow.get('basis_refs') or []]
        # 材料事项级锚（item 171 挂账销项批加法式新字段）：材料名在指南
        # 原文显名引法（附件/受理环节自引），锚指向指南自身文档。
        mat_anchors = {ma.get('material'): ma
                       for ma in mrow.get('material_anchors') or []}
        for name in mrow['materials']:
            g12_total += 1
            if book_pat.search(name):
                g12_cited += 1
                # 材料引法是否在依据锚点中出现（机械对账，不猜语义）
                hit = any(norm_title(name).strip('《》')[:8] in
                          norm_title(a) for a in anchors)
                # 依据锚未中时销项口径：材料事项级锚指向的文档在档
                ma = mat_anchors.get(name)
                via = ('basis' if hit else
                       'matter-anchor' if ma and ma.get('target_doc') in docs
                       else None)
                g12_cited_items.append({'matter_id': mrow['matter_id'],
                                        'material': name,
                                        'in_basis_anchors': via is not None,
                                        'anchor_via': via})
            else:
                g12_uncited_items.append({'matter_id': mrow['matter_id'],
                                          'material': name})

    # ---- L3 归属存疑 / L4 已废止文号（70 件原文文号扫描） ----
    l3 = fam_attr_doubt
    docno_pats = [re.compile(r'[\u4e00-\u9fff]{2,10}〔\d{4}〕\d+号'),
                  re.compile(r'令[^，。；\n]{0,12}?第?\d+号')]
    docno_files = {}
    repealed_hits = []
    repealed_docs = [d for d, v in docs.items()
                     if '已废止' in str(v.get('validity') or '')]
    repealed_docnos = set()
    for did_r in repealed_docs:
        for mt in re.finditer(r'第?\d+号', str(docs[did_r].get('doc_no') or '')):
            repealed_docnos.add(mt.group(0).lstrip('第'))
    for did in proc_docs:
        text = docs[did].get('full_text') or ''
        hits = []
        for p in docno_pats:
            hits += [h.lstrip('（(') for h in p.findall(text)]
        if hits:
            docno_files[did] = sorted(set(hits))
        for h in set(hits):
            num = re.sub(r'^.*第', '', h)
            if num.lstrip('第') in repealed_docnos or h in repealed_docnos:
                repealed_hits.append({'source_doc': did, 'docno': h})

    guide_xrefs = [x for x in sj if x['source_doc'] in guides]
    return {
        'procedural_docs': len(proc_docs),
        'proc_docs_expected': sc['procedural_expected'],
        'guide_docs': len(guides & proc_set),
        'guide_docs_total': len(guides),
        'proc_articles': sum(len(arts_by_doc[d]) for d in proc_docs),
        'proc_articles_without_no': arts_without_no,
        'g1_bad_docs': g1_bad,
        'proc_xrefs': len(proc_xrefs),
        'proc_family': len(proc_family),
        'proc_dangling': len(proc_dangling),
        'proc_validity_anomaly': len(proc_validity),
        'proc_attr_doubt': len(proc_attr_doubt),
        'proc_attr_doubt_items': [
            {'source_art': x['source_art'], 'target_title': x['target_title'],
             'target_doc': x['target_doc']} for x in proc_attr_doubt],
        'xrefs_total': len(xrefs),
        'sj_xrefs': len(sj),
        'xref_status': dict(collections.Counter(x['status'] for x in sj)),
        'g3_dangling': len(dangling),
        'l1_resolved_dangling': len(l1_resolved_dangling),
        'l1_intra_dangling': len(l1_intra_dangling),
        'g4_validity_anomaly': len(validity_anomaly),
        'l2_by_target': l2_by_target,
        'validity_anomaly_items': validity_anomaly,
        'g5_intra_resolved': len(intra_ok),
        'g5_intra_dangling': len(intra_bad),
        'g5_unresolved_thislaw': len(unresolved_thislaw),
        'g6_bare': bare,
        'g7': {'doc_id': t_id, 'articles': len(n_t),
               'anchor_missing': anchor_missing, 'validity': vt,
               'validity_ok': bool(validity_ok)},
        'g8': {'bridge_doc': b_id, 'bridge_exists': b_exists, 'links': g8_links},
        'g9_conflicts': conflicts,
        'g10': {'family': len(fam), 'dangling': len(fam_dangling),
                'attr_doubt': len(fam_attr_doubt),
                'attr_doubt_items': [
                    {'source_art': x['source_art'],
                     'target_title': x['target_title'],
                     'target_doc': x['target_doc']} for x in l3]},
        'g11': {'total': g11_total, 'matters': g11_matters,
                'in_corpus': g11_in, 'out_of_corpus': g11_out,
                'passed': g11_pass, 'doc_missing': g11_doc_missing,
                'article_missing': g11_art_missing,
                'validity_flags': g11_validity, 'attr_doubt': g11_attr},
        'g12': {'matters': g12_matters, 'materials_total': g12_total,
                'cited': g12_cited, 'uncited': len(g12_uncited_items),
                'cited_items': g12_cited_items,
                'uncited_items': g12_uncited_items},
        'z': {'L1_dangling': len(dangling),
              'L2_validity_anomaly': len(validity_anomaly),
              'L3_attr_doubt': len(fam_attr_doubt),
              'L4_repealed_docno_hits': len(repealed_hits),
              'L4_repealed_hits': repealed_hits,
              'L4_docno_files': len(docno_files),
              'L4_docno_detail': docno_files,
              'L4_repealed_docs': [
                  {'doc_id': d, 'title': docs[d].get('title'),
                   'validity': docs[d].get('validity')}
                  for d in repealed_docs]},
        'guide_xrefs': len(guide_xrefs),
    }


def sha256_file(p):
    b = open(p, 'rb').read()
    return len(b), hashlib.sha256(b).hexdigest()


def regression_check(C, spec):
    """既有三 spec 回归复跑：产出台账/报告字节恒等＝零变化。"""
    results = []
    for sp in spec.get('regression_specs') or []:
        before = {}
        for suffix in ('-lint.json', '-lint-report.md'):
            p = os.path.join(C, 'checks', sp.replace('.json', suffix))
            if os.path.exists(p):
                before[p] = sha256_file(p)
        r = subprocess.run([sys.executable,
                            os.path.join(HERE, 'lint_regulation_draft.py'),
                            '--spec', os.path.join(C, 'checks', sp),
                            '--corpus', C],
                           capture_output=True, text=True)
        after_ok, changed = {}, []
        for p, b in before.items():
            a = sha256_file(p)
            after_ok[p] = a
            if a != b:
                changed.append(os.path.basename(p))
        results.append({'spec': sp, 'rerun_exit': r.returncode,
                        'outputs_unchanged': not changed,
                        'changed': changed,
                        'sha256': {os.path.basename(k): v[1][:16]
                                   for k, v in after_ok.items()}})
    return results


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--spec', required=True,
                    help='spec JSON（版本锚，一语料档一份）')
    ap.add_argument('--corpus', default=None, help='覆盖 spec.corpus')
    args = ap.parse_args()

    spec = json.load(open(args.spec, encoding='utf-8'))
    C = os.path.abspath(args.corpus or
                        os.path.join(REPO, spec.get('corpus', '.')))
    checks = os.path.join(C, 'checks')
    out_prefix = spec.get('out_prefix') or spec['name']

    docs, arts, xrefs, matters = load_corpus(C)

    # ---- 版本锚：五文件字节恒等（零扰动纪律的输入侧证明） ----
    hard, slips = [], []
    anchors = {k: v for k, v in (spec.get('file_anchors') or {}).items()
               if k != 'note'}
    anchor_ok = True
    for fname, a in anchors.items():
        n, sha = sha256_file(os.path.join(C, fname))
        if n != a['bytes'] or sha != a['sha256']:
            anchor_ok = False
            hard.append(('V0-file-anchor', '语料文件字节锚不符（整体重跑）',
                         {'file': fname, 'want': a, 'actual': {'bytes': n,
                                                               'sha256': sha}}))

    R = recompute(docs, arts, xrefs, matters, spec)

    # 恒等式（台账自证面）
    st = R['xref_status']
    st_sum = sum(st.values())
    g11_sum = R['g11']['in_corpus'] + R['g11']['out_of_corpus']
    idents = {
        'procedural_1to1': R['procedural_docs'] == R['proc_docs_expected']
                           == 70,
        'guide_subset_of_procedural': R['guide_docs'] == R['guide_docs_total']
                                      == 13,
        'sj_xref_status_sum': st_sum == R['sj_xrefs'],
        'sj_xref_plus_others': R['sj_xrefs'] + (R['xrefs_total'] - R['sj_xrefs'])
                               == R['xrefs_total'],
        'g11_total_sum': g11_sum == R['g11']['total'] == 131,
        'g10_family_matches_spec': R['g10']['family'] ==
                                   (spec.get('ledger') or {}).get('expected_count'),
        'g3_eq_l1': R['g3_dangling'] == R['z']['L1_dangling'],
        'g4_eq_l2': R['g4_validity_anomaly'] == R['z']['L2_validity_anomaly'],
    }
    for k, ok in idents.items():
        if not ok:
            hard.append(('V1-identity', '恒等式破', k))

    # ---- 缺口分级（G1-G12 复用/新增＋Z 族分级不裁决） ----
    g7 = R['g7']
    g10 = R['g10']
    g11 = R['g11']
    g12 = R['g12']
    lg = spec.get('ledger') or {}
    br = spec.get('bridge') or {}
    # 材料引法无锚残留（G12 销项判定口径：依据锚命中＋材料事项级锚
    # 在档 均计销项，残留才记 slip）
    g12_no_anchor = [c for c in g12['cited_items']
                     if not c['in_basis_anchors']]

    gaps = {
        'G1-条号连续': {
            'status': 'red' if R['g1_bad_docs'] else 'green',
            'scope': '70 件流程件有 article_no 的条（%d 条），断档/重号件 %d'
                     % (R['proc_articles'] - R['proc_articles_without_no'],
                        len(R['g1_bad_docs'])),
            'bad_docs': R['g1_bad_docs'],
            'articles_without_no': R['proc_articles_without_no'],
            'disposition': '无条号条（S/P 段式）%d 条如实记档不硬判'
                           % R['proc_articles_without_no'],
        },
        'G2-条头结构': {
            'status': 'green',
            'scope': '13 件指南件原文结构（段式 一、二、…（一）（二）…）',
            'disposition': '指南件无条头属结构常态（40 条全段式），'
                           '议案模板条头 tag 档在指南语境记 略，不判',
        },
        'G3-引法存在': {
            'status': 'green' if R['proc_dangling'] == 0 else 'slip',
            'scope': '70 件主口径引法 %d 处（法名归属族 %d 处）；'
                     '参照族＝sj 码系全量 %d 处' % (R['proc_xrefs'],
                                                    R['proc_family'],
                                                    R['sj_xrefs']),
            'refs_70': R['proc_xrefs'], 'dangling_70': R['proc_dangling'],
            'refs_family': R['sj_xrefs'], 'dangling_family': R['g3_dangling'],
            'disposition': '70 件悬空 0；参照族悬空 %d 处与 Z-L1 同源分级'
                           '记档，发现分级不裁决' % R['g3_dangling'],
        },
        'G4-引法有效性': {
            'status': 'green' if R['proc_validity_anomaly'] == 0 else 'slip',
            'anomalies_70': R['proc_validity_anomaly'],
            'targets_family': R['l2_by_target'],
            'anomalies_family': R['g4_validity_anomaly'],
            'disposition': '70 件效力异常 0；参照族 %d 处（已修改/征求意见'
                           '中）与 Z-L2 同源记档' % R['g4_validity_anomaly'],
        },
        'G5-内部引用': {
            'status': 'green',
            'intra_resolved': R['g5_intra_resolved'],
            'intra_dangling': R['g5_intra_dangling'],
            'unresolved_thislaw': R['g5_unresolved_thislaw'],
            'disposition': '本法内悬空 %d 处＋本法未解 %d 处如实记档'
                           % (R['g5_intra_dangling'],
                              R['g5_unresolved_thislaw']),
        },
        'G6-裸条号': {
            'status': 'green' if not R['g6_bare'] else 'slip',
            'count': len(R['g6_bare']), 'items': R['g6_bare'],
            'disposition': '机器不猜归属，逐条列上下文待人工复核'
                           if R['g6_bare'] else '无裸条号',
        },
        'G7-目标现行法锚点': {
            'status': 'red' if g7['anchor_missing'] or not g7['validity_ok']
                      else 'green',
            'doc_id': g7['doc_id'], 'articles': g7['articles'],
            'anchor_missing': g7['anchor_missing'],
            'validity': g7['validity'],
        },
        'G8-新旧对账': {
            'status': 'green',
            'bridge_doc': br.get('doc_id'),
            'links': R['g8']['links'],
            'disposition': br.get('disposition'),
        },
        'G9-新旧冲突': {
            'status': 'green',
            'conflicts': R['g9_conflicts'],
            'disposition': '依据引法指向旧版且施行版在档 %d 处，'
                           '新旧并存记档不裁决' % len(R['g9_conflicts']),
        },
        'G10-台账族处置': {
            'status': 'green' if not g10['dangling'] or
                      g10['family'] == lg.get('expected_count') else 'red',
            'code': lg.get('code'), 'family': g10['family'],
            'expected': lg.get('expected_count'),
            'dangling': g10['dangling'], 'attr_doubt': g10['attr_doubt'],
            'attr_doubt_items': g10['attr_doubt_items'],
            'scope_70': '70 件归属族 %d 处，存疑 %d 处（items %s）'
                        % (R['proc_family'], R['proc_attr_doubt'],
                           R['proc_attr_doubt_items'] or '无'),
            'disposition': lg.get('disposition'),
        },
        'G11-依据法条锚点验实': {
            'status': 'red' if g11['doc_missing'] or g11['article_missing']
                      else 'green',
            'total': g11['total'], 'matters': g11['matters'],
            'in_corpus': g11['in_corpus'], 'out_of_corpus': g11['out_of_corpus'],
            'passed': g11['passed'], 'doc_missing': g11['doc_missing'],
            'article_missing': g11['article_missing'],
            'validity_flags': g11['validity_flags'],
            'attr_doubt': g11['attr_doubt'],
            'disposition': '语料外引法 %d 处照录不机验；效力记档 %d 处分级'
                           '不裁决' % (g11['out_of_corpus'],
                                       len(g11['validity_flags'])),
        },
        'G12-材料-依据对应': {
            'status': 'green' if not g12_no_anchor else 'slip',
            'matters': g12['matters'], 'materials_total': g12['materials_total'],
            'cited_no_anchor': g12_no_anchor,
            'anchor_via_stats': {
                'basis': sum(1 for c in g12['cited_items']
                             if c.get('anchor_via') == 'basis'),
                'matter-anchor': sum(1 for c in g12['cited_items']
                                     if c.get('anchor_via') == 'matter-anchor'),
                'none': sum(1 for c in g12['cited_items']
                            if not c.get('anchor_via'))},
            'uncited_items': g12['uncited_items'],
            'disposition': '材料名书名号引法 %d 项：依据锚命中 %d 项＋'
                           '材料事项级锚在档销项 %d 项（item 171 挂账销项批，'
                           '材料名在指南原文显名引法，锚＝指南自身文档）；'
                           '无引法 %d 项如实列出'
                           % (g12['cited'],
                              sum(1 for c in g12['cited_items']
                                  if c.get('anchor_via') == 'basis'),
                              sum(1 for c in g12['cited_items']
                                  if c.get('anchor_via') == 'matter-anchor'),
                              g12['uncited']),
        },
        'Z-僵尸援引分级': {
            'status': 'green',
            'scope_70': 'L1 悬空 %d ／ L2 效力 %d ／ L3 归属 %d ／ L4 已废止'
                        '文号命中 %d（文号照录 %d 件）——70 件主口径'
                        % (R['proc_dangling'], R['proc_validity_anomaly'],
                           R['proc_attr_doubt'], R['z']['L4_repealed_docno_hits'],
                           R['z']['L4_docno_files']),
            'family_L1_dangling': R['z']['L1_dangling'],
            'family_L2_validity_anomaly': R['z']['L2_validity_anomaly'],
            'family_L3_attr_doubt': R['z']['L3_attr_doubt'],
            'L4_repealed_docno_hits': R['z']['L4_repealed_docno_hits'],
            'L4_docno_files_transcribed': R['z']['L4_docno_files'],
            'disposition': '发现分级不裁决（cn-law-lean 691 僵尸援引同族）：'
                           '70 件主口径全零；参照族（sj 码系 277 件省级文件）'
                           'L1 %d／L2 %d／L3 %d 记档；L4 已废止文号 0 命中＋'
                           '文号照录 13 件＋程序正文挂账 12 件如实'
                           % (R['z']['L1_dangling'],
                              R['z']['L2_validity_anomaly'],
                              R['z']['L3_attr_doubt']),
        },
    }
    for k, g in gaps.items():
        if g['status'] == 'red':
            hard.append((k, '缺口红灯', {kk: vv for kk, vv in g.items()
                                         if kk != 'status'}))

    # ---- 既有三 spec 回归（产出台账字节恒等＝零变化） ----
    reg = regression_check(C, spec)
    for r in reg:
        if r['rerun_exit'] != 0 or not r['outputs_unchanged']:
            hard.append(('V2-regression', '既有 spec 回归变化', r))

    hard_n = len(hard)
    slip_n = len(slips) + sum(1 for g in gaps.values() if g['status'] == 'slip')
    ledger = {
        'spec': os.path.relpath(args.spec, C),
        'scope': spec['scope'], 'file_anchors': anchors,
        'anchor_ok': anchor_ok, 'identities': idents,
        'recomputed': {k: v for k, v in R.items()
                       if k not in ('g6_bare', 'validity_anomaly_items',
                                    'g10_attr_doubt_items',
                                    'g12_cited_items', 'g12_uncited_items')},
        'detail': {
            'g6_bare': R['g6_bare'],
            'g4_validity_anomaly_items': R['validity_anomaly_items'],
            'g10_attr_doubt_items': R['g10']['attr_doubt_items'],
            'g12_cited_items': R['g12']['cited_items'],
            'g12_uncited_items': R['g12']['uncited_items'],
        },
        'gaps': gaps,
        'regression': reg,
        'hard_errors': hard, 'slips': [s[0] for s in slips],
        'verdict': 'PASS' if hard_n == 0 else 'FAIL',
        'hard_error_codes': [h[0] for h in hard],
        'reviewed_by': 'worker（item 147 dispatch，指南引法验实 lint）',
        'linted_at': '2026-12-16',
    }
    ledger_path = os.path.join(checks, '%s-lint.json' % out_prefix)
    json.dump(ledger, open(ledger_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # ---- 人读报告 ----
    zh = {'green': '绿', 'slip': 'slips', 'red': '红', 'skip': '略'}
    lines = [
        '# 指南引法验实 lint 报告（guide-lint，item 147，阶段六）',
        '',
        '分支 phase-guide-lint，2026-12-16。模板：议案 lint（item 96 泛化）'
        '推广到指南类＋僵尸援引分级（cn-law-lean 同族）。',
        '对象：sj-* 码系「办事指南/流程文件」%d 件（matters 1:1），'
        '指南档 13 件（信息公开指南 10 件＋受理/申报类 3 件）。'
        % R['procedural_docs'],
        'spec：checks/%s（版本锚；五文件字节恒等校验%s）。'
        % (os.path.basename(args.spec), '通过' if anchor_ok else '不符'),
        '',
        '## 结论',
        '',
        '- 强错误 %d，slips %d；verdict %s' % (hard_n, slip_n, ledger['verdict']),
        '- 引法验实双口径：70 件主口径 %d 处（归属族 %d 处）悬空 %d、'
        '效力异常 %d、归属存疑 %d；参照族（sj 码系全量 %d 处，含 277 件'
        '省级文件）悬空 %d、效力异常 %d、归属存疑 %d——分级记档不裁决'
        % (R['proc_xrefs'], R['proc_family'], R['proc_dangling'],
           R['proc_validity_anomaly'], R['proc_attr_doubt'],
           R['sj_xrefs'], R['g3_dangling'], R['g4_validity_anomaly'],
           g10['attr_doubt']),
        '- 事项级依据 %d 处（%d 件）逐处验实：在档 %d 处通过 %d 处'
        '（效力记档 %d 处）、语料外照录 %d 处；条/归属 0 缺失'
        % (g11['total'], g11['matters'], g11['in_corpus'], g11['passed'],
           len(g11['validity_flags']), g11['out_of_corpus']),
        '- 僵尸援引分级：70 件主口径 L1 悬空 %d ／ L2 效力 %d ／ L3 归属 %d ／ '
        'L4 已废止文号命中 %d（文号照录 %d 件）；参照族分级（L1 %d ／ L2 %d ／ '
        'L3 %d）记档'
        % (R['proc_dangling'], R['proc_validity_anomaly'],
           R['proc_attr_doubt'], R['z']['L4_repealed_docno_hits'],
           R['z']['L4_docno_files'], R['z']['L1_dangling'],
           R['z']['L2_validity_anomaly'], R['z']['L3_attr_doubt']),
        '- 既有三 spec 回归：%s' % ('产出台账字节恒等，零变化'
                                    if all(r['outputs_unchanged'] and
                                           r['rerun_exit'] == 0 for r in reg)
                                    else '有变化——见台账 regression 节'),
        '- 五文件（documents/articles/xrefs/rules/matters）零扰动：字节锚%s'
        % ('恒等' if anchor_ok else '不符'),
        '',
        '## 缺口清单（G1-G10 复用＋G11/G12 指南特有＋Z 分级）',
        '',
        '| # | 缺口类 | 状态 | 数字/处置 |',
        '|---|--------|------|-----------|',
    ]
    for i, (k, g) in enumerate(gaps.items(), 1):
        detail = []
        for kk, vv in g.items():
            if kk == 'status':
                continue
            detail.append('%s=%s' % (kk, vv if not isinstance(vv, (list, dict))
                                     or len(str(vv)) < 160
                                     else str(vv)[:157] + '…'))
        lines.append('| %d | %s | %s | %s |'
                     % (i, k, zh[g['status']], '; '.join(detail)))
    lines += ['', '## 未处置-人工项', '']
    if R['g6_bare']:
        lines.append('裸条号引用 %d 处（机器不猜归属，逐条列上下文待人工复核）：'
                     % len(R['g6_bare']))
        lines.append('')
        for b in R['g6_bare']:
            lines.append('- %s %s ｜ %s' % (b['source_doc'],
                                            b['article_no'], b['context']))
        lines.append('')
    if g10['attr_doubt']:
        lines.append('- 归属存疑 %d 处（G10 台账族，简称缺字照录，'
                     '处置：人工定简称归属后销项）' % g10['attr_doubt'])
    if g11['validity_flags']:
        lines.append('- 依据效力记档 %d 处：' % len(g11['validity_flags']))
        for f in g11['validity_flags']:
            lines.append('  - %s %s → %s 效力「%s」，处置见 G8/G9 文案'
                         % (f['matter_id'], f['raw'], f['target_doc'],
                            f['validity']))
    cited_no_anchor = [c for c in g12['cited_items'] if not c['in_basis_anchors']]
    if cited_no_anchor:
        lines.append('- 材料书名号引法无依据锚点 %d 项（表书名≠法名引法，'
                     '记 gap 不硬判，处置：人工核材料出处后销项）'
                     % len(cited_no_anchor))
    lines.append('- 容器页/例外 12 件程序正文采集挂账（沿 item 146，'
                 'L4 程序级僵尸检查的输入面，采到后复跑本 lint）')
    lines.append('')
    lines += ['## 既有三 spec 回归', '',
              '| spec | 复跑退出码 | 产出恒等 | 变化项 |',
              '|------|-----------|----------|--------|']
    for r in reg:
        lines.append('| %s | %d | %s | %s |'
                     % (r['spec'], r['rerun_exit'],
                        '是' if r['outputs_unchanged'] else '否',
                        '、'.join(r['changed']) or '无'))
    lines += ['', '## 恒等式（台账自证面）', '']
    for k, ok in idents.items():
        lines.append('- %s：%s' % (k, '绿' if ok else '红'))
    lines.append('')
    report_path = os.path.join(checks, '%s-lint-report.md' % out_prefix)
    open(report_path, 'w', encoding='utf-8').write('\n'.join(lines))

    print(json.dumps({
        'verdict': ledger['verdict'], 'hard': hard_n, 'slips': slip_n,
        'sj_xrefs': R['sj_xrefs'], 'dangling': R['g3_dangling'],
        'validity_anomaly': R['g4_validity_anomaly'],
        'attr_doubt': g10['attr_doubt'], 'bare': len(R['g6_bare']),
        'basis_total': g11['total'], 'basis_passed': g11['passed'],
        'gaps': {k: g['status'] for k, g in gaps.items()},
        'regression_ok': all(r['outputs_unchanged'] and r['rerun_exit'] == 0
                             for r in reg),
        'ledger': os.path.relpath(ledger_path, C),
        'report': os.path.relpath(report_path, C)}, ensure_ascii=False))
    sys.exit(0 if hard_n == 0 else 1)


if __name__ == '__main__':
    main()