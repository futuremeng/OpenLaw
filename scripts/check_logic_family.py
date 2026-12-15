#!/usr/bin/env python3
"""check_logic_family.py — 阶段五（item 111）：STANDARDS logic 族六 kind 机检器。

在阶段三参照图检查（gen_lean_corpus 悬空/编号定理）之上补 logic 族：
  circular          条文级引用环——把 xrefs 逐条当有向边 A→B（节点=条文/文档），
                    找 2-环（A 引 B 且 B 引 A）与 3+ 环；自环剔除登记（自引观察）。
  contradiction     同一条文内可解析的数值/期限/门槛直接冲突：强期限限定符并列
                    不同数值（强错误）与阈值型期限并列多值（slip）两条闭规则。
                    区间、裁量阶梯、倍数不判。
  conflictingDefinition 同一定语在语料内两处「X，是指Y」定义，Y 字面不一致。
  gap               条文「制定……实施办法/目录/标准」在语料与取源面（documents
                    标题索引）内不存在。
  impossibleRule    机检子集＝罚则幅度下限>上限（同 clause 闭规则）；完整判据
                    见 checks/logic-kinds-criteria.md（不可机检部分入档）。
  invertedRule      唯一不可机检 kind：判据入档不检（见 criteria 档）。

正则纪律（防灾难性回溯）：一切数值/期限匹配先按句读切 clause 再匹配，
clause 上限 400 字（超长再按逗号切）；不做跨 40+ 字的松散量词扫描。

增量落盘：按 articles.jsonl 顺序逐件检查，每件发现即写 logic-findings-01.jsonl
并更新检查点 logic-check-checkpoint.json；中断后重跑自动从断点续
（环检查先算先写，属 phase=cycles；条文路 phase=articles）。

basis 一律 mechanical（脚本闭规则发现，未经内核证明——levels 只到
structure+references，如实不虚报 proved）。

用法：python3 scripts/check_logic_family.py [--corpus corpus/drug-reg-lean]
      [--out PATH] [--quiet] [--fresh]（--fresh 忽略断点重跑）
退出码 0 = 跑完；发现多少不决定退出码（门禁合法性在 check_drug_corpus 第十段）。
"""
import json
import os
import re
import sys
import argparse
import collections

AS_OF = "2026-12-16"
CLAUSE_MAX = 400          # clause 长度护栏：超长按逗号再切
NUM_PRE_CTX = 12          # 限定符前最多回看 12 字符找数值

# ---------------------------------------------------------------- 中文数字

CN_DIGITS = {'零': 0, '一': 1, '二': 2, '三': 3, '四': 4, '五': 5,
             '六': 6, '七': 7, '八': 8, '九': 9}
CN_NUM = r'[一二三四五六七八九十百零]+'
ARAB_NUM = r'\d+(?:\.\d+)?'
NUM = '(?:%s|%s)' % (CN_NUM, ARAB_NUM)


def cn_to_int(s):
    """「五」→5，「二十五」→25，「一百零三」→103；失败返回 None。"""
    if s in CN_DIGITS:
        return CN_DIGITS[s]
    if any(ch not in CN_DIGITS and ch not in '十百零' for ch in s):
        return None
    section, total = 0, 0
    for ch in s:
        if ch in CN_DIGITS:
            section = section * 10 + CN_DIGITS[ch]
        elif ch == '十':
            section = (section or 1) * 10
        elif ch == '百':
            section = (section or 1) * 100
    return total + section


def parse_num(s):
    if re.fullmatch(ARAB_NUM, s):
        return float(s) if '.' in s else int(s)
    return cn_to_int(s)


# ---------------------------------------------------------------- 正则（clause 内）

# 强期限限定符（后接数值语境 → 硬期限）：数值紧贴其前
STRONG_QUAL_RE = re.compile(
    r'(三十|十五|七|十|二十|三|六十|九十|一|两|二)(个)?(?:工作日|日|月|年)内')
NUM_TAIL_RE = re.compile(r'(%s)$' % NUM)

# 阈值型期限（满/超过/不足/不满 + 数值 + 期限）
THRESH_RE = re.compile(
    r'(满|超过|不足|不满)(%s)(?:个)?(工作日|日|月|年)' % NUM)

# 罚则幅度（同 clause 内一个以上值 + 一个以下值才判；量纲归一到元）
MONEY_BOUND_RE = re.compile(r'(%s)(元|万元|万)(以上|以下)' % NUM)
UNIT_SCALE = {'元': 1, '万元': 10000, '万': 10000}


def money_yuan(num_str, unit):
    v = parse_num(num_str)
    return v * UNIT_SCALE[unit] if v is not None and unit in UNIT_SCALE else None

# 定义子（X，是指Y）
# 定义正文取至 clause 尾：长定义内含逗号，止于首逗号会把同一完整定义
# 截断成伪差异（首跑 6 例截断型误报根因）。clause 已按句读切分，正文域安全。
DEF_SPLIT_RE = re.compile(r'([\u4e00-\u9fffA-Za-z0-9·]{2,20})[，,]\s*(?:是指|系指)\s*([^\x07]{4,300})')

# gap：制定 + 实施办法/目录/标准/名录/规范/办法（前置宾语与后置制定两型）
GAP_OBJ = r'((?:具体|配套|分类|相关)?(?:实施办法|实施细则|目录|标准|名录|规范|办法))'
GAP_RE = re.compile(
    r'(?:制定(?:并(?:公布|施行)|公布|施行)?(?:的)?%s'
    r'|%s(?:[，、;；]?(?:由[^，。；]{2,40})?(?:制定|另行规定|作出规定|规定)))' % (GAP_OBJ, GAP_OBJ))


def split_clauses(text):
    """按句读切 clause；超 CLAUSE_MAX 的再按逗号切（长度护栏）。"""
    out = []
    # \x07 为语料表格单元格分隔符（裁量表），必须参与切分——否则
    # 跨档/跨格数值被拼进同一 clause 造成伪倒置（首跑 6 例 impossibleRule 误报根因）
    for seg in re.split(r'[。；;！？\n\x07\x0c\t]', text):
        if len(seg) <= CLAUSE_MAX:
            out.append(seg)
        else:
            out.extend(re.split(r'[，,]', seg))
    return out


# ---------------------------------------------------------------- 检查器

def find_cycles(xrefs, art_index):
    """circular：条文级引用环（有向图）。返回 (2-环表, 3+环表, 自引表)。

    节点统一规范：条文目标经 art_index 解析为真实 art_id（#A 形态），
    条文源本就是 art_id；文档级节点 doc::<doc_id>。只按 source→target
    建有向边，互引（2-环）按反向边存在判定——不做对称化。
    """
    art_ids = set(art_index.values())
    adj = collections.defaultdict(set)   # 节点 → 对端节点集合（有向）
    self_loops = []
    for x in xrefs:
        if not x.get('target_exists') or not x.get('target_doc'):
            continue
        tn = x.get('target_article_no')
        if tn:
            tgt = art_index.get((x['target_doc'], tn))
            if tgt is None:
                continue     # 目标条号不在语料（悬空路，参照图检查已管）
        else:
            tgt = 'doc::' + x['target_doc']
        src_node = x['source_art']
        if src_node not in art_ids and src_node.split('#')[0] not in art_ids:
            continue
        if src_node == tgt or ('doc::' + src_node.split('#')[0]) == tgt:
            self_loops.append(x)
            continue
        adj[src_node].add(tgt)
    # 2-环：边 n→m 且反向边 m→n 存在
    pairs = set()
    for n in adj:
        for m in adj[n]:
            if n in adj.get(m, ()) and n < m:
                pairs.add((n, m))
    # 3+ 环：DFS，深度上限 5（条文图 3+ 环本就罕见；防组合爆炸）
    cycles3 = []
    seen = set()
    for start in sorted(adj):
        stack = [(start, [start], {start})]
        while stack:
            node, path, vis = stack.pop()
            if len(path) >= 5:
                continue
            for m in sorted(adj.get(node, ())):
                if m == start and len(path) >= 3:
                    key = tuple(sorted(path))
                    if key not in seen:
                        seen.add(key)
                        cycles3.append(path[:])
                elif m not in vis and m > start:
                    stack.append((m, path + [m], vis | {m}))
    return sorted(pairs), cycles3, self_loops


def check_article(a, titles):
    """单件条文 → 发现列表（circular 之外的五个通道）。"""
    out = []
    for clause in split_clauses(a['text']):
        # ① 强期限限定符并列：数值内嵌于限定符（「三十日内」），按量纲归组——
        # 同 clause 同量纲两个不同绝对数值；仅以枚举标点（、/，/和/或）相隔者
        # 记强错误（并置即同事项的最强句法信号），其余记 slip 交二读裁「同一事项」。
        toks = []
        for m in STRONG_QUAL_RE.finditer(clause):
            v = parse_num(m.group(1))
            if v is not None:
                toks.append((m.start(), m.end(), v,
                             re.sub(r'^(%s)' % CN_NUM, '', m.group(0)), m.group(0)))
        by_unit = collections.defaultdict(list)
        for tk in toks:
            by_unit[tk[3]].append(tk)
        for unit, lst in by_unit.items():
            vals = {tk[2] for tk in lst}
            if len(vals) > 1 and len(lst) >= 2:
                # 相邻两枚且其间仅枚举标点 → 强错误；否则 slip
                lst = sorted(lst)
                adjacent = all(set(clause[a[1]:b[0]]) <= set('、，,和或')
                               for a, b in zip(lst, lst[1:]))
                out.append({
                    'kind': 'contradiction',
                    'severity': '强错误' if adjacent else 'slip',
                    'rule': '期限并列：同 clause 内「…%s」时限并列 %s 个不同绝对数值%s'
                            % (unit, len(vals), '（枚举并置）' if adjacent else ''),
                    'evidence': clause[:80],
                })
        # ② 阈值型期限并列多值 → slip 候选（裁量分档或冲突，二读裁决）
        ths = collections.defaultdict(set)
        for m in THRESH_RE.finditer(clause):
            v = parse_num(m.group(2))
            if v is not None:
                ths[m.group(1) + m.group(3)].add(str(v))
        for q, vals in ths.items():
            if len(vals) > 1:
                out.append({
                    'kind': 'contradiction', 'severity': 'slip',
                    'rule': '阈值期限并列：「%s」内出现 %d 个不同阈值（裁量分档或冲突，需二读）'
                            % (q, len(vals)),
                    'evidence': clause[:80],
                })
        # ③ 罚则幅度倒置：同 clause 一个以上值 + 一个以下值且 以上>以下
        bounds = [(money_yuan(m.group(1), m.group(2)), m.group(3), m.group(0))
                  for m in MONEY_BOUND_RE.finditer(clause)]
        floors = [b for b in bounds if b[1] == '以上']
        caps = [b for b in bounds if b[1] == '以下']
        if len(floors) == 1 and len(caps) == 1 and floors[0][0] is not None \
                and caps[0][0] is not None and floors[0][0] > caps[0][0]:
            out.append({
                'kind': 'impossibleRule', 'severity': '强错误',
                'rule': '罚则幅度倒置：下限 %s > 上限 %s'
                        % (floors[0][2], caps[0][2]),
                'evidence': clause[:80],
            })
        # ④ 定义子（conflictingDefinition 按定语归并在汇总层做）
        for m in DEF_SPLIT_RE.finditer(clause):
            term, body = m.group(1).strip(), m.group(2).strip()
            body = re.sub(r'\s+', '', body)      # 换行/空格压缩后比字面
            if 2 <= len(term) <= 30 and len(body) >= 4:
                out.append({'_def': (term, body, clause[:80])})
        # ⑤ gap：条文指向的制定对象在语料与取源面标题索引内不存在
        for m in GAP_RE.finditer(clause):
            kind = m.group(2) or m.group(1)
            cands = {kind, kind.replace('具体', '').replace('配套', '')
                     .replace('分类', '').replace('相关', '')}
            if any(any(c in tt for tt in titles) for c in cands):
                continue
            out.append({
                'kind': 'gap', 'severity': '强错误',
                'rule': '指向的「%s」在语料与取源面内未检索到在位文本' % kind,
                'evidence': clause[:80],
            })
    return out


# ---------------------------------------------------------------- 主流程（增量）

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--out', default=None)
    ap.add_argument('--quiet', action='store_true')
    ap.add_argument('--fresh', action='store_true', help='忽略断点重跑')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    out_path = os.path.abspath(args.out) if args.out else os.path.join(
        C, 'checks', 'logic-findings-01.jsonl')
    ck_path = os.path.join(C, 'checks', 'logic-check-checkpoint.json')

    arts = [json.loads(l) for l in
            open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    xrefs = [json.loads(l) for l in
             open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    docs = [json.loads(l) for l in
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
    titles = {(d.get('title') or '').replace(' ', '') for d in docs}

    seq = collections.Counter()

    def mk(kind, severity, citation, rule, evidence, words=None, target=None):
        seq[kind] += 1
        return {'id': 'LOG-%s-%03d' % (kind[:4].upper(), seq[kind]),
                'family': 'logic', 'kind': kind, 'basis': 'mechanical',
                'severity': severity, 'doc': (citation or '').split('#')[0],
                'channel': 'logic-family-checker', 'stage': '五',
                'finding': rule, 'evidence': evidence,
                'citation': citation, 'words': words or rule,
                'target_citation': target, 'as_of': AS_OF}

    # 断点续跑
    done_upto = None
    if os.path.exists(ck_path) and not args.fresh:
        ck = json.load(open(ck_path, encoding='utf-8'))
        done_upto = ck.get('last_art')
    if done_upto is None:
        # 挂账批（item 151）：全新跑先重置检查点定义暂存——否则上一波
        # defs 残留会让 conflictingDefinition 归并重数膨胀（复跑 86→149
        # 在 143 臂语料复现，两臂合并前既有）；全新跑语义＝空定义簇重扫。
        json.dump({DEF_CK_KEY: {}}, open(ck_path, 'w', encoding='utf-8'))
        # 全新跑：环检查先算先写，随后条文路增量追加
        fh = open(out_path, 'w', encoding='utf-8')
        art_index = {}
        for _a in arts:
            if _a.get('article_no'):
                art_index.setdefault((_a['doc_id'], _a['article_no']),
                                     _a['art_id'])
        c2, c3, sl = find_cycles(xrefs, art_index)
        n_cycles = 0
        for a_, b_ in c2:
            fh.write(json.dumps(mk(
                'circular', '强错误', a_,
                '条文引用环（2-环）：%s 与 %s 互引' % (a_, b_),
                'xrefs 归并对，双向边逐条可查', target=b_), ensure_ascii=False) + '\n')
            n_cycles += 1
        for path in c3:
            fh.write(json.dumps(mk(
                'circular', '强错误', ' → '.join(path),
                '条文引用环（%d-环）' % len(path), 'DFS 可复现路径'),
                ensure_ascii=False) + '\n')
            n_cycles += 1
        for x in sl:
            fh.write(json.dumps(mk(
                'circular', 'slip', x['source_art'],
                '条文自引（不属逻辑故障，登记为自引观察）',
                'xrefs.jsonl 自环节点', words=x.get('raw')), ensure_ascii=False) + '\n')
            n_cycles += 1
        fh.flush()
        seq['circular'] += n_cycles
    else:
        fh = open(out_path, 'a', encoding='utf-8')
        # 断点续：按已有产出行恢复 seq，避免 id 冲突
        for l in open(out_path, encoding='utf-8'):
            try:
                seq[json.loads(l)['kind']] += 1
            except Exception:
                pass

    n_done = 0
    try:
        for a in arts:
            if done_upto is not None:
                if a['art_id'] == done_upto:
                    done_upto = None
                continue
            results = check_article(a, titles)
            defs = [d for d in results if '_def' in d]
            rest = [d for d in results if '_def' not in d]
            for f in rest:
                fh.write(json.dumps(mk(f['kind'], f['severity'], a['art_id'],
                                       f['rule'], f['evidence']),
                                    ensure_ascii=False) + '\n')
            # 定义冲突：同一定语全语料归并（两处以上定义字面不一致才登记）。
            # 本件侧定义随检查点落盘，汇总段统一归并后追写 findings。
            if defs:
                ck_defs = load_defs(ck_path)
                for entry in defs:
                    term, body, _frag = entry['_def']
                    ck_defs.setdefault(term, []).append(
                        {'art': a['art_id'], 'body': body})
            n_done += 1
            fh.flush()
            save_progress(ck_path, a['art_id'], n_done, seq,
                          defs=ck_defs if defs else None)
        fh.flush()
    finally:
        fh.close()

    # 收尾：定义冲突全语料归并（conflictingDefinition）
    ck_defs = load_defs(ck_path)
    fh = open(out_path, 'a', encoding='utf-8')
    n_def = 0
    for term, lst in sorted(ck_defs.items()):
        bodies = {e['body'] for e in lst}
        if len(lst) >= 2 and len(bodies) > 1:
            sev = 'slip' if len(bodies) == 2 else '强错误'
            # 截断候补：某定义为另一定义的前缀（短者 ≥8 字）多为采集截尾
            # 而非真异文（首跑 6 例误报根因）→ 降为 slip 并如实标注
            bl = sorted(bodies, key=len)
            trunc = any(bl[i] and bl[j].startswith(bl[i]) and len(bl[i]) >= 8
                        for i in range(len(bl)) for j in range(i + 1, len(bl)))
            if trunc:
                sev = 'slip'
            for e in lst:
                fh.write(json.dumps(mk(
                    'conflictingDefinition', sev, e['art'],
                    '定语「%s」在语料内 %d 处定义、字面 %d 种%s'
                    % (term, len(lst), len(bodies), '（含前缀截断候补）' if trunc else ''),
                    '定义并排：%s' % ' ｜ '.join(sorted(bodies)[:3]),
                    target=e['art']), ensure_ascii=False) + '\n')
                n_def += 1
    fh.flush()
    fh.close()

    # 汇总统计（从产出文件重数，恒等可复跑）
    findings = [json.loads(l) for l in open(out_path, encoding='utf-8')]
    stats = {
        'as_of': AS_OF, 'docs': len(docs), 'articles': len(arts),
        'xrefs': len(xrefs), 'findings_total': len(findings),
        'by_kind': dict(sorted(collections.Counter(
            f['kind'] for f in findings).items())),
        'by_severity': dict(sorted(collections.Counter(
            f['severity'] for f in findings).items())),
    }
    json.dump(stats, open(os.path.join(C, 'checks', 'logic-check-stats.json'),
                          'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    save_progress(ck_path, None, len(arts), seq, final=True)
    if not args.quiet:
        print('logic 族机检完成：%d 件 / %d 条文 / %d 处引用 → %d 条发现' %
              (stats['docs'], stats['articles'], stats['xrefs'],
               stats['findings_total']))
        for k, n in stats['by_kind'].items():
            print('  %s：%d' % (k, n))
        for k, n in stats['by_severity'].items():
            print('  严重度 %s：%d' % (k, n))
    print('产出：%s' % out_path)
    return 0


DEF_CK_KEY = 'defs'


def load_defs(ck_path):
    if os.path.exists(ck_path):
        ck = json.load(open(ck_path, encoding='utf-8'))
        return ck.get(DEF_CK_KEY, {})
    return {}


def save_progress(ck_path, art_id, n_done, seq, final=False, defs=None):
    ck = {'last_art': art_id, 'n_done': n_done,
          'seq': {k: v for k, v in seq.items() if v},
          'final': final}
    base = {}
    if os.path.exists(ck_path):
        try:
            base = json.load(open(ck_path, encoding='utf-8'))
        except Exception:
            base = {}
    ck[DEF_CK_KEY] = defs if defs is not None else base.get(DEF_CK_KEY, {})
    json.dump(ck, open(ck_path, 'w', encoding='utf-8'), ensure_ascii=False)


if __name__ == '__main__':
    sys.exit(main())
