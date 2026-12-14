#!/usr/bin/env python3
"""drug-reg-lean-corpus 校验：manifest 恒等式、doc/条 唯一性与序、xref 归属。

用法：python3 scripts/check_drug_corpus.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。新语料批次的验收门禁（AGENTS.md 验证门禁的语料侧补充）。
"""
import json, os, sys, hashlib, argparse, collections, subprocess

ALLOWED_XREF_STATUS = {
    'intra-resolved', 'intra-dangling', 'resolved', 'resolved-alias',
    'external', 'external-named', 'unresolved-thislaw',
}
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

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(os.path.dirname(__file__), '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errors = []

    def err(msg): errors.append(msg)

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
              'checks/report-07.md', 'checks/report-08.md', 'CORRECTIONS.md']:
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