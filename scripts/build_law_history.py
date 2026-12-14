#!/usr/bin/env python3
"""build_law_history.py — 阶段五修法历史底座（item 112）。

把检查跑在法的历史版本上（predictive power 复算的底座，见
docs/predictive-power.md）：历史版本按现有语料格式建版本记录入库，
条文进同一 articles/xrefs 体系。参照 lexifina/global-law 的「每部修法
一记录、按生效日排序」做法，落地为本仓的版次链（version_of 家族 +
version_no + 生效日 + 修正案来源），provenance 沿用仓内纪律（sha256 钉死）。

本批入库（闭环节，全部本地/官方源，离线可复跑）：
  ypfl-2015  药品管理法 2015 第二次修正本（2015-04-24 ~ 2019-12-01）
  ypstl-2024 药品管理法实施条例 2024 第三次修改本（2025-01-20 ~ 2026-05-15）
  ypsd-2024  《国务院关于修改和废止部分行政法规的决定》（2024-12-06 公布，
             2025-01-20 施行，全文单条通道——修正案来源文，第三次修改依据）
  ypstl-2002 既有行的 expire/validity 按决定文本更正（2026-01-16 → 2025-01-20，
             更正记 CORRECTIONS C-014，不改正文哈希）
  ypmfl-2019 疫苗管理法 2019 制定本 = 家族基线（无后续修正，如实挂账）

缺口（如实挂账，flk 历史文件通道 lsyg 无档 / 部门规章修改决定待 NMPA）：
  ypfl 1984/2001/2013 本文、2013/2015 修正案独立文本；
  ypstl 2002 原本、2016 修订本、2016/2019 修正案独立文本；
  部门规章历次修改决定（药品注册管理办法等）。

用法：python3 scripts/build_law_history.py [--corpus ...] [--dry-run]
退出码 0 = 批次跑完（含挂账清单打印）。幂等：已入库的 doc_id 跳过。
"""
import json
import os
import re
import sys
import io
import zipfile
import hashlib
import argparse
import datetime
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
TODAY = '2026-12-14'

# ---------------------------------------------------------------- 数据目录
def data_dir():
    cand = [os.environ.get('OPENLAW_DATA'),
            os.path.join(HERE, '..', 'data'),
            os.path.expanduser('~/github/futuremeng/OpenLawData')]
    for c in cand:
        if c and os.path.isdir(c):
            return os.path.abspath(c)
    raise SystemExit('OpenLawData 数据目录未找到（设 OPENLAW_DATA 或接线软链接）')

# ---------------------------------------------------------------- docx → 文本
def docx_text(src):
    z = zipfile.ZipFile(io.BytesIO(src) if isinstance(src, (bytes, bytearray)) else open(src, 'rb'))
    xml = z.read('word/document.xml').decode('utf-8')
    paras = re.findall(r'<w:p[ >].*?</w:p>', xml, re.S)
    out = []
    for p in paras:
        t = ''.join(re.findall(r'<w:t[^>]*>([^<]*)</w:t>', p))
        if t.strip():
            out.append(t.strip())
    return '\n'.join(out)

def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()

def sha256_str(s):
    return hashlib.sha256(s.encode('utf-8')).hexdigest()

# ---------------------------------------------------------------- 条/款/目切分
# 与 build_drug_corpus.py 同构（该模块顶层即执行，不可 import，照录核心函数）。
CN = {'零': 0, '一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6,
      '七': 7, '八': 8, '九': 9}
CNW = {'十': 10, '百': 100, '千': 1000}
ART_RE = re.compile(r'第([一二三四五六七八九十百零千]+)条')

def cn2int(s):
    total, num = 0, 0
    for ch in s:
        if ch in CN:
            num = CN[ch]
        elif ch in CNW:
            w = CNW[ch]
            if num == 0:
                num = 1
            if w == 1000:
                total = (total + num) * w
                num = 0
            else:
                total += num * w
                num = 0
    return total + num

def art_index(no):
    m = ART_RE.fullmatch(no) or ART_RE.search(no)
    return cn2int(m.group(1)) if m else None

def split_articles(text):
    text = text.replace('\r', '')
    lines = text.split('\n')
    arts, cur_no, cur = [], None, []
    head = re.compile(r'^\s*(第[一二三四五六七八九十百零千]+条)')
    for ln in lines:
        m = head.match(ln)
        if m:
            if cur_no:
                arts.append((cur_no, '\n'.join(cur).strip()))
            cur_no = m.group(1)
            rest = ln[m.end():].lstrip('\u3000 　')
            cur = [rest] if rest.strip() else []
        elif cur_no:
            cur.append(ln)
    if cur_no:
        arts.append((cur_no, '\n'.join(cur).strip()))
    return arts

ITEM_LINE = re.compile(r'^[（(][一二三四五六七八九十]{1,3}[）)]|^[0-9]{1,2}[.、．]')
ITEM_MARK = re.compile(r'[（(][一二三四五六七八九十]{1,3}[）)]|(?:(?:^|\n)[0-9]{1,2}[.、．])')

def split_paragraphs(body):
    paras = []
    for ln in body.split('\n'):
        s = ln.strip(' \u3000\t')
        if not s:
            continue
        if paras and ITEM_LINE.match(s):
            paras[-1] = paras[-1] + '\n' + s
        else:
            paras.append(s)
    return paras

def split_items(para):
    marks = list(ITEM_MARK.finditer(para))
    real = [m for m in marks if para[max(0, m.start() - 1):m.start()] != '第']
    if len(real) < 2:
        return None
    items = []
    for i, m in enumerate(real):
        start = m.start()
        end = real[i + 1].start() if i + 1 < len(real) else len(para)
        seg = para[start:end].strip(' \u3000\t')
        mk = m.group(0).strip(' \u3000\t')
        items.append({'item_no': mk, 'item_index': len(items) + 1,
                      'text': seg[len(mk):].strip(' \u3000\t')})
    return items or None

def build_articles(doc_id, text):
    arts = split_articles(text)
    out = []
    seen = {}
    for i, (no, body) in enumerate(arts, 1):
        idx = art_index(no)
        k = seen.get(no, 0) + 1
        seen[no] = k
        a_id = '%s#A%03d' % (doc_id, idx if idx else i) + ('.%d' % k if k > 1 else '')
        paras = split_paragraphs(body)
        pobjs = []
        for pi, ptext in enumerate(paras, 1):
            items = split_items(ptext)
            pobjs.append({'p_index': pi, 'text': ptext,
                          **({'items': items} if items else {})})
        out.append({'art_id': a_id, 'doc_id': doc_id, 'article_no': no,
                    'art_index': idx, 'order': i, 'text': body,
                    'paragraphs': pobjs})
    return out

# ---------------------------------------------------------------- 修正案来源台账
# 修正案来源照录各版本文本「题注」与官方决定文本（不凭记忆补文号）。
FAMILIES = {
    '中华人民共和国药品管理法': {
        'versions': [
            {'doc_id': 'ypfl-2015', 'version_no': '2015-04-24',
             'effective_date': '2015-04-24', 'expire_date': '2019-12-01',
             'stage': '第二次修正', 'in_corpus': 'new'},
            {'doc_id': 'ypfl-2019', 'version_no': '2019-08-26',
             'effective_date': '2019-12-01', 'expire_date': None,
             'stage': '修订（现行）', 'in_corpus': 'existing'},
        ],
        'gaps': [
            '1984 制定本 / 2001 修订本 / 2013 第一次修正本：flk 历史文件通道（lsyg）无档，'
            '待 gov.cn 历史库或下一轮 neo 取证',
            '2013《关于修改〈中华人民共和国海洋环境保护法〉等七部法律的决定》、'
            '2015《关于修改〈中华人民共和国药品管理法〉的决定》独立文本：flk 无单件档',
        ],
    },
    '中华人民共和国疫苗管理法': {
        'versions': [
            {'doc_id': 'ypmfl-2019', 'version_no': '2019-06-29',
             'effective_date': '2019-12-01', 'expire_date': None,
             'stage': '制定（现行）', 'in_corpus': 'existing'},
        ],
        'gaps': [
            '截至 2026-12-14 flk 在档唯 2019 制定本（sxx=3 现行有效），无后续修正——'
            'predictive power 复算按基线报「无后续修正」',
        ],
    },
    '中华人民共和国药品管理法实施条例': {
        'versions': [
            {'doc_id': 'ypstl-2002', 'version_no': '2019-03-02',
             'effective_date': '2019-03-02', 'expire_date': '2025-01-20',
             'stage': '第二次修改（doc_id 沿用制定年码，文为 2019-03-02 修改本，见 C-014）',
             'in_corpus': 'existing'},
            {'doc_id': 'ypstl-2024', 'version_no': '2024-12-06',
             'effective_date': '2025-01-20', 'expire_date': '2026-05-15',
             'stage': '第三次修改', 'in_corpus': 'new'},
            {'doc_id': 'ypstl-2026', 'version_no': '2026-01-16',
             'effective_date': '2026-05-15', 'expire_date': None,
             'stage': '修订（现行）', 'in_corpus': 'existing'},
        ],
        'gaps': [
            '2002 制定本 / 2016 第一次修订本：flk lsyg 无档（flk 行政法规历史文件仅收 2019 起）',
            '2016/2019《国务院关于修改部分行政法规的决定》独立文本：flk 无单件档'
            '（2024 决定已采，见 ypsd-2024）',
        ],
    },
}

# 修改决定：目标法 = 公布日前最近生效的在效版本（lexifina on_date 语义）。
AMENDMENT_DECISIONS = {
    'ypsd-2024': {
        'title': '国务院关于修改和废止部分行政法规的决定',
        'doc_no': '国务院令（2024-12-06 公布）',
        'level': '行政法规',
        'issuer': '国务院',
        'publish_date': '2024-12-06',
        'effective_date': '2025-01-20',   # 决定本文自述「本决定自2025年1月20日起施行」
        'bbbs': 'fa41bb10583c44488b6f4bbe75f4f179',
        'amends': ['中华人民共和国药品管理法实施条例'],
    },
}

# ---------------------------------------------------------------- flk 下载
FLK = 'https://flk.npc.gov.cn'
H = {'User-Agent': 'Mozilla/5.0', 'Referer': FLK + '/'}

def flk_download_docx(bbbs, cache_path):
    """flk 官方 docx 下载（C-002/C-012 已探明通道：download/pc 返回 OSS 直链）。"""
    if os.path.exists(cache_path) and os.path.getsize(cache_path) > 1024:
        return open(cache_path, 'rb').read()
    req = urllib.request.Request(
        FLK + '/law-search/download/pc?format=docx&bbbs=' + bbbs, headers=H)
    meta = json.loads(urllib.request.urlopen(req, timeout=30).read().decode('utf-8'))
    url = meta['data']['url']
    req2 = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
    data = urllib.request.urlopen(req2, timeout=30).read()
    os.makedirs(os.path.dirname(cache_path), exist_ok=True)
    open(cache_path, 'wb').write(data)
    return data

# ---------------------------------------------------------------- 版次记录字段
def history_fields(doc_id, title, family, stage, publish, effective, expire,
                   validity, amendment, baseline=False):
    f = {
        'version_of': family,
        'version_no': publish,
        'version_kind': 'baseline' if baseline else 'history',
        'version_stage': stage,
    }
    if amendment:
        f['amendment'] = amendment
    return f

# ---------------------------------------------------------------- xref 抽取
# 与 build_drug_corpus 同族口径的精简版：历史版本文档的 本法/ named 法规引用。
# 目标版本解析 = 版次链在效版本（on_date 语义：源文生效日 ≤/＜ 目标生效日的
# 最近一版）；查无其文如实 intra-dangling / external。
NAMED_LAWS = ['中华人民共和国药品管理法', '药品管理法',
              '中华人民共和国疫苗管理法', '疫苗管理法',
              '中华人民共和国药品管理法实施条例', '药品管理法实施条例',
              '中华人民共和国医疗器械监督管理条例', '医疗器械监督管理条例',
              '中华人民共和国麻醉药品和精神药品管理条例', '麻醉药品和精神药品管理条例',
              '中华人民共和国化妆品监督管理条例', '化妆品监督管理条例']
NAMED_ART = re.compile(
    r'(?:中华人民共和国)?(药品管理法|疫苗管理法|药品管理法实施条例|'
    r'医疗器械监督管理条例|麻醉药品和精神药品管理条例|化妆品监督管理条例)'
    r'((?:第[一二三四五六七八九十百零千]+条)(?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
THISLAW = re.compile(
    r'(?:本办法|该办法|本条例|该条例|本法|该法)'
    r'((?:第[一二三四五六七八九十百零千]+条)(?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
BRACKET_ART = re.compile(
    r'《([^《》]{2,40})》\s*(第[一二三四五六七八九十百零千]+条)'
    r'((?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
ARTS_IN = re.compile(r'第[一二三四五六七八九十百零千]+条')

def pick_in_force(all_docs, family_title, as_of, strict=False):
    """版次链在效版本：同 version_of（或同名）家族中 effective_date 最近且 ≤ as_of
    （strict=True 时 < as_of，用于修改决定——其修的是公布日前的文本）。"""
    cands = []
    for d in all_docs:
        fam = d.get('version_of') or d['title']
        if fam != family_title:
            continue
        eff = d.get('effective_date')
        if not eff:
            continue
        ok = eff < as_of if strict else eff <= as_of
        if ok:
            cands.append((eff, d['doc_id']))
    if not cands:
        return None
    return sorted(cands)[-1][1]

def extract_xrefs(new_arts, all_docs):
    xrefs, seen = [], set()
    doc_by_id = {d['doc_id']: d for d in all_docs}
    title_map = {}
    def norm(t):
        t = re.sub(r'[（(][^）)]*[）)]', '', t)
        return t.replace('中华人民共和国', '').replace('《', '').replace('》', '').strip()
    for d in all_docs:
        title_map.setdefault(norm(d['title']), set()).add(d['doc_id'])
    for a in new_arts:
        doc = doc_by_id[a['doc_id']]
        as_of = doc['effective_date']
        strict = a['doc_id'] in AMENDMENT_DECISIONS
        text = a['text']
        own = {x['article_no'] for x in new_arts if x['doc_id'] == a['doc_id'] and x['article_no']}
        # 全语料条文索引（含既有文档）——目标条文存在性判定
        all_art_nos = {}
        for x in new_arts:
            pass  # 占位：既有文档条文在 main() 里并入 all_art_index
        for pat, kind in ((NAMED_ART, 'named'), (THISLAW, 'thislaw'), (BRACKET_ART, 'bracket')):
            for m in pat.finditer(text):
                if kind == 'named':
                    name = norm('中华人民共和国' + m.group(1)) if not m.group(1).endswith('条例') and '管理法' in m.group(1) and '实施条例' not in m.group(1) else m.group(1)
                    refs = ARTS_IN.findall(m.group(2))
                    fam = None
                    for cand in NAMED_LAWS:
                        if norm(cand) == norm(m.group(1)):
                            fam = cand.replace('中华人民共和国', '')
                            break
                    fam = fam or m.group(1)
                    target = pick_in_force(all_docs, '中华人民共和国' + fam, as_of, strict)
                    if target is None:
                        target = pick_in_force(all_docs, fam, as_of, strict)
                elif kind == 'thislaw':
                    refs = ARTS_IN.findall(m.group(1))
                    target = a['doc_id']
                    if a.get('article_no') == '全文':
                        # 决定类全文单条：附件引文里的 本条例/本办法 指向被修改法——
                        # 后缀定向回看：本条例→最近《…条例》、本办法→最近《…办法/规定/细则》
                        suft = {'本条例': '条例', '该条例': '条例', '本办法': '办法',
                                '该办法': '办法', '本法': '法', '该法': '法'}
                        pref = m.group(0).split('第')[0]
                        suf = suft.get(pref, '')
                        win = text[:m.start()]
                        bm = None
                        pat_x = re.compile(r'《([^《》]{2,40}' + re.escape(suf) + r')》') if suf else None
                        if pat_x:
                            for mm in pat_x.finditer(win):
                                bm = mm
                        if bm:
                            tname = norm(bm.group(1))
                            hits = title_map.get(tname)
                            target = None
                            if hits:
                                fam_title = next((d['title'] for d in all_docs
                                                   if d['doc_id'] in hits), None)
                                target = pick_in_force(all_docs, fam_title or tname,
                                                       as_of, strict) or sorted(hits)[0]
                                if target and target != a['doc_id']:
                                    ex = ALL_ART_INDEX.get((target, refs[0] if refs else None), False)
                                    st2 = 'resolved-alias' if ex else 'external'
                                    key = (a['art_id'], 'thislaw-backscan', refs[0] if refs else '?')
                                    if key not in seen and refs:
                                        seen.add(key)
                                        xrefs.append({'source_art': a['art_id'],
                                                      'source_doc': a['doc_id'],
                                                      'raw': m.group(0),
                                                      'target_title': bm.group(1),
                                                      'target_doc': target,
                                                      'target_article_no': refs[0],
                                                      'status': st2, 'target_exists': ex,
                                                      'attrib': 'phase5-history-backscan'})
                                    continue
                                if not target:
                                    # 被修法不在语料：external-named 如实挂名
                                    key = (a['art_id'], 'thislaw-backscan', refs[0] if refs else '?')
                                    if key not in seen and refs:
                                        seen.add(key)
                                        xrefs.append({'source_art': a['art_id'],
                                                      'source_doc': a['doc_id'],
                                                      'raw': m.group(0),
                                                      'target_title': bm.group(1),
                                                      'target_doc': None,
                                                      'target_article_no': refs[0],
                                                      'status': 'external-named',
                                                      'target_exists': None,
                                                      'attrib': 'phase5-history-backscan'})
                                    continue
                else:
                    tname = norm(m.group(1))
                    refs = [m.group(2)] + ARTS_IN.findall(m.group(3) or '')
                    hits = title_map.get(tname)
                    target = None
                    if hits:
                        # 多版本同题（如实施条例三版）走版次链
                        if len(hits) > 1:
                            target = pick_in_force(all_docs,
                                                   next(d['title'] for d in all_docs if d['doc_id'] in hits),
                                                   as_of, strict)
                        else:
                            target = sorted(hits)[0]
                for tno in refs:
                    key = (a['art_id'], kind, tno)
                    if key in seen:
                        continue
                    seen.add(key)
                    if target == a['doc_id']:
                        st = 'intra-resolved' if tno in own else 'intra-dangling'
                        te = tno in own if tno in own else False
                    elif target:
                        exists = ALL_ART_INDEX.get((target, tno), False)
                        st = 'resolved-alias' if exists else 'external'
                        te = exists
                    else:
                        st, te = 'external-named', None
                        target = None
                    xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'],
                                  'raw': m.group(0), 'target_title': None,
                                  'target_doc': target, 'target_article_no': tno,
                                  'status': st, 'target_exists': te,
                                  'attrib': 'phase5-history'})
    return xrefs

ALL_ART_INDEX = {}  # (doc_id, article_no) -> True（main() 填充）

# ---------------------------------------------------------------- main
def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    ap.add_argument('--no-fetch', action='store_true', help='跳过联网（ypsd-2024 用本地缓存）')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    D = data_dir()
    docx_dir = os.path.join(D, 'docx')

    docs = [json.loads(l) for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    xrefs = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    doc_ids = {d['doc_id'] for d in docs}
    report = []

    # ---- 新历史版本文档（本地 docx 存量） ----
    local_sources = [
        {
            'doc_id': 'ypfl-2015',
            'source_file': 'docx/flk_e8737680fab6_20150424.docx',
            'source_url': 'https://flk.npc.gov.cn/detail2.html?bbbs=2c909fdd678bf17901678bf7d26b0825',
            'family': '中华人民共和国药品管理法',
            'title': '中华人民共和国药品管理法',
            'level': '法律', 'issuer': '全国人民代表大会常务委员会',
            'publish_date': '2015-04-24', 'effective_date': '2015-04-24',
            'expire_date': '2019-12-01',
            'validity': '已修改（2019-12-01 修订版施行）',
            'stage': '第二次修正',
            'amendment': {
                'seq': '第二次修正',
                'name': '《关于修改〈中华人民共和国药品管理法〉的决定》',
                'adopted': '2015-04-24', 'effective': '2015-04-24',
                'basis': 'flk 2015 修正本（第二次修正）题注照录；'
                         '文号从缺——修正案独立文本 flk 无单件档（挂账）',
            },
            'doc_no': None,
        },
        {
            'doc_id': 'ypstl-2024',
            'source_file': 'docx/flk_be36947e4530_20241206.docx',
            'source_url': 'https://flk.npc.gov.cn/detail2.html?bbbs=ff8081819c230ff2019c2d0fcea9644a',
            'family': '中华人民共和国药品管理法实施条例',
            'title': '中华人民共和国药品管理法实施条例',
            'level': '行政法规', 'issuer': '国务院',
            'publish_date': '2024-12-06', 'effective_date': '2025-01-20',
            'expire_date': '2026-05-15',
            'validity': '已修改（2026-05-15 修订版施行）',
            'stage': '第三次修改',
            'amendment': {
                'seq': '第三次修改',
                'name': '《国务院关于修改和废止部分行政法规的决定》',
                'adopted': '2024-12-06', 'effective': '2025-01-20',
                'source_doc': 'ypsd-2024',
                'basis': '决定本文自述施行日 2025-01-20；条例修改条款见附件1 第十五条',
            },
            'doc_no': '国务院令（2024-12-06 公布，2025-01-20 施行）',
        },
    ]

    new_docs, new_arts = [], []
    for src in local_sources:
        if src['doc_id'] in doc_ids:
            report.append('%s 已在库，跳过' % src['doc_id'])
            continue
        path = os.path.join(D, src['source_file'])
        raw = open(path, 'rb').read()
        text = docx_text(raw)
        arts_new = build_articles(src['doc_id'], text)
        assert len(arts_new) >= 10, '%s 切条失败（%d 条）' % (src['doc_id'], len(arts_new))
        row = {
            'doc_id': src['doc_id'], 'title': src['title'], 'doc_no': src['doc_no'],
            'level': src['level'], 'issuer': src['issuer'],
            'publish_date': src['publish_date'], 'effective_date': src['effective_date'],
            'expire_date': src['expire_date'], 'validity': src['validity'],
            'source_url': src['source_url'], 'retrieved_at': TODAY,
            'retrieval': 'flk.npc.gov.cn 批量下载 docx 存量（历史文件通道，'
                         '本地 OpenLawData/docx/）；阶段五修法历史底座复核',
            'source_sha256': sha256_bytes(raw),
            'source_file': src['source_file'], 'openlaw_law_id': None,
            'full_text': text, 'full_text_sha256': sha256_str(text),
            'article_count': len(arts_new), 'text_chars': len(text),
        }
        row.update(history_fields(src['doc_id'], src['title'], src['family'],
                                  src['stage'], src['publish_date'],
                                  src['effective_date'], src['expire_date'],
                                  src['validity'], src['amendment']))
        new_docs.append(row)
        new_arts.extend(arts_new)
        report.append('%s 入库：%d 条 / %d 字' % (src['doc_id'], len(arts_new), len(text)))

    # ---- 修正案来源文：ypsd-2024（flk 官方 docx，全文单条通道） ----
    dec = AMENDMENT_DECISIONS['ypsd-2024']
    if dec['title'] not in {d['title'] for d in new_docs} and 'ypsd-2024' not in doc_ids:
        cache = '/tmp/ypsd2024.docx'
        if args.no_fetch and not os.path.exists(cache):
            report.append('ypsd-2024 无本地缓存且 --no-fetch，挂账')
        else:
            raw = flk_download_docx(dec['bbbs'], cache)
            dest = os.path.join(docx_dir, 'flk_fa41bb10583c_20241206.docx')
            if not os.path.exists(dest):
                open(dest, 'wb').write(raw)   # 留证只追加：新文件落数据目录
            text = docx_text(raw)
            art = {'art_id': 'ypsd-2024#A001', 'doc_id': 'ypsd-2024',
                   'article_no': '全文', 'art_index': None, 'order': 1,
                   'text': text,
                   'paragraphs': [{'p_index': 1, 'text': text}],
                   'note': 'whole——决定类全文单条通道（同主库 whole-text 先例）'}
            row = {
                'doc_id': 'ypsd-2024', 'title': '国务院关于修改和废止部分行政法规的决定',
                'doc_no': dec['doc_no'], 'level': dec['level'], 'issuer': dec['issuer'],
                'publish_date': dec['publish_date'], 'effective_date': dec['effective_date'],
                'expire_date': None, 'validity': '现行有效',
                'source_url': 'https://flk.npc.gov.cn/detail2.html?bbbs=' + dec['bbbs'],
                'retrieved_at': TODAY,
                'retrieval': 'flk.npc.gov.cn 检索 API → download/pc 官方 docx'
                             '（C-012 同通道）；修正案来源文，全文单条',
                'source_sha256': sha256_bytes(raw),
                'source_file': 'docx/flk_fa41bb10583c_20241206.docx',
                'openlaw_law_id': None,
                'full_text': text, 'full_text_sha256': sha256_str(text),
                'article_count': 1, 'text_chars': len(text),
                'structure': 'whole',
            }
            row.update(history_fields('ypsd-2024', dec['title'],
                                      '国务院关于修改和废止部分行政法规的决定（2024）',
                                      '第三次修改依据', dec['publish_date'],
                                      dec['effective_date'], None, '现行有效',
                                      {'seq': '第三次修改依据',
                                       'name': '本决定附件1 第十五条（药品管理法实施条例）',
                                       'adopted': dec['publish_date'],
                                       'effective': dec['effective_date'],
                                       'basis': '决定本文自述「本决定自2025年1月20日起施行」'}))
            row['amends'] = dec['amends']
            new_docs.append(row)
            new_arts.append(art)
            report.append('ypsd-2024 入库：全文单条 / %d 字' % len(text))

    # ---- 既有行更正：ypstl-2002 expire/validity（C-014） ----
    fixed = 0
    for d in docs:
        if d['doc_id'] == 'ypstl-2002' and d.get('expire_date') != '2025-01-20':
            d['expire_date'] = '2025-01-20'
            d['validity'] = '已修改（2025-01-20 第三次修改决定施行）'
            fixed += 1
            report.append('ypstl-2002 expire/validity 更正为 2025-01-20（C-014）')
        # 既有版次行挂版次记录字段（加法式，不动既有必填字段）
        if d['doc_id'] in ('ypfl-2019', 'ypmfl-2019', 'ypstl-2026', 'ypstl-2002') \
                and 'version_of' not in d:
            fam = next((f for f, meta in FAMILIES.items()
                        if any(v['doc_id'] == d['doc_id'] for v in meta['versions'])), None)
            if fam:
                meta_v = next(v for v in FAMILIES[fam]['versions'] if v['doc_id'] == d['doc_id'])
                d['version_of'] = fam
                d['version_no'] = meta_v['version_no']
                d['version_kind'] = 'baseline' if meta_v['stage'].startswith('制定') else 'history'
                d['version_stage'] = meta_v['stage']

    if args.dry_run:
        print('dry-run：新增文档 %d / 新增条文 %d' % (len(new_docs), len(new_arts)))
        for r in report:
            print(' ', r)
        return

    # ---- xref 抽取（阶段五版本文档全量重建，幂等） ----
    all_docs = docs + new_docs
    PHASE5_IDS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
    ALL_ART_INDEX.clear()
    for a in arts + new_arts:
        if a.get('article_no'):
            ALL_ART_INDEX[(a['doc_id'], a['article_no'])] = True
    p5_docs = {d['doc_id'] for d in all_docs} & set(PHASE5_IDS)
    p5_arts = [a for a in arts if a['doc_id'] in p5_docs] + new_arts
    seen_ids = {a['art_id'] for a in p5_arts}
    p5_arts = [a for a in arts if a['doc_id'] in p5_docs]
    # 已入库的版本文档条文以文件为准（重跑幂等）
    if any(a['doc_id'] in p5_docs for a in new_arts):
        file_art_ids = {a['art_id'] for a in arts}
        p5_arts = [a for a in arts if a['doc_id'] in p5_docs]
    new_xrefs = extract_xrefs(p5_arts, all_docs)
    xrefs = [x for x in xrefs if x['source_doc'] not in p5_docs] + new_xrefs
    report.append('版本文档 xrefs 重建 %d 处（含既有批）' % len(new_xrefs))

    # ---- 落盘 ----
    with open(os.path.join(C, 'documents.jsonl'), 'a', encoding='utf-8') as fh:
        for d in new_docs:
            fh.write(json.dumps(d, ensure_ascii=False) + '\n')
    with open(os.path.join(C, 'articles.jsonl'), 'a', encoding='utf-8') as fh:
        for a in new_arts:
            fh.write(json.dumps(a, ensure_ascii=False) + '\n')
    # xrefs 重建段：全量重写（旧批过滤后 + 新版本文档批）
    tmpx = os.path.join(C, 'xrefs.jsonl.tmp')
    with open(tmpx, 'w', encoding='utf-8') as fh:
        for x in xrefs:
            fh.write(json.dumps(x, ensure_ascii=False) + '\n')
    os.replace(tmpx, os.path.join(C, 'xrefs.jsonl'))
    # ypstl-2002 行内更正：重写该文件（更正只动元数据字段）
    if fixed:
        tmp = os.path.join(C, 'documents.jsonl.tmp')
        with open(tmp, 'w', encoding='utf-8') as fh:
            for d in all_docs[:len(docs)]:
                fh.write(json.dumps(d, ensure_ascii=False) + '\n')
        # 注：new_docs 已 append 过——此处按「既有行在前、新行在后」重排写全量
        with open(tmp, 'a', encoding='utf-8') as fh:
            for d in new_docs:
                fh.write(json.dumps(d, ensure_ascii=False) + '\n')
        os.replace(tmp, os.path.join(C, 'documents.jsonl'))

    # ---- manifest 更新 ----
    man = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    for name in ('documents.jsonl', 'articles.jsonl', 'xrefs.jsonl'):
        p = os.path.join(C, name)
        raw_b = open(p, 'rb').read()
        n = sum(1 for _ in open(p, encoding='utf-8'))
        man['files'][name] = {'sha256': sha256_bytes(raw_b), 'bytes': len(raw_b), 'records': n}
    man['version'] = '3'
    man['phase'] = 5
    man['generated_at'] = datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
    man['counts']['documents'] = len(all_docs)
    man['counts']['articles'] = len(arts) + len(new_arts)
    man['counts']['xrefs'] = len(xrefs)
    lv = {}
    for d in all_docs:
        lv[d['level']] = lv.get(d['level'], 0) + 1
    man['counts']['levels'] = lv
    man['history'] = {
        'as_of': TODAY,
        'item': 112,
        'method': 'lexifina/global-law 版次链本地化：每修法一版本记录，'
                  'doc_id+version_no+生效日+修正案来源，provenance sha256 钉死',
        'amendment_sources': [d['doc_id'] for d in new_docs
                              if d.get('structure') == 'whole'] or ['ypsd-2024'],
        'families': {k: {'versions': [
            {kk: vv for kk, vv in v.items()} for v in meta['versions']],
            'gaps': meta['gaps']} for k, meta in FAMILIES.items()},
        'gaps_note': '缺口与待圈范围见 docs/predictive-power.md 第四节与 '
                     'checks/predictive-power-report.md',
    }
    json.dump(man, open(os.path.join(C, 'manifest.json'), 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    # ---- formalisation.json 挂 history 源（现有 sources 不动） ----
    form = json.load(open(os.path.join(os.path.abspath(os.path.join(HERE, '..')),
                                       'formalisation.json'), encoding='utf-8'))
    hist_sources = []
    for d in all_docs:
        if d['doc_id'] in ('ypfl-2015', 'ypstl-2024', 'ypsd-2024'):
            hist_sources.append({'url': d['source_url'], 'retrieved': TODAY,
                                 'sha256': d['source_sha256']})
    form['history'] = {
        'as_of': TODAY,
        'item': 112,
        'method': '修法历史底座：历史版本条文进同一 articles/xrefs 体系，'
                  'predictive power 复算方法见 docs/predictive-power.md',
        'sources': hist_sources,
        'gaps': 'ypfl 1984/2001/2013 本文与 2013/2015 修正案独立文本、'
                'ypstl 2002 原本与 2016 修订本及 2016/2019 修正案文本、'
                '部门规章历次修改决定——flk 无档/待 NMPA，如实挂账',
    }
    json.dump(form, open(os.path.join(os.path.abspath(os.path.join(HERE, '..')),
                                      'formalisation.json'), 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('OK 修法历史底座：新增文档 %d / 条文 %d / xrefs %d；更正 %d 处' %
          (len(new_docs), len(new_arts), len(new_xrefs), fixed))

if __name__ == '__main__':
    main()