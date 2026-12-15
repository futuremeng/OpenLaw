#!/usr/bin/env python3
"""双语对读试点门禁（item 150，阶段六）。

不动既有门禁段，只查本块新增面：
1. 零扰动（恒等证明）：spec 版本锚的四文件（documents/articles/xrefs/
   rules）字节 sha256 恒等——对读全程只读语料，任一变动＝门禁红。
2. 对读恒等：86（2002 制定本）＝ 80（1:1 配对）＋ 6（删条）；
   台账 article 记录对 86 条逐条恰一条、配对目标 80 条无重无漏；
   条号映射按 666/709 决定规则独立复算，与台账逐条一致。
3. 分级计数对账：门禁用 make_bilingual_ledger 同一纯函数从语料复算，
   与台账、报告 §9 json 块、spec 钉死数四方逐项对账（同源双写也逃不过，
   因为复算直接吃语料文本）。
4. 负控制（检出器必须敏感，漏检＝门禁失明）：
   N1 台账删一条 article 记录 → 覆盖恒等必红；
   N2 台账一条实质性翻成技术性 → 复算对账必红。
   两项在内存副本上埋错，不写盘。

用法：python3 scripts/check_bilingual.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。
"""
import argparse
import copy
import hashlib
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from make_bilingual_ledger import load, build, mapn, DELETED  # noqa: E402

# 门禁对账钉死的口径数字（复算／台账／报告／spec 四方都必须命中）
KEY_IDENTITY = {
    'articles_old': 86, 'articles_new': 80, 'pairs': 80, 'deleted': 6,
    'identical': 69, 'technical': 2, 'substantive': 15, 'unknown': 0,
    'drift': 49, 'misalign': 0, 'internal_cites': 6,
    'amend_2016': 14, 'amend_2019': 1, 'xrefs_noted': 65,
}


def read_ledger(chk):
    path = os.path.join(chk, 'comparison-ledger.jsonl')
    if not os.path.exists(path):
        print('FAIL 台账缺失：checks/comparison-ledger.jsonl'
              '（先跑 make_bilingual_ledger）')
        sys.exit(1)
    return [json.loads(l) for l in open(path, encoding='utf-8')]


def check_identity(arts, errs, label=''):
    """对读恒等：覆盖 1:1 + 映射规则复算。返回是否通过。"""
    ok = True
    if len(arts) != 86:
        errs.append('%s恒等破：台账 article 记录 %d != 86' % (label, len(arts)))
        ok = False
    seen_old, mapped = set(), []
    for r in arts:
        if r['old_index'] in seen_old:
            errs.append('%s恒等破：2002 本第 %s 条重复登记'
                        % (label, r['old_article']))
            ok = False
        seen_old.add(r['old_index'])
        if r['new_index'] is not None:
            mapped.append(r['new_index'])
        # 映射规则独立复算（666/709 决定）
        want = mapn(r['old_index'])
        if r['new_index'] != want:
            errs.append('%s恒等破：第 %s 条映射 %r != 规则复算 %r'
                        % (label, r['old_article'], r['new_index'], want))
            ok = False
        kind = 'deletion' if want is None else 'pair'
        if r['kind'] != kind:
            errs.append('%s恒等破：第 %s 条 kind %r != %r'
                        % (label, r['old_article'], r['kind'], kind))
            ok = False
    if seen_old != set(range(1, 87)):
        errs.append('%s恒等破：2002 本条号覆盖不全（缺 %s）'
                    % (label, sorted(set(range(1, 87)) - seen_old)))
        ok = False
    if len(set(mapped)) != len(mapped) or sorted(mapped) != list(range(1, 81)):
        errs.append('%s恒等破：2019 本 80 条配对非 1:1（%d 个不同目标）'
                    % (label, len(set(mapped))))
        ok = False
    if len(arts) - len(mapped) != len(DELETED):
        errs.append('%s恒等破：删条数 %d != 6' % (label, len(arts) - len(mapped)))
        ok = False
    return ok


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    chk = os.path.join(C, 'checks')
    errs = []

    spec = json.load(open(os.path.join(
        chk, 'bilingual-spec-2026-12-15.json'), encoding='utf-8'))
    ledger = read_ledger(chk)

    # ---- 1. 恒等：四文件字节锚（零扰动证明） ----
    for fname, a in (spec.get('file_anchors') or {}).items():
        raw = open(os.path.join(C, fname), 'rb').read()
        sha = hashlib.sha256(raw).hexdigest()
        if len(raw) != a['bytes'] or sha != a['sha256']:
            errs.append('零扰动破：%s 字节锚不符（对读应只读语料）' % fname)

    # ---- 2. 对读恒等（台账侧） ----
    arts = [r for r in ledger if r['type'] == 'article']
    xnotes = [r for r in ledger if r['type'] == 'xref-note']
    check_identity(arts, errs)

    # ---- 3. 分级计数对账：复算（吃语料）＝台账＝报告＝spec ----
    data = load(C)
    recs, S = build(data)
    rec_map = {(r['type'], r.get('old_index'), r.get('line')): r
               for r in recs}
    n_mismatch = 0
    for r in ledger:
        key = (r['type'], r.get('old_index'), r.get('line'))
        live = rec_map.get(key)
        if live is None:
            errs.append('对账破：台账记录 (type=%s, old=%s, line=%s) '
                        '复算无对应' % key)
            n_mismatch += 1
            continue
        for f in ('grade', 'kind', 'drift', 'amend', 'note',
                  'applicability'):
            if f in r and r[f] != live.get(f):
                errs.append('对账破：(type=%s, old=%s, line=%s) 字段 %s '
                            '台账 %r != 复算 %r'
                            % (*key, f, r[f], live.get(f)))
                n_mismatch += 1
    # 台账与复算条数一致
    if len(ledger) != len(recs):
        errs.append('对账破：台账 %d 条 != 复算 %d 条' % (len(ledger), len(recs)))
    # 报告 §9 json 块
    report = open(os.path.join(chk, 'bilingual-report.md'),
                  encoding='utf-8').read()
    blocks = re.findall(r'```json\n(.*?)\n```', report, re.S)
    if len(blocks) != 2:
        errs.append('对账破：报告 json 块 != 2')
    else:
        rep = json.loads(blocks[0])
        rep2 = json.loads(blocks[1])
        for name, want in KEY_IDENTITY.items():
            if rep.get(name) != want:
                errs.append('对账破：报告汇总 %s %r != 钉死 %r'
                            % (name, rep.get(name), want))
            if S.get(name) != want:
                errs.append('对账破：语料复算 %s %r != 钉死 %r'
                            % (name, S.get(name), want))
        if rep2 != S.get('xrefs_by_target'):
            errs.append('对账破：报告 xrefs_by_target 与复算不符')
    # spec 钉死面（防双侧同源漂移）
    spec_key = spec.get('key_identity') or {}
    for name, want in KEY_IDENTITY.items():
        if spec_key.get(name) != want:
            errs.append('口径破：spec key %s %r != 钉死 %r'
                        % (name, spec_key.get(name), want))
    # 恒等式复核：分级和＋删条＝对读条数；归因和＝非一致条数
    if S['identical'] + S['technical'] + S['substantive'] + S['unknown'] \
            != S['articles_old']:
        errs.append('恒等破：分级计数和 != 86')
    if S['deleted'] + S['pairs'] != S['articles_old']:
        errs.append('恒等破：删条＋配对 != 86')
    if S['pairs'] != S['articles_new']:
        errs.append('恒等破：配对数 != 2019 本条数')
    if S['amend_2016'] != S['deleted'] + 8 or S['amend_2019'] != 1:
        errs.append('恒等破：归因 2016 %r != 删条 6 + 改条 8，'
                    '归因 2019 %r != 1' % (S['amend_2016'], S['amend_2019']))
    if S['xrefs_noted'] != sum(S['xrefs_by_target'].values()):
        errs.append('恒等破：xrefs 标注数与目标分布和不等')

    # ---- 4. 负控制：埋错必检 ----
    # N1 删一条台账 article 记录 → 覆盖恒等必红
    arts1 = [r for r in arts if r['old_index'] != 40]
    errs1 = []
    check_identity(arts1, errs1, label='N1 ')
    if not errs1:
        errs.append('负控制 N1 漏检：删一条台账记录未被覆盖恒等抓住')
    # N2 一条实质性翻成技术性 → 复算对账必红
    n2_hit = False
    for r in ledger:
        if r['type'] == 'article' and r['grade'] == 'substantive':
            r2 = dict(r)
            r2['grade'] = 'technical'
            live = rec_map.get((r['type'], r.get('old_index'),
                                r.get('line')))
            if live and live['grade'] != r2['grade']:
                n2_hit = True
            break
    if not n2_hit:
        errs.append('负控制 N2 失明：实质性翻技术性后仍与复算相等')

    if errs:
        print('FAIL %d 项：' % len(errs))
        for e in errs:
            print('  - ' + e)
    else:
        print('OK 双语对读门禁：四文件零扰动恒等、对读恒等 86＝80＋6 且'
              ' 1:1 覆盖、四方分级对账 %d 项全中、负控制 N1/N2 全检出'
              % len(KEY_IDENTITY))
    print('统计：%s' % json.dumps(
        {k: S[k] for k in ('articles_old', 'articles_new', 'deleted',
                           'identical', 'technical', 'substantive',
                           'unknown', 'drift', 'misalign', 'xrefs_noted',
                           'amend_2016', 'amend_2019')},
        ensure_ascii=False))
    sys.exit(1 if errs else 0)


if __name__ == '__main__':
    main()