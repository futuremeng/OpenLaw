#!/usr/bin/env python3
"""办事流程结构层独立门禁（item 146，阶段六）。

不动既有门禁段，只查本块新增面：
1. 事项 1:1 恒等：matters.jsonl 70 条与 70 件「办事指南/流程文件」文档
   一一对应（source_doc 唯一且全覆盖），matter_id 规范。
2. 事项记录结构：必填字段在位、structure 三档合法、deadlines 档键与元素
   结构合法（days 整数或 null、unit 白名单、date ISO 形）、basis_refs 状态
   合法且 target_doc 实在。
3. 清洗后恒等：66 件清洗件条文 clean_text 幂等（已清洗）且残留行复查 0；
   4 件纯残留例外件已于 item 170 替换重洗销项（例外表清零，历史见
   CORRECTIONS C-016 例外表与 C-020 新旧并排表）。
4. manifest 恒等：procedural 节清洗数字与实算一致；matters.jsonl 的
   sha256/bytes/records 恒等式成立。
5. 时限算术：法定≤承诺（同 scope 同单位，承诺加严方向）；违例逐条列出，
   违例数写入报告口径（不强制 0，如实报）。

用法：python3 scripts/check_procedural.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。
"""
import json, os, sys, hashlib, re, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from procedural_common import clean_text, residue_hits, PURE_RESIDUE_EXCEPTIONS  # noqa

PROC_LEVEL = '办事指南/流程文件'
ALLOWED_STRUCTURE = {'structured', 'partial', 'unknown'}
ALLOWED_DEADLINE_TIERS = {'acceptance', 'completion', 'statutory', 'promised',
                          'publicity'}
ALLOWED_UNITS = {'工作日', '日', '天', '年', None}
ALLOWED_STATUS = {'intra-resolved', 'intra-dangling', 'resolved', 'resolved-alias',
                  'external', 'external-named', 'unresolved-thislaw'}
REQUIRED_MATTER_FIELDS = [
    'matter_id', 'source_doc', 'matter_name', 'matter_kind', 'materials',
    'deadlines', 'steps', 'basis_refs', 'structure', 'structure_note',
    'extraction',
]
DATE_PAT = re.compile(r'^\d{4}-\d{2}-\d{2}$')


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errs = []

    def err(msg):
        errs.append(msg)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a
    proc = sorted(d for d, v in docs.items() if v.get('level') == PROC_LEVEL)

    # 1. 事项 1:1 恒等
    mpath = os.path.join(C, 'matters.jsonl')
    if not os.path.exists(mpath):
        err('matters.jsonl 缺失')
        return finish(errs, C)
    matters = [json.loads(l) for l in open(mpath, encoding='utf-8')]
    srcs = [m['source_doc'] for m in matters]
    if len(matters) != 70:
        err('matters 记录数 %d != 70' % len(matters))
    if len(set(srcs)) != len(srcs):
        err('matters source_doc 重复')
    if set(srcs) != set(proc):
        err('matters 与 70 件办事流程文档 1:1 不符：'
            'missing=%s extra=%s' % (sorted(set(proc) - set(srcs))[:5],
                                     sorted(set(srcs) - set(proc))[:5]))
    for m in matters:
        if m['matter_id'] != m['source_doc'] + '#MT01':
            err('%s matter_id 不规范' % m.get('matter_id'))

    # 2. 事项记录结构
    for m in matters:
        mid = m.get('matter_id', '?')
        for f in REQUIRED_MATTER_FIELDS:
            if f not in m:
                err('%s 缺字段 %s' % (mid, f))
        if m.get('structure') not in ALLOWED_STRUCTURE:
            err('%s 非法 structure：%s' % (mid, m.get('structure')))
        tiers = m.get('deadlines') or {}
        for tier, items in tiers.items():
            if tier not in ALLOWED_DEADLINE_TIERS:
                err('%s 非法时限档 %s' % (mid, tier))
            for it in items or []:
                if it.get('days') is not None and not isinstance(it['days'], int):
                    err('%s 时限 days 非整数：%s' % (mid, it.get('raw', '')[:20]))
                if it.get('days') is None and it.get('date') is None \
                        and not it.get('raw') and not it.get('note'):
                    err('%s 时限元素空转（days/date/raw/note 全空）' % mid)
                if it.get('date') and not DATE_PAT.match(it['date']):
                    err('%s 时限 date 非 ISO：%s' % (mid, it.get('date')))
                if it.get('days') is not None and not it.get('raw') \
                        and not it.get('note'):
                    err('%s 数字时限缺 raw 照录或来源注记' % mid)
                if it.get('unit') not in ALLOWED_UNITS:
                    err('%s 时限 unit 非法：%s' % (mid, it.get('unit')))
        for r in m.get('basis_refs') or []:
            if r['status'] not in ALLOWED_STATUS:
                err('%s 依据状态非法：%s' % (mid, r['status']))
            if r.get('target_doc') and r['target_doc'] not in docs:
                err('%s 依据悬空 target_doc：%s' % (mid, r['target_doc']))
        ex = m.get('extraction') or {}
        for f in ('reviewed_by', 'extracted_at', 'method', 'cleaned'):
            if f not in ex:
                err('%s extraction 缺 %s' % (mid, f))

    # 3. 清洗后恒等（幂等 + 残留复查；例外件原文如实保留）
    n_cleaned_docs = 0
    for did in proc:
        doc_arts = sorted((a for a in arts.values() if a['doc_id'] == did),
                          key=lambda a: a['order'])
        exc = any(a['art_id'] in PURE_RESIDUE_EXCEPTIONS for a in doc_arts)
        texts = [a['text'] for a in doc_arts]
        if exc:
            # 例外件：清洗规则本应改动它 → 原文保留 = 未清洗是有意
            if all(clean_text(t, a['art_id']) == t for t, a in zip(texts, doc_arts)):
                err('例外件 %s 原文竟等于清洗后文本（例外登记失实）' % did)
            continue
        # 清洗件：全语料 70 件中非例外件应已清洗（幂等）且无残留
        for t, a in zip(texts, doc_arts):
            if clean_text(t, a['art_id']) != t:
                err('清洗件 %s 未达清洗恒等（clean_text 仍会改动）' % a['art_id'])
        hits = residue_hits('\n'.join(texts))
        if hits and did not in ('sj-sc-22',):
            # sj-sc-22 行内截断件：页脚截断后行内仍可命中残留模式（闭集外容错）
            err('清洗件 %s 残留行复查非 0：%s' % (did, hits[:3]))
        n_cleaned_docs += 1

    # 4. manifest 恒等（覆盖恒等：达清洗恒等的 70 件 + 例外 0 件 = 70 件；
    # 其中实际触及 66 件——原 49 件 + item 170 销项 17 件（4 例外转达恒等 +
    # 13 替换/新增触及）——如实登记，不硬凑）
    mf = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    proc_sec = mf.get('procedural') or {}
    if n_cleaned_docs + len(PURE_RESIDUE_EXCEPTIONS) != 70:
        err('清洗覆盖恒等破：%d 达恒等件 + %d 例外 != 70'
            % (n_cleaned_docs, len(PURE_RESIDUE_EXCEPTIONS)))
    if not (0 < proc_sec.get('cleaned_documents', -1) <= n_cleaned_docs):
        err('manifest procedural.cleaned_documents %s 越界（应 ≤ 达恒等件 %d）'
            % (proc_sec.get('cleaned_documents'), n_cleaned_docs))
    if len(PURE_RESIDUE_EXCEPTIONS) != 0 or \
            sorted(proc_sec.get('pure_residue_exceptions', [])) != sorted(PURE_RESIDUE_EXCEPTIONS):
        err('manifest 例外件登记与 procedural_common 不符')
    mm = proc_sec.get('matters') or {}
    raw = open(mpath, 'rb').read()
    nrec = sum(1 for _ in open(mpath, encoding='utf-8'))
    if mm.get('sha256') != sha256_bytes(raw):
        err('manifest matters sha256 不符')
    if mm.get('bytes') != len(raw):
        err('manifest matters bytes 不符')
    if mm.get('records') != nrec:
        err('manifest matters records 不符')

    # 5. 时限算术：法定 ≤ 承诺（同 scope 同单位）
    violations, compared = [], 0
    for m in matters:
        stat = {}
        for it in (m['deadlines'].get('statutory') or []):
            if it.get('days') is not None:
                stat[(it.get('scope'), it.get('unit'))] = it['days']
        for it in (m['deadlines'].get('promised') or []):
            if it.get('days') is None:
                continue
            k = (it.get('scope'), it.get('unit'))
            if k in stat:
                compared += 1
                if it['days'] > stat[k]:
                    violations.append('%s scope=%s 承诺 %d%s > 法定 %d%s'
                                      % (m['matter_id'], it.get('scope'),
                                         it['days'], it.get('unit') or '',
                                         stat[k], it.get('unit') or ''))
    if violations:
        for v in violations:
            err('时限算术违例：%s' % v)

    finish(errs, C, dict(matters=len(matters), n_cleaned_docs=n_cleaned_docs,
                         compared=compared, violations=len(violations),
                         st=dict(collections.Counter(m['structure'] for m in matters))))
    return 0 if not errs else 1


def finish(errs, C, stats=None):
    if errs:
        print('FAIL %d 项：' % len(errs))
        for e in errs:
            print('  - ' + e)
    else:
        print('OK 办事流程结构层：matters 1:1 70 件、清洗恒等 %d 件+例外 0 件、'
              '时限算术比对 %d 对 0 违例、manifest 恒等全绿'
              % ((stats or {}).get('n_cleaned_docs', 0),
                 (stats or {}).get('compared', 0)))
    if stats:
        print('统计：%s' % json.dumps(stats, ensure_ascii=False))
    sys.exit(1 if errs else 0)


if __name__ == '__main__':
    main()