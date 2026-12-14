#!/usr/bin/env python3
"""close_item94_xrefs.py — 挂账清零 + 待采闭环（item 94）xref 归属修正批。

背景（CORRECTIONS 阶段四 C-009/C-010 扩批后挂账族）：省级清单/裁量表/资讯
转载件的**裸条号引用**在查找器里全部回落 target_doc=本文档 → intra-dangling
1,346 处；其中 722 处经 phase2-backscan 归到 10 件「栏目桩文档」（标题为
规范性文件/通知/公告/通告等栏目名的清单页单节件），另有《条例》等短形名
54 处通用名目标。本脚本按发文语境做分族归属修正：

  ① 法名语境归属：裸条号回看 600 字内最近《X》→ 法名（照录）；语料内命中
     条序表 → resolved；语料外 → external-named（法名进待采索引）；
  ② 序号指涉：文档无条结构（单节/清单）且条号即本文章条标题（行首形态）
     → intra-resolved 序号指涉（target_art 指本文节，C-001 同族记法）；
  ③ 短形名特定化：《条例》等按发文语境定法名（逐源文档规则表 + 逐处语境
     核验）；中医药法/价格法 → title_resolved 全称（接口 A 加法式新字段，
     与 3-3 E4 同规）；
  ④ 无法归属：如实销项——保留原状 + 台账登记（不硬凑）。

用法：python3 scripts/close_item94_xrefs.py [--corpus ...] [--dry-run]
      [--out checks/item94-disposal.json]
干跑打印分族处置表；实跑重写 xrefs.jsonl 并产出处置台账。
"""
import json
import os
import re
import sys
import argparse
import collections

HERE = os.path.dirname(os.path.abspath(__file__))
WS = re.compile(r'\s+')

# 与 build_drug_corpus.py 同源的正则/映射（定位复现用）
NAMED_ART = re.compile(r'(?:中华人民共和国)?(麻醉药品和精神药品管理条例|药品管理法实施条例|化妆品监督管理条例|药品管理法|疫苗管理法|医疗器械监督管理条例)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,](?:第[一二三四五六七八九十百零千]+条))*)')
THISLAW = re.compile(r'(?:本办法|该办法|本细则|本法|该法)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
BRACKET_ART = re.compile(r'《([^《》]{2,40})》\s*(第[一二三四五六七八九十百零千]+条)((?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
BARE_ART = re.compile(r'(?<![》])第([一二三四五六七八九十百零千]+)条')
TITLE = re.compile(r'《([^《》]{2,40})》')

# 通用名/栏目名目标（本轮归属修正对象）；方案/规划等政策文件通名同列：
# 语境命中它们时不当法名，走文内唯一全称特定化或挂账
GENERIC_TITLES = {'规范性文件', '通知', '公告', '条例', '办法', '规则',
                  '细则', '规定', '通告', '方案', '规划', '纲要', '指南',
                  '意见', '决定'}

# ③ 《条例》54 处按发文语境定法名（逐源文档规则；语境已逐处人工核读，
# 见 checks/item94-disposal.json 的 rule_basis）
ORDLICE_CONTEXT = {
    # 政府信息公开指南/制度 7 件：《条例》= 政府信息公开条例（第 19/20/29/33/
    # 36/37/42 条语境全部吻合信息公开条例条号语义）
    'sj-sd-15': '中华人民共和国政府信息公开条例',
    'sj-hl-12': '中华人民共和国政府信息公开条例',
    'sj-hn-12': '中华人民共和国政府信息公开条例',
    'sj-gd-14': '中华人民共和国政府信息公开条例',
    'sj-cq-12': '中华人民共和国政府信息公开条例',
    'sj-gz-13': '中华人民共和国政府信息公开条例',
    'sj-nx-13': '中华人民共和国政府信息公开条例',
    # 药品类易制毒化学品管理办法（母法语境：本办法第一条明引母法）
    'gz-2bd3f355d15a': '易制毒化学品管理条例',
    # 资讯解读件：标题自证《条例》= 广东省粤港澳大湾区…管理条例
    'tz-ypdwq-609': '广东省粤港澳大湾区内地九市进口港澳药品医疗器械管理条例',
    # 山东省医疗器械处罚裁量基准：《条例》第八十三条一款虚假资料 → 器械条例
    'sj-sd-14': '医疗器械监督管理条例',
    # 器审长三角产品分类界定公告：《条例》第二十三条第三类注册 → 器械条例
    'tz-ylcsj-849': '医疗器械监督管理条例',
    # 横琴资讯转载件：《条例》第六条 合作区管委会 → 标题自证横琴发展促进条例
    'tz-ypdwq-648': '横琴粤澳深度合作区发展促进条例',
}

# ③ 短形法名特定化表（接口 A title_resolved；同后缀族、语料内唯一可指）
SHORT_FORMAL = {
    '中医药法': '中华人民共和国中医药法',
    '价格法': '中华人民共和国价格法',
}


def load(C):
    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    arts = {}
    per_doc = collections.defaultdict(list)
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a
        per_doc[a['doc_id']].append(a)
    for lst in per_doc.values():
        lst.sort(key=lambda x: x['order'])
    refs = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    return docs, arts, per_doc, refs


def norm_title(t):
    t = re.sub(r'[（(][^）)]*[）)]', '', t)
    t = t.replace('中华人民共和国', '').replace('《', '').replace('》', '')
    return t.strip()


def build_title_index(docs):
    tm = {}
    for did, d in docs.items():
        tm.setdefault(norm_title(d['title']), set()).add(did)
    alias = {
        '药品管理法': 'ypfl-2019', '疫苗管理法': 'ypmfl-2019',
        '药品管理法实施条例': 'ypstl-2026', '药品管理法实施条例（2002）': 'ypstl-2002',
        '疫苗管理法（2019）': 'ypmfl-2019',
        '医疗器械监督管理条例': 'jlqx-2024', '麻醉药品和精神药品管理条例': 'mjyl-2024',
        '化妆品监督管理条例': 'hzstl-2020',
    }
    return tm, alias


def bare_positions(arts, per_doc):
    """复现 build 查找器 BARE_ART 通道的通过判定，返回
    {art_id: [位置,...]}（与 xref 记录按 (art_id,条号) 顺序配对）。"""
    pos = collections.defaultdict(list)
    for did, lst in per_doc.items():
        for a in lst:
            text = a['text']
            named_spans = [(m.start(), m.end()) for m in NAMED_ART.finditer(text)]
            named_spans += [(m.start(), m.end()) for m in BRACKET_ART.finditer(text)]
            named_spans += [(m.start(), m.end()) for m in THISLAW.finditer(text)]
            own = {x['article_no'] for x in lst if x['article_no']}
            seen50 = set()
            for m in BARE_ART.finditer(text):
                if any(s <= m.start() and m.end() <= e for s, e in named_spans):
                    continue
                no = '第%s条' % m.group(1)
                head = text[max(0, m.start() - 12):m.start()]
                if '《' in head and '》' in head[-3:]:
                    continue
                if no == a['article_no']:
                    continue
                k = (no, m.start() // 50)
                if k in seen50:
                    continue
                seen50.add(k)
                pos[a['art_id']].append((m.start(), no))
    return pos


def heading_like(text, i):
    """条号出现处是否本文章条标题形态：行首（可带 markdown 强调/标题记号
    **/### 前缀，含同行内联 ** 形态），且后随空白/星号/正文。"""
    head = text[max(0, i - 8):i]
    tail = text[i:i + 40]
    m1 = re.match(r'^第[一二三四五六七八九十百零千]+条(\*\*|\s|[\u4e00-\u9fff])', tail)
    if m1 and re.search(r'(\n|##|\*\*)[#*_ \u3000\t]*$', head):
        return True
    # 排版形态：条号后随两个以上全角/空格（规程章条标题平铺到行中）；
    # 排除紧接法名/介词（依照按据导其本等）的行中引用形态
    if re.match(r'^第[一二三四五六七八九十百零千]+条[\s\u2002\u3000]{2,}[\u4e00-\u9fff]', tail):
        if head and head[-1] in '》』」』':
            return False
        return not bool(re.search(r'[照依按据导其本和或于对从]$', head))
    return False


def nearest_title(text, i, back=600, fwd=120):
    b = text[max(0, i - back):i]
    ms = list(TITLE.finditer(b))
    if ms:
        m = ms[-1]
        fname = m.group(1)
        # 《X》后紧跟实施细则/实施办法等后缀 → 捕获完整化（非改写，照录拼接）
        after = text[m.end():m.end() + 8]
        sm = re.match(r'^(实施细则|实施办法|实施条例|管理规程|规程|办法|条例|规定|细则|规则)', after)
        if sm and not fname.endswith(sm.group(1)):
            fname = fname + sm.group(1)
        return fname, 'back'
    f = text[i:i + fwd]
    fm = TITLE.search(f)
    if fm:
        return fm.group(1), 'fwd'
    return None, None


FULLNAME_PAT = re.compile(
    r'《([^《》]{4,40}(规则|办法|条例|规定|细则|方案|规划|纲要|指南|意见|决定|规程))》')

# ②c 发文语境短语规则：「本条例」在源文档语境里的唯一所指（逐处人工核读）
CONTEXT_PHRASE = {
    # 湖北化妆品新原料备案裁量表：备案处罚条款引国家条例
    'sj-hb-03': '化妆品监督管理条例',
}
# ②c 单法解读文：资讯解读件通篇只讲一部法 → 裸条号归该法
SOURCE_DEFAULT = {
    'tz-ypdwq-609': '广东省粤港澳大湾区内地九市进口港澳药品医疗器械管理条例',
}


def doc_unique_fullname(doc_text, short):
    """文内唯一全称特定化：源文档全文中《X短形》全称恰一种 → 照录返回。
    发文语境同一性：短形引用与全称同文同指，不跨文档推测。"""
    hits = set()
    sn = norm_title(short)
    for m in FULLNAME_PAT.finditer(doc_text):
        full = m.group(1)
        fn = norm_title(full)
        if fn == sn or len(full) <= len(short):
            continue
        if fn.endswith(sn[-2:]) and sn[-2:] in ('规则', '办法', '条例', '规定', '细则',
                                              '方案', '规划', '纲要', '指南', '意见',
                                              '决定', '规程'):
            hits.add(full)
    if len(hits) == 1:
        return next(iter(hits))
    return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    ap.add_argument('--dump', default=None, help='逐条处置明细转储（调试用）')
    ap.add_argument('--out', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean', 'checks', 'item94-disposal.json'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs, arts, per_doc, refs = load(C)
    tm, alias = build_title_index(docs)
    own_by = {did: {x['article_no'] for x in lst if x['article_no']}
              for did, lst in per_doc.items()}
    bare_pos = bare_positions(arts, per_doc)

    # 记录 → 位置配对：按 (source_art, 条号) 与复现位置顺序配对
    occ = collections.defaultdict(list)
    for aid, lst in bare_pos.items():
        for p, no in lst:
            occ[(aid, no)].append(p)
    pair_fail = 0

    disposal = collections.Counter()
    family = collections.Counter()
    ledger = []          # 逐条处置台账（销项/挂账/规则依据）
    new_title_counts = collections.Counter()
    dump = [] if args.dump else None

    def locate(x):
        aid = x['source_art']
        no = x['target_article_no']
        cands = occ.get((aid, no))
        if not cands:
            return None
        return cands[0], cands

    FIX = []
    for x in refs:
        st = x['status']
        if st == 'intra-dangling':
            FIX.append(x)
        elif st == 'external-named' and x.get('target_doc') and \
                len(x.get('target_doc', '')) >= 6 and \
                docs.get(x['target_doc'], {}).get('title', '') in GENERIC_TITLES:
            FIX.append(x)
        elif st == 'external' and x.get('target_title') in GENERIC_TITLES and \
                x.get('target_doc') is None and not x.get('attrib'):
            FIX.append(x)

    def attribute(x, fname, rec_out):
        """法名语境归属（共享路径）：语料内有条号 → resolved；语料内无条号 →
        external-named 带 target_doc（C-001 同规）；语料外 → external-named 待采。"""
        sdoc = x['source_doc']
        no = x['target_article_no']
        key = norm_title(fname)
        tgt = tm.get(key)
        tgt = sorted(tgt)[0] if tgt else None
        tdoc = alias.get(fname) or tgt
        formal = SHORT_FORMAL.get(fname)
        if tdoc and no in own_by.get(tdoc, ()):
            x.update(target_title=fname, target_doc=tdoc, target_article_no=no,
                     status='resolved', target_exists=True,
                     attrib='item94-归属修正-发文语境')
            disposal['归属修正-语料内'] += 1
            family['归属修正'] += 1
            if dump is not None:
                rec_out.update(disposal='语料内', new_target=fname, new_doc=tdoc)
                dump.append(rec_out)
        elif tdoc:
            x.update(target_title=fname, target_doc=tdoc, status='external-named',
                     target_exists=None, attrib='item94-归属修正-发文语境')
            disposal['归属修正-语料内无此条号'] += 1
            family['归属修正'] += 1
            if dump is not None:
                rec_out.update(disposal='语料内无此条号', new_target=fname,
                               new_doc=tdoc, new_status='external-named')
                dump.append(rec_out)
        else:
            x.update(target_title=fname, target_doc=None, status='external-named',
                     target_exists=None, attrib='item94-归属修正-发文语境')
            if formal:
                x['title_resolved'] = formal
            new_title_counts[formal or fname] += 1
            disposal['归属修正-语料外待采'] += 1
            family['归属修正'] += 1
            if dump is not None:
                rec_out.update(disposal='语料外待采', new_target=fname,
                               new_doc=None, new_status='external-named')
                dump.append(rec_out)

    for x in FIX:
        aid, no = x['source_art'], x['target_article_no']
        sdoc = x['source_doc']
        pat = '第%s条' % no[1:-1]
        text = arts[aid]['text']
        # 定位：裸引通道用复现位置；《X》第Y条通道直接搜原文
        i = None
        if x['status'] == 'intra-dangling' or x.get('attrib') == 'phase2-backscan':
            r = locate(x)
            if r is None:
                pair_fail += 1
            else:
                i = r[0]
        if i is None:
            j = text.find(no)
            if j >= 0:
                i = j
        if i is None:
            disposal['未定位'] += 1
            ledger.append({'source_art': aid, 'target_article_no': no,
                           'disposal': '未定位', 'family': 'F-定位失败'})
            continue
        rec_out = {'source_art': aid, 'source_doc': sdoc, 'no': no,
                   'old_status': x['status'], 'old_target': x.get('target_title'),
                   'old_target_doc': x.get('target_doc')}

        fname, side = nearest_title(text, i)
        # ③ 短形名：语境命中的就是通用名自己 → 走语境规则/文内全称特定化
        if fname in GENERIC_TITLES:
            if fname == '条例':
                rule = ORDLICE_CONTEXT.get(sdoc)
                if rule:
                    fname = rule
                elif sdoc == 'sj-sd-01':
                    # 发文语境关键词规则（山东药品器械化妆品裁量基准）：
                    # 逐处语境定法名，药/器/妆/苗四路
                    win = text[max(0, i - 400):i]
                    if '医疗器械' in win:
                        fname = '医疗器械监督管理条例'
                    elif '化妆品' in win:
                        fname = '化妆品监督管理条例'
                    elif '疫苗' in win:
                        fname = '疫苗管理法'
                    else:
                        fname = '药品管理法实施条例'
                else:
                    fname = None
            else:
                # 《规则》《方案》等短形 → 文内唯一全称特定化（照录）
                uniq = doc_unique_fullname(docs[sdoc]['full_text'], fname)
                fname = uniq
                if fname and fname in GENERIC_TITLES:
                    fname = None

        if fname:
            attribute(x, fname, rec_out)
            continue

        has_art_no = bool(own_by.get(sdoc))

        # ② 序号指涉：无条结构文档的章条标题（行首/markdown 形态）
        if not has_art_no and heading_like(text, i):
            x['target_art'] = aid
            x['target_doc'] = sdoc
            x['target_article_no'] = no
            x['status'] = 'intra-resolved'
            x['target_exists'] = True
            x['note'] = '序号指涉（本文章条标题，非外部引用）'
            x['attrib'] = 'item94-归属修正-序号指涉'
            disposal['序号指涉销项'] += 1
            family['序号指涉'] += 1
            if dump is not None:
                rec_out.update(disposal='序号指涉', new_status='intra-resolved')
                dump.append(rec_out)
            continue

        # ②b 序号指涉：本《细则/办法/规程》自指（条号在本文条序表内）
        mself = re.search(r'本《(?:细则|办法|规程|规定|准则)》', text[max(0, i - 20):i])
        if mself and no in own_by.get(sdoc, ()):
            tgt = next((a['art_id'] for a in per_doc[sdoc]
                        if a['article_no'] == no), None)
            x.update(target_art=tgt or aid, target_doc=sdoc, target_article_no=no,
                     status='intra-resolved', target_exists=True,
                     note='序号指涉（本《%s》自指，C-001 同族记法）' % mself.group(0)[1:-1],
                     attrib='item94-归属修正-序号指涉')
            disposal['序号指涉销项'] += 1
            family['序号指涉'] += 1
            if dump is not None:
                rec_out.update(disposal='序号指涉-本细则自指', new_status='intra-resolved')
                dump.append(rec_out)
            continue

        # ②c 发文语境短语/单法解读规则（逐处人工核读后登记）
        win20 = text[max(0, i - 24):i]
        if '本条例' in win20 and CONTEXT_PHRASE.get(sdoc):
            attribute(x, CONTEXT_PHRASE[sdoc], rec_out)
            continue
        if sdoc in SOURCE_DEFAULT and re.match(
                r'^第[一二三四五六七八九十百零千]+条(规定|完善|明确|建立)', text[i:i + 12]):
            attribute(x, SOURCE_DEFAULT[sdoc], rec_out)
            continue

        # ④ 如实销项：保留原状，台账登记
        disposal['如实挂账'] += 1
        family['挂账'] += 1
        ledger.append({
            'source_art': aid, 'source_doc': sdoc, 'target_article_no': no,
            'disposal': '如实挂账（裸条号无发文语境可归，保留原状）',
            'family': 'F-无法归属',
        })
        if dump is not None:
            rec_out.update(disposal='如实挂账',
                           ctx=re.sub(r'\s+', ' ', text[max(0, i - 120):i + 40]))
            dump.append(rec_out)

    # ③ 短形法名 title_resolved 特定化（《X法》短形、语料外、语境自明）
    spec = 0
    for x in refs:
        if x.get('title_resolved'):
            continue
        tt = x.get('target_title')
        if tt in SHORT_FORMAL and x['status'] in ('external', 'external-named') \
                and x.get('target_doc') is None:
            x['title_resolved'] = SHORT_FORMAL[tt]
            spec += 1
    disposal['短形特定化'] = spec

    # 打印分族处置表
    print('== 处置对象 %d 条 ==' % len(FIX))
    for k, v in disposal.most_common():
        print('  %-22s %d' % (k, v))
    for k, v in family.most_common():
        print('  族: %-14s %d' % (k, v))
    print('  定位失败:', pair_fail)
    print('== 归属修正后新法名目标（top 25）==')
    for k, v in new_title_counts.most_common(25):
        print('  %4d %s' % (v, k))

    if dump is not None:
        with open(args.dump, 'w', encoding='utf-8') as f:
            json.dump(dump, f, ensure_ascii=False, indent=1)
        print('逐条转储:', args.dump)

    if not args.dry_run:
        with open(os.path.join(C, 'xrefs.jsonl'), 'w', encoding='utf-8') as f:
            for x in refs:
                f.write(json.dumps(x, ensure_ascii=False) + '\n')
        out = {
            'version': '1',
            'task': 'item 94 挂账清零 + 待采闭环：xref 归属修正批',
            'disposal_counts': dict(disposal),
            'family_counts': dict(family),
            'pair_fail': pair_fail,
            'new_named_targets': dict(new_title_counts),
            'ledger_unresolved': ledger,
        }
        with open(args.out, 'w', encoding='utf-8') as f:
            json.dump(out, f, ensure_ascii=False, indent=1)
        print('写入 xrefs.jsonl +', os.path.relpath(args.out))
    return 0


if __name__ == '__main__':
    sys.exit(main())
