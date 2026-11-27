#!/usr/bin/env python3
"""缺法名逐名定性（引用审计台账 → 定性与补抓通道分派，只读，不写库、不联网）。

背景：refcheck unresolved 的「未入库」判定来自主解析链（law.name/short_name/law_alias/
国名省略规则，见 validate/lawname.go）。教训（xzfgm 14 部）：单通道对照的「未收录」≠缺法，
必须全语料名匹配后再定性。本脚本对台账逐名走四级定性：

  ① 与解析链同口径的命中（全称/简称/别名表/R1 国名省略）→ 已收录-非缺法；
  ② 确定性近似（NFKC、去标点括号国名后再比——比解析链宽，只并列候选，绝不自动采信）；
  ③ 「实施〈X〉的办法/条例」类母法抽取：X 命中语料 → 实施性文件，母法已收录；
  ④ xzfg 现行行政法规对照表 join：官方现行在库外语料 → 缺法候选-有官方渠道可补。

其余为待人工定性（废止/新法/地方/司法解释需查官方渠道，机器不裁决）。
台账生成缺陷（HYPERLINK 抓取残留污染法名）就地修复并留注。

用法: python3 scripts/missingname_triage.py [--data data] [--ledger CSV] [--xzfg CSV] [--out CSV]
"""
import argparse
import csv
import os
import re
import sqlite3
import sys
import unicodedata
from datetime import date

STATE_PREFIX = "中华人民共和国"
# 台账行被抓取残留污染时，真实法名在「0)"名称"」字段里
DIRTY_ROW = re.compile(r'^\d+\)"(.+?)"?$')
# 实施性文件母法引用：〈X〉《X》〈X〉〈X〉之后的实施/适用/施行 + 文件类型词
PARENT_REF = re.compile(
    r'[〈《<]([^〉》>]{4,60})[〉》>](?:的)?(?:实施|适用|施行)?'
    r'(?:细则|办法|条例|规定|规则|补充规定|决定)?$'
)


def norm_chain(s: str) -> str:
    """镜像 validate.NormalizeLawName：去书名号/引号/空白，全角括号转半角。"""
    drop = set("《》「」『』‘’“” \t\n\r　")
    out = []
    for ch in s:
        if ch in drop:
            continue
        if ch == "（":
            out.append("(")
        elif ch == "）":
            out.append(")")
        else:
            out.append(ch)
    return "".join(out).strip()


def norm_near(s: str) -> str:
    """近似比较用规范化（仅用于并列候选，不作采信依据）：NFKC，再去括号标点与国名前缀。"""
    s = unicodedata.normalize("NFKC", s)
    drop = set("《》〈〉<>「」『』‘’“”()（）、·．.\u3000 \t\n\r")
    s = "".join(c for c in s if c not in drop)
    if s.startswith(STATE_PREFIX):
        s = s[len(STATE_PREFIX):]
    return s


def load_ledger(path):
    recs, repaired = [], 0
    with open(path, newline="") as fh:
        rows = list(csv.reader(fh))
    for r in rows[1:]:
        note = ""
        if len(r) >= 5 and r[1].startswith("HYPERLINK"):
            m = DIRTY_ROW.match(r[2])
            if not m:
                continue
            r = [r[0], m.group(1), r[3], r[4]]
            note = "台账名称污染已修复(HYPERLINK残留)"
            repaired += 1
        if len(r) < 4:
            continue
        recs.append({"name": r[1].strip().strip('"'), "cites": r[0],
                     "machine": r[2], "channel": r[3], "note": note})
    return recs, repaired


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", default="data")
    ap.add_argument("--ledger", default="data/reports/missing-laws-20261126.csv")
    ap.add_argument("--xzfg", default="data/reports/xzfg-match-20261126.csv")
    ap.add_argument("--out", default=f"data/reports/name-triage-{date.today():%Y%m%d}.csv")
    args = ap.parse_args()

    recs, repaired = load_ledger(args.ledger)
    xzfg = {}
    if os.path.exists(args.xzfg):
        with open(args.xzfg, newline="") as fh:
            for r in csv.DictReader(fh):
                xzfg[(r["引用法规名"] or "").strip()] = r

    db = sqlite3.connect(f"file:{os.path.join(args.data, 'db', 'openlaw.db')}?mode=ro", uri=True)
    names = {}        # 语料 name -> law_ids（同名多法并列）
    short = {}        # short_name -> law_ids
    near = {}         # 近似规范化 -> {语料name: law_ids}
    for law_id, name, sn in db.execute("SELECT law_id, name, short_name FROM law"):
        # 链上只放语料原始名/简称（与 validate.ResolveLawName 同口径：归一只作用于查询侧）；
        # 语料名归一的宽松命中一律降级到近似桶，不冒充解析链命中。
        names.setdefault(name, []).append(law_id)
        if sn:
            short.setdefault(sn, []).append(law_id)
        near.setdefault(norm_near(name), {}).setdefault(name, []).append(law_id)
    has_alias = db.execute(
        "SELECT 1 FROM sqlite_master WHERE type='table' AND name='law_alias' LIMIT 1").fetchone()
    alias = {}
    if has_alias:
        for a, law_id in db.execute("SELECT alias, law_id FROM law_alias"):
            alias.setdefault(a, []).append(law_id)
    db.close()

    def chain_hit(raw):
        forms = [raw] + ([norm_chain(raw)] if norm_chain(raw) != raw else [])
        for f in forms:
            if f in names:
                return "full_name", names[f]
        for f in forms:
            if f in short:
                return "short_name", short[f]
        for f in forms:
            if f in alias:
                return "alias", alias[f]
        for f in forms:
            for pfx in (STATE_PREFIX + norm_chain(f), STATE_PREFIX + f):
                if pfx in names:
                    return "name_rule", names[pfx]
        return None, None

    out_rows, bucket = [], {}
    for rec in recs:
        name = rec["name"]
        verdict_lawids, hit = [], ""
        method, lawids = chain_hit(name)
        if lawids:
            verdict = "已收录-非缺法"
            hit = method
            verdict_lawids = list(dict.fromkeys(lawids))
        else:
            nearcands = near.get(norm_near(name), {})
            if nearcands:
                if len(nearcands) == 1:
                    verdict = "近似候选-需人工确认"
                else:
                    verdict = "近似多候选-需人工消歧"
                hit = ";".join(f"{k}({len(v)})" for k, v in sorted(nearcands.items())[:3])
                verdict_lawids = [v for ids in nearcands.values() for v in ids]
            else:
                m = PARENT_REF.search(name)
                parent_hit = None
                if m:
                    pm, pids = chain_hit(m.group(1).strip())
                    if pids:
                        parent_hit = f"{m.group(1).strip()} ←{pm}"
                if parent_hit:
                    verdict = "实施性文件-母法已收录"
                    hit = parent_hit
                elif name in xzfg:
                    x = xzfg[name]
                    # 说明里的「现行文本: X」才是真目标：解析链+近似都试，命中即非缺法
                    cur = re.search(r"现行文本[:：]\s*(\S+)", x.get("说明") or "")
                    cur_name, cur_hit = None, None
                    if cur:
                        cur_name = cur.group(1)
                        cm, cids = chain_hit(cur_name)
                        if cids:
                            cur_hit = f"{cur_name} ←{cm}"
                        elif near.get(norm_near(cur_name)):
                            kn = next(iter(near[norm_near(cur_name)]))
                            cur_hit = f"{kn} ←近似"
                    if cur_hit:
                        verdict = "承接替代-现行文本已收录-非缺法"
                        hit = cur_hit
                        rec["note"] = (rec["note"] + "；现行文本命中语料").strip("；")
                    elif (x.get("现行库LawID") or "").strip():
                        verdict = "缺法候选-官方现行在库外(xzfgm可补)"
                        hit = "xzfg现行对照"
                    else:
                        verdict = "已废止或被取代-xzfg对照留证"
                        hit = "xzfg现行对照"
                    rec["note"] = (rec["note"] + "；" + (x.get("说明") or "")).strip("；")
                elif rec["machine"] in ("非法律文本", "解析残留-待人工定位"):
                    verdict = "非缺法-" + rec["machine"]
                else:
                    verdict = "待人工定性-查官方渠道"
        bucket[verdict] = bucket.get(verdict, 0) + 1
        x = xzfg.get(name, {})
        out_rows.append([rec["cites"], name, rec["machine"], rec["channel"],
                         verdict, hit or "", ";".join(dict.fromkeys(verdict_lawids))[:120],
                         x.get("现行库LawID", ""), x.get("比对结论", ""), rec["note"]])

    with open(args.out, "w", newline="") as fh:
        w = csv.writer(fh)
        w.writerow(["引用次数", "引用名", "台账机器分类", "台账通道", "定性结论", "命中依据",
                    "语料候选LawID", "xzfg现行LawID", "xzfg比对结论", "备注"])
        w.writerows(out_rows)

    total_cites = sum(int(r["cites"]) for r in recs)
    print(f"台账名 {len(recs)}（其中污染修复 {repaired}），引用合计 {total_cites}")
    for k, v in sorted(bucket.items(), key=lambda kv: -kv[1]):
        cites = sum(int(r["cites"]) for r, o in zip(recs, out_rows) if o[4] == k)
        print(f"  {k:<34} 名 {v:>4}  引用 {cites:>5}")
    print("输出:", args.out)


if __name__ == "__main__":
    main()
