#!/usr/bin/env python3
"""drug-reg-lean-corpus 校验：manifest 恒等式、doc/条 唯一性与序、xref 归属。

用法：python3 scripts/check_drug_corpus.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。新语料批次的验收门禁（AGENTS.md 验证门禁的语料侧补充）。
"""
import json, os, sys, re, hashlib, argparse, collections, subprocess

ALLOWED_XREF_STATUS = {
    'intra-resolved', 'intra-dangling', 'resolved', 'resolved-alias',
    'external', 'external-named', 'unresolved-thislaw',
}
# 已解析族（figureSlip 机械化可查面的检查对象，阶段五 item 110）
RESOLVED_XREF_STATUS = {'intra-resolved', 'resolved', 'resolved-alias'}
# 条号解析模式（中文数字，与 gen_lean_corpus 同规则）
_CN_NUM = '一二三四五六七八九十百千零〇两'
_ART_PAT = re.compile(r'第([%s]+)条' % _CN_NUM)
# 阶段四（item 88 ②）：程序性文件新档「办事指南/流程文件」入允许集合——
# 档位扩展必须同步这里，新增 level 先改本集合再入库。
ALLOWED_DOC_LEVELS = {
    '法律', '行政法规', '部门规章', '指导原则', '直属单位文件',
    '省级文件', '办事指南/流程文件',
    # 药典三缺口取源批（item 178）：法定标准 药典 入档——档位扩展
    # 先改本集合再入库（与 阶段四 同一纪律）。
    '药典',
}
REQUIRED_DOC_FIELDS = [
    'doc_id', 'title', 'level', 'issuer', 'publish_date', 'effective_date',
    'validity', 'source_url', 'retrieved_at', 'retrieval', 'full_text_sha256',
    'article_count', 'text_chars',
]

def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def _figureslip_check(docs, arts, xr, err):
    """阶段五（item 110）figureSlip 机械化两检，独立可跑（seeded 埋错用）。

    ① 改指一致检：已解析引用的 raw 可解析条号集必须包含 target_article_no；
    ② 量纲存在检：raw 并称/区间内每个可解析条号，目标文档在语料且有
      条表时必须真存在（条号超出目标可解析条数 = 量纲不符）。
    盲区（raw 与目标自洽但义项非原指）不在此检——见 docs/
    standards-alignment.md 缺口节与 checks/report-10.md 人工抽样口径。
    """
    doc_ids = {d['doc_id'] for d in docs}
    tables = collections.defaultdict(set)
    for a in arts:
        if a.get('article_no'):
            tables[a['doc_id']].add(a['article_no'])
    for x in xr:
        if x['status'] not in RESOLVED_XREF_STATUS or not x.get('target_exists'):
            continue
        parsed = {'第%s条' % m for m in _ART_PAT.findall(x['raw'] or '')}
        if not parsed:
            continue
        tn = x.get('target_article_no')
        if tn and tn not in parsed:
            err('figureSlip 改指不一致：%s raw=%r 目标条号 %s 不在 raw 可解析集 %s'
                % (x['source_art'], x['raw'], tn, sorted(parsed)))
        tbl = tables.get(x.get('target_doc')) if x.get('target_doc') in doc_ids else None
        if tbl:
            for fullno in sorted(parsed):
                if fullno not in tbl:
                    err('figureSlip 量纲不符：%s raw=%r 称举条号 %s 不在目标文档 %s 条表'
                        % (x['source_art'], x['raw'], fullno, x['target_doc']))

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(os.path.dirname(__file__), '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--figureslip-only', action='store_true',
                    help='只跑 figureSlip 机械化两检（seeded 埋错用，不校 manifest 恒等）')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errors = []

    def err(msg): errors.append(msg)

    if args.figureslip_only:
        docs = [json.loads(l) for l in
                open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
        arts = [json.loads(l) for l in
                open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
        xr = [json.loads(l) for l in
              open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
        _figureslip_check(docs, arts, xr, err)
        if errors:
            print('FAIL %d 项：' % len(errors))
            for e in errors[:10]:
                print('  -', e)
            sys.exit(1)
        print('OK figureslip 两检绿')
        sys.exit(0)

    # 1. 文件在位 + manifest 恒等式
    manifest = json.load(open(os.path.join(C, 'manifest.json')))
    for name, meta in manifest['files'].items():
        p = os.path.join(C, name)
        if not os.path.exists(p):
            err('%s 缺失' % name); continue
        raw = open(p, 'rb').read()
        if sha256_bytes(raw) != meta['sha256']:
            err('%s sha256 不符' % name)
        if len(raw) != meta['bytes']:
            err('%s 字节数不符' % name)
        n = sum(1 for _ in open(p, encoding='utf-8'))
        if n != meta['records']:
            err('%s 记录数不符：%d != %d' % (name, n, meta['records']))
        if b'\r' in raw:
            err('%s 含 CR（应为 LF）' % name)

    # 2. 文档层
    docs = [json.loads(l) for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
    doc_ids = set()
    for d in docs:
        for f in REQUIRED_DOC_FIELDS:
            if f not in d:
                err('%s 缺字段 %s' % (d.get('doc_id', '?'), f))
        if d['doc_id'] in doc_ids:
            err('doc_id 重复：%s' % d['doc_id'])
        doc_ids.add(d['doc_id'])
        if d['level'] not in ALLOWED_DOC_LEVELS:
            err('%s 未知 level：%s（档位扩展须同步 ALLOWED_DOC_LEVELS）' % (d['doc_id'], d['level']))
        if len(d['full_text']) != d['text_chars']:
            err('%s text_chars 不符' % d['doc_id'])
        h = sha256_bytes(d['full_text'].encode('utf-8'))
        if h != d['full_text_sha256']:
            err('%s full_text_sha256 不符' % d['doc_id'])
    lv = collections.Counter(d['level'] for d in docs)
    if dict(lv) != manifest['counts']['levels']:
        err('manifest levels 不符：%s vs %s' % (dict(lv), manifest['counts']['levels']))
    if manifest['counts']['documents'] != len(docs):
        err('manifest documents 不符')

    # 3. 条文层
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    art_ids = set()
    per_doc = collections.defaultdict(list)
    for a in arts:
        if a['art_id'] in art_ids:
            err('art_id 重复：%s' % a['art_id'])
        art_ids.add(a['art_id'])
        if a['doc_id'] not in doc_ids:
            err('%s 悬空到不存在文档 %s' % (a['art_id'], a['doc_id']))
        per_doc[a['doc_id']].append(a)
    for did, lst in per_doc.items():
        seen_idx, seen_no, prev_order = set(), set(), 0
        for a in sorted(lst, key=lambda x: x['order']):
            if a['order'] <= prev_order:
                err('%s order 非严格递增' % a['art_id'])
            prev_order = a['order']
            if a['article_no']:
                if a['article_no'] in seen_no:
                    # 通知+附件合并文允许重复条，但 art_id 必须带序号后缀
                    if not a['art_id'].rsplit('.', 1)[-1].isdigit():
                        err('%s 重复条且无后缀' % a['art_id'])
                seen_no.add(a['article_no'])
                if a['art_index'] in seen_idx:
                    # 通知+附件合并文允许条序重复，但 art_id 必须带序号后缀
                    if not a['art_id'].rsplit('.', 1)[-1].isdigit():
                        err('%s art_index 重复且无后缀' % a['art_id'])
                seen_idx.add(a['art_index'])
            for p in a.get('paragraphs', []):
                if 'text' not in p or 'p_index' not in p:
                    err('%s 款结构不完整' % a['art_id'])
    if manifest['counts']['articles'] != len(arts):
        err('manifest articles 不符')

    # 4. 交叉引用层
    xr = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    for x in xr:
        if x['status'] not in ALLOWED_XREF_STATUS:
            err('未知 xref status：%s (%s)' % (x['status'], x['source_art']))
        if x['source_art'] not in art_ids:
            err('%s 悬空引用源' % x['source_art'])
        if x['target_doc'] and x['target_doc'] not in doc_ids:
            err('%s 悬空引用目标文档' % x['source_art'])
    if manifest['counts']['xrefs'] != len(xr):
        err('manifest xrefs 不符')

    # 5. 检查文件在位（阶段二：report-02 与 CORRECTIONS 公开修正台账）
    for f in ['checks/errors-01.jsonl', 'checks/report-01.md',
              'checks/report-02.md', 'checks/report-03.md', 'checks/report-04.md', 'checks/report-05.md', 'checks/report-06.md',
              'checks/report-07.md', 'checks/report-08.md', 'checks/report-09.md',
              'checks/report-10.md', 'CORRECTIONS.md']:
        if not os.path.exists(os.path.join(C, f)):
            err('%s 缺失' % f)
    # 阶段二 ①d：炮制品种批完整性（批内序号连续、件数与批次相符）
    pz = [d for d in docs if d['doc_id'].startswith('pzhz-')]
    if pz and manifest.get('phase2', {}).get('paozhi_count') and len(pz) != manifest['phase2']['paozhi_count']:
        err('炮制品种数与 manifest 不符：%d != %d' % (len(pz), manifest['phase2']['paozhi_count']))

    # 6. 阶段二 ③④⑤ 新增覆盖：版本链、省级源域名、范围声明
    for d in docs:
        if d['level'] == '直属单位文件' and not d.get('version_chain'):
            err('%s 直属单位文件缺 version_chain' % d['doc_id'])
        if d['doc_id'].startswith('cde-') and not d.get('version_chain'):
            err('%s CDE 件缺 version_chain' % d['doc_id'])
        if d['doc_id'].startswith('sj-') and 'gov.cn' not in (d.get('source_url') or ''):
            err('%s 省级文件 source_url 非 gov.cn' % d['doc_id'])
    readme = open(os.path.join(C, 'README.md'), encoding='utf-8').read()
    if 'Lean 只保证参照图自洽，不保证抽取忠实' not in readme:
        err('README 缺范围声明')
    corr = open(os.path.join(C, 'CORRECTIONS.md'), encoding='utf-8').read()
    if corr.count('### C-') < 7:
        err('CORRECTIONS 条目不足 7 条（应有 C-001…C-007）')

    # 7. STANDARDS 对齐（item 97）：五族映射表 + family/basis 合法性 + 产出恒等
    # 单一事实源 checks/fault-family-mapping.json（build_standards_outputs.py 共读）；
    # 映射表里没有的 family/kind 不放行（档位扩展先改映射表再入库）。
    FAMILIES = {'reference', 'numbering', 'wording', 'logic', 'outdated'}
    BASES = {'proved', 'mechanical', 'reading'}
    map_path = os.path.join(C, 'checks', 'fault-family-mapping.json')
    if not os.path.exists(map_path):
        err('checks/fault-family-mapping.json 缺失（STANDARDS 五族映射表）')
    else:
        fmap = json.load(open(map_path, encoding='utf-8'))
        fam_kinds = {f: set(ks) | set(fmap.get('own_kinds', {}))
                     for f, ks in fmap.get('families', {}).items()}
        unmapped_keys = {k for k, v in fmap.get('ledger', {}).items()
                         if v.get('unmapped')}
        # 台账覆盖：errors-01 每条都有映射或明标未映射
        for e in [json.loads(l) for l in open(
                os.path.join(C, 'checks', 'errors-01.jsonl'), encoding='utf-8')]:
            if e['id'] not in fmap.get('ledger', {}):
                err('映射表未覆盖台账错 %s' % e['id'])
        # 产出在位
        res = os.path.join(C, 'results')
        for f in ['faults.csv', 'faults.jsonl', 'summary.json', 'checked-sample.csv']:
            if not os.path.exists(os.path.join(res, f)):
                err('results/%s 缺失（先跑 build_standards_outputs.py）' % f)
        fr = [json.loads(l) for l in open(
            os.path.join(res, 'faults.jsonl'), encoding='utf-8')] if os.path.exists(
                os.path.join(res, 'faults.jsonl')) else []
        unmapped_err_ids = {'ERR-' + k for k in unmapped_keys}
        for r in fr:
            fam, kind, basis = r.get('family', ''), r.get('kind', ''), r.get('basis', '')
            if basis not in BASES:
                err('%s 非法 basis：%s' % (r.get('id'), basis))
            if fam == '':
                if r.get('id') not in unmapped_err_ids:
                    err('%s family 空但不在映射表 unmapped 单列' % r.get('id'))
            elif fam not in FAMILIES:
                err('%s 非法 family：%s（映射表里没有的不放行）' % (r.get('id'), fam))
            elif kind not in fam_kinds.get(fam, set()):
                err('%s kind「%s」不属 family「%s」允许集合' % (r.get('id'), kind, fam))
            if basis == 'reading' and r.get('lean_decl'):
                err('%s reading 行不得挂 kernel 声明（reading 永不 proved）' % r.get('id'))
        # summary 恒等：与 faults.jsonl 重算一致
        sp = os.path.join(res, 'summary.json')
        if os.path.exists(sp):
            sm = json.load(open(sp, encoding='utf-8'))
            bf = collections.Counter(r.get('family') or '(未映射)' for r in fr)
            bk = collections.Counter(r.get('kind') or '(未映射)' for r in fr)
            bb = collections.Counter(r.get('basis') for r in fr)
            mtx = collections.Counter(
                (r.get('family') or '(未映射)', r.get('basis')) for r in fr)
            if dict(bf) != sm.get('counts_by_family'):
                err('summary counts_by_family 与 faults.jsonl 不符')
            if dict(bk) != sm.get('counts_by_kind'):
                err('summary counts_by_kind 与 faults.jsonl 不符')
            if dict(bb) != sm.get('counts_by_basis'):
                err('summary counts_by_basis 与 faults.jsonl 不符')
            if sm.get('rows_total') != len(fr):
                err('summary rows_total 不符')
            # reading 永不 proved 在汇总层再卡一道
            for cell, n in sm.get('matrix_family_x_basis', {}).items():
                if 'reading' in cell and 'proved' in cell:
                    err('matrix 出现 family×basis 混格：%s' % cell)
        # checked-sample 恒等：verdict 合法 + 与 summary 精度节同源
        cp_ = os.path.join(res, 'checked-sample.csv')
        if os.path.exists(cp_):
            import csv as _csv
            with open(cp_, encoding='utf-8') as fh:
                srows = list(_csv.DictReader(fh))
            for s in srows:
                if s.get('verdict') not in ('right', 'wrong', 'unsure', ''):
                    err('checked-sample %s 非法 verdict' % s.get('id'))
                if not s.get('checked_by') or not s.get('date'):
                    err('checked-sample %s 缺 checked_by/date' % s.get('id'))
            if os.path.exists(sp):
                sm = json.load(open(sp, encoding='utf-8'))
                if sm.get('precision', {}).get('sampled') != len(srows):
                    err('summary precision.sampled 与 checked-sample 行数不符')
        # formalisation.json（仓根）：必填字段 + prover 与工具链同源 + results 指向实存
        root = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
        fp = os.path.join(root, 'formalisation.json')
        if not os.path.exists(fp):
            err('仓根 formalisation.json 缺失（STANDARDS §1）')
        else:
            form = json.load(open(fp, encoding='utf-8'))
            for f in ['jurisdiction', 'scope', 'as_of', 'sources', 'levels',
                      'prover', 'results', 'licence']:
                if f not in form:
                    err('formalisation.json 缺字段 %s' % f)
            if form.get('jurisdiction') != 'CN':
                err('formalisation jurisdiction 应为 CN')
            tc_path = os.path.join(C, 'lean', 'lean-toolchain')
            if os.path.exists(tc_path):
                tc = open(tc_path).read().strip()   # leanprover/lean4:v4.36.0
                ver = tc.rsplit(':', 1)[-1].lstrip('v')
                if form.get('prover') != 'lean %s' % ver:
                    err('formalisation prover「%s」与 lean-toolchain「%s」不同源'
                        % (form.get('prover'), tc))
            rel = form.get('results', '')
            if rel and not os.path.isdir(os.path.join(root, rel.rstrip('/'))):
                err('formalisation results 指向目录不存在：%s' % rel)
            # sources 钉死恒等：逐件映射自 documents.jsonl（去重后条数一致）。
            # 阶段五（item 112）：修法历史底座的新增版本文档源挂
            # formalisation.history.sources（现有 sources 不动），故去重集
            # 排除 history 源 URL 命中的文档，另在第九段单独验。
            hist_urls = {s['url'] for s in form.get('history', {}).get('sources', [])}
            seen = set()
            for d in docs:
                if (d.get('source_url') or '') in hist_urls:
                    continue
                seen.add((d.get('source_url') or '', d.get('source_sha256') or ''))
            if len(form.get('sources', [])) != len(seen):
                err('formalisation sources 条数 %d != documents 去重源 %d'
                    % (len(form.get('sources', [])), len(seen)))
        # 对账台账在位且自洽（一次性对账，item 97 第 7 条）
        rp = os.path.join(C, 'checks', 'source-reconciliation.json')
        if not os.path.exists(rp):
            err('checks/source-reconciliation.json 缺失（取源对账台账）')
        else:
            rec = json.load(open(rp, encoding='utf-8'))
            mc = rec.get('method_counts', {})
            if sum(mc.values()) != rec.get('corpus_documents'):
                err('source-reconciliation method_counts 总数 != corpus_documents')
            if rec.get('ledger_hit', 0) + rec.get('ledger_gap', 0) != rec.get('corpus_documents'):
                err('source-reconciliation hit+gap != corpus_documents')
            # 阶段五（item 110）：留证回补后缺口必须清零；回补分档恒等于台账缺口
            eb = rec.get('evidence_backfill', {})
            if rec.get('ledger_gap', 0) and (
                    eb.get('trio', 0) + eb.get('fallback_fulltext', 0)
                    != rec.get('ledger_gap', 0)):
                err('evidence_backfill 分档合计 != ledger_gap（留证回补不恒等）')
            if rec.get('evidence_gap', 0):
                err('留证缺口未清零：%s 件无任何留证档' % rec['evidence_gap'])

    # 8. figureSlip 机械化可查面（阶段五 item 110，缺口 ④ 处置）——两检逻辑见
    # _figureslip_check 文档；盲区边界与人工抽样口径成文在 report-10 与
    # docs/standards-alignment.md 缺口节。
    _figureslip_check(docs, arts, xr, err)
    # 9. 阶段五修法历史底座（item 112）：版次链恒等 + history 源 + 复算样板在位
    hist_docs = [d for d in docs if d.get('version_of')]
    if not hist_docs:
        err('修法历史底座：无任何 version_of 版次文档（先跑 build_law_history.py）')
    else:
        HF = ['version_no', 'version_kind', 'version_stage']
        for d in hist_docs:
            for f in HF:
                if f not in d:
                    err('%s 版次记录缺字段 %s' % (d['doc_id'], f))
            if d['version_kind'] not in ('history', 'baseline'):
                err('%s 非法 version_kind：%s' % (d['doc_id'], d['version_kind']))
        # 版次链恒等：同 version_of 家族按生效日排序，前版 expire 必须等于
        # 后版 effective（lexifina 版次链本地化：区间无缝不重叠）
        fam_groups = collections.defaultdict(list)
        for d in hist_docs:
            fam_groups[d['version_of']].append(d)
        for fam, members in fam_groups.items():
            ms = sorted(members, key=lambda x: x['effective_date'])
            ids = [m['doc_id'] for m in ms]
            if len(set(ids)) != len(ids):
                err('版次链 %s 版本重复' % fam)
            for a, b in zip(ms, ms[1:]):
                if a.get('expire_date') != b['effective_date']:
                    err('版次链 %s：%s expire %s != %s effective %s'
                        % (fam, a['doc_id'], a.get('expire_date'), b['doc_id'],
                           b['effective_date']))
        # formalisation.history 节：在位 + 新增版本文档源逐件钉死
        form_path = os.path.join(os.path.abspath(os.path.join(
            os.path.dirname(os.path.abspath(__file__)), '..')), 'formalisation.json')
        form2 = json.load(open(form_path, encoding='utf-8')) if os.path.exists(form_path) else {}
        hist = form2.get('history')
        if not hist:
            err('formalisation.json 缺 history 节（阶段五）')
        else:
            hs = {(s['url'], s['sha256']) for s in hist.get('sources', [])}
            new_hist = [d for d in docs if d['doc_id'] in
                        ('ypfl-2015', 'ypstl-2024', 'ypsd-2024')]
            for d in new_hist:
                if (d.get('source_url'), d.get('source_sha256')) not in hs:
                    err('%s 源未钉入 formalisation.history.sources' % d['doc_id'])
            # 法族台账与语料同源（版本 doc_id 实存）
            for fam, meta in hist.get('families', {}).items():
                for v in meta.get('versions', []):
                    if v['doc_id'] not in {d['doc_id'] for d in docs}:
                        err('manifest/formalisation 法族 %s 版本 %s 文档缺位'
                            % (fam, v['doc_id']))
    # 复算样板在位且自洽（predictive-power 两段产物）
    pp_path = os.path.join(C, 'checks', 'predictive-power.json')
    pp_report = os.path.join(C, 'checks', 'predictive-power-report.md')
    docs_pp_md = os.path.join(os.path.abspath(os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..')),
        'docs', 'predictive-power.md')
    for p in (pp_path, pp_report, docs_pp_md):
        if not os.path.exists(p):
            err('复算样板缺失：%s（先跑 predictive_power.py / 成文 docs/predictive-power.md）'
                % os.path.basename(p))
    if os.path.exists(pp_path) and os.path.exists(pp_report):
        pp = json.load(open(pp_path, encoding='utf-8'))
        if pp.get('horizons_years') != [1, 5, 10]:
            err('predictive-power 视界口径 != 1/5/10 年')
        n_tr = 0
        for fam, fo in pp.get('families', {}).items():
            for v in fo.get('versions', []):
                if v not in doc_ids:
                    err('predictive-power 法族 %s 版本 %s 文档缺位' % (fam, v))
            for t in fo.get('transitions', []):
                n_tr += 1
                if t['from'] not in doc_ids or t['to'] not in doc_ids:
                    err('流转 %s→%s 文档缺位' % (t['from'], t['to']))
                if t['from_effective'] >= t['to_effective']:
                    err('流转 %s→%s 生效日倒退' % (t['from'], t['to']))
                for hk in ('1y', '5y', '10y'):
                    cell = t['hits'][hk]
                    if cell['defects'] != t['defect_count']:
                        err('流转 %s→%s 命中分母 != 缺陷数' % (t['from'], t['to']))
                    if t['defect_free'] and t['defect_count'] != 0:
                        err('流转 %s→%s defect_free 但缺陷非 0' % (t['from'], t['to']))
        if n_tr < 3:
            err('复算样板流转不足 3 条（两法一条例至少各 1 条）')
        md_txt = open(pp_report, encoding='utf-8').read()
        if '命中率' not in md_txt or '剩余待圈' not in md_txt:
            err('predictive-power-report.md 缺命中率/待圈范围节')
    if os.path.exists(docs_pp_md):
        md2 = open(docs_pp_md, encoding='utf-8').read()
        for kw in ('1/5/10', '复算步骤', '剩余待圈范围'):
            if kw not in md2:
                err('docs/predictive-power.md 缺关键节「%s」' % kw)
    # manifest 历史节在位
    if not manifest.get('history'):
        err('manifest 缺 history 节（阶段五）')

    # 10. 阶段五（item 111）：logic 族发现合法性——kind 必在映射表内 + 产出恒等 + 内置负控制
    lfp = os.path.join(C, 'checks', 'logic-findings-01.jsonl')
    lsp = os.path.join(C, 'checks', 'logic-check-stats.json')
    for f in ['checks/report-10.md', 'checks/logic-kinds-criteria.md']:
        if not os.path.exists(os.path.join(C, f)):
            err('%s 缺失（阶段五 logic 族公开证据）' % f)
    if not os.path.exists(lfp):
        err('checks/logic-findings-01.jsonl 缺失（先跑 scripts/check_logic_family.py）')
    elif os.path.exists(lsp):
        lstats = json.load(open(lsp, encoding='utf-8'))

        def logic_row_ok(r, logic_kinds):
            """单行合法性（抽成函数供内置负控制复用）。"""
            problems = []
            if r.get('family') != 'logic':
                problems.append('family≠logic：%s' % r.get('family'))
            if r.get('kind') not in logic_kinds:
                problems.append('kind 不属 logic 允许集合：%s' % r.get('kind'))
            if r.get('basis') not in BASES:
                problems.append('非法 basis：%s' % r.get('basis'))
            if r.get('severity') not in ('强错误', 'slip'):
                problems.append('非法 severity：%s' % r.get('severity'))
            return problems

        lfind = [json.loads(l) for l in open(lfp, encoding='utf-8')]
        logic_kinds = set(fmap.get('families', {}).get('logic', []))
        for r in lfind:
            for p in logic_row_ok(r, logic_kinds):
                err('logic 发现 %s：%s' % (r.get('id'), p))
        if lstats.get('findings_total') != len(lfind):
            err('logic-check-stats findings_total ≠ 发现行数：%s vs %d'
                % (lstats.get('findings_total'), len(lfind)))
        # 内置负控制：伪造一行非法 kind，验证器必须拒（检查本身有效，不是空转）
        fake = {'id': 'LOG-NC-999', 'family': 'logic', 'kind': 'notAKind',
                'basis': 'mechanical', 'severity': '强错误'}
        if logic_row_ok(fake, logic_kinds):
            pass   # 拒绝 → 门禁逻辑实作有效
        else:
            err('负控制失效：非法 kind 竟未拒（第十段空转）')

        # item 154：二读裁决文件合法性——三份 verdict 文件 id ⊆ findings + kind 恒等 +
        # verdict 枚举 + 非 right 判据必填 + 行数并集恒等 findings_total（82+4+17）
        # 并集恒等随 178 语料扩为两段口径（item 186）：三波 103 行覆盖
        # 恒等不破 + 待二读另册 145 行 并集恒等 findings 248 件（178 新采
        # 14 件 首跑随动机检 103→248，二读未随动 部分 如实 另册 登记，
        # 不补假裁决——诚实展示纪律）。
        # item 246 ② 销项 随动 扩为 四份 二读 文件：三波 103 + 440 件 193 波
        # 二读 = 543 行 二读 + 161 行 待二读 另册 = 704 件 findings 并集恒等
        # （193 波 456 件 中 16 件 由 ① 批 重裁 映射 覆盖 沿 175 代 判据；
        # 56 件 LOG-CONF-001..080 系 ① 批 defs 重排 致 失配 挂账 标 246 波
        # 待 二读；105 件 186 波 仍 挂账）。负控制 沿用。
        # item 292 取源收尾批 随动：增补本 品种 正文 2 件 1,437 条 入库 +
        # 2015 截断 10 条 补录 令 logic 机检 环 缩（互引环 704→314 件），
        # 二读4 的 440 行 中 390 行 CIRC 裁决 对象 随 环 缩 永久 消失——
        # 沿 175/246 先例 不 补假裁决，result 台账 续记_item292 段 声明
        # 失配 390 行 已 对账（裁决 在案 对象 已 换 389 wrong + 1 right），
        # 并集 恒等 改为 sr_in（在 findings 内 二读 行 153）+ pend（待二读
        # 另册 161）= 314 件 过。
        # item 292 取源收尾批 随动：增补本 品种 正文 2 件 1,437 条 入库 +
        # 2015 截断 10 条 补录 令 logic 机检 环 缩（互引环 704→314 件），
        # 二读4 的 440 行 中 390 行 CIRC 裁决 对象（旧 LOG-CIRC-031..420 环
        # 发现）随 环 缩 永久 消失——沿 175/246 先例 不 补假裁决，
        # result 台账 续记_item292 段 声明 失配 390 行 已 对账（裁决 在案
        # 对象 已 换）。失配 行 id 容许 不在 findings（已 声明 对账），
        # 并集 恒等 改为 sr_in（在 findings 内 二读 行）+ pend == findings。
        # item 495 小尾巴清零批 随动：293 波 待二读 另册 7 件 异上下文
        # 复读裁决 销项 落盘 logic-second-read6.jsonl（沿 291 波 第六份
        # 先例），待二读 另册 收缩至 0 行；并集恒等 改为 sr_in 321 +
        # pend 0 = 321 过。
        sr_files = [('checks/logic-second-read.jsonl', 82),
                    ('checks/logic-second-read2.jsonl', 4),
                    ('checks/logic-second-read3.jsonl', 17),
                    ('checks/logic-second-read4.jsonl', 440),
                    ('checks/logic-second-read5.jsonl', 161),
                    ('checks/logic-second-read6.jsonl', 7),
                    ('checks/logic-second-read7.jsonl', 3)]
        fids = {r['id']: r for r in lfind}
        res10_pre = json.load(open(os.path.join(C, 'checks',
                                                'logic-second-read-result.json'),
                                   encoding='utf-8'))
        res292 = res10_pre.get('续记_item292', {})
        mis292 = set()
        if res292:
            for rel in ('checks/logic-second-read.jsonl',
                        'checks/logic-second-read2.jsonl',
                        'checks/logic-second-read3.jsonl',
                        'checks/logic-second-read4.jsonl',
                        'checks/logic-second-read5.jsonl'):
                for l in open(os.path.join(C, rel), encoding='utf-8'):
                    r = json.loads(l)
                    if r['id'] not in fids and (r.get('note') or '').strip():
                        mis292.add(r['id'])
        seen_sr = {}

        def sr_row_ok(r):
            """单行裁决合法性（抽成函数供内置负控制复用）。"""
            problems = []
            if r.get('id') not in fids and r.get('id') not in mis292:
                problems.append('id 不在 findings：%s' % r.get('id'))
            elif r.get('id') in fids and fids[r['id']].get('kind') != r.get('kind'):
                problems.append('kind 与 findings 行不恒等：%s' % r.get('id'))
            if r.get('verdict') not in ('right', 'wrong', 'unsure'):
                problems.append('非法 verdict：%s' % r.get('verdict'))
            note = (r.get('note') or '').strip()
            if not note:
                problems.append('判据为空（disagree 必填）：%s' % r.get('id'))
            return problems

        sr_total = 0
        all_sr = []
        for rel, expect in sr_files:
            srp = os.path.join(C, rel)
            if not os.path.exists(srp):
                err('二读裁决文件缺失：%s' % rel)
                continue
            srows = [json.loads(l) for l in open(srp, encoding='utf-8')]
            if len(srows) != expect:
                err('%s 行数 ≠ %d：%d' % (rel, expect, len(srows)))
            sr_total += len(srows)
            all_sr.extend(srows)
            for r in srows:
                for sp in sr_row_ok(r):
                    err('二读裁决 %s：%s' % (rel, sp))
                if r.get('id') in seen_sr:
                    err('二读裁决 id 重复：%s（%s / %s）' % (r['id'], seen_sr[r['id']], rel))
                seen_sr[r['id']] = rel
        # 并集恒等随 178 语料扩为两段口径（item 186）：三波 103 行覆盖
        # 恒等不破 + 待二读另册 145 行 并集恒等 findings 248 件（178 新采
        # 14 件 首跑随动机检 103→248，二读未随动 部分 如实 另册 登记，
        # 不补假裁决——诚实展示纪律）。
        pend_path = os.path.join(C, 'checks/logic-second-read-pending.jsonl')
        pend_total = 0
        seen_p = {}

        def pend_row_ok(r):
            """另册单行合法性（负控制复用，与 sr_row_ok 同构）。"""
            problems = []
            if r.get('id') not in fids and r.get('id') not in mis292:
                problems.append('id 不在 findings：%s' % r.get('id'))
            elif r.get('id') in fids and fids[r['id']].get('kind') != r.get('kind'):
                problems.append('kind 与 findings 行不恒等：%s' % r.get('id'))
            if r.get('status') != '待二读':
                problems.append('非法状态：%s' % r.get('status'))
            if not (r.get('note') or '').strip():
                problems.append('挂账判据为空：%s' % r.get('id'))
            return problems

        if not os.path.exists(pend_path):
            err('待二读另册缺失：checks/logic-second-read-pending.jsonl'
                '（先跑 scripts/make_logic_pending_ledger.py）')
        else:
            prows = [json.loads(l) for l in open(pend_path, encoding='utf-8')]
            pend_total = len(prows)
            for r in prows:
                for pp in pend_row_ok(r):
                    err('待二读另册 %s：%s' % (r.get('id'), pp))
                if r.get('id') in seen_p or r.get('id') in seen_sr:
                    err('待二读另册 id 重复/与二读行重叠：%s' % r.get('id'))
                seen_p[r.get('id')] = True
        sr_in = sum(1 for r in all_sr if r['id'] in fids)
        if sr_in + pend_total != len(lfind) or \
                (set(seen_sr) & set(fids)) | set(seen_p) != set(fids):
            err('二读+待二读并集恒等失配：%d 行二读（在 findings 内 %d）'
                ' + %d 行待二读 vs findings %d'
                % (sr_total, sr_in, pend_total, len(lfind)))
        # 失配销项台账（内容层对账面，175 先例→246 销项）：186 批 80 行
        # CONF 失配挂账经 246 对账重裁销项——result 台账续记_item246 段
        # 声明失配 80 行已对账重裁，销项后实算失配应为 0。续记_item186 段
        # 为历史挂账声明（不再门禁校验，销项后 n_mis 已归零）。
        res10 = json.load(open(os.path.join(C, 'checks',
                                            'logic-second-read-result.json'),
                               encoding='utf-8'))
        res246 = res10.get('续记_item246', {})
        n_mis = sum(1 for r in all_sr if r['id'] in fids
                    and fids[r['id']].get('finding') != r.get('finding'))
        res292 = res10.get('续记_item292', {})
        res293 = res10.get('续记_item293', {})
        res495 = res10.get('续记_item495', {})
        n_huan = (res292.get('环缩换簇行数', 0) + res293.get('失配对账行数', 0)
                  + res495.get('失配对账行数', 0))
        if not res246:
            err('result 缺续记_item246 段（80 行 CONF 失配销项应已声明）')
        elif res246.get('失配行数') != 80 or n_mis != n_huan:
            err('失配销项台账失实：声明失配 %s 行 / 环缩换簇声明 %s 行 / 实算失配 %d'
                % (res246.get('失配行数'), n_huan, n_mis))
        # 472 断点残数对账台账（item 496，247 波挂账 收口，沿 151 先例 挂到
        # 语料扩量波）：result 续记_item496 段 + checks/logic-residual-reconcile472.json
        # 恒等三档 自洽 + 真残数 0 → 另册 无 496 系新增 行 + 负控制。
        res496 = res10.get('续记_item496', {})
        recon_path = os.path.join(C, 'checks', 'logic-residual-reconcile472.json')

        def recon496_ok(rc, res):
            """472 对账台账 恒等三档 自洽（抽成函数供负控制复用）。"""
            problems = []
            t = rc.get('恒等三档', {})
            d1 = t.get('档一_247挂账在案', {})
            d2 = t.get('档二_现态实算', {})
            d3 = t.get('档三_472分解', {})
            if d1.get('findings_total') != 704 or \
                    d1.get('fresh再现', 0) + d1.get('断点残数', 0) != 704:
                problems.append('档一恒等 704=232+472 不破 失败')
            if d2.get('现态fresh再现', 0) + d2.get('现态fresh未再现', 0) != 704:
                problems.append('档二恒等 再现+未再现=704 不破 失败')
            nd = d2.get('未再现分解', {})
            if sum(nd.values()) != d2.get('现态fresh未再现', -1):
                problems.append('档二未再现分解 求和 ≠ 未再现数')
            a, m, z = d3.get('已闭合'), d3.get('失配'), d3.get('真残数')
            if a is None or m is None or z is None or a + m + z != 472:
                problems.append('档三 472 分解恒等 已闭合+失配+真残数=472 不破 失败')
            if res.get('断点残数') != 472 or res.get('已闭合') != a or \
                    res.get('失配') != m or res.get('真残数') != z:
                problems.append('result 续记_item496 段 与 台账 档三 不恒等')
            return problems

        if not res496:
            err('result 缺续记_item496 段（472 断点残数对账 应已 收口 声明）')
        elif not os.path.exists(recon_path):
            err('472 对账台账缺失：checks/logic-residual-reconcile472.json'
                '（先跑 scripts/reconcile_residual472.py）')
        else:
            rc496 = json.load(open(recon_path, encoding='utf-8'))
            for p496 in recon496_ok(rc496, res496):
                err('472 对账台账：%s' % p496)
            # 真残数 0 → 另册 无 496 波 新增 行（沿 291 波 另册 归零 纪律 的
            # 反面 核验：真残数 若 非零 应 见 registered_item=496 行）
            if rc496.get('真残数', {}).get('count') == 0:
                w496 = [r for r in (prows if os.path.exists(pend_path) else [])
                        if r.get('registered_item') == 496]
                if w496:
                    err('真残数 0 但另册 见 496 系行 %d 行' % len(w496))
        # 内置负控制：合法 472 台账必须被接受、恒等破一格必须被拒（实作有效非空转）
        fake_rc = json.loads(json.dumps(
            json.load(open(recon_path, encoding='utf-8'))
            if os.path.exists(recon_path) else
            {'恒等三档': {'档一_247挂账在案': {'findings_total': 704,
                          'fresh再现': 232, '断点残数': 472},
                          '档二_现态实算': {'现态fresh再现': 300,
                          '现态fresh未再现': 404,
                          '未再现分解': {'自引观察断点伪影行': 393,
                                          'CONF文本漂移失配行': 11}},
                          '档三_472分解': {'已闭合': 461, '失配': 11,
                                          '真残数': 0}},
             '真残数': {'count': 0}}))
        fake_res = {'断点残数': 472, '已闭合': 461, '失配': 11, '真残数': 0}
        if recon496_ok(fake_rc, fake_res):
            err('负控制失效：合法 472 台账 竟被拒（item 496 节空转）')
        fake_rc2 = json.loads(json.dumps(fake_rc))
        fake_rc2['恒等三档']['档三_472分解']['已闭合'] = 462
        if not recon496_ok(fake_rc2, fake_res):
            err('负控制失效：档三恒等 破 一格 竟未拒（item 496 节空转）')
        # 内置负控制：非法 verdict + 判据空的行必须被拒（本小节实作有效非空转）
        fake_sr1 = {'id': 'LOG-NC-998', 'kind': 'circular', 'verdict': 'maybe', 'note': 'x'}
        fake_sr2 = {'id': 'LOG-CONF-064', 'kind': 'circular', 'verdict': 'wrong', 'note': ' '}
        fake_sr3 = {'id': 'LOG-CONF-064', 'kind': 'conflictingDefinition', 'verdict': 'wrong', 'note': '判据非空'}
        if not sr_row_ok(fake_sr1) or not sr_row_ok(fake_sr2) or sr_row_ok(fake_sr3):
            err('负控制失效：非法二读行竟未拒（第十段二读节空转）')
        # 另册负控制（item 186 增例）：块外 id+非法状态 / 判据空 必须被拒
        fake_p1 = {'id': 'LOG-NC-997', 'kind': 'circular', 'status': '已复核', 'note': 'x'}
        fake_p2 = {'id': 'LOG-CONF-064', 'kind': 'conflictingDefinition', 'status': '待二读', 'note': ' '}
        if not pend_row_ok(fake_p1) or not pend_row_ok(fake_p2):
            err('负控制失效：非法另册行竟未拒（item 186 增例空转）')

    # 11. 阶段五收尾（item 143）：DRAFT 状态登记恒等——公示/征求意见态 417 件
    # 带 doc_status/doc_status_reason，现行态无字段；与 results DRAFT 行、
    # manifest draft_registry 节三方恒等。恒等式现行计数口径（counts.*）不随动：
    # DRAFT 态在 counts.documents 全量内，现行有效数经字段有无与之可区分。
    DRAFT_VALIDITY = {'公示稿', '征求意见中', '修订中（有征求意见稿）'}

    def draft_row_ok(d):
        """单件合法性（抽成函数供内置负控制复用）。"""
        problems = []
        v = d.get('validity') or ''
        tagged = 'doc_status' in d
        if v in DRAFT_VALIDITY and not tagged:
            problems.append('validity=%s 未带 doc_status' % v)
        if v not in DRAFT_VALIDITY and tagged:
            problems.append('现行态误标 DRAFT（validity=%s）' % v)
        if tagged and d.get('doc_status') != 'DRAFT':
            problems.append('doc_status 非 DRAFT：%s' % d.get('doc_status'))
        if tagged and not (d.get('doc_status_reason') or '').strip():
            problems.append('doc_status 带字段但登记理由为空')
        return problems

    draft_docs = [d for d in docs if 'doc_status' in d]
    draft_valid_docs = [d for d in docs if (d.get('validity') or '') in DRAFT_VALIDITY]
    for d in draft_docs:
        for p in draft_row_ok(d):
            err('DRAFT 登记 %s：%s' % (d.get('doc_id'), p))
    if len(draft_docs) != len(draft_valid_docs):
        err('DRAFT 态件数与 validity 集合不符：%d 带字段 vs %d 应带'
            % (len(draft_docs), len(draft_valid_docs)))
    # 内置负控制：两种非法行必须被拒（本段实作有效非空转）
    fake1 = {'doc_id': 'NC-1', 'validity': '公示稿'}                        # 应带未带 → 拒
    fake2 = {'doc_id': 'NC-2', 'validity': '公示稿', 'doc_status': 'DRAFT'}  # 理由空 → 拒
    if not draft_row_ok(fake1) or not draft_row_ok(fake2):
        err('负控制失效：非法 DRAFT 行竟未拒（第十一段空转）')
    # manifest draft_registry 节三方恒等
    dr = manifest.get('draft_registry')
    if not dr:
        err('manifest 缺 draft_registry 节（先跑 scripts/register_draft_corpus.py）')
    else:
        import collections as _c11
        dc = _c11.Counter(d['validity'] for d in draft_valid_docs)
        rc = {k: v for k, v in (dr.get('counts') or {}).items() if k != 'total'}
        if rc != dict(dc):
            err('draft_registry counts 分档与 documents 实况不符：%s vs %s'
                % (rc, dict(dc)))
        if (dr.get('counts') or {}).get('total') != len(draft_valid_docs):
            err('draft_registry total != DRAFT 态件数')
    # results DRAFT 行同源恒等（DRAFT-<doc_id> 行 = 417 件）
    resf = os.path.join(C, 'results', 'faults.jsonl')
    if os.path.exists(resf):
        n_draft_rows = sum(1 for l in open(resf, encoding='utf-8')
                           if json.loads(l).get('id', '').startswith('DRAFT-'))
        if n_draft_rows != len(draft_valid_docs):
            err('results DRAFT 行 %d != DRAFT 态件数 %d（先跑 build_standards_outputs.py）'
                % (n_draft_rows, len(draft_valid_docs)))

    if errors:
        print('FAIL %d 项：' % len(errors))
        for e in errors[:40]:
            print('  -', e)
        sys.exit(1)
    print('OK %d docs / %d articles / %d xrefs，manifest 恒等式、唯一性与序全绿' % (len(docs), len(arts), len(xr)))
    # 统一入口：语料门禁通过后串跑阶段三 Lean 门禁（check_drug_lean 只读语料，
    # 缺工具链时自报错误与安装指引，不静默跳过）。
    here = os.path.dirname(os.path.abspath(__file__))
    lean_script = os.path.join(here, 'check_drug_lean.py')
    if os.path.exists(lean_script):
        r = subprocess.run([sys.executable, lean_script, '--corpus', args.corpus],
                           capture_output=True, text=True)
        tail = (r.stdout or r.stderr).strip().splitlines()
        print('Lean 门禁：%s' % (tail[-1] if tail else '(无输出)'))
        if r.returncode != 0:
            print('\n'.join(tail[-8:]))
            sys.exit(1)
    sys.exit(0)

if __name__ == '__main__':
    main()