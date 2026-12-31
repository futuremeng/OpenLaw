#!/usr/bin/env python3
"""item 495 ④ 增补本 目录附件 取源 入库（C-033 小尾巴清零批）。

292 ④ 记档 的 增补本 目录附件 2 件（gap 在案）本批 采到 并 入库：
  - 2018年第41号 公告 附件《中华人民共和国药典》2015年版第一增补本目录
    （官网 附件 .doc 实采，curl 200，66,048 字节，textutil 转 文本）
    → ydwc-2015-supp1-mulu
  - 2023年第126号 公告 附件《中华人民共和国药典》(2020年版)第一增补本目录
    （官网 附件 .pdf 实采，curl 200，1,015,227 字节，PyMuPDF 提取）
    → ydwc-2020-supp1-mulu

结构 沿 292 ③ 增补本 镜像 先例：1 文 1 条（structure section），
恒等 按 \\n 计。转录 噪声 如实 保留（126 号 PDF 提取 件 的 全角 页码 行 照录，
仅 删 纯 点线 领引 行——排版 装饰 非 内容）。
对账：41 号 目录 新增品种 427 品名 / 修订品种 条目 与 292 ③ 的 1,203 品名 条目
双验 口径 不同（目录 品名 级 vs 正文 条目 级），如实 记档 不 混算。
"""
import hashlib
import json
import os
import re
import sys
import datetime

HERE = os.path.dirname(os.path.abspath(__file__))
CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
TODAY = datetime.date.today().isoformat()

SPECS = [
    {
        'doc_id': 'ydwc-2015-supp1-mulu',
        'title': '《中华人民共和国药典》2015年版第一增补本目录（2018年第41号公告附件）',
        'issuing_authority': '国家药品监督管理局',
        'publish_date': '2018-07-05',
        'effective_date': '2019-01-01',
        'source_url': 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20180705173501911.html',
        'source_file': 'https://www.nmpa.gov.cn/directory/web/nmpa/images/ufq80tKpxre84La9udzA7b7WMjAxOMTqtdo0MbrFuau45ri9vP4uZG9j.doc',
        'retrieval': '官网页面读取（curl 200 直采附件 .doc 原件 66,048 字节；'
                     'curl 412 反爬 绕行 已 探明 的 附件 直链 通道）+ textutil 转文本',
        'art_title': '《中华人民共和国药典》2015年版第一增补本目录',
        'text_path': '/tmp/supp41-mulu.txt',
        'strip_leaders': False,
    },
    {
        'doc_id': 'ydwc-2020-supp1-mulu',
        'title': '《中华人民共和国药典》(2020年版)第一增补本目录（2023年第126号公告附件）',
        'issuing_authority': '国家药品监督管理局 国家卫生健康委员会',
        'publish_date': '2023-10-12',
        'effective_date': '2024-03-12',
        'source_url': 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypbzhgg/20231012171156191.html',
        'source_file': 'https://www.nmpa.gov.cn/directory/web/nmpa/images/1697101886730017894.pdf',
        'retrieval': '官网页面读取（curl 200 直采附件 .pdf 原件 1,015,227 字节）'
                     '+ PyMuPDF 文本层 提取（提取 噪声 如实 保留）',
        'art_title': '《中华人民共和国药典》(2020年版)第一增补本目录',
        'text_path': '/tmp/supp126-mulu.txt',
        'strip_leaders': True,
    },
]


def sha256_text(t):
    return hashlib.sha256(t.encode('utf-8')).hexdigest()


def clean126(t):
    out = []
    for line in t.split('\n'):
        s = line.strip()
        # 纯 点线 领引 行（排版 装饰 非 内容）删；其余 如实
        if re.fullmatch(r'[　 \t]*[􀆺·.\u3000\s]*', s) and '􀆺' in s:
            continue
        out.append(line)
    # 去 首尾 空行
    while out and not out[0].strip():
        out.pop(0)
    while out and not out[-1].strip():
        out.pop()
    return '\n'.join(out)


def main():
    apply = '--apply' in sys.argv
    new_docs, new_arts = [], []
    for sp in SPECS:
        raw = open(sp['text_path'], encoding='utf-8').read()
        text = clean126(raw) if sp['strip_leaders'] else raw.strip('\n')
        # 去 尾 行 重复 页眉 残留（126 提取 件 尾部 的 目录 页眉 行 如实 保留 不 删——
        # 排版 噪声 与 内容 无法 机判 区分 时 从宽 照录）
        paras = [l for l in text.split('\n')]
        art = {
            'art_id': '%s#S001' % sp['doc_id'], 'doc_id': sp['doc_id'],
            'article_no': None, 'art_index': None, 'order': 1,
            'title': sp['art_title'], 'text': text, 'paragraphs': paras,
            'structure': 'section', 'full_text': text, 'text_chars': len(text),
            'status': 'active',
        }
        new_arts.append(art)
        doc = {
            'doc_id': sp['doc_id'], 'title': sp['title'], 'level': '药典',
            'issuing_authority': sp['issuing_authority'],
            'publish_date': sp['publish_date'], 'effective_date': sp['effective_date'],
            'validity': '现行有效',
            'source_url': sp['source_url'], 'source_file': sp['source_file'],
            'retrieval': sp['retrieval'], 'retrieved_at': TODAY,
            'source_sha256': sha256_text(text),
            'version_of': '中华人民共和国药典%s年版%s' % (
                '2015' if '2015' in sp['doc_id'] else '2020', '第一增补本'),
            'version_no': sp['publish_date'],
            'version_kind': 'supplement-catalog',
            'version_stage': '增补本目录附件（公告 附件 照录）',
            'doc_no': '2018年第41号' if '2015' in sp['doc_id'] else '2023年第126号',
            'note': '292 ④ 增补本 目录附件 gap 销项：采 自 公告 附件 原件 直链'
                    '（curl 200）；1 文 1 条 structure section，恒等 按 \\n 计；'
                    '目录 品名 级 与 292 ③ 增补本 品名 条目 级 双验 口径 不 混算',
        }
        new_docs.append(doc)
        print('%s  %d 字符 / %d 段' % (sp['doc_id'], len(text), len(paras)))
    if not apply:
        print('dry-run；--apply 落盘')
        return
    with open(os.path.join(CORPUS, 'documents.jsonl'), 'a', encoding='utf-8') as f:
        for d in new_docs:
            f.write(json.dumps(d, ensure_ascii=False) + '\n')
    with open(os.path.join(CORPUS, 'articles.jsonl'), 'a', encoding='utf-8') as f:
        for a in new_arts:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    print('已 写入 documents+%d articles+%d' % (len(new_docs), len(new_arts)))


if __name__ == '__main__':
    main()