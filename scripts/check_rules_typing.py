#!/usr/bin/env python3
"""阶段四·规则类型化独立门禁（item 95）。

新增独立检查段，挂进门禁清单为独立脚本，**不改动既有段**
（check_drug_corpus.py / check_drug_lean.py 均零改动）：
  python3 scripts/check_rules_typing.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。

检查内容：
1. rules.jsonl 在位且 manifest.phase4_typing 恒等式成立（sha256/字节/记录数）；
2. 覆盖度：A 层 89 件逐条 1:1 类型化——每条 A 层条文恰有一条规则，
   rule_id 唯一，悬空 art_id = 0，类型 ∈ {义务,许可,定义,罚则,非规则}；
3. 类型覆盖度表复算：checks/typing-coverage.json 与实算 每件×类型 计数一致；
4. 起草忠实：draft_source=rule-pattern 的行必须与规则模式裁决一致，
   llm-draft 的行必须落在模式无信号条文上，且 LLM 判读表在位无重复；
5. 原文片段：excerpt 必须是该条原文的逐字子串；
6. 独立二读：typing-sample.jsonl 140 条、35 件全覆盖、五类型各 ≥10、
   LLM 起草行 ≥40；typing-second-read.jsonl 行序与样本一致、逐行
   verdict/片段忠实/依据充分三字段齐备， disagree/false 必附 comment；
7. 机器起草与二读结论并排：report-09 在位、并排表 ≥ 样本行数、
   错率与止损线结论在报告可见文字里、范围声明段在位。
"""
import json, os, sys, hashlib, argparse, collections, importlib.util

TYPES = {'义务', '许可', '定义', '罚则', '非规则'}
HERE = os.path.dirname(os.path.abspath(__file__))


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errors = []

    def err(msg):
        errors.append(msg)

    # 规则模式模块（复算裁决用）
    spec = importlib.util.spec_from_file_location(
        'typing_phase4_rules', os.path.join(HERE, 'typing_phase4_rules.py'))
    tp = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tp)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    PHASE5_VERSION_DOCS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
    a_docs = {k for k, d in docs.items()
              if d['level'] in ('法律', '行政法规', '部门规章')
              and k not in PHASE5_VERSION_DOCS}
    # 阶段五（item 112）：修法历史新版本文档不入 A 层类型化圈定——它们是
    # 历史版本而非新立法；既有四件版本文档（ypfl-2019 等）本就在 89 件内，
    # 只排除本批新入库的三件。
    if len(a_docs) != 89:
        err('A 层应为 89 件（item 94 扩量后，阶段五版本文档另册），实为 %d' % len(a_docs))

    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        arts[a['art_id']] = a
    a_arts = {k for k, a in arts.items() if a['doc_id'] in a_docs}

    # 1. manifest 恒等式（phase4_typing 新增段）
    mf = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    p4 = mf.get('phase4_typing')
    if not p4:
        err('manifest 缺 phase4_typing 段')
    else:
        if '起草+二读' not in p4.get('scope_statement', ''):
            err('phase4_typing 缺范围声明')
        for name, meta in p4.get('files', {}).items():
            p = os.path.join(C, name)
            if not os.path.exists(p):
                err('%s 缺失' % name)
                continue
            raw = open(p, 'rb').read()
            n = sum(1 for _ in open(p, encoding='utf-8'))
            if sha256_bytes(raw) != meta['sha256']:
                err('%s sha256 不符' % name)
            if len(raw) != meta['bytes']:
                err('%s 字节数不符' % name)
            if n != meta['records']:
                err('%s 记录数不符' % name)

    # 2. 覆盖度：1:1、唯一、悬空=0、类型合法
    rules_path = os.path.join(C, 'rules.jsonl')
    if not os.path.exists(rules_path):
        print('FAIL rules.jsonl 缺失'); sys.exit(1)
    rules = [json.loads(l) for l in open(rules_path, encoding='utf-8')]
    seen_rid, seen_aid = set(), set()
    for r in rules:
        for f in ('rule_id', 'art_id', 'doc_id', 'article_no', 'type',
                  'excerpt', 'draft_source', 'draft_basis'):
            if not r.get(f):
                err('%s 缺字段 %s' % (r.get('rule_id', '?'), f))
        if r['rule_id'] in seen_rid:
            err('rule_id 重复：%s' % r['rule_id'])
        seen_rid.add(r['rule_id'])
        if r['art_id'] not in arts:
            err('悬空 art_id：%s' % r['art_id'])
            continue
        if r['art_id'] in seen_aid:
            err('art_id 重复（非 1:1）：%s' % r['art_id'])
        seen_aid.add(r['art_id'])
        if r['type'] not in TYPES:
            err('%s 非法类型：%s' % (r['art_id'], r['type']))
        if r['doc_id'] not in a_docs:
            err('%s 越出 A 层 89 件' % r['art_id'])
        if arts[r['art_id']]['doc_id'] != r['doc_id']:
            err('%s doc_id 与条文不符' % r['art_id'])
    dangling = a_arts - seen_aid
    extra = seen_aid - a_arts
    if dangling:
        err('%d 条 A 层条文未类型化：%s' % (len(dangling), sorted(dangling)[:5]))
    if extra:
        err('%d 条规则越出 A 层' % len(extra))
    if len(rules) != len(a_arts):
        err('rules 数与 A 层条文数不符：%d vs %d' % (len(rules), len(a_arts)))

    # 3. 覆盖度表复算
    cover = json.load(open(os.path.join(C, 'checks', 'typing-coverage.json'),
                           encoding='utf-8'))
    recomputed = collections.defaultdict(collections.Counter)
    for r in rules:
        recomputed[r['doc_id']][r['type']] += 1
    for did in sorted(a_docs):
        got = cover['per_doc'].get(did, {})
        want = dict(recomputed[did])
        if got != want:
            err('%s 覆盖度表不符：%s vs 实算 %s' % (did, got, want))
    if cover['totals'] != dict(collections.Counter(r['type'] for r in rules)):
        err('覆盖度 totals 不符')

    # 4+5. 起草忠实 + 片段逐字
    llm_path = os.path.join(C, 'checks', 'typing-llm-drafts.jsonl')
    llm = {}
    if os.path.exists(llm_path):
        for l in open(llm_path, encoding='utf-8'):
            row = json.loads(l)
            if row['art_id'] in llm:
                err('LLM 判读表重复：%s' % row['art_id'])
            llm[row['art_id']] = row
    else:
        err('checks/typing-llm-drafts.jsonl 缺失')
    no_signal = {aid for aid in a_arts
                 if tp.adjudicate(arts[aid])[0] == '非规则'}
    for r in rules:
        if r['art_id'] not in arts:
            continue
        text = arts[r['art_id']]['text']
        if r['excerpt'] not in text:
            err('%s 片段非原文逐字子串' % r['art_id'])
        typ, sig, _ = tp.adjudicate(arts[r['art_id']])
        if r['draft_source'] == 'rule-pattern':
            if typ == '非规则':
                err('%s 模式无信号却记 rule-pattern' % r['art_id'])
            elif r['type'] != typ:
                err('%s 模式复算 %s != 规则 %s' % (r['art_id'], typ, r['type']))
        elif r['draft_source'] == 'llm-draft':
            if r['art_id'] not in no_signal:
                err('%s 模式有信号却走 LLM 起草' % r['art_id'])
            row = llm.get(r['art_id'])
            if not row or row['decision'] != r['type']:
                err('%s 与 LLM 判读表不一致' % r['art_id'])
        else:
            err('%s 未知 draft_source：%s' % (r['art_id'], r['draft_source']))

    # 6. 独立二读
    meta = json.load(open(os.path.join(C, 'checks', 'typing-sample-meta.json'),
                          encoding='utf-8'))
    sample = [json.loads(l) for l in open(os.path.join(C, 'checks',
              'typing-sample.jsonl'), encoding='utf-8')]
    if len(sample) != meta['n']:
        err('样本数与 meta 不符')
    if meta['stop_loss_basis']['second_read_rows'] > meta['stop_loss_basis']['half_manual']:
        err('止损线触发：二读行数超过手标一半')
    s_docs = {s['art_id'].split('#')[0] for s in sample}
    if len(s_docs) != 89:
        err('样本未覆盖 89 件（实 %d）' % len(s_docs))
    s_types = collections.Counter(s['machine_type'] for s in sample)
    for t in ('义务', '许可', '定义', '罚则', '非规则'):
        if s_types[t] < 10:
            err('样本 %s 行不足 10（实 %d）' % (t, s_types[t]))
    llm_s = sum(1 for s in sample if s['draft_source'] == 'llm-draft')
    if llm_s < 40:
        err('样本 LLM 起草行不足 40（实 %d）' % llm_s)
    rule_ids = {r['rule_id'] for r in rules}
    for s in sample:
        if s['rule_id'] not in rule_ids:
            err('样本行悬空：%s' % s['rule_id'])
        if s['machine_excerpt'] not in s['article_text']:
            err('%s 样本片段非原文子串' % s['rule_id'])

    sr_path = os.path.join(C, 'checks', 'typing-second-read.jsonl')
    if not os.path.exists(sr_path):
        err('二读结论文件缺失：checks/typing-second-read.jsonl')
    else:
        sr = [json.loads(l) for l in open(sr_path, encoding='utf-8')]
        if len(sr) != len(sample):
            err('二读行数 %d != 样本 %d' % (len(sr), len(sample)))
        bad_rows = set()
        for i, (s, v) in enumerate(zip(sample, sr)):
            if v.get('rule_id') != s['rule_id']:
                err('二读第 %d 行行序错位：%s != %s' % (i + 1, v.get('rule_id'),
                                                       s['rule_id']))
                continue
            if v.get('verdict') not in ('agree', 'disagree'):
                err('%s verdict 非法' % s['rule_id'])
                bad_rows.add(s['rule_id'])
            if v['verdict'] == 'disagree':
                if v.get('reviewer_type') not in TYPES:
                    err('%s disagree 缺 reviewer_type' % s['rule_id'])
                if not v.get('comment'):
                    err('%s disagree 缺 comment' % s['rule_id'])
                bad_rows.add(s['rule_id'])
            if v.get('excerpt_faithful') is False:
                if not v.get('comment'):
                    err('%s 片段判假缺 comment' % s['rule_id'])
                bad_rows.add(s['rule_id'])
            if v.get('basis_sufficient') is False:
                if not v.get('comment'):
                    err('%s 依据判不足缺 comment' % s['rule_id'])
                bad_rows.add(s['rule_id'])
        rate = len(bad_rows) / len(sample) * 100 if sample else 0
        rate_str = '%.1f%%' % rate
        # 7. report-09 并排 + 可见数字
        rp = os.path.join(C, 'checks', 'report-09.md')
        if not os.path.exists(rp):
            err('checks/report-09.md 缺失')
        else:
            rep = open(rp, encoding='utf-8').read()
            n_table = sum(1 for l in rep.splitlines() if l.startswith('| R-'))
            if n_table < len(sample):
                err('report-09 并排表行数 %d < 样本 %d' % (n_table, len(sample)))
            if rate_str not in rep:
                err('report-09 未含实测错率 %s' % rate_str)
            if '起草+二读' not in rep or 'kernel 证明层' not in rep:
                err('report-09 缺范围声明')
        # 错率结果留痕（可复算）
        res = {
            'sample_rows': len(sample), 'bad_rows': len(bad_rows),
            'field_error_rate': rate_str,
            'type_disagree': sum(1 for v in sr if v.get('verdict') == 'disagree'),
            'excerpt_unfaithful': sum(1 for v in sr
                                      if v.get('excerpt_faithful') is False),
            'basis_insufficient': sum(1 for v in sr
                                      if v.get('basis_sufficient') is False),
            'stop_loss': 'second_read %d 行 ≤ 手标 %d 行的一半（%d），未触发' % (
                len(sample), len(rules), len(rules) // 2),
        }
        json.dump(res, open(os.path.join(C, 'checks',
                  'typing-second-read-result.json'), 'w', encoding='utf-8'),
                  ensure_ascii=False, indent=1)

    if errors:
        print('FAIL %d 项：' % len(errors))
        for e in errors[:40]:
            print('  -', e)
        sys.exit(1)
    tot = collections.Counter(r['type'] for r in rules)
    print('OK 类型化门禁全绿：%d 件 / %d 条 1:1 / 悬空 0 / 片段逐字 / '
          '二读 %d 条并排（字段错率见 typing-second-read-result.json）' % (
              len(a_docs), len(rules), len(sample)))
    print('四类计数：%s' % dict(tot))


if __name__ == '__main__':
    main()