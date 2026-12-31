#!/usr/bin/env python3
"""小尾巴清零批（item 495）① 截断 补录 构建器。

背景：292 波 销 40 截断 里 10 条 后 余 30 条 再 寻源。本批 实核 分解：
  空文 1（益血生胶囊 ydwc-2015-1#S1783）+ 品名 截断 8 + 目录 2
  + 互引 19（转录 设计 非 截断，292 判 非 缺陷，抽 3 复核 确认 记档）。

本脚本 只做 ① 的 可锚 补录：品名 截断 8 条 中 5 条 以 语料内 2025 官方
电子稿 正文 为 可稽 镜像 补录（沿 292 ① 十条 补录 先例 与 不混版 纪律——
镜像 文本 即 2025 年版 正文，292 ③ 已 以 2025 电子稿 双验 认证 为 2015
第一增补本 品种 正文，只 销 转录 截断 行 的 文本，不 新增 文档）：
  丁溴东莨菪碱注射液/胶囊、盐酸克林霉素棕榈酸酯干混悬剂/颗粒、
  氨苄西林丙磺舒颗粒——镜像 = ydwc-2015-supp1 同品名 条（2025 官方
  front-api 实采 在档）。
余 3 条 氮卓斯汀 系 + 空文 1 益血生 寻源 结果 记档（CORRECTIONS C-033），
目录 2 与 互引 19 处置 同样 记档，语料 是否 变动 以 实采 为准。

用法：
  python3 scripts/build_tail_clear495.py [--apply]
      # 不带 --apply 只 打印 计划 与 计数
"""
import argparse, collections, json, os

HERE = os.path.dirname(os.path.abspath(__file__))
C = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

# (品名, 截断行 art_id, 镜像行 art_id)——镜像 = 2025 官方 电子稿 正文
BACKFILL = [
    ('丁溴东莨菪碱注射液', 'ydwc-2015-2#S050', 'ydwc-2015-supp1#S300'),
    ('丁溴东莨菪碱胶囊', 'ydwc-2015-2#S051', 'ydwc-2015-supp1#S301'),
    ('盐酸克林霉素棕榈酸酯干混悬剂', 'ydwc-2015-2#S1528',
     'ydwc-2015-supp1#S854'),
    ('盐酸克林霉素棕榈酸酯颗粒', 'ydwc-2015-2#S1529',
     'ydwc-2015-supp1#S855'),
    ('氨苄西林丙磺舒颗粒', 'ydwc-2015-2#S1815', 'ydwc-2015-supp1#S939'),
]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=C)
    ap.add_argument('--apply', action='store_true')
    args = ap.parse_args()
    cc = os.path.abspath(args.corpus)
    want_t = {t for _, t, _ in BACKFILL}
    want_m = {m for _, _, m in BACKFILL}
    arts = {}
    for l in open(os.path.join(cc, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        if a['art_id'] in want_t | want_m:
            arts[a['art_id']] = a
    plan = []
    for title, tid, mid in BACKFILL:
        t, m = arts[tid], arts[mid]
        assert t['title'].strip() == title and m['title'].strip() == title, \
            '品名 不恒等：%s' % title
        assert len(t['text']) < 50, '截断行 已 非 截断：%s' % tid
        plan.append({'art_id': tid, 'title': title, 'mirror_art': mid,
                     'old_chars': len(t['text']),
                     'new_chars': len(m['text']), 'text': m['text']})
    print('计划 补录 %d 条（品名 截断 8 条 中 语料内 2025 官方 镜像 可稽 5 条）'
          % len(plan))
    for p in plan:
        print('  %s %s：%d → %d 字符（镜像 %s）'
              % (p['art_id'], p['title'], p['old_chars'], p['new_chars'],
                 p['mirror_art']))
    if not args.apply:
        return
    bf = {p['art_id']: p for p in plan}
    rows = [json.loads(l) for l in
            open(os.path.join(cc, 'articles.jsonl'), encoding='utf-8')]
    n = 0
    for a in rows:
        if a['art_id'] in bf:
            p = bf[a['art_id']]
            a['text'] = p['text']
            # 沿 292 apply 同款：paragraphs = 非空行 重建（恒等 按 \n 计）
            a['paragraphs'] = [
                {'p_index': i + 1, 'text': ln}
                for i, ln in enumerate(
                    [ln for ln in p['text'].split('\n') if ln.strip()]
                    or [p['text']])]
            n += 1
    assert n == len(plan), '补录 命中 %d ≠ 计划 %d' % (n, len(plan))
    with open(os.path.join(cc, 'articles.jsonl'), 'w', encoding='utf-8') as f:
        for a in rows:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    print('已 落盘 补录 %d 条（documents.jsonl 不动——2015 部 全量文本 为 '
          '源 转录 层 留证，沿 292 ① 先例 只 销 articles 行）' % n)


if __name__ == '__main__':
    main()