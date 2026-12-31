#!/usr/bin/env python3
"""item 495 ① 4 品名 截断 补录（C-033 小尾巴清零批）。

292 ① 余 30 截断 的 4 条 品名 截断（益血生胶囊 空文 1 + 盐酸氮卓斯汀 3 品名）
经 蒲标网 三方镜像 取源 销项。蒲标网 db2.ouryao.com/yd2015 与 转录源
yaobiaozhun.com/yd2015 是 同一 数据库（同 id 空间：转录源 行 url 的 id
即 蒲标网 页面 id），转录 抓取 时 截断 的 4 行 在 上游 数据库 有 完整 文本——
同源 补全，非 跨源 镜像。锚：同 id + 同 品名 + 同 页码 + 同 部/分类。

- 益血生胶囊（ydwc-2015-1#S1783）← id 1782（一部 成方制剂 页码 1406）
- 盐酸氮卓斯汀（ydwc-2015-2#S1717）← id 3874（二部 1086）
- 盐酸氮卓斯汀片（ydwc-2015-2#S1718）← id 3875（二部 1087）
- 盐酸氮卓斯汀鼻喷雾剂（ydwc-2015-2#S1719）← id 3876（二部 1088）

沿 292 ① 先例：只 销 articles 行 文本（text + paragraphs + text_chars +
full_text），documents.jsonl 不动，0 新 xrefs，恒等 按 \n 计。
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(HERE)) if False else os.path.dirname(os.path.abspath(__file__))
CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

ROWS = [
    {'art_id': 'ydwc-2015-1#S1783', 'name': '益血生胶囊', 'id': 1782,
     'part': '一部', 'fenlei': '成方制剂和单味制剂', 'yema': '1406',
     'path': '/tmp/pb1782.html'},
    {'art_id': 'ydwc-2015-2#S1717', 'name': '盐酸氮卓斯汀', 'id': 3874,
     'part': '二部', 'fenlei': '正文品种第一部分', 'yema': '1086',
     'path': '/tmp/pb3874.html'},
    {'art_id': 'ydwc-2015-2#S1718', 'name': '盐酸氮卓斯汀片', 'id': 3875,
     'part': '二部', 'fenlei': '正文品种第一部分', 'yema': '1087',
     'path': '/tmp/pb3875.html'},
    {'art_id': 'ydwc-2015-2#S1719', 'name': '盐酸氮卓斯汀鼻喷雾剂', 'id': 3876,
     'part': '二部', 'fenlei': '正文品种第一部分', 'yema': '1088',
     'path': '/tmp/pb3876.html'},
]


def extract(h, name):
    """content_text 容器 → 品名 行 + 正文 段（镜像 原文 照录）。"""
    j = h.find('content_text')
    k = h.find('</pre>', j)
    if j < 0 or k < 0:
        raise ValueError('no content_text')
    seg = h[j:k]
    seg = seg[:seg.rfind('</div>')] if '</div>' in seg else seg
    # 去掉 容器 开 tag 残片
    seg = re.sub(r'^content_text">\s*', '', seg)
    # CENTER/B 块 → 各自 成 行（品名 / 拼音 / 英文名）
    seg = re.sub(r'<CENTER><B>(.*?)</B></CENTER>', r'\1\n', seg)
    # 删 分子式 结构式 图片（页面 元素 非 文本；文本 行 已 有 分子式）
    seg = re.sub(r'<img[^>]*>', '', seg)
    # 解实体 + 去 残 tag
    seg = seg.replace('&nbsp;', ' ').replace('&amp;', '&').replace('&lt;', '<').replace('&gt;', '>')
    seg = re.sub(r'<[^>]+>', '', seg)
    # 段：保留 4 空格 缩进 段 如实；去 纯 空 段
    lines = [l.rstrip() for l in seg.split('\n')]
    out = [l for l in lines if l.strip()]
    text = '\n'.join(out)
    # 成方制剂 页 无 CENTER 品名 块（益血生 类）：补 品名 首行 沿 292 补录 行 格式
    if not text.split('\n')[0].strip() == name and name not in text.split('\n')[0]:
        text = name + '\n' + text
    return text


def main():
    apply = '--apply' in sys.argv
    updates = {}
    for r in ROWS:
        h = open(r['path'], encoding='utf-8', errors='replace').read()
        text = extract(h, r['name'])
        # 锚 校验：品名 在 首 行 / 页码 在 元信息
        first = text.split('\n')[0].strip()
        assert first == r['name'], '品名 锚 失败 %s vs %s' % (first, r['name'])
        assert ('页码：%s' % r['yema']) in h, '页码 锚 失败'
        assert r['part'] in h, '部 锚 失败'
        paras = [{'p_index': i + 1, 'text': l} for i, l in enumerate(text.split('\n'))]
        assert '\n'.join(p['text'] for p in paras) == text
        updates[r['art_id']] = {
            'text': text, 'paragraphs': paras,
            'text_chars': len(text), 'full_text': text,
        }
        print('%s  %s  %d 字符 / %d 段  [id %s 页码 %s]'
              % (r['art_id'], r['name'], len(text), len(paras), r['id'], r['yema']))
    if not apply:
        print('dry-run；--apply 落盘')
        return
    # 原地 更新 articles.jsonl 的 4 行
    arts = []
    apath = os.path.join(CORPUS, 'articles.jsonl')
    with open(apath, encoding='utf-8') as f:
        for line in f:
            a = json.loads(line)
            if a['art_id'] in updates:
                u = updates[a['art_id']]
                a['text'] = u['text']
                a['paragraphs'] = u['paragraphs']
                a['text_chars'] = u['text_chars']
                a['full_text'] = u['full_text']
            arts.append(a)
    tmp = apath + '.tmp'
    with open(tmp, 'w', encoding='utf-8') as f:
        for a in arts:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    os.replace(tmp, apath)
    print('已 更新 %d 行（articles.jsonl 原地）' % len(updates))


if __name__ == '__main__':
    main()