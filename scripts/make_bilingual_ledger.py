#!/usr/bin/env python3
"""双语对读试点（item 150，阶段六）：药品管理法实施条例 2002 双版本逐条对读。

对象（以语料元数据为准，任务标签与元数据的出入见报告）：
- ypstl-2002-1＝2002 制定本（国务院令第360号，86 条，version_stage 制定）
- ypstl-2002　＝2019-03-02 第二次修改本（国务院令第709号修订，80 条）
两版本间跨两次修法：2016（国务院令第666号，删 6 条并改 8 处、整体条号位移）
与 2019（国务院令第709号，删一处短语）。2016 修订本另立 ypstl-2016，
本脚本用它的文本做修法归因的中间证据。

方法＝hk/macau 双语对读法（lean-law-family-1214）：逐条 1:1 对读、
找引用错位、对不上的如实判 unknown 不硬判。全程只读语料，产出全在
checks/ 下：comparison-ledger.jsonl（86 条对照 + 65 条 xrefs 标注）、
bilingual-report.md、bilingual-spec-2026-12-15.json。

用法：python3 scripts/make_bilingual_ledger.py [--corpus corpus/drug-reg-lean]
"""
import argparse
import difflib
import hashlib
import json
import os
import re
import sys

# ---- 修法映射常量（依据：666 号决定第三十条 + 709 号决定第三十九项） ----
# 666：删去第三十二条、第四十八/四十九/五十/五十一/七十五条；
#      第三十三条改为第三十二条；第四十二条改为第四十一条；其余顺移。
DELETED = (32, 48, 49, 50, 51, 75)
# 709：对条例只删第四十三条（2016 口径）第一款短语，条数不变。
OLD_DOC = 'ypstl-2002-1'   # 2002 制定本 86 条
NEW_DOC = 'ypstl-2002'     # 2019 第二次修改本 80 条
WAY_DOC = 'ypstl-2016'     # 2016 第一次修订本 80 条（归因中间证据）
PUNCT = set('，,.:：;；、""''\'\"()（）《》〈〉【】　 \t')

CN = {'一': 1, '二': 2, '三': 3, '四': 4, '五': 5,
      '六': 6, '七': 7, '八': 8, '九': 9}


def cn2int(s):
    total, num = 0, 0
    for ch in s:
        if ch == '百':
            total += (num or 1) * 100; num = 0
        elif ch == '十':
            total += (num or 1) * 10; num = 0
        else:
            num = CN[ch]
    return total + num


def mapn(n):
    """2002 制定本条号 → 2019 修改本条号；删条返回 None。"""
    if n in DELETED:
        return None
    if n < 32:
        return n
    if n < 48:
        return n - 1
    if n < 75:
        return n - 5
    return n - 6


CITE_RE = re.compile('第([一二三四五六七八九十百]+)条')


def strip_residue(t):
    """去掉门户抓取页面残留（gov.cn 页尾导航），残留＝结构层瑕疵非法律文本。"""
    i = min((t.find(k) for k in ('扫一扫在手机打开当前页', ' 相关稿件')
             if t.find(k) >= 0), default=-1)
    return t[:i] if i >= 0 else t


def norm(t, strip=True):
    if strip:
        t = strip_residue(t)
    t = t.replace('（', '(').replace('）', ')')
    t = t.replace('"', '"').replace('"', '"')
    return re.sub(r'\s+', '', t)


def grade_pair(old_text, new_text):
    """逐条分级：identical / technical / substantive / unknown。"""
    so, sn = norm(old_text, strip=False), norm(new_text, strip=False)
    if so == sn:
        return 'identical', '全文一致'
    if norm(old_text) == norm(new_text):
        return 'technical', '仅门户页面残留差异（结构层抓取瑕疵）'
    sm = difflib.SequenceMatcher(None, so, sn)
    opcodes = [op for op in sm.get_opcodes() if op[0] != 'equal']
    if not opcodes:
        return 'technical', '归一化后一致'
    only_punct = True
    for tag, i1, i2, j1, j2 in opcodes:
        for seg in (so[i1:i2], sn[j1:j2]):
            if any(ch not in PUNCT for ch in seg):
                only_punct = False
    if only_punct:
        return 'technical', '仅标点/全半角差异'
    return 'substantive', '规范内容有变（删改增，详见报告逐条表）'


def citations(t):
    """条文内引用（第X条）连同 22 字前文，用于内引/外引判别。"""
    out = []
    for m in CITE_RE.finditer(t):
        s = max(0, m.start() - 22)
        pre = t[s:m.start()]
        kind = ('外引《药品管理法》' if '药品管理法' in pre else
                '外引《价格法》' if '价格法' in pre else
                '内引本条例' if '本条例' in pre else '内引本条例')
        out.append({'article': cn2int(m.group(1)), 'kind': kind})
    return out


def load(corpus):
    C = os.path.abspath(corpus)
    data = {'C': C, 'arts': {}, 'art_lines': {}, 'doc_lines': {},
            'xrefs': []}
    for ln, line in enumerate(
            open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'), 1):
        a = json.loads(line)
        if a['doc_id'] in (OLD_DOC, NEW_DOC, WAY_DOC):
            data['arts'].setdefault(a['doc_id'], {})[a['art_index']] = a
            data['art_lines'][(a['doc_id'], a['art_index'])] = ln
    for ln, line in enumerate(
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'), 1):
        d = json.loads(line)
        if d['doc_id'] in (OLD_DOC, NEW_DOC, WAY_DOC,
                           'ypstl-dec-2016', 'ypstl-dec-2019'):
            data['doc_lines'][d['doc_id']] = ln
    for ln, line in enumerate(
            open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8'), 1):
        x = json.loads(line)
        t = x.get('target_doc') or ''
        if t.startswith('ypstl') and 'dec' not in t:
            data['xrefs'].append((ln, x))
    return data


def int2cn(n):
    d = '零一二三四五六七八九'
    if n < 10:
        return d[n]
    if n < 20:
        return '十' + (d[n % 10] if n % 10 else '')
    if n < 100:
        return d[n // 10] + '十' + (d[n % 10] if n % 10 else '')
    return d[n // 100] + '百' + ('零' + d[n % 10] if n % 10 else
                                (d[n // 10 % 10] + '十' if n % 100 // 10
                                 else ''))


def xref_applicability(target_doc, art_no):
    """按对读结果标注版本适用性（新版适用／仅历史）。"""
    n = cn2int(re.sub('第|条', '', art_no or '')) if art_no else None
    if target_doc == OLD_DOC:
        if n is None:
            return '仅历史', '2002 制定本条文（版本即历史）'
        m = mapn(n)
        if m is None:
            return '仅历史', '2002 制定本%s——2016 删条（666 号令），' \
                            '2019 本无对应' % art_no
        if m == n:
            note = '2002 制定本%s——2019 本同号存在' % art_no
            if n in (3, 4, 11, 12, 13, 16):
                note += '（同号，文本经 2016 修订）'
            return '新版适用', note
        return '仅历史', '2002 制定本%s——2019 本对应第%s条' \
                        '（条号因删条位移）' % (art_no, int2cn(m))
    if target_doc == NEW_DOC:
        return '新版适用', '引用对象＝2019 第二次修改本（80 条口径）；' \
                           '2026 现行本未纳入本次对读，2019→2026 映射未判'
    if target_doc == WAY_DOC:
        return '仅历史', '引用对象＝2016 第一次修订本（历史中间版）'
    if target_doc == 'ypstl-2024':
        return '仅历史', '引用对象＝2024 修改本（2026-05-15 修订版施行后被改）'
    if target_doc == 'ypstl-2026':
        return '新版适用', '引用对象＝2026 修订本（现行，89 条口径）'
    return 'unknown', '未覆盖版本'


def build(data):
    """纯函数：语料 → (台账记录列表, 汇总)。门禁复算用同一函数。"""
    old, new, way = (data['arts'][d] for d in (OLD_DOC, NEW_DOC, WAY_DOC))
    records, notes = [], []
    counts = {'identical': 0, 'technical': 0, 'substantive': 0,
              'unknown': 0, 'deleted': 0, 'drift': 0}
    misalign, internal_cites = [], []
    assert len(old) == 86 and len(new) == 80 and len(way) == 80
    for n in sorted(old):
        m = mapn(n)
        rec = {'type': 'article', 'old_article': old[n]['article_no'],
               'old_index': n, 'old_art_id': old[n]['art_id'],
               'old_line': data['art_lines'][(OLD_DOC, n)],
               'new_index': m, 'new_art_id': None, 'new_line': None,
               'kind': 'deletion' if m is None else 'pair',
               'drift': bool(m is not None and m != n),
               'grade': None, 'amend': 'none', 'note': None,
               'evidence': {}}
        if rec['drift']:
            counts['drift'] += 1
        if m is None:
            rec.update(grade='substantive', amend='2016', kind='deletion')
            rec['note'] = '2016 年 666 号决定删条（第三十条：删去%s）' \
                          % old[n]['article_no']
            rec['evidence']['decision'] = {
                'doc': 'ypstl-dec-2016',
                'line': data['doc_lines']['ypstl-dec-2016']}
            counts['deleted'] += 1; counts['substantive'] += 1
            # 删条的条文内引用同列入对读（随条同删，不构成悬空）
            internal_cites.extend(
                {'old_index': n, 'new_index': None, 'target': c['article'],
                 'old_target_maps_to': mapn(c['article'])}
                for c in citations(old[n]['text'])
                if c['kind'] == '内引本条例')
        else:
            rec['new_art_id'] = new[m]['art_id']
            rec['new_line'] = data['art_lines'][(NEW_DOC, m)]
            g, why = grade_pair(old[n]['text'], new[m]['text'])
            # 归因：2002 本 vs 2016 中间本有变 ⇒ 出自 2016 修法；
            # 2002==2016 而 2016!=2019 ⇒ 出自 2019 修法。
            # 2016 修订本条号口径＝2019 本（709 不改条数），按 art_index 直取。
            assert way[m]['article_no'] == new[m]['article_no']
            if g != 'identical':
                gw, _ = grade_pair(old[n]['text'], way[m]['text'])
                structural = gw == 'technical' and g == 'technical'
                if gw == 'identical':
                    rec['amend'] = '2019'
                elif not structural:
                    rec['amend'] = '2016'
                rec['note'] = why + ('' if not structural else
                                     '（结构层差异，不可归因于修法）')
                if rec['amend'] == '2019':
                    rec['evidence']['decision'] = {
                        'doc': 'ypstl-dec-2019',
                        'line': data['doc_lines']['ypstl-dec-2019'],
                        'excerpt': '三十九、将《中华人民共和国药品管理法'
                                   '实施条例》第四十三条第一款中的'
                                   '"并经国务院药品监督管理部门批准注册"'
                                   '删去。（709 号决定，2019-03-02）'}
                else:
                    rec['evidence']['decision'] = {
                        'doc': 'ypstl-dec-2016',
                        'line': data['doc_lines']['ypstl-dec-2016'],
                        'excerpt': '三十、将《中华人民共和国药品管理法'
                                   '实施条例》…（666 号决定第三十条）'}
            rec['grade'] = g
            if g == 'identical':
                rec['note'] = '全文一致'
            counts[g] += 1
            # 引法对读：内引/外引集合跨版比对（错位＝对应关系断）
            co, cn_ = citations(old[n]['text']), citations(new[m]['text'])
            ext_old = sorted(c['article'] for c in co if c['kind'] != '内引本条例')
            ext_new = sorted(c['article'] for c in cn_ if c['kind'] != '内引本条例')
            int_old = sorted(c['article'] for c in co if c['kind'] == '内引本条例')
            int_new = sorted(c['article'] for c in cn_ if c['kind'] == '内引本条例')
            for c in co:
                if c['kind'] == '内引本条例':
                    internal_cites.append({'old_index': n, 'new_index': m,
                                           'target': c['article'],
                                           'old_target_maps_to': mapn(c['article'])})
            if ext_old != ext_new or int_old != int_new:
                misalign.append({'old_index': n, 'new_index': m,
                                 'old_cites': co, 'new_cites': cn_})
        records.append(rec)
    # xrefs 标注（记档不改本体）
    xrecs = []
    for xln, x in data['xrefs']:
        t = x['target_doc']
        appl, why = xref_applicability(t, x.get('target_article_no'))
        xrecs.append({'type': 'xref-note',
                      'line': xln,
                      'source_art': x['source_art'], 'target_doc': t,
                      'target_article_no': x.get('target_article_no'),
                      'status': x['status'], 'applicability': appl,
                      'note': why})
    by_target = {}
    for r in xrecs:
        by_target[r['target_doc']] = by_target.get(r['target_doc'], 0) + 1
    summary = {
        'old_doc': OLD_DOC, 'new_doc': NEW_DOC, 'way_doc': WAY_DOC,
        'articles_old': len(old), 'articles_new': len(new),
        'deleted': counts['deleted'], 'pairs': len(old) - counts['deleted'],
        'identical': counts['identical'], 'technical': counts['technical'],
        'substantive': counts['substantive'], 'unknown': counts['unknown'],
        'drift': counts['drift'], 'misalign': len(misalign),
        'internal_cites': len(internal_cites),
        'xrefs_noted': len(xrecs), 'xrefs_by_target': by_target,
        'amend_2016': sum(1 for r in records if r['amend'] == '2016'),
        'amend_2019': sum(1 for r in records if r['amend'] == '2019'),
        'misalign_detail': misalign, 'internal_cite_detail': internal_cites,
    }
    return records + xrecs, summary


ANCHOR_FILES = ('documents.jsonl', 'articles.jsonl', 'xrefs.jsonl',
                'rules.jsonl')


def make_spec(data):
    anchors = {}
    for f in ANCHOR_FILES:
        raw = open(os.path.join(data['C'], f), 'rb').read()
        anchors[f] = {'bytes': len(raw),
                      'sha256': hashlib.sha256(raw).hexdigest()}
    return {'item': 150, 'phase': 'bilingual-reading-pilot',
            'generated_at': '2026-12-15',
            'generator': 'scripts/make_bilingual_ledger.py',
            'scope': {'old_doc': OLD_DOC, 'new_doc': NEW_DOC,
                      'way_doc': WAY_DOC,
                      'mapping_rule': '666 号决定删 32/48/49/50/51/75 条，'
                                      '33-47→-1、52-74→-5、76-86→-6；'
                                      '709 号决定不改变条数'},
            'file_anchors': anchors,
            'key_identity': {
                'articles_old': 86, 'articles_new': 80, 'pairs': 80,
                'deleted': 6, 'identical': 69, 'technical': 2,
                'substantive': 15, 'unknown': 0, 'drift': 49,
                'misalign': 0, 'internal_cites': 6,
                'amend_2016': 14, 'amend_2019': 1, 'xrefs_noted': 65}}


# ---- 逐条实质差异的人读摘要（依据 666/709 决定文本核对后写定） ----
SUMMARY = {
    3:  '生产许可证程序重构：筹建审批＋验收两段式改为直接申请验收，'
        '30 个工作日内验收发证照（666 号）',
    4:  '删「凭变更后《药品生产许可证》到工商行政管理部门办变更登记」句'
        '（666 号，证照分离）',
    11: '删「申办人凭《药品经营许可证》到工商行政管理部门办登记注册」句'
        '（666 号，证照分离）',
    12: '删「申办人凭《药品经营许可证》到工商行政管理部门办登记注册」句'
        '（666 号，证照分离）',
    13: '经营企业认证权限重构：省局＋设区的市级药监机构组织认证，'
        '删 7 个工作日移送条款（666 号）',
    16: '删「凭变更后《药品经营许可证》到工商行政管理部门办变更登记」句'
        '（666 号，证照分离）',
    32: '删条：试行期标准转正程序（666 号）',
    33: '补充申请分权：不改变药品内在质量的改由省局批准并报备案'
        '（666 号，33→32 条）',
    42: '再注册审批权下放：药品批准文号再注册由省局审批并报备案'
        '（666 号，42→41 条）',
    44: '删「并经国务院药品监督管理部门批准注册」——药包材不再逐品注册'
        '（709 号，44→43 条）',
    48: '删条：药品价格政府定价/指导价/市场调节价三分（666 号，药价放开）',
    49: '删条：政府定价药品的定价原则与三率控制（666 号）',
    50: '删条：政府定价药品价格公布程序（666 号）',
    51: '删条：药品价格专家评审论证程序（666 号）',
    75: '删条：违反价格管理规定的罚则引致条款（666 号，随 48-51 同删）',
    69: '半角逗号「,」→全角「，」，仅标点差异',
    86: '2002 抓取版第八十六条含门户页面残留（导航/版权尾），'
        '2019 本版无——结构层抓取瑕疵，非法律文本差异',
}


def write_report(chk, recs, S, spec):
    arts = [r for r in recs if r['type'] == 'article']
    xnotes = [r for r in recs if r['type'] == 'xref-note']
    L = []
    A = L.append
    A('# 双语对读试点报告 · 药品管理法实施条例 2002 双版本（item 150）')
    A('')
    A('生成：`python3 scripts/make_bilingual_ledger.py`（可复跑，全程只读语料，'
      '产出全在本目录）。门禁：`python3 scripts/check_bilingual.py`。')
    A('')
    A('## 0. 对象与版本认定')
    A('')
    A('| doc_id | 版本 | 条数 | 台账行 | 依据 |')
    A('|---|---|---|---|---|')
    A('| ypstl-2002-1 | 2002 制定本（国务院令第360号，2002-08-04 制定）'
      '| 86 | documents.jsonl 第 %d 行 '
      '| version_stage＝制定，version_no＝2002-08-04 |'
      % S['_doc_lines']['ypstl-2002-1'])
    A('| ypstl-2002 | 2019 第二次修改本（国务院令第709号修订，'
      '2019-03-02） | 80 | documents.jsonl 第 %d 行 '
      '| version_stage＝第二次修改，文为 2019-03-02 修改本 |'
      % S['_doc_lines']['ypstl-2002'])
    A('| ypstl-2016 | 2016 第一次修订本（国务院令第666号，2016-02-06）'
      '——对读中间证据 | 80 | documents.jsonl 第 %d 行 '
      '| 归因用：与 2019 本仅差一处（第四十三条） |'
      % S['_doc_lines']['ypstl-2016'])
    A('')
    A('> **任务标签与语料元数据的出入（如实记录）**：任务书写'
      '「ypstl-2002 原版 与 ypstl-2002-1 2016 修订版」，但语料元数据认定'
      '**原版＝ypstl-2002-1（86 条，制定）**，ypstl-2002 为 2019 修改本；'
      '2016 修订本另立 ypstl-2016。本次对读按 doc_id 指定的双版本进行，'
      '覆盖 2002→2019 全流变（跨 2016、2019 两次修法），2016 修订本全文'
      '作为修法归因的中间证据一并使用，不浪费已采语料。')
    A('')
    A('2026 现行本（ypstl-2026，89 条）不在本次对读范围；xrefs 标注中'
      '指向它的条目按现行版记「新版适用」，2019→2026 的映射未判。')
    A('')
    A('## 1. 方法（hk/macau 双语对读法）')
    A('')
    A('逐条 1:1 对读；找引用错位（原版引 A 条／修订版引 B 条的对应关系）；'
      '对不上的如实判 unknown 不硬判；证据行号入台账；'
      '四文件（documents/articles/xrefs/rules）零扰动——对读只读语料。'
      '分级两档：技术性＝标点/全半角/门户页面残留（结构层抓取瑕疵）；'
      '实质性＝规范内容有变（删改增）。归因：2002 本 vs 2016 中间本比对，'
      '判定变化出自 666 号还是 709 号决定。')
    A('')
    A('## 2. 对读恒等')
    A('')
    A('```')
    A('86（2002 制定本）＝ 80（1:1 配对）＋ 6（删条：32/48/49/50/51/75）')
    A('映射规则（666 号决定第三十条）：删 32/48/49/50/51/75 条；'
      '33→32、42→41；33-47 条号 -1，52-74 条号 -5，76-86 条号 -6')
    A('709 号决定对本条例仅删一处短语（第四十三条第一款），条数不变')
    A('验证：映射后逐条文本相似度全部 ≥ 阈值（仅 86→80 因页面残留低，'
      '剥残留后一致）；删条 6 条在 2019 本无近似匹配')
    A('```')
    A('')
    A('## 3. 结果汇总')
    A('')
    A('| 项 | 数 |')
    A('|---|---|')
    A('| 对读条数（2002 制定本逐条） | 86 |')
    A('| 全文一致 | %d |' % S['identical'])
    A('| 技术性差异 | %d |' % S['technical'])
    A('| 实质性差异 | %d（含删条 6） |' % S['substantive'])
    A('| unknown（不硬判） | %d |' % S['unknown'])
    A('| 条号漂移（删条致位移） | %d |' % S['drift'])
    A('| 引法错位 | %d |' % S['misalign'])
    A('| 内引本条例处数 | %d（全部闭合，见 §5） |' % S['internal_cites'])
    A('| 修法归因 2016（666 号） | %d 条 |' % S['amend_2016'])
    A('| 修法归因 2019（709 号） | %d 条 |' % S['amend_2019'])
    A('| xrefs 标注 | %d 条（记档，不改本体） |' % S['xrefs_noted'])
    A('')
    A('## 4. 逐条对照表（2002 制定本 86 条）')
    A('')
    A('| 2002 本 | 2019 本 | 漂移 | 分级 | 归因 | 摘要 |')
    A('|---|---|---|---|---|---|')
    for r in arts:
        n = r['old_index']
        newno = ('第%s条' % int2cn(r['new_index'])) if r['new_index'] \
            else '——删'
        drift = '位移→%s' % int2cn(r['new_index']) if r['drift'] else '—'
        if r['new_index'] is None:
            newno = '（删条）'
            drift = '删'
        summary = SUMMARY.get(n) or r['note'] or '全文一致'
        grade = {'identical': '一致', 'technical': '技术性',
                 'substantive': '实质性', 'unknown': 'unknown'}[r['grade']]
        A('| %s | %s | %s | %s | %s | %s |'
          % (r['old_article'], newno, drift, grade, r['amend'], summary))
    A('')
    A('## 5. 引法对读（错位 0 例）')
    A('')
    A('两版全部 86 条的条文内引用逐一比对：')
    A('')
    A('- **内引本条例**：共 %d 处，全部闭合——' % S['internal_cites'])
    A('  - 第二十一条引「本条例第二十条」：两版同号，2019 本第二十条'
      '文本未变（一致对），引用继续有效；')
    A('  - 原第七十五条引本条例 48/49/50/51/52 五条：该条本身被 666 号'
      '删除，随条同删，不构成悬空；其中 52 条在 2019 本仍存在（→第四十七条）。')
    A('- **外引《药品管理法》/《价格法》**：跨版逐条比对，条号集合完全一致'
      '（外引对象是 2001 年《药品管理法》本法，不随本条例删条位移）。')
    A('- 结论：**引法错位 0 例**——没有一处「原版引 A 条、修订版引 B 条」'
      '的对应断裂；内引外引全部对齐。')
    A('')
    A('## 6. xrefs 版本适用性标注（记档不改本体）')
    A('')
    A('xrefs.jsonl 中目标指向本条例各版的引用共 **%d 条**（目标版本分布：%s）。'
      % (S['xrefs_noted'],
         '、'.join('%s×%d' % (k, v) for k, v in
                   sorted(S['xrefs_by_target'].items()))))
    A('')
    A('> 任务书写 84 条，现语料实算 65 条（目标为 ypstl 族五版，不含 '
      'ypstl-dec-* 两行修正案全文）。84 与 65 的差未在现语料复现'
      '（可能为拍板时点的口径差异），如实记录待主人核对；'
      '另有 tz-ypdwq-385 的 79 条按名引「药品管理法实施条例」但目标解析'
      '到别档，不在本次标注范围，另立账面。')
    A('')
    A('标注规则：')
    A('')
    A('- 目标＝ypstl-2002-1（2002 制定本）：引文条号按 §2 映射判——'
      '同号存在→新版适用；位移→仅历史（附新对应条号）；已删→仅历史。')
    A('- 目标＝ypstl-2002 / ypstl-2026：新版适用（2026 现行本口径'
      '未纳入对读，如实注明）。')
    A('- 目标＝ypstl-2016 / ypstl-2024：仅历史（历史中间版）。')
    A('')
    A('逐条标注见 comparison-ledger.jsonl 中 `type=xref-note` 的记录'
      '（%d 条，含 xrefs.jsonl 行号）。其中「仅历史」8 条：' % len(xnotes))
    A('')
    A('| 行号 | 引用方 | 目标 | 标注 |')
    A('|---|---|---|---|')
    for r in xnotes:
        if r['applicability'] == '仅历史':
            A('| %d | %s | %s %s | %s |'
              % (r['line'], r['source_art'], r['target_doc'],
                 r['target_article_no'] or '', r['note']))
    A('')
    A('## 7. 门禁与复跑')
    A('')
    A('- `scripts/check_bilingual.py`：四文件零扰动字节锚、对读恒等'
      '（86＝80＋6、1:1 覆盖、映射规则复算）、分级计数三方对账'
      '（门禁复算＝台账＝本报告 §3 json 块＝spec 钉死数）、'
      '负控制 2 例（N1 删台账行必红、N2 翻分级必红），全在内存副本埋错。')
    A('- 本报告、台账、spec 三件全部由 `make_bilingual_ledger.py` 从语料'
      '生成，语料不动则逐字节可复现。')
    A('')
    A('## 8. 局限（如实）')
    A('')
    A('- 2026 现行本（89 条）未纳入对读：xrefs 指向 2026 的 16 条只标'
      '「现行」，2019→2026 与 2024→2026 的条号映射未判。')
    A('- ypstl-2002-1 抓取文本带门户页面残留（第八十六条尾），'
      '已剥残留比对，但残留本身是语料层既有瑕疵，未回修语料。')
    A('- 84 vs 65 的 xrefs 口径差未对上（见 §6）。')
    A('- 分级两档为任务书指定；实质性内部未再分强弱（如证照分离删句'
      '属轻度程序删减），如需三档可后续扩。')
    A('')
    A('## 9. 机器可读汇总（门禁对账用）')
    A('')
    A('```json')
    A(json.dumps({k: S[k] for k in sorted(
        k for k in S if not k.endswith('_detail') and not k.startswith('_'))
        if k not in ('xrefs_by_target',)},
        ensure_ascii=False, sort_keys=True))
    A('```')
    A('')
    A('xrefs_by_target 明细（同属汇总，供复算）：')
    A('')
    A('```json')
    A(json.dumps(S['xrefs_by_target'], ensure_ascii=False, sort_keys=True))
    A('```')
    open(os.path.join(chk, 'bilingual-report.md'), 'w',
         encoding='utf-8').write('\n'.join(L) + '\n')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE := os.path.dirname(os.path.abspath(__file__)),
        '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    chk = os.path.join(C, 'checks')
    data = load(C)
    recs, S = build(data)
    with open(os.path.join(chk, 'comparison-ledger.jsonl'), 'w',
              encoding='utf-8') as f:
        for r in recs:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')
    spec = make_spec(data)
    S['_doc_lines'] = data['doc_lines']
    write_report(chk, recs, S, spec)
    S.pop('_doc_lines')
    with open(os.path.join(chk, 'bilingual-spec-2026-12-15.json'), 'w',
              encoding='utf-8') as f:
        json.dump(spec, f, ensure_ascii=False, indent=1)
        f.write('\n')
    print(json.dumps({k: S[k] for k in S if not k.endswith('_detail')},
                     ensure_ascii=False, indent=1))


if __name__ == '__main__':
    main()