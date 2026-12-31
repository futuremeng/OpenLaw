#!/usr/bin/env python3
# uscode_sampling_check.py — USCODE 官方旁路抽样核对（P3 第一件，2026-12-31）。
#
# 价值在核对不在扩量：拿 uscode.house.gov（OLRC）官方 USCODE 形态做 COMPS 口径的
# 抽样核对——验 COMPS 的条文边界与节号是否与官方编纂对得上。
#
# 取源形态（实核 2026-12-31，逐条响应记录见报告 channel_probe / 留证目录）：
#   官方 bulk = https://uscode.house.gov/download/releasepoints/us/pl/119/162not155/
#   xml_uscAll@119-162not155.zip（58 部 title 全量 USLM XML 1.0.15，releasepoint
#   119-162not155，逐节带 sourceCredit——credit 以公法节号级引用公法，
#   即官方 crosswalk）。留证在 data/incoming/us/USCODE/。
#
# 核对法（两侧各自的结构证据）：
#   ① 节号核对：官方 sourceCredit 引用的公法节号集合 ↔ COMPS 已入库节号集合，
#      双向差如实记账（节号差＝结构性映射记录，非错误）。
#   ② 文本核对：限定「一个 USC 节恰好引用一个 COMPS 已有节」的一对一映射节
#      （每法最多 4 节），剥掉 COMPS 侧节号行与 [N U.S.C. X] 分类注记行后，
#      与官方 <content> 归一文本比对：一致 / 包含（编辑差）/ 分型（时间差·
#      边界差·文本差）。聚合节（一个 USC 节引多个公法节）只记 节号差 不硬比。
#   ③ 时间差判据：官方 credit 引用届次晚于 COMPS currentThrough 届次。
#
# 抽样规则（写死可复跑）：
#   总体 = 1,094 部 COMPS 公法中官方 credit 可按公法号命中映射者；
#   抽样 = random.Random(20261231) 洗牌后顺序取满 33 法；distinct USC title
#   不足 30 时按覆盖新 title 补样。
#
# 差异分型（如实记账，不修语料）：
#   一致 / 文本差（包含或词面不同）/ 时间差 / 边界差（小节字母集不同）。
import argparse
import difflib
import glob
import html
import json
import os
import random
import re
import sqlite3
import unicodedata

DATA_DEFAULT = os.path.join(os.path.dirname(__file__), "..", "data")

# ---------- 归一化 ----------

TRANS = {
    "\u201c": '"', "\u201d": '"', "\u2018": "'", "\u2019": "'",
    "\u2013": "-", "\u2014": "-", "\u00a0": " ", "\u2026": "...",
}


def norm_text(s):
    s = unicodedata.normalize("NFKC", s)
    for k, v in TRANS.items():
        s = s.replace(k, v)
    s = re.sub(r"\s+", " ", s)
    return s.strip()


def strip_tags(frag):
    frag = re.sub(r"<[^>]+>", " ", frag)
    return html.unescape(frag)


# ---------- COMPS 侧（本地留证 + 台账） ----------

def load_comps_meta(data_dir):
    out = {}
    for p in sorted(glob.glob(os.path.join(data_dir, "incoming", "us", "COMPS", "COMPS-*.xml"))):
        head = open(p, encoding="utf-8", errors="replace").read(16384)

        def grab(tag):
            m = re.search(r"<(?:[a-z]+:)?%s[^>]*>([^<]+)</(?:[a-z]+:)?%s>" % (tag, tag), head)
            return norm_text(m.group(1)) if m else ""

        m = re.search(r'<property role="fileId"[^>]*>([^<]+)', head)
        out[os.path.basename(p)[:-4]] = {
            "file_id": norm_text(m.group(1)) if m else "",
            "doc_number": grab("docNumber"),
            "congress": grab("congress"),
            "approved_date": grab("approvedDate"),
            "current_through": grab("currentThroughPublicLaw"),
            "citable_as": grab("citableAs"),
            "title": grab("title"),
        }
    return out


def load_comps_articles(db_path):
    con = sqlite3.connect("file:%s?mode=ro" % db_path, uri=True)
    rows = con.execute(
        "SELECT doc_id, article_no, content FROM article "
        "WHERE doc_id LIKE 'us\\_comps%' ESCAPE '\\' ORDER BY doc_id, rowid").fetchall()
    out = {}
    for doc_id, no, content in rows:
        out.setdefault(doc_id, []).append({"no": no, "content": content})
    con.close()
    return out


def article_sec_no(article_no):
    """COMPS 条号 → 公法节号照录（"SEC. 101." → "101"；解不出返回空）。"""
    m = re.match(r"(?:SEC\.|SECTION)\s+(\d+[A-Za-z]*)\.", article_no, re.I)
    return m.group(1) if m else ""


# COMPS 条文正文的结构性噪声：整行节号/分类注记、行内 [N U.S.C. X] 标记、
# 行内 "Sec. N." 引注、开头全大写标题行——都是 COMPS 侧的结构照录，不是正文。
NOISE_LINE_RE = re.compile(
    r"^(?:SEC\.\s*\d+[A-Za-z]*\.?|SECTION\s+\d+[A-Za-z]*\.?|\[\d+\s+U\.S\.C\.[^\]]*\])\s*$")
INLINE_BRACKET_RE = re.compile(r"\[\d+\s+U\.S\.C\.[^\]]*\]")
INLINE_SECREf_RE = re.compile(r"\b(?:Sec\.\s*|SECTION\s+)\d+[A-Za-z]*\.")
HEADLINE_RE = re.compile(r"^([A-Z0-9][A-Z0-9 ,'&()/\-.]{9,}?)\.\s+(?=[((A-Z0-9]|The|This|Of|In\b)")

# 修正指令形态（COMPS 照录公法里的 amend 指令文本；USC 侧是编纂后的结果文本，
# 词面必然不同——口径差，不判文本差）。
AMEND_INSTR_RE = re.compile(
    r"(?i)^.{0,300}?(?:\(1\)\s+in paragraph|by striking|by inserting|is amended by|amended by "
    r"(?:inserting|striking)|by redesignating|redesignating subsections|further amended by)")


def comps_body(content):
    """剥掉节号行/行内注记/开头标题后的正文（边界与文本核对用；余下照录）。"""
    lines = content.split("\n")
    while lines and NOISE_LINE_RE.match(lines[0].strip()):
        lines = lines[1:]
    text = "\n".join(lines)
    text = INLINE_BRACKET_RE.sub(" ", text, count=2)
    text = INLINE_SECREf_RE.sub(" ", text, count=1)
    hm = HEADLINE_RE.match(text)
    if hm and hm.group(1) == hm.group(1).upper():
        text = text[hm.end():]
    return norm_text(text)


def comps_is_amend_instruction(content):
    body = norm_text(INLINE_BRACKET_RE.sub(" ", content[:600]))
    return bool(AMEND_INSTR_RE.search(body))


def comps_is_note(content):
    return bool(re.search(r"\[\d+\s+U\.S\.C\.[^\]]*\bnote\b", content[:400]))


# ---------- 官方侧（uscAll bulk） ----------

SECTION_RE = re.compile(r"<section\b[^>]*identifier=\"([^\"]+)\"[^>]*>(.*?)</section>", re.S)


def load_official_sections(xml_dir):
    """逐 title XML 抽 section：identifier / num / 正文 / credit（含 revisionNote）。"""
    idx = {}
    for p in sorted(glob.glob(os.path.join(xml_dir, "usc*.xml"))):
        title = re.match(r"usc(\d+[A-Za-z]?)", os.path.basename(p)).group(1)
        data = open(p, encoding="utf-8", errors="replace").read()
        for m in SECTION_RE.finditer(data):
            ident, body = m.group(1), m.group(2)
            num = re.search(r"<num[^>]*>([^<]*)</num>", body)
            content = re.search(r"<content>(.*?)</content>", body, re.S)
            credits = re.findall(r"<sourceCredit[^>]*>(.*?)</sourceCredit>", body, re.S)
            credits += re.findall(r"<revisionNote[^>]*>(.*?)</revisionNote>", body, re.S)
            # 官方 USLM 是嵌套结构：subsection/paragraph 各带自己的 <content>，
            # 只取首个 <content> 会丢 chapeau 与后续段（v2 前的抽取缺陷）。
            # 重建法：整段 body 去掉 目录/引注/脚注/标题/head 元素后取全部文本
            # （小节字母 num 照留为 "(a)" 形态，与 COMPS 行内字母同构）。
            ctext = body
            ctext = re.sub(r"<tocItem.*?</tocItem>", " ", ctext, flags=re.S)
            ctext = re.sub(r"<sourceCredit[^>]*>.*?</sourceCredit>", " ", ctext, flags=re.S)
            ctext = re.sub(r"<revisionNote[^>]*>.*?</revisionNote>", " ", ctext, flags=re.S)
            ctext = re.sub(r'<ref class="footnoteRef"[^>]*>[^<]*</ref>', " ", ctext)
            ctext = re.sub(r"<footnote[^>]*>.*?</footnote>", " ", ctext, flags=re.S)
            ctext = re.sub(r"<heading[^>]*>.*?</heading>", " ", ctext, flags=re.S)
            idx[ident] = {
                "title": title,
                "num": norm_text(strip_tags(num.group(1))) if num else "",
                "text": norm_text(strip_tags(ctext)),
                "credits": [norm_text(strip_tags(c)) for c in credits],
                "raw": body,
            }
    return idx


def find_pl_sections(official, congress, num):
    """官方 credit 中按公法号命中的 USC 节（含节级引用路径的公法节号）。"""
    path_pat = re.compile(r"/us/pl/%s/%s(?:/|$)" % (re.escape(congress), re.escape(num)))
    text_pat = re.compile(r"Pub\.\s*L\.\s*%s.%s\b" % (re.escape(congress), re.escape(num)))
    sec_pat = re.compile(r"/us/pl/%s/%s/((?:d[A-Z]/)?t[A-Z0-9]+/)?s([0-9]+[A-Za-z]*)"
                         % (re.escape(congress), re.escape(num)))
    hits = []
    for ident, rec in official.items():
        blob = " ".join(rec["credits"]) + " " + rec["raw"]
        if not (path_pat.search(rec["raw"]) or text_pat.search(blob)):
            continue
        pl_secs = sorted({sm.group(2) for sm in sec_pat.finditer(rec["raw"])})
        hits.append({"identifier": ident, "title": rec["title"], "num": rec["num"],
                     "pl_sections": pl_secs, "credits": rec["credits"][:4]})
    hits.sort(key=lambda h: (len(h["pl_sections"]) == 0, h["title"], h["identifier"]))
    return hits


def official_note_text(raw, congress, num, pl_sec):
    """官方节内注记（<note> 元素）里引用本公法节的注记正文——COMPS 分类注记
    标 note 的节，其官方对照文本在这里，不在 <content> 里。"""
    pat = re.compile(r"(?:/us/pl/%s/%s/[^\"]*s%s\b|§+\s*%s\b)"
                     % (re.escape(congress), re.escape(num), re.escape(pl_sec), re.escape(pl_sec)))
    for m in re.finditer(r"<note[^>]*>(.*?)</note>", raw, re.S):
        inner = m.group(1)
        if pat.search(inner) or pat.search(re.sub(r"<[^>]+>", " ", inner)):
            return norm_text(strip_tags(inner))
    return ""


# ---------- 核对 ----------

SUBSEC_RE = re.compile(r"\(([0-9ivx]+|[A-Za-z])\)")


def subsec_letters(text):
    return [m.group(1) for m in SUBSEC_RE.finditer(text)]


def newest_credit_congress(credits):
    newest = 0
    for cr in credits:
        for dm in re.finditer(r"Pub\.\s*L\.\s*(\d+)[.\u2013\u2014-]\d+", cr):
            newest = max(newest, int(dm.group(1)))
    return newest


def compare_pair(comps_text, official_rec, cur_congress, pl_secs, is_amend=False):
    a, b = comps_text, official_rec["text"]
    if is_amend:
        return "口径差·修正指令", difflib.SequenceMatcher(None, a[:20000], b[:20000]).ratio(), \
            "COMPS 照录公法修正指令文本；USC 侧为编纂结果文本——口径差非文本差"
    if a == b:
        return "一致", 1.0, ""
    ratio = difflib.SequenceMatcher(None, a[:20000], b[:20000]).ratio()
    if ratio >= 0.98:
        return "一致", ratio, "（归一后一致，阈值 0.98 含小节标签噪声）"
    la, lb = {m.group(1) for m in re.finditer(r"\(([A-Za-z])\)", a)}, \
             {m.group(1) for m in re.finditer(r"\(([A-Za-z])\)", b)}
    newest = newest_credit_congress(official_rec["credits"])
    note = ""
    # 分型次序（v4）：文本先于结构——字母集比对只在词面确有差时才有判定意义；
    # 官方段落级 (1)(2) 编号与公法侧天然重编，不进字母集。
    if ratio >= 0.85 or a in b or b in a:
        if ratio >= 0.98:
            return "一致", ratio, "（归一后一致，阈值 0.98 含小节标签噪声）"
        kind = "文本差·轻微编辑差"
        note = "高相似含少量编辑差（标签/引注/编号漂移），相似度 %.3f" % ratio
    elif ratio < 0.15:
        # 词面近乎无交集：不是同段文本的写法差，而是「公法节被并入更大 USC 节」
        # 的聚合引用或映射存疑——记口径，不硬判文本差/边界差。
        kind = "口径差·聚合引用"
        note = "词面相似度 %.3f 过低：官方节为聚合节（并入多个公法节）或映射存疑" % ratio
    elif newest > cur_congress and cur_congress > 0:
        kind = "时间差"
        note = "官方 credit 引了第 %d 届公法（COMPS 修订截至第 %d 届）" % (newest, cur_congress)
    elif la and lb and la != lb:
        kind = "边界差"
        note = "小节字母集不同：COMPS %s / 官方 %s（相似度 %.3f）" % (
            ",".join(sorted(la))[:50], ",".join(sorted(lb))[:50], ratio)
    else:
        kind = "文本差"
        note = "词面不同（相似度 %.3f）" % ratio
    return kind, ratio, note


CHANNEL_INFO = {
    "base": "https://uscode.house.gov/",
    "bulk": "download/releasepoints/us/pl/119/162not155/xml_uscAll@119-162not155.zip",
    "bulk_sha256": "8f51ac316a793c2a532ade2bbd9895cbe85e3fee2c53154c0000cac516ffa91a",
    "bulk_bytes": 108778152,
    "format": "58 title 全量 USLM 1.0.15 XML（releasepoint 119-162not155），"
              "逐节 sourceCredit 节级引用公法节号（官方 crosswalk）",
}
SAMPLING_RULE_INFO = {
    "seed": 20261231,
    "topup": "distinct title 不足 30 时按覆盖新 title 补样",
    "per_law": "节号核对全量映射；文本核对限一对一映射节，每法最多 4 节",
}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", default=DATA_DEFAULT)
    ap.add_argument("--sample-size", type=int, default=33)
    ap.add_argument("--seed", type=int, default=20261231)
    ap.add_argument("--out-json", required=True)
    ap.add_argument("--out-md", required=True)
    args = ap.parse_args()
    data = os.path.abspath(args.data)

    comps = load_comps_meta(data)
    articles = load_comps_articles(os.path.join(data, "db", "openlaw.db"))
    official_dir = os.path.join(data, "incoming", "us", "USCODE", "xml_uscAll_extract")
    official = load_official_sections(official_dir)

    # 总体：COMPS 法 ↔ 公法号 ↔ 官方映射
    population = []
    for file_id, meta in sorted(comps.items()):
        c, n = meta["congress"], meta["doc_number"]
        if not c or not n:
            continue
        if c and n and meta.get("doc_number"):
            doc_id = "us_comps_pl%s_%s" % (c, n)
        else:
            doc_id = "us_comps_" + file_id
        if doc_id not in articles:
            continue
        hits = find_pl_sections(official, c, n)
        if not hits:
            continue
        mct = re.match(r"(\d+)", meta["current_through"] or "")
        population.append({"file_id": file_id, "doc_id": doc_id, "pl": c + "-" + n,
                           "congress": c, "plnum": n,
                           "cur_congress": int(mct.group(1)) if mct else 0,
                           "current_through": meta["current_through"],
                           "title_name": meta["title"], "hits": hits})

    SAMPLING_RULE_INFO["population"] = (
        "COMPS 已入库法中官方 credit 可按公法号命中映射者（实得 %d）" % len(population))
    # 抽样：洗牌顺序取满 sample_size；distinct title 不足 30 则补样
    rng = random.Random(args.seed)
    pool = population[:]
    rng.shuffle(pool)
    chosen, seen_titles = [], set()
    for cand in pool:
        if len(chosen) >= args.sample_size and len(seen_titles) >= 30:
            break
        new_titles = {h["title"] for h in cand["hits"]} - seen_titles
        if len(chosen) >= args.sample_size and not new_titles:
            continue
        chosen.append(cand)
        seen_titles.update(h["title"] for h in cand["hits"])

    results = []
    kinds = {}
    n_pairs = 0

    def dump_partial():
        """逐法增量落盘（长任务靠进度件不靠挂终端）。"""
        partial = dict(report_meta)
        partial["counts"] = {"population": len(population), "sampled": len(chosen),
                             "distinct_titles": len(seen_titles),
                             "text_pairs_checked": n_pairs, "kinds": dict(kinds)}
        partial["results_in_progress"] = results
        json.dump(partial, open(args.out_json, "w"), indent=1, ensure_ascii=False)

    report_meta = {"run_at": "2026-12-31", "channel": CHANNEL_INFO,
                   "sampling_rule": SAMPLING_RULE_INFO}
    for cand in chosen:
        arts = articles[cand["doc_id"]]
        by_no = {}
        for a in arts:
            sec = article_sec_no(a["no"])
            if sec:
                by_no[sec] = a
        # ① 节号核对：官方 credit 节级引用 ↔ COMPS 已入库节号（双向差）
        official_secs = set()
        for h in cand["hits"]:
            official_secs.update(h["pl_sections"])
        db_secs = set(by_no)
        only_official = sorted(official_secs - db_secs)
        # ② 文本核对：一对一映射节（每法最多 4 节）
        one2one = [h for h in cand["hits"]
                   if len(h["pl_sections"]) == 1 and h["pl_sections"][0] in by_no]
        per_sections = []
        for h in one2one[:4]:
            pl_sec = h["pl_sections"][0]
            art = by_no[pl_sec]
            rec = official.get(h["identifier"], {})
            if comps_is_note(art["content"]):
                # 注记类（COMPS 分类注记标 note 的节）：官方注记在节内 <note> 元素，
                # 抽出引用本公法节的注记正文来比；抽不到如实记 注记未找到。
                ntext = official_note_text(rec.get("raw", ""), cand["congress"], cand["plnum"], pl_sec)
                if not ntext:
                    kinds["注记未找到"] = kinds.get("注记未找到", 0) + 1
                    per_sections.append({
                        "pl": cand["pl"], "pl_section": pl_sec,
                        "usc": "U.S.C. Title %s § %s" % (rec.get("title", "?"), rec.get("num", "?")),
                        "db_article": art["no"], "kind": "注记未找到",
                        "similarity": 0, "note": "官方节内 <note> 元素中未抽到引用本公法节的注记",
                    })
                    continue
                kind, ratio, note = compare_pair(
                    comps_body(art["content"]), {"text": ntext, "credits": rec.get("credits", [])},
                    cand["cur_congress"], h["pl_sections"],
                    is_amend=comps_is_amend_instruction(art["content"]))
                kind = "注记·" + kind
                kinds[kind] = kinds.get(kind, 0) + 1
                n_pairs += 1
                per_sections.append({
                    "pl": cand["pl"], "pl_section": pl_sec,
                    "usc": "U.S.C. Title %s § %s" % (rec.get("title", "?"), rec.get("num", "?")),
                    "db_article": art["no"], "kind": kind,
                    "similarity": round(ratio, 3), "note": note,
                })
                continue
            kind, ratio, note = compare_pair(
                comps_body(art["content"]), rec, cand["cur_congress"], h["pl_sections"],
                is_amend=comps_is_amend_instruction(art["content"]))
            kinds[kind] = kinds.get(kind, 0) + 1
            n_pairs += 1
            per_sections.append({
                "pl": cand["pl"], "pl_section": pl_sec,
                "usc": "U.S.C. Title %s § %s" % (rec.get("title", "?"), rec.get("num", "?")),
                "db_article": art["no"], "kind": kind,
                "similarity": round(ratio, 3), "note": note,
            })
        results.append({"law": cand["pl"], "doc_id": cand["doc_id"],
                        "name": cand["title_name"][:80],
                        "current_through": cand["current_through"],
                        "mapped_titles": sorted({h["title"] for h in cand["hits"]}),
                        "sections_official_cited": len(official_secs),
                        "db_sections": len(db_secs),
                        "sections_only_in_official": only_official[:20],
                        "sections_checked": per_sections})
        print("[progress] PL %s mapped_titles=%s checked=%d kinds=%s" % (
            cand["pl"], ",".join(sorted({h["title"] for h in cand["hits"]}))[:40],
            len(per_sections), json.dumps({k: v for k, v in kinds.items()}, ensure_ascii=False)),
            flush=True)
        dump_partial()

    report = dict(report_meta)
    report["counts"] = {
        "population": len(population),
        "sampled": len(chosen),
        "distinct_titles": len(seen_titles),
        "text_pairs_checked": n_pairs,
        "kinds": kinds,
    }
    report["results"] = results
    json.dump(report, open(args.out_json, "w"), indent=1, ensure_ascii=False)

    lines = ["# USCODE 官方旁路抽样核对（2026-12-31）", ""]
    c = report["counts"]
    lines += [
        "- 总体（可映射公法）：%d / 1,094" % c["population"],
        "- 抽样：%d 法（seed=%d），覆盖 %d 个不同 USC title" % (c["sampled"], args.seed, c["distinct_titles"]),
        "- 文本核对节数：%d" % c["text_pairs_checked"],
        "- 分型计数：%s" % json.dumps(kinds, ensure_ascii=False), "",
    ]
    for r in results:
        lines.append("## PL %s（%s）" % (r["law"], r["name"]))
        if r["sections_only_in_official"]:
            lines.append("- 节号差：官方节级引用而 COMPS 库内无对应节号 %d 个（前 20：%s）" % (
                len(r["sections_only_in_official"]), ", ".join(r["sections_only_in_official"])))
        for s in r["sections_checked"]:
            lines.append("- %s ↔ %s：%s（相似度 %.3f）%s" % (
                s["db_article"], s["usc"], s["kind"], s["similarity"],
                ("—— " + s["note"]) if s["note"] else ""))
    open(args.out_md, "w").write("\n".join(lines) + "\n")
    print(json.dumps(c, ensure_ascii=False))


if __name__ == "__main__":
    main()