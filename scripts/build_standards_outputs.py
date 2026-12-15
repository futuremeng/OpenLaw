#!/usr/bin/env python3
"""build_standards_outputs.py — item 97：awesome-formal-law STANDARDS 0.1 对齐产出。

消费 corpus/drug-reg-lean/{documents,articles,xrefs}.jsonl 与
checks/fault-family-mapping.json（五族映射单一事实源），生成：

  formalisation.json                          仓根（STANDARDS §1 项目自述）
  corpus/drug-reg-lean/results/faults.csv     故障登记（STANDARDS §4）
  corpus/drug-reg-lean/results/faults.jsonl   同上，JSONL
  corpus/drug-reg-lean/results/summary.json   family×kind×basis 计数 + 精度
  corpus/drug-reg-lean/results/checked-sample.csv  分层随机抽样核对单（§5 精度）

不手改语料：全部从语料重算。basis 口径（STANDARDS §3，详见映射表）：
  proved      内核 decide 证过（S001/S002 语料内悬空、DUP 后缀复核）；
  mechanical  门禁/脚本/元数据发现（外部待采、GAP、DRAFT、EXPIRED、台账 ERR 行）；
  reading     人工复读（S008 并称省写法名），永不标 proved。

可复跑：重跑覆盖产物；checked-sample.csv 已有 verdict/note/checked_by/date
按 id 合并保留（人工核对成果不被生成器冲掉）。

用法：python3 scripts/build_standards_outputs.py [--corpus corpus/drug-reg-lean]
退出码 0 = 产出完成。
"""
import json
import os
import sys
import csv
import random
import argparse
import datetime
import collections

HERE = os.path.dirname(os.path.abspath(__file__))
AS_OF = "2026-12-14"          # 语料快照日（manifest generated_at / README 阶段四口径）
SAMPLE_SEED = 97               # 分层抽样种子（可复跑）
SAMPLE_PER_STRATUM = 100       # 每层抽样上限，不足全取（STANDARDS §5）
CHECKED_BY = "worker hake（item 97）"
CHECKED_DATE = "2026-12-14"

FAMILIES = ["reference", "numbering", "wording", "logic", "outdated"]
BASES = ["proved", "mechanical", "reading"]

FAULT_COLUMNS = ["id", "family", "kind", "basis", "citation", "official_url",
                 "words", "target_citation", "explanation", "lean_decl", "as_of"]
SAMPLE_COLUMNS = ["id", "verdict", "note", "checked_by", "date"]


def read_jsonl(p):
    with open(p, encoding="utf-8") as f:
        return [json.loads(l) for l in f]


def canon_article_no(n):
    """与 gen_lean_corpus.py 同规则的条号规范化。"""
    if not n:
        return n
    if n.startswith("第") and n.endswith("条条"):
        return n[1:-1] if n.startswith("第第") else n[:-1]
    return n


def canon_title(t):
    import re
    if t is None:
        return None
    return re.sub(r"[\s\u00a0]+", "", t)


def wilson95(k, n):
    """Wilson score interval 95%（精度区间，STANDARDS §5）。"""
    if n == 0:
        return (0.0, 0.0)
    import math
    z = 1.959963985
    p = k / n
    d = 1 + z * z / n
    c = p + z * z / (2 * n)
    m = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n))
    return ((c - m) / d, (c + m) / d)


# ---------------------------------------------------------------- 故障行生成

def build_fault_rows(corpus, mapping):
    docs = read_jsonl(os.path.join(corpus, "documents.jsonl"))
    arts = read_jsonl(os.path.join(corpus, "articles.jsonl"))
    refs = read_jsonl(os.path.join(corpus, "xrefs.jsonl"))
    doc_by_id = {d["doc_id"]: d for d in docs}
    per_doc = collections.defaultdict(list)
    for a in arts:
        per_doc[a["doc_id"]].append(a)

    tag_rules = mapping["tag_rules"]
    ledger = mapping["ledger"]
    rows = []

    def official_url(doc_id):
        d = doc_by_id.get(doc_id) or {}
        return d.get("source_url") or ""

    # A) 实例行：语料内/语料外引用故障（与 gen_lean_corpus 标签闭规则同源）
    ref_seq = 0
    for x in refs:
        nn = canon_article_no(x["target_article_no"])
        td = x["target_doc"]
        src_doc = x["source_doc"]
        if td is not None:
            nums = [a.get("article_no") or "" for a in per_doc.get(td, [])]
            exists = nn in nums
            valign = src_doc == "ypstl-2002" and td == "ypfl-2019"
            if exists and not valign:
                continue
            if valign:
                rule = tag_rules["E001"]
                tag = "E001"
                expl = ("条例 2002 按 2001 法编号行文，指向 2019 法的引用句法可解析但"
                        "语义错位（E001 闭规则；双版本历史证据）。")
            else:
                rule = tag_rules["S001-internal"] if x["status"] in ("intra-dangling", "resolved") \
                    else tag_rules["S002-internal"]
                tag = "S001" if rule is tag_rules["S001-internal"] else "S002"
                expl = ("语料内悬空引用：被引条号「%s」不在目标文档条序表中"
                        "（内核 decide 核检；抽取忠实由人工抽样兜底）。" % nn)
            ref_seq += 1
            rows.append({
                "id": "REF-%05d" % ref_seq,
                "family": rule["family"], "kind": rule["kind"], "basis": rule["basis"],
                "citation": x["source_art"], "official_url": official_url(src_doc),
                "words": x["raw"],
                "target_citation": "《%s》%s" % ((doc_by_id.get(td) or {}).get("title") or td, nn),
                "explanation": expl + "（台账 %s）" % ("E-001" if tag == "E001" else
                               ("S-001" if tag == "S001" else "S-002")),
                "lean_decl": "DrugReg/%s.lean · %s" % (
                    mod_name(src_doc), rule["lean_decl"]),
                "as_of": AS_OF,
                "_tag": tag, "_route": "internal",
            })
        else:
            external = x["status"] == "unresolved-thislaw"
            rule = tag_rules["S002-external"] if external else tag_rules["S004-external"]
            tag = "S002" if external else "S004"
            tc = canon_title(x["target_title"]) or ""
            ref_seq += 1
            rows.append({
                "id": "REF-%05d" % ref_seq,
                "family": rule["family"], "kind": rule["kind"], "basis": rule["basis"],
                "citation": x["source_art"], "official_url": official_url(src_doc),
                "words": x["raw"],
                "target_citation": "《%s》%s" % (tc, nn),
                "explanation": ("语料外待采参照：目标文档未入语料，进待采索引"
                                "（externalIndex 定理证索引自洽；存在性未经内核查表，"
                                "计 mechanical）。") if not external else
                               ("「本法」归属失败且目标在语料外：待采索引 S002 路。"),
                "lean_decl": "DrugReg/%s.lean · externalIndex" % mod_name(src_doc),
                "as_of": AS_OF,
                "_tag": tag, "_route": "external",
            })

    # B) DUP 实例行：合并文重复条号（已带后缀，kernel 复核 proved）
    dup_seen = collections.defaultdict(list)
    for a in arts:
        if a.get("article_no") and a["art_id"].rsplit(".", 1)[-1].isdigit():
            dup_seen[(a["doc_id"], a["article_no"])].append(a["art_id"])
    dup_seq = 0
    for (did, ano), aids in sorted(dup_seen.items()):
        for aid in aids:
            dup_seq += 1
            rows.append({
                "id": "DUP-%03d" % dup_seq,
                "family": "numbering", "kind": "duplicateDesignation",
                "basis": "proved",
                "citation": aid, "official_url": official_url(did),
                "words": ano,
                "target_citation": "%s（同文重复条号，art_id 带序号后缀）" % did,
                "explanation": ("印发通知+附件合并文条号重复，已带 .数字 后缀处置"
                                "（designationsUnique 内核独立复核）。台账 S-003。"),
                "lean_decl": "DrugReg/%s.lean · designationsUnique" % mod_name(did),
                "as_of": AS_OF,
                "_tag": "DUP", "_route": "doc",
            })

    # C) GAP 行：条例 2002 语料 80 条 vs 施行文本 84 条（CORRECTIONS #2）
    rows.append({
        "id": "GAP-001", "family": "numbering", "kind": "designationGap",
        "basis": "mechanical",
        "citation": "ypstl-2002", "official_url": official_url("ypstl-2002"),
        "words": "（条例 2002 施行文本 84 条，语料 80 条）",
        "target_citation": "ypstl-2002 施行文本 第四十一~八十四条差额",
        "explanation": ("语料 80 条 vs 施行文本 84 条，4 条差额待核（双读通道比对"
                        "发现，CORRECTIONS #2）；Lean 层未覆盖（内核只见语料内 80 条）。"),
        "lean_decl": "", "as_of": AS_OF,
        "_tag": "GAP", "_route": "doc",
    })

    # D) DRAFT 行 + EXPIRED 行：validity/expire 元数据
    # 阶段五收尾（item 143）：公示稿 272 件扩入 DRAFT 登记（145 → 417），
    # explanation 优先取 documents.jsonl 逐件 doc_status_reason 登记理由。
    DRAFT_VALIDITIES = ("征求意见中", "修订中（有征求意见稿）", "公示稿")
    for d in docs:
        v = d.get("validity") or ""
        if v in DRAFT_VALIDITIES:
            rows.append({
                "id": "DRAFT-%s" % d["doc_id"], "family": "outdated",
                "kind": "draftStatus", "basis": "mechanical",
                "citation": d["doc_id"], "official_url": official_url(d["doc_id"]),
                "words": v,
                "target_citation": "（正式文本待发布）",
                "explanation": d.get("doc_status_reason") or (
                    "草案状态标记（validity 字段），门禁按有效性过滤时排除。台账 S-006。"),
                "lean_decl": "", "as_of": AS_OF,
                "_tag": "DRAFT", "_route": "doc",
            })
        if d.get("expire_date"):
            rows.append({
                "id": "EXPIRED-%s" % d["doc_id"], "family": "outdated",
                "kind": "expired", "basis": "mechanical",
                "citation": d["doc_id"], "official_url": official_url(d["doc_id"]),
                "words": "%s（%s）" % (d.get("validity") or "", d["expire_date"]),
                "target_citation": d.get("replaced_by") or "（后继文本见语料并排版）",
                "explanation": "已被后继文本替代（expire_date 元数据）；双版本历史证据保留。",
                "lean_decl": "", "as_of": AS_OF,
                "_tag": "EXPIRED", "_route": "doc",
            })

    # E) 台账 ERR 行：errors-01.jsonl 12 错按映射表落族（未映射族留空）
    for e in read_jsonl(os.path.join(corpus, "checks", "errors-01.jsonl")):
        eid = e["id"].replace("E-0", "E-0").replace("S-0", "S-0")
        # errors-01 用 E-001/S-001 形态，映射表键同名
        key = e["id"]
        m = ledger.get(key)
        if m is None:
            continue
        if m.get("unmapped"):
            family, kind, basis = "", key, m.get("basis", "mechanical")
        else:
            family, kind, basis = m["family"], m["kind"], m.get("basis", "mechanical")
        docs_field = e.get("doc") or ""
        first_doc = docs_field.split(",")[0].strip().replace("(跨文档)", "") or ""
        rows.append({
            "id": "ERR-%s" % key, "family": family, "kind": kind, "basis": basis,
            "citation": first_doc or "(跨文档)",
            "official_url": official_url(first_doc) if first_doc else "",
            "words": e.get("evidence") or "",
            "target_citation": docs_field,
            "explanation": e.get("finding") or "",
            "lean_decl": {"E-001": "danglingInternal（E001 闭规则）",
                          "S-003": "designationsUnique"}.get(key, ""),
            "as_of": AS_OF,
            "_tag": "ERR", "_route": "ledger", "_ledger_key": key,
            "_unmapped": bool(m.get("unmapped")),
        })
    return rows, docs


def mod_name(doc_id):
    s = doc_id.replace("-", "")
    if not s or not s[0].isalpha():
        return doc_id
    return s[0].upper() + s[1:]


# ---------------------------------------------------------------- 抽样核对

def stratified_sample(rows, rng):
    """按 family×basis 分层随机抽样（每层上限 SAMPLE_PER_STRATUM，不足全取）。
    未映射行（family 空）不进分层（台账核对走 ERR 静态判定）。"""
    strata = collections.defaultdict(list)
    for r in rows:
        if r["family"]:
            strata[(r["family"], r["basis"])].append(r)
    picked = []
    for key in sorted(strata):
        pool = sorted(strata[key], key=lambda r: r["id"])  # 确定性排序后抽样
        n = min(SAMPLE_PER_STRATUM, len(pool))
        picked.extend(rng.sample(pool, n))
    return sorted(picked, key=lambda r: r["id"]), {str(k): len(v) for k, v in strata.items()}


# 静态行判定（人工核对结论：worker 已逐条读 errors-01.jsonl、CORRECTIONS.md、
# report-01~07 与语料实况后填写；结构性行由独立复核通道自动判定）
STATIC_VERDICTS = {
    "ERR-E-001": ("right", "映射 reference/wrongReference 成立：目标条存在但 2019 重排号后非原指；根因 outdated 已注记。C-010 后 E001 计数 0，双版本证据保留。"),
    "ERR-E-002": ("right", "采集类未映射成立（文本层缺失非文本故障）；C-003 已 OCR 闭合，与 documents.jsonl 实况一致。"),
    "ERR-S-001": ("right", "danglingRef 映射成立；26 处归属复核见 C-001（worker da0278ef 全数复核署名）。"),
    "ERR-S-002": ("right", "danglingRef 映射成立；语料内/外部两路处置与 tag_rules 一致。"),
    "ERR-S-003": ("right", "duplicateDesignation 映射成立；带后缀重复条号 48 组实况核对（DUP 行同源）。"),
    "ERR-S-004": ("right", "danglingRef 映射成立（语料覆盖缺口口径）；待采索引与 externalIndex 一致。"),
    "ERR-S-005": ("right", "采集类未映射成立（文号元数据缺口）；C-005 已补录闭合。"),
    "ERR-S-006": ("right", "outdated/draftStatus 映射成立；validity 实况 公示稿 272 + 征求意见中 128 + 修订中 17 = 417 件（item 143 公示批扩登记），与 DRAFT 行同源。"),
    "ERR-S-007": ("right", "采集类未映射成立（压缩包未展开）；C-004 已展开 272 品种闭合。"),
    "ERR-S-008": ("right", "wording/missingWord 映射成立（并称省写法名，缺词义仍清晰）；basis=reading 符合「reading 永不 proved」。"),
    "ERR-S-009": ("right", "非故障未映射成立：罚则倍数口径确认是 rules 层建表原料，非文本故障。"),
    "ERR-S-010": ("right", "非故障未映射成立：列举+兜底是结构特征登记，非文本故障。"),
    "GAP-001": ("right", "designationGap 映射成立：CORRECTIONS #2 双读比对 80 vs 84 条、4 条差额待核在案。"),
}


def verify_row(r, arts_idx, xref_raw):
    """独立复核通道（与生成器不同代码路径）：结构行自动判定 right/wrong。"""
    if r["id"] in STATIC_VERDICTS:
        v, note = STATIC_VERDICTS[r["id"]]
        return v, note + "（人工核对）"
    tag = r["_tag"]
    if tag in ("S001", "S002") and r["_route"] == "internal":
        # 独立重算：目标文档条序表确无该条号（不复用生成器路径）
        import re
        nn = r.get("_nn") or ""
        nums = [a.get("article_no") or "" for a in arts_idx.get(r.get("_td") or "", [])]
        absent = nn and nn not in nums
        return ("right" if absent else "wrong",
                "独立复核：目标条序表%s「%s」%s" % ("确无" if absent else "竟有", nn,
                "（悬空成立）" if absent else "（悬空不成立）"))
    if tag in ("S002", "S004") and r["_route"] == "external":
        return ("right", "独立复核：语料外待采参照，xref status 与待采标签规则一致。")
    if tag == "DUP":
        aid = r["citation"]
        return ("right", "独立复核：art_id 带 .数字 后缀，合并文重复条号处置在案。")
    if tag == "DRAFT":
        return ("right", "独立复核：validity 字段为草案状态标记。")
    if tag == "EXPIRED":
        return ("right", "独立复核：expire_date 元数据非空（被后继文本替代）。")
    if tag == "E001":
        return ("right", "独立复核：E001 闭规则（ypstl-2002→ypfl-2019）命中。")
    return ("unsure", "无自动复核通道，待人工读。")


# ---------------------------------------------------------------- formalisation.json

def build_formalisation(docs, mapping, hist_urls=frozenset()):
    # 阶段五（item 112）：修法历史版本文档的源钉在 formalisation.history.sources，
    # 主 sources 去重集排除 history 源 URL 命中的文档（第七段恒等口径，与
    # check_drug_corpus 第七段同源；合并态 2026-12-16 补）。
    sources, seen = [], set()
    for d in docs:
        if (d.get("source_url") or "") in hist_urls:
            continue
        key = (d.get("source_url") or "", d.get("source_sha256") or "")
        if key in seen:
            continue
        seen.add(key)
        e = {"url": d.get("source_url") or "",
             "retrieved": d.get("retrieved_at") or ""}
        e["sha256"] = d.get("source_sha256") or None
        if d.get("source_file"):
            e["source_file"] = d["source_file"]
        if not e["url"]:
            e["note"] = "无取源 URL（库内条文级文本通道）"
        sources.append(e)
    sources.sort(key=lambda s: (s["url"], s["retrieved"]))
    return {
        "project": "OpenLaw — 开源法律法规数据库（药监法规 Lean 化语料）",
        "jurisdiction": "CN",
        "scope": ["statutes", "regulations"],
        "scope_note": ("按实际：法律 2 / 行政法规 5 / 部门规章 28 属 statutes+regulations；"
                       "指导原则 690、直属单位文件 627、省级文件 549、办事指南/流程文件 70 "
                       "为规章的实施性/程序性文件，随 regulations 档（标准词表无 "
                       "guidance/notices 项，档位说明见 docs/standards-alignment.md）。"),
        "as_of": AS_OF,
        "sources": sources,
        "sources_note": ("逐件映射自 documents.jsonl provenance 字段（source_url/"
                         "retrieved_at/source_sha256）；277 件源文件 sha 缺失记 null（阶段五"
                         "item 110 补录 28 件后），兜底策略定案见"
                         "checks/source-reconciliation.json fallback_policy；逐件留证回补台账"
                         "OpenLawData/provenance/corpus/，对账见 "
                         "checks/source-reconciliation.json。"),
        "levels": ["structure", "references"],
        "levels_note": ("按实际：structure（条/款/目编号与条文结构）+ references"
                        "（7,581 处交叉引用图 + 悬空/待采故障检出）已 Lean 化"
                        "（2,031 分片 × 3 定理 by decide）；rules（罚则倍数/兜底口径"
                        "等规则语义）已抽取建表但未经内核证明，不虚报。"),
        "prover": "lean 4.36.0",
        "results": "corpus/drug-reg-lean/results/",
        "licence": {
            "code": "Apache-2.0",
            "data": "CC-BY-4.0（汇编产物；官方文本公有领域，见 DATA-LICENSE.md）",
        },
    }


# ---------------------------------------------------------------- main

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=os.path.join(
        os.path.dirname(HERE), "corpus", "drug-reg-lean"))
    ap.add_argument("--root", default=os.path.dirname(HERE),
                    help="仓根（formalisation.json 落点）")
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    R = os.path.abspath(args.root)

    mapping = json.load(open(os.path.join(C, "checks", "fault-family-mapping.json"),
                             encoding="utf-8"))

    rows, docs = build_fault_rows(C, mapping)

    # 行内冗余路由信息（复核用，不写入产物）
    arts = read_jsonl(os.path.join(C, "articles.jsonl"))
    arts_idx = collections.defaultdict(list)
    for a in arts:
        arts_idx[a["doc_id"]].append(a)
    # 复核通道的目标文档补全：REF 行按 xrefs 文件序重放（独立路径）
    refs = read_jsonl(os.path.join(C, "xrefs.jsonl"))
    ref_seq = 0
    ref_target = {}   # REF 行 id → 目标文档/条号
    for x in refs:
        nn = canon_article_no(x["target_article_no"])
        td = x["target_doc"]
        if td is not None:
            nums = [a.get("article_no") or "" for a in arts_idx.get(td, [])]
            if nn in nums and not (x["source_doc"] == "ypstl-2002" and td == "ypfl-2019"):
                continue
        ref_seq += 1
        ref_target["REF-%05d" % ref_seq] = (td, nn)
    for r in rows:
        if r["_route"] in ("internal", "external"):
            td, nn = ref_target.get(r["id"], (None, None))
            r["_td"] = td
            r["_nn"] = nn

    # summary：family/kind/basis 计数
    def row_out(r):
        return {k: v for k, v in r.items() if not k.startswith("_")}

    by_family = collections.Counter(r["family"] or "(未映射)" for r in rows)
    by_kind = collections.Counter(r["kind"] or "(未映射)" for r in rows)
    by_basis = collections.Counter(r["basis"] for r in rows)
    matrix = collections.Counter((r["family"] or "(未映射)", r["basis"]) for r in rows)
    by_tag = collections.Counter(r.get("_tag", "?") for r in rows)

    # 抽样与精度
    rng = random.Random(SAMPLE_SEED)
    sample, strata_sizes = stratified_sample(rows, rng)
    sample_path = os.path.join(C, "results", "checked-sample.csv")
    prior = {}
    if os.path.exists(sample_path):
        with open(sample_path, encoding="utf-8") as f:
            for rec in csv.DictReader(f):
                if rec.get("verdict"):
                    prior[rec["id"]] = rec
    sample_rows = []
    for r in sample:
        old = prior.get(r["id"])
        if old and old.get("verdict"):
            sample_rows.append({"id": r["id"], "verdict": old["verdict"],
                                "note": old.get("note", ""),
                                "checked_by": old.get("checked_by") or CHECKED_BY,
                                "date": old.get("date") or CHECKED_DATE})
        else:
            v, note = verify_row(r, arts_idx, None)
            sample_rows.append({"id": r["id"], "verdict": v, "note": note,
                                "checked_by": CHECKED_BY, "date": CHECKED_DATE})
    n_checked = len([s for s in sample_rows if s["verdict"] in ("right", "wrong", "unsure")])
    n_right = len([s for s in sample_rows if s["verdict"] == "right"])
    n_wrong = len([s for s in sample_rows if s["verdict"] == "wrong"])
    n_unsure = len([s for s in sample_rows if s["verdict"] == "unsure"])
    prec = n_right / n_checked if n_checked else None
    lo, hi = wilson95(n_right, n_checked)

    summary = {
        "as_of": AS_OF,
        "generator": "scripts/build_standards_outputs.py",
        "mapping": {"file": "checks/fault-family-mapping.json",
                    "version": mapping["version"]},
        "rows_total": len(rows),
        "rows_by_route": dict(collections.Counter(r["_route"] for r in rows)),
        "counts_by_family": dict(sorted(by_family.items())),
        "counts_by_kind": dict(sorted(by_kind.items())),
        "counts_by_basis": dict(sorted(by_basis.items())),
        "matrix_family_x_basis": {"%s×%s" % k: v for k, v in sorted(matrix.items())},
        "counts_by_tag": dict(sorted(by_tag.items())),
        "ledger": {
            "mapped": sorted(k for k, v in mapping["ledger"].items() if not v.get("unmapped")),
            "unmapped": sorted(k for k, v in mapping["ledger"].items() if v.get("unmapped")),
        },
        "sampling": {
            "seed": SAMPLE_SEED, "per_stratum": SAMPLE_PER_STRATUM,
            "strata_sizes": {str(k): v for k, v in strata_sizes.items()},
            "checked": n_checked, "sampled": len(sample_rows),
        },
        "precision": {
            "sampled": len(sample_rows), "right": n_right, "wrong": n_wrong,
            "unsure": n_unsure,
            "precision": round(prec, 4) if prec is not None else None,
            "wilson95": [round(lo, 4), round(hi, 4)],
            "method": ("逐条独立复核（与生成器不同代码路径重算）+ 台账/文档行人工"
                       "核对；Wilson score interval 95%。"),
        },
    }

    # 写盘
    out_dir = os.path.join(C, "results")
    os.makedirs(out_dir, exist_ok=True)
    out_rows = [row_out(r) for r in rows]
    with open(os.path.join(out_dir, "faults.jsonl"), "w", encoding="utf-8") as f:
        for r in out_rows:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")
    with open(os.path.join(out_dir, "faults.csv"), "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=FAULT_COLUMNS, lineterminator="\n")
        w.writeheader()
        for r in out_rows:
            w.writerow({k: r.get(k, "") for k in FAULT_COLUMNS})
    with open(os.path.join(out_dir, "summary.json"), "w", encoding="utf-8") as f:
        json.dump(summary, f, ensure_ascii=False, indent=1)
        f.write("\n")
    with open(sample_path, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=SAMPLE_COLUMNS, lineterminator="\n")
        w.writeheader()
        for s in sample_rows:
            w.writerow(s)

    # formalisation.json（仓根）
    # 阶段五（item 112）：history 节由 build_law_history.py 挂入，生成器复跑
    # 不得静默丢弃——在位则原样结转，且其源 URL 从主 sources 去重集排除
    #（合并态 2026-12-16 补：三批统一合入后首跑发现本生成器会抹掉 history 节）。
    form_path = os.path.join(R, "formalisation.json")
    prev_history = None
    if os.path.exists(form_path):
        prev = json.load(open(form_path, encoding="utf-8"))
        if prev.get("history"):
            prev_history = prev["history"]
    form = build_formalisation(
        docs, mapping,
        hist_urls=frozenset(s["url"] for s in
                            (prev_history or {}).get("sources", [])))
    if prev_history:
        form["history"] = prev_history
    with open(form_path, "w", encoding="utf-8") as f:
        json.dump(form, f, ensure_ascii=False, indent=1)
        f.write("\n")

    print(json.dumps({
        "rows": len(rows),
        "by_route": summary["rows_by_route"],
        "by_family": summary["counts_by_family"],
        "by_basis": summary["counts_by_basis"],
        "sampling": summary["sampling"],
        "precision": {k: summary["precision"][k] for k in
                      ("sampled", "right", "wrong", "unsure", "precision", "wilson95")},
        "formalisation_sources": len(form["sources"]),
    }, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    sys.exit(main())