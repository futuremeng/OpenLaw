#!/usr/bin/env python3
"""register_draft_corpus.py — 阶段五收尾批（item 143）：公示稿 272 件 DRAFT 登记。

背景：docs/standards-alignment.md 缺口节第 5 项——浙江炮制规范公示批
272 件（validity=公示稿）按批次口径管理，未套 S-006 草案状态标记；
既有 DRAFT 行只覆盖 征求意见中 128 + 修订中 17 = 145 件。

动作（幂等，可重复跑）：

A. documents.jsonl 状态字段登记：validity ∈ {公示稿, 征求意见中,
   修订中（有征求意见稿）} 的 417 件带 `doc_status: "DRAFT"` +
   `doc_status_reason`（登记理由按批次成文）。现行态**无字段**——
   DRAFT 与现行以字段有无区分，恒等式现行计数口径不混入。
   字段插在 full_text 之前，与 scripts/build_drug_corpus.py 组装段
   `_phase5_draft_status` 同源，复跑字节一致。

B. manifest.json：files.documents.jsonl 恒等随动 + 顶层 draft_registry
   节登记（分档计数 + 口径注记）。既有 phase5/history 节不动。

复跑链：python3 scripts/register_draft_corpus.py
      → python3 scripts/build_standards_outputs.py（results DRAFT 行扩至 417）
      → python3 scripts/check_drug_corpus.py（第 11 段验 DRAFT 恒等）
"""
import json
import os
import hashlib
import argparse

HERE = os.path.dirname(os.path.abspath(__file__))
CORPUS = os.path.abspath(os.path.join(HERE, "..", "corpus", "drug-reg-lean"))
AS_OF = "2026-12-15"
TAG = "phase5-closure（item 143）"

# 与 scripts/build_drug_corpus.py `_phase5_draft_status` 同源（单一口径两处共读，
# 改动须同步）：
DRAFT_REASONS = {
    '公示稿': ('S-006 草案状态标记：validity=公示稿——浙江省中药炮制规范'
               '（2026版）拟收载品种公示批（阶段二 ①d 附件2 docx 逐件登记，'
               '正式文本未施行）；item 143 按 DRAFT 口径登记，不计入现行有效数'),
    '征求意见中': ('S-006 草案状态标记：validity=征求意见中——征求意见阶段、'
                   '正式文本待发布；与 results DRAFT 行同源，'
                   'item 143 补状态字段登记'),
    '修订中（有征求意见稿）': ('S-006 草案状态标记：validity=修订中（有征求'
                               '意见稿）——修订进行中有征求意见稿并案；'
                               '与 results DRAFT 行同源，item 143 补状态字段登记'),
}


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def draft_tagged(d):
    """DRAFT 态件重建 dict，doc_status 插在 full_text 之前（字节一致关键）。"""
    v = d.get('validity') or ''
    reason = DRAFT_REASONS.get(v)
    if not reason or d.get('doc_status'):
        return d
    out = {}
    for k, val in d.items():
        if k == 'full_text' and 'doc_status' not in out:
            out['doc_status'] = 'DRAFT'
            out['doc_status_reason'] = reason
        out[k] = val
    if 'doc_status' not in out:      # 无 full_text 键的兜底
        out['doc_status'] = 'DRAFT'
        out['doc_status_reason'] = reason
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=CORPUS)
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docp = os.path.join(C, 'documents.jsonl')
    docs = [json.loads(l) for l in open(docp, encoding='utf-8')]

    tagged = [d for d in docs if d.get('validity') in DRAFT_REASONS]
    counts = {}
    for d in tagged:
        counts[d['validity']] = counts.get(d['validity'], 0) + 1
    new_docs = [draft_tagged(d) for d in docs]
    n_new = sum(1 for a, b in zip(docs, new_docs) if 'doc_status' in b
                and 'doc_status' not in a)
    print('A. 状态字段登记：DRAFT 态共 %d 件（%s），本次新登记 %d 件'
          % (len(tagged), '、'.join('%s %d' % kv for kv in sorted(counts.items())),
             n_new))

    if args.dry_run:
        print('   --dry-run，不落盘')
        return

    with open(docp, 'w', encoding='utf-8', newline='\n') as f:
        for d in new_docs:
            f.write(json.dumps(d, ensure_ascii=False) + '\n')
    raw = open(docp, 'rb').read()
    manp = os.path.join(C, 'manifest.json')
    man = json.load(open(manp, encoding='utf-8'))
    man['files']['documents.jsonl'] = {
        'sha256': sha256_bytes(raw), 'bytes': len(raw), 'records': len(docs)}
    man['draft_registry'] = {
        'as_of': AS_OF, 'item': 143,
        'script': 'scripts/register_draft_corpus.py（生成器组装段同源）',
        'fields': ('documents.jsonl 逐件 doc_status/doc_status_reason——'
                   'DRAFT 态带字段，现行态无字段，以字段有无区分'),
        'counts': dict(sorted(counts.items()), total=len(tagged)),
        'caliber': ('恒等式现行计数口径不动（counts.documents %d 全量含 DRAFT 态，'
                    '现行有效 %d 件经 doc_status 字段有无与 DRAFT 态可区分）；'
                    'results/faults.jsonl DRAFT 行 417 与本登记同源；'
                    '门禁 check_drug_corpus 第 11 段验恒等'
                    % (man['counts']['documents'],
                       sum(1 for d in docs
                           if (d.get('validity') or '') == '现行有效'))),
    }
    json.dump(man, open(manp, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)
    print('   manifest.json files.documents.jsonl 恒等随动 + draft_registry 节登记')
    print('   复跑：build_standards_outputs.py → check_drug_corpus.py')


if __name__ == '__main__':
    main()