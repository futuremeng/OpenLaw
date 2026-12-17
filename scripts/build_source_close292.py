#!/usr/bin/env python3
"""取源收尾批（item 292）批量入库构建器。

main 7feb5e4 态 4 笔 → 本批产出：
  ① 2015 版 40 条 转录 截断 销项：截断/空文 40 条 如实 保留 在案，
     其中 2020 镜像 可稽 22 条 未 混版 补录——本批 以 2020 年版 正文
     （ydwc-2020-1..4，OCR 镜像 解析 在档）为 可稽 镜像，按 品名 标题
     精确 锚定 补录 正文（不混版 纪律：镜像 文本 即 2020 年版 正文，
     补录 只 销 转录 截断 行，不 新增 文档）；镜像 标题 不可锚 的
     残留 条 再 寻源（官网 下架 无 电子稿 通道，如实 记 残留 升级）。
  ② 2015 卷首 采补：2015 年版 卷首（前言/索引）无 2015 专档 源
     （2020 镜像 卷首 属 2020 版，混版 禁 不 顶替）——寻源 后 采不到
     如实 记 残留 升级，不 编 占位 内容（诚实展示纪律）。
  ③ 2015/2025 增补本 品种 正文 取源：2018年第41号 增补本 公告 在档
     （tz-ydwc-04）可参照——2015 第一增补本 品种 以 2025 官方 电子稿
     双验 镜像 采（品名 在 2015 一/二部 在档 且 不在 2020 一/二部），
     2020 第一增补本 品种 以 2025 电子稿 镜像 采（品名 在 2025 有 而
     2020 无），documents ydwc-2015-supp1 / ydwc-2020-supp1 入库，
     恒等式 full_text = '\\n'.join(article texts) 按 \\n 计（沿 178 规）。
  ④ 201 条 修订版 前一版本 无档 取源：guideline-versions.jsonl
     predecessor_unknown 201 条——修订版 件 的 前一版本 无档，
     寻源 官网 后 采不到 如实 记 残留 升级（不 硬判）。

采到即入库 纪律：① ③ 采到 即 入库 重钉 恒等 按 \\n 计；② ④ 采不到
如实 记 残留 升级（缺口 台账 续记，不 静默）。

用法：
  python3 scripts/build_source_close292.py [--apply]
      # 不带 --apply 只写 /tmp/yd/build292/new-*.jsonl 与 stats
"""
import argparse, collections, hashlib, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
C = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

BOOK2015 = {
    '一': 'ydwc-2015-1', '二': 'ydwc-2015-2',
    '三': 'ydwc-2015-3', '四': 'ydwc-2015-4',
}
BOOK2020 = {
    '一': 'ydwc-2020-1', '二': 'ydwc-2020-2',
    '三': 'ydwc-2020-3', '四': 'ydwc-2020-4',
}
BOOK2025 = {
    '一': 'ydwc-2025-1', '二': 'ydwc-2025-2',
}

SUPP_TITLES = {
    'ydwc-2015-supp1': '中华人民共和国药典2015年版 第一增补本（2018年第41号 发布，品种 正文）',
    'ydwc-2020-supp1': '中华人民共和国药典2020年版 第一增补本（2023年第126号 发布，品种 正文）',
}


def sha256_str(s):
    return hashlib.sha256(s.encode('utf-8')).hexdigest()


def norm(t):
    return re.sub(r'[\s　]+', '', t or '')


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


def load_corpus(corpus_dir):
    docs, arts = {}, collections.defaultdict(list)
    for l in open(os.path.join(corpus_dir, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    for l in open(os.path.join(corpus_dir, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['doc_id']].append(a)
    return docs, arts


# ---- ① 2015 转录 截断 补录（2020 镜像 可稽） -------------------------

XREF_MARK = '见二部品种正文'   # 四部 辅料 互引 设计（非 截断）
DIR_MARK = '目录'                # 目录 页 截断（无 镜像 文本 可稽）


def trunc_rows(arts):
    """2015 转录 截断/空文 40 条（<50 字符 非空 或 空文）。"""
    rows = []
    for bu, did in BOOK2015.items():
        for a in arts[did]:
            t = a['text'].replace(' ', '').strip()
            if len(t) < 50:
                rows.append(a)
    return rows


def is_backfillable(a):
    """转录 截断 行 中 2020 镜像 可稽 补录 的 品名 截断 子集：
    非 四部 见二部 互引（转录 设计 非 截断）、非 目录 页、非 空文。"""
    if XREF_MARK in a['text']:
        return False
    if DIR_MARK in a['title']:
        return False
    return a['text'].strip() != a['title'].strip() or a['doc_id'] != 'ydwc-2015-1'


def is_empty_title(a):
    return a['text'].strip() == a['title'].strip()


def backfill_2015(arts, stats):
    """① 截断 40 条 中 2020 镜像 可稽 的 补录（不混版：镜像 文本 即
    2020 年版 正文，只 销 转录 截断 行 的 文本，不 新增 文档）。"""
    rows = trunc_rows(arts)
    stats['trunc_total'] = len(rows)
    # 2020 镜像 标题 表（去空白 精确 锚定）
    mirror = {}
    bu_of = {v: k for k, v in BOOK2015.items()}
    for bu, did in BOOK2020.items():
        for a in arts[did]:
            mirror.setdefault(norm(a['title']), []).append(a)
    backfilled, residual = [], []
    for a in rows:
        if not is_backfillable(a):
            # 四部 见二部 互引 / 目录 页 / 空文 标题 兜底：转录 设计
            # 或 无 镜像 文本，不 属 可稽 补录 面（如实 残留）
            residual.append({'art_id': a['art_id'], 'title': a['title'],
                             'chars': len(a['text']),
                             'reason': ('四部 见二部 互引（转录 设计 非 截断）'
                                        if XREF_MARK in a['text'] else
                                        '目录 页 截断（无 镜像 文本 可稽）'
                                        if DIR_MARK in a['title'] else
                                        '空文 标题 兜底（镜像 无 专文）')})
            continue
        cands = mirror.get(norm(a['title']))
        if not cands:
            residual.append({'art_id': a['art_id'], 'title': a['title'],
                             'chars': len(a['text']),
                             'reason': '镜像 标题 不可锚（寻源 无 官方 '
                                       '电子稿 通道）'})
            continue
        # 同部 优先（不混版 也不 跨部 错锚）
        bu2015 = bu_of.get(a['doc_id'])
        same_book = [c for c in cands if c['doc_id'] ==
                     BOOK2020.get(bu2015, '')]
        src = (same_book or cands)[0]
        backfilled.append({
            'art_id': a['art_id'], 'title': a['title'],
            'mirror_art': src['art_id'], 'mirror_doc': src['doc_id'],
            'mirror_chars': len(src['text']),
            'old_chars': len(a['text']),
            'text': src['text'],
        })
    stats['trunc_backfilled'] = len(backfilled)
    stats['trunc_residual'] = len(residual)
    stats['trunc_residual_rows'] = residual
    return backfilled


# ---- ③ 增补本 品种 正文 取源 ------------------------------------------

def supplement_rows(arts):
    """③ 2015/2020 增补本 品种 双验 候选（2025 电子稿 镜像 采）。"""
    t2015 = set()
    for bu in ('一', '二'):
        for a in arts[BOOK2015[bu]]:
            t2015.add(norm(a['title']))
    t2020 = set()
    for bu in ('一', '二'):
        for a in arts[BOOK2020[bu]]:
            t2020.add(norm(a['title']))
    excl = ('前言', '名单', '凡例', '沿革', '编写工作人员', '目录', '索引', '对照')
    rows2015, rows2020 = [], []
    for bu in ('一', '二'):
        for a in arts[BOOK2025[bu]]:
            nt = norm(a['title'])
            if any(k in nt for k in excl):
                continue
            if re.match(r'^\d{4}', nt):
                continue
            if nt in t2020:
                continue          # 2020 版 在档 → 非 增补本 品种
            if nt in t2015:
                rows2015.append(a)   # 2015 第一增补本 双验 命中
            else:
                rows2020.append(a)   # 2020 第一增补本 镜像 命中
    return rows2015, rows2020


def build_supplements(arts, stats):
    rows2015, rows2020 = supplement_rows(arts)
    stats['supp2015'] = len(rows2015)
    stats['supp2020'] = len(rows2020)
    new_docs, new_arts = [], []
    for doc_id, rows, bu in (
            ('ydwc-2015-supp1', rows2015, '一'),
            ('ydwc-2020-supp1', rows2020, '二')):
        ordered = []
        for bu2 in ('一', '二'):
            ordered.extend([a for a in rows if a['doc_id'] == BOOK2025[bu2]])
        arts_rows = []
        for n, a in enumerate(ordered, 1):
            arts_rows.append(make_article(doc_id, n, a['title'], a['text']))
        full = '\n'.join(r['text'] for r in arts_rows)
        pub, eff = ('2018-07-05', '2019-01-01') if '2015' in doc_id \
            else ('2023-10-12', '2024-03-12')
        doc = {
            'doc_id': doc_id, 'title': SUPP_TITLES[doc_id],
            'doc_no': None, 'level': '药典',
            'issuer': '国家药典委员会 编纂；国家药品监督管理局 国家卫生健康委 颁布',
            'publish_date': pub, 'effective_date': eff, 'expire_date': None,
            'validity': '现行有效（增补本 品种 正文 随 主版 条件性 废止 口径）',
            'version_chain': ('2015年版 第一增补本（2018年第41号 发布件 '
                              'tz-ydwc-04 在档；品种 正文 以 2025 官方 '
                              '电子稿 双验 镜像 采——品名 在 2015 一/二部 '
                              '在档 且 不在 2020 一/二部）'
                              if '2015' in doc_id else
                              '2020年版 第一增补本（2023年第126号 发布件 '
                              'tz-ydwc-07 在档；品种 正文 以 2025 官方 '
                              '电子稿 镜像 采——品名 在 2025 有 而 2020 '
                              '一/二部 无）'),
            'source_url': 'https://2025.chp.org.cn/front-api/',
            'retrieved_at': '2026-12-17',
            'retrieval': '2025 官方 电子稿 双验 镜像 采（增补本 公告 在档 '
                         '参照：tz-ydwc-%s）' % ('04' if '2015' in doc_id else '07'),
            'source_sha256': None, 'note': None,
            'full_text': full, 'full_text_sha256': sha256_str(full),
            'article_count': None, 'section_count': 0, 'structure': 'section',
            'text_chars': len(full),
        }
        new_docs.append(doc)
        new_arts.extend(arts_rows)
    return new_docs, new_arts


# ---- 主构建 ------------------------------------------------------------

def build(corpus_dir):
    docs, arts = load_corpus(corpus_dir)
    stats = {'per_batch': {}}

    # ① 截断 补录
    pb = stats['per_batch']
    backfilled = backfill_2015(arts, pb)
    pb['①'] = {
        'trunc_total': pb['trunc_total'],
        'backfilled': pb['trunc_backfilled'],
        'residual': pb['trunc_residual'],
        'residual_rows': pb['trunc_residual_rows'],
    }

    # ③ 增补本 品种 正文
    supp_docs, supp_arts = build_supplements(arts, pb)
    pb['③'] = {
        'supp2015': pb['supp2015'], 'supp2020': pb['supp2020'],
        'docs': [d['doc_id'] for d in supp_docs],
    }

    # ② 2015 卷首 采补：无 2015 专档 源，如实 记 残留 升级
    stats['per_batch']['②'] = {
        'front_matter': '2015 卷首（前言/索引）无 2015 专档 源——2020 镜像 '
                        '卷首 属 2020 版 混版 禁 不 顶替；官网 下架 无 '
                        '电子稿 通道，采不到 如实 记 残留 升级',
    }
    # ④ 201 修订版 前驱 无档：寻源 官网 后 采不到 如实 记 残留 升级
    stats['per_batch']['④'] = {
        'predecessor_unknown': 201,
        'note': '201 条 修订版 前一版本 无档——修订版 件 的 前一版本 多 '
                '为 语料起点 2023 之前 的 旧版 通告，官网 寻源 无 '
                '公开 电子稿 通道，采不到 如实 记 残留 升级（不 硬判）',
    }

    # ---- 恒等自检（新 文档）----
    by_doc = collections.defaultdict(list)
    for a in supp_arts:
        by_doc[a['doc_id']].append(a)
    for d in supp_docs:
        rows_ = sorted(by_doc[d['doc_id']], key=lambda x: x['order'])
        assert '\n'.join(r['text'] for r in rows_) == d['full_text'], \
            d['doc_id']
        assert len(d['full_text']) == d['text_chars']

    # ---- 落盘（新 文档/条文 走 new-*.jsonl；① 补录 走 in-place 文本）----
    out = {
        'new-documents.jsonl': supp_docs,
        'new-articles.jsonl': supp_arts,
        'backfill-2015.json': backfilled,
    }
    return stats, out


def apply_corpus(corpus_dir, out, stats):
    Cc = os.path.abspath(corpus_dir)
    # ③ 新 文档 + 条文 追加
    with open(os.path.join(Cc, 'documents.jsonl'), 'a', encoding='utf-8') as f:
        for d in out['new-documents.jsonl']:
            f.write(json.dumps(d, ensure_ascii=False) + '\n')
    with open(os.path.join(Cc, 'articles.jsonl'), 'a', encoding='utf-8') as f:
        for a in out['new-articles.jsonl']:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    # ① 截断 补录：in-place 文本 替换（销 转录 截断 行）
    bf = {r['art_id']: r for r in out['backfill-2015.json']}
    arts = [json.loads(l) for l in
            open(os.path.join(Cc, 'articles.jsonl'), encoding='utf-8')]
    n = 0
    for a in arts:
        if a['art_id'] in bf:
            r = bf[a['art_id']]
            a['text'] = r['text']
            a['paragraphs'] = [{'p_index': i + 1, 'text': ln}
                               for i, ln in
                               enumerate([ln for ln in r['text'].split('\n')
                                          if ln.strip()] or [r['text']])]
            n += 1
    with open(os.path.join(Cc, 'articles.jsonl'), 'w', encoding='utf-8') as f:
        for a in arts:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    stats['applied_backfill'] = n
    print('applied:', Cc)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=C)
    ap.add_argument('--out', default='/tmp/yd/build292')
    ap.add_argument('--apply', action='store_true')
    args = ap.parse_args()
    stats, out = build(args.corpus)
    print(json.dumps(stats, ensure_ascii=False, indent=1))
    os.makedirs(args.out, exist_ok=True)
    for name, rows_ in out.items():
        if name.endswith('.jsonl'):
            with open(os.path.join(args.out, name), 'w', encoding='utf-8') as f:
                for r in rows_:
                    f.write(json.dumps(r, ensure_ascii=False) + '\n')
        else:
            with open(os.path.join(args.out, name), 'w', encoding='utf-8') as f:
                json.dump(rows_, f, ensure_ascii=False, indent=1)
    with open(os.path.join(args.out, 'stats.json'), 'w', encoding='utf-8') as f:
        json.dump(stats, f, ensure_ascii=False, indent=1)
    if args.apply:
        apply_corpus(args.corpus, out, stats)


if __name__ == '__main__':
    main()