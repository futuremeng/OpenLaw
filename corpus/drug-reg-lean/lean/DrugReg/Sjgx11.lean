
/-
  自动生成 by scripts/gen_lean_corpus.py v1 — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：sj-gx-11 《自治区药监局关于印发《广西壮族自治区药品监管行政处罚裁量基准（2024年修订版）》的通知》（省级文件）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.Sjgx11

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
def articleRows : List ArticleRow := [{ artId := "sj-gx-11#A001", articleNo := "第一条" }, { artId := "sj-gx-11#A002", articleNo := "第二条" }, { artId := "sj-gx-11#A003", articleNo := "第三条" }, { artId := "sj-gx-11#A004", articleNo := "第四条" }, { artId := "sj-gx-11#A005", articleNo := "第五条" }, { artId := "sj-gx-11#A006", articleNo := "第六条" }, { artId := "sj-gx-11#A007", articleNo := "第七条" }, { artId := "sj-gx-11#A008", articleNo := "第八条" }, { artId := "sj-gx-11#A009", articleNo := "第九条" }, { artId := "sj-gx-11#A010", articleNo := "第十条" }, { artId := "sj-gx-11#A011", articleNo := "第十一条" }, { artId := "sj-gx-11#A012", articleNo := "第十二条" }, { artId := "sj-gx-11#A013", articleNo := "第十三条" }, { artId := "sj-gx-11#A014", articleNo := "第十四条" }, { artId := "sj-gx-11#A015", articleNo := "第十五条" }, { artId := "sj-gx-11#A016", articleNo := "第十六条" }, { artId := "sj-gx-11#A017", articleNo := "第十七条" }, { artId := "sj-gx-11#A018", articleNo := "第十八条" }, { artId := "sj-gx-11#A019", articleNo := "第十九条" }, { artId := "sj-gx-11#A020", articleNo := "第二十条" }, { artId := "sj-gx-11#A021", articleNo := "第二十一条" }, { artId := "sj-gx-11#A022", articleNo := "第二十二条" }, { artId := "sj-gx-11#A023", articleNo := "第二十三条" }, { artId := "sj-gx-11#A024", articleNo := "第二十四条" }, { artId := "sj-gx-11#A025", articleNo := "第二十五条" }, { artId := "sj-gx-11#A026", articleNo := "第二十六条" }, { artId := "sj-gx-11#A027", articleNo := "第二十七条" }, { artId := "sj-gx-11#A028", articleNo := "第二十八条" }, { artId := "sj-gx-11#A029", articleNo := "第二十九条" }, { artId := "sj-gx-11#A030", articleNo := "第三十条" }, { artId := "sj-gx-11#A031", articleNo := "第三十一条" }, { artId := "sj-gx-11#A032", articleNo := "第三十二条" }, { artId := "sj-gx-11#A033", articleNo := "第三十三条" }, { artId := "sj-gx-11#A034", articleNo := "第三十四条" }, { artId := "sj-gx-11#A035", articleNo := "第三十五条" }, { artId := "sj-gx-11#A036", articleNo := "第三十六条" }, { artId := "sj-gx-11#A037", articleNo := "第三十七条" }, { artId := "sj-gx-11#A038", articleNo := "第三十八条" }, { artId := "sj-gx-11#A039", articleNo := "第三十九条" }, { artId := "sj-gx-11#A040", articleNo := "第四十条" }, { artId := "sj-gx-11#A041", articleNo := "第四十一条" }, { artId := "sj-gx-11#A042", articleNo := "第四十二条" }, { artId := "sj-gx-11#A043", articleNo := "第四十三条" }, { artId := "sj-gx-11#A044", articleNo := "第四十四条" }, { artId := "sj-gx-11#A045", articleNo := "第四十五条" }, { artId := "sj-gx-11#A046", articleNo := "第四十六条" }, { artId := "sj-gx-11#A047", articleNo := "第四十七条" }, { artId := "sj-gx-11#A048", articleNo := "第四十八条" }, { artId := "sj-gx-11#A049", articleNo := "第四十九条" }, { artId := "sj-gx-11#A050", articleNo := "第五十条" }, { artId := "sj-gx-11#A051", articleNo := "第五十一条" }, { artId := "sj-gx-11#A052", articleNo := "第五十二条" }, { artId := "sj-gx-11#A053", articleNo := "第五十三条" }, { artId := "sj-gx-11#A054", articleNo := "第五十四条" }, { artId := "sj-gx-11#A055", articleNo := "第五十五条" }, { artId := "sj-gx-11#A056", articleNo := "第五十六条" }, { artId := "sj-gx-11#A057", articleNo := "第五十七条" }, { artId := "sj-gx-11#A058", articleNo := "第五十八条" }, { artId := "sj-gx-11#A059", articleNo := "第五十九条" }, { artId := "sj-gx-11#A060", articleNo := "第六十条" }, { artId := "sj-gx-11#A061", articleNo := "第六十一条" }, { artId := "sj-gx-11#A062", articleNo := "第六十二条" }, { artId := "sj-gx-11#A063", articleNo := "第六十三条" }, { artId := "sj-gx-11#A064", articleNo := "第六十四条" }, { artId := "sj-gx-11#A065", articleNo := "第六十五条" }, { artId := "sj-gx-11#A066", articleNo := "第六十六条" }, { artId := "sj-gx-11#A067", articleNo := "第六十七条" }, { artId := "sj-gx-11#A068", articleNo := "第六十八条" }, { artId := "sj-gx-11#A069", articleNo := "第六十九条" }, { artId := "sj-gx-11#A070", articleNo := "第七十条" }, { artId := "sj-gx-11#A071", articleNo := "第七十一条" }, { artId := "sj-gx-11#A072", articleNo := "第七十二条" }, { artId := "sj-gx-11#A073", articleNo := "第七十三条" }, { artId := "sj-gx-11#A074", articleNo := "第七十四条" }, { artId := "sj-gx-11#A075", articleNo := "第七十五条" }, { artId := "sj-gx-11#A076", articleNo := "第七十六条" }, { artId := "sj-gx-11#A077", articleNo := "第七十七条" }, { artId := "sj-gx-11#A078", articleNo := "第七十八条" }, { artId := "sj-gx-11#A079", articleNo := "第七十九条" }, { artId := "sj-gx-11#A080", articleNo := "第八十条" }, { artId := "sj-gx-11#A081", articleNo := "第八十一条" }, { artId := "sj-gx-11#A082", articleNo := "第八十二条" }, { artId := "sj-gx-11#A083", articleNo := "第八十三条" }, { artId := "sj-gx-11#A084", articleNo := "第八十四条" }, { artId := "sj-gx-11#A085", articleNo := "第八十五条" }, { artId := "sj-gx-11#A086", articleNo := "第八十六条" }, { artId := "sj-gx-11#A087", articleNo := "第八十七条" }, { artId := "sj-gx-11#A088", articleNo := "第八十八条" }, { artId := "sj-gx-11#A089", articleNo := "第八十九条" }, { artId := "sj-gx-11#A090", articleNo := "第九十条" }, { artId := "sj-gx-11#A091", articleNo := "第九十一条" }, { artId := "sj-gx-11#A092", articleNo := "第九十二条" }, { artId := "sj-gx-11#A093", articleNo := "第九十三条" }, { artId := "sj-gx-11#A094", articleNo := "第九十四条" }, { artId := "sj-gx-11#A095", articleNo := "第九十五条" }, { artId := "sj-gx-11#A096", articleNo := "第九十六条" }, { artId := "sj-gx-11#A097", articleNo := "第九十七条" }, { artId := "sj-gx-11#A098", articleNo := "第九十八条" }, { artId := "sj-gx-11#A099", articleNo := "第九十九条" }, { artId := "sj-gx-11#A100", articleNo := "第一百条" }, { artId := "sj-gx-11#A101", articleNo := "第一百零一条" }, { artId := "sj-gx-11#A102", articleNo := "第一百零二条" }, { artId := "sj-gx-11#A103", articleNo := "第一百零三条" }, { artId := "sj-gx-11#A104", articleNo := "第一百零四条" }, { artId := "sj-gx-11#A105", articleNo := "第一百零五条" }, { artId := "sj-gx-11#A106", articleNo := "第一百零六条" }, { artId := "sj-gx-11#A107", articleNo := "第一百零七条" }, { artId := "sj-gx-11#A108", articleNo := "第一百零八条" }, { artId := "sj-gx-11#A109", articleNo := "第一百零九条" }, { artId := "sj-gx-11#A110", articleNo := "第一百一十条" }, { artId := "sj-gx-11#A111", articleNo := "第一百一十一条" }, { artId := "sj-gx-11#A112", articleNo := "第一百一十二条" }, { artId := "sj-gx-11#A113", articleNo := "第一百一十三条" }, { artId := "sj-gx-11#A114", articleNo := "第一百一十四条" }, { artId := "sj-gx-11#A115", articleNo := "第一百一十五条" }, { artId := "sj-gx-11#A078.2", articleNo := "第七十八条" }, { artId := "sj-gx-11#A116", articleNo := "第一百一十六条" }, { artId := "sj-gx-11#A079.2", articleNo := "第七十九条" }, { artId := "sj-gx-11#A117", articleNo := "第一百一十七条" }, { artId := "sj-gx-11#A079.3", articleNo := "第七十九条" }, { artId := "sj-gx-11#A118", articleNo := "第一百一十八条" }, { artId := "sj-gx-11#A066.2", articleNo := "第六十六条" }, { artId := "sj-gx-11#A119", articleNo := "第一百一十九条" }, { artId := "sj-gx-11#A066.3", articleNo := "第六十六条" }, { artId := "sj-gx-11#A120", articleNo := "第一百二十条" }, { artId := "sj-gx-11#A121", articleNo := "第一百二十一条" }, { artId := "sj-gx-11#A068.2", articleNo := "第六十八条" }, { artId := "sj-gx-11#A122", articleNo := "第一百二十二条" }, { artId := "sj-gx-11#A068.3", articleNo := "第六十八条" }, { artId := "sj-gx-11#A123", articleNo := "第一百二十三条" }, { artId := "sj-gx-11#A069.2", articleNo := "第六十九条" }, { artId := "sj-gx-11#A124", articleNo := "第一百二十四条" }, { artId := "sj-gx-11#A125", articleNo := "第一百二十五条" }, { artId := "sj-gx-11#A126", articleNo := "第一百二十六条" }, { artId := "sj-gx-11#A127", articleNo := "第一百二十七条" }, { artId := "sj-gx-11#A128", articleNo := "第一百二十八条" }, { artId := "sj-gx-11#A129", articleNo := "第一百二十九条" }, { artId := "sj-gx-11#A130", articleNo := "第一百三十条" }, { artId := "sj-gx-11#A043.2", articleNo := "第四十三条" }, { artId := "sj-gx-11#A131", articleNo := "第一百三十一条" }, { artId := "sj-gx-11#A132", articleNo := "第一百三十二条" }, { artId := "sj-gx-11#A107.2", articleNo := "第一百零七条" }, { artId := "sj-gx-11#A133", articleNo := "第一百三十三条" }, { artId := "sj-gx-11#A134", articleNo := "第一百三十四条" }, { artId := "sj-gx-11#A135", articleNo := "第一百三十五条" }, { artId := "sj-gx-11#A136", articleNo := "第一百三十六条" }, { artId := "sj-gx-11#A137", articleNo := "第一百三十七条" }, { artId := "sj-gx-11#A138", articleNo := "第一百三十八条" }, { artId := "sj-gx-11#A139", articleNo := "第一百三十九条" }, { artId := "sj-gx-11#A140", articleNo := "第一百四十条" }, { artId := "sj-gx-11#A141", articleNo := "第一百四十一条" }, { artId := "sj-gx-11#A056.2", articleNo := "第五十六条" }, { artId := "sj-gx-11#A142", articleNo := "第一百四十二条" }, { artId := "sj-gx-11#A056.3", articleNo := "第五十六条" }, { artId := "sj-gx-11#A143", articleNo := "第一百四十三条" }, { artId := "sj-gx-11#A057.2", articleNo := "第五十七条" }, { artId := "sj-gx-11#A144", articleNo := "第一百四十四条" }, { artId := "sj-gx-11#A033.2", articleNo := "第三十三条" }, { artId := "sj-gx-11#A145", articleNo := "第一百四十五条" }, { artId := "sj-gx-11#A033.3", articleNo := "第三十三条" }, { artId := "sj-gx-11#A146", articleNo := "第一百四十六条" }, { artId := "sj-gx-11#A034.2", articleNo := "第三十四条" }, { artId := "sj-gx-11#A147", articleNo := "第一百四十七条" }, { artId := "sj-gx-11#A148", articleNo := "第一百四十八条" }, { artId := "sj-gx-11#A149", articleNo := "第一百四十九条" }, { artId := "sj-gx-11#A150", articleNo := "第一百五十条" }, { artId := "sj-gx-11#A151", articleNo := "第一百五十一条" }, { artId := "sj-gx-11#A152", articleNo := "第一百五十二条" }, { artId := "sj-gx-11#A035.2", articleNo := "第三十五条" }, { artId := "sj-gx-11#A153", articleNo := "第一百五十三条" }, { artId := "sj-gx-11#A035.3", articleNo := "第三十五条" }, { artId := "sj-gx-11#A154", articleNo := "第一百五十四条" }, { artId := "sj-gx-11#A036.2", articleNo := "第三十六条" }, { artId := "sj-gx-11#A155", articleNo := "第一百五十五条" }, { artId := "sj-gx-11#A038.2", articleNo := "第三十八条" }, { artId := "sj-gx-11#A156", articleNo := "第一百五十六条" }, { artId := "sj-gx-11#A038.3", articleNo := "第三十八条" }, { artId := "sj-gx-11#A157", articleNo := "第一百五十七条" }, { artId := "sj-gx-11#A039.2", articleNo := "第三十九条" }, { artId := "sj-gx-11#A158", articleNo := "第一百五十八条" }, { artId := "sj-gx-11#A039.3", articleNo := "第三十九条" }, { artId := "sj-gx-11#A159", articleNo := "第一百五十九条" }, { artId := "sj-gx-11#A160", articleNo := "第一百六十条" }, { artId := "sj-gx-11#A161", articleNo := "第一百六十一条" }, { artId := "sj-gx-11#A162", articleNo := "第一百六十二条" }]

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第七十八条", "第一百一十六条", "第七十九条", "第一百一十七条", "第七十九条", "第一百一十八条", "第六十六条", "第一百一十九条", "第六十六条", "第一百二十条", "第一百二十一条", "第六十八条", "第一百二十二条", "第六十八条", "第一百二十三条", "第六十九条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第四十三条", "第一百三十一条", "第一百三十二条", "第一百零七条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第五十六条", "第一百四十二条", "第五十六条", "第一百四十三条", "第五十七条", "第一百四十四条", "第三十三条", "第一百四十五条", "第三十三条", "第一百四十六条", "第三十四条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第三十五条", "第一百五十三条", "第三十五条", "第一百五十四条", "第三十六条", "第一百五十五条", "第三十八条", "第一百五十六条", "第三十八条", "第一百五十七条", "第三十九条", "第一百五十八条", "第三十九条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条"]

/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
def table_Gz18aeb9aa13e7 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条"]
def table_Gz5ed51048bf2e : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条"]
def table_Gz827b6e2ec3ef : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条"]
def table_Hzstl2020 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条"]
def table_Jlqx2024 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条"]
def table_Sjgx11 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第七十八条", "第一百一十六条", "第七十九条", "第一百一十七条", "第七十九条", "第一百一十八条", "第六十六条", "第一百一十九条", "第六十六条", "第一百二十条", "第一百二十一条", "第六十八条", "第一百二十二条", "第六十八条", "第一百二十三条", "第六十九条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第四十三条", "第一百三十一条", "第一百三十二条", "第一百零七条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第五十六条", "第一百四十二条", "第五十六条", "第一百四十三条", "第五十七条", "第一百四十四条", "第三十三条", "第一百四十五条", "第三十三条", "第一百四十六条", "第三十四条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第三十五条", "第一百五十三条", "第三十五条", "第一百五十四条", "第三十六条", "第一百五十五条", "第三十八条", "第一百五十六条", "第三十八条", "第一百五十七条", "第三十九条", "第一百五十八条", "第三十九条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条"]
def table_Tzydc222 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条"]
def table_Tzydc223 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条"]
def tableOf : String → Option (Array String)
  | "gz-18aeb9aa13e7" => some table_Gz18aeb9aa13e7
  | "gz-5ed51048bf2e" => some table_Gz5ed51048bf2e
  | "gz-827b6e2ec3ef" => some table_Gz827b6e2ec3ef
  | "hzstl-2020" => some table_Hzstl2020
  | "jlqx-2024" => some table_Jlqx2024
  | "sj-gx-11" => some ownTable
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

/-- 语料内引用（target_doc 非空的全部 855 中之 97 处）。-/
def internalRefs : List InternalRef := [{ sourceArt := "sj-gx-11#A002", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百一十五条", targetPos := some 114, origin := "resolved" }, { sourceArt := "sj-gx-11#A003", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百一十六条", targetPos := some 115, origin := "resolved" }, { sourceArt := "sj-gx-11#A003", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第九十八条", targetPos := some 97, origin := "resolved" }, { sourceArt := "sj-gx-11#A004", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百一十七条", targetPos := some 116, origin := "resolved" }, { sourceArt := "sj-gx-11#A004", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第九十八条", targetPos := some 97, origin := "resolved" }, { sourceArt := "sj-gx-11#A005", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百一十七条", targetPos := some 116, origin := "resolved" }, { sourceArt := "sj-gx-11#A005", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第九十八条", targetPos := some 97, origin := "resolved" }, { sourceArt := "sj-gx-11#A006", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百一十八条", targetPos := some 117, origin := "resolved" }, { sourceArt := "sj-gx-11#A006", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第九十八条", targetPos := some 97, origin := "resolved" }, { sourceArt := "sj-gx-11#A007", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十条", targetPos := some 119, origin := "resolved" }, { sourceArt := "sj-gx-11#A008", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十条", targetPos := some 119, origin := "resolved" }, { sourceArt := "sj-gx-11#A009", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十二条", targetPos := some 121, origin := "resolved" }, { sourceArt := "sj-gx-11#A010", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十二条", targetPos := some 121, origin := "resolved" }, { sourceArt := "sj-gx-11#A011", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十二条", targetPos := some 121, origin := "resolved" }, { sourceArt := "sj-gx-11#A012", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十三条", targetPos := some 122, origin := "resolved" }, { sourceArt := "sj-gx-11#A013", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十三条", targetPos := some 122, origin := "resolved" }, { sourceArt := "sj-gx-11#A014", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十四条", targetPos := some 123, origin := "resolved" }, { sourceArt := "sj-gx-11#A015", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十四条", targetPos := some 123, origin := "resolved" }, { sourceArt := "sj-gx-11#A016", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十五条", targetPos := some 124, origin := "resolved" }, { sourceArt := "sj-gx-11#A017", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十五条", targetPos := some 124, origin := "resolved" }, { sourceArt := "sj-gx-11#A018", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十六条", targetPos := some 125, origin := "resolved" }, { sourceArt := "sj-gx-11#A019", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十六条", targetPos := some 125, origin := "resolved" }, { sourceArt := "sj-gx-11#A020", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十六条", targetPos := some 125, origin := "resolved" }, { sourceArt := "sj-gx-11#A021", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十七条", targetPos := some 126, origin := "resolved" }, { sourceArt := "sj-gx-11#A022", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十九条", targetPos := some 128, origin := "resolved" }, { sourceArt := "sj-gx-11#A023", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百二十九条", targetPos := some 128, origin := "resolved" }, { sourceArt := "sj-gx-11#A024", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十一条", targetPos := some 130, origin := "resolved" }, { sourceArt := "sj-gx-11#A025", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十一条", targetPos := some 130, origin := "resolved" }, { sourceArt := "sj-gx-11#A026", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十三条", targetPos := some 132, origin := "resolved" }, { sourceArt := "sj-gx-11#A027", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十三条", targetPos := some 132, origin := "resolved" }, { sourceArt := "sj-gx-11#A028", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十四条", targetPos := some 133, origin := "resolved" }, { sourceArt := "sj-gx-11#A029", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十四条", targetPos := some 133, origin := "resolved" }, { sourceArt := "sj-gx-11#A030", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十四条", targetPos := some 133, origin := "resolved" }, { sourceArt := "sj-gx-11#A031", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十五条", targetPos := some 134, origin := "resolved" }, { sourceArt := "sj-gx-11#A032", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十五条", targetPos := some 134, origin := "resolved" }, { sourceArt := "sj-gx-11#A033", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十五条", targetPos := some 134, origin := "resolved" }, { sourceArt := "sj-gx-11#A034", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十八条", targetPos := some 137, origin := "resolved" }, { sourceArt := "sj-gx-11#A035", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百三十八条", targetPos := some 137, origin := "resolved" }, { sourceArt := "sj-gx-11#A036", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-222", targetNo := "第一百四十条", targetPos := some 139, origin := "resolved" }, { sourceArt := "sj-gx-11#A039", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十条", targetPos := some 79, origin := "resolved" }, { sourceArt := "sj-gx-11#A040", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十条", targetPos := some 79, origin := "resolved" }, { sourceArt := "sj-gx-11#A041", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十条", targetPos := some 79, origin := "resolved" }, { sourceArt := "sj-gx-11#A042", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十一条", targetPos := some 80, origin := "resolved" }, { sourceArt := "sj-gx-11#A043", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十一条", targetPos := some 80, origin := "resolved" }, { sourceArt := "sj-gx-11#A044", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十二条", targetPos := some 81, origin := "resolved" }, { sourceArt := "sj-gx-11#A045", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十二条", targetPos := some 81, origin := "resolved" }, { sourceArt := "sj-gx-11#A046", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十二条", targetPos := some 81, origin := "resolved" }, { sourceArt := "sj-gx-11#A047", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十三条", targetPos := some 82, origin := "resolved" }, { sourceArt := "sj-gx-11#A048", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十三条", targetPos := some 82, origin := "resolved" }, { sourceArt := "sj-gx-11#A049", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十五条", targetPos := some 84, origin := "resolved" }, { sourceArt := "sj-gx-11#A050", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十五条", targetPos := some 84, origin := "resolved" }, { sourceArt := "sj-gx-11#A051", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十六条", targetPos := some 85, origin := "resolved" }, { sourceArt := "sj-gx-11#A052", sourceDoc := "sj-gx-11", targetDoc := "tz-ydc-223", targetNo := "第八十六条", targetPos := some 85, origin := "resolved" }, { sourceArt := "sj-gx-11#A053", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第五十九条", targetPos := some 58, origin := "resolved" }, { sourceArt := "sj-gx-11#A054", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第五十九条", targetPos := some 58, origin := "resolved" }, { sourceArt := "sj-gx-11#A055", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第五十九条", targetPos := some 58, origin := "resolved" }, { sourceArt := "sj-gx-11#A056", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十条", targetPos := some 59, origin := "resolved" }, { sourceArt := "sj-gx-11#A057", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十条", targetPos := some 59, origin := "resolved" }, { sourceArt := "sj-gx-11#A058", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十条", targetPos := some 59, origin := "resolved" }, { sourceArt := "sj-gx-11#A059", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十一条", targetPos := some 60, origin := "resolved" }, { sourceArt := "sj-gx-11#A060", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十一条", targetPos := some 60, origin := "resolved" }, { sourceArt := "sj-gx-11#A061", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十一条", targetPos := some 60, origin := "resolved" }, { sourceArt := "sj-gx-11#A062", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十二条", targetPos := some 61, origin := "resolved" }, { sourceArt := "sj-gx-11#A063", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十二条", targetPos := some 61, origin := "resolved" }, { sourceArt := "sj-gx-11#A064", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十二条", targetPos := some 61, origin := "resolved" }, { sourceArt := "sj-gx-11#A065", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十三条", targetPos := some 62, origin := "resolved" }, { sourceArt := "sj-gx-11#A066", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十三条", targetPos := some 62, origin := "resolved" }, { sourceArt := "sj-gx-11#A067", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十四条", targetPos := some 63, origin := "resolved" }, { sourceArt := "sj-gx-11#A068", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十四条", targetPos := some 63, origin := "resolved" }, { sourceArt := "sj-gx-11#A069", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十四条", targetPos := some 63, origin := "resolved" }, { sourceArt := "sj-gx-11#A070", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十四条", targetPos := some 63, origin := "resolved" }, { sourceArt := "sj-gx-11#A071", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十四条", targetPos := some 63, origin := "resolved" }, { sourceArt := "sj-gx-11#A072", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十五条", targetPos := some 64, origin := "resolved" }, { sourceArt := "sj-gx-11#A073", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十五条", targetPos := some 64, origin := "resolved" }, { sourceArt := "sj-gx-11#A074", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十五条", targetPos := some 64, origin := "resolved" }, { sourceArt := "sj-gx-11#A075", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十六条", targetPos := some 65, origin := "resolved" }, { sourceArt := "sj-gx-11#A076", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第六十六条", targetPos := some 65, origin := "resolved" }, { sourceArt := "sj-gx-11#A077", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第七十条", targetPos := some 69, origin := "resolved" }, { sourceArt := "sj-gx-11#A078", sourceDoc := "sj-gx-11", targetDoc := "hzstl-2020", targetNo := "第七十条", targetPos := some 69, origin := "resolved" }, { sourceArt := "sj-gx-11#A090", sourceDoc := "sj-gx-11", targetDoc := "jlqx-2024", targetNo := "第八十四条", targetPos := some 83, origin := "resolved" }, { sourceArt := "sj-gx-11#A100", sourceDoc := "sj-gx-11", targetDoc := "jlqx-2024", targetNo := "第八十八条", targetPos := some 87, origin := "resolved" }, { sourceArt := "sj-gx-11#A124", sourceDoc := "sj-gx-11", targetDoc := "gz-827b6e2ec3ef", targetNo := "第三十条", targetPos := some 29, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A125", sourceDoc := "sj-gx-11", targetDoc := "sj-gx-11", targetNo := "第十七条", targetPos := some 16, origin := "intra-resolved" }, { sourceArt := "sj-gx-11#A125", sourceDoc := "sj-gx-11", targetDoc := "gz-827b6e2ec3ef", targetNo := "第三十一条", targetPos := some 30, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A126", sourceDoc := "sj-gx-11", targetDoc := "gz-18aeb9aa13e7", targetNo := "第三十九条", targetPos := some 38, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A127", sourceDoc := "sj-gx-11", targetDoc := "gz-18aeb9aa13e7", targetNo := "第四十条", targetPos := some 39, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A128", sourceDoc := "sj-gx-11", targetDoc := "gz-18aeb9aa13e7", targetNo := "第四十一条", targetPos := some 40, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A129", sourceDoc := "sj-gx-11", targetDoc := "gz-18aeb9aa13e7", targetNo := "第四十二条", targetPos := some 41, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A131", sourceDoc := "sj-gx-11", targetDoc := "gz-18aeb9aa13e7", targetNo := "第四十四条", targetPos := some 43, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A133", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第六十七条", targetPos := some 66, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A134", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第六十八条", targetPos := some 67, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A135", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第六十八条", targetPos := some 67, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A136", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第七十条", targetPos := some 69, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A137", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第七十二条", targetPos := some 71, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A138", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第七十二条", targetPos := some 71, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A139", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第七十三条", targetPos := some 72, origin := "resolved-alias" }, { sourceArt := "sj-gx-11#A140", sourceDoc := "sj-gx-11", targetDoc := "gz-5ed51048bf2e", targetNo := "第七十三条", targetPos := some 72, origin := "resolved-alias" }]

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
