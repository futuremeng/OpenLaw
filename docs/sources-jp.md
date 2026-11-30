# JP 法域法规来源调研与开通设计（sources-jp）

> 法域码 `JP`。来源为数字厅 e-Gov 法令検索（laws.e-gov.go.jp），照录原文；
> 法域显示名与层级名一律取来源原文（AGENTS.md 跨法域话术口径）。
> 本文是通道调研记录，入库前拍板点见 §6。

## 1. 通道总览（已核实）

| 入口 | 实测结果 | 自动化可用性 |
|---|---|---|
| **bulk**：`https://laws.e-gov.go.jp/bulkdownload?file_section=1&only_xml_flag=true` | ✅ 200，≈285 MB 单一 zip（法令 API v2 规范正文内官方给出此 URL） | ✅ 唯一批量路径 |
| **法令 API Version2**：`https://laws.e-gov.go.jp/api/2/`（spec：`/api/2/swagger-ui/lawapi-v2.yaml`，v2.1.139） | ✅ `/laws` 枚举、`/law_revisions/{id}` 历史、`/law_data/{id}` 正文（XML/JSON）、`/attachment/{revision_id}` 附件，无需鉴权；`limit` 1000 实测生效 | ✅ 枚举/元数据/废止法正文补齐 |
| 网页 `laws.e-gov.go.jp` | 无 robots.txt（该路径返回 SPA HTML，**无任何 robots 规则**；批量与 API 为官方明示通道） | ⚠️ 不需要：bulk+API 已覆盖，SPA/internal-api 不是公开契约 |
| e-Gov 门户 `www.e-gov.go.jp` | 默认 UA 遭 WAF 拦（「アクセスがブロックされています」403） | ❌ 门户页不作为数据源 |
| 法令API Version1 `laws.e-gov.go.jp/api/1/lawdata/` | ❌ 端点存在但对有效 law_id 亦回「取得結果が０件」（2026-11-30 实证，V2 上线后 V1 已死） | ❌ 已证伪，勿再尝试 |
| `elaws-api.digital.go.jp` | ❌ 连接失败（curl 000，当日） | ❌ 未证可用 |

**已证伪入口（勿再尝试）**：`/api/1/law_search/list`、`/api/1/law_data/`（404）；
V1 `lawdata`（0 件）；旧站 `elaws.e-gov.go.jp/document?lawid=` 301 →
`laws.e-gov.go.jp/document?lawid=`（law_id 制式不变，仅站点迁移）。

## 2. bulk 包与清单（2026-11-30 取证）

- 单一 zip `jp_bulk_all_xml.zip`（data/incoming/jp/，不入仓）：
  **285,520,145 B，sha256 `393344be1068785027e21d7ffc5f2f5eeda63cdfc35d472429a257feb5de23f9`**；
  响应头无 Last-Modified（动态生成），zip 内条目时间戳 2026-11-29 15:01–15:03（日次构建）。
- 内部结构：`all_law_list.csv`（5.9 MB 清单，10,379 数据行）+
  **10,379 个目录 × 1 XML**，目录/文件名均为 `law_revision_id`
  （`<law_id>_<改正施行日YYYYMMDD>_<改正元revision_id或0串>`）。
- CSV 列（原文）：法令種別 / 法令番号 / 法令名 / 法令名読み / 旧法令名 / 公布日 /
  改正法令名 / 改正法令番号 / 改正法令公布日 / 施行日 / 施行日備考 / 法令ID /
  本文URL / 未施行。日期为和历原文（「明治五年十一月九日」式）。
- 替代切片：`file_section=2&category_cd={N}` 按分类（宪法/刑事…50 类）、
  `file_section=3&update_date=YYYYMMDD` 近三个月增量。本期用不到。

## 3. 规模对账（API × registdb × CSV 三方互证）

- `/api/2/laws` 注册总数 **9,579**：repeal_status None 9,008 / Repeal 427 /
  Expire 38 / LossOfEffectiveness 106。
- 种别分布（/laws total_count）：法律 2,166 / 政令 2,449 / 府省令 4,456 /
  勅令 74 / 規則 454 / 憲法 1（law_type 枚举 Constitution/Act/CabinetOrder/
  ImperialOrder/MinisterialOrdinance/Rule/Misc，Misc 实测 0）。
- registdb 页（DB登録法令数）现行/废止与上表逐项吻合
  （现行 8,995 + 废止·失効·実効性喪失 571 + 差 13，见下条）。
- **bulk zip 只含现行法**：CSV unique 法令ID 8,995，按种别与 registdb
  「現行法令数」逐一相等（法律 2,102 / 政令 2,314 / 府省令 4,103 / 勅令 66 /
  規則 409 / 憲法 1）；含多重改訂 761 法（多出版本 1,384 行，共 10,379）。
- 对账留异：/laws 现行（None）9,008 − CSV 8,995 = **13 条**差异；
  废止侧 571 条在 bulk 无任何 XML。两笔差异入库时逐条实证补齐，不得默默吞掉。
- 废止法正文可得性：`/api/2/law_data/<law_revision_id>` 对废止法实测 200 且
  含 law_full_text（1908 年废止的明治十三年刑法样本）→ 571+13 条可逐条补齐。

## 4. 法令 XML 结构（已抽样验证）

- 根 `<Law Era Lang LawType Num Year PromulgateMonth PromulgateDay>`（属性式元数据），
  下 `<LawNum>`（法令番号原文）→ `<LawBody>` → `<LawTitle Kana Abbrev>`、
  `<MainProvision>`（`<Article Num><ArticleCaption?><ArticleTitle>…
  <Paragraph Num><ParagraphNum>（N）<ParagraphSentence><Sentence>本文…</Sentence>
  </ParagraphSentence>` / `<Item Num><ItemSentence><Column Num><Sentence>…`）、
  附則为 `<EnactmentProvisions>`，改正法 XML 内另有 `<AmendmentProvisions>`
  （别法の改正条文案内），附則番号 `<SupplProvisionLabel>` 原文照录。
- **正文位置实证（2026-11-30 入库后回查）**：句子文本在 `<Sentence>` 子元素内
  （可嵌 `<Br>` 换行），对容器直接取 chardata 会丢失全部本文——解析层改取
  容器 innerxml 展平（每段 CharData 照录成行）；首次入库的 3 法已删除重入。
- 条号语义：`Article Num="N"` → 「第N条」；第/項/号层级在句内编号。

## 5. 数据模型映射（拟）

- **一章 = 一个 law**：`law_id jp_<law_id 小写>`；**doc_id 为版本级**
  `jp_<law_revision_id 小写>`（每版一 document，多版天然落 law_version；
  doc_id 在库拒覆盖 = 版级幂等；HK 每章一版、JP 每法 N 版）。
- law_version.version_no = `law_revision_id 小写`；effective_date 取施行日
  （rev_id 内置 × CSV 和历换算 × API 三方互证，同日多版 fail-closed）。
- **未施行版不入库**（CSV「未施行」列「○」，与未来施行日实测一一对应：
  1,377 版 / 757 法）：e-Gov 于施行日当日才合并同日多改正，合并前文本未定；
  已施行版同日多版 = 真冲突转人工（实测 0 例）。尾个已施行版 expire 取最早
  未来施行日（该日起本文失效为来源明示事实），其后区间如实留缺；
  未施行文本在 bulk 包留证，施行日后补采（报告逐法 skip_future 计数列明）。
- effect_level 拟新增六层（**schema v18**，改 CHECK 属十二步重建，迁移前自动备份）：
  `JP憲法` / `JP法律` / `JP政令` / `JP勅令` / `JP府省令` / `JP規則`——
  照录来源法令種別原文（宪法 1、法律、政令、勅令、府省令、規則），
  太政官布告/達等旧法形式由来源自行归入 法律/政令 并在法令番号原文体现，
  机器不重新定性；前缀为防撞值技术标识（TW/HK 先例，§design-multi-jurisdiction §2）。
- lang `jpn`；公布日→publish_date（和历原文换算 ISO，确定性换算非推断，
  推断标注同 HK `effective_date_inferred` 口径）；repeal_status/repeal_date
  入版本失效标注与右开区间（None→现行；Repeal/Expire→失效照录；
  LossOfEffectiveness→标注「実効性喪失」原文）；CSV「未施行」列→不入库
  （见上条拍板）；「repeal 却有未来版」两源相左 = conflict 转人工。
- 一律 `confirm_status=pending`，人工复核闸口不因法域新增而放宽。

## 6. 入库前置拍板点（用户，2026-11-30 已拍板）

1. 范围：现行 8,995 法（10,379 版）之外，**571+13 条废止/失効/异态条目都收**
   （已拍板：逐条 `law_data` 限速取正文留证 ≥2s/条，≈20 分钟；
   TW「已终止條約協定也收」先例）。
2. 多版本：在包全部已施行版一次入 law_version（已拍板：都收）；
   未施行版（○）不入库（施行日合并后补采），同日未施行多版不算冲突。
3. effect_level 六层定名与 schema v18 重建（已拍板：按来源自行归类，§5）。

## 7. 实查记录

- 2026-11-30：laws.e-gov.go.jp 无 robots 规则确认（robots.txt 路径返回 SPA HTML）；
  V1 lawdata 0 件证伪；V2 spec（lawapi-v2.yaml）入档 /api/2/swagger-ui/；
  bulk 全量下载留证（sha256 见 §2）；`/laws?limit=1000` 生效实测；
  种别/repeal_status 枚举对账（§3）；registdb、bulkdownload 静态页解析；
  废止法（明治十三年刑法）law_data 正文可得实测。
- 许可取证（同日，浏览器渲染读取 /terms）：利用規約载明版权归数字厅，
  无特别标注时适用**公共数据利用規約 PDL 1.0**；利用须**出典记载**
  （出典例「e-Govポータル」式），编辑加工需另行标注且不得冒充官方发布形态。
  入库展示层按此登记来源标注；SPA 条款页取证方式入档以免复发。
- 2026-11-30 入库期实证修正两处（入坑账）：
  1. **law_data 端点为路径参数** `/api/2/law_data/<law_revision_id>?response_format=xml`；
     query 式 `?law_revision_id=` 实测 404（早期调研误记，首轮补采全部 404 暴露）。
  2. **句子正文在 `<Sentence>` 子元素**（见 §4），首轮 3 法入库正文丢文，
     已按「拆 FTS 触发器→单遍批删→重建」流程清零重入。
- 同日实证：未施行「○」标记与未来施行日双向一一对应（1,377 版/757 法，
  0 失配）；已施行版同日多版全库 0 例；「repeal 却有未来版」0 例。
- 2026-11-30 全量重跑实证（第二轮，入坑账续）：
  1. **law_data 留证层带 `<law_data_response>` 包装层**，内层
     `<law_full_text>` 才嵌 `<Law>`（zip 条目为纯 Law 原文）；首轮补采侧
     570 法因此报 expected element type `<Law>`。入库层按
     `jpUnwrapLawData` 拆包装解析，落盘留证保持 raw 原样；
     `<law_revision_id>` 与请求 full 不符 = 留证错位 fail-closed。
  2. **API law_type 存在复合自署**（「Act,CabinetOrder」16 例、
     「Act,ImperialOrder」3 例、「Act,MinisterialOrdinance」2 例）：
     CSV 种别值命中拆集即两源相容，消掉 21 例 conflict。
  3. **废止标记版（施行=废止同日）分区**：目录侧 584 法不在 CSV，其中
     463 法的现行修订即 e-Gov 废止标记版（amendment_type 8/3，
     施行日 == repeal_date，左闭右开零区间）；机读层无法取到原版正文
     （实证：`/api/2/laws?law_id=` 仅返回现行版 total=1；
     `law_data/<law_id>_公布日_15␀0串` 404；/api/2 无枚举修订史的搜索端点）。
     按 TW 同日废止判例（2026-11-29）机器不裁决：不臆造次日失效日、
     不置空 expire 假装仍生效——该版不入库，报告 conflict 行转人工，
     标记版正文留证 lawdata 层；有前版链时尾版 expire 按该日截止（已在库
     缺失时幂等补截止）。带正文的标记版（非摘录体）作为后续人工补录候选。
  4. `MainProvision Extract="true"` 不是摘录信号：zip 内 278 个已入库版带此
     属性但条文数与邻版相当（实测 >4× 缩减 0 例）；仅废止标记版侧 11 例为
     真摘录体（改正法别表切出）。
- 全量入库结果（2026-11-30，幂等重跑）：目录 9,579 法；入库 9,102 法/
  9,112 版/460,882 条（pending，FTS 与 article 一致，integrity_check ok）；
  conflict 463（均为废止标记版，见上）；skip_future 14（整法未施行）；
  failed 0。
