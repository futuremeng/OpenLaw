#!/usr/bin/env python3
"""predictive_power.py — 阶段五 predictive power 复算（item 112）。

方法（成文见 docs/predictive-power.md）：
  1) 取一个历史版本 V，在 V 的条文上跑参照图检查（同一 articles/xrefs 体系）；
  2) 对照后续修正：V 的下一个修法版本 N 与 V 逐条 diff（修改/增设/废止）；
  3) 缺陷命中口径：V 上标记的缺陷（intra-dangling 悬空引用、named 目标查无），
     若其关联条号（缺陷源条或目标条）在 N 中被修改，且 N 生效日距 V 生效日
     ≤ 视界 H（H ∈ {1, 5, 10} 年），记命中；
  4) 命中率 = 命中数 / 缺陷数；无缺陷的分母如实记 0（不算满分也不算零分，
     报「无缺陷可命中」）。

产出：corpus/drug-reg-lean/checks/predictive-power.json（机读）
      corpus/drug-reg-lean/checks/predictive-power-report.md（人读样板报告）

用法：python3 scripts/predictive_power.py [--corpus ...]
退出码 0 = 复算跑完。新批次接入 = 在 FAMILIES 版次链里加一行 transition。
"""
import json
import os
import re
import sys
import argparse
import datetime

HERE = os.path.dirname(os.path.abspath(__file__))
HORIZONS = (1, 5, 10)

# 修法流转（版次链相邻版本对）。gap 起点 = 旧版生效日。
def transitions(families):
    out = []
    for fam, meta in families.items():
        vs = [v for v in meta['versions']]
        for a, b in zip(vs, vs[1:]):
            out.append({'family': fam, 'from': a['doc_id'], 'to': b['doc_id'],
                        'stage': meta.get('stage_by', {}).get(b['doc_id'], '后续修正')})
    return out


def years_between(d1, d2):
    a = datetime.date.fromisoformat(d1)
    b = datetime.date.fromisoformat(d2)
    return (b - a).days / 365.25


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {d['doc_id']: d for d in
            (json.loads(l) for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    xrefs = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]

    man = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    fams = man.get('history', {}).get('families', {})
    # 法族 stage 注记（manifest.history 已带）

    per_doc = {}
    for a in arts:
        per_doc.setdefault(a['doc_id'], {})[a.get('article_no')] = a['text']

    result = {'as_of': man['history']['as_of'], 'item': 112,
              'method': 'docs/predictive-power.md', 'horizons_years': list(HORIZONS),
              'families': {}}
    for fam, meta in fams.items():
        versions = meta.get('versions', [])
        fam_out = {'versions': [v['doc_id'] for v in versions],
                   'gaps': meta.get('gaps', []), 'transitions': []}
        for a, b in zip(versions, versions[1:]):
            fa, fb = docs.get(a['doc_id']), docs.get(b['doc_id'])
            if not fa or not fb:
                fam_out['transitions'].append({'from': a['doc_id'], 'to': b['doc_id'],
                                               'error': '文档缺位'})
                continue
            ta = per_doc.get(a['doc_id'], {})
            tb = per_doc.get(b['doc_id'], {})
            nos_a = {k for k in ta if k}
            nos_b = {k for k in tb if k}
            modified = sorted(k for k in (nos_a & nos_b) if ta[k] != tb[k])
            added = sorted(nos_b - nos_a)
            removed = sorted(nos_a - nos_b)
            # 旧版参照图检查缺陷：悬空引用 + named 目标查无 + 归属错位
            def nrm(t):
                return re.sub(r'[（(][^）)]*[）)]', '', t or '').replace(
                    '中华人民共和国', '').replace('《', '').replace('》', '').strip()
            canon_by_title = {}
            defects = []
            for dd in docs.values():
                if dd['level'] in ('法律', '行政法规'):
                    canon_by_title.setdefault(nrm(dd['title']), set()).add(dd['doc_id'])
            for x in xrefs:
                if x['source_doc'] != a['doc_id']:
                    continue
                if x['status'] == 'intra-dangling':
                    defects.append({'source_art': x['source_art'],
                                    'source_article': x['target_article_no'],
                                    'target_article': None, 'kind': 'intra-dangling'})
                elif x['status'] == 'external' and x.get('target_exists') is False:
                    defects.append({'source_art': x['source_art'],
                                    'source_article': x['target_article_no'],
                                    'target_article': x['target_article_no'],
                                    'kind': 'named-target-missing'})
                elif x.get('target_title') and x.get('target_doc') \
                        and x['target_doc'] != a['doc_id']:
                    # 归属错位：法名引用解析到了非法律/行政法规正文档
                    #（如 条例引《药品管理法》落到直属单位文件转载件，C-011 保留项）
                    canon = canon_by_title.get(nrm(x['target_title']), set())
                    if canon and x['target_doc'] not in canon:
                        defects.append({'source_art': x['source_art'],
                                        'source_article': x['target_article_no'],
                                        'target_article': x['target_article_no'],
                                        'kind': 'misattributed-target'})
            amended = set(modified)
            gap = years_between(fa['effective_date'], fb['effective_date'])
            hits = {}
            for h in HORIZONS:
                n = 0
                for dft in defects:
                    rel = {dft['source_article'], dft['target_article']} - {None}
                    if rel & amended and gap <= h:
                        n += 1
                hits['%dy' % h] = {'hits': n, 'defects': len(defects),
                                   'rate': (round(n / len(defects), 4) if defects else None)}
            fam_out['transitions'].append({
                'from': a['doc_id'], 'to': b['doc_id'],
                'stage': b.get('stage', '后续修正'),
                'from_effective': fa['effective_date'], 'to_effective': fb['effective_date'],
                'gap_years': round(gap, 2),
                'diff': {'modified': modified, 'added': added, 'removed': removed,
                         'modified_count': len(modified), 'added_count': len(added),
                         'removed_count': len(removed)},
                'defects': defects, 'defect_count': len(defects),
                'hits': hits,
                'defect_free': not defects,
            })
        if len(versions) < 2:
            fam_out['baseline'] = {
                'doc_id': versions[0]['doc_id'],
                'note': '在档唯一起始版本，无后续修正——复算报「无后续修正可对照」，'
                        '命中率分母 0 如实记（参照 lexifina 基线语义）'}
        result['families'][fam] = fam_out

    # 部门规章修改决定：未圈定（flk 无档 / NMPA 待 neo），如实挂账
    result['out_of_scope'] = [
        '部门规章历次修改决定（药品注册管理办法 2017 修改决定等）：flk 无档，'
        'NMPA 官网 412 反爬待 neo 通道，未入库',
        'ypfl 1984/2001/2013 本文与 2013/2015 修正案独立文本：flk lsyg 无档',
        'ypstl 2002 原本 / 2016 修订本与 2016/2019 修正案独立文本：flk lsyg 无档',
    ]

    out_json = os.path.join(C, 'checks', 'predictive-power.json')
    json.dump(result, open(out_json, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)

    # 人读样板报告
    lines = ['# predictive power 复算样板报告（阶段五，item 112）', '']
    lines.append('机读台账：checks/predictive-power.json；方法成文：docs/predictive-power.md。')
    lines.append('')
    for fam, fo in result['families'].items():
        lines.append('## %s' % fam)
        lines.append('')
        if fo.get('baseline'):
            bl = fo['baseline']
            lines.append('- 基线：%s——%s' % (bl['doc_id'], bl['note']))
        for t in fo['transitions']:
            lines.append('- 流转 %s → %s（%s），生效日 %s → %s，间隔 %.2f 年' %
                         (t['from'], t['to'], t.get('stage', ''), t['from_effective'],
                          t['to_effective'], t['gap_years']))
            d = t['diff']
            lines.append('  - 后续修正事实：修改 %d 条 / 增设 %d 条 / 废止 %d 条' %
                         (d['modified_count'], d['added_count'], d['removed_count']))
            if t['defect_free']:
                lines.append('  - 旧版参照图检查：无缺陷可命中（分母 0 如实记）')
            else:
                lines.append('  - 旧版缺陷 %d 处；命中 1 年 %s / 5 年 %s / 10 年 %s' %
                             (t['defect_count'],
                              t['hits']['1y']['rate'], t['hits']['5y']['rate'],
                              t['hits']['10y']['rate']))
        lines.append('')
    lines.append('## 剩余待圈范围')
    lines.append('')
    for s in result['out_of_scope']:
        lines.append('- %s' % s)
    lines.append('')
    open(os.path.join(C, 'checks', 'predictive-power-report.md'), 'w',
         encoding='utf-8').write('\n'.join(lines))

    n_tr = sum(len(f['transitions']) for f in result['families'].values())
    print('OK predictive power 复算：%d 法族 / %d 条流转 → checks/predictive-power{.json,-report.md}'
          % (len(result['families']), n_tr))
    for fam, fo in result['families'].items():
        for t in fo['transitions']:
            print('  %s: %s→%s 间隔%.2f年 修改%d 缺陷%d 命中%s' %
                  (fam, t['from'], t['to'], t['gap_years'],
                   t['diff']['modified_count'], t['defect_count'],
                   {k: v['rate'] for k, v in t['hits'].items()}))

if __name__ == '__main__':
    main()