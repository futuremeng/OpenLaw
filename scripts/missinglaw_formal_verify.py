#!/usr/bin/env python3
"""「法规形式」缺法候选逐名核对（只读，不写库、不联网）。

对 missinglaw-formal 台账逐名走两道核对，产出处置台账：
  ① 全语料名匹配（与 missingname_triage 同口径：解析链 → 近似 → 实施性母法）——
     命中即「已收录-非缺法」，不得补抓；
  ② xzfg 现行行政法规索引 join——语料未命中且在现行索引 = 可补抓（xzfgm 浏览器留证通道）；
     语料未命中且不在现行索引 = 现行索引未收录（多为已废止历史文件/地方/法律），
     按原路由转人工，严禁虚构 LawID。

用法: python3 scripts/missinglaw_formal_verify.py [--data data] [--formal CSV]
       [--xzfg-index data/reports/xzfg-current-index-YYYYMMDD.csv] [--out CSV]
"""
import argparse
import csv
import os
import re
import sqlite3
import sys
from datetime import date

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from missingname_triage import (STATE_PREFIX, PARENT_REF, norm_chain, norm_near,
                                )  # noqa: E402 复用同一规范化口径


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", default="data")
    ap.add_argument("--formal", default=f"data/reports/missinglaw-formal-{date.today():%Y%m%d}.csv")
    ap.add_argument("--xzfg-index", default=f"data/reports/xzfg-current-index-{date.today():%Y%m%d}.csv")
    ap.add_argument("--out", default=f"data/reports/missinglaw-formal-verify-{date.today():%Y%m%d}.csv")
    args = ap.parse_args()

    db = sqlite3.connect(f"file:{os.path.join(args.data, 'db', 'openlaw.db')}?mode=ro", uri=True)
    names, short, near, alias = {}, {}, {}, {}
    for law_id, name, sn in db.execute("SELECT law_id, name, short_name FROM law"):
        names.setdefault(name, []).append(law_id)
        if sn:
            short.setdefault(sn, []).append(law_id)
        near.setdefault(norm_near(name), {}).setdefault(name, []).append(law_id)
    if db.execute("SELECT 1 FROM sqlite_master WHERE type='table' AND name='law_alias' "
                  "LIMIT 1").fetchone():
        for a, law_id in db.execute("SELECT alias, law_id FROM law_alias"):
            alias.setdefault(a, []).append(law_id)
    db.close()

    def chain_hit(raw):
        forms = [raw] + ([norm_chain(raw)] if norm_chain(raw) != raw else [])
        for table in (names, short, alias):
            for f in forms:
                if f in table:
                    return True, table[f]
        for f in forms:
            for pfx in (STATE_PREFIX + norm_chain(f), STATE_PREFIX + f):
                if pfx in names:
                    return True, names[pfx]
        return False, None

    xzfg = {}
    with open(args.xzfg_index, newline="") as fh:
        for r in csv.DictReader(fh):
            xzfg.setdefault(norm_near(r["name"]), []).append((r["law_id"], r["name"]))

    def parent_facts(name):
        """细则/实施办法类候选的母法与现行形式事实（只列事实，不作裁决）。"""
        m2 = re.search(r"(?:实施细则|施行细则|实施办法|实施条例)$", name)
        if not m2:
            return ""
        base = name[:m2.start()].removesuffix("的")
        bhit, bids = chain_hit(base)
        fact = f"母法「{base}」" + (f"已收录({'，'.join(sorted(set(bids))[:2])})" if bhit else "语料未收录")
        if base.endswith("法"):
            cands = [base + "实施条例", base]
        elif base.endswith("条例"):
            cands = [base]
        else:
            cands = []
        xcur = next((xzfg.get(norm_near(c)) for c in cands if xzfg.get(norm_near(c))), None)
        if xcur:
            chit, cids = chain_hit(xcur[0][1])
            fact += f"；现行索引「{xcur[0][1]}」" + (
                f"已收录({'，'.join(sorted(set(cids))[:2])})" if chit else "在库外-评估xzfgm补抓")
        elif not xzfg.get(norm_near(base)):
            fact += "；母法亦不在现行行政法规索引"
        return fact

    rows, bucket = [], {}
    with open(args.formal, newline="") as fh:
        recs = list(csv.DictReader(fh))
    for rec in recs:
        name = rec["全称"].strip()
        note = ""
        hit, lawids = chain_hit(name)
        if hit:
            verdict, xid, basis = "已收录-非缺法", "", "解析链命中 " + ",".join(lawids)
        else:
            nearcands = near.get(norm_near(name), {})
            if nearcands:
                kn = next(iter(nearcands))
                verdict = "近似候选-需人工确认"
                xid = ""
                basis = f"语料近似名 {kn}({','.join(nearcands[kn])})"
            else:
                m = PARENT_REF.search(name)
                if m and chain_hit(m.group(1).strip())[0]:
                    verdict = "实施性文件-母法已收录"
                    xid = ""
                    basis = f"母法 {m.group(1).strip()} 已收录"
                else:
                    xh = xzfg.get(norm_near(name))
                    if xh:
                        verdict = "可补抓-现行索引在库外"
                        xid = xh[0][0]
                        basis = "xzfg现行索引命中 " + xh[0][1]
                        if len(xh) > 1:
                            note = f"同名索引行 {len(xh)} 条，取 LawID {xid}"
                    else:
                        verdict = "现行索引未收录-按路由转人工"
                        xid = ""
                        basis = "全语料未命中且现行索引未收录；" + parent_facts(name)
        bucket[verdict] = bucket.get(verdict, 0) + 1
        rows.append([rec["全称"], rec["引用次数"], rec["通道路由"], verdict, xid, basis, note])

    with open(args.out, "w", newline="") as fh:
        w = csv.writer(fh)
        w.writerow(["全称", "引用次数", "通道路由", "核对结论", "xzfg_LawID", "依据", "备注"])
        w.writerows(rows)
    print(f"候选 {len(recs)} 部")
    for k, v in sorted(bucket.items(), key=lambda kv: -kv[1]):
        print(f"  {k:<28} {v:>3}")
    print("输出:", args.out)


if __name__ == "__main__":
    main()
