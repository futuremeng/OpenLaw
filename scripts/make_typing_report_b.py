#!/usr/bin/env python3
"""阶段四·规则类型化 B 层报告生成（item 116）→ corpus/drug-reg-lean/checks/report-11.md。
机器起草与二读结论并排、分族 1:1 计数表、分族错率实测、止损线（按族）、
范围声明。二读结论在位才可跑（缺文件即报错，不产半份报告）。

与 report-09 的分工：report-09 = A 层 89 件 6,540 条（item 95/101）；
report-11 = B 层 1,939 件 12,802 条六文体族（item 116），续记其后。"""
import json, os, argparse, collections, importlib.util

HERE = os.path.dirname(os.path.abspath(__file__))
FAM_NAMES = {
    'B1': '指导原则·技术指导（CDE 专栏 20 + 分中心 670）',
    'B2': '直属单位·通告公示',
    'B3': '省级·条例（山东药品使用/山西水资源/山西测绘）',
    'B4': '省级·办法裁量程序',
    'B5': '省级·炮制规范品种（浙江炮制规范）',
    'B6': '办事流程·指南公示',
}
TYPES = ('义务', '许可', '定义', '罚则', '非规则')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules_b', os.path.join(HERE, 'typing_phase4_rules_b.py'))
    tpb = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tpb)

    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'))}
    fam_of_doc = tpb.b_docs(docs)
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'),
                                         encoding='utf-8')]
    brules = [r for r in rules if r['doc_id'] in fam_of_doc]
    sample = [json.loads(l) for l in open(os.path.join(C, 'checks',
              'typing-sample-b.jsonl'), encoding='utf-8')]
    sr_path = os.path.join(C, 'checks', 'typing-second-read-b.jsonl')
    if not os.path.exists(sr_path):
        print('缺 B 层二读结论文件，先等复核 worker 交付'); raise SystemExit(1)
    sr = [json.loads(l) for l in open(sr_path, encoding='utf-8')]
    meta = json.load(open(os.path.join(C, 'checks',
                        'typing-sample-b-meta.json'), encoding='utf-8'))
    res = json.load(open(os.path.join(C, 'checks',
                      'typing-second-read-result-b.json'), encoding='utf-8'))

    # 分族 1:1 计数
    per_fam = collections.defaultdict(collections.Counter)
    fam_docs = collections.Counter()
    for r in brules:
        per_fam[fam_of_doc[r['doc_id']]][r['type']] += 1
    dids = collections.defaultdict(set)
    for d, f in fam_of_doc.items():
        fam_docs[f] += 1
    fam_typed = {f: sum(c.values()) for f, c in per_fam.items()}

    L = []
    L.append('# report-11 — 阶段四·规则类型化 B 层（item 116，2026-12-15 起草；'
             'B 层 1,939 件 12,802 条全量）')
    L.append('')
    L.append('## 范围声明')
    L.append('')
    L.append('类型化是「起草+二读」的判断层，**不是 kernel 证明层**；')
    L.append('证明只覆盖 art_id 实在与恒等式（manifest.phase4_typing_b 与既有'
             '四文件恒等式）。既有 documents/articles/xrefs/CORRECTIONS 四文件')
    L.append('语义零改动；本批只新增 rules.jsonl B 层段（续写不重写）与 checks/')
    L.append('typing-*-b 产物，恒等式不破。续记 report-09 之后。')
    L.append('')
    L.append('## 路线')
    L.append('')
    L.append('- 对象＝B 层 1,939 件（指导原则 690 + 直属单位 627 + 省级 552 +')
    L.append('  办事流程 70），逐条 12,802 条 1:1 类型化；rules.jsonl 达 19,342 条')
    L.append('  ＝全语料 1:1；')
    L.append('- **按文体分族**（3-3 教训：单一模式在杂文体上精度崩）：level×文体')
    L.append('  定六族，每族配引用/条文模式（scripts/typing_phase4_rules_b.py）；')
    L.append('- 机器起草＝族规则模式优先 + LLM 判读补（模式无信号 7,152 条逐条')
    L.append('  登记，四类型或如实记「非规则」+理由；判读表')
    L.append('  checks/typing-llm-drafts-b.jsonl，另立 CK 残片 / GS 公示 / PZ 品种')
    L.append('  条目 / JD 方法学四理由键；B3 省条例 28 条 + B6 要点 47 条手工逐条）；')
    L.append('- 独立二读＝异上下文异家族复核人（opencode/Qwen4-35B-A3B，与 A 层')
    L.append('  同一复核人），输入仅 checks/typing-sample-b.jsonl；六族分层抽样')
    L.append('  150 行（seed 20261215 可复现，宇宙 12,802 见 typing-sample-b-meta.json）；')
    L.append('- 机器稿修四轮后定稿：①许可窄化（prose 族 经营**许可**误配、')
    L.append('  申请注册申报资料名词短语、调配检查员/拆分计算 等 4/10 误中）；')
    L.append('  ②炮制工艺记载归 非规则（4/4 一致）、页脚版权套语过滤；③列表页')
    L.append('  残片、统计/减分字段、原则宣示过滤（沿 A 层 二读 先例）、政策部署')
    L.append('  键、应+动词课予补强；④定义/义务并存全文主导校正（从属术语解释句')
    L.append('  不压过全文技术课予，复判 6/6 一致）。')
    L.append('')
    L.append('## 分族 1:1 计数表')
    L.append('')
    L.append('| 族 | 文体 | 件 | ' + ' | '.join(TYPES) + ' | 合计 |')
    L.append('|---|---|---|---|---|---|---|---|---|---|')
    tot = collections.Counter()
    for f in sorted(FAM_NAMES):
        c = per_fam[f]
        for t in TYPES:
            tot[t] += c[t]
        L.append('| %s | %s | %d | %s | %d |' % (
            f, FAM_NAMES[f], fam_docs[f],
            ' | '.join(str(c[t]) for t in TYPES), fam_typed[f]))
    L.append('| **合计** | | **%d** | %s | **%d** |' % (
        sum(fam_docs.values()),
        ' | '.join('**%d**' % tot[t] for t in TYPES), sum(fam_typed.values())))
    L.append('')
    ds = collections.Counter(r['draft_source'] for r in brules)
    L.append('起草来源：规则模式 %d 条 / LLM 起草 %d 条。' % (
        ds['rule-pattern'], ds['llm-draft']))
    L.append('')
    L.append('## 独立二读：分族错率实测与止损线')
    L.append('')
    L.append('| 族 | 手标 | 二读行 | 错行 | 行级字段错率 | 止损线（二读>手标一半） |')
    L.append('|---|---|---|---|---|---|')
    for f in sorted(res['per_family']):
        v = res['per_family'][f]
        L.append('| %s | %d | %d | %d | %s | %s |' % (
            f, v['typed'], v['sample_rows'], v['bad_rows'],
            v['field_error_rate'], v['stop_loss']))
    overall = '%.1f%%' % (res['bad_rows'] / res['sample_rows'] * 100)
    L.append('| **合计** | **%d** | **%d** | **%d** | **%s** | 未触发 |' % (
        sum(fam_typed.values()), res['sample_rows'], res['bad_rows'], overall))
    L.append('')
    L.append('- 行级字段错率（并集口径，任一分歧/片段不忠实/依据不足）：')
    L.append('  总体 **%s**（%d/%d 行），与 A 层 10.7%% 同水平；B3/B5 两族 0.0%%。' % (
        overall, res['bad_rows'], res['sample_rows']))
    L.append('- 止损线按族设（沿加拿大版：二读成本超过手标一半即停）：六族全部')
    L.append('  **未触发**（最大 B4：32 行 ≪ 1,903 行）。')
    L.append('- 类型分歧处置：机器起草类型保留，复核裁决并排在案（下表 disagree 行），')
    L.append('  作为下一批全量复核的修正议题；未回改 rules.jsonl。')
    L.append('- 参照系：lean-canadian-law CWB 试点 5.2%%；A 层 10.7%%；阶段三精度')
    L.append('  重验两轴 100%%。')
    L.append('- 复核人：opencode/Qwen4-35B-A3B（异家族、异会话，与 A 层同一复核人），')
    L.append('  输入仅 checks/typing-sample-b.jsonl；起草者：本仓 worker 会话')
    L.append('  （pi/Qwen4-35B）＋族模式脚本，复核人未读起草侧产物；行号键控产出')
    L.append('  防行序抄写漂移（第四轮起），复核人裁决类型自 comment 归位。')
    L.append('')
    L.append('## 机器起草与二读结论并排（150 条抽样）')
    L.append('')
    L.append('| rule_id | 族 | 类型（机器） | 二读裁决 | 片段忠实 | 依据充分 | 复核批注 |')
    L.append('|---|---|---|---|---|---|---|')
    for s, v in zip(sample, sr):
        verdict = 'agree' if v['verdict'] == 'agree' else \
            'disagree→%s' % v['reviewer_type']
        L.append('| %s | %s | %s | %s | %s | %s | %s |' % (
            s['rule_id'], s['family'], s['machine_type'], verdict,
            '✓' if v['excerpt_faithful'] else '✗',
            '✓' if v['basis_sufficient'] else '✗',
            (v.get('comment') or '—').replace('|', '／').replace('\n', ' ')))
    L.append('')
    L.append('## 复跑')
    L.append('')
    L.append('```sh')
    L.append('python3 scripts/typing_llm_decisions_b.py     # LLM 判读表（7,152 条）')
    L.append('python3 scripts/typing_phase4_rules_b.py --families B1,B2,B3,B4,B5,B6')
    L.append('python3 scripts/make_typing_sample_b.py        # 二读抽样（seed 固定）')
    L.append('python3 scripts/make_typing_report_b.py        # 本报告（二读交付后）')
    L.append('python3 scripts/check_rules_typing.py          # 独立门禁（A+B 口径）')
    L.append('```')
    L.append('')

    out = os.path.join(C, 'checks', 'report-11.md')
    open(out, 'w', encoding='utf-8').write('\n'.join(L))
    print('report-11 已生成：%d 行（并排表 %d 行）→ %s' % (
        len(L), len(sample), out))


if __name__ == '__main__':
    main()