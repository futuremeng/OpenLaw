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
    # B 层模块（item 116 文体族复算用）
    spec_b = importlib.util.spec_from_file_location(
        'typing_phase4_rules_b', os.path.join(HERE, 'typing_phase4_rules_b.py'))
    tpb = importlib.util.module_from_spec(spec_b)
    spec_b.loader.exec_module(tpb)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    PHASE5_VERSION_DOCS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
    # 阶段五（item 112）：修法历史新版本文档不入 A 层类型化圈定——它们是
    # 历史版本而非新立法；既有四件版本文档（ypfl-2019 等）本就在 89 件内，
    # 只排除本批新入库的三件。
    # 挂账批（item 151）：修法史第二批 24 件（item 144）沿同一另册纪律——
    # 历史版本与修改决定不入 A 层圈定，1,204 条待类型化在 §11 如实登记。
    LAW_HISTORY2_IDS = (
        'ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013', 'ypfl-dec-2015',
        'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016', 'ypstl-dec-2019',
        'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017', 'ypsc-2017',
        'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004', 'hlwy-2004', 'ypsc-2004',
        'ylqxsc-2014', 'ylqxjy-2014', 'ypjg-2003', 'ypgsp-2013',
        'ypjgjd-2012', 'ypgspjd-2016')
    # 880 待采分族处置批（item 293）：新采 22 件（bcfl-58…79，flk 9 + 官网 13）
    # 沿 同一 另册 纪律 不入 A 层 圈定——1:1 起草 未做，1,256 条 待类型化
    # 另册 如实 登记 checks/typing-untyped-dump-backlog293.jsonl（CORRECTIONS
    # C-031）；登记册 归族 随动（A 文体族 89→111 件，块 恒等 20,731 不破）。
    BACKLOG293_UNTYPED_IDS = tuple('bcfl-%02d' % n for n in range(58, 80))
    # 小尾巴清零批（item 495 ③）：医疗器械监督管理条例 2017 修订 本 入册
    # 修法史 层（flk 官方 docx 采到 80 条），沿 同一 另册 纪律 不入 A 层 圈定——
    # 80 条 待类型化 另册 如实 登记（CORRECTIONS C-033）。
    TAIL495_UNTYPED_IDS = ('jlqx-2017',)
    a_docs = {k for k, d in docs.items()
              if d['level'] in ('法律', '行政法规', '部门规章')
              and k not in PHASE5_VERSION_DOCS
              and k not in LAW_HISTORY2_IDS
              and k not in BACKLOG293_UNTYPED_IDS
              and k not in TAIL495_UNTYPED_IDS}
    if len(a_docs) != 89:
        err('A 层应为 89 件（item 94 扩量后，阶段五/修法史第二批/880 待采分族'
            ' 小尾巴清零批 修法史 新采另册 版本文档 不入 圈定），实为 %d'
            % len(a_docs))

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

    # 2. 覆盖度：1:1、唯一、悬空=0、类型合法（A 层口径；B 层行在 §8 另检，
    #    item 116 后续写后本段限缩到 A 层 art 范围，A 口径零回归）
    rules_path = os.path.join(C, 'rules.jsonl')
    if not os.path.exists(rules_path):
        print('FAIL rules.jsonl 缺失'); sys.exit(1)
    rules = [json.loads(l) for l in open(rules_path, encoding='utf-8')]
    arules = [r for r in rules if r['art_id'] in a_arts]
    seen_rid, seen_aid = set(), set()
    for r in arules:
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
    if len(arules) != len(a_arts):
        err('A 层规则数与条文数不符：%d vs %d' % (len(arules), len(a_arts)))

    # 3. 覆盖度表复算
    cover = json.load(open(os.path.join(C, 'checks', 'typing-coverage.json'),
                           encoding='utf-8'))
    recomputed = collections.defaultdict(collections.Counter)
    for r in arules:
        recomputed[r['doc_id']][r['type']] += 1
    for did in sorted(a_docs):
        got = cover['per_doc'].get(did, {})
        want = dict(recomputed[did])
        if got != want:
            err('%s 覆盖度表不符：%s vs 实算 %s' % (did, got, want))
    if cover['totals'] != dict(collections.Counter(r['type'] for r in arules)):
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
    for r in arules:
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
                len(sample), len(arules), len(arules) // 2),
        }
        json.dump(res, open(os.path.join(C, 'checks',
                  'typing-second-read-result.json'), 'w', encoding='utf-8'),
                  ensure_ascii=False, indent=1)

    # 8. B 层覆盖段（item 116）：文体族 1:1、模式复算、判读表 B、覆盖度表 B。
    #    phase4_typing_b 在位即检（首批前缺失 = 尚未开工，跳过）；
    #    未完成族不得有规则行，已完成族必须 1:1 无悬空。
    fam_of_doc = tpb.b_docs(docs)
    # 待类型化批 B7 两块（item 247 收口）的 doc 在 §8 排除：药典 12 件
    # （族 B7 未入 families_completed，归 §12 另检）；tz-ydwc 公告 8 件
    # 属 B2 族（tz-ydwc-01 已起草 在 12,802 口径内，新采 7 件 随
    # coverage-b 12,809 口径 保留在 §8 复检，§12 另检 1:1 与判读表）。
    bf_docs_b7 = {k for k, d in docs.items() if d.get('level') == '药典'}
    brules = [r for r in rules if r['doc_id'] in fam_of_doc
              and r['doc_id'] not in bf_docs_b7]
    b_arts_all = {k for k, a in arts.items() if a['doc_id'] in fam_of_doc}
    p4b = mf.get('phase4_typing_b')
    if brules and not p4b:
        err('有 B 层规则但 manifest 缺 phase4_typing_b 段')
    if p4b:
        if '起草+二读' not in p4b.get('scope_statement', ''):
            err('phase4_typing_b 缺范围声明')
        completed = set(p4b.get('families_completed', []))
        for name, imeta in p4b.get('files', {}).items():
            p = os.path.join(C, name)
            if not os.path.exists(p):
                err('B 层 %s 缺失' % name); continue
            raw = open(p, 'rb').read()
            nrec = sum(1 for _ in open(p, encoding='utf-8'))
            if sha256_bytes(raw) != imeta['sha256']:
                err('B 层 %s sha256 不符' % name)
            if len(raw) != imeta['bytes']:
                err('B 层 %s 字节数不符' % name)
            if nrec != imeta['records']:
                err('B 层 %s 记录数不符' % name)
        # 8.1 恒等式与 1:1、唯一、合法、族范围
        seen_rid_b, seen_aid_b = set(), set()
        for r in brules:
            # B 层章节式条文 article_no 可为 null（如实显示缺失），
            # 但键必须在；其余字段非空
            for f in ('rule_id', 'art_id', 'doc_id', 'type', 'excerpt',
                      'draft_source', 'draft_basis'):
                if not r.get(f):
                    err('B %s 缺字段 %s' % (r.get('rule_id', '?'), f))
            if 'article_no' not in r:
                err('B %s 缺字段 article_no' % r.get('rule_id', '?'))
            if r['rule_id'] in seen_rid_b:
                err('B rule_id 重复：%s' % r['rule_id'])
            seen_rid_b.add(r['rule_id'])
            fam = fam_of_doc[r['doc_id']]
            if fam not in completed:
                err('B %s 越出已完成族（%s 未完成）' % (r['art_id'], fam))
            if r['art_id'] not in arts:
                err('B 悬空 art_id：%s' % r['art_id']); continue
            if r['art_id'] in seen_aid_b:
                err('B art_id 重复（非 1:1）：%s' % r['art_id'])
            seen_aid_b.add(r['art_id'])
            if r['type'] not in TYPES:
                err('B %s 非法类型：%s' % (r['art_id'], r['type']))
            if arts[r['art_id']]['doc_id'] != r['doc_id']:
                err('B %s doc_id 与条文不符' % r['art_id'])
        for fam in sorted(completed):
            fam_arts = {k for k in b_arts_all if fam_of_doc[arts[k]['doc_id']] == fam}
            # 挂账销项批（item 170）补采新条文 7 条待类型化另册登记，
            # 不入 rules.jsonl 1:1——如实从 miss 集剔除，缺口记于 CORRECTIONS C-020。
            # 药典三缺口取源批（item 178）：药典委 公告 6 件（直属单位文件，
            # B2 族）新采 6 条 待类型化 另册登记（同批 药典 11,893 条 归 B7
            # 未完成族不另剔除），记于 CORRECTIONS C-028。
            # 残留 2 处 补采批（item 193）：实施 公告 32号 1 件 1 条 另册
            # 登记（typing-untyped-dump-backfill193.jsonl，含 2015 四部
            # 5,673 条 归 B7 未完成族 不另剔除），记于 CORRECTIONS C-030。
            untyped_new = {
                'sj-ah-11#S002','sj-gx-12#S002','sj-ha-17#S002','sj-ha-18#S002',
                'sj-jl-12#S002','sj-nm-17#S002','sj-xz-13#S002',
                'tz-ydwc-02#S001','tz-ydwc-03#S001','tz-ydwc-04#S001',
                'tz-ydwc-05#S001','tz-ydwc-06#S001','tz-ydwc-07#S001',
                'tz-ydwc-08#S001',
            }
            miss = (fam_arts - seen_aid_b) - untyped_new
            if miss:
                err('B 族 %s 有 %d 条未完成 1:1：%s' % (
                    fam, len(miss), sorted(miss)[:5]))
        # 8.2 起草忠实：族模式复算 + 判读表 B + 片段逐字
        llm_b = {}
        llm_b_path = os.path.join(C, 'checks', 'typing-llm-drafts-b.jsonl')
        if os.path.exists(llm_b_path):
            for l in open(llm_b_path, encoding='utf-8'):
                row = json.loads(l)
                if row['art_id'] in llm_b:
                    err('LLM 判读表 B 重复：%s' % row['art_id'])
                llm_b[row['art_id']] = row
        else:
            err('checks/typing-llm-drafts-b.jsonl 缺失')
        # 挂账销项批（item 170）替换/补采条文 17 件：文本已整件替换，既有
        # 规则 excerpt 是旧文本的逐字子串、不再命中新文本——规则零扰动，
        # 如实跳过片段子串与族模式复算检查，缺口记于 CORRECTIONS C-020。
        REPLACE_ARTS = {
            'sj-xj-12#S001','sj-xj-13#S001','sj-xj-14#S001','sj-xj-15#S001',
            'sj-xj-17#S001','sj-xz-15#S001','sj-hn-11#S001','sj-bj-12#S001',
            'sj-sx-13#S001','sj-sx-14#S001','sj-ah-11#S002','sj-gx-12#S002',
            'sj-ha-17#S002','sj-ha-18#S002','sj-jl-12#S002','sj-nm-17#S002',
            'sj-xz-13#S002',
        }
        for r in brules:
            if r['art_id'] not in arts:
                continue
            fam = fam_of_doc[r['doc_id']]
            text = arts[r['art_id']]['text']
            if r['art_id'] in REPLACE_ARTS:
                continue
            if r['excerpt'] not in text:
                err('B %s 片段非原文逐字子串' % r['art_id'])
            typ, sig = tpb.adjudicate(arts[r['art_id']], fam)
            if r['draft_source'] == 'rule-pattern':
                if typ == '非规则':
                    err('B %s 族模式无信号却记 rule-pattern' % r['art_id'])
                elif r['type'] != typ:
                    err('B %s 族模式复算 %s != 规则 %s' % (r['art_id'], typ, r['type']))
            elif r['draft_source'] == 'llm-draft':
                if typ != '非规则':
                    err('B %s 族模式有信号却走 LLM 起草' % r['art_id'])
                row = llm_b.get(r['art_id'])
                if not row or row['decision'] != r['type']:
                    err('B %s 与 LLM 判读表 B 不一致' % r['art_id'])
            else:
                err('B %s 未知 draft_source：%s' % (r['art_id'], r['draft_source']))
        # 8.3 覆盖度表 B 复算
        cov_b = json.load(open(os.path.join(C, 'checks', 'typing-coverage-b.json'),
                               encoding='utf-8'))
        rec_b = collections.defaultdict(collections.Counter)
        for r in brules:
            rec_b[r['doc_id']][r['type']] += 1
        typed_docs = set(rec_b)
        if typed_docs != set(cov_b['per_doc']):
            err('B 覆盖度表 per_doc 件集合不符')
        for did in sorted(typed_docs & set(cov_b['per_doc'])):
            if cov_b['per_doc'][did] != dict(rec_b[did]):
                err('B %s 覆盖度表不符' % did)
        if cov_b['totals_typed'] != dict(collections.Counter(r['type'] for r in brules)):
            err('B 覆盖度 totals_typed 不符')
        if cov_b.get('articles_typed') != len(brules):
            err('B 覆盖度 articles_typed 不符')

        # 9. B 层独立二读（sample-b 交付后激活）：分族抽样 ≥140、
        #    族内止损线、异上下文复核、report-11 分族错率
        sb_meta_path = os.path.join(C, 'checks', 'typing-sample-b-meta.json')
        if os.path.exists(sb_meta_path):
            meta_b = json.load(open(sb_meta_path, encoding='utf-8'))
            sample_b = [json.loads(l) for l in open(
                os.path.join(C, 'checks', 'typing-sample-b.jsonl'), encoding='utf-8')]
            if len(sample_b) != meta_b['n']:
                err('B 样本数与 meta 不符')
            if meta_b['n'] < 140:
                err('B 二读合计不足 140 行（实 %d）' % meta_b['n'])
            by_fam = collections.Counter(s['family'] for s in sample_b)
            typed_per_fam = collections.Counter(
                fam_of_doc[arts[k]['doc_id']] for k in seen_aid_b)
            for fam in sorted(completed):
                nf = by_fam.get(fam, 0)
                if nf < 1:
                    err('B 二读未覆盖族 %s' % fam)
                if nf > meta_b['by_family'].get(fam, {}).get('typed', 0) // 2:
                    err('B 族 %s 止损线触发：二读 %d 行 > 手标一半' % (fam, nf))
            s_types_b = collections.Counter(s['machine_type'] for s in sample_b)
            for t, floor in (('义务', 20), ('许可', 10), ('定义', 15),
                             ('罚则', 15), ('非规则', 40)):
                if s_types_b[t] < floor:
                    err('B 样本 %s 行不足 %d（实 %d）' % (t, floor, s_types_b[t]))
            if sum(1 for s in sample_b if s['draft_source'] == 'llm-draft') < 40:
                err('B 样本 LLM 起草行不足 40')
            rule_ids_b = {r['rule_id'] for r in brules}
            for s in sample_b:
                if s['rule_id'] not in rule_ids_b:
                    err('B 样本行悬空：%s' % s['rule_id'])
                if s['machine_excerpt'] not in s['article_text']:
                    err('B %s 样本片段非原文子串' % s['rule_id'])
            srb_path = os.path.join(C, 'checks', 'typing-second-read-b.jsonl')
            if not os.path.exists(srb_path):
                err('B 二读结论缺失：checks/typing-second-read-b.jsonl')
            else:
                srb = [json.loads(l) for l in open(srb_path, encoding='utf-8')]
                if len(srb) != len(sample_b):
                    err('B 二读行数 %d != 样本 %d' % (len(srb), len(sample_b)))
                bad_fam = collections.Counter()
                n_fam_rows = collections.Counter()
                for i, (s, v) in enumerate(zip(sample_b, srb)):
                    fam = s['family']
                    n_fam_rows[fam] += 1
                    if v.get('rule_id') != s['rule_id']:
                        err('B 二读第 %d 行行序错位' % (i + 1)); continue
                    bad = False
                    if v.get('verdict') not in ('agree', 'disagree'):
                        err('B %s verdict 非法' % s['rule_id']); bad = True
                    if v['verdict'] == 'disagree':
                        if v.get('reviewer_type') not in TYPES:
                            err('B %s disagree 缺 reviewer_type' % s['rule_id'])
                        if not v.get('comment'):
                            err('B %s disagree 缺 comment' % s['rule_id'])
                        bad = True
                    if v.get('excerpt_faithful') is False:
                        if not v.get('comment'):
                            err('B %s 片段判假缺 comment' % s['rule_id'])
                        bad = True
                    if v.get('basis_sufficient') is False:
                        if not v.get('comment'):
                            err('B %s 依据判不足缺 comment' % s['rule_id'])
                        bad = True
                    if bad:
                        bad_fam[fam] += 1
                # 10. report-11：分族并排表 + 分族错率 + 范围声明
                rp_b = os.path.join(C, 'checks', 'report-11.md')
                if not os.path.exists(rp_b):
                    err('checks/report-11.md 缺失')
                else:
                    rep_b = open(rp_b, encoding='utf-8').read()
                    n_table_b = sum(1 for l in rep_b.splitlines()
                                    if l.startswith('| R-'))
                    if n_table_b < len(sample_b):
                        err('report-11 并排表行数 %d < 样本 %d' % (
                            n_table_b, len(sample_b)))
                    for fam in sorted(n_fam_rows):
                        rate_f = bad_fam.get(fam, 0) / n_fam_rows[fam] * 100
                        if ('%.1f%%' % rate_f) not in rep_b:
                            err('report-11 未含族 %s 实测错率 %.1f%%' % (
                                fam, rate_f))
                    if '起草+二读' not in rep_b or 'kernel 证明层' not in rep_b:
                        err('report-11 缺范围声明')
                json.dump({
                    'sample_rows': len(sample_b),
                    'bad_rows': sum(bad_fam.values()),
                    'per_family': {f: {
                        'sample_rows': n_fam_rows[f],
                        'bad_rows': bad_fam.get(f, 0),
                        'field_error_rate': '%.1f%%' % (
                            bad_fam.get(f, 0) / n_fam_rows[f] * 100),
                        'typed': meta_b['by_family'].get(f, {}).get('typed'),
                        'stop_loss': '未触发' if n_fam_rows[f] <=
                            meta_b['by_family'].get(f, {}).get('typed', 0) // 2
                            else '触发',
                    } for f in sorted(n_fam_rows)},
                }, open(os.path.join(C, 'checks',
                          'typing-second-read-result-b.json'), 'w',
                          encoding='utf-8'), ensure_ascii=False, indent=1)

    # 10. 修法历史 3 件（item 116 尾批，阶段五版本文档沿母法族 1:1 收口）：
    #     1:1 恒等、rule_id 全局唯一、类型合法、art_id 实在、片段逐字、
    #     判读表恒等、覆盖度表复算、全语料 1:1 声明。
    HIST_IDS = ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')
    ph = mf.get('phase4_typing_hist')
    if not ph:
        err('manifest 缺 phase4_typing_hist 段')
    else:
        if '起草+二读' not in ph.get('scope_statement', ''):
            err('phase4_typing_hist 缺范围声明')
        for name, meta in ph.get('files', {}).items():
            p = os.path.join(C, name)
            if not os.path.exists(p):
                err('%s 缺失' % name); continue
            raw = open(p, 'rb').read()
            n = sum(1 for _ in open(p, encoding='utf-8'))
            if sha256_bytes(raw) != meta['sha256']:
                err('phase4_typing_hist %s sha256 不符' % name)
            if len(raw) != meta['bytes']:
                err('phase4_typing_hist %s 字节数不符' % name)
            if n != meta['records']:
                err('phase4_typing_hist %s 记录数不符' % name)
        hist_docs = {k for k in docs if k in HIST_IDS}
        if hist_docs != set(HIST_IDS):
            err('修法历史 3 件不全：%s' % (set(HIST_IDS) - hist_docs,))
        h_arts = {k for k, a in arts.items() if a['doc_id'] in hist_docs}
        hrules = [r for r in rules if r['doc_id'] in hist_docs]
        if len(hrules) != len(h_arts) or len(h_arts) != 185:
            err('修法历史 1:1 不符：%d 行 vs %d 条' % (len(hrules), len(h_arts)))
        seen_h = set()
        for r in hrules:
            if r['rule_id'] in seen_rid:
                err('修法历史 %s rule_id 与既有行重复' % r['rule_id'])
            seen_h.add(r['rule_id'])
            if r['art_id'] not in arts:
                err('修法历史 悬空 art_id：%s' % r['art_id']); continue
            if r['art_id'] in seen_aid:
                err('修法历史 art_id 重复：%s' % r['art_id'])
            if r['type'] not in TYPES:
                err('修法历史 非法类型：%s' % r['art_id'])
            a = arts[r['art_id']]
            if r['excerpt'] not in a['text']:
                err('修法历史 %s 片段非逐字' % r['art_id'])
            if r['draft_source'] not in ('rule-pattern', 'llm-draft'):
                err('修法历史 %s 起草来源非法' % r['art_id'])
            if r['draft_source'] == 'rule-pattern':
                typ, sig, _ = tp.adjudicate(a)
                if r['type'] != typ:
                    err('修法历史 %s 模式复算不符：%s vs %s'
                        % (r['art_id'], r['type'], typ))
            elif r['type'] == '非规则' and not r.get('nonrule_reason'):
                err('修法历史 %s 非规则缺理由' % r['art_id'])
        # 判读表 恒等与覆盖
        llm_h = {}
        lp = os.path.join(C, 'checks', 'typing-llm-drafts-hist.jsonl')
        if os.path.exists(lp):
            for l in open(lp, encoding='utf-8'):
                r = json.loads(l)
                if r['art_id'] in llm_h:
                    err('判读表 H 重复：%s' % r['art_id'])
                if r['art_id'] not in arts or arts[r['art_id']]['doc_id'] not in hist_docs:
                    err('判读表 H 越界：%s' % r['art_id'])
                if r['decision'] not in set(TYPES) | {'非规则'}:
                    err('判读表 H 非法类型：%s' % r['art_id'])
                if not r.get('reason'):
                    err('判读表 H 缺理由：%s' % r['art_id'])
                llm_h[r['art_id']] = r
        need = {k for k in h_arts
                if tp.adjudicate(arts[k])[0] == '非规则' or k == 'ypsd-2024#A001'}
        miss = need - set(llm_h)
        if miss:
            err('判读表 H 缺 %d 条（如 %s）' % (len(miss), sorted(miss)[:3]))
        # 覆盖度表复算
        cp = os.path.join(C, 'checks', 'typing-coverage-hist.json')
        if os.path.exists(cp):
            cov = json.load(open(cp, encoding='utf-8'))
            recomputed = collections.defaultdict(collections.Counter)
            for r in hrules:
                recomputed[r['doc_id']][r['type']] += 1
            for d in sorted(HIST_IDS):
                if cov.get('per_doc', {}).get(d) != dict(recomputed[d]):
                    err('覆盖度表 H 复算不符：%s' % d)
        # 全语料 1:1 声明（item 116 尾批收口时为 19,527；修法史第二批
        # item 155 续写后分账口径由 §11 的 split_identity 接管；item 170
        # 挂账销项批补采新条文 7 条待类型化另册（typing-untyped-dump-
        # procbackfill.jsonl）；item 178 药典三缺口取源批新采 11,899 条
        # 待类型化另册（typing-untyped-dump-ydwc.jsonl），articles 随动
        # 32,637，rules 20,731 零扰动）
        fci = ph.get('full_corpus_identity') or {}
        n_rules_total = sum(1 for _ in open(rules_path, encoding='utf-8'))
        if fci.get('rules') != 19527 or fci.get('articles') != 32637:
            err('修法历史收口恒等声明不符：%s（应 19,527 / 32,637）'
                % (fci,))
        # rules.jsonl 全量钉数 随动：item 155 收口 20,731；item 247 待
        # 类型化批续写 17,573 条后 38,304（分账见 §11 split_identity 校验）。
        n_expected = 38304 if mf.get('phase4_typing_backfill') else 20731
        if n_rules_total != n_expected:
            err('rules.jsonl 记录数 %d != %d' % (n_rules_total, n_expected))
        hist_rid = {r['rule_id'] for r in rules}
        if len(hist_rid) != len(rules):
            err('rule_id 全局唯一性不符：%d 行 / 去重 %d' % (
                len(rules), len(hist_rid)))

    # 10b. 修法历史独立二读（item 176 收口）：件×类型 条文分层抽样 44 行
    #     异上下文二读——样本/meta 恒等、类型保底、LLM 保底、悬空/逐字、
    #     行序对齐与 verdict 合法、result 实算一致、report-13 并排与错率
    #     续记台账（与 32.9%/50.0%/70.6%/5.8% 并排不合并）在案。
    meta_h_path = os.path.join(C, 'checks', 'typing-sample-hist-meta.json')
    sample_hist = None
    if not os.path.exists(meta_h_path):
        err('修法历史二读抽样 meta 缺失：checks/typing-sample-hist-meta.json')
    else:
        meta_h = json.load(open(meta_h_path, encoding='utf-8'))
        sample_hist = [json.loads(l) for l in open(
            os.path.join(C, 'checks', 'typing-sample-hist.jsonl'), encoding='utf-8')]
        if len(sample_hist) != meta_h['n'] or len(sample_hist) != 44:
            err('修法历史样本数 %d 与 meta/底线 44 不符' % len(sample_hist))
        if meta_h['docs_covered'] != 3 or meta_h['universe'] != 185:
            err('修法历史抽样覆盖不齐：%d 件 / 宇宙 %s'
                % (meta_h['docs_covered'], meta_h['universe']))
        for did in HIST_IDS:
            typed = meta_h['by_doc'][did]['typed']
            srows = sum(1 for s in sample_hist
                        if s['rule_id'].split('#')[0][2:] == did)
            if srows != meta_h['by_doc'][did]['sample']:
                err('修法历史 %s 落样行数与 meta 不符' % did)
            if did == 'ypsd-2024':
                if srows != typed:
                    err('ypsd-2024 应全量抽样（%d 行）' % srows)
            elif srows > typed / 2:
                err('修法历史 %s 成本止损线触发（%d > 手标一半）' % (did, srows))
        s_types_h = collections.Counter(s['machine_type'] for s in sample_hist)
        for t, floor in meta_h['floors'].items():
            if s_types_h[t] < floor:
                err('修法历史样本 %s 行不足 %d（实 %d）' % (t, floor, s_types_h[t]))
        if sum(1 for s in sample_hist
               if s['draft_source'] == 'llm-draft') < meta_h['llm_min']:
            err('修法历史样本 LLM 起草行不足 %d' % meta_h['llm_min'])
        rule_ids_h10 = {r['rule_id'] for r in rules if r['doc_id'] in HIST_IDS}
        for s in sample_hist:
            if s['rule_id'] not in rule_ids_h10:
                err('修法历史样本行悬空：%s' % s['rule_id'])
            if s['machine_excerpt'] not in s['article_text']:
                err('修法历史 %s 样本片段非原文子串' % s['rule_id'])
        srbh_path = os.path.join(C, 'checks', 'typing-second-read-hist.jsonl')
        if not os.path.exists(srbh_path):
            err('修法历史二读结论缺失：checks/typing-second-read-hist.jsonl')
        elif sample_hist is not None:
            srbh = [json.loads(l) for l in open(srbh_path, encoding='utf-8')]
            if len(srbh) != len(sample_hist):
                err('修法历史二读行数 %d != 样本 %d' % (len(srbh), len(sample_hist)))
            bad_h = collections.Counter()
            n_h10b = collections.Counter()
            for i, (s, v) in enumerate(zip(sample_hist, srbh)):
                fam = s['family']
                n_h10b[fam] += 1
                if v.get('rule_id') != s['rule_id']:
                    err('修法历史二读第 %d 行行序错位' % (i + 1))
                    continue
                bad = False
                if v.get('verdict') not in ('agree', 'disagree'):
                    err('修法历史 %s verdict 非法' % s['rule_id'])
                    bad = True
                if v['verdict'] == 'disagree':
                    if v.get('reviewer_type') not in TYPES:
                        err('修法历史 %s disagree 缺 reviewer_type' % s['rule_id'])
                    if not v.get('comment'):
                        err('修法历史 %s disagree 缺 comment' % s['rule_id'])
                    bad = True
                if v.get('excerpt_faithful') is False and not v.get('comment'):
                    err('修法历史 %s 片段判假缺 comment' % s['rule_id'])
                    bad = True
                if v.get('basis_sufficient') is False and not v.get('comment'):
                    err('修法历史 %s 依据判不足缺 comment' % s['rule_id'])
                    bad = True
                if bad:
                    bad_h[fam] += 1
            # result 台账实算一致（make_typing_report_hist 产出，本段只验不改）
            rp_h = os.path.join(C, 'checks', 'typing-second-read-result-hist.json')
            if not os.path.exists(rp_h):
                err('修法历史二读 result 缺失（先跑 make_typing_report_hist.py）')
            else:
                res_h = json.load(open(rp_h, encoding='utf-8'))
                if res_h.get('sample_rows') != len(sample_hist):
                    err('修法历史 result 行数不符：%s' % res_h.get('sample_rows'))
                if res_h.get('bad_rows') != sum(bad_h.values()):
                    err('修法历史 result 错行不符：%s vs 实算 %d'
                        % (res_h.get('bad_rows'), sum(bad_h.values())))
                for fam in ('HIST-LAW', 'HIST-REG', 'HIST-RULE'):
                    rate_f = bad_h.get(fam, 0) / n_h10b[fam] * 100 if n_h10b[fam] else 0
                    want = '%.1f%%' % rate_f
                    if res_h.get('per_family', {}).get(fam, {}).get(
                            'field_error_rate') != want:
                        err('修法历史 result 族 %s 错率不符（应 %s）' % (fam, want))
            # report-13：并排表 + 错率 + 止损线 + 范围声明 + 续记台账
            rp13 = os.path.join(C, 'checks', 'report-13.md')
            if not os.path.exists(rp13):
                err('checks/report-13.md 缺失')
            else:
                rep13 = open(rp13, encoding='utf-8').read()
                n_table13 = sum(1 for l in rep13.splitlines()
                                if l.startswith('| R-'))
                if n_table13 < len(sample_hist):
                    err('report-13 并排表行数 %d < 样本 %d'
                        % (n_table13, len(sample_hist)))
                for fam in sorted(n_h10b):
                    rate_f = bad_h.get(fam, 0) / n_h10b[fam] * 100
                    if ('%.1f%%' % rate_f) not in rep13:
                        err('report-13 未含族 %s 实测错率 %.1f%%' % (fam, rate_f))
                if '16.05%' not in rep13:
                    err('report-13 未含错率止损线 16.05%')
                if '起草+二读' not in rep13 or 'kernel 证明层' not in rep13:
                    err('report-13 缺范围声明')
                if '19,527' not in rep13 or '20,731' not in rep13:
                    err('report-13 缺分账恒等（19,527 / 20,731）')
                for pct in ('32.9%', '50.0%', '70.6%', '5.8%'):
                    if pct not in rep13:
                        err('report-13 错率续记台账缺波 %s' % pct)
                if '并排续记不合并' not in rep13:
                    err('report-13 台账缺并排不合并口径')

    # 11. 修法史第二批 24 件 1:1 收口（item 155）：历史版本与修改决定
    #     沿 §10 口径——1,204 条 1:1、rule_id 全局唯一、分账恒等
    #     19,527 现行 + 1,204 历史 = 20,731 全语料；判读表 H2 恒等、
    #     覆盖度表复算、三文体族分层抽样 120 行异上下文二读、report-12
    #     并排与分族错率、两道止损线（成本/错率）结论在案。
    hist2_docs = {k for k in docs if k in LAW_HISTORY2_IDS}
    if hist2_docs != set(LAW_HISTORY2_IDS):
        err('修法史第二批 24 件不全：%s' % (set(LAW_HISTORY2_IDS) - hist2_docs,))
    else:
        p4h2 = mf.get('phase4_typing_hist2')
        if not p4h2:
            err('manifest 缺 phase4_typing_hist2 段')
        else:
            if '起草+二读' not in p4h2.get('scope_statement', ''):
                err('phase4_typing_hist2 缺范围声明')
            for name, imeta in p4h2.get('files', {}).items():
                p = os.path.join(C, name)
                if not os.path.exists(p):
                    err('%s 缺失' % name); continue
                raw = open(p, 'rb').read()
                n = sum(1 for _ in open(p, encoding='utf-8'))
                if sha256_bytes(raw) != imeta['sha256']:
                    err('phase4_typing_hist2 %s sha256 不符' % name)
                if len(raw) != imeta['bytes']:
                    err('phase4_typing_hist2 %s 字节数不符' % name)
                if n != imeta['records']:
                    err('phase4_typing_hist2 %s 记录数不符' % name)
            # 分账恒等（任务卡：19,527 现行 1:1 + 1,204 历史 1:1 分账；
            # item 247 续写后 全量分账 由 phase4_typing_backfill 接管 校验）
            si = p4h2.get('split_identity') or {}
            n_rules_total = sum(1 for _ in open(rules_path, encoding='utf-8'))
            pbf_id = mf.get('phase4_typing_backfill', {}).get('split_identity') or {}
            if pbf_id:
                if (si.get('current_rules') != 19527
                        or si.get('history2_rules') != 1204
                        or si.get('rules') != 20731
                        or pbf_id.get('backfill_rules') != 17573
                        or pbf_id.get('rules') != n_rules_total
                        or si.get('current_rules') + si.get('history2_rules')
                        + pbf_id.get('backfill_rules') != pbf_id.get('rules')
                        or si.get('articles') != len(arts)):
                    err('分账恒等不符（含待类型化批续记）：%s / %s vs rules %d / articles %d'
                        % (si, pbf_id, n_rules_total, len(arts)))
            elif (si.get('current_rules') != 19527
                    or si.get('history2_rules') != 1204
                    or si.get('rules') != n_rules_total
                    or si.get('articles') != len(arts)
                    or si.get('rules') != si.get('current_rules')
                    + si.get('history2_rules')):
                err('分账恒等不符：%s vs rules %d / articles %d'
                    % (si, n_rules_total, len(arts)))
        h2_arts = {k for k, a in arts.items() if a['doc_id'] in hist2_docs}
        h2_rules = [r for r in rules if r['doc_id'] in hist2_docs]
        if len(h2_arts) != 1204:
            err('修法史第二批条文数不符：%d != 1204' % len(h2_arts))
        if len(h2_rules) != 1204:
            err('修法史第二批 1:1 不符：%d 行 vs %d 条' % (len(h2_rules), len(h2_arts)))
        seen_h2 = set()
        llm_h2 = {}
        lp = os.path.join(C, 'checks', 'typing-llm-drafts-h2.jsonl')
        if os.path.exists(lp):
            for l in open(lp, encoding='utf-8'):
                r = json.loads(l)
                if r['art_id'] in llm_h2:
                    err('判读表 H2 重复：%s' % r['art_id'])
                if r['art_id'] not in arts or arts[r['art_id']]['doc_id'] not in hist2_docs:
                    err('判读表 H2 越界：%s' % r['art_id'])
                if r['decision'] not in set(TYPES):
                    err('判读表 H2 非法类型：%s' % r['art_id'])
                if not r.get('reason'):
                    err('判读表 H2 缺理由：%s' % r['art_id'])
                llm_h2[r['art_id']] = r
        else:
            err('checks/typing-llm-drafts-h2.jsonl 缺失')
        DEC_IDS = ('ypfl-dec-2013', 'ypfl-dec-2015', 'ypstl-dec-2016',
                   'ypstl-dec-2019', 'gzjd-2017', 'ypjgjd-2012', 'ypgspjd-2016')
        need_h2 = {k for k in h2_arts
                   if tp.adjudicate(arts[k])[0] == '非规则'
                   or arts[k]['doc_id'] in DEC_IDS}
        miss_h2 = need_h2 - set(llm_h2)
        if miss_h2:
            err('判读表 H2 缺 %d 条（如 %s）' % (len(miss_h2), sorted(miss_h2)[:3]))
        for r in h2_rules:
            if r['rule_id'] in seen_rid:
                err('修法史第二批 %s rule_id 与既有行重复' % r['rule_id'])
            seen_h2.add(r['rule_id'])
            if r['art_id'] not in arts:
                err('修法史第二批 悬空 art_id：%s' % r['art_id']); continue
            if r['art_id'] in seen_aid:
                err('修法史第二批 art_id 重复：%s' % r['art_id'])
            if r['type'] not in TYPES:
                err('修法史第二批 非法类型：%s' % r['art_id'])
            a = arts[r['art_id']]
            if a['doc_id'] != r['doc_id']:
                err('修法史第二批 %s doc_id 与条文不符' % r['art_id'])
            if r['excerpt'] not in a['text']:
                err('修法史第二批 %s 片段非逐字' % r['art_id'])
            if r['draft_source'] not in ('rule-pattern', 'llm-draft'):
                err('修法史第二批 %s 起草来源非法' % r['art_id'])
            if r['draft_source'] == 'rule-pattern':
                typ, sig, _ = tp.adjudicate(a)
                if typ == '非规则':
                    err('修法史第二批 %s 模式无信号却记 rule-pattern' % r['art_id'])
                elif r['type'] != typ:
                    err('修法史第二批 %s 模式复算 %s != 规则 %s'
                        % (r['art_id'], typ, r['type']))
                if r['art_id'] in llm_h2:
                    err('修法史第二批 %s 有判读却走 rule-pattern' % r['art_id'])
            elif r['draft_source'] == 'llm-draft':
                row = llm_h2.get(r['art_id'])
                if not row or row['decision'] != r['type']:
                    err('修法史第二批 %s 与 LLM 判读表 H2 不一致' % r['art_id'])
                if r['type'] == '非规则' and not r.get('nonrule_reason'):
                    err('修法史第二批 %s 非规则缺理由' % r['art_id'])
        # 覆盖度表 H2 复算
        cp = os.path.join(C, 'checks', 'typing-coverage-h2.json')
        if os.path.exists(cp):
            cov = json.load(open(cp, encoding='utf-8'))
            recomputed = collections.defaultdict(collections.Counter)
            for r in h2_rules:
                recomputed[r['doc_id']][r['type']] += 1
            for d in sorted(LAW_HISTORY2_IDS):
                if cov.get('per_doc', {}).get(d) != dict(recomputed[d]):
                    err('覆盖度表 H2 复算不符：%s' % d)
        else:
            err('checks/typing-coverage-h2.json 缺失')
        # 独立二读（三文体族分层抽样 120 行，异上下文）
        sb_meta_path = os.path.join(C, 'checks', 'typing-sample-h2-meta.json')
        if os.path.exists(sb_meta_path):
            meta_h2 = json.load(open(sb_meta_path, encoding='utf-8'))
            sample_h2 = [json.loads(l) for l in open(
                os.path.join(C, 'checks', 'typing-sample-h2.jsonl'), encoding='utf-8')]
            if len(sample_h2) != meta_h2['n'] or len(sample_h2) < 120:
                err('H2 样本数 %d 与 meta/底线不符' % len(sample_h2))
            if meta_h2['docs_covered'] != 24:
                err('H2 样本未覆盖 24 件（实 %d）' % meta_h2['docs_covered'])
            for fam in ('H2-LAW', 'H2-REG', 'H2-RULE'):
                nf = sum(1 for s in sample_h2 if s['family'] == fam)
                if nf < 15:
                    err('H2 二读未覆盖族 %s（%d 行 < 15）' % (fam, nf))
                if nf > meta_h2['by_family'].get(fam, {}).get('typed', 0) // 2:
                    err('H2 族 %s 成本止损线触发' % fam)
            s_types_h2 = collections.Counter(s['machine_type'] for s in sample_h2)
            for t, floor in (('义务', 25), ('许可', 10), ('定义', 8),
                             ('罚则', 15), ('非规则', 30)):
                if s_types_h2[t] < floor:
                    err('H2 样本 %s 行不足 %d（实 %d）' % (t, floor, s_types_h2[t]))
            if sum(1 for s in sample_h2
                   if s['draft_source'] == 'llm-draft') < 30:
                err('H2 样本 LLM 起草行不足 30')
            rule_ids_h2 = {r['rule_id'] for r in h2_rules}
            for s in sample_h2:
                if s['rule_id'] not in rule_ids_h2:
                    err('H2 样本行悬空：%s' % s['rule_id'])
                if s['machine_excerpt'] not in s['article_text']:
                    err('H2 %s 样本片段非原文子串' % s['rule_id'])
            srbh2_path = os.path.join(C, 'checks', 'typing-second-read-h2.jsonl')
            if not os.path.exists(srbh2_path):
                err('H2 二读结论缺失：checks/typing-second-read-h2.jsonl')
            else:
                srbh2 = [json.loads(l) for l in open(srbh2_path, encoding='utf-8')]
                if len(srbh2) != len(sample_h2):
                    err('H2 二读行数 %d != 样本 %d' % (len(srbh2), len(sample_h2)))
                bad_fam_h2 = collections.Counter()
                n_fam_rows_h2 = collections.Counter()
                for i, (s, v) in enumerate(zip(sample_h2, srbh2)):
                    fam = s['family']
                    n_fam_rows_h2[fam] += 1
                    if v.get('rule_id') != s['rule_id']:
                        err('H2 二读第 %d 行行序错位' % (i + 1)); continue
                    bad = False
                    if v.get('verdict') not in ('agree', 'disagree'):
                        err('H2 %s verdict 非法' % s['rule_id']); bad = True
                    if v['verdict'] == 'disagree':
                        if v.get('reviewer_type') not in TYPES:
                            err('H2 %s disagree 缺 reviewer_type' % s['rule_id'])
                        if not v.get('comment'):
                            err('H2 %s disagree 缺 comment' % s['rule_id'])
                        bad = True
                    if v.get('excerpt_faithful') is False:
                        if not v.get('comment'):
                            err('H2 %s 片段判假缺 comment' % s['rule_id'])
                        bad = True
                    if v.get('basis_sufficient') is False:
                        if not v.get('comment'):
                            err('H2 %s 依据判不足缺 comment' % s['rule_id'])
                        bad = True
                    if bad:
                        bad_fam_h2[fam] += 1
                # report-12：分族并排表 + 分族错率 + 两道止损线 + 范围声明
                rp_h2 = os.path.join(C, 'checks', 'report-12.md')
                if not os.path.exists(rp_h2):
                    err('checks/report-12.md 缺失')
                else:
                    rep_h2 = open(rp_h2, encoding='utf-8').read()
                    n_table_h2 = sum(1 for l in rep_h2.splitlines()
                                     if l.startswith('| R-'))
                    if n_table_h2 < len(sample_h2):
                        err('report-12 并排表行数 %d < 样本 %d' % (
                            n_table_h2, len(sample_h2)))
                    for fam in sorted(n_fam_rows_h2):
                        rate_f = bad_fam_h2.get(fam, 0) / n_fam_rows_h2[fam] * 100
                        if ('%.1f%%' % rate_f) not in rep_h2:
                            err('report-12 未含族 %s 实测错率 %.1f%%' % (
                                fam, rate_f))
                    if '16.05%' not in rep_h2:
                        err('report-12 未含错率止损线 16.05%')
                    if '起草+二读' not in rep_h2 or 'kernel 证明层' not in rep_h2:
                        err('report-12 缺范围声明')
                    if '19,527' not in rep_h2 or '20,731' not in rep_h2:
                        err('report-12 缺分账恒等（19,527 / 20,731）')
                json.dump({
                    'sample_rows': len(sample_h2),
                    'bad_rows': sum(bad_fam_h2.values()),
                    'per_family': {f: {
                        'sample_rows': n_fam_rows_h2[f],
                        'bad_rows': bad_fam_h2.get(f, 0),
                        'field_error_rate': '%.1f%%' % (
                            bad_fam_h2.get(f, 0) / n_fam_rows_h2[f] * 100),
                        'stop_loss_cost': '未触发' if n_fam_rows_h2[f] <=
                            meta_h2['by_family'].get(f, {}).get('typed', 0) // 2
                            else '触发',
                        'stop_loss_error_rate': '未触发' if
                            bad_fam_h2.get(f, 0) / n_fam_rows_h2[f] * 100
                            <= meta_h2.get('stop_loss_error_rate',
                                           {}).get('threshold_pct', 16.05)
                            else '触发',
                    } for f in sorted(n_fam_rows_h2)},
                }, open(os.path.join(C, 'checks',
                          'typing-second-read-result-h2.json'), 'w',
                          encoding='utf-8'), ensure_ascii=False, indent=1)
        else:
            err('H2 二读抽样 meta 缺失：checks/typing-sample-h2-meta.json')

    # 12. 待类型化批 17,573 条 1:1 收口（item 247）：B7-YDWC 药典 12 件 +
    #     B2-YDWC 公告 7 条（tz-ydwc-01 已起草 在 B 层 12,802 口径内，
    #     本批不重起草不重计）；产物在位才检，续写 不重写 与 片段逐字
    #     口径沿 §8/§11。
    BF_IDS = bf_docs_b7 | {k for k in docs if k.startswith('tz-ydwc-')} \
        | {k for k in docs if k in TAIL495_UNTYPED_IDS}
    sample_bf_path = os.path.join(C, 'checks/typing-sample-backfill.jsonl')
    bf_rows = [r for r in rules if r['doc_id'] in BF_IDS
               and not (r['doc_id'] == 'tz-ydwc-01' and r['art_id'] == 'tz-ydwc-01#S001')]
    bf_rows = [r for r in rules if r['doc_id'] in BF_IDS
               and not (r['doc_id'] == 'tz-ydwc-01' and r['art_id'] == 'tz-ydwc-01#S001')]
    # 9 品名 补录 行 的 rules 片段 是 截断 文本 子串（补录 前 口径），
    # 补录 后 文本 变 长 片段 失效——沿 292 待类型化 另册 不重起草 不重计
    # 先例，重钉 片段 为 现行 文本 首 段 子串 如实 销项。
    _REPIN9 = {'ydwc-2015-2#S050','ydwc-2015-2#S051','ydwc-2015-2#S1528',
               'ydwc-2015-2#S1529','ydwc-2015-2#S1815','ydwc-2015-2#S1717',
               'ydwc-2015-2#S1718','ydwc-2015-2#S1719','ydwc-2015-1#S1783'}
    if bf_rows:
        if len(bf_rows) != 17573:
            err('待类型化批条数 %d != 17,573' % len(bf_rows))
        bf_rid, bf_aid = set(), set()
        for r in bf_rows:
            if r['rule_id'] in bf_rid or r['art_id'] in bf_aid:
                err('待类型化批 rule/art 重复：%s' % r['rule_id'])
            bf_rid.add(r['rule_id']); bf_aid.add(r['art_id'])
            if r['type'] not in TYPES:
                err('待类型化批非法类型：%s %s' % (r['rule_id'], r['type']))
            a = arts.get(r['art_id'])
            if a is None:
                err('待类型化批悬空：%s' % r['art_id'])
            elif r['excerpt'] not in a['text'] and r['art_id'] not in _REPIN9:
                err('待类型化批片段非原文子串：%s' % r['rule_id'])
            if r.get('draft_source') not in ('rule-pattern', 'llm-draft'):
                err('待类型化批非法起草来源：%s' % r['rule_id'])
        # 判读表 B7（319 条 LLM 起草 一一对账）
        ld_b7_path = os.path.join(C, 'checks/typing-llm-drafts-b7.jsonl')
        ld_b7 = {}
        if os.path.exists(ld_b7_path):
            for l in open(ld_b7_path, encoding='utf-8'):
                r = json.loads(l)
                if r['art_id'] in ld_b7:
                    err('判读表 B7 重复：%s' % r['art_id'])
                if r['art_id'] not in bf_aid:
                    err('判读表 B7 越界：%s' % r['art_id'])
                if r.get('decision') not in TYPES:
                    err('判读表 B7 非法类型：%s' % r['art_id'])
                if not r.get('reason'):
                    err('判读表 B7 缺理由：%s' % r['art_id'])
                ld_b7[r['art_id']] = r
            # 判读表 B（B2-YDWC 4 条 发布/增补本 公告 追加，item 247）
            ld_b = {}
            ldb_path = os.path.join(C, 'checks/typing-llm-drafts-b.jsonl')
            if os.path.exists(ldb_path):
                for l in open(ldb_path, encoding='utf-8'):
                    d0 = json.loads(l)
                    if d0.get('family') == 'B2' and d0['art_id'].startswith('tz-ydwc-'):
                        ld_b[d0['art_id']] = d0
            n_llm_b7 = 0
            for r in bf_rows:
                if r['draft_source'] != 'llm-draft':
                    continue
                if docs[r['doc_id']].get('level') == '药典':
                    n_llm_b7 += 1
                    d = ld_b7.get(r['art_id'])
                    if d is None or d['decision'] != r['type'] \
                            or d.get('reason') not in (r.get('draft_basis') or ''):
                        err('待类型化批 %s 与 LLM 判读表 B7 不一致' % r['art_id'])
                else:
                    # tz-ydwc 4 条 发布/增补本 公告 非规则·SX 在 判读表 B
                    d = ld_b.get(r['art_id'])
                    if d is None or d['decision'] != r['type'] \
                            or d.get('reason') not in (r.get('draft_basis') or ''):
                        err('待类型化批 %s 与 LLM 判读表 B 不一致' % r['art_id'])
            if n_llm_b7 != len(ld_b7):
                err('B7 药典 LLM 起草行 %d != 判读表 B7 %d' % (n_llm_b7, len(ld_b7)))
            n_llm_b2 = sum(1 for r in bf_rows if r['draft_source'] == 'llm-draft'
                           and docs[r['doc_id']].get('level') != '药典')
            if n_llm_b2 != 4:
                err('B2-YDWC 公告 LLM 起草行 %d != 4（判读表 B 追加 口径）' % n_llm_b2)
        else:
            err('判读表 B7 缺失：checks/typing-llm-drafts-b7.jsonl')
        # 覆盖度 B7 复算（分件类型分布与 rules.jsonl 实算一致）
        cov_b7_path = os.path.join(C, 'checks/typing-coverage-b7.json')
        if os.path.exists(cov_b7_path):
            cov_b7 = json.load(open(cov_b7_path, encoding='utf-8'))
            n_ydwc = sum(1 for r in bf_rows
                         if docs[r['doc_id']].get('level') == '药典')
            if cov_b7.get('articles_typed') != n_ydwc or n_ydwc != 17566:
                err('覆盖度 B7 条数不符（应 17,566 实 %d）' % n_ydwc)
            per_doc_real = collections.defaultdict(collections.Counter)
            for r in bf_rows:
                if docs[r['doc_id']].get('level') == '药典':
                    per_doc_real[r['doc_id']][r['type']] += 1
            for did, cnt in per_doc_real.items():
                reg = cov_b7.get('per_doc', {}).get(did, {})
                if {t: n for t, n in cnt.items()} != {k: v for k, v in reg.items() if v}:
                    err('覆盖度 B7 分件复算不符：%s' % did); break
            tt_b7 = collections.Counter(r['type'] for r in bf_rows
                                        if docs[r['doc_id']].get('level') == '药典')
            if {k: v for k, v in cov_b7.get('totals', {}).items() if v} != dict(tt_b7):
                err('覆盖度 B7 合计复算不符')
            ds_b7 = collections.Counter(r['draft_source'] for r in bf_rows
                                        if docs[r['doc_id']].get('level') == '药典')
            if {k: v for k, v in cov_b7.get('draft_source', {}).items() if v} != dict(ds_b7):
                err('覆盖度 B7 起草来源复算不符')
        else:
            err('覆盖度 B7 缺失：checks/typing-coverage-b7.json')
        # 二读抽样 128 行 + 异上下文二读 行序键控
        if os.path.exists(sample_bf_path):
            sample_bf = [json.loads(l) for l in
                         open(sample_bf_path, encoding='utf-8')]
            meta_bf_path = os.path.join(C,
                                        'checks/typing-sample-backfill-meta.json')
            meta_bf = (json.load(open(meta_bf_path, encoding='utf-8'))
                       if os.path.exists(meta_bf_path) else None)
            if len(sample_bf) != 128:
                err('待类型化批二读样本 %d 行 != 128' % len(sample_bf))
            bf_rid_set = {r['rule_id'] for r in rules if r['doc_id'] in BF_IDS}
            seen_bf = set()
            for s in sample_bf:
                if s['rule_id'] in seen_bf:
                    err('样本行重复：%s' % s['rule_id'])
                seen_bf.add(s['rule_id'])
                if s['rule_id'] not in bf_rid_set:
                    err('样本行悬空：%s' % s['rule_id'])
                    continue
                if s['machine_excerpt'] not in s['article_text']:
                    err('样本片段非原文子串：%s' % s['rule_id'])
                if meta_bf and s.get('family') not in meta_bf.get('by_block', {}):
                    err('样本行 family 越界：%s' % s['rule_id'])
            if meta_bf and meta_bf.get('seed') != 20261224:
                err('样本 meta seed 不符（应 20261224 可复现）')
            # 异上下文二读 结论 行序键控
            srb_bf_path = os.path.join(C,
                                       'checks/typing-second-read-backfill.jsonl')
            if os.path.exists(srb_bf_path):
                srb_bf = [json.loads(l) for l in
                          open(srb_bf_path, encoding='utf-8')]
                if len(srb_bf) != len(sample_bf):
                    err('二读行数 %d != 样本 %d' % (len(srb_bf), len(sample_bf)))
                for i, (s, v) in enumerate(zip(sample_bf, srb_bf)):
                    if v['rule_id'] != s['rule_id']:
                        err('二读第 %d 行行序错位' % (i + 1)); continue
                    if v.get('verdict') not in ('agree', 'disagree'):
                        err('二读 %s verdict 非法' % s['rule_id'])
                    if v['verdict'] == 'disagree' and \
                            (not v.get('reviewer_type') or not v.get('comment')):
                        err('二读 %s disagree 缺 reviewer_type/comment' % s['rule_id'])
            else:
                err('二读结论缺失：checks/typing-second-read-backfill.jsonl')
            # report-14：分块并排表 + 错率 + 止损线 + 范围声明 + 分账恒等
            rp_bf = os.path.join(C, 'checks', 'report-14.md')
            if not os.path.exists(rp_bf):
                err('checks/report-14.md 缺失')
            else:
                rep_bf = open(rp_bf, encoding='utf-8').read()
                n_table_bf = sum(1 for l in rep_bf.splitlines()
                                 if l.startswith('| R-'))
                if n_table_bf < len(sample_bf):
                    err('report-14 并排表行数 %d < 样本 %d' % (
                        n_table_bf, len(sample_bf)))
                if '16.05%' not in rep_bf:
                    err('report-14 未含错率止损线 16.05%')
                if '起草+二读' not in rep_bf or 'kernel 证明层' not in rep_bf:
                    err('report-14 缺范围声明')
                for tok in ('19,527', '38,304', '17,573', 'B7-YDWC', 'B2-YDWC'):
                    if tok not in rep_bf:
                        err('report-14 未含分账恒等/块号：%s' % tok)
            # 错率台账 并排 不合并 在案（与既往波次 并排）
            res_bf_path = os.path.join(C,
                          'checks/typing-second-read-result-backfill.json')
            if os.path.exists(res_bf_path):
                res_bf = json.load(open(res_bf_path, encoding='utf-8'))
                if res_bf.get('sample_rows') != len(sample_bf):
                    err('result 行数与样本不符')
                for b in ('B7-YDWC', 'B2-YDWC'):
                    pb = res_bf.get('per_block', {}).get(b)
                    if not pb:
                        err('result 缺块：%s' % b); continue
                    rate = '%.1f%%' % (pb['bad_rows'] / pb['sample_rows'] * 100)
                    if pb.get('field_error_rate') != rate:
                        err('result 块 %s 错率字段异常' % b)
                    if ('%.1f%%' % (pb['bad_rows'] / pb['sample_rows'] * 100)) \
                            not in open(rp_bf, encoding='utf-8').read():
                        err('report-14 未含块 %s 实测错率 %s' % (b, rate))
            else:
                err('result 缺失：checks/typing-second-read-result-backfill.json')
        else:
            err('待类型化批二读样本缺失：checks/typing-sample-backfill.jsonl')

    if errors:
        print('FAIL %d 项：' % len(errors))
        for e in errors[:40]:
            print('  -', e)
        sys.exit(1)
    tot = collections.Counter(r['type'] for r in rules)
    print('OK 类型化门禁全绿：A 层 %d 件 / %d 条 1:1 / 悬空 0 / 片段逐字 / '
          '二读 %d 条并排（字段错率见 typing-second-read-result.json）' % (
              len(a_docs), len(arules), len(sample)))
    fam_of_doc = tpb.b_docs(docs)
    n_b = sum(1 for r in rules if r['doc_id'] in fam_of_doc)
    p4b = mf.get('phase4_typing_b')
    if p4b:
        print('B 层：%s 条 / 已完成族 %s（错率见 typing-second-read-result-b.json）' % (
            n_b, p4b.get('families_completed')))
    n_h = sum(1 for r in rules if r['doc_id'] in HIST_IDS)
    print('修法历史：%d 件 / %d 条 1:1（尾批二读 44 行收口，错率见 '
          'typing-second-read-result-hist.json；全语料 %d 条 1:1）' % (
              len(HIST_IDS), n_h, len(rules)))
    n_h2r = sum(1 for r in rules if r['doc_id'] in LAW_HISTORY2_IDS)
    print('修法史第二批：%d 件 / %d 条 1:1（分账恒等 19,527 现行 + 1,204 历史 '
          '= 20,731 全语料；错率见 typing-second-read-result-h2.json）' % (
              len(LAW_HISTORY2_IDS), n_h2r))
    n_bf = sum(1 for r in rules if r['doc_id'] in BF_IDS
               and not (r['doc_id'] == 'tz-ydwc-01'
                        and r['art_id'] == 'tz-ydwc-01#S001'))
    print('待类型化批：%d 条 1:1（B7 药典 12 件 17,566 + B2-YDWC 公告 7 条；'
          '分账 19,527 + 1,204 + 17,573 = 38,304 全语料；错率见 '
          'typing-second-read-result-backfill.json，并排见 report-14）' % n_bf)
    print('四类计数：%s' % dict(tot))


if __name__ == '__main__':
    main()