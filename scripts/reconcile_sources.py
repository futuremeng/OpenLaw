#!/usr/bin/env python3
"""reconcile_sources.py — item 97 第 7 条：取源钉死的一次性对账。

formalisation.json 的 sources（映射自 documents.jsonl provenance 字段）与
OpenLawData/provenance 台账（逐件留证 JSON）做对账，产出
corpus/drug-reg-lean/checks/source-reconciliation.json：哪些语料件在台账
有逐件留证记录（URL/sha256/doc_id 尾段三法命中），哪些只靠语料层自身
provenance 字段钉死（缺口，如实列出）。

台账目录寻址：OPENLAW_DATA 环境变量 → 仓根 data 软链 → --provenance-dir。
台账不在位时（离线/无姊妹仓）报缺失 + 指引，不静默跳过。

用法：python3 scripts/reconcile_sources.py [--corpus ...] [--provenance-dir ...]
      [--write]   # 缺省只打印统计，--write 落盘 source-reconciliation.json
"""
import json
import os
import sys
import argparse
import collections

HEX = set("0123456789abcdef")


def find_ledger(args):
    if args.provenance_dir:
        return args.provenance_dir
    env = os.environ.get("OPENLAW_DATA")
    if env:
        p = os.path.join(env, "provenance")
        if os.path.isdir(p):
            return p
    root = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    for cand in (os.path.join(root, "data", "provenance"),):
        if os.path.isdir(cand):
            return cand
    return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=os.path.join(
        os.path.dirname(__file__), "..", "corpus", "drug-reg-lean"))
    ap.add_argument("--provenance-dir", default=None)
    ap.add_argument("--write", action="store_true")
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    led = find_ledger(args)
    if led is None:
        sys.exit("FAIL 台账缺失：OPENLAW_DATA 未设且 data/provenance 不在位——"
                 "export OPENLAW_DATA=/path/to/OpenLawData 后重跑")

    docs = [json.loads(l) for l in
            open(os.path.join(C, "documents.jsonl"), encoding="utf-8")]

    # 台账三索引：sha256 / source_url / doc_id 十六进制尾段前缀
    by_sha, by_url, tails = {}, {}, collections.defaultdict(list)
    n_ledger = 0
    for f in sorted(os.listdir(led)):
        if not f.endswith(".json"):
            continue
        try:
            j = json.load(open(os.path.join(led, f), encoding="utf-8"))
        except Exception:
            continue
        n_ledger += 1
        u = (j.get("source_url") or "").strip()
        s = (j.get("sha256") or "").strip()
        if u and u not in by_url:
            by_url[u] = f[:-5]
        if s and s not in by_sha:
            by_sha[s] = f[:-5]
        _, _, t = f[:-5].partition("_")
        if t and len(t) >= 10 and set(t) <= HEX:
            tails[t[:12]].append(f[:-5])

    per_doc = []
    method_count = collections.Counter()
    for d in docs:
        u = (d.get("source_url") or "").strip()
        s = (d.get("source_sha256") or "").strip()
        did = d["doc_id"]
        suf = did.rsplit("-", 1)[-1]
        hit = None
        if u and u in by_url:
            hit = ("source_url", by_url[u])
        elif s and s in by_sha:
            hit = ("source_sha256", by_sha[s])
        elif len(suf) >= 10 and set(suf) <= HEX:
            if suf[:12] in tails:
                hit = ("doc_id尾段", tails[suf[:12]][0])
            else:
                for k, v in tails.items():
                    if k.startswith(suf):
                        hit = ("doc_id尾段", v[0])
                        break
        method = hit[0] if hit else "无台账记录"
        method_count[method] += 1
        per_doc.append({
            "doc_id": did, "level": d["level"], "method": method,
            "ledger_file": hit[1] if hit else None,
            "corpus_sha256": s or None,
            "corpus_url": u or None,
        })

    no_ledger = [p for p in per_doc if p["ledger_file"] is None]
    no_sha = [p for p in per_doc if not p["corpus_sha256"]]
    gaps_by_level = collections.Counter(p["level"] for p in no_ledger)
    no_sha_by_level = collections.Counter(p["level"] for p in no_sha)

    out = {
        "as_of": "2026-12-14",
        "reconciled_at": "2026-12-14（一次性对账，item 97 第 7 条）",
        "script": "scripts/reconcile_sources.py",
        "ledger": {"dir": os.path.basename(led), "records": n_ledger,
                   "index": "source_url / sha256 / doc_id 十六进制尾段前缀三法"},
        "corpus_documents": len(docs),
        "method_counts": dict(sorted(method_count.items())),
        "ledger_hit": len(docs) - len(no_ledger),
        "ledger_gap": len(no_ledger),
        "ledger_gap_by_level": dict(sorted(gaps_by_level.items())),
        "sha256_missing": len(no_sha),
        "sha256_missing_by_level": dict(sorted(no_sha_by_level.items())),
        "note": ("无台账记录 ≠ 无钉死：语料层 documents.jsonl 自带 "
                 "source_url/retrieved_at/source_sha256 逐件字段（formalisation.json "
                 "sources 即映射自此）；「无台账记录」指 OpenLawData/provenance 无逐件"
                 "留证 JSON，缺口按层级如实列出。sha256 缺失件以 full_text_sha256 兜底。"),
        "per_document": per_doc,
    }
    print(json.dumps({k: out[k] for k in
                      ("ledger", "corpus_documents", "method_counts",
                       "ledger_hit", "ledger_gap", "ledger_gap_by_level",
                       "sha256_missing", "sha256_missing_by_level")},
                     ensure_ascii=False, indent=1))
    if args.write:
        p = os.path.join(C, "checks", "source-reconciliation.json")
        with open(p, "w", encoding="utf-8") as f:
            json.dump(out, f, ensure_ascii=False, indent=1)
            f.write("\n")
        print("written:", p)
    return 0


if __name__ == "__main__":
    sys.exit(main())