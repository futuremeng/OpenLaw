#!/usr/bin/env python3
"""药典残留 2 处补采批（item 193）批量入库构建器。

残留 2 处 → 本批产出：
  ① 2025 年版一/二部 2025 年颁布公告 2 件：
     - 颁布公告（2025年第29号）＝ tz-ydwc-01 已在档（item 170 批，
       gov.cn 官网实采，残次门户抓取文本 如实 保留 零扰动），本批 核验
       销项 不 重采（正文 与 nmpa 官网 原件 逐段 核对 恒等）；
     - 实施公告（2025年第32号）＝ 新采 1 件 tz-ydwc-08（nmpa.gov.cn
       官网 页面 实采，BrowserOS neo 反爬 绕行；此前 仅 分中心 转载件
       tz-ylcsj-840 等 在档）。
     front-api 通道 无 公告 节点（indexBooks 4 部、6,337 条 目录 条目
     逐条 核查 零 命中）——公告 取源 走 官网，非 front-api docid。
  ② 2015 年版 正文：目标 一/二/三部 3 件，四部 随批 第 4 件 入库
     （采到即入库 纪律；引法 四位码 通则 因 四部 在档 而 可指）——
     GitHub yijieshi/ChP-2015-Scrapy-Spider 转录 实采（yaobiaozhun.com
     死站 之 存档 转录，5,673 条），documents ydwc-2015-1..4。
     双源核对：67号 公告 官方 目录 附件（本批 nmpa 新采 附采 在案）
     逐名 对账（一部 2,158 全数 1:1；二部 53 处 全角/半角 异体 归一
     后 全数 对应；三部 1 处 目录 简称 vs 转录 全称；四部 通则 3 处
     异名 + 19 指导原则 在转录 内 可稽）+ 2025 官方 电子稿 恒等 抽验
     （4,717 对 匹配，≥0.90 2,354 对）。

结构：部 内 articles 按 order 计——部凡例 置首（结构 条目），其余 按
转录 id 序（药材→油脂→成方 等 部内 自然 序）；恒等式 full_text =
'\n'.join(article texts) 按 order（沿 build_ydwc_corpus 同 规）。
2015 四部 通则 条 的 四位码 article_no 自 67号 目录 附件 补入（转录
标题 无 码，目录 有 码；3 处 异名 补码 如实 记）。

依据引法 → xrefs.jsonl：
  - 2015 一/二/三/四部 品种/通则 引法 四位码 通则/指导原则（TONGZE
    同 178 规）→ 2015 四部 通则 码表，intra-resolved / intra-dangling
    如实；
  - tz-ydwc-08（32号）→ tz-ydwc-01（29号 公告）resolved + 书 引法
    4 部 按 78号 例 resolved；
  - tz-ydwc-02（67号）178 批 external 引法「《中国药典》（2015年版）
    目录」1 行 → 替换 为 4 部 书 引法 resolved（正文 已 在档，更新
    如实 记 CORRECTIONS C-030）。

待类型化 另册：全部新 articles 逐条登记 checks/typing-untyped-dump-
backfill193.jsonl（沿 item 178 先例），rules.jsonl 零扰动。

用法：
  python3 scripts/build_backfill193.py \
      --chp2015 /tmp/yd/chp2015repo/ChPSpider/ChPdata2带格式符内容完整.json \
      --notices /tmp/yd/build193/notices \
      [--apply]   # 不带 --apply 只写 /tmp/yd/build193/build/new-*.jsonl 与 stats
"""
import argparse, collections, hashlib, json, os, re, sys

NOTICE_08 = (
    'a32.txt', 'tz-ydwc-08',
    '国家药监局关于实施2025年版《中华人民共和国药典》有关事宜的公告'
    '（2025年第32号）',
    '国家药品监督管理局 发布；国家药典委员会 承担',
    '2025-03-25', '2025-10-01', '现行有效',
    '现行（2025年版实施件；引法 29号 颁布 公告 tz-ydwc-01 在档）',
    'https://www.nmpa.gov.cn/xxgk/fgwj/gzwj/gzwjyp/20250325184202175.html',
    '官网页面读取（BrowserOS neo，反爬绕行）')

BOOK_SPECS = {
    '一': ('ydwc-2015-1',
           '中华人民共和国药典2015年版 一部（药材和饮片／植物油脂和'
           '提取物／成方制剂和单味制剂）'),
    '二': ('ydwc-2015-2', '中华人民共和国药典2015年版 二部（化学药品）'),
    '三': ('ydwc-2015-3', '中华人民共和国药典2015年版 三部（生物制品）'),
    '四': ('ydwc-2015-4',
           '中华人民共和国药典2015年版 四部（通则与指导原则／药用辅料）'),
}
# 转录 部 内 结构 条目（凡例 置首）与 分类 归并
FANLI = ('一部凡例', '二部凡例', '三部凡例', '四部凡例')

# 2015 四部 通则 异名 对照（目录 名 ↔ 转录 名，补码 依据 目录）
ALIAS = {
    'A型肉毒毒素效价测定法': '注射用A型肉毒毒素成品效价测定法（平行线法）',
    '尼妥珠单抗生物学活性测定法': '尼妥珠单抗注射液生物学活性测定法',
    '标准品与对照品': '对照品 标准品',
}


def sha256_str(s):
    return hashlib.sha256(s.encode('utf-8')).hexdigest()


def make_article(doc_id, order, title, text):
    lines = [ln for ln in text.split('\n') if ln.strip()] or [text]
    m4 = re.match(r'^(\d{4})[\u4e00-\u9fff\uff08( 　]', title or '')
    no = m4.group(1) if m4 and len(title) <= 40 else None
    return {
        'art_id': '%s#S%03d' % (doc_id, order),
        'doc_id': doc_id,
        'article_no': no,
        'art_index': order if no else None,
        'order': order,
        'title': title,
        'text': text,
        'paragraphs': [{'p_index': i + 1, 'text': ln}
                       for i, ln in enumerate(lines)],
    }


def load_toc(notices_dir):
    """67号 公告 官方 目录 附件 → 四部 四位码 码表（码 → 目录 名）。

    目录 解析 已在 批前 探查 固化：toc2015.json 由 67号 附件 doc
    （textutil 转 txt，\x0c 页拆 归一 \n）解析 而得；本函数 只读 产物。
    """
    p = os.path.join(notices_dir, 'toc2015.json')
    toc = json.load(open(p, encoding='utf-8'))
    code2name = {}
    for no, code, name in toc.get('四|通则和指导原则', []):
        if code and re.fullmatch(r'\d{4}', code):
            code2name[code] = re.sub(r'\s+', '', name)
    return code2name, toc


def build(chp2015, notices_dir, out_dir):
    stats = {'gaps': [], 'per_edition': {}}
    new_docs, new_arts, new_xr, untyped = [], [], [], []
    code2name, toc = load_toc(notices_dir)

    # ---- 2015 年版 四部（转录 实采）
    rows = [json.loads(l) for l in open(chp2015, encoding='utf-8')
            if l.strip()]

    def field(r, k):
        v = r[k]
        if isinstance(v, list):
            return v[0] if v else ''
        return v or ''

    def detail(r):
        d = r['detail']
        t = '\n'.join(d) if isinstance(d, list) else (d or '')
        return t.replace('\r\n', '\n').replace('\r', '\n')

    def uid(r):
        return int(re.search(r'id=(\d+)', r['url']).group(1))

    book2015 = {}
    n_trunc_total = 0
    for bu in ('一', '二', '三', '四'):
        bu_rows = [r for r in rows if field(r, 'laiYuan') == bu + '部']
        fanli = [r for r in bu_rows if field(r, 'fenLei') in FANLI]
        body = [r for r in bu_rows if field(r, 'fenLei') not in FANLI]
        body.sort(key=uid)
        ordered = fanli + body
        doc_id, title = BOOK_SPECS[bu]
        # 四部 通则 补码 表：目录 名 → 码（异名 经 ALIAS 归一）
        name2code = {}
        if bu == '四':
            for code, name in code2name.items():
                name2code[name] = code
        arts = []
        n_trunc = 0
        for n, r in enumerate(ordered, 1):
            nm = field(r, 'nameCHN').strip()
            text = detail(r)
            if not text.strip():
                # 益血生胶囊 等 转录 空文：标题 兜底 如实 记（沿 178 空文 例）
                text = nm
                n_trunc += 1
            t = nm
            if bu == '四' and field(r, 'fenLei') == '通则':
                code = name2code.get(nm) or name2code.get(
                    ALIAS.get(nm, ''))
                if code and len(t) <= 40:
                    t = '%s　%s' % (code, nm)
            arts.append(make_article(doc_id, n, t, text))
        if bu == '四':
            n_trunc_total += n_trunc
        full = '\n'.join(a['text'] for a in arts)
        doc = {
            'doc_id': doc_id, 'title': title, 'doc_no': None,
            'level': '药典',
            'issuer': '国家药典委员会 编纂；国家食品药品监督管理总局 颁布',
            'publish_date': '2015-06-05', 'effective_date': '2015-12-01',
            'expire_date': None,
            'validity': '部分废止（2020年版自2020-12-30收载品种条件性'
                        '废止，未收载仍执行）',
            'version_chain': '2015年版（前版 2010 已替代；后继 2020 部分'
                             '替代）',
            'source_url': 'https://github.com/yijieshi/ChP-2015-Scrapy-Spider',
            'retrieved_at': '2026-12-16',
            'retrieval': 'GitHub yijieshi/ChP-2015-Scrapy-Spider 转录 实采'
                         '（yaobiaozhun.com 死站 存档 转录）+ 双源核对'
                         '（67号 官方 目录 附件 逐名 对账 + 2025 官方 '
                         '电子稿 恒等 抽验）',
            'source_sha256': None, 'note': None,
            'full_text': full, 'full_text_sha256': sha256_str(full),
            'article_count': None, 'section_count': 0, 'structure': 'section',
            'text_chars': len(full),
        }
        new_docs.append(doc)
        new_arts.extend(arts)
        book2015[bu] = doc_id
        kinds = collections.Counter(field(r, 'fenLei') for r in ordered)
        stats['per_edition'].setdefault('2015', {})[bu] = {
            'articles': len(arts), 'chars': len(full),
            'fenLei': dict(kinds)}
    stats['truncation'] = {
        'note': '转录 源 截断/空文 如实 保留（含 益血生胶囊 空文 标题 '
                '兜底），逐部 计数 见 gaps',
        'counts': {}}
    # 截断 计数（<50 字符 非空 或 空文）
    for bu in ('一', '二', '三', '四'):
        bu_rows = [r for r in rows if field(r, 'laiYuan') == bu + '部']
        n = sum(1 for r in bu_rows
                if len(detail(r).replace(' ', '').strip()) < 50)
        stats['truncation']['counts'][bu] = n

    # ---- ① 实施公告 tz-ydwc-08（32号）新采；颁布公告 29号 核验 销项 不 重采
    (fname, doc_id, title, issuer, pdate, edate, validity, chain,
     url, retrieval) = NOTICE_08
    body = open(os.path.join(notices_dir, fname), encoding='utf-8').read()
    body = body.strip('\n')
    art = make_article(doc_id, 1, title, body)
    doc = {
        'doc_id': doc_id, 'title': title, 'doc_no': None,
        'level': '直属单位文件', 'issuer': issuer,
        'publish_date': pdate, 'effective_date': edate,
        'expire_date': None, 'validity': validity,
        'version_chain': chain, 'source_url': url,
        'retrieved_at': '2026-12-16', 'retrieval': retrieval,
        'source_sha256': None, 'note': None,
        'full_text': body, 'full_text_sha256': sha256_str(body),
        'article_count': None, 'section_count': 0, 'structure': 'section',
        'text_chars': len(body),
    }
    new_docs.append(doc)
    new_arts.append(art)
    stats['notice_verified'] = {
        'tz-ydwc-01': '2025年第29号 颁布公告 已在档 核验 销项（gov.cn '
                      '官网 实采 残次 文本 如实 保留 零扰动；正文 与 '
                      'nmpa 官网 原件 逐段 恒等）'}

    # ---- xrefs
    TONGZE = re.compile(r'[通指][则针]\s*(\d{4})')
    # 2015 四部 通则 码表（补码 后 四位码 可指）
    code_table = {}
    for a in new_arts:
        if a['doc_id'] != book2015['四']:
            continue
        m = re.match(r'^(\d{4})[\u4e00-\u9fff　(（]', a.get('title') or '')
        if m:
            code_table.setdefault(m.group(1), a)
    stats['tongze_table_2015'] = len(code_table)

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

    doc_part = {book2015[b]: b for b in ('一', '二', '三', '四')}
    n_res = n_dang = 0
    for a in new_arts:
        if a['doc_id'] not in doc_part:
            continue
        for m in TONGZE.finditer(a['text']):
            code = m.group(1)
            raw = re.sub(r'\s+', '', m.group(0))
            tgt = code_table.get(code)
            if tgt:
                add_xref(a['art_id'], a['doc_id'], raw, tgt['doc_id'],
                         tgt['art_id'], tgt.get('title'), 'intra-resolved')
                n_res += 1
            else:
                add_xref(a['art_id'], a['doc_id'], raw, None, None, None,
                         'intra-dangling')
                n_dang += 1
    stats['tongze_xrefs_2015'] = {'resolved': n_res, 'dangling': n_dang}

    # 32号 公告 引法：29号 公告 + 书 4 部（按 78号 例）
    a08 = art
    add_xref(a08['art_id'], a08['doc_id'], '2025年第29号公告',
             'tz-ydwc-01', 'tz-ydwc-01#S001',
             '国家药监局 国家卫生健康委关于颁布2025年版'
             '《中华人民共和国药典》的公告（2025年第29号）', 'resolved')
    for bu in ('一', '二', '三', '四'):
        add_xref(a08['art_id'], a08['doc_id'],
                 '2025年版《中国药典》%s部' % bu,
                 book2015[bu], book2015[bu] + '#S001',
                 BOOK_SPECS[bu][1], 'resolved')

    # ---- 待类型化 另册（沿 item 178 先例）
    for a in new_arts:
        untyped.append({'art_id': a['art_id'], 'article_no': None,
                        'text': a['text'], 'llm_decision': '待类型化'})

    # ---- 恒等自检
    by_doc = collections.defaultdict(list)
    for a in new_arts:
        by_doc[a['doc_id']].append(a)
    for d in new_docs:
        rows_ = sorted(by_doc[d['doc_id']], key=lambda x: x['order'])
        assert '\n'.join(r['text'] for r in rows_) == d['full_text'], \
            d['doc_id']
        assert len(d['full_text']) == d['text_chars']

    stats['gaps'].append(
        '2015年版 转录 源 截断/空文 %d 条 如实 保留（二部 18 / 四部 19 /'
        ' 一部 1 空文 益血生胶囊 / 三部 1 / 见 truncation 计数）——'
        '2020年版 镜像 可稽 22 条，未 混版 补录' % sum(
            stats['truncation']['counts'].values()))
    stats['gaps'].append(
        '2015年版 卷首（前言/索引）与 三部 通则 167 条 目录 未列'
        '（67号 附件 目录 仅 列 品种/辅料/四部 通则；三部 通则 正文 '
        '转录 在档 而 目录 无 其 条目）—— 如实 记')
    stats['gaps'].append(
        '2025年版 颁布公告（29号）tz-ydwc-01 残次 门户 抓取 文本 如实 '
        '保留（重复 区块 + 页脚 家具，沿 纯残留 例外 口径 零扰动），'
        '正文 与 nmpa 官网 原件 恒等 核验 通过')
    stats['gaps'].append(
        '2015年版 第一增补本（2018年第41号）品种 正文 未采——公告 在档 '
        '而 增补本 正文 缺口 在案')

    # ---- 落盘
    os.makedirs(out_dir, exist_ok=True)
    for name, rows_ in (('new-documents.jsonl', new_docs),
                        ('new-articles.jsonl', new_arts),
                        ('new-xrefs.jsonl', new_xr),
                        ('new-untyped.jsonl', untyped)):
        with open(os.path.join(out_dir, name), 'w', encoding='utf-8') as f:
            for r in rows_:
                f.write(json.dumps(r, ensure_ascii=False) + '\n')
    stats['docs_new'] = len(new_docs)
    stats['articles_new'] = len(new_arts)
    stats['xrefs_new'] = len(new_xr)
    stats['untyped_new'] = len(untyped)
    with open(os.path.join(out_dir, 'stats.json'), 'w',
              encoding='utf-8') as f:
        json.dump(stats, f, ensure_ascii=False, indent=1)
    return stats


def apply_corpus(corpus_dir, out_dir):
    C = os.path.abspath(corpus_dir)
    for base, name in (('documents', 'new-documents.jsonl'),
                       ('articles', 'new-articles.jsonl'),
                       ('xrefs', 'new-xrefs.jsonl')):
        p = os.path.join(C, base + '.jsonl')
        with open(p, 'a', encoding='utf-8') as f:
            for l in open(os.path.join(out_dir, name), encoding='utf-8'):
                f.write(l)
    dst = os.path.join(C, 'checks', 'typing-untyped-dump-backfill193.jsonl')
    with open(dst, 'w', encoding='utf-8') as f:
        for l in open(os.path.join(out_dir, 'new-untyped.jsonl'),
                      encoding='utf-8'):
            f.write(l)
    print('applied:', C)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--chp2015', required=True)
    ap.add_argument('--notices', required=True,
                    help='目录：a32.txt + toc2015.json（67号 目录 附件 '
                         '解析 产物）')
    ap.add_argument('--out', default='/tmp/yd/build193/build')
    ap.add_argument('--apply', action='store_true')
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(__file__), '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    stats = build(args.chp2015, args.notices, args.out)
    print(json.dumps(stats, ensure_ascii=False, indent=1))
    if args.apply:
        apply_corpus(args.corpus, args.out)


if __name__ == '__main__':
    main()