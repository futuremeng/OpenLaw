#!/usr/bin/env python3
"""reconcile_conf80_retrial.py — item 246 挂账销项①：80 行 CONF 裁决失配对账重裁。

背景：item 186/193 语料随动机检令 conflictingDefinition 定义簇 id 全段重排
（178 药典三缺口 + 193 残留补采批），三波二读裁决文件 82+4+17=103 行中
80 行 CONF 裁决的 finding 文本与重钉后发现文本失配（续记_item186 段挂账）。
失配≠错误——按 175 先例（repin_logic_verdicts.py）先核 id 映射再裁：

- 映射：72 行按（citation, finding 文本）唯一命中新发现行；8 行经人工
  对账（加盟门店 021/022→076/077、直营门店 061/062→149/150、本指导原则中
  043/044→126/127、配方体系 059/060→145/146）。80→80 双射，新 id 与
  另册待二读 CONF id 无重叠。
- 对账：76 行新发现行 evidence 与 175 代（/tmp 锚 74a8aa9）同 id 行恒等
  → 定义簇未变，175 代判据沿用，verdict 维持，note 续记映射；
  4 行（021/022 加盟门店、061/062 直营门店）定义簇由 2 处 2 字面扩为
  3 处 3 字面（178 语料新增定义出处）→ 实核条文原文逐簇重裁（真异文维持）。
- 并集纪律（175 先例）：旧 80 行原样归档 checks/logic-second-read-conf80-
  archive.jsonl；三裁决文件就地覆盖失配行，行数恒等 82/4/17 不变。

用法：python3 scripts/reconcile_conf80_retrial.py [--corpus …] [--dry-run]
退出码 0 = 对账重裁完成；失配行数 ≠ 80 或映射非双射即报错。
"""
import json
import os
import sys
import argparse
import subprocess
import collections

RB = ('pi/Claude dispatch worker（item 246 挂账销项①，80 行 CONF 失配对账重裁，'
      '异上下文异会话，非 151/175 起草系谱）')
DATE = '2026-12-17'
# 175 代发现行锚（74a8aa9，175 重裁后态）——对账基准
ANCHOR_REF = '74a8aa9'

# 8 行人工对账映射（自动映射不可达：文本缺席或同引用多候选）
MANUAL = {
    'LOG-CONF-021': 'LOG-CONF-076',   # 加盟门店（簇 2→3 字面，实质重裁）
    'LOG-CONF-022': 'LOG-CONF-077',   # 加盟门店（同上）
    'LOG-CONF-043': 'LOG-CONF-126',   # 本指导原则中（175 代 wrong 沿用）
    'LOG-CONF-044': 'LOG-CONF-127',   # 同上
    'LOG-CONF-059': 'LOG-CONF-145',   # 配方体系近似产品（175 代 right 沿用）
    'LOG-CONF-060': 'LOG-CONF-146',   # 同上
    'LOG-CONF-061': 'LOG-CONF-149',   # 直营门店（簇 2→3 字面，实质重裁）
    'LOG-CONF-062': 'LOG-CONF-150',   # 同上
}

# 4 行实质重裁判据（定义簇 2→3 字面，实核条文原文）
SUBSTANTIVE = {
    'LOG-CONF-021': ('LOG-CONF-076',
        'item 246 对账重裁：186/193 语料 defs 全段重排致本行 id→内容失配，'
        '经引用+定义簇对账映射至新 id LOG-CONF-076（80 行双射）；定义簇由 '
        '2 处 2 字面扩为 3 处 3 字面（178 语料新增加盟门店定义出处）。实核'
        '条文原文：三形中「以加盟药品零售连锁企业总部的方式从」（17 字）系 '
        'sj-sh-02#A043 长形严格前缀，截断候补命中（机检已标注）；「以签订'
        '经营合同等方式加盟药品零售连锁企」（17 字）系 sj-jx-01#A060 定义在'
        '「企/业」处断行的采集截尾碎片（原文 加盟药品零售连锁企／业，实施'
        '七统一管理的药品零售企业）；还原后 sj-jx-01 完整定义（…加盟药品'
        '零售连锁企业，实施七统一管理的药品零售企业）与 sj-sh-02 完整定义'
        '（…从事药品零售活动，与总部签订连锁经营合同，在总部的管理下统一'
        '经营的连锁门店）互不为前缀，加盟路径与统一管理表述实质差异 → '
        '真异文维持，判 right（沿 175 波 031/032 单体药店断行碎片还原判例）'),
    'LOG-CONF-022': ('LOG-CONF-077',
        'item 246 对账重裁：186/193 语料 defs 全段重排致本行 id→内容失配，'
        '经引用+定义簇对账映射至新 id LOG-CONF-077（80 行双射）；定义簇由 '
        '2 处 2 字面扩为 3 处 3 字面。判据同 021（与 076 同源同证：加盟门店 '
        '三形，断行截尾碎片还原后真异文维持）→ 判 right'),
    'LOG-CONF-061': ('LOG-CONF-149',
        'item 246 对账重裁：186/193 语料 defs 全段重排致本行 id→内容失配，'
        '经引用+定义簇对账映射至新 id LOG-CONF-149（80 行双射）；定义簇由 '
        '2 处 2 字面扩为 3 处 3 字面。实核条文原文：新增形「零售连锁总部的'
        '分支机」（10 字）系 sj-sh-02#A043 长形严格前缀，截断候补命中（断行'
        '截尾碎片）；sj-jx-01#A060 完整定义（药品零售连锁企业的药品零售非法'
        '人分支机构）与 sj-sh-02#A043 完整定义（零售连锁总部的分支机构，由'
        '药品零售连锁企业总部集中管理、统一核算的连锁门店）互不为前缀，法人'
        '属性／管理属性表述实质差异 → 真异文维持，判 right（沿 175 波 061/062 '
        '判据）'),
    'LOG-CONF-062': ('LOG-CONF-150',
        'item 246 对账重裁：186/193 语料 defs 全段重排致本行 id→内容失配，'
        '经引用+定义簇对账映射至新 id LOG-CONF-150（80 行双射）；定义簇由 '
        '2 处 2 字面扩为 3 处 3 字面。判据同 061（与 149 同源同证：直营门店 '
        '三形，断行截尾碎片，真异文维持）→ 判 right'),
}

CONFIRM_APPEND = ('（item 246 对账续记：186/193 语料 defs 全段重排致本行 '
                  'id→内容失配，经引用+定义簇对账映射至新 id {nid}（80 行'
                  '双射）；定义簇内容与 175 代裁决时恒等，175 代判据沿用，'
                  'verdict 维持）')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    K = os.path.join(C, 'checks')

    # 现态发现行
    findings = {}
    for l in open(os.path.join(K, 'logic-findings-01.jsonl'), encoding='utf-8'):
        r = json.loads(l)
        findings[r['id']] = r
    newconf = [r for r in findings.values()
               if r['kind'] == 'conflictingDefinition']

    # 175 代发现行锚（对账基准）
    anchor_txt = subprocess.check_output(
        ['git', 'show', '%s:corpus/drug-reg-lean/checks/logic-findings-01.jsonl'
         % ANCHOR_REF], cwd=os.path.join(C, '..', '..'))
    anchor_conf = {}
    for l in anchor_txt.decode('utf-8').splitlines():
        r = json.loads(l)
        if r['kind'] == 'conflictingDefinition':
            anchor_conf[r['id']] = r
    assert len(anchor_conf) == 80, '175 代 CONF 锚应 80 行'

    # 自动映射：72 行（citation, finding 文本）唯一命中
    byct = collections.defaultdict(list)
    for r in newconf:
        byct[(r['citation'], r['finding'])].append(r)
    mapping = {}
    for oid in anchor_conf:
        if oid in MANUAL:
            continue
        o = anchor_conf[oid]
        c = byct.get((o['citation'], o['finding']), [])
        if len(c) == 1:
            mapping[oid] = c[0]['id']
    mapping.update(MANUAL)
    assert len(mapping) == 80, '映射应 80 行，实得 %d' % len(mapping)
    assert len(set(mapping.values())) == 80, '映射非双射'

    # 对账：76 行 evidence 恒等（簇未变）；4 行实质重裁
    confirm = []   # (old_id, new_id)
    substantive = []  # (old_id, new_id)
    for oid, nid in mapping.items():
        n = findings[nid]
        if oid in SUBSTANTIVE:
            substantive.append((oid, nid))
            continue
        # evidence 恒等检查（175 代同 id 行 vs 现态新行）
        a = anchor_conf[oid]
        if a.get('evidence') == n.get('evidence'):
            confirm.append((oid, nid))
        else:
            # evidence 不恒等但非实质重裁四行——异常，报错
            raise SystemExit('对账异常：%s→%s evidence 失配且非实质重裁行' % (oid, nid))
    assert len(confirm) == 76, 'confirm 应 76 行，实得 %d' % len(confirm)
    assert len(substantive) == 4, 'substantive 应 4 行，实得 %d' % len(substantive)

    # 就地覆盖三裁决文件
    files = ['logic-second-read.jsonl', 'logic-second-read2.jsonl',
             'logic-second-read3.jsonl']
    archive_rows = []
    overwritten = 0
    new_lines = {f: [] for f in files}
    for f in files:
        rows = [json.loads(l) for l in
                open(os.path.join(K, f), encoding='utf-8')]
        for r in rows:
            if r['kind'] != 'conflictingDefinition':
                new_lines[f].append(r)
                continue
            oid = r['id']
            nid = mapping[oid]
            n = findings[nid]
            # 归档旧行
            archive_rows.append(r)
            # 覆盖
            r['id'] = nid
            r['finding'] = n['finding']
            if oid in SUBSTANTIVE:
                note = SUBSTANTIVE[oid][1]
            else:
                note = (r.get('note') or '').strip() + CONFIRM_APPEND.format(nid=nid)
            r['note'] = note
            r['reviewed_by'] = RB
            r['date'] = DATE
            new_lines[f].append(r)
            overwritten += 1
    assert overwritten == 80, '覆盖应 80 行，实得 %d' % overwritten
    assert len(archive_rows) == 80

    if args.dry_run:
        print('dry-run：80 行映射双射，76 confirm + 4 substantive')
        return 0

    # 落盘
    for f in files:
        with open(os.path.join(K, f), 'w', encoding='utf-8') as fh:
            for r in new_lines[f]:
                fh.write(json.dumps(r, ensure_ascii=False) + '\n')
    # 归档
    arch_path = os.path.join(K, 'logic-second-read-conf80-archive.jsonl')
    with open(arch_path, 'w', encoding='utf-8') as fh:
        for r in archive_rows:
            fh.write(json.dumps(r, ensure_ascii=False) + '\n')

    # result.json 续记_item246
    res_path = os.path.join(K, 'logic-second-read-result.json')
    res = json.load(open(res_path, encoding='utf-8'))
    # 错率统计（80 行覆盖后）
    vcount = collections.Counter()
    for f in files:
        for l in open(os.path.join(K, f), encoding='utf-8'):
            r = json.loads(l)
            if r['kind'] == 'conflictingDefinition':
                vcount[r['verdict']] += 1
    res['续记_item246'] = {
        'as_of': DATE,
        'scope': ('挂账销项①（item 246）：186/193 语料随动机检令 '
                  'conflictingDefinition 定义簇 id 全段重排，三波二读裁决 '
                  '80 行 CONF 的 finding 文本与重钉后发现失配（续记_item186 '
                  '段挂账）——按 175 先例逐行对账重裁'),
        'reviewer': RB,
        '失配行数': 80,
        '映射': ('80→80 双射：72 行按（citation, finding 文本）唯一命中新'
                 '发现行；8 行人工对账（加盟门店 021/022→076/077、直营门店 '
                 '061/062→149/150、本指导原则中 043/044→126/127、配方体系 '
                 '059/060→145/146）'),
        '对账结果': {
            '簇未变维持': 76,
            '实质重裁': 4,
            '实质重裁构成': ('4 行定义簇由 2 处 2 字面扩为 3 处 3 字面'
                          '（178 语料新增定义出处）：加盟门店 021/022→076/077'
                          '（断行截尾碎片还原后真异文维持 right）、直营门店 '
                          '061/062→149/150（同）'),
            'verdict变更': 0,
        },
        '并集处置': ('旧 80 行原样归档 checks/logic-second-read-conf80-archive'
                    '.jsonl（旧裁决并排入档不删）；三裁决文件就地覆盖失配行，'
                    '行数恒等 82/4/17 不变，第十段门禁并集恒等不破；对账报告 '
                    'checks/logic-read2-backfill-report.md'),
        '错率续记': ('conflictingDefinition 通道 80 行覆盖后 verdict 分布：'
                    'right %d / wrong %d / unsure %d（76 行 175 代判据沿用 + '
                    '4 行真异文维持，verdict 零变更）' % (
                        vcount['right'], vcount['wrong'], vcount['unsure'])),
        '续记口径': ('三波并排续记不合并（82 件 31.7%、4 件 0.0%、17 件 '
                    '70.6%）；全库 103 件二读覆盖 103/103 维持；续记_item186 '
                    '「80 行 CONF 失配挂账」就此销项'),
    }
    json.dump(res, open(res_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('①对账重裁完成：80 行映射双射，76 维持 + 4 实质重裁（真异文维持），'
          'verdict 零变更；归档 80 行；result 续记_item246 落盘')
    return 0


if __name__ == '__main__':
    sys.exit(main())