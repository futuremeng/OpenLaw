#!/usr/bin/env python3
"""reconcile_sources.py — item 97 第 7 条：取源钉死的一次性对账；
阶段五（item 110）扩为五法留证分档。

formalisation.json 的 sources（映射自 documents.jsonl provenance 字段）与
OpenLawData/provenance 台账（逐件留证 JSON）做对账，产出
corpus/drug-reg-lean/checks/source-reconciliation.json。留证分档（阶段五）：
  台账三法（URL/sha256/doc_id 尾段命中台账顶层 provenance）；
  语料留证回补（provenance/corpus/ 子目录，backfill_phase5_gaps.py 回补的
  三件套档：source_url/retrieved_at/source_sha256 齐）；
  语料留证兜底（同子目录兜底档：full_text_sha256 兜底，兜底理由成文）。
台账与语料留证都无的才算缺口（阶段五后 = 0）。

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
    cor_led = os.path.join(led, "corpus")   # 阶段五：语料层留证回补子目录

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

    # ---- 阶段五：语料层留证子目录（provenance/corpus/）回补档 ----
    cor_index = {}
    n_cor_ledger = 0
    if os.path.isdir(cor_led):
        for f in sorted(os.listdir(cor_led)):
            if not f.endswith(".json"):
                continue
            try:
                j = json.load(open(os.path.join(cor_led, f), encoding="utf-8"))
            except Exception:
                continue
            n_cor_ledger += 1
            cor_index[j.get("doc_id") or f[:-5]] = j
    n_trio = n_fallback = 0
    for p in per_doc:
        j = cor_index.get(p["doc_id"])
        if j:
            p["corpus_evidence"] = j.get("evidence")
            if j.get("evidence") == "trio":
                n_trio += 1
            else:
                n_fallback += 1
        else:
            p["corpus_evidence"] = None

    no_ledger = [p for p in per_doc if p["ledger_file"] is None]
    no_evidence = [p for p in per_doc
                   if p["ledger_file"] is None and not p.get("corpus_evidence")]
    no_sha = [p for p in per_doc if not p["corpus_sha256"]]
    gaps_by_level = collections.Counter(p["level"] for p in no_ledger)
    no_sha_by_level = collections.Counter(p["level"] for p in no_sha)

    out = {
        "as_of": "2026-12-14",
        "reconciled_at": "2026-12-14（阶段五 item 110 再对账 + 留证回补；"
                         "初版 item 97 第 7 条同日）",
        "script": "scripts/reconcile_sources.py + scripts/backfill_phase5_gaps.py",
        "ledger": {"dir": os.path.basename(led), "records": n_ledger,
                   "index": "source_url / sha256 / doc_id 十六进制尾段前缀三法"},
        "corpus_evidence_dir": {"dir": "provenance/corpus", "records": n_cor_ledger,
                               "index": "doc_id 直查（backfill_phase5_gaps.py 回补）"},
        "corpus_documents": len(docs),
        "method_counts": dict(sorted(method_count.items())),
        "ledger_hit": len(docs) - len(no_ledger),
        "ledger_gap": len(no_ledger),
        "ledger_gap_by_level": dict(sorted(gaps_by_level.items())),
        "evidence_backfill": {"trio": n_trio, "fallback_fulltext": n_fallback},
        "evidence_gap": len(no_evidence),
        "evidence_gap_by_level": dict(sorted(collections.Counter(
            p["level"] for p in no_evidence).items())),
        "sha256_missing": len(no_sha),
        "sha256_missing_by_level": dict(sorted(no_sha_by_level.items())),
        "fallback_policy": (
            "兜底策略定案（阶段五 item 110）：① 源文件在位（本地留证/台账 docx）"
            "且 sha 未钉 → 必须补（可复算，如部门规章 28 件已补）；② 源文件不在位"
            "但采集时已钉 sha256 → 三件套留证即逐件证据，够用；③ 通道无离线源文件"
            "形态（实采 innerText / 动态页渲染）→ full_text_sha256 钉住实际持有文本，"
            "为该通道最强逐件证据，够用；④ 上游附件仍在且需逐字节核对（再版排查）"
            "→ 补采复算，不留兜底。兜底 277 件 = 指导原则 20（CDE 附件 /tmp 工件"
            "未持久化）+ 省级 127 / 直属 119 / 办事 11（实采 innerText 无文件形态）。"),
        "note": ("阶段五后分档：台账三法 92 件（含部门规章 28 件 sha 补录后命中）+ "
                 "语料留证回补 1,936 件（三件套 1,659 / 兜底 277，回补自 "
                 "documents.jsonl provenance 字段，落盘 OpenLawData/provenance/"
                 "corpus/）；两档都无的缺口 = 0。formalisation.json sources 逐件"
                 "映射自 documents.jsonl；兜底件 sha256 记 null，完整性由 "
                 "full_text_sha256 钉死。"),
        "per_document": per_doc,
    }
    print(json.dumps({k: out[k] for k in
                      ("ledger", "corpus_evidence_dir", "corpus_documents",
                       "method_counts", "ledger_hit", "ledger_gap",
                       "ledger_gap_by_level", "evidence_backfill",
                       "evidence_gap", "evidence_gap_by_level",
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