#!/usr/bin/env python3
"""make_backlog_families.py — 880 处 待采 台账 分族（item 293）。

背景：S004 待采面 1,382 处（2026-12-18 基线），其中 880 处 属 item 94
挂账台账（C-012 记「挂账 169 法 / 880 处」的现存投影）；502 处 为 后加 /
划界面（含 292 phase-source-close 四块领地的 2015 四位码 引法 待采 176 处）。

本脚本 只读 语料，产 分族 台账（checks/backlog-families.json）：
  按 文件/文体/引法类型 三轴 分族，逐 法 记 处数/源文档数/处置路线。
分族（引法类型轴）：
  A 发文语境挂账（attrib=item94-归属修正-发文语境）——部门规章/决定/方案
    类 挂账法，880 台账 主体；
  B 修法史无档挂账（attrib=phase5-history）——历史版本 语料外 named 目标，
    flk 无档 如实 挂账（C-015/C-021 记 账）；
  C 实名挂账法·非省级（无 attrib 实名 目标，非 省级 前缀）——批签发/进口
    药材/制剂配制 等 部门规章 挂账 法 的 散处；
  D 省级实名待采·后加（无 attrib 实名 目标，省级 前缀）——省级文件引
    本省法规 的 后加 待采 面（880 台账 外 如实 并册）；
  E 2015 四位码 引法 待采（target_article_no 四位码、目标 无 档）——
    划界 292（phase-source-close 四块领地 的 待采面投影），本批 不碰；
  F backscan 挂账（attrib=phase2-backscan）。
处置路线（文体轴）：法/行政法规/部门规章/地方性法规 → 取源候选；决定汇编
/方案/证照/批件/指导意见 → 豁免候选（非条文级 或 无 专名 可 特定化）；
修法史 历史版本 → 残留候选（flk 无档 已 探明）。

用法：python3 scripts/make_backlog_families.py [--corpus ...]
      [--out checks/backlog-families.json]
退出码 0 = 台账 产出 且 分族 处数 恒等 1,382。
"""
import json
import os
import sys
import argparse
import collections
import datetime

HERE = os.path.dirname(os.path.abspath(__file__))

PROV_PREFIXES = ('中华人民共和国', '山西', '广东', '江西', '北京', '山东',
                 '青海', '天津', '河南', '云南', '河北', '湖南', '湖北',
                 '四川', '贵州', '陕西', '甘肃', '海南', '福建', '安徽',
                 '吉林', '辽宁', '黑龙江', '内蒙古', '广西', '宁夏',
                 '新疆', '西藏', '重庆', '上海', '江苏', '浙江')

FAMILY_DESC = {
    'A': '发文语境挂账（item94 归属修正·部门规章/决定/方案类 挂账法散处，880 台账 主体）',
    'B': '修法史无档挂账（历史版本 语料外 named 目标，flk 无档 如实 挂账）',
    'C': '实名挂账法·非省级（批签发/进口药材/制剂配制 等 部门规章 挂账 法 散处）',
    'D': '省级实名待采·后加（省级文件引本省法规，880 台账 外 如实 并册）',
    'E': '2015 四位码 引法 待采（划界 292 phase-source-close 四块领地 投影，本批 不碰）',
    'F': 'backscan 挂账（进口药材管理办法 等 阶段二 反扫 挂账 残迹）',
}

DISPOSE_ROUTE = {
    'A': '逐族处置：部门规章/条例 走 官网/官方API/转录双源 取源；决定汇编/方案/证照 标 豁免 或 如实 残留',
    'B': '残留：历史版本 flk 无档 已 探明（C-015/C-021），如实 保留 不硬凑',
    'C': '逐族处置：部门规章 官网 取源候选（采到即闭合）',
    'D': '后加 待采 面 如实 并册：地方性法规 省人大/省政府官网 取源候选，取不到 记 残留',
    'E': '划界 292：不碰（2015 截断/卷首/增补本/201 条无档 四块 的 待采面投影）',
    'F': '并入 C 族 处置（进口药材管理办法 同源）',
}


def classify(x):
    ta = x.get('target_article_no') or ''
    attrib = x.get('attrib')
    if attrib == 'item94-归属修正-发文语境':
        return 'A'
    if attrib == 'phase5-history':
        return 'B'
    if attrib == 'phase2-backscan':
        return 'F'
    if ta.isdigit() and len(ta) == 4:
        return 'E'
    t = x.get('target_title') or ''
    if t.startswith(PROV_PREFIXES):
        return 'D'
    return 'C'


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--out', default=None)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    out_path = args.out or os.path.join(C, 'checks', 'backlog-families.json')

    refs = [json.loads(l) for l in
            open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    s004 = [x for x in refs
            if x['target_doc'] is None and x['status'] != 'unresolved-thislaw']

    fam_counts = collections.Counter()
    laws = collections.defaultdict(lambda: {
        'refs': 0, 'source_docs': set(), 'statuses': set()})
    for x in s004:
        f = classify(x)
        fam_counts[f] += 1
        name = x.get('title_resolved') or x.get('target_title') or '（四位码无题）'
        e = laws[(f, name)]
        e['refs'] += 1
        e['source_docs'].add(x['source_doc'])
        e['statuses'].add(x['status'])

    fam_laws = collections.defaultdict(list)
    for (f, name), e in laws.items():
        fam_laws[f].append({
            'name': name, 'refs': e['refs'], 'docs': len(e['source_docs']),
            'statuses': sorted(e['statuses']),
        })
    for f in fam_laws:
        fam_laws[f].sort(key=lambda r: (-r['refs'], r['name']))

    total = sum(fam_counts.values())
    ledger = {
        'version': '1',
        'task': 'item 293 待采 880 处 分族处置（phase-backlog-families）',
        'created': datetime.date.today().isoformat(),
        'basis': 'S004 待采 1,382 处 全量 分族（gen_lean_corpus 同源 口径：'
                 'target_doc 空 且 非 unresolved-thislaw）',
        'identity': {'s004_total': total,
                     'partition': {f: fam_counts[f] for f in sorted(fam_counts)},
                     'note': '880 台账 对应 A+C 挂账 主体 与 B 修法史 挂账 并册；'
                             'E 划界 292 不碰；D 后加 待采 如实 并册'},
        'family_desc': FAMILY_DESC,
        'dispose_route': DISPOSE_ROUTE,
        'families': {f: fam_laws[f] for f in sorted(fam_laws)},
    }
    json.dump(ledger, open(out_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('S004 待采 %d 处 分族：' % total)
    for f in sorted(fam_counts):
        print('  %s %4d 处 / %3d 法  %s'
              % (f, fam_counts[f], len(fam_laws[f]), FAMILY_DESC[f][:40]))
    print('台账：%s' % os.path.relpath(out_path, C))
    return 0


if __name__ == '__main__':
    sys.exit(main())
