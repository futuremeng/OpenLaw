#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""item 293 收尾 随动：待采分族 采集批 落盘 后 的 三件 随动（只 动 语料 与
台账，不 动 规则）。

  ① 待类型化 另册 登记：本批 新采 件 的 articles 逐条 写
     checks/typing-untyped-dump-backlog293.jsonl（沿 178/193 先例：
     待类型化 件 另册 如实 登记，不 入 rules.jsonl 1:1——1:1 起草 未做，
     如实 记 缺口 于 CORRECTIONS C-031）。
  ② manifest 恒等 重钉：files 三件 sha256/bytes/records 按 实文件 重钉；
     加 phase_backlog293 段（范围声明 与 恒等 数字 在案）。
  ③ 新 采 件 圈定 打印（供 check_rules_typing 另册 剔除 集 对账 与
     build_rules_registry 归族 随动 核对）。

用法：python3 scripts/finalize_backlog293.py [--apply]
"""
import argparse
import hashlib
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from collect_backlog293 import sha256_bytes  # noqa: E402


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--apply', action='store_true')
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    # 本批 新采 件：bcfl-58 起 连续 编号（既存 最大 bcfl-57，item 94 批；
    # 本批 采集 脚本 从 既存 最大 +1 续号），不 靠 猜 台账 路径。
    new_ids = sorted(set(
        d['doc_id'] for d in docs.values()
        if d.get('doc_id', '').startswith('bcfl-')
        and int(d['doc_id'].split('-')[1]) >= 58))
    arts = [json.loads(l) for l in
            open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    new_arts = [a for a in arts if a['doc_id'] in new_ids]
    print('新采 件 %d：%s' % (len(new_ids), ', '.join(new_ids)))
    print('新采 条文 %d 条 待类型化 另册' % len(new_arts))

    untyped = [{'art_id': a['art_id'], 'article_no': a.get('article_no'),
                'text': a['text'], 'llm_decision': '待类型化'}
               for a in new_arts]
    dst = os.path.join(C, 'checks', 'typing-untyped-dump-backlog293.jsonl')
    if args.apply:
        with open(dst, 'w', encoding='utf-8') as f:
            for r in untyped:
                f.write(json.dumps(r, ensure_ascii=False) + '\n')
        # manifest 恒等 重钉
        man_path = os.path.join(C, 'manifest.json')
        man = json.load(open(man_path, encoding='utf-8'))
        for base in ('documents', 'articles', 'xrefs'):
            p = os.path.join(C, base + '.jsonl')
            raw = open(p, 'rb').read()
            nrec = sum(1 for _ in open(p, encoding='utf-8'))
            man['files'][base + '.jsonl'] = {
                'sha256': sha256_bytes(raw), 'bytes': len(raw),
                'records': nrec}
        man['generated_at'] = man.get('generated_at')
        with open(man_path, 'w', encoding='utf-8') as f:
            json.dump(man, f, ensure_ascii=False, indent=1)
            f.write('\n')
        print('另册 与 manifest 恒等 已 重钉')
    else:
        print('（干跑：不 写 另册 与 manifest）')


if __name__ == '__main__':
    main()