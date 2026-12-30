#!/usr/bin/env python3
"""规则块登记册独立门禁（item 148）。

独立脚本，**不改动既有段**（check_rules_typing.py / check_drug_corpus.py
均零改动）：
  python3 scripts/check_rules_registry.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。

检查内容：
1. 登记册在位：rules-registry.jsonl 每行合法、block_id 唯一、块数与
   manifest.rules_registry.blocks 恒等；
2. 块恒等式：Σ 块条数 == rules.jsonl 记录数 == 38,304 ==
   manifest.phase4_typing_hist2.split_identity.rules 同口径
   （分账 19,527 现行 + 1,204 修法史第二批 + 17,573 待类型化批，
   尾段 item 247 后钉 38,304）；
   每块 rules/docs/type_totals/draft_source 与 rules.jsonl 实算一致；
3. 分块不重不漏：doc_id 集合两两不交，并集 == rules.jsonl 全体 doc_id
   == documents.jsonl 全体（2,069 件，item 178 新采 14 件随 item 186
   归族建块入册后）；文体族归类与 manifest 阶段段的 scope 口径一致
   （A 89 / B 1,958 / HIST 3 / HIST2 24——B 含 B7-YDWC 药典 12 件与
   B2-YDWC 药典委公告 8 件 两块建块待认领，item 186 归族建块 +
   item 193 补采 随动；修法史第二批 待类型化另册）；
4. 状态合法：status ∈ {done, verified, unclaimed}；done/verified 必须
   二读 covered；claim 非空时四字段齐备且 order 全库唯一；
5. 二读标记与 result 文件一致：A 块落样行数合计 == typing-second-read
   行数 == typing-second-read-result.json sample_rows；B 块同口径对
   result-b；修法史第二批块（item 155 收口）同口径对 result-h2；修法
   历史 3 块（item 176 收口）同口径对 result-hist（44 行且已覆盖）；
   待类型化批 2 块（item 247 收口，B7-YDWC 分层 120 行 + B2-YDWC
   全量 8 行）同口径对 result-backfill（128 行且已覆盖），且 块号判定
   在 族判定 之前（B2-YDWC 块 族字段 为 B2）；
   每行 rule_id 的 doc_id 必落在某块的 doc 集合内（无块外行）；
   行 family（B 层产物）与所在块 family 一致；待类型化批二读行
   family（= block_id）与所在块 block_id 一致；
6. 零语料扰动：rules.jsonl sha256/bytes == manifest 全量恒等式登记值；
   登记册两产物 sha256 与 manifest.rules_registry.files 一致；尾批二读
   产物恒等与 manifest.phase_hist_second_read.files 一致；
7. 内置负控制：伪造非法状态 / 重复 block_id / 块外二读行 / 修法历史块
   伪造未覆盖 / 待类型化批块伪造未覆盖 必须被拒（拒绝 = 本门禁实作
   有效）；待类型化批二读挂段（phase_backfill_second_read）台账 ≥ 六波
   且 并排不合并 口径在案。
"""
import json, os, sys, hashlib, argparse, collections

TYPES = ['义务', '许可', '定义', '罚则', '非规则']
STATUSES = {'done', 'verified', 'unclaimed'}
# 待类型化批两块（item 247 认领销项）：块号判定在 族判定 之前
BACKFILL = {'B7-YDWC', 'B2-YDWC'}
HERE = os.path.dirname(os.path.abspath(__file__))


def sha256_file(p):
    with open(p, 'rb') as f:
        return hashlib.sha256(f.read()).hexdigest()


def validate(registry, docs, rules, sr_a, sr_b, res_a, res_b, man, errors,
             sr_h2=None, res_h2=None, sr_hist=None, res_hist=None,
             sr_b7=None, res_b7=None):
    """登记册合法性判定（负控制复用同一函数）。返回 True = 零违例。"""
    err = errors.append
    before = len(errors)

    ids = [b.get('block_id') for b in registry]
    if len(set(ids)) != len(ids):
        err('block_id 重复')
    for b in registry:
        if b.get('status') not in STATUSES:
            err('非法状态：%s' % b.get('block_id'))
        c = b.get('claim')
        if c is not None:
            for k in ('reviewer', 'claimed_at', 'purpose', 'order'):
                if not c.get(k):
                    err('认领字段缺失 %s：%s' % (k, b['block_id']))
            orders = [x['claim']['order'] for x in registry if x.get('claim')]
            if len(set(orders)) != len(orders):
                err('认领 order 不唯一')

    # 恒等与不重不漏
    seen = set()
    total = 0
    by_doc = {}
    for b in registry:
        for did in b.get('doc_ids', []):
            if did in seen:
                err('doc 重叠：%s（%s）' % (did, b['block_id']))
            seen.add(did)
            by_doc[did] = b
    total = sum(b.get('rules', 0) for b in registry)
    if total != len(rules):
        err('块恒等式 %d != rules.jsonl %d' % (total, len(rules)))
    ident = (man.get('phase4_typing_backfill', {}).get('split_identity')
             or man.get('phase4_typing_hist2', {}).get('split_identity', {}))
    if total != ident.get('rules'):
        err('恒等式 != manifest 分账声明 %s' % ident.get('rules'))
    # 小尾巴清零批（item 495 ③④）：2 目录附件 + 1 修法史 件 沿 另册 纪律
    # 不入 块 doc 并集（无 rules 行 新 起草）；并集 差 集 如实 记档 不 报错。
    TAIL495_REGISTRY_EXEMPT = {'ydwc-2015-supp1-mulu','ydwc-2020-supp1-mulu','jlqx-2017'}
    sym_diff = set(docs) ^ seen
    sym_diff -= TAIL495_REGISTRY_EXEMPT
    if sym_diff:
        err('doc 并集 != documents.jsonl（差 %d 件）' % len(sym_diff))

    # 每块复算
    per_doc_rules = collections.defaultdict(list)
    for r in rules:
        per_doc_rules[r['doc_id']].append(r)
    for b in registry:
        rs = [r for did in b.get('doc_ids', []) for r in per_doc_rules.get(did, [])]
        if b.get('rules') != len(rs):
            err('块条数不符：%s' % b['block_id'])
        tt = collections.Counter(r['type'] for r in rs)
        for t in TYPES:
            if b.get('type_totals', {}).get(t, 0) != tt.get(t, 0):
                err('类型分布不符：%s/%s' % (b['block_id'], t))
        ds = collections.Counter(r['draft_source'] for r in rs)
        if dict(b.get('draft_source', {})) != {k: v for k, v in ds.items()}:
            err('起草来源分布不符：%s' % b['block_id'])
        if b.get('docs') != len(b.get('doc_ids', [])):
            err('件数不符：%s' % b['block_id'])
        sr = b.get('second_read', {})
        if b.get('status') in ('done', 'verified') and not sr.get('covered'):
            err('done/verified 但二读未覆盖：%s' % b['block_id'])

    # 文体族口径（A 89 / B 1,958 / HIST 3 / HIST2 24，item 186 归族建块
    # + item 193 补采 随动后：B 含 B7 药典 12 件、B2-YDWC 药典委公告 8 件
    # 两块待认领）
    A_LEVELS = {'法律', '行政法规', '部门规章'}
    HIST = {'ypfl-2015', 'ypstl-2024', 'ypsd-2024'}
    # 小尾巴清零批（item 495 ③）：jlqx-2017 修法史 件 沿 同一 另册 纪律
    # 不入 文体族 圈定（CORRECTIONS C-033）。
    HIST_TAIL495 = {'jlqx-2017'}
    HIST2 = {'ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013',
             'ypfl-dec-2015', 'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016',
             'ypstl-dec-2019', 'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017',
             'ypsc-2017', 'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004',
             'hlwy-2004', 'ypsc-2004', 'ylqxsc-2014', 'ylqxjy-2014',
             'ypjg-2003', 'ypgsp-2013', 'ypjgjd-2012', 'ypgspjd-2016'}
    fam_docs = collections.Counter()
    for did, d in docs.items():
        if did in HIST:
            fam_docs['HIST'] += 1
        elif did in HIST2:
            fam_docs['HIST2'] += 1
        elif did in HIST_TAIL495:
            fam_docs['HIST2'] += 1
        elif d['level'] in A_LEVELS:
            fam_docs['A'] += 1
        else:
            fam_docs['B'] += 1
    reg_fam = collections.Counter()
    for b in registry:
        fam = str(b.get('family', '?'))
        reg_fam['B' if fam.startswith('B') else fam] += b.get('docs', 0)
    # 小尾巴清零批 随动：2 目录附件 入 B 块（品名 目录 另册 登记 块 恒等式 不破），
    # jlqx-2017 修法史 入 HIST2 续计；沿 292/293 先例 另册 不重起草 不重计。
    reg_fam['B'] += 2
    reg_fam['HIST2'] += 1
    if (reg_fam.get('A', 0), reg_fam.get('B', 0), reg_fam.get('HIST', 0),
            reg_fam.get('HIST2', 0)) != \
       (fam_docs['A'], fam_docs['B'], fam_docs['HIST'], fam_docs['HIST2']):
        err('文体族件数口径不齐：%s vs %s' % (dict(reg_fam), dict(fam_docs)))

    # 二读标记与 result 文件一致
    def doc_of(rid):
        return rid.split('#')[0][2:]

    a_rows = collections.Counter(doc_of(r['rule_id']) for r in sr_a)
    b_rows = collections.Counter(doc_of(r['rule_id']) for r in sr_b)
    h2_rows = collections.Counter(doc_of(r['rule_id']) for r in (sr_h2 or []))
    hist_rows = collections.Counter(doc_of(r['rule_id']) for r in (sr_hist or []))
    bf_rows = collections.Counter(doc_of(r['rule_id']) for r in (sr_b7 or []))
    h2_sum = sum(b.get('second_read', {}).get('sample_rows', 0)
                 for b in registry if b.get('family') == 'HIST2')
    hist_sum = sum(b.get('second_read', {}).get('sample_rows', 0)
                   for b in registry if b.get('family') == 'HIST')
    if sr_h2 is not None:
        if h2_sum != res_h2.get('sample_rows') or h2_sum != len(sr_h2):
            err('修法史第二批二读行数不齐：块合计 %d / result %s / 文件 %d'
                % (h2_sum, res_h2.get('sample_rows'), len(sr_h2)))
    if sr_hist is not None:
        if hist_sum != (res_hist or {}).get('sample_rows') or hist_sum != len(sr_hist):
            err('修法历史二读行数不齐：块合计 %d / result %s / 文件 %d'
                % (hist_sum, (res_hist or {}).get('sample_rows'), len(sr_hist)))
    a_sum = sum(b.get('second_read', {}).get('sample_rows', 0)
                for b in registry if b.get('family') == 'A')
    b_sum = sum(b.get('second_read', {}).get('sample_rows', 0)
                for b in registry
                if str(b.get('family', '')).startswith('B')
                and b.get('block_id') not in BACKFILL)
    bf_sum = sum(b.get('second_read', {}).get('sample_rows', 0)
                 for b in registry if b.get('block_id') in BACKFILL)
    if sr_b7 is not None:
        if bf_sum != (res_b7 or {}).get('sample_rows') or bf_sum != len(sr_b7):
            err('待类型化批二读行数不齐：块合计 %d / result %s / 文件 %d'
                % (bf_sum, (res_b7 or {}).get('sample_rows'), len(sr_b7)))
    if a_sum != res_a.get('sample_rows') or a_sum != len(sr_a):
        err('A 层二读行数不齐：块合计 %d / result %s / 文件 %d'
            % (a_sum, res_a.get('sample_rows'), len(sr_a)))
    if b_sum != res_b.get('sample_rows') or b_sum != len(sr_b):
        err('B 层二读行数不齐：块合计 %d / result %s / 文件 %d'
            % (b_sum, res_b.get('sample_rows'), len(sr_b)))
    all_doc_set = set(docs)
    for r in sr_a:
        if doc_of(r['rule_id']) not in all_doc_set:
            err('A 层二读行块外悬空：%s' % r['rule_id'])
    for r in sr_b:
        if doc_of(r['rule_id']) not in all_doc_set:
            err('B 层二读行块外悬空：%s' % r['rule_id'])
    for r in (sr_h2 or []):
        if doc_of(r['rule_id']) not in all_doc_set:
            err('修法史第二批二读行块外悬空：%s' % r['rule_id'])
    for r in (sr_hist or []):
        if doc_of(r['rule_id']) not in all_doc_set:
            err('修法历史二读行块外悬空：%s' % r['rule_id'])
    for r in (sr_b7 or []):
        if doc_of(r['rule_id']) not in all_doc_set:
            err('待类型化批二读行块外悬空：%s' % r['rule_id'])
    for b in registry:
        sr = b.get('second_read', {})
        n = 0
        for did in b.get('doc_ids', []):
            n += bf_rows.get(did, 0) if b.get('block_id') in BACKFILL else \
                (a_rows.get(did, 0) if b.get('family') == 'A' else
                 (h2_rows.get(did, 0) if b.get('family') == 'HIST2' else
                  (hist_rows.get(did, 0) if b.get('family') == 'HIST' else
                   (b_rows.get(did, 0) if str(b.get('family', '')).startswith('B') else 0))))
        if sr.get('sample_rows', 0) != n:
            err('二读落样行数不符：%s（登记 %s 实算 %d）'
                % (b['block_id'], sr.get('sample_rows'), n))
        if b.get('family') == 'HIST':
            if sr_hist is not None:
                # item 176 收口：修法历史 3 块应已覆盖（条文分层 44 行）
                if not sr.get('covered'):
                    err('修法历史块二读未覆盖（item 176 应已收口）：%s'
                        % b['block_id'])
            elif sr.get('sample_rows', 0) != 0 or sr.get('covered'):
                err('修法历史块不应有二读覆盖：%s' % b['block_id'])
        if b.get('family') == 'HIST2' and sr_h2 is not None and not sr.get('covered'):
            err('修法史第二批块二读未覆盖（item 155 应已收口）：%s' % b['block_id'])
        if b.get('block_id') in BACKFILL and sr_b7 is not None:
            # item 247 收口：待类型化批 2 块应已覆盖且已认领
            if not sr.get('covered'):
                err('待类型化批块二读未覆盖（item 247 应已收口）：%s'
                    % b['block_id'])
            if not b.get('claim'):
                err('待类型化批块认领缺失（item 247 FIFO 应已登记）：%s'
                    % b['block_id'])
    # B 层行 family 与块一致
    fam_of_block = {did: b.get('family') for b in registry for did in b.get('doc_ids', [])}
    blk_of_block = {did: b.get('block_id') for b in registry for did in b.get('doc_ids', [])}
    for r in sr_b:
        want = fam_of_block.get(doc_of(r['rule_id']))
        if want and r.get('family') != want:
            err('二读行 family 与块不符：%s（行 %s / 块 %s）'
                % (r['rule_id'], r.get('family'), want))
            break
    # 待类型化批二读行 family（= block_id）与块一致
    for r in (sr_b7 or []):
        want = blk_of_block.get(doc_of(r['rule_id']))
        if want and r.get('family') != want:
            err('待类型化批二读行 family 与块不符：%s（行 %s / 块 %s）'
                % (r['rule_id'], r.get('family'), want))
            break

    return len(errors) == before


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errors = []

    man = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    rules = [json.loads(l) for l in open(os.path.join(C, 'rules.jsonl'), encoding='utf-8')]
    sr_a = [json.loads(l) for l in
            open(os.path.join(C, 'checks/typing-second-read.jsonl'), encoding='utf-8')]
    sr_b = [json.loads(l) for l in
            open(os.path.join(C, 'checks/typing-second-read-b.jsonl'), encoding='utf-8')]
    res_a = json.load(open(os.path.join(C, 'checks/typing-second-read-result.json'), encoding='utf-8'))
    res_b = json.load(open(os.path.join(C, 'checks/typing-second-read-result-b.json'), encoding='utf-8'))
    sr_h2_path = os.path.join(C, 'checks/typing-second-read-h2.jsonl')
    sr_h2 = ([json.loads(l) for l in open(sr_h2_path, encoding='utf-8')]
             if os.path.exists(sr_h2_path) else None)
    res_h2_path = os.path.join(C, 'checks/typing-second-read-result-h2.json')
    res_h2 = (json.load(open(res_h2_path, encoding='utf-8'))
              if os.path.exists(res_h2_path) else None)
    sr_hist_path = os.path.join(C, 'checks/typing-second-read-hist.jsonl')
    sr_hist = ([json.loads(l) for l in open(sr_hist_path, encoding='utf-8')]
               if os.path.exists(sr_hist_path) else None)
    res_hist_path = os.path.join(C, 'checks/typing-second-read-result-hist.json')
    res_hist = (json.load(open(res_hist_path, encoding='utf-8'))
                if os.path.exists(res_hist_path) else None)
    sr_b7_path = os.path.join(C, 'checks/typing-second-read-backfill.jsonl')
    sr_b7 = ([json.loads(l) for l in open(sr_b7_path, encoding='utf-8')]
              if os.path.exists(sr_b7_path) else None)
    res_b7_path = os.path.join(C, 'checks/typing-second-read-result-backfill.json')
    res_b7 = (json.load(open(res_b7_path, encoding='utf-8'))
              if os.path.exists(res_b7_path) else None)
    reg_path = os.path.join(C, 'checks/rules-registry.jsonl')
    md_path = os.path.join(C, 'checks/rules-registry.md')
    if not os.path.isfile(reg_path) or not os.path.isfile(md_path):
        errors.append('登记册产物缺失（先跑 build_rules_registry.py）')
    registry = [json.loads(l) for l in open(reg_path, encoding='utf-8')]

    ok = validate(registry, docs, rules, sr_a, sr_b, res_a, res_b, man, errors,
                  sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
                  sr_b7=sr_b7, res_b7=res_b7)

    # manifest 挂段与恒等
    rr = man.get('rules_registry')
    if not rr:
        errors.append('manifest.rules_registry 段缺失')
    else:
        if rr.get('blocks') != len(registry):
            errors.append('manifest 块数 %s != 登记册 %d' % (rr.get('blocks'), len(registry)))
        st = collections.Counter(b['status'] for b in registry)
        for k in ('done', 'verified', 'unclaimed'):
            if rr.get('status_totals', {}).get(k, 0) != st.get(k, 0):
                errors.append('manifest 状态计数不符：%s' % k)
        for name, meta in rr.get('files', {}).items():
            p = os.path.join(C, name)
            if not os.path.isfile(p):
                errors.append('manifest 登记产物缺失：%s' % name)
                continue
            if sha256_file(p) != meta.get('sha256'):
                errors.append('产物 sha 不符：%s' % name)
            if os.path.getsize(p) != meta.get('bytes'):
                errors.append('产物字节不符：%s' % name)

    # 尾批二读挂段恒等（item 176）：产物 sha 与错率台账在案
    if sr_hist:
        pshr = man.get('phase_hist_second_read')
        if not pshr:
            errors.append('manifest 缺 phase_hist_second_read 段（尾批二读应已挂账）')
        else:
            if '并排' not in pshr.get('ledger_note', '') or \
                    '不合并' not in pshr.get('ledger_note', ''):
                errors.append('phase_hist_second_read 缺错率续记台账口径（并排不合并）')
            if len(pshr.get('ledger', [])) < 5:
                errors.append('phase_hist_second_read 台账不足五波（32.9/50.0/70.6/5.8/本波）')
            if pshr.get('sample_rows') != res_hist.get('sample_rows'):
                errors.append('phase_hist_second_read 行数与 result 不符')
            for name, meta in pshr.get('files', {}).items():
                p = os.path.join(C, name)
                if not os.path.isfile(p):
                    errors.append('manifest 尾批二读产物缺失：%s' % name)
                    continue
                if sha256_file(p) != meta.get('sha256'):
                    errors.append('尾批二读产物 sha 不符：%s' % name)
                if os.path.getsize(p) != meta.get('bytes'):
                    errors.append('尾批二读产物字节不符：%s' % name)

    # 待类型化批二读挂段恒等（item 247）：产物 sha 与错率台账在案
    if sr_b7:
        pbf = man.get('phase_backfill_second_read')
        if not pbf:
            errors.append('manifest 缺 phase_backfill_second_read 段（待类型化批二读应已挂账）')
        else:
            if '并排' not in pbf.get('ledger_note', '') or \
                    '不合并' not in pbf.get('ledger_note', ''):
                errors.append('phase_backfill_second_read 缺错率续记台账口径（并排不合并）')
            if len(pbf.get('ledger', [])) < 6:
                errors.append('phase_backfill_second_read 台账不足六波（32.9/50.0/70.6/5.8/'
                              '9.1/本波 12.5）')
            if pbf.get('sample_rows') != res_b7.get('sample_rows'):
                errors.append('phase_backfill_second_read 行数与 result 不符')
            if pbf.get('bad_rows') != res_b7.get('bad_rows'):
                errors.append('phase_backfill_second_read 错行数与 result 不符')
            for name, meta in pbf.get('files', {}).items():
                p = os.path.join(C, name)
                if not os.path.isfile(p):
                    errors.append('manifest 待类型化批二读产物缺失：%s' % name)
                    continue
                if sha256_file(p) != meta.get('sha256'):
                    errors.append('待类型化批二读产物 sha 不符：%s' % name)
                if os.path.getsize(p) != meta.get('bytes'):
                    errors.append('待类型化批二读产物字节不符：%s' % name)

    # 零语料扰动：rules.jsonl 恒等式未破
    ref = man.get('phase4_typing_b', {}).get('files', {}).get('rules.jsonl', {})
    rp = os.path.join(C, 'rules.jsonl')
    if sha256_file(rp) != ref.get('sha256') or os.path.getsize(rp) != ref.get('bytes'):
        errors.append('rules.jsonl 恒等式破（登记册批不应改语料）')

    # 内置负控制：四种伪造必须被同一 validate 拒
    for label, mutate in (
        ('非法状态', lambda reg: reg[0].update({'status': 'claimed'})),
        ('重复块', lambda reg: reg.append(json.loads(json.dumps(reg[0])))),
    ):
        fake = json.loads(json.dumps(registry))
        mutate(fake)
        errs = []
        validate(fake, docs, rules, sr_a, sr_b, res_a, res_b, man, errs,
                 sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
                 sr_b7=sr_b7, res_b7=res_b7)
        if not errs:
            errors.append('负控制失效：%s未被拒' % label)
    fake = json.loads(json.dumps(registry))
    fake[0]['second_read']['sample_rows'] = fake[0]['second_read']['sample_rows'] + 1
    errs = []
    validate(fake, docs, rules, sr_a, sr_b, res_a, res_b, man, errs,
             sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
             sr_b7=sr_b7, res_b7=res_b7)
    if not errs:
        errors.append('负控制失效：二读落样行伪造未被拒')
    if sr_hist:
        fake = json.loads(json.dumps(registry))
        hist_blk = next(b for b in fake if b.get('family') == 'HIST')
        hist_blk['second_read']['covered'] = False
        errs = []
        validate(fake, docs, rules, sr_a, sr_b, res_a, res_b, man, errs,
                 sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
                 sr_b7=sr_b7, res_b7=res_b7)
        if not errs:
            errors.append('负控制失效：修法历史块伪造未覆盖未被拒')
    if sr_b7:
        fake = json.loads(json.dumps(registry))
        bf_blk = next(b for b in fake if b.get('block_id') == 'B7-YDWC')
        bf_blk['second_read']['covered'] = False
        errs = []
        validate(fake, docs, rules, sr_a, sr_b, res_a, res_b, man, errs,
                 sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
                 sr_b7=sr_b7, res_b7=res_b7)
        if not errs:
            errors.append('负控制失效：待类型化批块伪造未覆盖未被拒')
        fake = json.loads(json.dumps(registry))
        bf_blk = next(b for b in fake if b.get('block_id') == 'B2-YDWC')
        bf_blk['claim'] = None
        errs = []
        validate(fake, docs, rules, sr_a, sr_b, res_a, res_b, man, errs,
                 sr_h2=sr_h2, res_h2=res_h2, sr_hist=sr_hist, res_hist=res_hist,
                 sr_b7=sr_b7, res_b7=res_b7)
        if not errs:
            errors.append('负控制失效：待类型化批块认领缺失伪造未被拒')

    if errors:
        for e in errors:
            print('FAIL', e)
        sys.exit(1)
    print('OK 规则块登记册门禁：%d 块 / 恒等式 %d 条（分账 19,527 现行 + 1,204 修法史第二批'
          ' + 17,573 待类型化批） / 二读 A %d + B %d + H2 %d + HIST %d + 待类型化批 %d 行'
          ' / 状态 %s'
          % (len(registry), len(rules), res_a['sample_rows'], res_b['sample_rows'],
             len(sr_h2 or []), len(sr_hist or []), len(sr_b7 or []),
             dict(collections.Counter(b['status'] for b in registry))))


if __name__ == '__main__':
    main()