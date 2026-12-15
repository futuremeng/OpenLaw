#!/usr/bin/env python3
"""backfill_phase5_gaps.py — 阶段五缺口清理批（item 110）缺口 ①② 处置。

两个动作（顺序执行，可重复跑、幂等）：

A. 源文件 sha256 补录（缺口 ② 的 305 件中「能补」的部分）
   部门规章 28 件（nbmgzh/govcn 通道）源 sha 原为 null：
   - 27 件：留证文件在位 OpenLawData/incoming/nmpa/nbmgzh/<hex>.html.gz
     → 解压后按源 html 字节复算 sha256（source_sha256 语义 = 源文件字节）；
   - 1 件（gz-7d8c6b46703f，gov.cn 通道）：留证 html.gz 未在位，但台账
     provenance/govcn_5713746.json 有逐件留证 sha256 → 照录（留证在台账，
     retrieval 字段同步改指台账留证）。
   补不了的 277 件（CDE 附件工件 /tmp 未持久化 20 件 + 省级/直属/办事
   实采 innerText 无离线源文件 257 件）走兜底定案（B 节 兜底档）。

B. 台账留证回补（缺口 ① 的 1,936 件）
   语料层 documents.jsonl 自带逐件 provenance 字段，向 OpenLawData/provenance/
   corpus/ 子目录回补逐件留证 JSON（不动台账顶层——顶层是入库通道的
   provenance，md_path 必填；语料件不经台账库中转，单独子目录并立）：
   - 三件套档（source_url + retrieved_at + source_sha256 齐）：1,659 件；
   - 兜底档（sha 缺，以 full_text_sha256 兜底）：277 件，兜底理由按通道
     成文写入 evidence_note。

兜底策略定案（何时 full_text_sha 够用 / 何时必须补，详见
docs/standards-alignment.md 缺口节）：
   1. 源文件在位（本地留证/台账 docx）且 sha 未钉 → 必须补（可复算）；
   2. 源文件不在位但采集时已钉 sha256 → 三件套即逐件留证，够用；
   3. 通道无离线源文件形态（实采 innerText / 动态页渲染）→ full_text_sha256
      钉住的是「我们实际持有的文本」，为该通道下最强逐件证据，够用；
   4. 上游附件仍在且需逐字节核对（如再版排查）→ 补采复算，不留兜底。

复跑：python3 scripts/backfill_phase5_gaps.py
      （台账寻址：OPENLAW_DATA → 仓根 data 软链 → --data-dir；
       之后跑 reconcile_sources.py --write 与 build_standards_outputs.py）
"""
import json
import os
import re
import sys
import gzip
import hashlib
import argparse
import datetime

HERE = os.path.dirname(os.path.abspath(__file__))
CORPUS = os.path.abspath(os.path.join(HERE, "..", "corpus", "drug-reg-lean"))
BACKFILLED_AT = "2026-12-14"
TAG = "phase5-gaps（item 110）"


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def find_data_dir(args):
    if args.data_dir:
        return args.data_dir
    env = os.environ.get("OPENLAW_DATA")
    if env and os.path.isdir(env):
        return env
    root = os.path.abspath(os.path.join(HERE, ".."))
    cand = os.path.join(root, "data")
    if os.path.isdir(cand):
        return cand
    sys.exit("FAIL 数据目录缺失：OPENLAW_DATA 未设且仓根 data 软链不在位——"
             "export OPENLAW_DATA=/path/to/OpenLawData 后重跑")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=CORPUS)
    ap.add_argument("--data-dir", default=None)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    D = find_data_dir(args)

    docs = [json.loads(l) for l in
            open(os.path.join(C, "documents.jsonl"), encoding="utf-8")]

    # ---------- A. 源 sha256 补录 ----------
    filled = 0
    fill_log = []
    for d in docs:
        if d.get("source_sha256"):
            continue
        if d["level"] != "部门规章":
            continue
        # 27 件：留证 html.gz 在位 → 解压复算
        m = re.search(r"留证\s*(incoming/\S+?\.gz)", d.get("retrieval", ""))
        if m:
            p = os.path.join(D, m.group(1))
            if os.path.exists(p):
                with gzip.open(p, "rb") as f:
                    d["source_sha256"] = sha256_bytes(f.read())
                d["source_file"] = m.group(1) + "（留证 gzip，sha256 按解压后源 html 复算）"
                filled += 1
                fill_log.append((d["doc_id"], "留证复算", m.group(1)))
                continue
        # 7d8c6b46703f：台账 provenance 有逐件留证 → 照录 sha
        u = (d.get("source_url") or "").strip()
        hit = None
        pdir = os.path.join(D, "provenance")
        if os.path.isdir(pdir):
            for f in sorted(os.listdir(pdir)):
                if not f.endswith(".json"):
                    continue
                try:
                    j = json.load(open(os.path.join(pdir, f), encoding="utf-8"))
                except Exception:
                    continue
                if (j.get("source_url") or "").strip() == u and j.get("sha256"):
                    hit = (f, j["sha256"])
                    break
        if hit:
            d["source_sha256"] = hit[1]
            d["source_file"] = "provenance/%s（台账留证照录）" % hit[0]
            d["retrieval"] = ("OpenLawData 库内条文级文本（nbmgzh/govcn 通道，"
                              "留证 provenance/%s）" % hit[0])
            filled += 1
            fill_log.append((d["doc_id"], "台账留证照录", hit[0]))
    print("A. 源 sha256 补录：%d 件（部门规章 28 件中「能补」的全部）" % filled)
    for did, how, ref in fill_log:
        print("   -", did, how, ref)

    # ---------- documents.jsonl 落盘 + manifest 恒等随动 ----------
    docp = os.path.join(C, "documents.jsonl")
    with open(docp, "w", encoding="utf-8", newline="\n") as f:
        for d in docs:
            f.write(json.dumps(d, ensure_ascii=False) + "\n")
    raw = open(docp, "rb").read()
    manp = os.path.join(C, "manifest.json")
    man = json.load(open(manp, encoding="utf-8"))
    man["files"]["documents.jsonl"] = {
        "sha256": sha256_bytes(raw), "bytes": len(raw), "records": len(docs)}
    man["phase5"] = {
        "sha_backfill": ("阶段五（item 110）：部门规章 28 件源 sha256 补录"
                         "（27 件留证 gzip 解压复算 + 1 件台账留证照录）；"
                         "余 277 件 full_text_sha256 兜底定案"
                         "（docs/standards-alignment.md 缺口节）"),
        "evidence_backfill": ("阶段五（item 110）：1,936 件语料层留证回补台账 "
                              "provenance/corpus/（三件套 1,659 + 兜底 277），"
                              "脚本 scripts/backfill_phase5_gaps.py"),
        "backfilled_at": BACKFILLED_AT,
    }
    with open(manp, "w", encoding="utf-8") as mf:
        json.dump(man, mf, ensure_ascii=False, indent=1)
        mf.write("\n")  # 尾换行与仓内 manifest 规范一致（合并态幂等）
    print("   manifest.json files.documents.jsonl 恒等随动 + phase5 段登记")

    # ---------- B. 台账留证回补 provenance/corpus/ ----------
    # 只对「台账无逐件留证」的 1,936 件回补；台账三法命中件（92 件，含补录后
    # 的部门规章 28 件）不再重复留证。索引逻辑与 reconcile_sources.py 同源。
    HEX = set("0123456789abcdef")
    pdir = os.path.join(D, "provenance")
    by_url, by_sha = {}, {}
    tails = {}
    for f in sorted(os.listdir(pdir)):
        if not f.endswith(".json"):
            continue
        try:
            j = json.load(open(os.path.join(pdir, f), encoding="utf-8"))
        except Exception:
            continue
        u = (j.get("source_url") or "").strip()
        s = (j.get("sha256") or "").strip()
        if u and u not in by_url:
            by_url[u] = f[:-5]
        if s and s not in by_sha:
            by_sha[s] = f[:-5]
        _, _, t = f[:-5].partition("_")
        if t and len(t) >= 10 and set(t) <= HEX:
            tails.setdefault(t[:12], []).append(f[:-5])

    def ledger_hit(d):
        u = (d.get("source_url") or "").strip()
        s = (d.get("source_sha256") or "").strip()
        if u and u in by_url:
            return True
        if s and s in by_sha:
            return True
        suf = d["doc_id"].rsplit("-", 1)[-1]
        if len(suf) >= 10 and set(suf) <= HEX:
            if suf[:12] in tails:
                return True
            for k in tails:
                if k.startswith(suf):
                    return True
        return False

    outdir = os.path.join(D, "provenance", "corpus")
    os.makedirs(outdir, exist_ok=True)
    by_level_fallback = {}
    n_trio = n_fallback = n_skip = 0
    for d in docs:
        if ledger_hit(d):
            continue
        did = d["doc_id"]
        sha = d.get("source_sha256")
        trio = bool(sha)
        if trio:
            note = ("语料层三件套留证（source_url/retrieved_at/source_sha256 齐）；"
                    "语料件不经台账库中转，留证回补自 documents.jsonl provenance 字段")
            ev = "trio"
            fnote = d.get("source_file")
        else:
            ev = "fallback-fulltext"
            if d["level"] == "指导原则":
                reason = ("CDE 附件直下件，采集工件（/tmp/drug/cde/）未持久化，"
                          "源附件 sha 无从复算；full_text（含 2 件 OCR 替换层）"
                          "已钉 full_text_sha256")
            elif d["level"] in ("省级文件", "直属单位文件", "办事指南/流程文件"):
                reason = ("官网实采（curl innerText / BrowserOS 渲染），源为动态页面"
                          "无离线文件形态，源 sha 本无从复算；full_text_sha256 钉住"
                          "实际持有文本，为该通道最强逐件证据")
            else:
                reason = "通道无离线源文件形态；full_text_sha256 兜底"
            note = "兜底留证：" + reason
            fnote = None
        rec = {
            "doc_id": did,
            "title": d["title"],
            "level": d["level"],
            "source_url": d.get("source_url"),
            "retrieved_at": d.get("retrieved_at"),
            "retrieval": d.get("retrieval"),
            "source_sha256": sha,
            "source_file": fnote,
            "full_text_sha256": d["full_text_sha256"],
            "article_count": d["article_count"],
            "evidence": ev,
            "evidence_note": note,
            "backfill": TAG,
            "backfilled_at": BACKFILLED_AT,
        }
        p = os.path.join(outdir, did + ".json")
        if os.path.exists(p):
            try:
                old = json.load(open(p, encoding="utf-8"))
                if old == rec:
                    n_skip += 1
                    continue
            except Exception:
                pass
        with open(p, "w", encoding="utf-8") as f:
            json.dump(rec, f, ensure_ascii=False, indent=1)
            f.write("\n")
        if trio:
            n_trio += 1
        else:
            n_fallback += 1
            by_level_fallback[d["level"]] = by_level_fallback.get(d["level"], 0) + 1
    print("B. 台账留证回补 provenance/corpus/：新写 三件套 %d + 兜底 %d，跳过（已同）%d"
          % (n_trio, n_fallback, n_skip))
    print("   兜底按层级：", json.dumps(by_level_fallback, ensure_ascii=False))
    print("   兜底定案（成文见 docs/standards-alignment.md 缺口节）："
          "源文件在位可复算必须补；采集时已钉 sha 三件套够用；"
          "实采 innerText 无文件形态 full_text 够用；上游仍在需逐字节核对才补采")
    return 0


if __name__ == "__main__":
    sys.exit(main())