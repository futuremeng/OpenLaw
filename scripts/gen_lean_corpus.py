#!/usr/bin/env python3
"""gen_lean_corpus.py — 阶段三 3-1：位置式引用证明的语料→Lean 生成器。

消费 corpus/drug-reg-lean/{documents,articles,xrefs}.jsonl，为 72 件各生成一个
自包含 Lean 模块（corpus/drug-reg-lean/lean/DrugReg/<Mod>.lean），每件三定理
（danglingInternal / externalIndex / designationsUnique）全部 `by decide` 可证，
无 sorry、无自定义 axiom。位置式技巧（lean-canadian-law）：引用携带目标在目标
条序表中的下标，内核只做一次查表 + 一次串比较；悬空引用附带兜底扫描核检
（仅 24 处声明悬空走扫描，防生成器把可解析引用藏成悬空）。

生成器口径（人工抽样兜底，见 docs/phase3-design.md §1/§2.3）：
- 条号规范化：「第第X条条」→「第X条」、「第X条条」→「第X条」
  （提取壳伪影，raw 原文忠实照录于 xrefs.jsonl，语料文件不动）；
- 法规名规范化：去换行/空格伪影（'药\\n品管理法' → '药品管理法'）；
- 目标位置：取目标条序表中**首个**命中下标（合并文重复条号的确定性口径）；
- 外部参照只嵌被引条目（体积控制，jp-law-lean 技巧）；
- 故障标签（闭规则，内核可复核）：
    E001 = 版本错位：source_doc=ypstl-2002 ∧ target_doc=ypfl-2019（2002 条例
           按 2001 法编号行文，2019 修法重排号；句法可解析但语义错位）；
    S001 = 裁量表/裸引用悬空（intra-dangling 与 resolved 悬空）；
    S002 = 本法归属失败（unresolved-thislaw，语料内悬空或外部待采两路）；
    S004 = 外部待采（语料外法规，进待采索引）。

用法：python3 scripts/gen_lean_corpus.py [--corpus corpus/drug-reg-lean]
产物：lean/lean-toolchain、lean/lakefile.lean、lean/DrugReg.lean、
      lean/DrugReg/*.lean ×72；stdout 打印 fault 统计（门禁第六段/回归门用）。
"""
import json
import os
import re
import sys
import argparse
import collections
import datetime

GENERATOR_VERSION = "1"
LEAN_TOOLCHAIN = "leanprover/lean4:v4.36.0"

# 悬空/待采的标签规则（与 Lean 侧 faultTag/pendingTag 闭规则同构）
DANGLING_TAG = {"intra-dangling": "S001", "resolved": "S001"}
DANGLING_TAG_DEFAULT = "S002"
PENDING_TAG_UNRESOLVED = "S002"
PENDING_TAG_DEFAULT = "S004"

WS_CHARS = re.compile(r"[\s\u00a0]+")


def canon_article_no(n):
    """第第X条条→第X条；第X条条→第X条。其余照录。"""
    if not n:
        return n
    if n.startswith("第") and n.endswith("条条"):
        return n[1:-1] if n.startswith("第第") else n[:-1]
    return n


def canon_title(t):
    """去换行/空格伪影。None 透传。"""
    if t is None:
        return None
    return WS_CHARS.sub("", t)


def mod_name(doc_id):
    s = doc_id.replace("-", "")
    if not s or not s[0].isalpha():
        raise ValueError("doc_id 无法作 Lean 模块名: %r" % doc_id)
    return s[0].upper() + s[1:]


def lean_str(s):
    """Lean 字符串字面量（本语料无引号/反斜杠，防御性转义）。"""
    return '"' + s.replace("\\", "\\\\").replace('"', '\\"') + '"'


def lean_array(entries, elem_ty, comment=""):
    body = ", ".join(lean_str(e) if elem_ty == "String" else e for e in entries)
    return "#[%s]" % body


# ---------------------------------------------------------------- Lean 框架

FRAMEWORK = r"""
/-
  自动生成 by scripts/gen_lean_corpus.py v%(genver)s — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：%(doc_id)s 《%(title)s》（%(level)s）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.%(mod)s

/- decide 内核归约限额：合并文前缀计数 O(n²)、长清单递归同构比较需高限额。-/
set_option maxRecDepth 100000
set_option maxHeartbeats 4000000

structure ArticleRow where
  artId : String
  articleNo : String
  deriving DecidableEq, Repr

structure InternalRef where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String
  deriving DecidableEq, Repr

structure Fault where
  source : String
  target : String
  tag : String
  deriving DecidableEq, Repr

structure ExternalRef where
  sourceArt : String
  sourceDoc : String
  titleCanon : String
  targetNo : String
  origin : String
  deriving DecidableEq, Repr

structure PendingEntry where
  title : String
  articleNo : String
  tag : String
  deriving DecidableEq, Repr

/-- 本文档条序表（位置式基盘）。顺序 = articles.jsonl order；空串 = 节结构无条号。-/
def articleRows : List ArticleRow := %(rows)s

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := %(own_table)s
"""

# 被引文档条序表 + tableOf 分发
TABLE_DEFS = r"""
/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
%(tables)s
def tableOf : String → Option (Array String)
%(cases)s  | _ => none
"""

INTERNAL_FRAMEWORK = r"""
structure InternalRefCtor where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String

/-- 语料内引用（target_doc 非空的全部 855 中之 %(n_internal)d 处）。-/
def internalRefs : List InternalRef := %(internal_refs)s

/-- E001 闭规则：2002 条例按 2001 法编号行文，指向 2019 法的引用语义错位。-/
def versionAligned (r : InternalRef) : Bool :=
  r.sourceDoc == "ypstl-2002" && r.targetDoc == "ypfl-2019"

/-- 位置式核检：some p → 查表命中且与声明一致；none → 兜底扫描确认表中无此条号。-/
def resolves (r : InternalRef) : Bool :=
  match r.targetPos with
  | some p =>
    match tableOf r.targetDoc with
    | some t =>
      match t[p]? with
      | some s => s == r.targetNo
      | none => false
    | none => false
  | none =>
    match tableOf r.targetDoc with
    | some t =>
      -- 兜底核检：表确无此条号才承认悬空（resolves=false）；若表中实有
      -- （生成器误判悬空），按已解析计，偏离由回归门对基线的计数差抓住。
      t.toList.any fun x => x == r.targetNo
    | none => false

def dangling (r : InternalRef) : Bool := !resolves r

def faultTag (r : InternalRef) : String :=
  if versionAligned r then "E001"
  else
    match r.origin with
    | "intra-dangling" => "S001"
    | "resolved" => "S001"
    | _ => "S002"

def mkFault (r : InternalRef) : Fault :=
  { source := r.sourceArt, target := r.targetNo, tag := faultTag r }

def isFault (r : InternalRef) : Bool := dangling r || versionAligned r

def internalFaultsComputed : List Fault :=
  internalRefs.filterMap fun r => if isFault r then some (mkFault r) else none

def internalFaultsDeclared : List Fault := %(internal_faults)s

def faultEq (x y : Fault) : Bool :=
  x.source == y.source && x.target == y.target && x.tag == y.tag

def sameFaults (a b : List Fault) : Bool :=
  match a, b with
  | [], [] => true
  | x :: xs, y :: ys => faultEq x y && sameFaults xs ys
  | _, _ => false

theorem danglingInternal : sameFaults internalFaultsComputed internalFaultsDeclared = true := by decide
"""

EXTERNAL_FRAMEWORK = r"""
/-- 语料外参照（target_doc 为空的全部 %(n_external)d 处）。-/
def externalRefs : List ExternalRef := %(external_refs)s

def pendingTag (r : ExternalRef) : String :=
  if r.origin == "unresolved-thislaw" then "S002" else "S004"

def mkPending (r : ExternalRef) : PendingEntry :=
  { title := r.titleCanon, articleNo := r.targetNo, tag := pendingTag r }

/-- 待采索引：由参照归并（同目标首现保留），只嵌被引条目。-/
def externalComputedAux : List ExternalRef → List PendingEntry → List PendingEntry
  | [], acc => acc.reverse
  | r :: rs, acc =>
    let e := mkPending r
    if acc.any fun x =>
        x.title == e.title && x.articleNo == e.articleNo && x.tag == e.tag
    then externalComputedAux rs acc
    else externalComputedAux rs (e :: acc)

def externalComputed : List PendingEntry := externalComputedAux externalRefs []

def externalIndexDeclared : List PendingEntry := %(external_index)s

def pendingEq (x y : PendingEntry) : Bool :=
  x.title == y.title && x.articleNo == y.articleNo && x.tag == y.tag

def samePending (a b : List PendingEntry) : Bool :=
  match a, b with
  | [], [] => true
  | x :: xs, y :: ys => pendingEq x y && samePending xs ys
  | _, _ => false

/-- 规范化卫生核检：法规名无换行/空格残留；条号无「第第…条条」提取壳。-/
def endsWithTiaoTiao (s : String) : Bool :=
  let n := s.toList.length
  n >= 2 &&
  (s.toList.drop (n - 2)).head? == some '条' &&
  (s.toList.drop (n - 1)).head? == some '条'

def canonHygiene (r : ExternalRef) : Bool :=
  r.titleCanon.toList.all fun c => c != '\n' && c != '\r' && c != ' ' &&
  !(r.targetNo.toList.length >= 2 && r.targetNo.toList.head? == some '第' &&
    endsWithTiaoTiao r.targetNo)

theorem externalIndex :
    externalRefs.all canonHygiene &&
    samePending externalComputed externalIndexDeclared = true := by decide
"""

UNIQUE_FRAMEWORK = r"""
/-- 前缀同条号计数（合并文口径：首次出现免检，再次出现必须带 .数字 后缀，
    与 check_drug_corpus.py 门禁 third 段同构，内核独立复核）。-/
def prefixCount (rows : List ArticleRow) (r : ArticleRow) : Nat :=
  go rows true
where
  go : List ArticleRow → Bool → Nat
  | [], _ => 0
  | x :: rs, passed =>
    let hit := x.articleNo == r.articleNo && x.artId != r.artId && r.articleNo != ""
    (if passed && hit then 1 else 0) + go rs (passed && x.artId != r.artId)

def isDigitChar (c : Char) : Bool :=
  c == '0' || c == '1' || c == '2' || c == '3' || c == '4' ||
  c == '5' || c == '6' || c == '7' || c == '8' || c == '9'

def hasMergeSuffix (s : String) : Bool :=
  match s.toList.reverse with
  | [] => false
  | last :: rest =>
    if isDigitChar last then
      match rest.head? with
      | some '.' => true
      | _ => false
    else false

def dupManaged : Bool :=
  articleRows.all fun r =>
    r.articleNo == "" || prefixCount articleRows r == 0 || hasMergeSuffix r.artId

theorem designationsUnique : dupManaged = true := by decide
"""

ROOT_HEADER = """/-
  DrugReg.lean — 自动生成 by scripts/gen_lean_corpus.py v%(genver)s — 勿手改。
  72 件 × 3 定理（danglingInternal / externalIndex / designationsUnique），
  全部 by decide，无 sorry、无自定义 axiom。
-/
"""


def gen_module(doc, arts, refs, table_docs, out_dir):
    mod = mod_name(doc["doc_id"])
    rows = ", ".join(
        "{ artId := %s, articleNo := %s }"
        % (lean_str(a["art_id"]), lean_str(a.get("article_no") or ""))
        for a in arts
    )
    own_table = ", ".join(lean_str(a.get("article_no") or "") for a in arts)
    src = FRAMEWORK % dict(
        genver=GENERATOR_VERSION, mod=mod, doc_id=doc["doc_id"],
        title=doc["title"], level=doc["level"], rows=("[%s]" % rows) if rows else "[]",
        own_table=("#[%s]" % own_table) if own_table else "#[]",
    )

    # 被引文档条序表（含本文档自身）
    tables, cases = [], []
    for tid in sorted(table_docs):
        tmod = mod_name(tid)
        nums = [a.get("article_no") or "" for a in table_docs[tid]]
        fname = "table_%s" % tmod
        tables.append("def %s : Array String := #[%s]"
                      % (fname, ", ".join(lean_str(n) for n in nums)))
        if tid == doc["doc_id"]:
            # 自身表已有 ownTable；tableOf 指向同一数据
            cases.append('  | %s => some ownTable\n' % lean_str(tid))
        else:
            cases.append('  | %s => some %s\n' % (lean_str(tid), fname))
    src += TABLE_DEFS % dict(tables="\n".join(tables), cases="".join(cases))

    internal = [x for x in refs if x["target_doc"] is not None]
    external = [x for x in refs if x["target_doc"] is None]

    irefs = []
    ifaults = []
    tagcount = collections.Counter()
    for x in internal:
        nn = canon_article_no(x["target_article_no"])
        td = x["target_doc"]
        tnums = [a.get("article_no") or "" for a in table_docs[td]]
        pos = None
        for i, v in enumerate(tnums):
            if v == nn:
                pos = i
                break
        exists = pos is not None
        if not exists or (x["source_doc"] == "ypstl-2002" and td == "ypfl-2019"):
            tag = ("E001" if (x["source_doc"] == "ypstl-2002" and td == "ypfl-2019")
                   else DANGLING_TAG.get(x["status"], DANGLING_TAG_DEFAULT))
            ifaults.append("{ source := %s, target := %s, tag := %s }"
                           % (lean_str(x["source_art"]), lean_str(nn), lean_str(tag)))
            tagcount[tag] += 1
        irefs.append(
            "{ sourceArt := %s, sourceDoc := %s, targetDoc := %s, targetNo := %s,"
            " targetPos := %s, origin := %s }"
            % (lean_str(x["source_art"]), lean_str(x["source_doc"]), lean_str(td),
               lean_str(nn), "some %d" % pos if pos is not None else "none",
               lean_str(x["status"])))
    src += INTERNAL_FRAMEWORK % dict(
        n_internal=len(internal),
        internal_refs=("[%s]" % ", ".join(irefs)) if irefs else "[]",
        internal_faults=("[%s]" % ", ".join(ifaults)) if ifaults else "[]",
    )

    erefs, eindex, seen = [], [], set()
    etagcount = collections.Counter()
    for x in external:
        tc = canon_title(x["target_title"]) or ""
        nn = canon_article_no(x["target_article_no"])
        tag = (PENDING_TAG_UNRESOLVED if x["status"] == "unresolved-thislaw"
               else PENDING_TAG_DEFAULT)
        key = (tc, nn, tag)
        if key not in seen:
            seen.add(key)
            eindex.append("{ title := %s, articleNo := %s, tag := %s }"
                          % (lean_str(tc), lean_str(nn), lean_str(tag)))
        erefs.append(
            "{ sourceArt := %s, sourceDoc := %s, titleCanon := %s, targetNo := %s,"
            " origin := %s }"
            % (lean_str(x["source_art"]), lean_str(x["source_doc"]), lean_str(tc),
               lean_str(nn), lean_str(x["status"])))
    src += EXTERNAL_FRAMEWORK % dict(
        n_external=len(external),
        external_refs=("[%s]" % ", ".join(erefs)) if erefs else "[]",
        external_index=("[%s]" % ", ".join(eindex)) if eindex else "[]",
    )
    for e in eindex:
        etagcount[re.search(r'tag := "(\w+)"', e).group(1)] += 0  # 统计走下面
    # 标签统计按参照计
    for x in external:
        etagcount[(PENDING_TAG_UNRESOLVED if x["status"] == "unresolved-thislaw"
                   else PENDING_TAG_DEFAULT)] += 1

    src += UNIQUE_FRAMEWORK

    path = os.path.join(out_dir, "DrugReg", "%s.lean" % mod)
    with open(path, "w", encoding="utf-8") as f:
        f.write(src)
    return dict(mod=mod, tagcount=tagcount, etagcount=etagcount,
                n_internal=len(internal), n_external=len(external),
                n_index=len(eindex))


def compute_stats(docs, per_doc, refs):
    """回归门同源统计（与 gen_module 写盘路径的计数同规则，main 里互验）。"""
    tagcount, etagcount = collections.Counter(), collections.Counter()
    internal = external = index = 0
    seen = set()
    for x in refs:
        nn = canon_article_no(x["target_article_no"])
        td = x["target_doc"]
        if td is not None:
            internal += 1
            tnums = [a.get("article_no") or "" for a in per_doc.get(td, [])]
            exists = nn in tnums
            valign = x["source_doc"] == "ypstl-2002" and td == "ypfl-2019"
            if not exists or valign:
                tag = "E001" if valign else DANGLING_TAG.get(x["status"], DANGLING_TAG_DEFAULT)
                tagcount[tag] += 1
        else:
            external += 1
            tag = (PENDING_TAG_UNRESOLVED if x["status"] == "unresolved-thislaw"
                   else PENDING_TAG_DEFAULT)
            etagcount[tag] += 1
            key = (canon_title(x["target_title"]) or "", nn, tag)
            if key not in seen:
                seen.add(key)
                index += 1
    return {
        "shards": len(docs),
        "refs": {"internal": internal, "external": external, "total": internal + external},
        "pending_index_entries": index,
        "faults": dict(sorted(tagcount.items())),
        "pending": dict(sorted(etagcount.items())),
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--corpus", default=os.path.join(
        os.path.dirname(__file__), "..", "corpus", "drug-reg-lean"))
    ap.add_argument("--check-only", action="store_true",
                    help="只重算 fault 统计（回归门），不写 Lean 文件")
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = [json.loads(l) for l in open(os.path.join(C, "documents.jsonl"), encoding="utf-8")]
    arts = [json.loads(l) for l in open(os.path.join(C, "articles.jsonl"), encoding="utf-8")]
    refs = [json.loads(l) for l in open(os.path.join(C, "xrefs.jsonl"), encoding="utf-8")]

    per_doc = collections.defaultdict(list)
    for a in arts:
        per_doc[a["doc_id"]].append(a)
    for lst in per_doc.values():
        lst.sort(key=lambda a: a["order"])
    doc_by_id = {d["doc_id"]: d for d in docs}

    # 模块名唯一性
    mods = {}
    for d in docs:
        m = mod_name(d["doc_id"])
        if m in mods:
            sys.exit("FAIL 模块名冲突：%s / %s → %s" % (mods[m], d["doc_id"], m))
        mods[m] = d["doc_id"]

    tagcount = collections.Counter()
    etagcount = collections.Counter()
    totals = dict(internal=0, external=0, index=0)

    stats_core = compute_stats(docs, per_doc, refs)

    if not args.check_only:
        lean_dir = os.path.join(C, "lean")
        os.makedirs(os.path.join(lean_dir, "DrugReg"), exist_ok=True)
        with open(os.path.join(lean_dir, "lean-toolchain"), "w") as f:
            f.write(LEAN_TOOLCHAIN + "\n")
        with open(os.path.join(lean_dir, "lakefile.lean"), "w", encoding="utf-8") as f:
            f.write("""import Lake
open Lake DSL

package «drugRegLean» where
  leanOptions := #[⟨`autoImplicit, false⟩]

@[default_target]
lean_lib «DrugReg» where
  srcDir := "."
""")
        root = [ROOT_HEADER % dict(genver=GENERATOR_VERSION)]
        for d in docs:
            m = mod_name(d["doc_id"])
            refs_here = [x for x in refs if x["source_doc"] == d["doc_id"]]
            # 本模块被引的语料内文档（含自身）
            table_ids = {x["target_doc"] for x in refs_here if x["target_doc"] is not None}
            table_ids.add(d["doc_id"])
            table_docs = {tid: per_doc[tid] for tid in table_ids}
            stats = gen_module(d, per_doc[d["doc_id"]], refs_here, table_docs, lean_dir)
            # 写盘路径与统计路径互验（同规则双实现）
            assert stats["n_internal"] + stats["n_external"] == len(refs_here), "引用计数不自洽"
            tagcount.update(stats["tagcount"])
            etagcount.update(stats["etagcount"])
            totals["internal"] += stats["n_internal"]
            totals["external"] += stats["n_external"]
            totals["index"] += stats["n_index"]
            root.append("import DrugReg.%s\n" % m)
        with open(os.path.join(lean_dir, "DrugReg.lean"), "w", encoding="utf-8") as f:
            f.write("".join(root))

    # 统计（回归门基线同源）：两条路径（compute_stats / gen_module 累计）必须一致
    out = {
        "generator_version": GENERATOR_VERSION,
        "generated_at": datetime.datetime.now(datetime.timezone.utc)
                        .strftime("%Y-%m-%dT%H:%M:%SZ"),
        "shards": stats_core["shards"],
        "theorems_per_shard": 3,
        "refs": stats_core["refs"],
        "pending_index_entries": stats_core["pending_index_entries"],
        "faults": stats_core["faults"],
        "pending": stats_core["pending"],
    }
    if not args.check_only:
        if totals["internal"] != out["refs"]["internal"] or \
                totals["external"] != out["refs"]["external"] or \
                dict(tagcount) != out["faults"] or dict(etagcount) != out["pending"]:
            print(json.dumps(dict(gen_module_path=dict(
                faults=dict(tagcount), pending=dict(etagcount), index=totals["index"]),
                compute_stats_path=out), ensure_ascii=False, indent=1))
            sys.exit("FAIL 写盘路径与统计路径计数不一致")
    print(json.dumps(out, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    sys.exit(main())