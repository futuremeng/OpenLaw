#!/usr/bin/env python3
"""药典三缺口取源批（item 178）批量入库构建器。

三缺口 → 本批产出：
  ① 2020 年版正文（GitHub flyrae/PPRC 镜像 docx，OCR 源）→ 4 件
     documents（ydwc-2020-1..4，level 药典）+ articles（卷首/索引 + 品种/
     总论/通则/辅料，S 序，恒等式按 `\\n` 数重钉）；
  ② 2025 年版正文（药典委官方电子稿 2025.chp.org.cn front-api 逐条实采）
     → 4 件 documents（ydwc-2025-1..4）+ articles（全部 6,337 条目录条目，
     含前言/变更名单/索引 48 条辅助条目，如实全收）；
  ③ 颁布/实施/增补本 公告 6 件（2015年第67/105号、2018年第41号、
     2020年第78/80号、2023年第126号）→ 4 件? 6 件 documents
     （tz-ydwc-02..07，level 直属单位文件）+ 各 1 条 S001。

依据引法 → xrefs.jsonl：
  - 品种/总论/辅料 引法 通则/指导原则 四位码（一/二部→四部通则表，
    三部→三部通则表，四部→四部通则表），命中 intra-resolved、
    未命中 intra-dangling（如实）；
  - 2025 成方制剂 引法 药材（名+码双验）；
  - 公告 → 书 引法（78号→2020四部、80号→78号、126号→2020四部、
    105号→67号）与 语料外 引法（67/41号→2015年版，status external）。

待类型化 另册：全部新 articles 逐条登记 checks/typing-untyped-dump-ydwc.jsonl
（沿 item 170 先例），rules.jsonl 零扰动。

用法：
  python3 scripts/build_ydwc_corpus.py --pprc-docx /tmp/yd/pprc/docx \
      --entries /tmp/yd/e2025 --notices /tmp/yd/build/notices \
      [--apply]   # 不带 --apply 只写 /tmp/yd/build/new-*.jsonl 与 stats
"""
import argparse, collections, hashlib, json, os, re, sys, zipfile, html as H

# ---------------------------------------------------------------- 2020 解析
# （与批前探查 parse2020.py 同规则；批后固化于此处，随仓库可复跑）

LATIN = re.compile(
    r"^[A-Z][A-Za-z\u0251\u028c\u029c\u0272\u026f'\u2019\-\.\u0301 ]{2,60}$")
NUM_HEAD = re.compile(r'^\d{4}[^\d\s]{1,2}[^\d]{0,28}$|^\d{4}\s{0,2}\S[^\d]{0,28}$')
STRUCT = {
    '前言': re.compile(r'^前\s*言$'),
    '凡例': re.compile(r'^凡\s*例$'),
    '目次': re.compile(r'^目\s*[次录]$'),
    '通则': re.compile(r'^通\s*则$'),
    '总论': re.compile(r'^总\s*论$'),
    '指导原则': re.compile(r'^指\s*导\s*原\s*则$'),
    '药用辅料': re.compile(r'^药\s*用\s*辅\s*料$'),
    '品种正文': re.compile(r'^品\s*种\s*正\s*文'),
    '索引': re.compile(r'^索\s*引$'),
    '附录': re.compile(r'^附\s*录'),
    '通用技术要求': re.compile(r'^通用技术要求$'),
    '通则和指导原则': re.compile(r'^通\s*则\s*和\s*指\s*导\s*原\s*则$'),
    '制剂通则': re.compile(r'^制\s*剂\s*通\s*则$'),
}


def paras_of(docx_dir, part):
    z = zipfile.ZipFile(os.path.join(docx_dir, '2020年药典%s部.docx' % part))
    xml = z.read('word/document.xml').decode('utf8')
    ps = re.findall(r'<w:p [^>]*>.*?</w:p>|<w:p>.*?</w:p>', xml, re.S)

    def ptext(p):
        return ''.join(re.findall(r'<w:t[^>]*>([^<]*)</w:t>', p))
    return [t for t in (ptext(p) for p in ps) if t.strip()]


def is_latin_head(lines, i):
    t = lines[i]
    if len(t) > 40 or '【' in t or t.endswith('条'):
        return False
    if re.search(r'[。；，、：:？！,;]', t):
        return False
    if not re.match(r'^[\u4e00-\u9fff]', t):
        return False
    cjk = sum(1 for c in t if '\u4e00' <= c <= '\u9fff')
    if cjk < 2 or cjk / len(t) < 0.5:
        return False
    for j in (i + 1, i + 2, i + 3):
        if j >= len(lines):
            return False
        if LATIN.match(lines[j].strip()):
            return True
    return False


def dense_numbered(lines, i):
    n = 0
    for j in range(i + 1, min(i + 7, len(lines))):
        if re.match(r'^\d{4}', lines[j]):
            n += 1
    return n >= 4


def split_part(docx_dir, part):
    lines = paras_of(docx_dir, part)
    n = len(lines)
    struct_hits = {}
    struct_extra = {}
    for i, t in enumerate(lines):
        tt = t.strip()
        if len(tt) <= 12:
            for name, pat in STRUCT.items():
                if pat.match(tt):
                    struct_hits.setdefault(name, []).append(i)
    heads = []
    if part == '三':
        zs = [i for i in struct_hits.get('总论', []) if i > 2000]
        gz = [i for i in struct_hits.get('通则和指导原则', []) if zs and i > zs[-1]]
        zt = zs[-1] if zs else None
        gtz = gz[0] if gz else None
        zl_hits = []
        if zt is not None:
            end0 = gtz if gtz else n
            for i in range(zt + 1, end0):
                t = lines[i].strip()
                if re.match(r'^.{2,22}总论$', t) and len(t) <= 24 \
                        and not re.search(r'\d', t):
                    zl_hits.append((i, t))
        first_zl = zl_hits[0][0] if zl_hits else None
        if zl_hits:
            for i, t in zl_hits:
                heads.append((i, t, 'zonglun'))
        if first_zl is not None:
            lo = first_zl
            while lo < (gtz or n) and not is_latin_head(lines, lo):
                lo += 1
            for i in range(lo, gtz or n):
                if is_latin_head(lines, i):
                    heads.append((i, lines[i].strip(), 'pinzhong'))
        if gtz is not None:
            jz = [i for i in struct_hits.get('制剂通则', []) if i > gtz]
            tz_lo = jz[0] if jz else gtz + 1
            for i in range(tz_lo + 1, n):
                t = lines[i].strip()
                if NUM_HEAD.match(t) and not dense_numbered(lines, i):
                    heads.append((i, re.sub(r'\s+', '', t), 'tongze'))
            for name in ('制剂通则', '指导原则'):
                hits = [i for i in struct_hits.get(name, []) if i > gtz]
                if hits:
                    struct_extra.setdefault(name, []).append(hits[0])
    elif part == '四':
        ts_ = struct_hits.get('通则', [])
        zp_ = struct_hits.get('指导原则', [])
        fz_ = struct_hits.get('药用辅料', [])
        gt = min([x for x in ts_ if x > 100], default=None)
        gp = min([x for x in zp_ if gt and x > gt], default=None)
        ft = min([x for x in fz_ if gp and x > gp], default=None)
        lo = gt if gt else 0
        hi = ft if ft else n
        for i in range(lo, hi):
            t = lines[i].strip()
            if NUM_HEAD.match(t) and not dense_numbered(lines, i):
                heads.append((i, re.sub(r'\s+', '', t), 'tongze'))
        if ft is not None:
            for i in range(ft + 1, n):
                if is_latin_head(lines, i):
                    heads.append((i, lines[i].strip(), 'fuliao'))
    else:
        for i in range(n):
            if is_latin_head(lines, i):
                heads.append((i, lines[i].strip(), 'pinzhong'))
    heads.sort()
    dedup, seen = [], set()
    for i, t, k in heads:
        key = (k, t)
        if key in seen:
            continue
        seen.add(key)
        dedup.append((i, t, k))
    struct_articles = []
    used = {i for i, _, _ in dedup}
    for name in ('前言', '凡例', '目次', '索引', '附录'):
        hits = [i for i in struct_hits.get(name, []) if i not in used]
        if not hits:
            continue
        cands = [i for i in hits
                 if name != '目次' or not dense_numbered(lines, i - 1)]
        if not cands:
            cands = hits
        struct_articles.append((cands[-1], name))
    for name, idxs in struct_extra.items():
        i = idxs[0]
        if i not in used:
            struct_articles.append((i, name))
            used.add(i)
    struct_articles.sort()
    marks = sorted(set([i for i, _, _ in dedup] + [i for i, _ in struct_articles]))
    arts = []
    first = marks[0] if marks else n
    if first > 0:
        arts.append({'title': '版权页·前言·凡例·目次（卷首）', 'kind': 'front',
                     'text': '\n'.join(lines[:first]), 'start': 0, 'end': first})
    for i, name in struct_articles:
        nxt = [m for m in marks if m > i]
        end = nxt[0] if nxt else n
        arts.append({'title': name, 'kind': 'struct',
                     'text': '\n'.join(lines[i:end]), 'start': i, 'end': end})
    for i, t, k in dedup:
        nxt = [m for m in marks if m > i]
        end = nxt[0] if nxt else n
        arts.append({'title': t, 'kind': k, 'text': '\n'.join(lines[i:end]),
                     'start': i, 'end': end})
    arts.sort(key=lambda x: x['start'])
    pos = 0
    for a in arts:
        if a['start'] != pos:
            break
        pos = a['end']
    if pos != n:
        arts.append({'title': '卷尾', 'kind': 'tail',
                     'text': '\n'.join(lines[pos:n]), 'start': pos, 'end': n})
    # 后置过滤：目次/表内假标题 合入前一条目
    keep = []
    for a in arts:
        if a['kind'] in ('front', 'struct', 'tail'):
            keep.append(a)
            continue
        t = a['title']
        page_tail = bool(re.search(r'[^0-9A-Za-z\.\-]\d{1,4}$', t)) \
            and not re.match(r'^\d{4}', t)
        bad = (t.startswith('注：') or t.startswith('曾用名') or page_tail) \
            or ('【' not in a['text'] and a['text'].count('。') < 3)
        if bad and keep:
            p = keep[-1]
            p['text'] = p['text'] + '\n' + a['text']
            p['end'] = a['end']
        else:
            keep.append(a)
    return keep


# ---------------------------------------------------------------- 2025 文本

def html_to_text(h):
    t = re.sub(r'<[^>]+>', '\n', h or '')
    t = H.unescape(t)
    t = t.replace('\u200b', '').replace('\ufeff', '')
    t = re.sub(r'[ \t\u3000]+', ' ', t)
    t = re.sub(r' ?\n ?', '\n', t)
    t = re.sub(r'\n{2,}', '\n', t)
    return t.strip('\n')


# ---------------------------------------------------------------- 组装

KIND_ORDER = {'front': 0, 'struct': 1, 'pinzhong': 2, 'zonglun': 2,
              'tongze': 3, 'fuliao': 2, 'tail': 4}


def make_article(doc_id, order, title, text):
    lines = [ln for ln in text.split('\n') if ln.strip()] or [text]
    m4 = re.match(r'^(\d{4})[\u4e00-\u9fff\uff08( 　]', title or '')
    no = m4.group(1) if m4 and len(title) <= 40 else None
    return {
        'art_id': '%s#S%03d' % (doc_id, order),
        'doc_id': doc_id,
        'article_no': no,
        # 通则/指导原则 四位码条的 art_index 同条 结构 先例取 1 基 条序；
        # 无条号条如实 缺失（结构节 无条号）
        'art_index': order if no else None,
        'order': order,
        'title': title,
        'text': text,
        'paragraphs': [{'p_index': i + 1, 'text': ln}
                       for i, ln in enumerate(lines)],
    }


def sha256_str(s):
    return hashlib.sha256(s.encode('utf-8')).hexdigest()


NOTICE_SPECS = [
    # (file, doc_id, title, issuer, publish_date, effective_date, validity,
    #  version_chain, source_url, retrieval)
    ('a67.txt', 'tz-ydwc-02',
     '国家食品药品监督管理总局关于发布《中华人民共和国药典》（2015年版）的公告'
     '（2015年第67号）',
     '国家食品药品监督管理总局 发布；国家药典委员会 承担',
     '2015-06-05', '2015-12-01', '现行有效',
     '历史锚点（2015年版颁布件；2020/2025年版逐版替代其收载品种）',
     'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypbzhgg/20150605120001459.html',
     '官网页面读取（BrowserOS neo，curl 412 反爬绕行）'),
    ('a105.txt', 'tz-ydwc-03',
     '国家食品药品监督管理总局关于实施《中华人民共和国药典》2015年版有关事宜的'
     '公告（2015年第105号）',
     '国家食品药品监督管理总局 发布；国家药典委员会 承担',
     '2015-07-15', '2015-12-01', '现行有效',
     '历史锚点（2015年版实施件；正文 105 号引法 67 号公告在档）',
     'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypbzhgg/20150715120001988.html',
     '官网页面读取（BrowserOS neo，curl 412 反爬绕行）'),
    ('a41.txt', 'tz-ydwc-04',
     '国家药品监督管理局关于发布实施《中华人民共和国药典》2015年版第一增补本的'
     '公告（2018年第41号）',
     '国家药品监督管理局 发布；国家药典委员会 承担',
     '2018-07-05', '2019-01-01', '现行有效',
     '历史锚点（2015年版第一增补本发布实施件；增补本目录附件未入库）',
     'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20180705173501911.html',
     '官网页面读取（BrowserOS neo，curl 412 反爬绕行）'),
    ('a78.txt', 'tz-ydwc-05',
     '国家药监局 国家卫生健康委关于发布2020年版《中华人民共和国药典》的公告'
     '（2020年第78号）',
     '国家药监局 国家卫生健康委 颁布；国家药典委员会 承担',
     '2020-07-02', '2020-12-30', '现行有效',
     '现行（2020年版颁布件；正文四部已入库 ydwc-2020-1..4；'
     '2025年版自2025-10-01起条件性替代其收载品种）',
     'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20200702151301219.html',
     '官网 curl 实采'),
    ('a80.txt', 'tz-ydwc-06',
     '国家药监局关于实施2020年版《中华人民共和国药典》有关事宜的公告'
     '（2020年第80号）',
     '国家药监局 发布；国家药典委员会 承担',
     '2020-07-03', '2020-12-30', '现行有效',
     '现行（2020年版实施件；引法 78 号公告 tz-ydwc-05 在档）',
     'https://www.gov.cn/zhengce/zhengceku/2020-07/05/content_5524286.htm',
     '中国政府网 curl 实采'),
    ('a126.txt', 'tz-ydwc-07',
     '国家药监局 国家卫生健康委关于发布实施《中华人民共和国药典》（2020年版）'
     '第一增补本的公告（2023年第126号）',
     '国家药监局 国家卫生健康委 发布；国家药典委员会 承担',
     '2023-10-12', '2024-03-12', '现行有效',
     '现行（2020年版第一增补本发布实施件；增补本目录附件未入库）',
     'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypbzhgg/20231012171156191.html',
     '官网页面读取（BrowserOS neo，curl 412 反爬绕行）'),
]

BOOK_TITLES = {
    ('一', 2020): '中华人民共和国药典2020年版 一部（药材和饮片／植物油脂和提取物／成方制剂和单味制剂）',
    ('二', 2020): '中华人民共和国药典2020年版 二部（化学药品）',
    ('三', 2020): '中华人民共和国药典2020年版 三部（生物制品）',
    ('四', 2020): '中华人民共和国药典2020年版 四部（通用技术要求与指导原则／药用辅料）',
}


def build(pprc_docx, entries_dir, notices_dir, out_dir):
    stats = {'gaps': [], 'per_edition': {}}
    new_docs, new_arts, new_xr, untyped = [], [], [], []

    # ---- 2020 年版 四部
    arts2020 = {}
    for part in ('一', '二', '三', '四'):
        arts2020[part] = split_part(pprc_docx, part)
    book2020 = {}
    for part in ('一', '二', '三', '四'):
        doc_id = 'ydwc-2020-%d' % {'一': 1, '二': 2, '三': 3, '四': 4}[part]
        arts = arts2020[part]
        rows = []
        for n, a in enumerate(arts, 1):
            rows.append(make_article(doc_id, n, a['title'], a['text']))
        full = '\n'.join(r['text'] for r in rows)
        doc = {
            'doc_id': doc_id, 'title': BOOK_TITLES[(part, 2020)],
            'doc_no': None, 'level': '药典',
            'issuer': '国家药典委员会 编纂；国家药监局 国家卫生健康委 颁布',
            'publish_date': '2020-07-02', 'effective_date': '2020-12-30',
            'expire_date': None,
            'validity': '部分废止（2025年版自2025-10-01收载品种条件性废止，'
                        '未收载仍执行）',
            'version_chain': '2020年版（前版 2015 已替代；后继 2025 部分替代）',
            'source_url': 'https://github.com/flyrae/PPRC/tree/main/docx',
            'retrieved_at': '2026-12-16',
            'retrieval': 'GitHub flyrae/PPRC 镜像 docx 浅克隆实采 + 本地段落'
                         '解析（OCR 源，字符噪声如实保留）',
            'source_sha256': None, 'note': None,
            'full_text': full,
            'full_text_sha256': sha256_str(full),
            'article_count': None, 'section_count': 0, 'structure': 'section',
            'text_chars': len(full),
        }
        new_docs.append(doc)
        new_arts.extend(rows)
        book2020[part] = doc_id
        kinds = collections.Counter(a['kind'] for a in arts)
        stats['per_edition'].setdefault('2020', {})[part] = {
            'articles': len(rows), 'kinds': dict(kinds),
            'chars': len(full)}
    stats['gaps'].append(
        '2020年版 OCR 镜像源：部分标题字符损坏（如 黄芪→黄茂），品种标题'
        '精确比对受限；未检出的品种/通则随相邻条目正文整段保留（恒等式不破），'
        '标题级缺口见 CORRECTIONS C-028')
    stats['gaps'].append(
        '2020年版第一增补本（2023年第126号）品种正文未入库——PPRC 镜像为'
        '2020 正文本，增补本目录附件（PDF）未采')
    stats['gaps'].append(
        '2015年版正文（五册）无官方电子稿通道可采，仅 颁布/实施/增补本 公告'
        ' 4 件在档——正文缺口如实维持')

    # ---- 2025 年版 四部
    index = json.load(open(os.path.join(entries_dir, 'index.json'),
                           encoding='utf-8'))
    done = set(x.strip() for x in
               open(os.path.join(entries_dir, 'done.txt'), encoding='utf-8')
               if x.strip())
    missing = [e for e in index if str(e['entryId']) not in done]
    if missing:
        print('WARN 2025 缺采 %d 条' % len(missing), file=sys.stderr)
    book2025 = {}
    order2025 = collections.Counter()
    per_book = collections.defaultdict(list)
    for e in index:
        eid = str(e['entryId'])
        if eid not in done:
            continue
        j = json.load(open(os.path.join(entries_dir, 'entries', eid + '.json'),
                           encoding='utf-8'))
        body = html_to_text(j.get('htmlContent') or '')
        title = (e['title'] or '').strip()
        text = title + '\n' + body if body and not body.startswith(title) \
            else body
        if not text.strip():
            text = title
        per_book[e['bookId']].append((e, title, text))
    for book_id in (1, 2, 3, 4):
        part = {1: '一', 2: '二', 3: '三', 4: '四'}[book_id]
        doc_id = 'ydwc-2025-%d' % book_id
        rows = []
        for n, (e, title, text) in enumerate(per_book[book_id], 1):
            rows.append(make_article(doc_id, n, title, text))
        full = '\n'.join(r['text'] for r in rows)
        doc = {
            'doc_id': doc_id,
            'title': '中华人民共和国药典2025年版 %s部' % part,
            'doc_no': None, 'level': '药典',
            'issuer': '国家药典委员会 编纂；国家药监局 国家卫生健康委 颁布',
            'publish_date': '2025-03', 'effective_date': '2025-10-01',
            'expire_date': None, 'validity': '现行有效',
            'version_chain': '2025年版（前版 2020 条件性替代其收载品种）',
            'source_url': 'https://2025.chp.org.cn/front-api/',
            'retrieved_at': '2026-12-16',
            'retrieval': '药典委官方电子稿 front-api 通道逐条实采（curl，'
                         'indexBooks/directoryTree/children/entry 全目录遍历）',
            'source_sha256': None, 'note': None,
            'full_text': full,
            'full_text_sha256': sha256_str(full),
            'article_count': None, 'section_count': 0, 'structure': 'section',
            'text_chars': len(full),
        }
        new_docs.append(doc)
        new_arts.extend(rows)
        book2025[part] = doc_id
        stats['per_edition'].setdefault('2025', {})[part] = {
            'articles': len(rows), 'chars': len(full)}
        order2025[book_id] = len(rows)

    # ---- 公告 6 件
    notice_art = {}
    for (fname, doc_id, title, issuer, pdate, edate, validity, chain,
         url, retrieval) in NOTICE_SPECS:
        body = open(os.path.join(notices_dir, fname), encoding='utf-8').read()
        body = body.strip('\n')
        art = make_article(doc_id, 1, title, body)
        full = body
        doc = {
            'doc_id': doc_id, 'title': title, 'doc_no': None,
            'level': '直属单位文件', 'issuer': issuer,
            'publish_date': pdate, 'effective_date': edate,
            'expire_date': None, 'validity': validity,
            'version_chain': chain, 'source_url': url,
            'retrieved_at': '2026-12-16', 'retrieval': retrieval,
            'source_sha256': None, 'note': None,
            'full_text': full, 'full_text_sha256': sha256_str(full),
            'article_count': None, 'section_count': 0, 'structure': 'section',
            'text_chars': len(full),
        }
        new_docs.append(doc)
        new_arts.append(art)
        notice_art[doc_id] = art
    stats['gaps'].append(
        '公告 附件（2015/2020 目录 doc/docx、增补本目录 pdf、增修订与不再'
        '收载品种目录）未采——附件清单如实记录于各公告正文，目录件缺口在案')

    # ---- xrefs：通则/指导原则 四位码引法
    TONGZE = re.compile(r'[通指][则针]\s*(\d{4})')
    codes = {}   # (edition, part) -> {code: art}
    for edition in ('2020', '2025'):
        codes[(edition, '三')] = {}
        codes[(edition, '四')] = {}

    def collect_codes(book_map, part):
        doc_id = book_map[part]
        table = {}
        for a in new_arts:
            if a['doc_id'] != doc_id:
                continue
            m = re.match(r'^(\d{4})', a.get('title') or '')
            if m and a.get('title'):
                table.setdefault(m.group(1), a)
        return table
    codes[('2020', '三')] = collect_codes(book2020, '三')
    codes[('2020', '四')] = collect_codes(book2020, '四')
    codes[('2025', '三')] = collect_codes(book2025, '三')
    codes[('2025', '四')] = collect_codes(book2025, '四')
    # 一/二部 → 本版四部 通则表
    codes[('2020', '一')] = codes[('2020', '四')]
    codes[('2020', '二')] = codes[('2020', '四')]
    codes[('2025', '一')] = codes[('2025', '四')]
    codes[('2025', '二')] = codes[('2025', '四')]

    doc_part = {}
    for part in ('一', '二', '三', '四'):
        doc_part[book2020[part]] = ('2020', part)
        doc_part[book2025[part]] = ('2025', part)

    xref_dedup = set()

    def add_xref(source_art, source_doc, raw, target_doc, target_art,
                 target_title, status):
        key = (source_art, raw, target_doc)
        if key in xref_dedup:
            return
        xref_dedup.add(key)
        new_xr.append({
            'source_art': source_art, 'source_doc': source_doc,
            'raw': raw, 'target_title': target_title,
            'target_doc': target_doc, 'target_article_no': None,
            'target_art': target_art, 'status': status,
            'target_exists': bool(target_doc and target_art),
        })

    for a in new_arts:
        if a['doc_id'] not in doc_part:
            continue
        edition, part = doc_part[a['doc_id']]
        table = codes[(edition, part)]
        text = a['text']
        for m in TONGZE.finditer(text):
            code = m.group(1)
            raw = re.sub(r'\s+', '', m.group(0))
            tgt = table.get(code)
            if tgt:
                add_xref(a['art_id'], a['doc_id'], raw, tgt['doc_id'],
                         tgt['art_id'], tgt.get('title'), 'intra-resolved')
            else:
                add_xref(a['art_id'], a['doc_id'], raw, None, None, None,
                         'intra-dangling')
    # 2025 成方 引法 药材（名+码双验）
    YAOCAI = re.compile(r'([\u4e00-\u9fff]{2,10})（药材\s*(\d{4})）')
    yd2025_1 = book2025['一']
    yao_titles = {}
    for a in new_arts:
        if a['doc_id'] == yd2025_1 and a.get('title'):
            yao_titles.setdefault(a['title'].strip(), a)
    n_yaocai_hit = n_yaocai_dang = 0
    for a in new_arts:
        if a['doc_id'] != yd2025_1:
            continue
        for m in YAOCAI.finditer(a['text']):
            name, code = m.group(1), m.group(2)
            raw = m.group(0)
            tgt = yao_titles.get(name)
            if tgt:
                add_xref(a['art_id'], a['doc_id'], raw, tgt['doc_id'],
                         tgt['art_id'], tgt.get('title'), 'intra-resolved')
                n_yaocai_hit += 1
            else:
                add_xref(a['art_id'], a['doc_id'], raw, None, None, None,
                         'intra-dangling')
                n_yaocai_dang += 1
    stats['yaocai_xrefs'] = {'hit': n_yaocai_hit, 'dangling': n_yaocai_dang}

    # 公告 → 书 引法
    art78 = notice_art['tz-ydwc-05']
    for part in ('一', '二', '三', '四'):
        add_xref(art78['art_id'], art78['doc_id'],
                     '2020年版《中国药典》目录%s部' % part,
                     book2020[part], book2020[part] + '#S001',
                     BOOK_TITLES[(part, 2020)], 'resolved')
    a80 = notice_art['tz-ydwc-06']
    add_xref(a80['art_id'], a80['doc_id'], '2020年第78号公告',
             'tz-ydwc-05', 'tz-ydwc-05#S001',
             '国家药监局 国家卫生健康委关于发布2020年版《中华人民共和国药典》'
             '的公告（2020年第78号）', 'resolved')
    a126 = notice_art['tz-ydwc-07']
    for part in ('一', '二', '三', '四'):
        add_xref(a126['art_id'], a126['doc_id'],
                 '《中华人民共和国药典》（2020年版）第一增补本',
                 book2020[part], book2020[part] + '#S001',
                 BOOK_TITLES[(part, 2020)], 'resolved')
    a105 = notice_art['tz-ydwc-03']
    add_xref(a105['art_id'], a105['doc_id'], '2015年第67号公告',
             'tz-ydwc-02', 'tz-ydwc-02#S001', NOTICE_SPECS[0][2], 'resolved')
    add_xref(notice_art['tz-ydwc-02']['art_id'], 'tz-ydwc-02',
             '《中国药典》（2015年版）目录', None, None,
             '中华人民共和国药典2015年版（正文不在语料）', 'external')
    add_xref(notice_art['tz-ydwc-04']['art_id'], 'tz-ydwc-04',
             '《中华人民共和国药典》2015年版第一增补本目录', None, None,
             '2015年版第一增补本（正文不在语料）', 'external')

    # 2025 变更/新增/未收载 名单 → 2020 版对应部
    aux_map = {
        '本版药典（一部）新增品种名单': '一',
        '本版药典（一部）未收载2020年版药典（一部）中的品种名单': '一',
        '本版药典（二部）新增品种名单': '二',
        '本版药典（二部）未收载2020年版药典（二部）中的品种名单': '二',
        '本版药典（二部）收载药品名称与2020年版（二部）收载药品名称变更对照': '二',
        '本版药典（三部）新增品种名单': '三',
        '本版药典（三部）未收载2020年版药典（三部）及增补本中的品种名单': '三',
        '本版药典（三部）新增的总论、通则与指导原则名单': '三',
        '本版药典（四部）新增通用技术要求和指导原则名单': '四',
        '本版药典（四部）未收载2020年版药典（四部）指导原则名单': '四',
        '本版药典（四部）与2020年版药典（四部）收载的通用技术要求和指导原则'
        '名称变更对照': '四',
        '本版药典（四部）新增药用辅料品种名单': '四',
    }
    n_aux_x = 0
    for e in index:
        if str(e['entryId']) not in done:
            continue
        dt = e['dirTitle']
        if dt in aux_map:
            part = aux_map[dt]
            arows = [a for a in new_arts
                     if a['doc_id'] == book2025[part]
                     and a.get('title') == (e['title'] or '').strip()]
            if not arows:
                continue
            a = arows[0]
            add_xref(a['art_id'], a['doc_id'], '2020年版（%s部）' % part,
                     book2020[part], book2020[part] + '#S001',
                     BOOK_TITLES[(part, 2020)], 'resolved')
            n_aux_x += 1
    stats['aux_xrefs'] = n_aux_x

    # ---- 待类型化 另册（沿 item 170 先例：art_id + text + 待类型化）
    new_ids = {a['art_id'] for a in new_arts}
    for a in new_arts:
        untyped.append({'art_id': a['art_id'], 'article_no': None,
                        'text': a['text'], 'llm_decision': '待类型化'})

    # ---- 恒等自检
    by_doc = collections.defaultdict(list)
    for a in new_arts:
        by_doc[a['doc_id']].append(a)
    for d in new_docs:
        rows = sorted(by_doc[d['doc_id']], key=lambda x: x['order'])
        assert '\n'.join(r['text'] for r in rows) == d['full_text'], d['doc_id']
        assert len(d['full_text']) == d['text_chars']

    os.makedirs(out_dir, exist_ok=True)
    for name, rows in (('new-documents.jsonl', new_docs),
                       ('new-articles.jsonl', new_arts),
                       ('new-xrefs.jsonl', new_xr),
                       ('new-untyped.jsonl', untyped)):
        with open(os.path.join(out_dir, name), 'w', encoding='utf-8') as f:
            for r in rows:
                f.write(json.dumps(r, ensure_ascii=False) + '\n')
    xr_status = collections.Counter(x['status'] for x in new_xr)
    stats['xrefs_new'] = dict(xr_status)
    stats['xrefs_new_total'] = len(new_xr)
    stats['docs_new'] = len(new_docs)
    stats['articles_new'] = len(new_arts)
    stats['untyped_new'] = len(untyped)
    with open(os.path.join(out_dir, 'stats.json'), 'w',
              encoding='utf-8') as f:
        json.dump(stats, f, ensure_ascii=False, indent=1)
    return stats


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--pprc-docx', required=True)
    ap.add_argument('--entries', required=True)
    ap.add_argument('--notices', required=True)
    ap.add_argument('--out', default='/tmp/yd/build')
    ap.add_argument('--apply', action='store_true')
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(__file__), '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    stats = build(args.pprc_docx, args.entries, args.notices, args.out)
    print(json.dumps(stats, ensure_ascii=False, indent=1))
    if args.apply:
        apply_corpus(args.corpus, args.out)


def apply_corpus(corpus_dir, out_dir):
    C = os.path.abspath(corpus_dir)
    for base, name in (('documents', 'new-documents.jsonl'),
                       ('articles', 'new-articles.jsonl'),
                       ('xrefs', 'new-xrefs.jsonl')):
        p = os.path.join(C, base + '.jsonl')
        with open(p, 'a', encoding='utf-8') as f:
            for l in open(os.path.join(out_dir, name), encoding='utf-8'):
                f.write(l)
    dst = os.path.join(C, 'checks', 'typing-untyped-dump-ydwc.jsonl')
    with open(dst, 'w', encoding='utf-8') as f:
        for l in open(os.path.join(out_dir, 'new-untyped.jsonl'),
                      encoding='utf-8'):
            f.write(l)
    print('applied:', C)


if __name__ == '__main__':
    main()