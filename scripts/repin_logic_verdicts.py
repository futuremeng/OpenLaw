#!/usr/bin/env python3
"""repin_logic_verdicts.py — item 175 挂账销项：defs 重钉失配对账 + 裁决覆盖。

背景：151 统一合时 check_logic_family 检查点 defs 重置，把 41 个 id
（LOG-CONF-023…063 段）重钉新内容；前两波二读裁决文件（wave1
logic-second-read.jsonl 82 行 / wave2 logic-second-read2.jsonl 4 行）
就此部分 id→内容失配。另 005/006（严重伤害）finding 文本因新跑加
「含前缀截断候补」标注而字面重导。

处置（并集纪律：旧裁决不删）：
- 43 条失配行按重钉后 id 定位新对象，对照条文原文 + logic-kinds-criteria.md
  判据逐行重裁（41 件真重钉全量重裁；005 裁决变更 unsure→wrong，006 维持）；
- 旧 43 行原样归档 checks/logic-second-read-repin-archive.jsonl；
- 三裁决文件就地覆盖失配行（行数恒等 82/4/17 不变，第十段门禁并集恒等不破）。

用法：python3 scripts/repin_logic_verdicts.py [--corpus …] [--dry-run]
"""
import json
import os
import argparse

RB = 'pi/Claude dispatch worker（item 175 挂账销项对账重裁，异上下文异会话，非 151 起草系谱）'
DATE = '2026-12-16'

# 逐簇判据（对照 checks/logic-kinds-criteria.md + 条文原文核实）
NOTES = {
    '医疗器械批发': '真异文：4 处定义＝gz-0a75859763e7#A071 / tz-ylcsj-878#A071 长形（…销售给医疗器械生产企业、医疗器械经营企业、医疗器械使用单位或者其他有合理使用需求的单位…）＋ylqxjy-2017 / ylqxjy-2014#A062 短形（…销售给具有资质的经营企业或者使用单位…）。短形非长形严格前缀（「将医疗器械销售给」后分岔 具／医），截断候补不命中；两形在条文原文内均为句号收束的完整定义，无采集截尾；同指下销售对象表述实质差异 → 4 处同簇判 right',
    '医疗器械零售': '真异文：短形「…直接销售给消费者个人使用的…」vs 长形「…直接销售给消费者的…」（gz-0a75859763e7 / tz-ylcsj-878 vs ylqxjy-2017 / 2014）。消费者后分岔 个／的，非严格前缀；两形均完整定义无截尾；销售对象表述实质差异 → 4 处同簇判 right',
    '单体药店': '真异文：sj-jx-01#A060 定义体内断行「…药品零售经营企／业。」致捕获碎片止于「经营企」，还原后完整形＝药品零售连锁企业以外的药品零售经营企业；sj-cq-02#A037 为…药品零售企业。碎片非长形严格前缀（零售后经／企分岔），还原后 经营企业 vs 企业 实质差异、同指非同形异词 → 发现成立判 right',
    '及时改正': '真异文：5 处定义＝sj-hl-01#A013 / sj-hb-03#A009 / sj-gz-01#A008 短形（当事人…尚未立案调查且责令改正之前主动改正）＋sj-js-05#A011（含 A011.2 同条异采集）长形三段式（…发现线索之前…责令改正之后…责令改正后按要求改正）。短形非长形严格前缀（监督管理部门／监管部门分岔），两形均完整定义；情形范围（立案调查 vs 线索发现＋三档改正）实质差异 → 5 处同簇判 right',
    '本办法所称互联网药品信息服务': '误报：3 处定义 gz-420eaf67b1ae#A002 / hlwy-2017#A002 为全角括号、hlwy-2004#A002 为半角括号——两种「字面」仅括号全角/半角转录形之差，其余文字逐字相同；字面比对只压空白不压括号，把转录形差异计为两种字面。无实质异文（非同形异词亦非截断，属转录差）→ 3 处同簇判 wrong',
    '本办法所称行政处罚裁量基准': '误报：2 处同出 sj-zj-01#A002（A002 / A002.2 同条异采集）。041 行 body 为完整定义；042 行 body「市场监督管理」（6 字）系条文内断行「市场监督管理／部门按照…」截尾碎片，短于 8 字截断候补门槛未获标注，但断行截尾显然、非真异文 → 两行同源判 wrong',
    '本指导原则中': '误报：2 处定义同出 tz-ypdwq-542#S014，定语「本指导原则中」系归属伪影（实为 发酵原料药 与 半合成 两个术语的定义，均带「本指导原则中，系指…」被误归并同一定语）；两 body 又均为条文内断行截尾碎片（「自然界存在或通过传」「发酵工艺后进行的一步或」）→ 断行截尾＋定语伪影非真异文，判 wrong',
    '本规则所称行政处罚裁量权': '真异文：4 处定义 3 种字面（强错误级）＝sj-cq-01#A003 / sj-js-05#A002（含 A002.2）含「当事人主观过错」因素式＋sj-hl-01#A002「全省各级…依据…等情形」式；同指行政处罚裁量权，主体范围（全省各级／各级）与考量因素有无属实质差异、互不为前缀 → 4 处同簇判 right',
    '标准复核': '真异文：3 处定义＝gz-64f22ae9da48#A051 / tz-ydc-220#A051「申报药品标准」式 2 处＋sj-yn-02#S001「申报制剂标准」式 1 处；标准复核同指（注册检验环节，两文档均与样品检验并置定义），申报对象表述差异实质、非前缀截断 → 3 处同簇判 right',
    '样品检验': '真异文：3 处定义同文档对＝gz-64f22ae9da48 / tz-ydc-220#A051「按照申请人申报或者药品审评中心核定的药品质量标准…实验室检验」＋sj-yn-02#S001「按照申请人草拟的制剂质量标准…实验室检验，以及有因抽验检验」；样品检验同指，标准来源与情形外延（有因抽验）差异实质、非前缀截断 → 3 处同簇判 right',
    '检测结果解释以及注意事项等重要信息': '真异文：4 处定义 2 种字面＝tz-ylcsj-971#S002 / tz-ylcsj-1148#S003 / tz-ylcsj-1277#S003「导实验室工作人员…给出合理医学解释的重要依据」3 处＋tz-ylcsj-1302#S003「导使用人员…合理应用试验结果的重要技术性文件」1 处；定语系采集归属短语但 4 处定义真实存在且互不为前缀（无截断候补），同指说明书重要信息文件、使用对象与用途表述实质差异 → 4 处同簇判 right',
    '此处所称配方体系近似产品': '真异文：2 处定义同出 sj-sn-16#S001（同文「（三）此处所称配方体系近似产品」出现两次），两形仅「防腐剂」一词增减之差、均以句号收束完整——同文自异为真异文最强信号；非前缀（香精后 分岔 pH／防腐剂）→ 同簇判 right',
    '直营门店': '真异文：2 处定义＝sj-jx-01#A060「药品零售连锁企业的药品零售非法人分支机构」＋sj-sh-02#A043「零售连锁总部的分支机构，由药品零售连锁企业总部集中管理、统一核算的连锁门店」；同指直营门店，法人属性／管理属性表述实质差异、互不为前缀 → 判 right',
    '药品': '真异文（154 波 064–066 药品 4 处定义簇同源第 4 处）：sj-gz-12#A002 短形（…包括中药、化学药和生物制品等）vs ypfl-2001 / 2013 / 2015 长形（…包括中药材、中药饮片…），「包括中药」后分岔非严格前缀，短形系完整定义带自释条款——本行（LOG-CONF-063）与 064–066 同簇同判 → right',
}

# 005/006：finding 文本重导（新跑加截断候补标注）
NOTE_005 = ('截断候补命中：2 处定义实为同一完整定义的不同截断位——gz-0bed16006568#A004 body'
            '「有下列情况之一者：1.危及生命」按 ；截于首项后；tz-ylcsj-889#A004 body'
            '「有下列情况之一者：」按条文 \n 截于首项前；短形 9 字为长形严格前缀、命中 ≥8 字门槛，'
            '新发现已加「含前缀截断候补」标注，两侧条文原文实为同一三项清单（危及生命／永久性伤害／'
            '医疗措施）→ 采集断行截尾非真异文，裁决由 unsure 变更 wrong')
NOTE_006_APPEND = ('（item 175 对账续记：新跑发现加「含前缀截断候补」标注，9 字短形严格前缀命中 ≥8 字'
                   '门槛，与原判据一致——verdict 维持 wrong）')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    K = os.path.join(C, 'checks')

    findings = {json.loads(l)['id']: json.loads(l)
                for l in open(os.path.join(K, 'logic-findings-01.jsonl'), encoding='utf-8')}
    files = ['logic-second-read.jsonl', 'logic-second-read2.jsonl', 'logic-second-read3.jsonl']
    waves = {}
    for f in files:
        waves[f] = [json.loads(l) for l in open(os.path.join(K, f), encoding='utf-8')]

    replacements = {}
    for f in files:
        for r in waves[f]:
            fid = r['id']
            cur = findings.get(fid)
            if cur is None or cur['finding'] == r.get('finding'):
                continue
            term = cur['finding'].split('「')[1].split('」')[0]
            if fid in ('LOG-CONF-005',):
                verdict, note = 'wrong', NOTE_005
            elif fid in ('LOG-CONF-006',):
                verdict, note = 'wrong', r['note'].strip() + NOTE_006_APPEND
            else:
                assert term in NOTES, 'no note for %s (%s)' % (fid, term)
                verdict = 'wrong' if term in (
                    '本办法所称互联网药品信息服务',
                    '本办法所称行政处罚裁量基准',
                    '本指导原则中') else 'right'
                note = NOTES[term]
            replacements[fid] = {
                'id': fid, 'kind': cur['kind'], 'severity': cur['severity'],
                'finding': cur['finding'], 'verdict': verdict, 'note': note,
                'reviewed_by': RB, 'date': DATE,
            }
    print('失配行数（覆盖）：%d' % len(replacements))
    from collections import Counter
    print('重裁 verdict 分布：', dict(Counter(v['verdict'] for v in replacements.values())))

    # 归档旧行（并集纪律：旧裁决不删）
    archive = []
    for f in files:
        for r in waves[f]:
            if r['id'] in replacements:
                a = dict(r)
                a['archived_from'] = 'checks/' + f
                a['archived_item'] = '175（defs 重钉失配，被重钉后裁决覆盖）'
                archive.append(a)
    ap_path = os.path.join(K, 'logic-second-read-repin-archive.jsonl')
    if not args.dry_run:
        with open(ap_path, 'w', encoding='utf-8') as fh:
            for a in archive:
                fh.write(json.dumps(a, ensure_ascii=False) + '\n')
    print('归档旧行：%d → checks/logic-second-read-repin-archive.jsonl' % len(archive))

    # 覆盖三文件失配行（行序、行数不变）
    if not args.dry_run:
        for f in files:
            with open(os.path.join(K, f), 'w', encoding='utf-8') as fh:
                for r in waves[f]:
                    row = replacements.get(r['id'], r)
                    fh.write(json.dumps(row, ensure_ascii=False) + '\n')

    # 复验：行数恒等 + 第十段同构校验
    fids = set(findings)
    seen = {}
    total = 0
    for f in files:
        rows = [json.loads(l) for l in open(os.path.join(K, f), encoding='utf-8')]
        total += len(rows)
        for r in rows:
            assert r['id'] in fids, r['id']
            assert findings[r['id']]['kind'] == r['kind'], r['id']
            assert r['verdict'] in ('right', 'wrong', 'unsure')
            assert (r.get('note') or '').strip()
            assert r['id'] not in seen, 'dup %s' % r['id']
            seen[r['id']] = f
    assert total == len(findings) and set(seen) == fids
    print('复验通过：行数并集恒等 %d 行 / id 并集 %d / kind 恒等 / 判据非空' % (total, len(seen)))

    # 各波错率（并排续记口径）
    for f in files:
        rows = [json.loads(l) for l in open(os.path.join(K, f), encoding='utf-8')]
        c = Counter(r['verdict'] for r in rows)
        n = len(rows)
        print('%s：%d 行 → right %d / wrong %d / unsure %d，错率 %.1f%%'
              % (f, n, c.get('right', 0), c.get('wrong', 0), c.get('unsure', 0),
                 100.0 * (c.get('wrong', 0) + c.get('unsure', 0)) / n))
    # 全库二读覆盖与 conf 通道分布
    allrows = [json.loads(l) for f in files for l in open(os.path.join(K, f), encoding='utf-8')]
    c = Counter(r['verdict'] for r in allrows)
    print('全库 103 件：right %d / wrong %d / unsure %d，错率 %.1f%%'
          % (c['right'], c['wrong'], c['unsure'], 100.0 * (c['wrong'] + c['unsure']) / len(allrows)))
    conf = [r for r in allrows if findings[r['id']]['kind'] == 'conflictingDefinition']
    c2 = Counter(r['verdict'] for r in conf)
    print('conflictingDefinition 通道 80 件：right %d / wrong %d / unsure %d'
          % (c2['right'], c2['wrong'], c2['unsure']))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())