#!/usr/bin/env python3
"""check_monitoring.py — C 监测层独立门禁（item 149）。

独立脚本，**不改动既有段**（check_drug_corpus.py / check_rules_registry.py
等零改动）：
  python3 scripts/check_monitoring.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。

检查内容：
1. 版本台账在位：guideline-versions.jsonl 每行合法、doc 行恰为 690 件
   指导原则 1:1、doc_id 唯一且 ⊆ documents.jsonl 指导原则集合、
   relation 行 relation_id 唯一、端点 doc_id 不越界；
2. 关系恒等：draft_to_current / draft_pending 的征求件与现行件方向、
   日期先后、征求特征逐条复算；predecessor_unknown 的 newer 必带修订版
   标记且 older 为空；revision_in_corpus 方向与修订标记复算；
   (relation, topic, newer, older) 四元组不重；
3. 失效检查恒等：zombie-references.jsonl 每行合法、id 唯一、
   severity ∈ {强,中,弱}、doc ⊆ 指导原则集合；by_severity / by_family /
   total 与逐行实算一致（分级不裁决——只验计数不验裁决）；
4. superseded 报警实作：被现行件引用的已废止版本 token（药典 2020年版）
   必已入僵尸发现清单，不得静默；报警件集合与实算一致；
5. unknown 计数如实：stats.json 三项 unknown 计数与 jsonl 实算逐一对账
   （修订版前驱不在档 / 公告指向未建档 / 版次前驱缺档），不虚报不吞报；
6. 药典监测：editions 三版登记在位、supersession 链 1 条 confirmed +
   1 条 unknown、gaps 非空（缺口如实列出）；
7. 零语料扰动：documents / articles / rules / xrefs 四文件与
   rules-registry.jsonl 的 sha256/bytes == manifest 登记值；
   三份 monitoring 产物 sha256 == manifest.monitoring.files 登记值；
8. 内置负控制：伪造越界端点 / 重复 doc 行 / 非法 severity 必被拒
   （拒绝 = 本门禁实作有效）。
"""
import json
import os
import re
import sys
import hashlib
import argparse

GUIDELINE_LEVEL = "指导原则"
RELATIONS = {"draft_to_current", "draft_pending", "predecessor_unknown",
             "reprint", "part_series", "issuance_notice",
             "edition_supersession", "edition_predecessor_unknown",
             "revision_in_corpus"}
SEVERITIES = {"强", "中", "弱"}
REV_MARKER = re.compile(r'[（(]\d{4}年?修订版[）)]?')
HERE = os.path.dirname(os.path.abspath(__file__))


def sha256_file(p):
    with open(p, 'rb') as f:
        return hashlib.sha256(f.read()).hexdigest()


def load_jsonl(path):
    rows = []
    for i, line in enumerate(open(path, encoding='utf-8'), 1):
        line = line.strip()
        if not line:
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError as e:
            raise SystemExit("FAIL: %s 第%d行非法 JSON：%s" % (path, i, e))
    return rows


def is_draft(d):
    return '征求' in (d.get('title') or '') or d.get('validity') == '征求意见中'


def validate(doc_rows, rel_rows, findings, stats, gl_ids, by_id, manifest,
             corpus, deep=True):
    """返回失败清单；空 = 绿。"""
    fails = []

    def fail(msg):
        fails.append(msg)

    # 1) doc 行恒等
    docs = [r for r in doc_rows if r.get('kind') == 'doc']
    rels = [r for r in rel_rows if r.get('kind') == 'relation']
    if len(docs) != len(gl_ids):
        fail("doc 行数 %d != 指导原则件数 %d" % (len(docs), len(gl_ids)))
    doc_ids = [r.get('doc_id') for r in docs]
    if len(set(doc_ids)) != len(doc_ids):
        fail("doc 行 doc_id 有重复")
    for did in doc_ids:
        if did not in gl_ids:
            fail("doc 行 %s 越出指导原则集合" % did)
    if set(doc_ids) != gl_ids:
        fail("指导原则集合与 doc 行不一一对应")
    seen_rid = set()
    quad = set()
    for r in rels:
        rid = r.get('relation_id')
        if rid in seen_rid:
            fail("relation_id 重复：%s" % rid)
        seen_rid.add(rid)
        if r.get('relation') not in RELATIONS:
            fail("非法 relation：%s" % r.get('relation'))
        q = (r.get('relation'), r.get('topic'),
             r.get('newer_doc_id'), r.get('older_doc_id'))
        if q in quad:
            fail("关系四元组重复：%s" % (q,))
        quad.add(q)
        for k in ('newer_doc_id', 'older_doc_id'):
            v = r.get(k)
            if v is not None and v not in gl_ids:
                fail("relation %s 端点 %s=%s 越界" % (rid, k, v))
        if r.get('status') not in ('confirmed', 'unknown'):
            fail("relation %s 非法 status" % rid)

    # 2) 关系方向复算
    for r in rels:
        rel, newer, older = r['relation'], r['newer_doc_id'], r['older_doc_id']
        nd, od = by_id.get(newer), by_id.get(older) if older else None
        if rel == 'draft_to_current':
            if not (nd and od and is_draft(od) and not is_draft(nd)
                    and od['publish_date'] < nd['publish_date']):
                fail("draft_to_current %s 方向/日期不复算通过" % r['relation_id'])
        elif rel == 'draft_pending':
            if not (nd and od and is_draft(nd) and not is_draft(od)
                    and nd['publish_date'] > od['publish_date']):
                fail("draft_pending %s 方向/日期不复算通过" % r['relation_id'])
        elif rel == 'predecessor_unknown':
            if not (nd and older is None and REV_MARKER.search(nd['title'])):
                fail("predecessor_unknown %s 修订标记/older 空不复算" % r['relation_id'])
        elif rel == 'revision_in_corpus':
            if not (nd and od and REV_MARKER.search(nd['title'])
                    and not REV_MARKER.search(od['title'])
                    and od['publish_date'] < nd['publish_date']):
                fail("revision_in_corpus %s 不复算通过" % r['relation_id'])
        elif rel == 'reprint':
            if not (nd and older is None and not is_draft(nd)
                    and '异主体' in (r.get('evidence') or '')):
                fail("reprint %s 异主体/older 空不复算" % r['relation_id'])
        elif rel == 'edition_supersession' or rel == 'edition_predecessor_unknown':
            if newer is not None:
                fail("版次关系 %s 的 newer_doc_id 应为空（版次节点非单件）"
                     % r['relation_id'])

    # 3) 僵尸发现恒等
    sev = {}
    fam = {}
    seen_fid = set()
    for f in findings:
        fid = f.get('id')
        if fid in seen_fid:
            fail("zombie id 重复：%s" % fid)
        seen_fid.add(fid)
        if f.get('severity') not in SEVERITIES:
            fail("zombie %s 非法 severity" % fid)
        if not str(f.get('kind', '')).startswith('Z'):
            fail("zombie %s 非法 kind" % fid)
        if f.get('doc') not in gl_ids:
            fail("zombie %s doc 越界" % fid)
        sev[f.get('severity')] = sev.get(f.get('severity'), 0) + 1
        fam[f.get('kind')] = fam.get(f.get('kind'), 0) + 1
    zs = stats.get('zombie_findings', {})
    if zs.get('by_severity') != sev:
        fail("zombie by_severity 不实：%s != %s" % (zs.get('by_severity'), sev))
    if zs.get('by_family') != fam:
        fail("zombie by_family 不实")
    if zs.get('total') != len(findings):
        fail("zombie total 不实")

    # 4) superseded 报警实作（不得静默）
    alerts = stats.get('superseded_alerts', {})
    cited = set(alerts.get('cited_by_current_docs', []))
    z2020_docs = {f['doc'] for f in findings
                  if f.get('kind') == 'Z3-药典2020年版'}
    current_ids = {i for i in gl_ids
                   if (by_id[i].get('validity') or '') in
                   ('现行有效', '修订中（有征求意见稿）')}
    if cited != (z2020_docs & current_ids):
        fail("superseded 报警集合与实算不一：%s != %s"
             % (sorted(cited), sorted(z2020_docs & current_ids)))
    silent = (z2020_docs & current_ids) - cited
    if silent:
        fail("已废止版本被现行件引用却未报警：%s" % sorted(silent))

    # 5) unknown 计数如实
    unk = stats.get('unknown', {})
    n_pu = sum(1 for r in rels if r['relation'] == 'predecessor_unknown')
    n_in = sum(1 for r in rels if r['relation'] == 'issuance_notice'
               and r['status'] == 'unknown' and r['newer_doc_id'] is None)
    n_ep = sum(1 for r in rels if r['relation'] == 'edition_predecessor_unknown')
    if unk.get('predecessor_external') != n_pu:
        fail("unknown.predecessor_external 不实")
    if unk.get('issuance_notice_target_unresolved') != n_in:
        fail("unknown.issuance_notice 不实")
    if unk.get('edition_predecessor') != n_ep:
        fail("unknown.edition_predecessor 不实")

    # 6) 药典监测在位
    ph = stats.get('pharmacopoeia', {})
    if ph.get('editions_tracked') != 3:
        fail("药典版次登记 != 3")
    ed_rels = [r for r in rels if r['relation'] == 'edition_supersession']
    ep_rels = [r for r in rels if r['relation'] == 'edition_predecessor_unknown']
    # item 178：2015年版颁布件（tz-ydwc-02，67号）补档后 2015→2020 更替
    # 关系由 公告 逐件验实 转 confirmed——supersession 恒 2 条 confirmed，
    # predecessor_unknown 清零（此前为 1 条 unknown 如实登记）
    if len(ed_rels) != 2 or any(r['status'] != 'confirmed' for r in ed_rels):
        fail("药典 版次更替链 缺位或状态不实（应 2 条 confirmed）")
    topics = {r['topic'] for r in ed_rels}
    if not any('2025' in t and '2020' in t for t in topics) or \
            not any('2020' in t and '2015' in t for t in topics):
        fail("药典 2025←2020 / 2020←2015 更替链 缺位")
    if len(ep_rels) != 0:
        fail("药典 前驱 unknown 登记应随 67 号补档清零")
    if not ph.get('gaps'):
        fail("药典缺口未如实列出")

    # 7) 零语料扰动 + 产物恒等
    reg = manifest.get('files', {})
    for name in ('documents.jsonl', 'articles.jsonl', 'xrefs.jsonl'):
        want = reg.get(name, {})
        p = os.path.join(corpus, name)
        if sha256_file(p) != want.get('sha256') or \
                os.path.getsize(p) != want.get('bytes'):
            fail("四文件扰动：%s 与 manifest 登记不一" % name)
    rules_want = manifest.get('phase4_typing', {}).get('files', {}).get('rules.jsonl', {})
    p = os.path.join(corpus, 'rules.jsonl')
    if sha256_file(p) != rules_want.get('sha256') or \
            os.path.getsize(p) != rules_want.get('bytes'):
        fail("rules.jsonl 扰动")
    regw = manifest.get('rules_registry', {}).get('files', {}).get(
        'checks/rules-registry.jsonl', {})
    p = os.path.join(corpus, 'checks', 'rules-registry.jsonl')
    if sha256_file(p) != regw.get('sha256') or os.path.getsize(p) != regw.get('bytes'):
        fail("rules-registry.jsonl 扰动")
    mon = manifest.get('monitoring', {}).get('files', {})
    for name, want in mon.items():
        p = os.path.join(corpus, name)
        if not os.path.exists(p):
            fail("monitoring 产物缺位：%s" % name)
            continue
        if sha256_file(p) != want.get('sha256'):
            fail("monitoring 产物与 manifest 登记不一：%s" % name)

    # 8) 负控制（内存态伪造必被拒；仅顶层跑一次，不再递归）
    if not deep:
        return fails
    fake = list(doc_rows) + [{"kind": "relation", "relation_id": "GV-NEG-999",
                              "relation": "draft_to_current", "topic": "t",
                              "newer_doc_id": "not-a-guideline",
                              "older_doc_id": None, "status": "confirmed"}]
    f2 = validate([r for r in fake if r.get('kind') == 'doc'],
                  [r for r in fake if r.get('kind') == 'relation'],
                  findings, stats, gl_ids, by_id,
                  dict(manifest, files={}, phase4_typing={}, rules_registry={},
                       monitoring={}), corpus, deep=False)
    if not any('越界' in m for m in f2):
        fail("负控制失败：越界端点未被拒")
    dup = list(doc_rows) + [dict(doc_rows[0])]
    f3 = validate([r for r in dup if r.get('kind') == 'doc'],
                  rel_rows, findings, stats, gl_ids, by_id,
                  dict(manifest, files={}, phase4_typing={}, rules_registry={},
                       monitoring={}), corpus, deep=False)
    if not any('重复' in m for m in f3):
        fail("负控制失败：重复 doc 行未被拒")
    badf = list(findings) + [dict(findings[0], id='ZOMBIE-NEG-999',
                                  severity='极强')]
    f4 = validate(doc_rows, rel_rows, badf, stats, gl_ids, by_id,
                  dict(manifest, files={}, phase4_typing={}, rules_registry={},
                       monitoring={}), corpus, deep=False)
    if not any(('severity' in m or 'by_severity' in m) for m in f4):
        fail("负控制失败：非法 severity 未被拒")
    return fails


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=os.path.join(HERE, "..", "corpus", "drug-reg-lean"))
    ap.add_argument("--quiet", action="store_true")
    args = ap.parse_args()
    corpus = args.corpus
    mon_dir = os.path.join(corpus, 'checks', 'monitoring')
    for name in ('guideline-versions.jsonl', 'zombie-references.jsonl', 'stats.json'):
        if not os.path.exists(os.path.join(mon_dir, name)):
            print("FAIL: 缺产物 checks/monitoring/%s" % name)
            return 1
    docs = [json.loads(l) for l in open(os.path.join(corpus, 'documents.jsonl'),
                                        encoding='utf-8')]
    gl = [d for d in docs if d.get('level') == GUIDELINE_LEVEL]
    gl_ids = {d['doc_id'] for d in gl}
    by_id = {d['doc_id']: d for d in gl}
    rows = load_jsonl(os.path.join(mon_dir, 'guideline-versions.jsonl'))
    doc_rows = [r for r in rows if r.get('kind') == 'doc']
    rel_rows = [r for r in rows if r.get('kind') == 'relation']
    findings = load_jsonl(os.path.join(mon_dir, 'zombie-references.jsonl'))
    stats = json.load(open(os.path.join(mon_dir, 'stats.json'), encoding='utf-8'))
    manifest = json.load(open(os.path.join(corpus, 'manifest.json'), encoding='utf-8'))
    fails = validate(doc_rows, rel_rows, findings, stats, gl_ids, by_id,
                     manifest, corpus)
    if fails:
        for m in fails:
            print("FAIL:", m)
        return 1
    if not args.quiet:
        print("monitoring 门禁绿：doc %d 件 1:1、relation %d 条、"
              "zombie %d 条、unknown 三项对账平、零扰动、负控制 3 例被拒"
              % (len(doc_rows), len(rel_rows), len(findings)))
    return 0


if __name__ == '__main__':
    sys.exit(main())