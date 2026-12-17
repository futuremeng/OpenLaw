#!/usr/bin/env python3
"""make_logic_pending_ledger.py — 二读待办另册生成器（item 186 门禁销项）。

背景：item 178 药典三缺口取源批（documents 2,055→2,069）后首跑
check_logic_family 全新机检，发现 103→248 件（+145：引文环 24 全部
药典四位码内部、数值矛盾 3 药典、定义冲突 118 中药典 99 + 旧文档 19）。
logic 二读三波（82+4+17=103 行）恒等不破，145 件新发现二读未随动——
如实登记 待二读 另册，不补假裁决（诚实展示纪律：未验证项如实保留）。

处置：findings 中未被三波裁决覆盖的 id 逐件落 另册
checks/logic-second-read-pending.jsonl（status=待二读），并集恒等
= 103 行二读 + 145 行待二读 = 248 件 findings；门禁口径在
check_drug_corpus 第十段随动扩（两段并集恒等 + 另册行合法性 +
负控制沿用增例）。

另：三波 103 行中 80 行 CONF 裁决的 finding 文本与重钉后发现文本
失配（178 语料新定义簇重排 id，175 先例的 内容层对账 面再失配），
失配行 不属 待二读（裁决在案、对象已换），挂账 待对账重裁，台账
声明在 checks/logic-second-read-result.json 续记_item186 段，
本脚本只打印实算数不写该段（该段由销项批一次性写入并钉 sha）。

复跑：python3 scripts/make_logic_pending_ledger.py [--corpus …] [--dry-run]
退出码 0 = 生成成功（幂等：输入不变则产物字节不变）。
"""
import json
import os
import argparse
import collections

NOTE = ('178 语料随动机检新发现（item 186 另册挂账）：二读未做，'
        '待认领复核——按 logic-kinds-criteria.md 判据对照条文原文裁决')
NOTE_193 = ('193 语料随动机检新发现（item 193 残留补采批 另册挂账）：'
            '二读未做，待认领复核——按 logic-kinds-criteria.md 判据'
            '对照条文原文裁决')
# item 246 ① 批 defs 重排 致 失配 挂账（175/143 波 发现 的 193 态 内容，
# ① 批 80 行 重裁 映射 拉了 24 件 进 sr，余 56 件 就此 挂账 待 二读）
NOTE_246 = ('① 批 defs 重排 致 失配 挂账（item 246 ① 80 行 重裁 映射 拉了 '
            '24 件 进 sr 已 重裁，余 56 件 就此 挂账）：175/143 波 发现 的 '
            '193 态 内容，待 认领 二读——按 logic-kinds-criteria.md 判据'
            '对照 条文 原文 裁决')
REVIEWER = 'pi-coding-agent（item 186 合态门禁销项，另册登记非裁决）'
# ① 批 defs 重排 致 失配 挂账 的 id 段（LOG-CONF-001..080 中 未被 ① 映射
# 拉进 sr 的 56 件，标 246 波 待 二读）
RESHUFFLED_246 = set('LOG-CONF-%03d' % i for i in range(1, 81))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..',
        'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    K = os.path.join(C, 'checks')

    findings = [json.loads(l) for l in
                open(os.path.join(K, 'logic-findings-01.jsonl'),
                     encoding='utf-8')]
    fids = {r['id']: r for r in findings}
    # 五份 二读 裁决 文件（item 291 收尾 随动 扩 第五份 161 行，另册 归零）
    sr_files = ('logic-second-read.jsonl', 'logic-second-read2.jsonl',
                'logic-second-read3.jsonl', 'logic-second-read4.jsonl',
                'logic-second-read5.jsonl')
    covered = set()
    sr_rows = []
    for f in sr_files:
        rows = [json.loads(l) for l in
                open(os.path.join(K, f), encoding='utf-8')]
        sr_rows.extend(rows)
        covered |= {r['id'] for r in rows}

    # 随动 沿 186 先例：既挂 另册 的 id 保留 其 登记 波次（186），
    # 新 发现 挂 当前 波次（193 残留 补采批 随动）——沿 波次 分记 如实 口径。
    prior = {}
    pend_path0 = os.path.join(K, 'logic-second-read-pending.jsonl')
    if os.path.exists(pend_path0):
        for l in open(pend_path0, encoding='utf-8'):
            r = json.loads(l)
            prior[r['id']] = (r.get('registered_item', 186),
                              r.get('note', NOTE))

    pending = []
    for r in findings:
        if r['id'] in covered:
            continue
        # ① 批 重排 致 失配 挂账 的 LOG-CONF-001..080 标 246 波（非 193 批
        # 新发现）；其余 新 发现 挂 当前 波次 193
        if r['id'] in RESHUFFLED_246:
            rid_, note_ = 246, NOTE_246
        else:
            rid_, note_ = prior.get(r['id'], (193, NOTE_193))
        pending.append({
            'id': r['id'], 'kind': r['kind'], 'severity': r['severity'],
            'doc': r.get('doc'), 'citation': r.get('citation'),
            'finding': r.get('finding'), 'status': '待二读',
            'registered_item': rid_, 'note': note_,
        })
    pending.sort(key=lambda x: x['id'])

    # 失配实算（内容层对账面，只打印不写台账——台账段在销项批）
    mismatched = [r for r in sr_rows
                  if r['id'] in fids
                  and fids[r['id']].get('finding') != r.get('finding')]

    out_path = os.path.join(K, 'logic-second-read-pending.jsonl')
    if not args.dry_run:
        with open(out_path, 'w', encoding='utf-8') as fh:
            for p in pending:
                fh.write(json.dumps(p, ensure_ascii=False) + '\n')

    by_kind = collections.Counter(p['kind'] for p in pending)
    print('待二读 另册：%d 行 → %s（并集恒等 %d 行二读 + %d 待二读 '
          '= %d 件 findings）' % (
              len(pending), 'checks/logic-second-read-pending.jsonl',
              len(sr_rows), len(pending), len(findings)))
    print('按 kind：', dict(by_kind))
    print('失配行实算（裁决 finding 文本 ≠ 重钉后发现文本，挂账待对账）：%d 行'
          % len(mismatched))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
