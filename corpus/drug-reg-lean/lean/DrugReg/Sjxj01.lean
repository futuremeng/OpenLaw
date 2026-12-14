
/-
  自动生成 by scripts/gen_lean_corpus.py v1 — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：sj-xj-01 《新药监规〔2023〕4号 关于印发《新疆维吾尔自治区药品监督管理局行政处罚裁量权适用规定》《新疆维吾尔自治区药品监督管理局药品行政处罚自由裁量权基准》的通知》（省级文件）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.Sjxj01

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
def articleRows : List ArticleRow := [{ artId := "sj-xj-01#A001", articleNo := "第一条" }, { artId := "sj-xj-01#A002", articleNo := "第二条" }, { artId := "sj-xj-01#A003", articleNo := "第三条" }, { artId := "sj-xj-01#A004", articleNo := "第四条" }, { artId := "sj-xj-01#A005", articleNo := "第五条" }, { artId := "sj-xj-01#A006", articleNo := "第六条" }, { artId := "sj-xj-01#A007", articleNo := "第七条" }, { artId := "sj-xj-01#A008", articleNo := "第八条" }, { artId := "sj-xj-01#A009", articleNo := "第九条" }, { artId := "sj-xj-01#A010", articleNo := "第十条" }, { artId := "sj-xj-01#A011", articleNo := "第十一条" }, { artId := "sj-xj-01#A012", articleNo := "第十二条" }, { artId := "sj-xj-01#A013", articleNo := "第十三条" }, { artId := "sj-xj-01#A014", articleNo := "第十四条" }, { artId := "sj-xj-01#A015", articleNo := "第十五条" }, { artId := "sj-xj-01#A016", articleNo := "第十六条" }, { artId := "sj-xj-01#A017", articleNo := "第十七条" }, { artId := "sj-xj-01#A018", articleNo := "第十八条" }, { artId := "sj-xj-01#A019", articleNo := "第十九条" }, { artId := "sj-xj-01#A020", articleNo := "第二十条" }, { artId := "sj-xj-01#A021", articleNo := "第二十一条" }, { artId := "sj-xj-01#A022", articleNo := "第二十二条" }, { artId := "sj-xj-01#A023", articleNo := "第二十三条" }, { artId := "sj-xj-01#A024", articleNo := "第二十四条" }, { artId := "sj-xj-01#A025", articleNo := "第二十五条" }, { artId := "sj-xj-01#A026", articleNo := "第二十六条" }, { artId := "sj-xj-01#A027", articleNo := "第二十七条" }, { artId := "sj-xj-01#A028", articleNo := "第二十八条" }, { artId := "sj-xj-01#A029", articleNo := "第二十九条" }, { artId := "sj-xj-01#A030", articleNo := "第三十条" }, { artId := "sj-xj-01#A031", articleNo := "第三十一条" }, { artId := "sj-xj-01#A118", articleNo := "第一百一十八条" }, { artId := "sj-xj-01#A118.2", articleNo := "第一百一十八条" }]

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第一百一十八条", "第一百一十八条"]

/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
def table_Bcfl19 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条"]
def table_Gz1528e392f540 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条"]
def table_Gz64f22ae9da48 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条"]
def table_Hzstl2020 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条"]
def table_Jlqx2024 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条"]
def table_Sjxj01 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第一百一十八条", "第一百一十八条"]
def table_Tzydc222 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条"]
def table_Tzydc223 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条"]
def tableOf : String → Option (Array String)
  | "bcfl-19" => some table_Bcfl19
  | "gz-1528e392f540" => some table_Gz1528e392f540
  | "gz-64f22ae9da48" => some table_Gz64f22ae9da48
  | "hzstl-2020" => some table_Hzstl2020
  | "jlqx-2024" => some table_Jlqx2024
  | "sj-xj-01" => some ownTable
  | "tz-ydc-222" => some table_Tzydc222
  | "tz-ydc-223" => some table_Tzydc223
  | _ => none

structure InternalRefCtor where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String

/-- 语料内引用（target_doc 非空的全部 855 中之 45 处）。-/
def internalRefs : List InternalRef := [{ sourceArt := "sj-xj-01#A018", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百三十七条", targetPos := some 136, origin := "resolved" }, { sourceArt := "sj-xj-01#A018", sourceDoc := "sj-xj-01", targetDoc := "sj-xj-01", targetNo := "第十三条", targetPos := some 12, origin := "intra-resolved" }, { sourceArt := "sj-xj-01#A019", sourceDoc := "sj-xj-01", targetDoc := "sj-xj-01", targetNo := "第十四条", targetPos := some 13, origin := "intra-resolved" }, { sourceArt := "sj-xj-01#A019", sourceDoc := "sj-xj-01", targetDoc := "sj-xj-01", targetNo := "第十八条", targetPos := some 17, origin := "intra-resolved" }, { sourceArt := "sj-xj-01#A021", sourceDoc := "sj-xj-01", targetDoc := "jlqx-2024", targetNo := "第六十六条", targetPos := some 65, origin := "resolved" }, { sourceArt := "sj-xj-01#A021", sourceDoc := "sj-xj-01", targetDoc := "hzstl-2020", targetNo := "第六十八条", targetPos := some 67, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A031", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百一十五条", targetPos := some 114, origin := "resolved" }, { sourceArt := "sj-xj-01#A031", sourceDoc := "sj-xj-01", targetDoc := "gz-1528e392f540", targetNo := "第六十八条", targetPos := some 67, origin := "resolved" }, { sourceArt := "sj-xj-01#A031", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百一十六条", targetPos := some 115, origin := "resolved" }, { sourceArt := "sj-xj-01#A118", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百一十七条", targetPos := some 116, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十四条", targetPos := some 123, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十二条", targetPos := some 81, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十五条", targetPos := some 84, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第二十八条", targetPos := some 27, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第三十三条", targetPos := some 32, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百一十七条", targetPos := some 116, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百一十八条", targetPos := some 117, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十四条", targetPos := some 123, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十条", targetPos := some 119, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十二条", targetPos := some 121, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十三条", targetPos := some 122, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第一百一十一条", targetPos := some 110, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十五条", targetPos := some 124, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第一百一十四条", targetPos := some 113, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十七条", targetPos := some 126, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十六条", targetPos := some 125, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第一百一十三条", targetPos := some 112, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-1528e392f540", targetNo := "第七十条", targetPos := some 69, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第一百一十五条", targetPos := some 114, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百二十九条", targetPos := some 128, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百三十一条", targetPos := some 130, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百三十三条", targetPos := some 132, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百三十四条", targetPos := some 133, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百三十五条", targetPos := some 134, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-222", targetNo := "第一百四十条", targetPos := some 139, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十条", targetPos := some 79, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十一条", targetPos := some 80, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十二条", targetPos := some 81, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十三条", targetPos := some 82, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十五条", targetPos := some 84, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "tz-ydc-223", targetNo := "第八十六条", targetPos := some 85, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "bcfl-19", targetNo := "第二十八条", targetPos := some 27, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "bcfl-19", targetNo := "第五十六条", targetPos := some 55, origin := "resolved-alias" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-64f22ae9da48", targetNo := "第一百一十六条", targetPos := some 115, origin := "resolved" }, { sourceArt := "sj-xj-01#A118.2", sourceDoc := "sj-xj-01", targetDoc := "gz-1528e392f540", targetNo := "第七十一条", targetPos := some 70, origin := "resolved" }]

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
