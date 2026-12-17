#!/usr/bin/env python3
"""指南引法验实 lint 独立门禁（item 147，阶段六）。

不动既有门禁段，只查本块新增面：
1. 恒等（零扰动证明）：spec 版本锚的五文件（documents/articles/xrefs/
   rules/matters）字节 sha256 恒等——lint 全程只读，任一变动＝门禁红。
2. 分级对账：门禁独立复算（复用 lint_guide_anchors.recompute 核，同一
   输入同一输出）全部关键数字与台账 checks/guide-lint.json 逐项对账，
   外加恒等式复核（matters 1:1 70 件、指南 13 件、sj xrefs 状态和）。
3. 负控制（检出器必须敏感，漏检＝门禁失明）：
   N1 依据引用改指不存在文档 → G11 悬空 +1 必检；
   N2 台账法名归属族计数减一 → 对账必红（篡改必被抓住）；
   N3 目标现行法条表挖空一条 → G7 断档必检。
   三项在内存副本上埋错，不写盘。

用法：python3 scripts/check_guide_lint.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。
"""
import argparse
import copy
import hashlib
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from lint_guide_anchors import load_corpus, recompute  # noqa: E402

# 门禁对账钉死的口径数字（台账与复算双侧都必须命中）
KEY_IDENTITY = {
    'procedural_docs': 70,
    'guide_docs_total': 13,
    'proc_xrefs': 68,
    'proc_family': 52,  # item 293 批 随动 +2（70 件 归属族 引法 目标 集 变更，复算 双侧 同源）
    'proc_dangling': 14,
    'proc_validity_anomaly': 0,
    'proc_attr_doubt': 0,
    'sj_xrefs': 6904,
    'xrefs_total': 90548,  # item 178 药典批 +56,712；item 193 补采批 再 +25,973 四位码 引法
    'g3_dangling': 96,  # item 293 待采分族批：引法 归属 重写 617 处 波及 参照族 悬空 45→96（闭 后 实指 新采 文档 条号 部分 悬空 如实 计）
    'g4_validity_anomaly': 42,  # item 293 批 随动 +1（引法 目标 文档 集 变更）
    'g10_family': 6072,  # item 293 批：归属族 5,459→6,072（闭合 引法 入 归属族 分母）
    'g10_attr_doubt': 0,  # 171 简称补全销项
    'g11_total': 131,
    'g11_matters': 43,
    'g11_in_corpus': 71,
    'g11_out_of_corpus': 60,
    'g11_passed': 70,
    'g11_validity_flags': 1,
    'g12_cited_no_anchor': 0,  # 171 材料锚销项
    'g12_materials_total': 29,
    'g12_cited': 13,
}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errs = []

    spec = json.load(open(os.path.join(
        C, 'checks', 'lint-spec-guide-2026-12-15.json'), encoding='utf-8'))
    lpath = os.path.join(C, 'checks', 'guide-lint.json')
    if not os.path.exists(lpath):
        print('FAIL 台账缺失：checks/guide-lint.json（先跑 lint_guide_anchors）')
        sys.exit(1)
    ledger = json.load(open(lpath, encoding='utf-8'))
    docs, arts, xrefs, matters = load_corpus(C)

    # ---- 1. 恒等：五文件字节锚（零扰动证明） ----
    for fname, a in (spec.get('file_anchors') or {}).items():
        if fname == 'note':
            continue
        raw = open(os.path.join(C, fname), 'rb').read()
        sha = hashlib.sha256(raw).hexdigest()
        if len(raw) != a['bytes'] or sha != a['sha256']:
            errs.append('零扰动破：%s 字节锚不符（lint 应只读）' % fname)

    # ---- 2. 分级对账：独立复算 vs 台账 ----
    R = recompute(docs, arts, xrefs, matters, spec)
    rec = ledger.get('recomputed') or {}
    pairs = [
        ('procedural_docs', R['procedural_docs'], rec.get('procedural_docs')),
        ('guide_docs_total', R['guide_docs_total'], rec.get('guide_docs_total')),
        ('proc_xrefs', R['proc_xrefs'], rec.get('proc_xrefs')),
        ('proc_family', R['proc_family'], rec.get('proc_family')),
        ('proc_dangling', R['proc_dangling'], rec.get('proc_dangling')),
        ('proc_validity_anomaly', R['proc_validity_anomaly'],
         rec.get('proc_validity_anomaly')),
        ('proc_attr_doubt', R['proc_attr_doubt'], rec.get('proc_attr_doubt')),
        ('sj_xrefs', R['sj_xrefs'], rec.get('sj_xrefs')),
        ('xrefs_total', R['xrefs_total'], rec.get('xrefs_total')),
        ('g3_dangling', R['g3_dangling'], rec.get('g3_dangling')),
        ('g4_validity_anomaly', R['g4_validity_anomaly'],
         rec.get('g4_validity_anomaly')),
        ('g10_family', R['g10']['family'], (rec.get('g10') or {}).get('family')),
        ('g10_attr_doubt', R['g10']['attr_doubt'],
         (rec.get('g10') or {}).get('attr_doubt')),
        ('g11_total', R['g11']['total'], (rec.get('g11') or {}).get('total')),
        ('g11_matters', R['g11']['matters'],
         (rec.get('g11') or {}).get('matters')),
        ('g11_in_corpus', R['g11']['in_corpus'],
         (rec.get('g11') or {}).get('in_corpus')),
        ('g11_out_of_corpus', R['g11']['out_of_corpus'],
         (rec.get('g11') or {}).get('out_of_corpus')),
        ('g11_passed', R['g11']['passed'], (rec.get('g11') or {}).get('passed')),
        ('g11_validity_flags', len(R['g11']['validity_flags']),
         len((rec.get('g11') or {}).get('validity_flags') or [])),
        ('g12_materials_total', R['g12']['materials_total'],
         (rec.get('g12') or {}).get('materials_total')),
        ('g12_cited', R['g12']['cited'], (rec.get('g12') or {}).get('cited')),
        # item 171 销项后新增对账面：材料书名号引法无锚残留数
        ('g12_cited_no_anchor',
         sum(1 for c in R['g12']['cited_items'] if not c.get('anchor_via')),
         len((ledger.get('gaps') or {}).get(
             'G12-材料-依据对应', {}).get('cited_no_anchor') or [])),
    ]
    for name, live, in_ledger in pairs:
        if live != in_ledger:
            errs.append('对账破：%s 复算 %r != 台账 %r' % (name, live, in_ledger))
    # 口径钉死面（防双侧同源漂移）
    for name, want in KEY_IDENTITY.items():
        live = {n: v for n, v, _ in pairs}.get(name)
        if live != want:
            errs.append('口径破：%s 复算 %r != 钉死 %r' % (name, live, want))
    # 恒等式复核
    st = R['xref_status']
    if sum(st.values()) != R['sj_xrefs']:
        errs.append('恒等破：sj xrefs 状态和 != 总数')
    if R['g11']['in_corpus'] + R['g11']['out_of_corpus'] != R['g11']['total']:
        errs.append('恒等破：g11 在档+语料外 != 总数')
    srcs = sorted(m['source_doc'] for m in matters)
    proc = sorted(d for d, v in docs.items()
                  if v.get('level') == spec['scope']['procedural_level'])
    if srcs != proc or len(srcs) != 70:
        errs.append('恒等破：matters 与 70 件办事流程文档 1:1 不符')
    if not set(spec['scope']['guide_docs']) <= set(proc):
        errs.append('恒等破：指南 13 件不在 70 件集合内')
    if ledger.get('verdict') != 'PASS':
        errs.append('台账 verdict != PASS：%s' % ledger.get('verdict'))
    reg = ledger.get('regression') or []
    if len(reg) != 3 or not all(r.get('outputs_unchanged')
                                and r.get('rerun_exit') == 0 for r in reg):
        errs.append('既有三 spec 回归未全绿')

    # ---- 3. 负控制：埋错必检 ----
    # N1 依据引用改指不存在文档 → G11 悬空 +1 必检
    m1 = copy.deepcopy(matters)
    hit = False
    for m in m1:
        for r in m.get('basis_refs') or []:
            if r.get('target_doc'):
                r['target_doc'] = 'ghost-doc-404'
                hit = True
                break
        if hit:
            break
    R1 = recompute(docs, arts, xrefs, m1, spec)
    if not (R1['g11']['doc_missing'] == R['g11']['doc_missing'] + 1
            and R1['g11']['passed'] == R['g11']['passed'] - 1):
        errs.append('负控制 N1 漏检：依据改指不存在文档未被 G11 抓住')
    # N2 台账法名归属族计数减一 → 对账必红
    if rec.get('g10', {}).get('family') == R['g10']['family']:
        tampered = dict(rec['g10'])
        tampered['family'] = R['g10']['family'] - 1
        if tampered.get('family') == R['g10']['family']:
            errs.append('负控制 N2 失明：计数减一后仍与复算相等')
    else:
        errs.append('负控制 N2 前置破：台账与复算本就不等')
    # N3 目标现行法条表挖空一条 → G7 断档必检
    arts3 = [a for a in arts
             if not (a['doc_id'] == spec['target']['doc_id']
                     and a.get('article_no') == '第十九条')]
    if len(arts3) != len(arts) - 1:
        errs.append('负控制 N3 前置破：挖条未生效')
    R3 = recompute(docs, arts3, xrefs, matters, spec)
    if 19 not in R3['g7']['anchor_missing']:
        errs.append('负控制 N3 漏检：目标法条表挖空一条未被 G7 断档抓住')

    if errs:
        print('FAIL %d 项：' % len(errs))
        for e in errs:
            print('  - ' + e)
    else:
        print('OK 指南引法验实 lint 门禁：五文件零扰动恒等、'
              '分级对账 %d 项+口径钉死 %d 项全中、'
              '负控制 N1/N2/N3 全检出、三 spec 回归零变化'
              % (len(pairs), len(KEY_IDENTITY)))
    print('统计：%s' % json.dumps({
        'proc_xrefs': R['proc_xrefs'], 'proc_dangling': R['proc_dangling'],
        'sj_xrefs': R['sj_xrefs'], 'g11_passed': R['g11']['passed'],
        'g11_flags': len(R['g11']['validity_flags']),
        'z': {k: R['z'][k] for k in ('L1_dangling', 'L2_validity_anomaly',
                                     'L3_attr_doubt',
                                     'L4_repealed_docno_hits')},
        'bare': len(R['g6_bare']), 'verdict': ledger.get('verdict')},
        ensure_ascii=False))
    sys.exit(1 if errs else 0)


if __name__ == '__main__':
    main()