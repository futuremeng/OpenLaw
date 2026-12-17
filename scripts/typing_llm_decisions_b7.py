#!/usr/bin/env python3
"""生成 checks/typing-llm-drafts-b7.jsonl：B7 药典·法定标准 族无信号条文
的逐条 LLM 判读表（item 247，判读者=起草会话，与 item 116/155 同纪律：
非规则按理由键登记、理由如实随行）。

B7 判读口径（沿 B 层理由键，另立 B7 一键）：
- 理由键：QY 卷端题录残片（前言/编写名单/索引/目录/版权页/二维码）
  【B7 新立】；PZ 品种条目属性与空文记载（沿 B5 键：见二部品种正文
  引致残片/【处方】残片/空文标题兜底）；JS 方法学与技术记载（沿基座
  键：通则方法学 prose「本法系…」方法描述、检查程序技术记载）；
  DX 制度宣示（2015 总则 编制构成与停止使用宣示）；
- 条文级判读顺序：卷端题录 > 总则 > 方法学 > 品种残片/空文 > 默认如实；
- 大族走族特征规则批量登记（判读者按族抽样核对后固化，理由如实随行，
  沿 typing_llm_decisions_b.py 纪律）；二读分层抽样复核错率。

用法：
  python3 scripts/typing_llm_decisions_b7.py            # 生成判读表
  python3 scripts/typing_llm_decisions_b7.py --check    # 只校验覆盖恒等
"""
import json, os, re, sys, argparse, collections, importlib.util

HERE = os.path.dirname(os.path.abspath(__file__))
C = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
NONRULE = '非规则'

REASON_NEW_B7 = {
    'QY': '卷端题录残片（前言/编写名单/索引/目录/版权页）',
}

# 卷端题录（前言/编写/名单/索引/目录/版权/CIP/ISBN/二维码/责任编辑）
FRONTMATTER = re.compile(
    r'(前言|编制说明|编写工作人员|委员会名单|编写人员|CIP数据|CIP|ISBN|'
    r'二维码|责任编辑|出版发行|在版编目)')
INDEX_HEAD = re.compile(r'^\s*(索\s*引|中文索引|Index)')
# 总则（2015 年版 各部卷首 总则：编制构成/停止使用/同等效力 制度宣示）
ZONGZE = re.compile(r'^\s*总\s*则')
# 方法学（通则 四位码 测定法/检查法/… 与 本法系/本法用于/本法采用 方法描述）
METHOD_HEAD = re.compile(
    r'^\s*\d{4}[^。；\n]{0,30}(?:测定法|检查法|检定法|核验法|效价|'
    r'通则|指导原则|法)|^\s*本法(?:系|用于|采用|依据)')
# 品种残片/空文（见二部品种正文 引致残片、【处方】/【类别】残片、空文兜底）
CROSSREF = re.compile(r'见[一二三四]部品种正文')


def load_tp():
    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules_b', os.path.join(HERE, 'typing_phase4_rules_b.py'))
    tpb = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tpb)
    return tpb


def classify(a):
    """单条判读：卷端 > 总则 > 方法学 > 品种残片/空文 > 默认如实登记。"""
    t = a['text']
    if INDEX_HEAD.match(t[:40]):
        return NONRULE, 'QY 卷末索引题录残片（拼音序/笔画序 条目与页码）'
    if FRONTMATTER.search(t[:600]):
        if re.search(r'(编写工作人员|委员会名单|编写人员)', t[:300]):
            return NONRULE, 'QY 卷首编写名单题录'
        if re.search(r'(前言|编制说明)', t[:120]):
            return NONRULE, 'QY 卷首前言与编制说明'
        return NONRULE, 'QY 卷端题录残片（版权/CIP/ISBN/二维码）'
    if ZONGZE.match(t[:60]):
        return NONRULE, 'DX 总则制度宣示（编制构成/停止使用/同等效力）'
    if len(t) < 150:
        if CROSSREF.search(t):
            return NONRULE, 'PZ 品种条目引致残片（见二部品种正文/类别贮藏）'
        if re.search(r'【(处方|制法|类别|性状|贮藏|规格)】', t):
            return NONRULE, 'PZ 品种条目残片记载（处方/类别/贮藏 片段）'
        return NONRULE, 'PZ 品种空文标题兜底（截断/空文 如实保留）'
    if METHOD_HEAD.match(t):
        return NONRULE, 'JS 方法学与技术记载（本法系… 方法描述 prose）'
    return NONRULE, 'JS 技术与程序记载（如实登记，二读复核）'


def build():
    tpb = load_tp()
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'),
                                        encoding='utf-8')]
    ydwc = [a for a in arts if a['doc_id'].startswith('ydwc-')]
    assert len(ydwc) == 17566, 'B7 应 17,566 条，实为 %d' % len(ydwc)
    out = []
    stats = collections.Counter()
    for a in ydwc:
        if tpb.adjudicate(a, 'B7')[0] != NONRULE:
            continue
        dec, reason = classify(a)
        out.append({'art_id': a['art_id'], 'family': 'B7',
                    'decision': dec, 'reason': reason})
        stats[reason.split(' ')[0]] += 1
    aids = [r['art_id'] for r in out]
    assert len(aids) == len(set(aids)), '判读表重复'
    return out, stats


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--check', action='store_true')
    args = ap.parse_args()
    if args.check:
        table = {json.loads(l)['art_id'] for l in open(
            os.path.join(C, 'checks', 'typing-llm-drafts-b7.jsonl'),
            encoding='utf-8')}
        tpb = load_tp()
        need = set()
        for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
            a = json.loads(l)
            if a['doc_id'].startswith('ydwc-') and \
                    tpb.adjudicate(a, 'B7')[0] == NONRULE:
                need.add(a['art_id'])
        print('无信号 %d / 判读表 %d / 差 %s' % (
            len(need), len(table), sorted(need ^ table)[:5] or '无'))
        sys.exit(0 if need == table else 1)
    out, stats = build()
    path = os.path.join(C, 'checks', 'typing-llm-drafts-b7.jsonl')
    with open(path, 'w', encoding='utf-8') as f:
        for r in out:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')
    print('B7 判读表 %d 条 → %s（理由键 %s）' % (
        len(out), path, dict(stats)))


if __name__ == '__main__':
    main()