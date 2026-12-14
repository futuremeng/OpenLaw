
/-
  自动生成 by scripts/gen_lean_corpus.py v1 — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：gz-d612e0c0726f 《药品经营质量管理规范》（部门规章）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.Gzd612e0c0726f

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
def articleRows : List ArticleRow := [{ artId := "gz-d612e0c0726f#A001", articleNo := "第一条" }, { artId := "gz-d612e0c0726f#A002", articleNo := "第二条" }, { artId := "gz-d612e0c0726f#A003", articleNo := "第三条" }, { artId := "gz-d612e0c0726f#A004", articleNo := "第四条" }, { artId := "gz-d612e0c0726f#A005", articleNo := "第五条" }, { artId := "gz-d612e0c0726f#A006", articleNo := "第六条" }, { artId := "gz-d612e0c0726f#A007", articleNo := "第七条" }, { artId := "gz-d612e0c0726f#A008", articleNo := "第八条" }, { artId := "gz-d612e0c0726f#A009", articleNo := "第九条" }, { artId := "gz-d612e0c0726f#A010", articleNo := "第十条" }, { artId := "gz-d612e0c0726f#A011", articleNo := "第十一条" }, { artId := "gz-d612e0c0726f#A012", articleNo := "第十二条" }, { artId := "gz-d612e0c0726f#A013", articleNo := "第十三条" }, { artId := "gz-d612e0c0726f#A014", articleNo := "第十四条" }, { artId := "gz-d612e0c0726f#A015", articleNo := "第十五条" }, { artId := "gz-d612e0c0726f#A016", articleNo := "第十六条" }, { artId := "gz-d612e0c0726f#A017", articleNo := "第十七条" }, { artId := "gz-d612e0c0726f#A018", articleNo := "第十八条" }, { artId := "gz-d612e0c0726f#A019", articleNo := "第十九条" }, { artId := "gz-d612e0c0726f#A020", articleNo := "第二十条" }, { artId := "gz-d612e0c0726f#A021", articleNo := "第二十一条" }, { artId := "gz-d612e0c0726f#A022", articleNo := "第二十二条" }, { artId := "gz-d612e0c0726f#A023", articleNo := "第二十三条" }, { artId := "gz-d612e0c0726f#A024", articleNo := "第二十四条" }, { artId := "gz-d612e0c0726f#A025", articleNo := "第二十五条" }, { artId := "gz-d612e0c0726f#A026", articleNo := "第二十六条" }, { artId := "gz-d612e0c0726f#A027", articleNo := "第二十七条" }, { artId := "gz-d612e0c0726f#A028", articleNo := "第二十八条" }, { artId := "gz-d612e0c0726f#A029", articleNo := "第二十九条" }, { artId := "gz-d612e0c0726f#A030", articleNo := "第三十条" }, { artId := "gz-d612e0c0726f#A031", articleNo := "第三十一条" }, { artId := "gz-d612e0c0726f#A032", articleNo := "第三十二条" }, { artId := "gz-d612e0c0726f#A033", articleNo := "第三十三条" }, { artId := "gz-d612e0c0726f#A034", articleNo := "第三十四条" }, { artId := "gz-d612e0c0726f#A035", articleNo := "第三十五条" }, { artId := "gz-d612e0c0726f#A036", articleNo := "第三十六条" }, { artId := "gz-d612e0c0726f#A037", articleNo := "第三十七条" }, { artId := "gz-d612e0c0726f#A038", articleNo := "第三十八条" }, { artId := "gz-d612e0c0726f#A039", articleNo := "第三十九条" }, { artId := "gz-d612e0c0726f#A040", articleNo := "第四十条" }, { artId := "gz-d612e0c0726f#A041", articleNo := "第四十一条" }, { artId := "gz-d612e0c0726f#A042", articleNo := "第四十二条" }, { artId := "gz-d612e0c0726f#A043", articleNo := "第四十三条" }, { artId := "gz-d612e0c0726f#A044", articleNo := "第四十四条" }, { artId := "gz-d612e0c0726f#A045", articleNo := "第四十五条" }, { artId := "gz-d612e0c0726f#A046", articleNo := "第四十六条" }, { artId := "gz-d612e0c0726f#A047", articleNo := "第四十七条" }, { artId := "gz-d612e0c0726f#A048", articleNo := "第四十八条" }, { artId := "gz-d612e0c0726f#A049", articleNo := "第四十九条" }, { artId := "gz-d612e0c0726f#A050", articleNo := "第五十条" }, { artId := "gz-d612e0c0726f#A051", articleNo := "第五十一条" }, { artId := "gz-d612e0c0726f#A052", articleNo := "第五十二条" }, { artId := "gz-d612e0c0726f#A053", articleNo := "第五十三条" }, { artId := "gz-d612e0c0726f#A054", articleNo := "第五十四条" }, { artId := "gz-d612e0c0726f#A055", articleNo := "第五十五条" }, { artId := "gz-d612e0c0726f#A056", articleNo := "第五十六条" }, { artId := "gz-d612e0c0726f#A057", articleNo := "第五十七条" }, { artId := "gz-d612e0c0726f#A058", articleNo := "第五十八条" }, { artId := "gz-d612e0c0726f#A059", articleNo := "第五十九条" }, { artId := "gz-d612e0c0726f#A060", articleNo := "第六十条" }, { artId := "gz-d612e0c0726f#A061", articleNo := "第六十一条" }, { artId := "gz-d612e0c0726f#A062", articleNo := "第六十二条" }, { artId := "gz-d612e0c0726f#A063", articleNo := "第六十三条" }, { artId := "gz-d612e0c0726f#A064", articleNo := "第六十四条" }, { artId := "gz-d612e0c0726f#A065", articleNo := "第六十五条" }, { artId := "gz-d612e0c0726f#A066", articleNo := "第六十六条" }, { artId := "gz-d612e0c0726f#A067", articleNo := "第六十七条" }, { artId := "gz-d612e0c0726f#A068", articleNo := "第六十八条" }, { artId := "gz-d612e0c0726f#A069", articleNo := "第六十九条" }, { artId := "gz-d612e0c0726f#A070", articleNo := "第七十条" }, { artId := "gz-d612e0c0726f#A071", articleNo := "第七十一条" }, { artId := "gz-d612e0c0726f#A072", articleNo := "第七十二条" }, { artId := "gz-d612e0c0726f#A073", articleNo := "第七十三条" }, { artId := "gz-d612e0c0726f#A074", articleNo := "第七十四条" }, { artId := "gz-d612e0c0726f#A075", articleNo := "第七十五条" }, { artId := "gz-d612e0c0726f#A076", articleNo := "第七十六条" }, { artId := "gz-d612e0c0726f#A077", articleNo := "第七十七条" }, { artId := "gz-d612e0c0726f#A078", articleNo := "第七十八条" }, { artId := "gz-d612e0c0726f#A079", articleNo := "第七十九条" }, { artId := "gz-d612e0c0726f#A080", articleNo := "第八十条" }, { artId := "gz-d612e0c0726f#A081", articleNo := "第八十一条" }, { artId := "gz-d612e0c0726f#A082", articleNo := "第八十二条" }, { artId := "gz-d612e0c0726f#A083", articleNo := "第八十三条" }, { artId := "gz-d612e0c0726f#A084", articleNo := "第八十四条" }, { artId := "gz-d612e0c0726f#A085", articleNo := "第八十五条" }, { artId := "gz-d612e0c0726f#A086", articleNo := "第八十六条" }, { artId := "gz-d612e0c0726f#A087", articleNo := "第八十七条" }, { artId := "gz-d612e0c0726f#A088", articleNo := "第八十八条" }, { artId := "gz-d612e0c0726f#A089", articleNo := "第八十九条" }, { artId := "gz-d612e0c0726f#A090", articleNo := "第九十条" }, { artId := "gz-d612e0c0726f#A091", articleNo := "第九十一条" }, { artId := "gz-d612e0c0726f#A092", articleNo := "第九十二条" }, { artId := "gz-d612e0c0726f#A093", articleNo := "第九十三条" }, { artId := "gz-d612e0c0726f#A094", articleNo := "第九十四条" }, { artId := "gz-d612e0c0726f#A095", articleNo := "第九十五条" }, { artId := "gz-d612e0c0726f#A096", articleNo := "第九十六条" }, { artId := "gz-d612e0c0726f#A097", articleNo := "第九十七条" }, { artId := "gz-d612e0c0726f#A098", articleNo := "第九十八条" }, { artId := "gz-d612e0c0726f#A099", articleNo := "第九十九条" }, { artId := "gz-d612e0c0726f#A100", articleNo := "第一百条" }, { artId := "gz-d612e0c0726f#A101", articleNo := "第一百零一条" }, { artId := "gz-d612e0c0726f#A102", articleNo := "第一百零二条" }, { artId := "gz-d612e0c0726f#A103", articleNo := "第一百零三条" }, { artId := "gz-d612e0c0726f#A104", articleNo := "第一百零四条" }, { artId := "gz-d612e0c0726f#A105", articleNo := "第一百零五条" }, { artId := "gz-d612e0c0726f#A106", articleNo := "第一百零六条" }, { artId := "gz-d612e0c0726f#A107", articleNo := "第一百零七条" }, { artId := "gz-d612e0c0726f#A108", articleNo := "第一百零八条" }, { artId := "gz-d612e0c0726f#A109", articleNo := "第一百零九条" }, { artId := "gz-d612e0c0726f#A110", articleNo := "第一百一十条" }, { artId := "gz-d612e0c0726f#A111", articleNo := "第一百一十一条" }, { artId := "gz-d612e0c0726f#A112", articleNo := "第一百一十二条" }, { artId := "gz-d612e0c0726f#A113", articleNo := "第一百一十三条" }, { artId := "gz-d612e0c0726f#A114", articleNo := "第一百一十四条" }, { artId := "gz-d612e0c0726f#A115", articleNo := "第一百一十五条" }, { artId := "gz-d612e0c0726f#A116", articleNo := "第一百一十六条" }, { artId := "gz-d612e0c0726f#A117", articleNo := "第一百一十七条" }, { artId := "gz-d612e0c0726f#A118", articleNo := "第一百一十八条" }, { artId := "gz-d612e0c0726f#A119", articleNo := "第一百一十九条" }, { artId := "gz-d612e0c0726f#A120", articleNo := "第一百二十条" }, { artId := "gz-d612e0c0726f#A121", articleNo := "第一百二十一条" }, { artId := "gz-d612e0c0726f#A122", articleNo := "第一百二十二条" }, { artId := "gz-d612e0c0726f#A123", articleNo := "第一百二十三条" }, { artId := "gz-d612e0c0726f#A124", articleNo := "第一百二十四条" }, { artId := "gz-d612e0c0726f#A125", articleNo := "第一百二十五条" }, { artId := "gz-d612e0c0726f#A126", articleNo := "第一百二十六条" }, { artId := "gz-d612e0c0726f#A127", articleNo := "第一百二十七条" }, { artId := "gz-d612e0c0726f#A128", articleNo := "第一百二十八条" }, { artId := "gz-d612e0c0726f#A129", articleNo := "第一百二十九条" }, { artId := "gz-d612e0c0726f#A130", articleNo := "第一百三十条" }, { artId := "gz-d612e0c0726f#A131", articleNo := "第一百三十一条" }, { artId := "gz-d612e0c0726f#A132", articleNo := "第一百三十二条" }, { artId := "gz-d612e0c0726f#A133", articleNo := "第一百三十三条" }, { artId := "gz-d612e0c0726f#A134", articleNo := "第一百三十四条" }, { artId := "gz-d612e0c0726f#A135", articleNo := "第一百三十五条" }, { artId := "gz-d612e0c0726f#A136", articleNo := "第一百三十六条" }, { artId := "gz-d612e0c0726f#A137", articleNo := "第一百三十七条" }, { artId := "gz-d612e0c0726f#A138", articleNo := "第一百三十八条" }, { artId := "gz-d612e0c0726f#A139", articleNo := "第一百三十九条" }, { artId := "gz-d612e0c0726f#A140", articleNo := "第一百四十条" }, { artId := "gz-d612e0c0726f#A141", articleNo := "第一百四十一条" }, { artId := "gz-d612e0c0726f#A142", articleNo := "第一百四十二条" }, { artId := "gz-d612e0c0726f#A143", articleNo := "第一百四十三条" }, { artId := "gz-d612e0c0726f#A144", articleNo := "第一百四十四条" }, { artId := "gz-d612e0c0726f#A145", articleNo := "第一百四十五条" }, { artId := "gz-d612e0c0726f#A146", articleNo := "第一百四十六条" }, { artId := "gz-d612e0c0726f#A147", articleNo := "第一百四十七条" }, { artId := "gz-d612e0c0726f#A148", articleNo := "第一百四十八条" }, { artId := "gz-d612e0c0726f#A149", articleNo := "第一百四十九条" }, { artId := "gz-d612e0c0726f#A150", articleNo := "第一百五十条" }, { artId := "gz-d612e0c0726f#A151", articleNo := "第一百五十一条" }, { artId := "gz-d612e0c0726f#A152", articleNo := "第一百五十二条" }, { artId := "gz-d612e0c0726f#A153", articleNo := "第一百五十三条" }, { artId := "gz-d612e0c0726f#A154", articleNo := "第一百五十四条" }, { artId := "gz-d612e0c0726f#A155", articleNo := "第一百五十五条" }, { artId := "gz-d612e0c0726f#A156", articleNo := "第一百五十六条" }, { artId := "gz-d612e0c0726f#A157", articleNo := "第一百五十七条" }, { artId := "gz-d612e0c0726f#A158", articleNo := "第一百五十八条" }, { artId := "gz-d612e0c0726f#A159", articleNo := "第一百五十九条" }, { artId := "gz-d612e0c0726f#A160", articleNo := "第一百六十条" }, { artId := "gz-d612e0c0726f#A161", articleNo := "第一百六十一条" }, { artId := "gz-d612e0c0726f#A162", articleNo := "第一百六十二条" }, { artId := "gz-d612e0c0726f#A163", articleNo := "第一百六十三条" }, { artId := "gz-d612e0c0726f#A164", articleNo := "第一百六十四条" }, { artId := "gz-d612e0c0726f#A165", articleNo := "第一百六十五条" }, { artId := "gz-d612e0c0726f#A166", articleNo := "第一百六十六条" }, { artId := "gz-d612e0c0726f#A167", articleNo := "第一百六十七条" }, { artId := "gz-d612e0c0726f#A168", articleNo := "第一百六十八条" }, { artId := "gz-d612e0c0726f#A169", articleNo := "第一百六十九条" }, { artId := "gz-d612e0c0726f#A170", articleNo := "第一百七十条" }, { artId := "gz-d612e0c0726f#A171", articleNo := "第一百七十一条" }, { artId := "gz-d612e0c0726f#A172", articleNo := "第一百七十二条" }, { artId := "gz-d612e0c0726f#A173", articleNo := "第一百七十三条" }, { artId := "gz-d612e0c0726f#A174", articleNo := "第一百七十四条" }, { artId := "gz-d612e0c0726f#A175", articleNo := "第一百七十五条" }, { artId := "gz-d612e0c0726f#A176", articleNo := "第一百七十六条" }, { artId := "gz-d612e0c0726f#A177", articleNo := "第一百七十七条" }, { artId := "gz-d612e0c0726f#A178", articleNo := "第一百七十八条" }, { artId := "gz-d612e0c0726f#A179", articleNo := "第一百七十九条" }, { artId := "gz-d612e0c0726f#A180", articleNo := "第一百八十条" }, { artId := "gz-d612e0c0726f#A181", articleNo := "第一百八十一条" }, { artId := "gz-d612e0c0726f#A182", articleNo := "第一百八十二条" }, { artId := "gz-d612e0c0726f#A183", articleNo := "第一百八十三条" }, { artId := "gz-d612e0c0726f#A184", articleNo := "第一百八十四条" }]

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条", "第一百五十六条", "第一百五十七条", "第一百五十八条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条", "第一百六十三条", "第一百六十四条", "第一百六十五条", "第一百六十六条", "第一百六十七条", "第一百六十八条", "第一百六十九条", "第一百七十条", "第一百七十一条", "第一百七十二条", "第一百七十三条", "第一百七十四条", "第一百七十五条", "第一百七十六条", "第一百七十七条", "第一百七十八条", "第一百七十九条", "第一百八十条", "第一百八十一条", "第一百八十二条", "第一百八十三条", "第一百八十四条"]

/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
def table_Gzd612e0c0726f : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条", "第一百五十六条", "第一百五十七条", "第一百五十八条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条", "第一百六十三条", "第一百六十四条", "第一百六十五条", "第一百六十六条", "第一百六十七条", "第一百六十八条", "第一百六十九条", "第一百七十条", "第一百七十一条", "第一百七十二条", "第一百七十三条", "第一百七十四条", "第一百七十五条", "第一百七十六条", "第一百七十七条", "第一百七十八条", "第一百七十九条", "第一百八十条", "第一百八十一条", "第一百八十二条", "第一百八十三条", "第一百八十四条"]
def table_Tzydc222 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条"]
def tableOf : String → Option (Array String)
  | "gz-d612e0c0726f" => some ownTable
  | "tz-ydc-222" => some table_Tzydc222
  | _ => none

structure InternalRefCtor where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String

/-- 语料内引用（target_doc 非空的全部 855 中之 9 处）。-/
def internalRefs : List InternalRef := [{ sourceArt := "gz-d612e0c0726f#A060", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第四十二条", targetPos := some 41, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A082", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第六十九条", targetPos := some 68, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A092", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第六十九条", targetPos := some 68, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A098", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第六十九条", targetPos := some 68, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A098", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第七十三条", targetPos := some 72, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A154", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第八十条", targetPos := some 79, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A155", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第七十四条", targetPos := some 73, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A156", sourceDoc := "gz-d612e0c0726f", targetDoc := "gz-d612e0c0726f", targetNo := "第七十六条", targetPos := some 75, origin := "intra-resolved" }, { sourceArt := "gz-d612e0c0726f#A183", sourceDoc := "gz-d612e0c0726f", targetDoc := "tz-ydc-222", targetNo := "第七十八条", targetPos := some 77, origin := "resolved" }]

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
