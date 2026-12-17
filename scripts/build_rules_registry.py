#!/usr/bin/env python3
"""规则块登记册生成器（item 148；item 247 待类型化批两块 认领销项）。

把 rules.jsonl 全语料 38,304 条（item 247 后，分账 19,527 现行 + 1,204
修法史第二批历史 + 17,573 待类型化批）按 文体族 × 制度主题 分块，立
完成度台账：
  checks/rules-registry.jsonl（机读，一块一行）+ checks/rules-registry.md（人读）。
路线＝lean-canadian-law 规则块登记册模式适配我方；分块以 doc_id 为界，
块间不重不漏，块恒等式 = 38,304。

零语料扰动：rules.jsonl 与 documents/articles/xrefs/CORRECTIONS 四文件
只读不改；本脚本只新增 checks/rules-registry.* 并给 manifest 加法式挂段。

复跑：
  python3 scripts/build_rules_registry.py [--corpus corpus/drug-reg-lean]
退出码 0 = 生成成功（幂等：输入不变则产物字节不变）。
"""
import json, os, sys, hashlib, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
TYPES = ['义务', '许可', '定义', '罚则', '非规则']
HIST_DOCS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
# 修法史第二批 24 件（item 144 入库，item 155 类型化收口）：历史版本与
# 部门规章修改决定另册，1,204 条 1:1 已起草并三文体族二读收口。
HIST2_DOCS = (
    'ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013', 'ypfl-dec-2015',
    'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016', 'ypstl-dec-2019',
    'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017', 'ypsc-2017',
    'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004', 'hlwy-2004', 'ypsc-2004',
    'ylqxsc-2014', 'ylqxjy-2014', 'ypjg-2003', 'ypgsp-2013',
    'ypjgjd-2012', 'ypgspjd-2016')
A_LEVELS = {'法律', '行政法规', '部门规章'}

# B4 省级办法：doc_id 省码 → 省显示名（ISO 3166-2 码，来源原文照录纪律：
# 省名取省局自署全称不便入块名，用中性短名，逐件核对见 report/tasks 台账）
PROV = {
    'ah': '安徽', 'bj': '北京', 'cq': '重庆', 'fj': '福建', 'gd': '广东',
    'gs': '甘肃', 'gx': '广西', 'gz': '贵州', 'ha': '河南', 'hb': '湖北',
    'he': '河北', 'hi': '海南', 'hl': '黑龙江', 'hn': '湖南', 'jl': '吉林',
    'js': '江苏', 'jx': '江西', 'ln': '辽宁', 'nm': '内蒙古', 'nx': '宁夏',
    'qh': '青海', 'sc': '四川', 'sd': '山东', 'sh': '上海', 'sn': '陕西',
    'sx': '山西', 'tj': '天津', 'xj': '新疆', 'xz': '西藏', 'yn': '云南',
    'zj': '浙江',
}

# A 层制度主题：按序判定，先中先属（一块一主题，不重不漏由判定序保证）
A_THEMES = [
    ('A-HZ', '化妆品', lambda did, t: '化妆品' in t),
    ('A-YM', '疫苗与血液制品',
     lambda did, t: did == 'ypmfl-2019' or '血液制品' in t),
    ('A-JD', '麻精毒药与化学品管控',
     lambda did, t: did == 'mjyl-2024' or any(
         k in t for k in ('易制毒', '毒性药品', '监控化学品'))),
    ('A-ZY', '中药', lambda did, t: '中医药' in t or '中药品种' in t),
    ('A-QX', '医疗器械',
     lambda did, t: did == 'jlqx-2024' or '医疗器械' in t or '体外诊断' in t),
    ('A-YP', '药品监管',
     lambda did, t: did in ('ypfl-2019', 'ypstl-2002', 'ypstl-2026')
     or '药品' in t),
]
A_FALLBACK = ('A-ZH', '综合通用立法')

# 待类型化批（item 247）认领销项两块（item 186 归族建块、item 178/193
# 新采）：B7-YDWC 药典 12 件 17,566 条 + B2-YDWC 药典委公告 8 件 8 条
# （含 tz-ydwc-01 已起草 1 条 在 B 层 12,802 口径内）——1:1 起草 17,573 条
# 新销 + 异上下文二读（B7 分层 120 行 + B2-YDWC 全量 8 行）收口，两块
# done + FIFO 认领。B2-YDWC 块 族字段 为 B2，块号判定 必须在 族判定 之前。
BACKFILL_BLOCKS = ('B7-YDWC', 'B2-YDWC')

# B2 直属单位·通告公示 按机构分块（doc_id 前缀判机构）
B2_GROUPS = [
    ('B2-CDE', '药品审评系（药审中心及分中心）', {'ydwq', 'ydc', 'cde'}),
    ('B2-QX', '医疗器械审评系（器审中心及分中心）', {'ylcsj', 'ylqxdwq', 'cmde'}),
    # 药典委 公告 独立成块（item 186 归族建块）：2015/2020/2025 三版
    # 颁布/实施/增补本 公告 8 件（tz-ydwc-01…08；08 = 2025年第32号 实施
    # 公告，item 193 新采），其中 7 件 新采 待类型化另册（item 178/193），
    # 块未收口 待认领。
    ('B2-YDWC', '药典委公告（三版颁布/实施/增补本）', {'ydwc'}),
]
B2_FALLBACK = ('B2-QT', '其他直属单位')

B_FAMILIES = {
    'B1': ('B1', '指导原则·技术指导'),
    'B3': ('B3', '省级·条例'),
    'B5': ('B5', '省级·炮制规范品种'),
    'B6': ('B6', '办事流程·指南公示'),
}


def sha256_file(p):
    with open(p, 'rb') as f:
        return hashlib.sha256(f.read()).hexdigest()


def a_theme(did, title):
    for code, name, pred in A_THEMES:
        if pred(did, title):
            return code, name
    return A_FALLBACK


def classify(docs):
    """doc_id → (family, block_id, theme)。A 层 89 件、B 层 1,958 件、历史 3 件。

    B 层 含 item 186 归族建块：B7 药典·法定标准 12 件（item 178 新采 8 件
    + item 193 新采 2015 年版 4 件）与 B2-YDWC 药典委公告 8 件（含 7 件
    新采；08 = 32号 实施公告，item 193）——两块 unclaimed 待认领。
    """
    out = {}
    for did, d in docs.items():
        lv = d['level']
        pfx = did.split('-')[0]
        if did in HIST_DOCS:
            out[did] = ('HIST', 'HIST-%s' % did.upper().replace('-', '_'),
                        '修法历史（沿母法族文体）')
        elif did in HIST2_DOCS:
            out[did] = ('HIST2', 'HIST2-%s' % did.upper().replace('-', '_'),
                        '修法史第二批·历史版本与修改决定（item 155 已类型化）')
        elif lv in A_LEVELS:
            code, name = a_theme(did, d['title'])
            out[did] = ('A', code, 'A 层·' + name)
        elif lv == '指导原则':
            out[did] = ('B1', 'B1', 'B1 指导原则·技术指导')
        elif lv == '直属单位文件':
            sub = did.split('-')[1] if '-' in did else ''
            for code, name, prefixes in B2_GROUPS:
                if sub in prefixes:
                    out[did] = ('B2', code, 'B2 ' + name)
                    break
            else:
                out[did] = ('B2', B2_FALLBACK[0], 'B2 ' + B2_FALLBACK[1])
        elif lv == '省级文件':
            if pfx == 'bcfl':
                out[did] = ('B3', 'B3', 'B3 省级·条例')
            elif pfx == 'pzhz':
                out[did] = ('B5', 'B5', 'B5 省级·炮制规范品种')
            elif pfx == 'sj':
                prov = did.split('-')[1]
                assert prov in PROV, '未知省码 %s' % did
                out[did] = ('B4', 'B4-%s' % PROV[prov],
                            'B4 省级·办法裁量程序（%s）' % PROV[prov])
            else:
                raise AssertionError('未归族省级文件 %s' % did)
        elif lv == '办事指南/流程文件':
            out[did] = ('B6', 'B6', 'B6 办事流程·指南公示')
        elif lv == '药典':
            # 药典三缺口取源批（item 178）+ 残留补采批（item 193 2015
            # 年版 4 件）+ 取源收尾批（item 292 增补本 2 件）：法定标准
            # 独立成族——沿 typing_phase4_rules_b.FAMILIES 同名 B7；
            # 14 件 19,003 条＝17,566 已类型化 done（item 247）+ 1,437
            # 待类型化另册（typing-untyped-dump-source-close292.jsonl）。
            out[did] = ('B7', 'B7-YDWC', 'B7 药典·法定标准')
        else:
            raise AssertionError('未归族层级 %s / %s' % (did, lv))
    return out


def doc_of_rule(rule_id):
    return rule_id.split('#')[0][2:]  # R-<doc_id>#<...> → doc_id


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d

    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')]
    by_block = collections.defaultdict(list)
    for r in rules:
        by_block[r['doc_id']].append(r)

    # 二读产物（A 层 / B 层，异上下文异家族复核人）
    sr_a = [json.loads(l) for l in
            open(os.path.join(C, 'checks/typing-second-read.jsonl'), encoding='utf-8')]
    sr_b = [json.loads(l) for l in
            open(os.path.join(C, 'checks/typing-second-read-b.jsonl'), encoding='utf-8')]
    sr_h2_path = os.path.join(C, 'checks/typing-second-read-h2.jsonl')
    sr_h2 = ([json.loads(l) for l in open(sr_h2_path, encoding='utf-8')]
             if os.path.exists(sr_h2_path) else [])
    res_h2_path = os.path.join(C, 'checks/typing-second-read-result-h2.json')
    res_h2 = (json.load(open(res_h2_path, encoding='utf-8'))
              if os.path.exists(res_h2_path) else None)
    # 修法历史（尾批）二读产物（item 176 收口，异上下文复核人 44 行）
    sr_hist_path = os.path.join(C, 'checks/typing-second-read-hist.jsonl')
    sr_hist = ([json.loads(l) for l in open(sr_hist_path, encoding='utf-8')]
               if os.path.exists(sr_hist_path) else [])
    res_hist_path = os.path.join(C, 'checks/typing-second-read-result-hist.json')
    res_hist = (json.load(open(res_hist_path, encoding='utf-8'))
                if os.path.exists(res_hist_path) else None)
    # 待类型化批二读产物（item 247 收口，异上下文复核人 128 行）
    sr_b7_path = os.path.join(C, 'checks/typing-second-read-backfill.jsonl')
    sr_b7 = ([json.loads(l) for l in open(sr_b7_path, encoding='utf-8')]
              if os.path.exists(sr_b7_path) else [])
    res_b7_path = os.path.join(C, 'checks/typing-second-read-result-backfill.json')
    res_b7 = (json.load(open(res_b7_path, encoding='utf-8'))
              if os.path.exists(res_b7_path) else None)
    res_a = json.load(open(os.path.join(C, 'checks/typing-second-read-result.json'), encoding='utf-8'))
    res_b = json.load(open(os.path.join(C, 'checks/typing-second-read-result-b.json'), encoding='utf-8'))
    sr_a_by_doc = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_a)
    sr_b_by_doc = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_b)
    sr_h2_by_doc = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_h2)
    sr_hist_by_doc = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_hist)
    sr_b7_by_doc = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_b7)
    def _bad(r):
        return (r['verdict'] != 'agree'
                or not r.get('excerpt_faithful', True)
                or not r.get('basis_sufficient', True))
    sr_a_bad = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_a if _bad(r))
    sr_b_bad = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_b if _bad(r))
    sr_h2_bad = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_h2 if _bad(r))
    sr_hist_bad = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_hist if _bad(r))
    sr_b7_bad = collections.Counter(doc_of_rule(r['rule_id']) for r in sr_b7 if _bad(r))

    cls = classify(docs)
    blocks = collections.OrderedDict()
    for did in sorted(docs):
        fam, code, theme = cls[did]
        b = blocks.setdefault(code, {
            'block_id': code, 'family': fam, 'theme': theme,
            'doc_ids': [], 'docs': 0, 'rules': 0,
            'type_totals': {t: 0 for t in TYPES},
            'draft_source': collections.Counter(),
        })
        b['doc_ids'].append(did)
    for code, b in blocks.items():
        b['docs'] = len(b['doc_ids'])
        for did in b['doc_ids']:
            for r in by_block.get(did, []):
                b['rules'] += 1
                b['type_totals'][r['type']] += 1
                b['draft_source'][r['draft_source']] += 1

    # 二读覆盖与状态：起草 1:1 + 抽样二读收口（该文体族已做分层抽样且
    # 错率已实测）= done；修法历史 3 块沿 item 176 收口（条文分层抽样
    # 44 行异上下文二读，错率已实测、止损线未触发）= done + FIFO 认领；
    # 修法史第二批 24 块沿 item 155 收口（三文体族分层抽样 120 行异上下文
    # 二读，错率已实测、两道止损线未触发）= done；
    # verified 留给全量复核/内核级验证完成后由认领人署名升格（当前 0 块）。
    order = ['A-ZH', 'A-YP', 'A-QX', 'A-HZ', 'A-YM', 'A-JD', 'A-ZY',
             'B1', 'B2-CDE', 'B2-QX', 'B2-YDWC', 'B2-QT', 'B3', 'B6',
             'B5', 'B7-YDWC']
    order += ['B4-%s' % PROV[p] for p in sorted(PROV)]
    order += ['HIST-%s' % d.upper().replace('-', '_') for d in HIST_DOCS]
    order += ['HIST2-%s' % d.upper().replace('-', '_') for d in HIST2_DOCS]
    assert sorted(order) == sorted(blocks), '块集合不齐'

    registry = []
    for code in order:
        b = blocks[code]
        fam = b['family']
        if fam == 'A':
            rows, bad = sr_a_by_doc, sr_a_bad
            covered = True
            basis = 'checks/typing-second-read-result.json'
            report = 'checks/report-09.md'
        elif b['block_id'] in BACKFILL_BLOCKS and sr_b7:
            # 待类型化批（item 247）：B7-YDWC 分层 120 行 + B2-YDWC
            # 8 件 全量 8 行 异上下文二读 收口（B2-YDWC 块 族字段 为 B2，
            # 块号判定 必须在 族判定 之前）
            rows, bad = sr_b7_by_doc, sr_b7_bad
            covered = True
            basis = 'checks/typing-second-read-result-backfill.json'
            report = 'checks/report-14.md'
        elif fam in ('B1', 'B2', 'B3', 'B4', 'B5', 'B6'):
            rows, bad = sr_b_by_doc, sr_b_bad
            covered = True
            basis = 'checks/typing-second-read-result-b.json'
            report = 'checks/report-11.md'
        elif fam == 'HIST2' and sr_h2:
            rows, bad = sr_h2_by_doc, sr_h2_bad
            covered = True
            basis = 'checks/typing-second-read-result-h2.json'
            report = 'checks/report-12.md'
        elif fam == 'HIST' and sr_hist:
            rows, bad = sr_hist_by_doc, sr_hist_bad
            covered = True
            basis = 'checks/typing-second-read-result-hist.json'
            report = 'checks/report-13.md'
        else:
            rows, bad = collections.Counter(), collections.Counter()
            covered = False
            basis = None
            report = None
        # 待认领 两块已沿 item 247 收口（见上 BACKFILL_BLOCKS 分支）；
        # 历史 pending 叙事保留在 md 状态口径 段。
        n_rows = sum(rows.get(d, 0) for d in b['doc_ids'])
        n_bad = sum(bad.get(d, 0) for d in b['doc_ids'])
        sr = {'covered': covered, 'sample_rows': n_rows, 'bad_rows': n_bad}
        if covered:
            sr['basis'] = basis
            sr['report'] = report
            sr['method'] = ('异上下文异家族复核人·三文体族分层抽样（H2-LAW/H2-REG/'
                            'H2-RULE，120 行，块内行数为该块落样）' if fam == 'HIST2' else
                            ('异上下文复核人·B7 分层抽样 120 行 + B2-YDWC 8 件 全量 8 行'
                             '（待类型化批，item 247，块内行数为该块落样）'
                             if b['block_id'] in BACKFILL_BLOCKS else
                             ('异上下文复核人·件×类型 条文分层抽样（44 行，ypfl-2015 24 /'
                              ' ypstl-2024 19 / ypsd-2024 1 全量，块内行数为该块落样）'
                              if fam == 'HIST' else
                              '异上下文异家族复核人·分层抽样（族级覆盖，块内行数为该块落样）')))
        else:
            sr['pending'] = (
                            '185 条修法历史已 1:1 起草、独立二读未做（沿 report-09 口径待认领）'
                             if fam == 'HIST' else
                             '修法史第二批 24 块待二读收口（沿 report-11 口径）')
        registry.append({
            'block_id': b['block_id'], 'family': fam, 'theme': b['theme'],
            'doc_ids': sorted(b['doc_ids']), 'docs': b['docs'], 'rules': b['rules'],
            'type_totals': {t: b['type_totals'][t] for t in TYPES},
            'draft_source': dict(b['draft_source']),
            'second_read': sr,
            'status': 'done' if covered else 'unclaimed',
            'claim': None,
        })

    # FIFO 认领记功（item 176 首登台账：修法历史 3 块按块序登记，
    # order 全库唯一递增；复核人≠起草者——起草为 item 116 会话脚本+LLM）
    CLAIM_ORDER = 0
    for b in registry:
        if b['family'] == 'HIST' and b['second_read'].get('covered'):
            CLAIM_ORDER += 1
            b['claim'] = {
                'reviewer': 'pi-coding-agent（异上下文复核人）',
                'claimed_at': '2026-12-17',
                'purpose': '修法历史 3 块二读收口认领（item 176，条文分层抽样 44 行）',
                'order': CLAIM_ORDER,
            }

    # 待类型化批 认领销项（item 247 首登：B7-YDWC / B2-YDWC 两块按块序
    # 续登 FIFO，复核人≠起草者——起草为会话脚本+LLM 判读表）
    for b in registry:
        if b['block_id'] in BACKFILL_BLOCKS and b['second_read'].get('covered'):
            CLAIM_ORDER += 1
            b['claim'] = {
                'reviewer': ('opencode/Qwen4-35B-A3B（异上下文复核人；'
                             '8 行 空回 降级 opencode/deepseek-v4.1-flash-free）'),
                'claimed_at': '2026-12-24',
                'purpose': ('待类型化批认领销项（item 247，%s）' % (
                    'B7 分层抽样 120 行' if b['block_id'] == 'B7-YDWC'
                    else 'B2-YDWC 8 件 全量复核 8 行')),
                'order': CLAIM_ORDER,
            }

    # 恒等式自检（生成即验，不齐即拒）
    total = sum(b['rules'] for b in registry)
    assert total == len(rules), '块恒等式 %d != %d' % (total, len(rules))
    all_docs = sorted(d for b in registry for d in b['doc_ids'])
    assert all_docs == sorted(docs), 'doc 集合不重不漏校验失败'
    a_sum = sum(b['second_read']['sample_rows'] for b in registry if b['family'] == 'A')
    b_sum = sum(b['second_read']['sample_rows'] for b in registry
                if b['family'].startswith('B') and b['block_id'] not in BACKFILL_BLOCKS)
    bf_sum = sum(b['second_read']['sample_rows'] for b in registry
                 if b['block_id'] in BACKFILL_BLOCKS)
    h2_sum = sum(b['second_read']['sample_rows'] for b in registry if b['family'] == 'HIST2')
    hist_sum = sum(b['second_read']['sample_rows'] for b in registry if b['family'] == 'HIST')
    assert a_sum == res_a['sample_rows'] == len(sr_a), 'A 层二读行数不齐'
    assert b_sum == res_b['sample_rows'] == len(sr_b), 'B 层二读行数不齐'
    if sr_h2:
        assert h2_sum == res_h2['sample_rows'] == len(sr_h2), '修法史第二批二读行数不齐'
    if sr_hist:
        assert hist_sum == res_hist['sample_rows'] == len(sr_hist), '修法历史二读行数不齐'
    if sr_b7:
        assert bf_sum == res_b7['sample_rows'] == len(sr_b7), \
            '待类型化批二读行数不齐：块合计 %d / result %s / 文件 %d' \
            % (bf_sum, res_b7.get('sample_rows'), len(sr_b7))

    # 机读档
    reg_path = os.path.join(C, 'checks/rules-registry.jsonl')
    with open(reg_path, 'w', encoding='utf-8') as f:
        for b in registry:
            f.write(json.dumps(b, ensure_ascii=False, sort_keys=False) + '\n')

    # 人读档
    st = collections.Counter(b['status'] for b in registry)
    fam_rows = collections.OrderedDict()
    for b in registry:
        fam_rows.setdefault(b['family'], []).append(b)
    md = []
    md.append('# rules-registry — 规则块登记册（item 148，2026-12-15；'
              'item 155 收口修法史第二批 24 块；item 176 收口修法历史 3 块；'
              'item 186 归族建块 B7-YDWC / B2-YDWC 2 块；item 193 补采 随动'
              ' B7 药典 12 件 / B2-YDWC 公告 8 件；item 247 待类型化批 '
              '两块 认领销项 收口）\n')
    md.append('## 范围声明\n')
    md.append('把 rules.jsonl 全语料 **%d 条**（= 现行 19,527【A 层 6,540 + '
              'B 层 12,802 + 修法历史 185】+ 修法史第二批历史 1,204'
              '+ 待类型化批 17,573【B7 药典 17,566 + B2-YDWC 公告 7】）'
              % total)
    md.append('按 文体族 × 制度主题 分块立完成度台账；路线＝lean-canadian-law')
    md.append('规则块登记册模式适配我方。')
    md.append('分块以 doc_id 为界（doc_id 集合即块范围），块间不重不漏，')
    md.append('**块恒等式 = 38,304（分账 19,527 现行 + 1,204 修法史第二批 + '
              '17,573 待类型化批）**。'
              '本批续写 rules.jsonl（item 247 起草 17,573 条），'
              'documents/articles/xrefs/CORRECTIONS 四文件 零改动，')
    md.append('本登记册只新增 checks/rules-registry.* 与 manifest 挂段。\n')
    md.append('登记册 doc 覆盖 **%d 件**（含 item 178 新采 14 件随 item 186 '
              '归族建块入册 + item 193 补采 5 件随动：B7 药典 12 件 + '
              'B2-YDWC 药典委公告 8 件，块间仍不重不漏，恒等 %d 件）。\n'
              % (sum(b['docs'] for b in registry),
                 sum(b['docs'] for b in registry)))
    md.append('## 状态口径\n')
    md.append('- **done**＝块 1:1 起草收口，且所属文体族的独立抽样二读已闭卷')
    md.append('  （错率已实测、止损线未触发；类型分歧机器稿保留、复核并排在案）；')
    md.append('- **verified**＝全量复核或内核级验证完成，由认领人署名升格（当前 0 块，')
    md.append('  下一批全量复核的修正议题销项后即可升格）；')
    md.append('- **unclaimed**＝起草或二读未收口且无人认领（当前 %d 块。'
              '此前 2 块已沿 item 247 收口：B7-YDWC 药典 12 件 17,566 条 '
              '1:1 起草（含 item 193 补采 2015 年版 4 件 5,673 条）+ '
              'B2-YDWC 药典委公告 8 件 新采 7 条 1:1 起草（含 item 193 '
              '补采 32号 实施公告 1 件；tz-ydwc-01 已起草 在 B 层口径内）——'
              '异上下文二读 B7 分层 120 行 + B2-YDWC 全量 8 行 收口，'
              '错率 13.3%% / 0.0%% 均未触止损线。更早 0 块：修法历史 3 块已沿 '
              'item 176 收口为 done；修法史第二批 24 块已沿 item 155 收口为 '
              'done。）\n'
              % st.get('unclaimed', 0))
    md.append('## 认领纪律（照加拿大版 FIFO 记功）\n')
    md.append('1. 认领按**先后顺序**记功：认领人按块顺序登记（本 md 认领台账表），')
    md.append('   先登记者得该块 credit；后到者不得改写前序次序（FIFO）；')
    md.append('2. 认领写回 rules-registry.jsonl 的 `claim` 字段')
    md.append('   （reviewer / claimed_at / purpose / order），order 全库唯一递增；')
    md.append('3. 异家族复核优先（沿 report-09/11 复核人系谱：复核人≠起草者）；')
    md.append('4. 二读成本超过手标一半即停的止损线**按块设**（沿加拿大版）。\n')
    md.append('## 认领台账（FIFO）\n')
    md.append('| order | block_id | 复核人 | 认领时间 | 目的 |')
    md.append('|---|---|---|---|---|')
    claims = [(b['claim']['order'], b['block_id'], b['claim']['reviewer'],
               b['claim']['claimed_at'], b['claim']['purpose'])
              for b in registry if b.get('claim')]
    if claims:
        for order, block_id, reviewer, claimed_at, purpose in sorted(claims):
            md.append('| %d | %s | %s | %s | %s |' % (
                order, block_id, reviewer, claimed_at, purpose))
    else:
        md.append('| —（空台账，待认领） | | | | |')
    md.append('')
    md.append('## 分块总表\n')
    for fam, blist in fam_rows.items():
        md.append('### 文体族 %s\n' % fam)
        md.append('| block_id | 主题 | 件 | 条 | 义务 | 许可 | 定义 | 罚则 | 非规则 '
                  '| 二读落样 | 二读错行 | 状态 |')
        md.append('|---|---|---|---|---|---|---|---|---|---|---|---|')
        for b in blist:
            t = b['type_totals']
            md.append('| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %s |' % (
                b['block_id'], b['theme'], b['docs'], b['rules'],
                t['义务'], t['许可'], t['定义'], t['罚则'], t['非规则'],
                b['second_read']['sample_rows'], b['second_read']['bad_rows'],
                b['status']))
        sub = sum(b['rules'] for b in blist)
        md.append('| **小计** | | **%d** | **%d** | | | | | | | | |\n' % (
            sum(b['docs'] for b in blist), sub))
    md.append('## 恒等式\n')
    md.append('| 段 | 条数 | 二读行数 | 状态 |')
    md.append('|---|---|---|---|')
    for fam in ('A', 'B1', 'B2', 'B3', 'B4', 'B5', 'B6', 'B7', 'HIST', 'HIST2'):
        blist = fam_rows.get(fam, [])
        md.append('| %s | %d | %d | %s |' % (
            fam, sum(b['rules'] for b in blist),
            sum(b['second_read']['sample_rows'] for b in blist),
            ' / '.join(sorted(set(b['status'] for b in blist)))))
    md.append('| **合计** | **%d** | **%d** | done %d / verified %d / unclaimed %d |' % (
        total, a_sum + b_sum + h2_sum + hist_sum + bf_sum, st.get('done', 0),
        st.get('verified', 0), st.get('unclaimed', 0)))
    md.append('')
    md.append('A 层二读 %d 行（checks/typing-second-read-result.json），' % a_sum)
    md.append('B 层二读 %d 行（checks/typing-second-read-result-b.json），' % b_sum)
    md.append('修法史第二批二读 %d 行（checks/typing-second-read-result-h2.json）。' % h2_sum)
    md.append('修法历史二读 %d 行（checks/typing-second-read-result-hist.json，'
              'item 176）。' % hist_sum)
    md.append('待类型化批二读 %d 行（checks/typing-second-read-result-backfill.json，'
              'item 247：B7 分层 120 + B2-YDWC 全量 8）。' % bf_sum)
    md.append('二读覆盖为**文体族级分层抽样**：')
    md.append('块内落样行数 ≠ 0 非块完整性判据，族级抽样在位即覆盖成立；')
    md.append('B4 按省分块后部分省块落样 0 行属抽样随机性，如实登记。\n')
    md.append('## 复跑\n')
    md.append('```sh')
    md.append('python3 scripts/build_rules_registry.py   # 本档（幂等）')
    md.append('python3 scripts/check_rules_registry.py   # 独立门禁')
    if sr_hist:
        md.append('python3 scripts/make_typing_sample_hist.py   # 尾批抽样（幂等）')
        md.append('python3 scripts/make_hist_verdicts.py        # 尾批裁决（幂等）')
        md.append('python3 scripts/make_typing_report_hist.py   # 尾批报告（幂等）')
    if sr_b7:
        md.append('python3 scripts/typing_llm_decisions_b7.py       # 判读表 B7（item 247）')
        md.append('python3 scripts/typing_phase4_rules_backfill.py  # 起草+续写（item 247）')
        md.append('python3 scripts/make_typing_sample_backfill.py   # 待类型化批抽样（幂等）')
        md.append('python3 scripts/make_typing_report_backfill.py   # report-14（幂等）')
    md.append('```\n')
    md_path = os.path.join(C, 'checks/rules-registry.md')
    with open(md_path, 'w', encoding='utf-8') as f:
        f.write('\n'.join(md))

    # manifest 加法式挂段
    man_path = os.path.join(C, 'manifest.json')
    man = json.load(open(man_path, encoding='utf-8'))
    man['rules_registry'] = {
        'scope_statement': '规则块登记册：38,304 条（分账 19,527 现行 + 1,204 '
                           '修法史第二批历史，item 155 收口；修法历史 3 块沿 '
                           'item 176 二读收口；待类型化批 17,573 条 B7-YDWC / '
                           'B2-YDWC 两块 item 247 认领销项收口）按 文体族×制度主题 '
                           '分块立完成度台账（lean-canadian-law 登记册模式适配）；'
                           'item 247 续写 rules.jsonl 17,573 条（B7 药典 17,566 '
                           '+ B2-YDWC 公告 7），四文件零改动；doc 恒等 2,074 件'
                           '不重不漏',
        'blocks': len(registry),
        'status_totals': {k: st.get(k, 0) for k in ('done', 'verified', 'unclaimed')},
        'full_corpus_identity': {'registry_rules': total, 'rules': total,
                                 'current_rules': 19527, 'history2_rules': 1204,
                                 'backfill_rules': 17573,
                                 'statement': '块恒等式 38,304 = rules.jsonl 1:1'
                                               '（分账 19,527 现行 + 1,204 修法史'
                                               '第二批 + 17,573 待类型化批）'},
        'claim_discipline': 'FIFO 记功（照 lean-canadian-law 版），认领台账见 rules-registry.md',
        'files': {
            'checks/rules-registry.jsonl': {
                'sha256': sha256_file(reg_path), 'bytes': os.path.getsize(reg_path),
                'records': len(registry)},
            'checks/rules-registry.md': {
                'sha256': sha256_file(md_path), 'bytes': os.path.getsize(md_path)},
        },
    }
    # 修法历史（尾批）二读挂段（item 176）：产物恒等 + 错率续记台账指针；
    # 产物由 make_typing_sample_hist / make_hist_verdicts /
    # make_typing_report_hist 三脚本幂等产出，本段只钉 sha 不产内容。
    if sr_hist and res_hist:
        hr_files = {}
        for name in ('checks/typing-sample-hist.jsonl',
                     'checks/typing-sample-hist-meta.json',
                     'checks/typing-second-read-hist.jsonl',
                     'checks/typing-second-read-result-hist.json',
                     'checks/report-13.md'):
            p = os.path.join(C, name)
            hr_files[name] = {'sha256': sha256_file(p),
                              'bytes': os.path.getsize(p)}
        man['phase_hist_second_read'] = {
            'scope_statement': '修法历史（尾批，item 116）3 件 185 条的独立二读'
                               '收口（item 176）：异上下文复核人·件×类型条文'
                               '分层抽样 44 行，登记册 3 块 append-only 认领销为 '
                               'done，零语料扰动（rules.jsonl 与四文件只读）',
            'sample_rows': res_hist['sample_rows'],
            'bad_rows': res_hist['bad_rows'],
            'field_error_rate': res_hist['field_error_rate'],
            'ledger': ['32.9%（27/82，logic 首跑波）',
                       '50.0%（2/4，logic 收尾批）',
                       '70.6%（12/17，logic 新出发现波）',
                       '5.8%（7/120，修法史第二批波）',
                       '%s（%d/%d，修法历史尾批波，本批）'
                       % (res_hist['field_error_rate'], res_hist['bad_rows'],
                          res_hist['sample_rows'])],
            'ledger_note': '五波分母不同，并排续记不合并（沿 report-10/12 纪律）',
            'files': hr_files,
        }
    # 待类型化批二读挂段（item 247）：产物恒等 + 错率续记台账；产物由
    # typing_llm_decisions_b7 / typing_phase4_rules_backfill /
    # make_typing_sample_backfill / make_typing_report_backfill 产出。
    if sr_b7 and res_b7:
        bf_files = {}
        for name in ('checks/typing-sample-backfill.jsonl',
                     'checks/typing-sample-backfill-meta.json',
                     'checks/typing-second-read-backfill.jsonl',
                     'checks/typing-second-read-result-backfill.json',
                     'checks/report-14.md',
                     'checks/typing-coverage-b7.json',
                     'checks/typing-llm-drafts-b7.jsonl'):
            p = os.path.join(C, name)
            bf_files[name] = {'sha256': sha256_file(p),
                              'bytes': os.path.getsize(p)}
        man['phase_backfill_second_read'] = {
            'scope_statement': '待类型化批（item 247）：B7-YDWC 药典 12 件 17,566 条'
                               ' + B2-YDWC 药典委公告 7 条 独立二读收口：异上下文'
                               '复核人 opencode/Qwen4-35B-A3B（8 行 空回 降级 '
                               'deepseek-v4.1-flash-free 如实记录），B7 分层抽样 120 行'
                               ' + B2-YDWC 8 件 全量 8 行（10b 全量先例），登记册 2 块'
                               ' append-only 认领销为 done；修一轮（许可 模式 移出 '
                               'B7 族）后 重抽样 全量复跑 收口',
            'sample_rows': res_b7['sample_rows'],
            'bad_rows': res_b7['bad_rows'],
            'field_error_rate': res_b7['overall_field_error_rate'],
            'ledger': ['32.9%（27/82，logic 首跑波）',
                       '50.0%（2/4，logic 收尾批）',
                       '70.6%（12/17，logic 新出发现波）',
                       '5.8%（7/120，修法史第二批波）',
                       '%s（%d/%d，修法历史尾批波）' % (
                           res_hist['field_error_rate'], res_hist['bad_rows'],
                           res_hist['sample_rows']) if res_hist else None,
                       '%s（%d/%d，待类型化批波，本批）' % (
                           res_b7['overall_field_error_rate'], res_b7['bad_rows'],
                           res_b7['sample_rows'])],
            'ledger_note': '六波分母不同，并排续记不合并（沿 report-10/12 纪律）',
            'files': bf_files,
        }
    with open(man_path, 'w', encoding='utf-8') as f:
        json.dump(man, f, ensure_ascii=False, indent=1)
        f.write('\n')

    print('blocks=%d rules=%d done=%d verified=%d unclaimed=%d '
          'second_read A=%d B=%d H2=%d HIST=%d BF=%d' % (
              len(registry), total, st.get('done', 0), st.get('verified', 0),
              st.get('unclaimed', 0), a_sum, b_sum, h2_sum, hist_sum, bf_sum))


if __name__ == '__main__':
    main()