
/-
  自动生成 by scripts/gen_lean_corpus.py v1 — 勿手改。
  语料：corpus/drug-reg-lean（documents/articles/xrefs.jsonl）
  文档：gz-849442b3ec21 《药品生产质量管理规范（2010年修订）》（部门规章）
  范围声明：Lean 只保证参照图自洽，不保证抽取忠实；忠实性用人工抽样门槛兜底。
  口径：位置式查找（引用携带目标下标，内核查表+串比较；悬空引用附带兜底扫描）；
  条号/法规名规范化正确性入人工抽样；外部参照只嵌被引条目。
-/
namespace DrugReg.Gz849442b3ec21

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
def articleRows : List ArticleRow := [{ artId := "gz-849442b3ec21#A001", articleNo := "第一条" }, { artId := "gz-849442b3ec21#A002", articleNo := "第二条" }, { artId := "gz-849442b3ec21#A003", articleNo := "第三条" }, { artId := "gz-849442b3ec21#A004", articleNo := "第四条" }, { artId := "gz-849442b3ec21#A005", articleNo := "第五条" }, { artId := "gz-849442b3ec21#A006", articleNo := "第六条" }, { artId := "gz-849442b3ec21#A007", articleNo := "第七条" }, { artId := "gz-849442b3ec21#A008", articleNo := "第八条" }, { artId := "gz-849442b3ec21#A009", articleNo := "第九条" }, { artId := "gz-849442b3ec21#A010", articleNo := "第十条" }, { artId := "gz-849442b3ec21#A011", articleNo := "第十一条" }, { artId := "gz-849442b3ec21#A012", articleNo := "第十二条" }, { artId := "gz-849442b3ec21#A013", articleNo := "第十三条" }, { artId := "gz-849442b3ec21#A014", articleNo := "第十四条" }, { artId := "gz-849442b3ec21#A015", articleNo := "第十五条" }, { artId := "gz-849442b3ec21#A016", articleNo := "第十六条" }, { artId := "gz-849442b3ec21#A017", articleNo := "第十七条" }, { artId := "gz-849442b3ec21#A018", articleNo := "第十八条" }, { artId := "gz-849442b3ec21#A019", articleNo := "第十九条" }, { artId := "gz-849442b3ec21#A020", articleNo := "第二十条" }, { artId := "gz-849442b3ec21#A021", articleNo := "第二十一条" }, { artId := "gz-849442b3ec21#A022", articleNo := "第二十二条" }, { artId := "gz-849442b3ec21#A023", articleNo := "第二十三条" }, { artId := "gz-849442b3ec21#A024", articleNo := "第二十四条" }, { artId := "gz-849442b3ec21#A025", articleNo := "第二十五条" }, { artId := "gz-849442b3ec21#A026", articleNo := "第二十六条" }, { artId := "gz-849442b3ec21#A027", articleNo := "第二十七条" }, { artId := "gz-849442b3ec21#A028", articleNo := "第二十八条" }, { artId := "gz-849442b3ec21#A029", articleNo := "第二十九条" }, { artId := "gz-849442b3ec21#A030", articleNo := "第三十条" }, { artId := "gz-849442b3ec21#A031", articleNo := "第三十一条" }, { artId := "gz-849442b3ec21#A032", articleNo := "第三十二条" }, { artId := "gz-849442b3ec21#A033", articleNo := "第三十三条" }, { artId := "gz-849442b3ec21#A034", articleNo := "第三十四条" }, { artId := "gz-849442b3ec21#A035", articleNo := "第三十五条" }, { artId := "gz-849442b3ec21#A036", articleNo := "第三十六条" }, { artId := "gz-849442b3ec21#A037", articleNo := "第三十七条" }, { artId := "gz-849442b3ec21#A038", articleNo := "第三十八条" }, { artId := "gz-849442b3ec21#A039", articleNo := "第三十九条" }, { artId := "gz-849442b3ec21#A040", articleNo := "第四十条" }, { artId := "gz-849442b3ec21#A041", articleNo := "第四十一条" }, { artId := "gz-849442b3ec21#A042", articleNo := "第四十二条" }, { artId := "gz-849442b3ec21#A043", articleNo := "第四十三条" }, { artId := "gz-849442b3ec21#A044", articleNo := "第四十四条" }, { artId := "gz-849442b3ec21#A045", articleNo := "第四十五条" }, { artId := "gz-849442b3ec21#A046", articleNo := "第四十六条" }, { artId := "gz-849442b3ec21#A047", articleNo := "第四十七条" }, { artId := "gz-849442b3ec21#A048", articleNo := "第四十八条" }, { artId := "gz-849442b3ec21#A049", articleNo := "第四十九条" }, { artId := "gz-849442b3ec21#A050", articleNo := "第五十条" }, { artId := "gz-849442b3ec21#A051", articleNo := "第五十一条" }, { artId := "gz-849442b3ec21#A052", articleNo := "第五十二条" }, { artId := "gz-849442b3ec21#A053", articleNo := "第五十三条" }, { artId := "gz-849442b3ec21#A054", articleNo := "第五十四条" }, { artId := "gz-849442b3ec21#A055", articleNo := "第五十五条" }, { artId := "gz-849442b3ec21#A056", articleNo := "第五十六条" }, { artId := "gz-849442b3ec21#A057", articleNo := "第五十七条" }, { artId := "gz-849442b3ec21#A058", articleNo := "第五十八条" }, { artId := "gz-849442b3ec21#A059", articleNo := "第五十九条" }, { artId := "gz-849442b3ec21#A060", articleNo := "第六十条" }, { artId := "gz-849442b3ec21#A061", articleNo := "第六十一条" }, { artId := "gz-849442b3ec21#A062", articleNo := "第六十二条" }, { artId := "gz-849442b3ec21#A063", articleNo := "第六十三条" }, { artId := "gz-849442b3ec21#A064", articleNo := "第六十四条" }, { artId := "gz-849442b3ec21#A065", articleNo := "第六十五条" }, { artId := "gz-849442b3ec21#A066", articleNo := "第六十六条" }, { artId := "gz-849442b3ec21#A067", articleNo := "第六十七条" }, { artId := "gz-849442b3ec21#A068", articleNo := "第六十八条" }, { artId := "gz-849442b3ec21#A069", articleNo := "第六十九条" }, { artId := "gz-849442b3ec21#A070", articleNo := "第七十条" }, { artId := "gz-849442b3ec21#A071", articleNo := "第七十一条" }, { artId := "gz-849442b3ec21#A072", articleNo := "第七十二条" }, { artId := "gz-849442b3ec21#A073", articleNo := "第七十三条" }, { artId := "gz-849442b3ec21#A074", articleNo := "第七十四条" }, { artId := "gz-849442b3ec21#A075", articleNo := "第七十五条" }, { artId := "gz-849442b3ec21#A076", articleNo := "第七十六条" }, { artId := "gz-849442b3ec21#A077", articleNo := "第七十七条" }, { artId := "gz-849442b3ec21#A078", articleNo := "第七十八条" }, { artId := "gz-849442b3ec21#A079", articleNo := "第七十九条" }, { artId := "gz-849442b3ec21#A080", articleNo := "第八十条" }, { artId := "gz-849442b3ec21#A081", articleNo := "第八十一条" }, { artId := "gz-849442b3ec21#A082", articleNo := "第八十二条" }, { artId := "gz-849442b3ec21#A083", articleNo := "第八十三条" }, { artId := "gz-849442b3ec21#A084", articleNo := "第八十四条" }, { artId := "gz-849442b3ec21#A085", articleNo := "第八十五条" }, { artId := "gz-849442b3ec21#A086", articleNo := "第八十六条" }, { artId := "gz-849442b3ec21#A087", articleNo := "第八十七条" }, { artId := "gz-849442b3ec21#A088", articleNo := "第八十八条" }, { artId := "gz-849442b3ec21#A089", articleNo := "第八十九条" }, { artId := "gz-849442b3ec21#A090", articleNo := "第九十条" }, { artId := "gz-849442b3ec21#A091", articleNo := "第九十一条" }, { artId := "gz-849442b3ec21#A092", articleNo := "第九十二条" }, { artId := "gz-849442b3ec21#A093", articleNo := "第九十三条" }, { artId := "gz-849442b3ec21#A094", articleNo := "第九十四条" }, { artId := "gz-849442b3ec21#A095", articleNo := "第九十五条" }, { artId := "gz-849442b3ec21#A096", articleNo := "第九十六条" }, { artId := "gz-849442b3ec21#A097", articleNo := "第九十七条" }, { artId := "gz-849442b3ec21#A098", articleNo := "第九十八条" }, { artId := "gz-849442b3ec21#A099", articleNo := "第九十九条" }, { artId := "gz-849442b3ec21#A100", articleNo := "第一百条" }, { artId := "gz-849442b3ec21#A101", articleNo := "第一百零一条" }, { artId := "gz-849442b3ec21#A102", articleNo := "第一百零二条" }, { artId := "gz-849442b3ec21#A103", articleNo := "第一百零三条" }, { artId := "gz-849442b3ec21#A104", articleNo := "第一百零四条" }, { artId := "gz-849442b3ec21#A105", articleNo := "第一百零五条" }, { artId := "gz-849442b3ec21#A106", articleNo := "第一百零六条" }, { artId := "gz-849442b3ec21#A107", articleNo := "第一百零七条" }, { artId := "gz-849442b3ec21#A108", articleNo := "第一百零八条" }, { artId := "gz-849442b3ec21#A109", articleNo := "第一百零九条" }, { artId := "gz-849442b3ec21#A110", articleNo := "第一百一十条" }, { artId := "gz-849442b3ec21#A111", articleNo := "第一百一十一条" }, { artId := "gz-849442b3ec21#A112", articleNo := "第一百一十二条" }, { artId := "gz-849442b3ec21#A113", articleNo := "第一百一十三条" }, { artId := "gz-849442b3ec21#A114", articleNo := "第一百一十四条" }, { artId := "gz-849442b3ec21#A115", articleNo := "第一百一十五条" }, { artId := "gz-849442b3ec21#A116", articleNo := "第一百一十六条" }, { artId := "gz-849442b3ec21#A117", articleNo := "第一百一十七条" }, { artId := "gz-849442b3ec21#A118", articleNo := "第一百一十八条" }, { artId := "gz-849442b3ec21#A119", articleNo := "第一百一十九条" }, { artId := "gz-849442b3ec21#A120", articleNo := "第一百二十条" }, { artId := "gz-849442b3ec21#A121", articleNo := "第一百二十一条" }, { artId := "gz-849442b3ec21#A122", articleNo := "第一百二十二条" }, { artId := "gz-849442b3ec21#A123", articleNo := "第一百二十三条" }, { artId := "gz-849442b3ec21#A124", articleNo := "第一百二十四条" }, { artId := "gz-849442b3ec21#A125", articleNo := "第一百二十五条" }, { artId := "gz-849442b3ec21#A126", articleNo := "第一百二十六条" }, { artId := "gz-849442b3ec21#A127", articleNo := "第一百二十七条" }, { artId := "gz-849442b3ec21#A128", articleNo := "第一百二十八条" }, { artId := "gz-849442b3ec21#A129", articleNo := "第一百二十九条" }, { artId := "gz-849442b3ec21#A130", articleNo := "第一百三十条" }, { artId := "gz-849442b3ec21#A131", articleNo := "第一百三十一条" }, { artId := "gz-849442b3ec21#A132", articleNo := "第一百三十二条" }, { artId := "gz-849442b3ec21#A133", articleNo := "第一百三十三条" }, { artId := "gz-849442b3ec21#A134", articleNo := "第一百三十四条" }, { artId := "gz-849442b3ec21#A135", articleNo := "第一百三十五条" }, { artId := "gz-849442b3ec21#A136", articleNo := "第一百三十六条" }, { artId := "gz-849442b3ec21#A137", articleNo := "第一百三十七条" }, { artId := "gz-849442b3ec21#A138", articleNo := "第一百三十八条" }, { artId := "gz-849442b3ec21#A139", articleNo := "第一百三十九条" }, { artId := "gz-849442b3ec21#A140", articleNo := "第一百四十条" }, { artId := "gz-849442b3ec21#A141", articleNo := "第一百四十一条" }, { artId := "gz-849442b3ec21#A142", articleNo := "第一百四十二条" }, { artId := "gz-849442b3ec21#A143", articleNo := "第一百四十三条" }, { artId := "gz-849442b3ec21#A144", articleNo := "第一百四十四条" }, { artId := "gz-849442b3ec21#A145", articleNo := "第一百四十五条" }, { artId := "gz-849442b3ec21#A146", articleNo := "第一百四十六条" }, { artId := "gz-849442b3ec21#A147", articleNo := "第一百四十七条" }, { artId := "gz-849442b3ec21#A148", articleNo := "第一百四十八条" }, { artId := "gz-849442b3ec21#A149", articleNo := "第一百四十九条" }, { artId := "gz-849442b3ec21#A150", articleNo := "第一百五十条" }, { artId := "gz-849442b3ec21#A151", articleNo := "第一百五十一条" }, { artId := "gz-849442b3ec21#A152", articleNo := "第一百五十二条" }, { artId := "gz-849442b3ec21#A153", articleNo := "第一百五十三条" }, { artId := "gz-849442b3ec21#A154", articleNo := "第一百五十四条" }, { artId := "gz-849442b3ec21#A155", articleNo := "第一百五十五条" }, { artId := "gz-849442b3ec21#A156", articleNo := "第一百五十六条" }, { artId := "gz-849442b3ec21#A157", articleNo := "第一百五十七条" }, { artId := "gz-849442b3ec21#A158", articleNo := "第一百五十八条" }, { artId := "gz-849442b3ec21#A159", articleNo := "第一百五十九条" }, { artId := "gz-849442b3ec21#A160", articleNo := "第一百六十条" }, { artId := "gz-849442b3ec21#A161", articleNo := "第一百六十一条" }, { artId := "gz-849442b3ec21#A162", articleNo := "第一百六十二条" }, { artId := "gz-849442b3ec21#A163", articleNo := "第一百六十三条" }, { artId := "gz-849442b3ec21#A164", articleNo := "第一百六十四条" }, { artId := "gz-849442b3ec21#A165", articleNo := "第一百六十五条" }, { artId := "gz-849442b3ec21#A166", articleNo := "第一百六十六条" }, { artId := "gz-849442b3ec21#A167", articleNo := "第一百六十七条" }, { artId := "gz-849442b3ec21#A168", articleNo := "第一百六十八条" }, { artId := "gz-849442b3ec21#A169", articleNo := "第一百六十九条" }, { artId := "gz-849442b3ec21#A170", articleNo := "第一百七十条" }, { artId := "gz-849442b3ec21#A171", articleNo := "第一百七十一条" }, { artId := "gz-849442b3ec21#A172", articleNo := "第一百七十二条" }, { artId := "gz-849442b3ec21#A173", articleNo := "第一百七十三条" }, { artId := "gz-849442b3ec21#A174", articleNo := "第一百七十四条" }, { artId := "gz-849442b3ec21#A175", articleNo := "第一百七十五条" }, { artId := "gz-849442b3ec21#A176", articleNo := "第一百七十六条" }, { artId := "gz-849442b3ec21#A177", articleNo := "第一百七十七条" }, { artId := "gz-849442b3ec21#A178", articleNo := "第一百七十八条" }, { artId := "gz-849442b3ec21#A179", articleNo := "第一百七十九条" }, { artId := "gz-849442b3ec21#A180", articleNo := "第一百八十条" }, { artId := "gz-849442b3ec21#A181", articleNo := "第一百八十一条" }, { artId := "gz-849442b3ec21#A182", articleNo := "第一百八十二条" }, { artId := "gz-849442b3ec21#A183", articleNo := "第一百八十三条" }, { artId := "gz-849442b3ec21#A184", articleNo := "第一百八十四条" }, { artId := "gz-849442b3ec21#A185", articleNo := "第一百八十五条" }, { artId := "gz-849442b3ec21#A186", articleNo := "第一百八十六条" }, { artId := "gz-849442b3ec21#A187", articleNo := "第一百八十七条" }, { artId := "gz-849442b3ec21#A188", articleNo := "第一百八十八条" }, { artId := "gz-849442b3ec21#A189", articleNo := "第一百八十九条" }, { artId := "gz-849442b3ec21#A190", articleNo := "第一百九十条" }, { artId := "gz-849442b3ec21#A191", articleNo := "第一百九十一条" }, { artId := "gz-849442b3ec21#A192", articleNo := "第一百九十二条" }, { artId := "gz-849442b3ec21#A193", articleNo := "第一百九十三条" }, { artId := "gz-849442b3ec21#A194", articleNo := "第一百九十四条" }, { artId := "gz-849442b3ec21#A195", articleNo := "第一百九十五条" }, { artId := "gz-849442b3ec21#A196", articleNo := "第一百九十六条" }, { artId := "gz-849442b3ec21#A197", articleNo := "第一百九十七条" }, { artId := "gz-849442b3ec21#A198", articleNo := "第一百九十八条" }, { artId := "gz-849442b3ec21#A199", articleNo := "第一百九十九条" }, { artId := "gz-849442b3ec21#A200", articleNo := "第二百条" }, { artId := "gz-849442b3ec21#A201", articleNo := "第二百零一条" }, { artId := "gz-849442b3ec21#A202", articleNo := "第二百零二条" }, { artId := "gz-849442b3ec21#A203", articleNo := "第二百零三条" }, { artId := "gz-849442b3ec21#A204", articleNo := "第二百零四条" }, { artId := "gz-849442b3ec21#A205", articleNo := "第二百零五条" }, { artId := "gz-849442b3ec21#A206", articleNo := "第二百零六条" }, { artId := "gz-849442b3ec21#A207", articleNo := "第二百零七条" }, { artId := "gz-849442b3ec21#A208", articleNo := "第二百零八条" }, { artId := "gz-849442b3ec21#A209", articleNo := "第二百零九条" }, { artId := "gz-849442b3ec21#A210", articleNo := "第二百一十条" }, { artId := "gz-849442b3ec21#A211", articleNo := "第二百一十一条" }, { artId := "gz-849442b3ec21#A212", articleNo := "第二百一十二条" }, { artId := "gz-849442b3ec21#A213", articleNo := "第二百一十三条" }, { artId := "gz-849442b3ec21#A214", articleNo := "第二百一十四条" }, { artId := "gz-849442b3ec21#A215", articleNo := "第二百一十五条" }, { artId := "gz-849442b3ec21#A216", articleNo := "第二百一十六条" }, { artId := "gz-849442b3ec21#A217", articleNo := "第二百一十七条" }, { artId := "gz-849442b3ec21#A218", articleNo := "第二百一十八条" }, { artId := "gz-849442b3ec21#A219", articleNo := "第二百一十九条" }, { artId := "gz-849442b3ec21#A220", articleNo := "第二百二十条" }, { artId := "gz-849442b3ec21#A221", articleNo := "第二百二十一条" }, { artId := "gz-849442b3ec21#A222", articleNo := "第二百二十二条" }, { artId := "gz-849442b3ec21#A223", articleNo := "第二百二十三条" }, { artId := "gz-849442b3ec21#A224", articleNo := "第二百二十四条" }, { artId := "gz-849442b3ec21#A225", articleNo := "第二百二十五条" }, { artId := "gz-849442b3ec21#A226", articleNo := "第二百二十六条" }, { artId := "gz-849442b3ec21#A227", articleNo := "第二百二十七条" }, { artId := "gz-849442b3ec21#A228", articleNo := "第二百二十八条" }, { artId := "gz-849442b3ec21#A229", articleNo := "第二百二十九条" }, { artId := "gz-849442b3ec21#A230", articleNo := "第二百三十条" }, { artId := "gz-849442b3ec21#A231", articleNo := "第二百三十一条" }, { artId := "gz-849442b3ec21#A232", articleNo := "第二百三十二条" }, { artId := "gz-849442b3ec21#A233", articleNo := "第二百三十三条" }, { artId := "gz-849442b3ec21#A234", articleNo := "第二百三十四条" }, { artId := "gz-849442b3ec21#A235", articleNo := "第二百三十五条" }, { artId := "gz-849442b3ec21#A236", articleNo := "第二百三十六条" }, { artId := "gz-849442b3ec21#A237", articleNo := "第二百三十七条" }, { artId := "gz-849442b3ec21#A238", articleNo := "第二百三十八条" }, { artId := "gz-849442b3ec21#A239", articleNo := "第二百三十九条" }, { artId := "gz-849442b3ec21#A240", articleNo := "第二百四十条" }, { artId := "gz-849442b3ec21#A241", articleNo := "第二百四十一条" }, { artId := "gz-849442b3ec21#A242", articleNo := "第二百四十二条" }, { artId := "gz-849442b3ec21#A243", articleNo := "第二百四十三条" }, { artId := "gz-849442b3ec21#A244", articleNo := "第二百四十四条" }, { artId := "gz-849442b3ec21#A245", articleNo := "第二百四十五条" }, { artId := "gz-849442b3ec21#A246", articleNo := "第二百四十六条" }, { artId := "gz-849442b3ec21#A247", articleNo := "第二百四十七条" }, { artId := "gz-849442b3ec21#A248", articleNo := "第二百四十八条" }, { artId := "gz-849442b3ec21#A249", articleNo := "第二百四十九条" }, { artId := "gz-849442b3ec21#A250", articleNo := "第二百五十条" }, { artId := "gz-849442b3ec21#A251", articleNo := "第二百五十一条" }, { artId := "gz-849442b3ec21#A252", articleNo := "第二百五十二条" }, { artId := "gz-849442b3ec21#A253", articleNo := "第二百五十三条" }, { artId := "gz-849442b3ec21#A254", articleNo := "第二百五十四条" }, { artId := "gz-849442b3ec21#A255", articleNo := "第二百五十五条" }, { artId := "gz-849442b3ec21#A256", articleNo := "第二百五十六条" }, { artId := "gz-849442b3ec21#A257", articleNo := "第二百五十七条" }, { artId := "gz-849442b3ec21#A258", articleNo := "第二百五十八条" }, { artId := "gz-849442b3ec21#A259", articleNo := "第二百五十九条" }, { artId := "gz-849442b3ec21#A260", articleNo := "第二百六十条" }, { artId := "gz-849442b3ec21#A261", articleNo := "第二百六十一条" }, { artId := "gz-849442b3ec21#A262", articleNo := "第二百六十二条" }, { artId := "gz-849442b3ec21#A263", articleNo := "第二百六十三条" }, { artId := "gz-849442b3ec21#A264", articleNo := "第二百六十四条" }, { artId := "gz-849442b3ec21#A265", articleNo := "第二百六十五条" }, { artId := "gz-849442b3ec21#A266", articleNo := "第二百六十六条" }, { artId := "gz-849442b3ec21#A267", articleNo := "第二百六十七条" }, { artId := "gz-849442b3ec21#A268", articleNo := "第二百六十八条" }, { artId := "gz-849442b3ec21#A269", articleNo := "第二百六十九条" }, { artId := "gz-849442b3ec21#A270", articleNo := "第二百七十条" }, { artId := "gz-849442b3ec21#A271", articleNo := "第二百七十一条" }, { artId := "gz-849442b3ec21#A272", articleNo := "第二百七十二条" }, { artId := "gz-849442b3ec21#A273", articleNo := "第二百七十三条" }, { artId := "gz-849442b3ec21#A274", articleNo := "第二百七十四条" }, { artId := "gz-849442b3ec21#A275", articleNo := "第二百七十五条" }, { artId := "gz-849442b3ec21#A276", articleNo := "第二百七十六条" }, { artId := "gz-849442b3ec21#A277", articleNo := "第二百七十七条" }, { artId := "gz-849442b3ec21#A278", articleNo := "第二百七十八条" }, { artId := "gz-849442b3ec21#A279", articleNo := "第二百七十九条" }, { artId := "gz-849442b3ec21#A280", articleNo := "第二百八十条" }, { artId := "gz-849442b3ec21#A281", articleNo := "第二百八十一条" }, { artId := "gz-849442b3ec21#A282", articleNo := "第二百八十二条" }, { artId := "gz-849442b3ec21#A283", articleNo := "第二百八十三条" }, { artId := "gz-849442b3ec21#A284", articleNo := "第二百八十四条" }, { artId := "gz-849442b3ec21#A285", articleNo := "第二百八十五条" }, { artId := "gz-849442b3ec21#A286", articleNo := "第二百八十六条" }, { artId := "gz-849442b3ec21#A287", articleNo := "第二百八十七条" }, { artId := "gz-849442b3ec21#A288", articleNo := "第二百八十八条" }, { artId := "gz-849442b3ec21#A289", articleNo := "第二百八十九条" }, { artId := "gz-849442b3ec21#A290", articleNo := "第二百九十条" }, { artId := "gz-849442b3ec21#A291", articleNo := "第二百九十一条" }, { artId := "gz-849442b3ec21#A292", articleNo := "第二百九十二条" }, { artId := "gz-849442b3ec21#A293", articleNo := "第二百九十三条" }, { artId := "gz-849442b3ec21#A294", articleNo := "第二百九十四条" }, { artId := "gz-849442b3ec21#A295", articleNo := "第二百九十五条" }, { artId := "gz-849442b3ec21#A296", articleNo := "第二百九十六条" }, { artId := "gz-849442b3ec21#A297", articleNo := "第二百九十七条" }, { artId := "gz-849442b3ec21#A298", articleNo := "第二百九十八条" }, { artId := "gz-849442b3ec21#A299", articleNo := "第二百九十九条" }, { artId := "gz-849442b3ec21#A300", articleNo := "第三百条" }, { artId := "gz-849442b3ec21#A301", articleNo := "第三百零一条" }, { artId := "gz-849442b3ec21#A302", articleNo := "第三百零二条" }, { artId := "gz-849442b3ec21#A303", articleNo := "第三百零三条" }, { artId := "gz-849442b3ec21#A304", articleNo := "第三百零四条" }, { artId := "gz-849442b3ec21#A305", articleNo := "第三百零五条" }, { artId := "gz-849442b3ec21#A306", articleNo := "第三百零六条" }, { artId := "gz-849442b3ec21#A307", articleNo := "第三百零七条" }, { artId := "gz-849442b3ec21#A308", articleNo := "第三百零八条" }, { artId := "gz-849442b3ec21#A309", articleNo := "第三百零九条" }, { artId := "gz-849442b3ec21#A310", articleNo := "第三百一十条" }, { artId := "gz-849442b3ec21#A311", articleNo := "第三百一十一条" }, { artId := "gz-849442b3ec21#A312", articleNo := "第三百一十二条" }, { artId := "gz-849442b3ec21#A313", articleNo := "第三百一十三条" }]

/-- 本文档条序表（Array 形态，供位置查表）。-/
def ownTable : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条", "第一百五十六条", "第一百五十七条", "第一百五十八条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条", "第一百六十三条", "第一百六十四条", "第一百六十五条", "第一百六十六条", "第一百六十七条", "第一百六十八条", "第一百六十九条", "第一百七十条", "第一百七十一条", "第一百七十二条", "第一百七十三条", "第一百七十四条", "第一百七十五条", "第一百七十六条", "第一百七十七条", "第一百七十八条", "第一百七十九条", "第一百八十条", "第一百八十一条", "第一百八十二条", "第一百八十三条", "第一百八十四条", "第一百八十五条", "第一百八十六条", "第一百八十七条", "第一百八十八条", "第一百八十九条", "第一百九十条", "第一百九十一条", "第一百九十二条", "第一百九十三条", "第一百九十四条", "第一百九十五条", "第一百九十六条", "第一百九十七条", "第一百九十八条", "第一百九十九条", "第二百条", "第二百零一条", "第二百零二条", "第二百零三条", "第二百零四条", "第二百零五条", "第二百零六条", "第二百零七条", "第二百零八条", "第二百零九条", "第二百一十条", "第二百一十一条", "第二百一十二条", "第二百一十三条", "第二百一十四条", "第二百一十五条", "第二百一十六条", "第二百一十七条", "第二百一十八条", "第二百一十九条", "第二百二十条", "第二百二十一条", "第二百二十二条", "第二百二十三条", "第二百二十四条", "第二百二十五条", "第二百二十六条", "第二百二十七条", "第二百二十八条", "第二百二十九条", "第二百三十条", "第二百三十一条", "第二百三十二条", "第二百三十三条", "第二百三十四条", "第二百三十五条", "第二百三十六条", "第二百三十七条", "第二百三十八条", "第二百三十九条", "第二百四十条", "第二百四十一条", "第二百四十二条", "第二百四十三条", "第二百四十四条", "第二百四十五条", "第二百四十六条", "第二百四十七条", "第二百四十八条", "第二百四十九条", "第二百五十条", "第二百五十一条", "第二百五十二条", "第二百五十三条", "第二百五十四条", "第二百五十五条", "第二百五十六条", "第二百五十七条", "第二百五十八条", "第二百五十九条", "第二百六十条", "第二百六十一条", "第二百六十二条", "第二百六十三条", "第二百六十四条", "第二百六十五条", "第二百六十六条", "第二百六十七条", "第二百六十八条", "第二百六十九条", "第二百七十条", "第二百七十一条", "第二百七十二条", "第二百七十三条", "第二百七十四条", "第二百七十五条", "第二百七十六条", "第二百七十七条", "第二百七十八条", "第二百七十九条", "第二百八十条", "第二百八十一条", "第二百八十二条", "第二百八十三条", "第二百八十四条", "第二百八十五条", "第二百八十六条", "第二百八十七条", "第二百八十八条", "第二百八十九条", "第二百九十条", "第二百九十一条", "第二百九十二条", "第二百九十三条", "第二百九十四条", "第二百九十五条", "第二百九十六条", "第二百九十七条", "第二百九十八条", "第二百九十九条", "第三百条", "第三百零一条", "第三百零二条", "第三百零三条", "第三百零四条", "第三百零五条", "第三百零六条", "第三百零七条", "第三百零八条", "第三百零九条", "第三百一十条", "第三百一十一条", "第三百一十二条", "第三百一十三条"]

/-- 语料内被引文档的条序表（只嵌实际被引的文档——体积控制）。-/
def table_Gz849442b3ec21 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条", "第一百五十六条", "第一百五十七条", "第一百五十八条", "第一百五十九条", "第一百六十条", "第一百六十一条", "第一百六十二条", "第一百六十三条", "第一百六十四条", "第一百六十五条", "第一百六十六条", "第一百六十七条", "第一百六十八条", "第一百六十九条", "第一百七十条", "第一百七十一条", "第一百七十二条", "第一百七十三条", "第一百七十四条", "第一百七十五条", "第一百七十六条", "第一百七十七条", "第一百七十八条", "第一百七十九条", "第一百八十条", "第一百八十一条", "第一百八十二条", "第一百八十三条", "第一百八十四条", "第一百八十五条", "第一百八十六条", "第一百八十七条", "第一百八十八条", "第一百八十九条", "第一百九十条", "第一百九十一条", "第一百九十二条", "第一百九十三条", "第一百九十四条", "第一百九十五条", "第一百九十六条", "第一百九十七条", "第一百九十八条", "第一百九十九条", "第二百条", "第二百零一条", "第二百零二条", "第二百零三条", "第二百零四条", "第二百零五条", "第二百零六条", "第二百零七条", "第二百零八条", "第二百零九条", "第二百一十条", "第二百一十一条", "第二百一十二条", "第二百一十三条", "第二百一十四条", "第二百一十五条", "第二百一十六条", "第二百一十七条", "第二百一十八条", "第二百一十九条", "第二百二十条", "第二百二十一条", "第二百二十二条", "第二百二十三条", "第二百二十四条", "第二百二十五条", "第二百二十六条", "第二百二十七条", "第二百二十八条", "第二百二十九条", "第二百三十条", "第二百三十一条", "第二百三十二条", "第二百三十三条", "第二百三十四条", "第二百三十五条", "第二百三十六条", "第二百三十七条", "第二百三十八条", "第二百三十九条", "第二百四十条", "第二百四十一条", "第二百四十二条", "第二百四十三条", "第二百四十四条", "第二百四十五条", "第二百四十六条", "第二百四十七条", "第二百四十八条", "第二百四十九条", "第二百五十条", "第二百五十一条", "第二百五十二条", "第二百五十三条", "第二百五十四条", "第二百五十五条", "第二百五十六条", "第二百五十七条", "第二百五十八条", "第二百五十九条", "第二百六十条", "第二百六十一条", "第二百六十二条", "第二百六十三条", "第二百六十四条", "第二百六十五条", "第二百六十六条", "第二百六十七条", "第二百六十八条", "第二百六十九条", "第二百七十条", "第二百七十一条", "第二百七十二条", "第二百七十三条", "第二百七十四条", "第二百七十五条", "第二百七十六条", "第二百七十七条", "第二百七十八条", "第二百七十九条", "第二百八十条", "第二百八十一条", "第二百八十二条", "第二百八十三条", "第二百八十四条", "第二百八十五条", "第二百八十六条", "第二百八十七条", "第二百八十八条", "第二百八十九条", "第二百九十条", "第二百九十一条", "第二百九十二条", "第二百九十三条", "第二百九十四条", "第二百九十五条", "第二百九十六条", "第二百九十七条", "第二百九十八条", "第二百九十九条", "第三百条", "第三百零一条", "第三百零二条", "第三百零三条", "第三百零四条", "第三百零五条", "第三百零六条", "第三百零七条", "第三百零八条", "第三百零九条", "第三百一十条", "第三百一十一条", "第三百一十二条", "第三百一十三条"]
def table_Tzydc222 : Array String := #["第一条", "第二条", "第三条", "第四条", "第五条", "第六条", "第七条", "第八条", "第九条", "第十条", "第十一条", "第十二条", "第十三条", "第十四条", "第十五条", "第十六条", "第十七条", "第十八条", "第十九条", "第二十条", "第二十一条", "第二十二条", "第二十三条", "第二十四条", "第二十五条", "第二十六条", "第二十七条", "第二十八条", "第二十九条", "第三十条", "第三十一条", "第三十二条", "第三十三条", "第三十四条", "第三十五条", "第三十六条", "第三十七条", "第三十八条", "第三十九条", "第四十条", "第四十一条", "第四十二条", "第四十三条", "第四十四条", "第四十五条", "第四十六条", "第四十七条", "第四十八条", "第四十九条", "第五十条", "第五十一条", "第五十二条", "第五十三条", "第五十四条", "第五十五条", "第五十六条", "第五十七条", "第五十八条", "第五十九条", "第六十条", "第六十一条", "第六十二条", "第六十三条", "第六十四条", "第六十五条", "第六十六条", "第六十七条", "第六十八条", "第六十九条", "第七十条", "第七十一条", "第七十二条", "第七十三条", "第七十四条", "第七十五条", "第七十六条", "第七十七条", "第七十八条", "第七十九条", "第八十条", "第八十一条", "第八十二条", "第八十三条", "第八十四条", "第八十五条", "第八十六条", "第八十七条", "第八十八条", "第八十九条", "第九十条", "第九十一条", "第九十二条", "第九十三条", "第九十四条", "第九十五条", "第九十六条", "第九十七条", "第九十八条", "第九十九条", "第一百条", "第一百零一条", "第一百零二条", "第一百零三条", "第一百零四条", "第一百零五条", "第一百零六条", "第一百零七条", "第一百零八条", "第一百零九条", "第一百一十条", "第一百一十一条", "第一百一十二条", "第一百一十三条", "第一百一十四条", "第一百一十五条", "第一百一十六条", "第一百一十七条", "第一百一十八条", "第一百一十九条", "第一百二十条", "第一百二十一条", "第一百二十二条", "第一百二十三条", "第一百二十四条", "第一百二十五条", "第一百二十六条", "第一百二十七条", "第一百二十八条", "第一百二十九条", "第一百三十条", "第一百三十一条", "第一百三十二条", "第一百三十三条", "第一百三十四条", "第一百三十五条", "第一百三十六条", "第一百三十七条", "第一百三十八条", "第一百三十九条", "第一百四十条", "第一百四十一条", "第一百四十二条", "第一百四十三条", "第一百四十四条", "第一百四十五条", "第一百四十六条", "第一百四十七条", "第一百四十八条", "第一百四十九条", "第一百五十条", "第一百五十一条", "第一百五十二条", "第一百五十三条", "第一百五十四条", "第一百五十五条"]
def tableOf : String → Option (Array String)
  | "gz-849442b3ec21" => some ownTable
  | "tz-ydc-222" => some table_Tzydc222
  | _ => none

structure InternalRefCtor where
  sourceArt : String
  sourceDoc : String
  targetDoc : String
  targetNo : String
  targetPos : Option Nat
  origin : String

/-- 语料内引用（target_doc 非空的全部 855 中之 2 处）。-/
def internalRefs : List InternalRef := [{ sourceArt := "gz-849442b3ec21#A137", sourceDoc := "gz-849442b3ec21", targetDoc := "gz-849442b3ec21", targetNo := "第一百三十三条", targetPos := some 132, origin := "intra-resolved" }, { sourceArt := "gz-849442b3ec21#A313", sourceDoc := "gz-849442b3ec21", targetDoc := "tz-ydc-222", targetNo := "第九条", targetPos := some 8, origin := "resolved" }]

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
