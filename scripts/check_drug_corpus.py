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
            # sources 钉死恒等：逐件映射自 documents.jsonl（去重后条数一致）
            seen = set()
            for d in docs:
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