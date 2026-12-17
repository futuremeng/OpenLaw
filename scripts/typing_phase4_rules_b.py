#!/usr/bin/env python3
"""阶段四·规则类型化推向 B 层（item 116）：B 层 1,939 件 / 12,802 条
（指导原则 690 / 直属单位 627 / 省级 552 / 办事流程 70）逐条 1:1 类型化。

路线（沿 item 95/101 的机器起草 + 独立二读，纪律见 AGENTS.md 与 report-09）：
- **按文体分族**（3-3 教训：单一模式在杂文体上精度崩）：B 层按 level×文体
  定六族，每族配引用/条文模式：
    B1 指导原则·技术指导（指导原则 690 件：CDE 专栏 + 分中心附件全文）
    B2 直属单位·通告公示（直属单位文件 627 件）
    B3 省级·条例（省级文件 3 件：山东药品使用 / 山西水资源 / 山西测绘）
    B4 省级·办法裁量程序（省级文件 277 件：裁量基准 / 实施细则 / 印发通知）
    B5 省级·炮制规范品种（浙江炮制规范 272 件：来源/炮制/性味条目）
    B6 办事流程·指南公示（办事指南/流程文件 70 件）
  条文文体族（B3/B4）沿 A 层款级信号模式；技术指导与条目文体族另配族模式；
  通告公示族配公示/执行模式。
- 1:1 全覆盖：机器起草（族模式优先）+ LLM 判读补（模式无信号条文逐条判读，
  四类或非规则+理由，判读表 checks/typing-llm-drafts-b.jsonl）；
- rules.jsonl **续写不重写**：A 层 6,540 条原样在位，B 层规则按批续写，
  rule_id 码系延续（R-<art_id>）；
- 既有四文件语义不动；manifest 新增 phase4_typing_b 段并回同步
  phase4_typing.files 的 rules.jsonl 恒等式（续写必然改变其 sha/字节/行数）。

用法：
  python3 scripts/typing_phase4_rules_b.py --measure        # 只测信号覆盖
  python3 scripts/typing_phase4_rules_b.py --dump-untyped   # 导出族内无信号条文
  python3 scripts/typing_phase4_rules_b.py --families B6,B3 # 起草指定族并续写
"""
import json, os, re, sys, hashlib, argparse, collections, importlib.util

HERE = os.path.dirname(os.path.abspath(__file__))
TYPES = ['义务', '许可', '定义', '罚则']
NONRULE = '非规则'
A_LEVELS = ('法律', '行政法规', '部门规章')

# —— A 层模式模块复用（B3/B4 条文文体族基座）——
_spec = importlib.util.spec_from_file_location(
    'typing_phase4_rules', os.path.join(HERE, 'typing_phase4_rules.py'))
_tp = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(_tp)
PEN, DEF, OBL, GRANT = _tp.PEN, _tp.DEF, _tp.OBL, _tp.GRANT
HEADING = _tp.HEADING
BASE_PATTERNS = [('罚则', PEN), ('定义', DEF), ('义务', OBL), ('许可', GRANT)]

# —— 族模式增补（全部锚定原文子串以取证）——
# B1 技术指导：应符合/需符合（技术符合性课予）、宜（推荐性规范）、
#   建议（方法学建议；防「意见和建议」名词用法）、
#   称为/定义为/名词解释（术语界定）、适用范围（目的范围，非规则信号）；
#   罚则模式不入族（指导原则文体无罚则章节，A 基座 处…警告 在说明书
#   撰写 prose 上误中 3 处）
B1_ADD = [
    ('义务', re.compile(r'(应符合|需符合|(?<![适均权])宜|(?<!值)(?<!和)建议)')),
    ('定义', re.compile(r'(统称为|定义为|称为|名词解释)')),
]
# B1 族模式表：基座去罚则段
B1_BASE = [p for p in BASE_PATTERNS if p[0] != '罚则']

# 许可窄化模式（prose 密集族 B1/B2/B4 用）：基座 可以…使用/申请/委托/自行
# 在叙述性行文中名词边界噪声大（B4 抽样 4/10 误中：调配检查员、拆分
# 计算、细化制定、可以公开；B1 首版 申请…注册 在「申请注册申报资料」
# 名词短语上误中 310 处），窄化为证据锚定的授予形态：经批准可…、准予…、
# 方可…上岗/配制、发/换/核/注销…证、免予…、可以不凭/配备、
# 申请…证/批件（窗口收紧到证号形态，防名词短语）。
# 条文文体族（B3 条例 / B6 办事指南）保留基座宽模式（申请许可语境密集）。
GRANT_NARROW = re.compile(
    r'(经[^。；\n]{0,40}(?:批准|同意|核准|准予)[^。；\n]{0,25}(?:可以|方可|发给|核发|予以|免予)'
    r'|准予[^。；\n]{0,25}(?:注册|许可|批准|生产|经营|配制)'
    r'|(?:方可|才可)[^。；\n]{0,20}(?:上岗|配制|生产|经营|销售|使用|进口|调剂|执业)'
    r'|(颁发|发给|核发|换发|补发|注销|撤销|收回)[^。；\n]{0,15}(?:许可证|批准文号|证书|资格|批件|凭证)(?!公告)'
    r'|免予[^。；\n]{0,12}(?:批签发|审批|备案)'
    r'|可以不[^。；\n]{0,20}(?:凭|配备|拆零|销售|召回)'
    r'|(申请|申领)[^。；\n]{0,12}(?:许可证|批件|凭证)'
    r'|有权[^。；\n]{0,20}(?:申请|要求))')

# B4 定义替换模式：基座 是指 防「是指导…」假命中（二读：政策解读「是指导
# 使用人员」被拆为 是+指 误记定义），并入 本…所指…是 扩项。
DEF_B4 = re.compile(
    r'(所称[^，。；\n]{1,40}[，]?\s*(?:是指|系指|指)|下列用语的含义|用语的含义|'
    r'用语的含义|下列术语的含义|术语的含义|是指(?!导)|系指|'
    r'所指[^。；\n]{1,40}(?:是|是指|系指))')
# B2 通告公示：无类型增补模式——通告体正文的印发执行/名单公示走
# LLM 判读（非规则·GS 公示/SX 印发施行，与 A 层 SX 先例一致），
# 义务课予由基座 应当/不得 捕获。
B2_ADD = []
# B4 省级办法/裁量：本…所指…是（术语界定，首段主导下的定义信号；
# 印发执行与裁量施行废止走 LLM 判读 非规则·SX）
B4_ADD = [
    ('定义', re.compile(r'所指[^。；\n]{1,40}(?:是|是指|系指)')),
    # 应…课予 补强（二读：「应…在规定时限内开展首次监督检查」有时限 duty
    # 被 判读 默认键 低估；单字 应 防 相应/适应/对应 等）
    ('义务', re.compile(
        r'应(?!该|当|急|变|对|适|相|用|届|聘|试|付|答|效|援|征|标)'
        r'[^。；\n]{0,12}(?:开展|采取|制定|建立|履行|组织|实施|报送|上报|'
        r'收回|召回|责令|核发|受理|审查|注销|收回)')),
]
# B3 省级条例：所称…包括（外延界定并入定义信号）
B3_ADD = [
    ('定义', re.compile(r'所称[^，。；\n]{1,40}[，]?\s*(?:是指|系指|指|包括)')),
]
# B5 炮制品种：本品为…植物（品种来源定义）；【炮制】工艺记载不立义务
# 模式——二读 4/4 一致：炮制条目系工艺描述无应/应当课予，归 非规则·PZ
# 工艺记载键（见判读表）；性味/归经/功能主治/规格（品种属性记载，
# 非规则信号但不裁决类型）
B5_ADD = [
    ('定义', re.compile(r'本品为')),
]
# B7 药典·法定标准（item 178 归族建块，item 247 类型化）：品种正文系
#   【来源】「本品为…」定义段主导、【性状】「本品为白色…」同系定义
#   信号；通则/凡例以 应当/不得 课予，应符合/需符合 技术符合性与
#   宜/建议 推荐性技术课予沿 B1 先例；药典无罚则章——罚则模式不入
#   族（沿 B1，防 处…依法处理 在方法 prose 误中）；许可 不入族——
#   二读 5 行 4 误中 1 改判义务（方可使用 系试剂/仪器 保存老化时限
#   操作时序、可用于 系方法适用性描述，非发证/经批准 授予形态；
#   药典 文体无 授予 语境，item 247 修一轮 如实销项）。
B7_DEF_ADD = re.compile(r'(本品为|本品系|统称为|定义为|称为)')
B7_OBL_ADD = re.compile(
    r'(应符合|需符合|(?<![适均权])宜|(?<!值)(?<!和)建议)')
# 应…课予 补强（沿 B4 先例口径：单字 应 防 相应/适应/对应 等名词用法；
# 药典 方法学 文体 应+课予动词 系 技术课予：应滤过/应临用新制/应为标示量…）
B7_OBL_YING = re.compile(
    r'应(?!该|当|急|变|对|适|相|用|届|聘|试|付|答|效|援|征|标)'
    r'[^。；\n]{0,12}(?:为|滤|保|标|涵|临|平|新|含|遵|大|小|多|少|无|'
    r'生成|滴|终|得|一致)')
# B6 办事流程：应当提交/须提交（材料课予已由 OBL 覆盖）之外，
#   申请条件/办理流程等程序技术由 LLM 判读；无增补模式，沿基座。

FAMILY_PATTERNS = {
    'B1': B1_BASE[:-1] + [('许可', GRANT_NARROW)] + B1_ADD,
    'B2': [p if p[0] != '许可' else ('许可', GRANT_NARROW) for p in BASE_PATTERNS] + B2_ADD,
    'B3': BASE_PATTERNS + B3_ADD,
    'B4': [('罚则', PEN), ('定义', DEF_B4), ('义务', OBL),
           ('许可', GRANT_NARROW)] + B4_ADD,
    'B5': BASE_PATTERNS + B5_ADD,
    'B6': [p if p[0] != '许可' else ('许可', GRANT_NARROW) for p in BASE_PATTERNS],
    # B7 基座去罚则（药典无罚则章），定义/义务 增补见上
    'B7': [p for p in BASE_PATTERNS if p[0] not in ('罚则', '许可')]
          + [('定义', B7_DEF_ADD), ('义务', B7_OBL_ADD),
             ('义务', B7_OBL_YING)],
}
# 段内同现主导裁决序：条文文体族沿 A（罚则>定义>义务>许可）；
# B5 品种条目【炮制】操作课予优先于来源定义；B1 技术指导定义先行。
FAMILY_PRIORITY = {
    'B1': ['罚则', '定义', '义务', '许可'],
    'B2': ['罚则', '定义', '义务', '许可'],
    'B3': ['罚则', '定义', '义务', '许可'],
    'B4': ['罚则', '定义', '义务', '许可'],
    'B5': ['罚则', '义务', '定义', '许可'],
    'B6': ['罚则', '定义', '义务', '许可'],
    # B7 法定标准 定义先行（沿 B1 技术指导口径：品种正文 本品为 首段
    # 定义主导；全文主导校正在场——通则 义务信号段数压过 定义信号段数
    # 时翻判义务，见 adjudicate 校正分支）；药典无罚则，序内不立
    'B7': ['定义', '义务', '许可'],
}

FAMILIES = [
    ('B1', '指导原则·技术指导', lambda lv, pfx: lv == '指导原则'),
    ('B2', '直属单位·通告公示', lambda lv, pfx: lv == '直属单位文件'),
    ('B3', '省级·条例', lambda lv, pfx: lv == '省级文件' and pfx == 'bcfl'),
    ('B4', '省级·办法裁量程序', lambda lv, pfx: lv == '省级文件' and pfx == 'sj'),
    ('B5', '省级·炮制规范品种', lambda lv, pfx: lv == '省级文件' and pfx == 'pzhz'),
    ('B6', '办事流程·指南公示', lambda lv, pfx: lv == '办事指南/流程文件'),
    # 药典三缺口取源批（item 178）：法定标准 药典 独立成族——
    # 不入 families_completed，11,899 条 待类型化 另册登记
    # （typing-untyped-dump-ydwc.jsonl），rules.jsonl 零扰动。
    ('B7', '药典·法定标准', lambda lv, pfx: lv == '药典'),
]


def family_of(doc):
    lv, pfx = doc['level'], doc['doc_id'].split('-')[0]
    for code, name, pred in FAMILIES:
        if pred(lv, pfx):
            return code
    raise AssertionError('未知文体族：%s / %s' % (doc['doc_id'], lv))


def b_docs(docs):
    return {k: family_of(d) for k, d in docs.items() if d['level'] not in A_LEVELS}


def paragraphs_of(art):
    ps = [p['text'].strip() for p in art.get('paragraphs', []) if p.get('text', '').strip()]
    return [p for p in ps if not HEADING.match(p)]


def para_signals(p, fam):
    sig = {}
    for name, pat in FAMILY_PATTERNS[fam]:
        m = pat.search(p)
        if m:
            sig.setdefault(name, m.group(0))
    return sig


# 页脚版权套语过滤：义务信号仅 禁止/不得 且后随 转载/镜像/复制/翻印 时
# 不取信号（二读：tz-cfdi/cdr 四行页脚套语误记义务）
BOILERPLATE = re.compile(r'(转载|镜像|复制|翻印)')
# 原则宣示过滤（沿 A 层 二读 先例 R-bcfl-07#A018：「应当遵循…原则」无
# 课予义务主体，属原则宣示）：义务 唯一 信号 且 应当/必须+原则 时不取
PRINCIPLE_DECL = re.compile(r'(应当|必须)[^。；\n]{0,15}原则')
# 统计/减分 字段 过滤（二读：统计表字段 吊销/罚款 与 减分情形 给予警告
# 被 基座 罚则 模式 误中）：罚则 唯一 信号 且 段含 减分/统计 标记 时不取
STATMARK = re.compile(r'(每次减|减\d+\s*分|扣\d+\s*分|加\d+\s*分|'
                      r'总额度|批次数|机构数|人次数|案件数量|罚款.{0,6}机构数)')
# 列表页残片（二读：政策文件/公告通告 标题列表页 的 题录 命中 授予形态
# 被误记 许可）：短题录行密度 ≥60% 的 全文 不取 信号
LISTLINE = re.compile(
    r'(公告|通告|通知|公示|批复|意见|办法|规定|指引|指南|方案|清单|目录)\s*$')


def is_listing_page(text):
    lines = [l.strip() for l in text.split('\n') if l.strip()]
    if len(lines) < 5:
        return False
    hits = sum(1 for l in lines
               if len(l) < 50 and LISTLINE.search(l))
    return hits >= max(3, int(len(lines) * 0.6))


def adjudicate(art, fam):
    """族内裁决：首段主导；首段无信号则顺延到有信号的段；
    段内多类型按族裁决序；段唯一信号系 禁止/不得+转载套语 时不取。
    返回 (type, signals)。"""
    paras = paragraphs_of(art)
    priority = FAMILY_PRIORITY[fam]
    if is_listing_page(art['text']):
        return NONRULE, {}
    sigs = []
    for p in paras:
        sig = para_signals(p, fam)
        if sig and set(sig) == {'义务'} and sig['义务'] in ('禁止', '不得'):
            if BOILERPLATE.search(p[p.find(sig['义务']):][:30]):
                sig = {}
        if (sig and set(sig) == {'义务'}
                and sig['义务'] in ('应当', '必须')
                and PRINCIPLE_DECL.search(p)):
            sig = {}
        if sig and set(sig) == {'罚则'} and STATMARK.search(p):
            sig = {}
        sigs.append(sig)
    # 首段主导；首段无信号则顺延到有信号的段
    for p, sig in zip(paras, sigs):
        if not sig:
            continue
        top = next(t for t in priority if t in sig)
        # 全文主导校正（沿 B 层二读口径：定义/义务并存看全文主导功能，
        # 指导原则/办法 节块文体下 从属术语解释句 不应压过 全文技术课予）：
        # 首段裁决 定义 且 全文义务信号段数 > 定义信号段数 → 改判义务，
        # 证据取全文最早义务信号段（纯定义文档无义务段，不翻）
        if top == '定义':
            n_def = sum(1 for s in sigs if '定义' in s)
            n_obl = sum(1 for s in sigs if '义务' in s)
            if n_obl > n_def:
                for s2 in sigs:
                    if '义务' in s2:
                        return '义务', {'义务': s2['义务']}
            elif '定义' in sig and '义务' in sig:
                # 同一 段 两信号（节块文体）：段内义务标记次数 > 定义标记
                # 次数 → 义务主导（沿复判口径：从属术语解释句不压过全文
                # 技术课予；纯定义段无义务标记，不翻）
                n_obl_m = n_def_m = 0
                for name, pat in FAMILY_PATTERNS[fam]:
                    c = len(pat.findall(p))
                    if name == '义务':
                        n_obl_m += c
                    elif name == '定义':
                        n_def_m += c
                if n_obl_m > n_def_m and '义务' in sig:
                    return '义务', {'义务': sig['义务']}
        return top, sig
    return NONRULE, {}


def make_excerpt(art, typ, sig):
    """沿 A 层机制：原文全文定位主导信号，行首起截 160 字（逐字子串）。"""
    text = art['text']
    ev = sig.get(typ) or next(iter(sig.values()), '')
    if ev and ev in text:
        i = text.find(ev)
        start = text.rfind('\n', 0, i) + 1
        seg = text[start:start + 160]
        if len(text) > start + 160:
            seg = seg.rstrip()
        return seg
    return text[:160]


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def load(corpus):
    docs = {d['doc_id']: d for d in map(json.loads,
            open(os.path.join(corpus, 'documents.jsonl'), encoding='utf-8'))}
    arts = {}
    for l in open(os.path.join(corpus, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a
    return docs, arts


def draft_rule(a, fam, llm):
    """单条起草：族模式优先，无信号走 LLM 判读表。返回规则行。"""
    typ, sig = adjudicate(a, fam)
    if typ != NONRULE:
        ev = sig.get(typ, '')
        if typ != '义务' or set(sig) <= {'义务'}:
            basis = '规则模式·B族%s·%s（原文标记「%s」）' % (fam, typ, ev)
        else:
            others = sorted(k for k in sig if k != typ)
            basis = '规则模式·B族%s·%s（首段义务标记「%s」%s）' % (
                fam, typ, ev, ('，另见 %s 信号' % '、'.join(others)) if others else '')
        return {
            'rule_id': 'R-' + a['art_id'],
            'art_id': a['art_id'],
            'doc_id': a['doc_id'],
            'article_no': a['article_no'],
            'type': typ,
            'excerpt': make_excerpt(a, typ, sig),
            'signals': sorted(sig),
            'draft_source': 'rule-pattern',
            'draft_basis': basis,
        }
    # 无信号：LLM 判读
    row = llm.get(a['art_id'])
    if row is None:
        return None
    typ2 = row['decision']
    assert typ2 in TYPES + [NONRULE], '%s 判读类型非法：%s' % (a['art_id'], typ2)
    return {
        'rule_id': 'R-' + a['art_id'],
        'art_id': a['art_id'],
        'doc_id': a['doc_id'],
        'article_no': a['article_no'],
        'type': typ2,
        'excerpt': row.get('excerpt') or a['text'][:160],
        'signals': [],
        'draft_source': 'llm-draft',
        'draft_basis': 'LLM 起草（%s）' % (row.get('reason') or '见判读表'),
        'nonrule_reason': row.get('reason') if typ2 == NONRULE else None,
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--measure', action='store_true', help='只测族模式信号覆盖')
    ap.add_argument('--dump-untyped', action='store_true')
    ap.add_argument('--families', default=None, help='起草并续写的族（逗号分隔）')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    docs, arts = load(C)
    fam_of_doc = b_docs(docs)
    b_arts = {k: a for k, a in arts.items() if a['doc_id'] in fam_of_doc}

    if args.measure:
        stat = collections.defaultdict(collections.Counter)
        for k, a in b_arts.items():
            fam = fam_of_doc[a['doc_id']]
            typ, sig = adjudicate(a, fam)
            stat[fam]['总'] += 1
            stat[fam][typ] += 1
        for fam in sorted(stat):
            s = stat[fam]
            print('%s 总 %5d | 义务 %5d 许可 %4d 定义 %5d 罚则 %4d 无信号 %5d' % (
                fam, s['总'], s['义务'], s['许可'], s['定义'], s['罚则'], s['非规则']))
        print('无信号合计 %d / %d' % (
            sum(s['非规则'] for s in stat.values()), len(b_arts)))
        return

    # LLM 判读表 B
    llm = {}
    llm_path = os.path.join(C, 'checks', 'typing-llm-drafts-b.jsonl')
    if os.path.exists(llm_path):
        for l in open(llm_path, encoding='utf-8'):
            r = json.loads(l)
            if r['art_id'] in llm:
                print('FAIL：判读表 B 重复：%s' % r['art_id']); sys.exit(1)
            llm[r['art_id']] = r

    if args.dump_untyped:
        out = os.path.join(C, 'checks', 'typing-untyped-dump-b.jsonl')
        n = 0
        with open(out, 'w', encoding='utf-8') as f:
            for k in sorted(b_arts):
                a = b_arts[k]
                fam = fam_of_doc[a['doc_id']]
                if adjudicate(a, fam)[0] == NONRULE:
                    f.write(json.dumps({
                        'art_id': a['art_id'], 'family': fam,
                        'article_no': a['article_no'], 'text': a['text'],
                        'llm_decision': llm.get(a['art_id'], {}).get('decision'),
                    }, ensure_ascii=False) + '\n')
                    n += 1
        print('导出 B 层无信号条文 %d 条 → %s' % (n, out))
        return

    if not args.families:
        print('FAIL：指定 --families B1,B2,… 或 --measure / --dump-untyped')
        sys.exit(1)
    want = set(args.families.split(','))
    known = {c for c, _, _ in FAMILIES}
    if not want <= known:
        print('FAIL：未知族 %s' % (want - known)); sys.exit(1)

    # 续写：读现有 rules.jsonl，保留非本批行（A 层 + 已完成族），剔旧批行
    rules_path = os.path.join(C, 'rules.jsonl')
    existing = [json.loads(l) for l in open(rules_path, encoding='utf-8')] \
        if os.path.exists(rules_path) else []
    batch_dids = {k for k, f in fam_of_doc.items() if f in want}
    keep = [r for r in existing if r['doc_id'] not in batch_dids]
    dropped = len(existing) - len(keep)

    # 起草本批
    new_rules, missing = [], []
    for k in sorted(b_arts):
        a = b_arts[k]
        if a['doc_id'] not in batch_dids:
            continue
        r = draft_rule(a, fam_of_doc[a['doc_id']], llm)
        if r is None:
            missing.append(a['art_id'])
        else:
            new_rules.append(r)
    if missing:
        print('FAIL：%d 条无信号条文缺 LLM 判读（先 --dump-untyped 再补 '
              'checks/typing-llm-drafts-b.jsonl）：%s%s' % (
                  len(missing), missing[:5], ' …' if len(missing) > 5 else ''))
        sys.exit(1)
    new_rules.sort(key=lambda r: r['rule_id'])
    all_rules = keep + new_rules
    raw = '\n'.join(json.dumps(r, ensure_ascii=False) for r in all_rules) + '\n'
    assert b'\r' not in raw.encode()
    open(rules_path, 'w', encoding='utf-8').write(raw)
    print('rules.jsonl 续写：保留 %d 条（剔旧 %d）+ 新起草 %d 条 = %d 条' % (
        len(keep), dropped, len(new_rules), len(all_rules)))

    # 覆盖度 B（全 B 层口径，含已完成族）→ checks/typing-coverage-b.json。
    # B7 药典·法定标准 另册 typing-coverage-b7.json（item 247），不入本表。
    b_rules = [r for r in all_rules if r['doc_id'] in fam_of_doc
               and fam_of_doc[r['doc_id']] != 'B7']
    cover = collections.defaultdict(collections.Counter)
    for r in b_rules:
        cover[r['doc_id']][r['type']] += 1
    done_fams = sorted({fam_of_doc[d] for d in fam_of_doc
                        if fam_of_doc[d] != 'B7' and
                        sum(1 for r in all_rules if r['doc_id'] == d) ==
                        sum(1 for k, a in b_arts.items() if a['doc_id'] == d)})
    coverage = {
        'scope': 'B 层 %d 件 / %d 条（指导原则 690 + 直属单位 627 + 省级 552 + '
                 '办事流程 70），1:1 类型化' % (len(fam_of_doc), len(b_arts)),
        'families': {c: {'name': n} for c, n, _ in FAMILIES},
        'per_doc': {d: dict(cover[d]) for d in sorted(cover)},
        'totals_typed': dict(collections.Counter(r['type'] for r in b_rules)),
        'draft_source': dict(collections.Counter(r['draft_source'] for r in b_rules)),
        'articles_typed': len(b_rules),
    }
    json.dump(coverage, open(os.path.join(C, 'checks', 'typing-coverage-b.json'),
              'w', encoding='utf-8'), ensure_ascii=False, indent=1)

    # manifest：phase4_typing_b 段 + 回同步 phase4_typing.files 的 rules.jsonl 恒等式
    mf_path = os.path.join(C, 'manifest.json')
    mf = json.load(open(mf_path, encoding='utf-8'))
    def ident(name):
        b = open(os.path.join(C, name), 'rb').read()
        return {'sha256': sha256_bytes(b), 'bytes': len(b),
                'records': sum(1 for _ in open(os.path.join(C, name), encoding='utf-8'))}
    p4b = mf.setdefault('phase4_typing_b', {})
    p4b['scope_statement'] = 'B 层类型化沿 A 层「起草+二读」判断层口径；' \
                             '证明只覆盖 art_id 实在与恒等式'
    p4b['articles_typed'] = len(b_rules)
    p4b['articles_total'] = len(b_arts)
    p4b['families_completed'] = done_fams
    p4b['type_totals'] = coverage['totals_typed']
    for n in ('checks/typing-coverage-b.json', 'checks/typing-llm-drafts-b.jsonl'):
        if os.path.exists(os.path.join(C, n)):
            p4b.setdefault('files', {})[n] = ident(n)
    p4b['files']['rules.jsonl'] = ident('rules.jsonl')
    if 'files' in mf.get('phase4_typing', {}):
        mf['phase4_typing']['files']['rules.jsonl'] = ident('rules.jsonl')
    json.dump(mf, open(mf_path, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('已完成族：%s；manifest.phase4_typing_b 已更新' % done_fams)


if __name__ == '__main__':
    main()