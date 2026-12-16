#!/usr/bin/env python3
"""build_monitoring.py — C 监测层（item 149）：指导原则版本更替 + 药典标准失效。

原设计 C 参考监测层的缺口补齐（memory/drug-lean-analysis-1215.md §三、
memory/lean-drug-law.md C 层设计）。**只加新档，零语料扰动**：
  四文件（documents/articles/rules/xrefs）与 rules-registry 不动，
  产出全部落 checks/monitoring/。

产物：
  checks/monitoring/guideline-versions.jsonl   版本链/同题替代关系台账
  checks/monitoring/zombie-references.jsonl    僵尸引用发现清单（分级不裁决）
  checks/monitoring/stats.json                 计数汇总（门禁对账用）

关系抽取纪律（抽不出如实标 unknown，不硬判）：
  draft_to_current        征求意见件 → 现行件（同题、征求日在前）
  draft_pending           现行件 → 其后发布的征求意见稿（下一轮修订待转正）
  predecessor_unknown     标题带「XXXX年修订版」而旧版不在语料 → 前驱 unknown
  reprint                 同题异发行主体（分中心转载），等值关系非更替
  part_series             同题第N部分系列，同系非替代
  issuance_notice         发布公告件 → 指向的正文件；附件未独立建档 → unknown
  edition_supersession    药典版次更替（2020年版 → 2025年版，
                          证据：2025年第32号公告 2025-10-01 实施、
                          本版收载品种历版药典同时废止——条件性废止）
  edition_predecessor_unknown  2015年版 → 2020年版 前驱不在档

僵尸引用族（Z1–Z5，logic 机检器思路，分级不裁决）：
  强 = 规范引用了已废止/被并入的旧版本（如 2007 药品注册管理办法、
       2014 医疗器械注册管理办法独立名）；
  中 = 引用的版本被条件性废止（2020年版药典：收载品种废止、未收载仍执行）；
  弱 = 书目/参考文献提及。位置按「参考文献」标记切分正文/书目。

用法：python3 scripts/build_monitoring.py [--corpus corpus/drug-reg-lean]
      [--as-of YYYY-MM-DD] [--fresh]
退出码 0 = 跑完；发现多少不决定退出码。
"""
import json
import os
import re
import sys
import argparse
import collections
import hashlib

HERE = os.path.dirname(os.path.abspath(__file__))
GUIDELINE_LEVEL = "指导原则"


# ---------------------------------------------------------------- 标题归一

REV_MARKER = re.compile(r'[（(]\d{4}年?修订版[）)]?')
ANN_SUFFIX = re.compile(r'[（(]?\d{4}年?第\d+号[）)]?$')
DRAFT_WRAP = re.compile(r'关于公开征求《(.+?)》')


def norm_base(title):
    """同题匹配键：去公告包装、发布号尾缀、修订版标记、征求意见稿字样、空白。"""
    t = re.sub(r'[\s　]+', '', title or '')
    m = DRAFT_WRAP.search(t)
    if m:
        t = m.group(1)
    t = t.replace('《', '').replace('》', '')
    t = ANN_SUFFIX.sub('', t)
    t = REV_MARKER.sub('', t)
    t = re.sub(r'[（(]征求意见[稿件]*[）)]', '', t)
    t = re.sub(r'（?意见征求?稿?）?$', '', t) if t.endswith('稿') else t
    t = t.replace('（征求意见稿）', '').replace('(征求意见稿)', '')
    return t


def has_rev_marker(title):
    return bool(REV_MARKER.search(title or ''))


def norm_full(title):
    return re.sub(r'[\s　]+', '', title or '')


def is_draft(d):
    return '征求' in (d.get('title') or '') or d.get('validity') == '征求意见中'


# ---------------------------------------------------------------- 僵尸引用族

ZOMBIE_FAMILIES = [
    # (kind, 正则, 废止说明, 基础严重度)
    ("Z1-注册办法2007",
     re.compile(r'药品注册管理办法[》》）) ]{0,3}[（(]?2007|（2007年）?药品注册管理办法'
                r'|药品注册管理办法（国家食品药品监督管理局令第28号|局令第28号'),
     "2007年版（局令第28号）已被2020年版（总局令第27号）替代", "强"),
    ("Z2-器械注册备案办法旧名",
     re.compile(r'《医疗器械注册管理办法》|《医疗器械备案管理办法》'
                r'|医疗器械注册管理办法（总局令|医疗器械备案管理办法（总局令'),
     "2014年两件（总局令第4/5号）已并入2021年《医疗器械注册与备案管理办法》（总局令第47号）",
     "强"),
    ("Z3-药典2015年版",
     re.compile(r'2015年版[》）) ]{0,3}《?中华人民共和国药典|《中华人民共和国药典》[（(]?2015'
                r'|药典.{0,4}2015年版|二〇一五年版'),
     "2015年版已被2020年版、2025年版逐版替代", "强"),
    ("Z3-药典2020年版",
     re.compile(r'(中华人民共和国药典|中国药典)[》》）) ]{0,3}[（(]?2020|药典.{0,4}2020年版'
                r'|二〇二〇年版'),
     "2020年版自2025-10-01起被2025年版部分替代（本版收载品种历版同时废止，"
     "未收载仍执行——条件性废止）；2020年版正文已入库（ydwc-2020-1..4，"
     "item 178），收载与否可逐条锚定核对", "中"),
    ("Z4-管理法旧版",
     re.compile(r'药品管理法[》》）) ]{0,3}[（(]?2001|2015年修订的?药品管理法'
                r'|2013年修正的?药品管理法|2001年2月28日'),
     "药品管理法2001/2013/2015版已被2019年修订版替代", "强"),
    ("Z5-器械条例旧版",
     re.compile(r'国务院令第650号|国务院令第680号|医疗器械监督管理条例[（(]2014'
                r'|医疗器械监督管理条例2014'),
     "器械条例2014年版（650号）/2017年修正（680号）已被2021年修订（739号）替代", "强"),
]

REF_SPLIT = re.compile(r'参\s*考\s*文\s*献|主\s*要\s*参\s*考\s*文\s*献')


# ---------------------------------------------------------------- 药典版次底座

PHARMAPOEIA = {
    "as_of_note": "药典委发布物在档（item 178 批 + item 193 残留 2 处 补采"
                  "批 后）：2025年版 颁布 公告 tz-ydwc-01（核验 销项 零"
                  "扰动）与 实施 公告 tz-ydwc-08（32号，nmpa 官网 原件"
                  "新采 在档）双件 齐；2015年版 正文 4 部 已 入库 "
                  "ydwc-2015-1..4（GitHub 转录 实采 5,673 条，双源核对 过）"
                  "——残留 2 处 销 第 1 处；增补本 品种 正文 未采（2015 增补"
                  "本 与 2025 增补本），沿 缺口 如实 口径 随 版次 链 登记",
    "editions": [
        {"edition": "2015年版", "anchor_doc": "tz-ydwc-02", "in_corpus": True,
         "notice_docs": ["tz-ydwc-02", "tz-ydwc-03", "tz-ydwc-04"],
         "body_docs": ["ydwc-2015-1", "ydwc-2015-2", "ydwc-2015-3",
                       "ydwc-2015-4"],
         "gap": "正文 4 部 已 入库（item 193 补采 批：GitHub "
                "yijieshi/ChP-2015-Scrapy-Spider 转录 实采 5,673 条，"
                "双源核对 67号 官方 目录 附件 + 2025 电子稿 恒等 过；"
                "截断/空文 40 条 如实 保留）；卷首（前言/索引）未采；"
                "三部 通则 167 条 目录 未列 而 正文 在档；"
                "增补本 正文 未采"},
        {"edition": "2020年版", "anchor_doc": "ydwc-2020-1",
         "in_corpus": True,
         "body_docs": ["ydwc-2020-1", "ydwc-2020-2", "ydwc-2020-3",
                       "ydwc-2020-4"],
         "notice_docs": ["tz-ydwc-05", "tz-ydwc-06", "tz-ydwc-07"],
         "gap": "正文已入库（PPRC 镜像 docx 解析，OCR 源字符噪声如实保留）；"
                "第一增补本（126 号）品种正文与目录附件未入库"},
        {"edition": "2025年版", "anchor_doc": "tz-ydwc-01", "in_corpus": True,
         "mirror_docs": ["tz-ylcsj-830", "tz-ydc-153", "tz-ypdwq-389"],
         "implementation_docs": ["tz-ylcsj-840", "tz-ydc-154",
                                 "tz-ypdwq-388"],
         "body_docs": ["ydwc-2025-1", "ydwc-2025-2", "ydwc-2025-3",
                       "ydwc-2025-4"],
         "gap": "正文已入库（官方电子稿 front-api 全目录 6,337 条 100% 覆盖，"
                "含前言/变更名单/索引 54 条辅助条目）"},
    ],
    "supersessions": [
        {"newer": "2025年版", "older": "2020年版", "status": "confirmed",
         "evidence": "2025年第32号公告：自2025-10-01实施；本版收载品种，"
                     "相应历版药典、局（部）颁标准同时废止（条件性废止）"},
        {"newer": "2020年版", "older": "2015年版", "status": "confirmed",
         "evidence": "item 178 补档：2015年版颁布件（2015年第67号，"
                     "tz-ydwc-02）与 2020年版颁布件（2020年第78号，"
                     "tz-ydwc-05）均在档，版次更替关系由两公告逐件验实；"
                     "实施安排 105 号 / 80 号 在档"},
    ],
    "gaps": [
        "2015年版 正文 4 部 已 入库（转录 实采 5,673 条，截断/空文 40 条 如实 "
        "保留，2020 镜像 可稽 22 条 未 混版 补录）；卷首（前言/索引）与 第一"
        "增补本 品种 正文 未采；三部 通则 167 条 目录 未列 而 正文 在档"
        "（item 193 销 残留 2 处 第 1 处）",
        "2025年版 实施 公告（2025年第32号）官网 原件 已 采 在档"
        "（tz-ydwc-08，item 193 销 残留 2 处 第 2 处 之 颁布/实施 公告）；"
        "颁布 公告 tz-ydwc-01 核验 销项 零扰动",
        "2020年版第一增补本（2023年第126号）品种正文与目录附件未入库",
        "2020年版 OCR 镜像源标题字符噪声——标题级比对受限，"
        "正文整段保留（恒等式不破）",
        "公告附件 已 采 并 解析 在案：2015 第 67号 目录 附件（四位码 码表 "
        "311 条 自 此 可指 2015 四部 通则）；2020 目录 与 增补本 目录 等 "
        "其余 附件 未采",
    ],
}


# ---------------------------------------------------------------- 主构建

def build(corpus_dir, as_of):
    docs = [json.loads(l) for l in open(
        os.path.join(corpus_dir, "documents.jsonl"), encoding="utf-8")]
    gl = [d for d in docs if d.get("level") == GUIDELINE_LEVEL]
    gl_ids = {d["doc_id"] for d in gl}
    by_id = {d["doc_id"]: d for d in gl}

    relations = []
    rid_n = collections.Counter()

    def add_relation(rel, topic, newer, older, status, evidence):
        rid_n[rel] += 1
        prefix = {
            "draft_to_current": "GV-DC", "draft_pending": "GV-DP",
            "predecessor_unknown": "GV-PU", "reprint": "GV-RP",
            "part_series": "GV-PS", "issuance_notice": "GV-IN",
            "edition_supersession": "GV-ED", "edition_predecessor_unknown": "GV-EP",
            "revision_in_corpus": "GV-RIC",
        }[rel]
        rid = "%s-%03d" % (prefix, rid_n[rel])
        rec = {"kind": "relation", "relation_id": rid, "relation": rel,
               "topic": topic, "newer_doc_id": newer, "older_doc_id": older,
               "status": status, "evidence": evidence,
               "basis": "mechanical", "as_of": as_of}
        relations.append(rec)
        return rid

    # 1) 征求意见 → 现行 / 现行 → 待转正征求
    source_issuer = re.compile(r'国家药品监督管理局（总局|药审中心|药典委员会）'
                               r'|国家药监局（机关|药审中心|药典委员会）'
                               r'|国家药典委员会')
    cur = collections.defaultdict(list)
    drf = collections.defaultdict(list)
    for d in gl:
        b = norm_base(d["title"])
        (drf if is_draft(d) else cur)[b].append(d)
    paired, pending = set(), set()
    for b in sorted(set(cur) & set(drf)):
        for c in sorted(cur[b], key=lambda x: x["publish_date"]):
            for x in sorted(drf[b], key=lambda x: x["publish_date"]):
                if x["publish_date"] < c["publish_date"]:
                    rid = add_relation("draft_to_current", b, c["doc_id"], x["doc_id"],
                                       "confirmed",
                                       "归一标题一致且征求日（%s）在前、发布日（%s）在后"
                                       % (x["publish_date"], c["publish_date"]))
                    paired.add(x["doc_id"]); paired.add(c["doc_id"])
                else:
                    rid = add_relation("draft_pending", b, x["doc_id"], c["doc_id"],
                                       "confirmed",
                                       "征求意见稿（%s）晚于现行件（%s）发布——"
                                       "下一轮修订待转正，现行件暂不被替代"
                                       % (x["publish_date"], c["publish_date"]))
                    paired.add(x["doc_id"]); paired.add(c["doc_id"])

    # 2) 修订版前驱不在档 → unknown（标题带修订版标记的件，旧版不在语料）
    for d in sorted(gl, key=lambda x: x["doc_id"]):
        if has_rev_marker(d["title"]):
            add_relation("predecessor_unknown", norm_base(d["title"]), d["doc_id"],
                         None, "unknown",
                         "标题带修订版标记，旧版未在语料建档（语料起点 2023 取源批次），"
                         "前驱如实标 unknown 不硬判")

    # 3) 同题多件分组：异主体转载（等值非更替）或修订状态不齐（语料内更替）
    groups = collections.defaultdict(list)
    for d in gl:
        if not is_draft(d):
            groups[norm_base(d["title"])].append(d)
    reprint_groups = 0
    for base in sorted(groups):
        group = groups[base]
        if len(group) < 2:
            continue
        issuers = {d["issuer"] for d in group}
        revs = {has_rev_marker(d["title"]) for d in group}
        if len(issuers) > 1 and len(revs) == 1:
            canon = [d for d in group if source_issuer.search(d["issuer"] or '')]
            canon_id = min(canon, key=lambda x: x["publish_date"])["doc_id"] if canon \
                else min(group, key=lambda x: x["publish_date"])["doc_id"]
            add_relation("reprint", base, canon_id, None,
                         "confirmed",
                         "同题%d件异主体（%s）且文本同名——转载等值关系，"
                         "canonical 取来源主体/最早件" % (len(group), "、".join(sorted(issuers))))
            reprint_groups += 1
            for d in group:
                paired.add(d["doc_id"])
        elif len(revs) > 1:
            newer = [d for d in group if has_rev_marker(d["title"])]
            older = [d for d in group if not has_rev_marker(d["title"])]
            for nn in sorted(newer, key=lambda x: x["publish_date"]):
                for oo in sorted(older, key=lambda x: x["publish_date"]):
                    add_relation("revision_in_corpus", base, nn["doc_id"], oo["doc_id"],
                                 "confirmed",
                                 "同题新旧版均在档：修订版（%s）替代旧版（%s）"
                                 % (nn["publish_date"], oo["publish_date"]))
                    paired.add(nn["doc_id"]); paired.add(oo["doc_id"])

    # 4) 第N部分系列（同系非替代）——只对正文件（非征求、非通告件）分组，
    # base 取部分标记之前的题首
    notice_pat4 = re.compile(r'(关于发布|关于颁布|的通告|的公告)')
    part_re = re.compile(r'\s*第([一二三四五六七八九十0-9]+)部分')
    series = collections.defaultdict(list)
    for d in gl:
        if is_draft(d) or notice_pat4.search(d["title"] or ''):
            continue
        m = part_re.search(d["title"] or '')
        if m:
            base = re.sub(r'[\s　]+', '', d["title"])[:m.start()]
            base = re.sub(r'(注册审查|技术)?指导原则$', '', base)
            series[base].append(d)
    for base in sorted(series):
        group = series[base]
        if len(group) < 2:
            continue
        add_relation("part_series", base, None, None, "confirmed",
                     "同题系列 %d 个部分，分部并列非替代；成员：%s"
                     % (len(group),
                         "、".join(sorted(d["doc_id"] for d in group))))

    # 5) 发布公告 → 指向件（通告/公告件正文指向的正文未独立建档 → unknown）
    notice_re = re.compile(r'(关于发布|关于颁布|的通告|的公告)')
    embedded = re.compile(r'《([^《》]*指导原则)')
    notice_target_unknown = 0
    for d in sorted(gl, key=lambda x: x["doc_id"]):
        if not notice_re.search(d["title"] or ''):
            continue
        hits = embedded.findall((d["title"] or '')) + \
            embedded.findall((d.get("full_text") or '')[:2000])
        found = [h for h in dict.fromkeys(hits)
                 if any(by_id[o]["doc_id"] != d["doc_id"]
                        and norm_base(by_id[o]["title"]) == norm_base(h)
                        for o in gl_ids)]
        if found:
            for h in found:
                tgt = [o for o in gl_ids
                       if o != d["doc_id"] and norm_base(by_id[o]["title"]) == norm_base(h)][0]
                add_relation("issuance_notice", norm_base(h), tgt, d["doc_id"],
                             "confirmed", "公告/通告件（发布日 %s）指向的正文件在档"
                             % d["publish_date"])
        else:
            add_relation("issuance_notice", norm_base(d["title"]), None, d["doc_id"],
                         "unknown",
                         "发布/通告件指向的正文（多为附件）未独立建档，指向关系如实标 unknown")
            notice_target_unknown += 1
        paired.add(d["doc_id"])

    # 6) 药典版次链（端点非单件 → 置空，锚点公告件写入 evidence）
    anchors = {e["edition"]: e.get("anchor_doc") for e in PHARMAPOEIA["editions"]}
    for s in PHARMAPOEIA["supersessions"]:
        topic = "中华人民共和国药典 版次 %s（← %s）" % (s["newer"], s["older"])
        ev = s["evidence"] + "；锚点件：%s / %s" % (
            anchors.get(s["newer"]) or "无（不在档）",
            anchors.get(s["older"]) or "无（不在档）")
        if s["status"] == "confirmed":
            add_relation("edition_supersession", topic, None, None, "confirmed", ev)
        else:
            add_relation("edition_predecessor_unknown", topic, None, None,
                         "unknown", ev)

    # ---- doc 行：version_status 如实 ----
    doc_rows = []
    rel_by_doc = collections.defaultdict(list)
    for r in relations:
        for k in ("newer_doc_id", "older_doc_id"):
            if r[k]:
                rel_by_doc[r[k]].append(r["relation_id"])
    status_counts = collections.Counter()
    for d in sorted(gl, key=lambda x: x["doc_id"]):
        if is_draft(d):
            status = "draft"
        elif d.get("validity") == "征求意见中":
            status = "draft"
        else:
            status = "current"
        if d["doc_id"] in {s["anchor_doc"] for s in PHARMAPOEIA["editions"]
                           if s["anchor_doc"]}:
            pass
        status_counts[status] += 1
        rels = sorted(set(rel_by_doc.get(d["doc_id"], [])))
        doc_rows.append({
            "kind": "doc", "doc_id": d["doc_id"], "title": d["title"],
            "publish_date": d["publish_date"], "validity": d.get("validity"),
            "version_status": status,
            "superseded": False,
            "relation_ids": rels,
            "predecessor": ("unknown" if has_rev_marker(d["title"])
                            and not any(r["relation"] == "draft_to_current"
                                        and r["newer_doc_id"] == d["doc_id"]
                                        and r["status"] == "confirmed"
                                        and r["older_doc_id"]
                                        for r in relations)
                            else ("in_corpus" if any(
                                r["relation"] == "draft_to_current"
                                and r["newer_doc_id"] == d["doc_id"]
                                for r in relations) else "none")),
            "basis": "mechanical", "as_of": as_of,
        })

    # ---- 僵尸引用扫描 ----
    findings = []
    sev_counts = collections.Counter()
    fam_counts = collections.Counter()
    sup_alerts = []
    n = 0
    for d in sorted(gl, key=lambda x: x["doc_id"]):
        t = (d.get("full_text") or '')
        split = REF_SPLIT.search(t)
        body = t[:split.start()] if split else t
        refs = t[split.start():] if split else ''
        for kind, pat, why, base_sev in ZOMBIE_FAMILIES:
            flat_body = re.sub(r'[\s　]+', '', body)
            flat_refs = re.sub(r'[\s　]+', '', refs)
            for zone, flat in (("正文", flat_body), ("书目", flat_refs)):
                for m in pat.finditer(flat):
                    n += 1
                    sev = base_sev if zone == "正文" else "弱"
                    nid = "ZOMBIE-%03d" % n
                    findings.append({
                        "id": nid, "family": "zombie-reference", "kind": kind,
                        "doc": d["doc_id"], "title": d["title"],
                        "publish_date": d["publish_date"],
                        "severity": sev, "zone": zone,
                        "why": why,
                        "words": flat[max(0, m.start() - 25):m.end() + 35],
                        "basis": "mechanical", "as_of": as_of,
                    })
                    sev_counts[sev] += 1
                    fam_counts[kind] += 1

    # ---- item 178 僵尸引法重分级：2020年版正文已入库 → 逐条锚定核对。
    #   正文区引称：引称上下文可锚到 2020年版在档条目标题 → 维持 中
    #   （条件性废止适用于收载品种）；不可锚 → 降 弱（或属未收载/泛引，
    #   未收载仍执行）。书目区维持 弱 不变。锚定不裁决，只分级。
    STRUCT_TITLES = {"前言", "凡例", "目次", "索引", "附录", "通则",
                     "指导原则", "制剂通则", "药用辅料", "总论", "品种正文",
                     "通用技术要求", "版权页·前言·凡例·目次（卷首）", "卷尾"}
    yd2020_titles = {}
    for a in [json.loads(l) for l in open(
            os.path.join(corpus_dir, "articles.jsonl"), encoding="utf-8")]:
        if not a["doc_id"].startswith("ydwc-2020-") or not a.get("title"):
            continue
        t = re.sub(r'[\s　]+', '', a["title"])
        if t in STRUCT_TITLES:
            continue
        yd2020_titles.setdefault(t, a["doc_id"])
        # 四位码通则/指导原则：引称常不带码——同时登记去码形
        m4 = re.match(r'^(\d{4})(.+)$', t)
        if m4 and len(m4.group(2)) >= 4:
            yd2020_titles.setdefault(m4.group(2), a["doc_id"])
    PART_OF = {"一": "ydwc-2020-1", "二": "ydwc-2020-2",
               "三": "ydwc-2020-3", "四": "ydwc-2020-4"}
    for f in findings:
        if f["kind"] != "Z3-药典2020年版":
            continue
        words_flat = re.sub(r'[\s　]+', '', f["words"])
        hits = [(t, doc_id) for t, doc_id in yd2020_titles.items()
                if len(t) >= 2 and t in words_flat]
        anchor = None
        if hits:
            # 引称文内点名了部 → 优先同部锚（跨部同码通则 如实归部）
            want = None
            for pm, pd in PART_OF.items():
                if ("%s部" % pm) in words_flat:
                    want = pd
                    break
            same = [h for h in hits if h[1] == want] if want else []
            anchor = (same or hits)[0]
        if anchor:
            f["corpus_anchor"] = {"doc": anchor[0], "entry": anchor[1]}
        else:
            f["corpus_anchor"] = None
            if f["zone"] == "正文":
                f["severity"] = "弱"
                f["severity_note"] = (
                    "item 178 重分级：引称上下文未锚到 2020年版在档条目"
                    "（或属未收载/泛引），正文区 中→弱")
    sev_counts = collections.Counter(f["severity"] for f in findings)
    # superseded 件仍被现行件引用 → 报警（药典 2020年版条件性废止；
    # 正文/书目引用都算，引用件本身现行即报警，不裁决）
    current_ids = {d["doc_id"] for d in gl
                   if d.get("validity") in ("现行有效", "修订中（有征求意见稿）")}
    z2020 = [f for f in findings if f["kind"] == "Z3-药典2020年版"
             and f["doc"] in current_ids]
    sup_alerts = {"superseded_token": "中华人民共和国药典（2020年版）",
                  "cited_by_current_docs": sorted({f["doc"] for f in z2020}),
                  "citation_anchors": {  # item 178：逐件引称锚（不裁决）
                      doc: [{"id": f["id"], "zone": f["zone"],
                             "severity": f["severity"],
                             "words": f["words"],
                             "corpus_anchor": f.get("corpus_anchor")}
                            for f in z2020 if f["doc"] == doc]
                      for doc in sorted({f["doc"] for f in z2020})},
                  "note": "2025年版自2025-10-01收载品种条件性废止2020年版——"
                          "仍引用件已入僵尸发现清单，不裁决其是否违规；"
                          "2020年版正文入库后逐件附引称锚（item 178）"}

    stats = {
        "as_of": as_of, "item": 149,
        "guideline_docs": len(gl),
        "version_status": dict(status_counts),
        "superseded_docs": 0,
        "relations": dict(rid_n),
        "unknown": {
            "predecessor_external": rid_n["predecessor_unknown"],
            "issuance_notice_target_unresolved": notice_target_unknown,
            "edition_predecessor": rid_n["edition_predecessor_unknown"],
        },
        "zombie_findings": {"by_severity": dict(sev_counts),
                            "by_family": dict(fam_counts), "total": n},
        "superseded_alerts": sup_alerts,
        "pharmacopoeia": {
            "editions_tracked": len(PHARMAPOEIA["editions"]),
            "supersessions": len(PHARMAPOEIA["supersessions"]),
            "gaps": PHARMAPOEIA["gaps"],
            "editions": PHARMAPOEIA["editions"],
        },
    }
    return doc_rows, relations, findings, stats


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=os.path.join(HERE, "..", "corpus", "drug-reg-lean"))
    ap.add_argument("--as-of", default="2026-12-16")
    ap.add_argument("--fresh", action="store_true")
    args = ap.parse_args()
    out_dir = os.path.join(args.corpus, "checks", "monitoring")
    os.makedirs(out_dir, exist_ok=True)
    doc_rows, relations, findings, stats = build(args.corpus, args.as_of)

    def dump(path, rows):
        with open(path, "w", encoding="utf-8") as f:
            for r in rows:
                f.write(json.dumps(r, ensure_ascii=False) + "\n")
        return {"sha256": hashlib.sha256(open(path, "rb").read()).hexdigest(),
                "bytes": os.path.getsize(path), "records": len(rows)}

    files = {
        "checks/monitoring/guideline-versions.jsonl":
            dump(os.path.join(out_dir, "guideline-versions.jsonl"),
                 doc_rows + relations),
        "checks/monitoring/zombie-references.jsonl":
            dump(os.path.join(out_dir, "zombie-references.jsonl"), findings),
    }
    stats_path = os.path.join(out_dir, "stats.json")
    with open(stats_path, "w", encoding="utf-8") as f:
        json.dump(stats, f, ensure_ascii=False, indent=1)
    files["checks/monitoring/stats.json"] = {
        "sha256": hashlib.sha256(open(stats_path, "rb").read()).hexdigest(),
        "bytes": os.path.getsize(stats_path)}
    stats["_files"] = files

    print("guideline-versions.jsonl: %d 行（doc %d + relation %d）" %
          (len(doc_rows) + len(relations), len(doc_rows), len(relations)))
    print("relations:", json.dumps(stats["relations"], ensure_ascii=False))
    print("version_status:", json.dumps(stats["version_status"], ensure_ascii=False))
    print("unknown:", json.dumps(stats["unknown"], ensure_ascii=False))
    print("zombie by_severity:", json.dumps(stats["zombie_findings"]["by_severity"],
                                            ensure_ascii=False),
          "by_family:", json.dumps(stats["zombie_findings"]["by_family"],
                                   ensure_ascii=False))
    print("superseded alerts:",
          json.dumps(stats["superseded_alerts"], ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())