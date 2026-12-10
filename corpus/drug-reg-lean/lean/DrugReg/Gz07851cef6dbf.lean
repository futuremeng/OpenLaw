
/-
  自动生成 by scripts/gen_lean_corpus.py v1 — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：gz-07851cef6dbf 《化妆品生产经营监督管理办法》（部门规章）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.Gz07851cef6dbf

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
def articleRows : List ArticleRow := [{ artId := "gz-07851cef6dbf#A001", articleNo := "第一条" }, { artId := "gz-07851cef6dbf#A002", articleNo := "第二条" }, { artId := "gz-07851cef6dbf#A003", articleNo := "第三条" }, { artId := "gz-07851cef6dbf#A004", articleNo := "第四条" }, { artId := "gz-07851cef6dbf#A005", articleNo := "第五条" }, { artId := "gz-07851cef6dbf#A006", articleNo := "第六条" }, { artId := "gz-07851cef6dbf#A007", articleNo := "第七条" }, { artId := "gz-07851cef6dbf#A008", articleNo := "第八条" }, { artId := "gz-07851cef6dbf#A009", articleNo := "第九条" }, { artId := "gz-07851cef6dbf#A010", articleNo := "第十条" }, { artId := "gz-07851cef6dbf#A011", articleNo := "第十一条" }, { artId := "gz-07851cef6dbf#A012", articleNo := "第十二条" }, { artId := "gz-07851cef6dbf#A013", articleNo := "第十三条" }, { artId := "gz-07851cef6dbf#A014", articleNo := "第十四条" }, { artId := "gz-07851cef6dbf#A015", articleNo := "第十五条" }, { artId := "gz-07851cef6dbf#A016", articleNo := "第十六条" }, { artId := "gz-07851cef6dbf#A017", articleNo := "第十七条" }, { artId := "gz-07851cef6dbf#A018", articleNo := "第十八条" }, { artId := "gz-07851cef6dbf#A019", articleNo := "第十九条" }, { artId := "gz-07851cef6dbf#A020", articleNo := "第二十条" }, { artId := "gz-07851cef6dbf#A021", articleNo := "第二十一条" }, { artId := "gz-07851cef6dbf#A022", articleNo := "第二十二条" }, { artId := "gz-07851cef6dbf#A023", articleNo := "第二十三条" }, { artId := "gz-07851cef6dbf#A024", articleNo := "第二十四条" }, { artId := "gz-07851cef6dbf#A025", articleNo := "第二十五条" }, { artId := "gz-07851cef6dbf#A026", articleNo := "第二十六条" }, { artId := "gz-07851cef6dbf#A027", articleNo := "第二十七条" }, { artId := "gz-07851cef6dbf#A028", articleNo := "第二十八条" }, { artId := "gz-07851cef6dbf#A029", articleNo := "第二十九条" }, { artId := "gz-07851cef6dbf#A030", articleNo := "第三十条" }, { artId := "gz-07851cef6dbf#A031", articleNo := "第三十一条" }, { artId := "gz-07851cef6dbf#A032", articleNo := "第三十二条" }, { artId := "gz-07851cef6dbf#A033", articleNo := "第三十三条" }, { artId := "gz-07851cef6dbf#A034", articleNo := "第三十四条" }, { artId := "gz-07851cef6dbf#A035", articleNo := "第三十五条" }, { artId := "gz-07851cef6dbf#A036", articleNo := "第三十六条" }, { artId := "gz-07851cef6dbf#A037", articleNo := "第三十七条" }, { artId := "gz-07851cef6dbf#A038", articleNo := "第三十八条" }, { artId := "gz-07851cef6dbf#A039", articleNo := "第三十九条" }, { artId := "gz-07851cef6dbf#A040", articleNo := "第四十条" }, { artId := "gz-07851cef6dbf#A041", articleNo := "第四十一条" }, { artId := "gz-07851cef6dbf#A042", articleNo := "第四十二条" }, { artId := "gz-07851cef6dbf#A043", articleNo := "第四十三条" }, { artId := "gz-07851cef6dbf#A044", articleNo := "第四十四条" }, { artId := "gz-07851cef6dbf#A045", articleNo := "第四十五条" }, { artId := "gz-07851cef6dbf#A046", articleNo := "第四十六条" }, { artId := "gz-07851cef6dbf#A047", articleNo := "第四十七条" }, { artId := "gz-07851cef6dbf#A048", articleNo := "第四十八条" }, { artId := "gz-07851cef6dbf#A049", articleNo := "第四十九条" }, { artId := "gz-07851cef6dbf#A050", articleNo := "第五十条" }, { artId := "gz-07851cef6dbf#A051", articleNo := "第五十一条" }, { artId := "gz-07851cef6dbf#A052", articleNo := "第五十二条" }, { artId := "gz-07851cef6dbf#A053", articleNo := "第五十三条" }, { artId := "gz-07851cef6dbf#A054", articleNo := "第五十四条" }, { artId := "gz-07851cef6dbf#A055", articleNo := "第五十五条" }, { artId := "gz-07851cef6dbf#A056", articleNo := "第五十六条" }, { artId := "gz-07851cef6dbf#A057", articleNo := "第五十七条" }, { artId := "gz-07851cef6dbf#A058", articleNo := "第五十八条" }, { artId := "gz-07851cef6dbf#A059", articleNo := "第五十九条" }, { artId := "gz-07851cef6dbf#A060", articleNo := "第六十条" }, { artId := "gz-07851cef6dbf#A061", articleNo := "第六十一条" }, { artId := "gz-07851cef6dbf#A062", articleNo := "第六十二条" }, { artId := "gz-07851cef6dbf#A063", articleNo := "第六十三条" }, { artId := "gz-07851cef6dbf#A064", articleNo := "第六十四条" }, { artId := "gz-07851cef6dbf#A065", articleNo := "第六十五条" }, { artId := "gz-07851cef6dbf#A066", articleNo := "第六十六条" }]

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条"]

/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
def table_Gz07851cef6dbf : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条"]
def table_Hzstl2020 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条"]
def tableOf : String → Option (Array String)
  | "gz-07851cef6dbf" => some ownTable
  | "hzstl-2020" => some table_Hzstl2020
  | _ => none

structure InternalRefCtor where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String

/-- 语料内引用（target_doc 非空的全部 855 中之 14 处）。-/
def internalRefs : List InternalRef := [{ sourceArt := "gz-07851cef6dbf#A010", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第九条", targetPos := some 8, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A018", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十条", targetPos := some 9, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A018", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十二条", targetPos := some 11, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A022", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第九条", targetPos := some 8, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A037", sourceDoc := "gz-07851cef6dbf", targetDoc := "hzstl-2020", targetNo := "第六十一条", targetPos := some 60, origin := "resolved-alias" }, { sourceArt := "gz-07851cef6dbf#A053", sourceDoc := "gz-07851cef6dbf", targetDoc := "hzstl-2020", targetNo := "第四十四条", targetPos := some 43, origin := "resolved-alias" }, { sourceArt := "gz-07851cef6dbf#A053", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第三十三条", targetPos := some 32, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A058", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十七条", targetPos := some 16, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A058", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十八条", targetPos := some 17, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A058", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十九条", targetPos := some 18, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A058", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第十九条", targetPos := some 18, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A059", sourceDoc := "gz-07851cef6dbf", targetDoc := "hzstl-2020", targetNo := "第六十条", targetPos := some 59, origin := "resolved-alias" }, { sourceArt := "gz-07851cef6dbf#A060", sourceDoc := "gz-07851cef6dbf", targetDoc := "gz-07851cef6dbf", targetNo := "第四十二条", targetPos := some 41, origin := "intra-resolved" }, { sourceArt := "gz-07851cef6dbf#A064", sourceDoc := "gz-07851cef6dbf", targetDoc := "hzstl-2020", targetNo := "第六十条", targetPos := some 59, origin := "resolved-alias" }]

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

def internalFaultsDeclared : List Fault := []

def faultEq (x y : Fault) : Bool :=
  x.source == y.source && x.target == y.target && x.tag == y.tag

def sameFaults (a b : List Fault) : Bool :=
  match a, b with
  | [], [] => true
  | x :: xs, y :: ys => faultEq x y && sameFaults xs ys
  | _, _ => false

theorem danglingInternal : sameFaults internalFaultsComputed internalFaultsDeclared = true := by decide

/-- 语料外参照（target_doc 为空的全部 0 处）。-/
def externalRefs : List ExternalRef := []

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

def externalIndexDeclared : List PendingEntry := []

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
