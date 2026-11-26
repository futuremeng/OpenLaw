# 设计：僵尸引用审计（stale-reference audit）

状态：P1（只读审计 + CLI）、P2（ref_flag 落库 + 桌面分诊面板）与
P3（发布流水线 -diff 红灯）已实施（2026-11-25）。本文是「引用失效审计」的唯一设计依据；实施时按本文分期落地，
改动一律回到本目录既有纪律：同一代码路径（库层 runner + 薄 CLI 壳）、机器不裁决、
诚实展示、批量先干跑。

灵感来源：lexifina/global-law 的 `dead_reference` 证书（引用指向已废止/已移动的条款，
且引文所在条文仍在生效 = 缺陷成立）。本审计把同一判据落到中文法规语料上，
并比它多一层证据：每条发现可反查官方 PDF 与 SHA-256（`document` + provenance 既有链路）。

## 1. 一句话命题与产出物

**命题**：现行有效的法规条文中，有 N 处对具体条文的引用，其指向的法规或条文在判定日
已经废止、改号或删除；每一条都有可复验的证书。

产出三层：

1. `findings.jsonl`——机器 flag 全集，每条带证书（§5）；
2. 计数与三分类报告（真实缺陷 / 预期内 / 误报，人工落判后）；
3. 每次语料发布重跑，对上一版 `findings.jsonl` 出增量（新增缺陷即红灯，
   与 `validate_log` 同一思路）。

判定是机械的，**不是法律意见**。缺陷与有意过渡的区分由人工落判（§6），机器一律 pending。

## 2. 判定规则（证书判据）

对每一条**引用** `c`（所在条文 = 引用方，被引法规名 + 条号 = 被引方）：

```
CITING_IN_FORCE(c)  在判定日 T（= 语料发布日，非本机时间）：
                    引用方所在版本区间 [effective_date, expire_date) 命中 T，
                    且引用方所在法规 law_status ∈ {现行有效, 已修改}
CITED_GONE(c)       被引法规在 T 的 law_status = 已废止（现行版本区间为空），或
                    被引法规在 T 有现行版本、但该版本内不存在所引条号
DEFECT(c)           CITING_IN_FORCE ∧ CITED_GONE
```

与 global-law `RefFlag.certified_sound` 同构：引文仍生效 + 所指已不在 = 缺陷成立。
其余情形按 §7 的 kind 分桶，**不得**为减少桶外条目而放宽 DEFECT。

条号比对按**数字**（`parse.ArticleNumber`），写法差异（阿拉伯/汉字）不构成缺陷——
沿用 `matchArticleByNumber` 的既有口径。

## 3. 引用模式清单（封闭句式集）

从高置信句式起步，宁缺毋滥；每类给出识别式与判定层级。

| 模式 | 句式 | 判定层级 | 说明 |
|---|---|---|---|
| P1 | `《X》第N条`、`《X》第N条第M款`、`《X》的X条` | 条级 | 复用 `bookTitleRe` + `articleMarkRe`（validate/parsecite.go） |
| P2 | `《X》有关规定`、`《X》的规定`（无条号） | 法级 | 只判被引**法规整体**是否已废止 |
| P3 | `《X》的规定。第N条` 等跨句邻接 | v2 | v1 不判，如实计入「句式外引用未覆盖」 |
| 排除 | 「前款」「前一款」「本条」「本法」 | — | 条内/法内自指，不是跨法引用 |
| 排除 | 引用方 `article_no='全文'` 或 `parser_version LIKE '%+whole'` | — | 修改/废止决定里的引用是**有意**引用被废对象 |
| 排除 | `lang ≠ zho`（EU 通道）、`article_no LIKE 'Article%'` | — | 条号体系不同，v1 排除并如实声明 |

法名解析一律走 `ResolveNamedVersion(db, X, T)`：

- 唯一命中 → 进入条级判定；
- 多候选（OL-1010）→ kind=`ambiguous`，**并列候选进证书，不自动采信**；
- 库内无名（OL-1001）→ kind=`unresolved`——这只说明**语料覆盖不足**，
  绝不能计入缺陷计数，报告中单列（诚实展示）。

## 4. 判定流程与 SQL 底稿

### 4.1 遍历引用方

```sql
-- T = 语料发布日（取自 pack manifest / meta，不得用 time.Now()）
SELECT a.article_id, a.version_id, a.article_no, a.content,
       v.effective_date, v.expire_date, l.law_id, l.name
FROM article a
JOIN law_version v ON v.version_id = a.version_id
JOIN law        l ON l.law_id     = v.law_id
WHERE v.effective_date <= :T
  AND (v.expire_date IS NULL OR v.expire_date > :T)          -- CITING_IN_FORCE
  AND a.parser_version NOT LIKE '%+whole'                     -- 排除决定/公告类
  AND COALESCE(a.lang, 'zho') = 'zho';
```

命中数 = 现行条文库（约几万条，一次正则遍历即可，无需 FTS）。

### 4.2 被引方状态

```sql
-- 被引法规现行状态（law_status 五态，直接复用视图）
SELECT status FROM law_status WHERE law_id = :cited_law_id;

-- 被引法规版本链快照（证书 history 字段）
SELECT v.version_id, v.version_no, v.effective_date, v.expire_date, d.doc_id, d.sha256
FROM law_version v JOIN document d ON d.doc_id = v.doc_id
WHERE v.law_id = :cited_law_id ORDER BY v.effective_date;

-- 所引条号在现行版本内是否存在（数字比对兜底见 matchArticleByNumber）
SELECT a.article_id FROM article a
JOIN law_version v ON v.version_id = a.version_id
WHERE v.law_id = :cited_law_id
  AND v.effective_date <= :T AND (v.expire_date IS NULL OR v.expire_date > :T)
  AND a.article_no = :article_no;
```

### 4.3 kind 判定顺序

| 顺序 | 条件 | kind | 计入缺陷？ |
|---|---|---|---|
| 1 | 法名多候选 | `ambiguous` | 否（人工消歧另计） |
| 2 | 法名库内无 | `unresolved` | 否（覆盖问题，另节披露） |
| 3 | 被引法规 law_status=已废止 | `cited_law_repealed` | **是** |
| 4 | 被引法规=未知/无版本链 | `cited_status_unknown` | 否（缺证据） |
| 5 | 被引法规有现行版本、条号在现行版本不存在、**但在某历史版本存在** | `cited_article_moved` | **是**（改号/并入/删条） |
| 6 | 同上、条号从未存在于任何版本 | `cited_article_missing` | **是**（条号本身引错） |
| 7 | P2 法级：被引法规已废止 | `cited_law_repealed`（law-level） | **是** |
| 8 | 其余（条号存在） | 不 flag | — |

被引法规现行版本 `effective_date > T`（尚未生效）单独 kind=`cited_not_yet`，v1 只报告。

## 5. 证书 schema（findings.jsonl 每行）

```jsonc
{
  "flag_id": "sha1(citing.article_id|cited.law_id|cited.written_article_no|kind)",
  "kind": "cited_article_moved",
  "tool": { "checker": "openlaw-refcheck/0.1.0", "corpus_release": "...", "schema_version": 11, "T": "2026-11-01" },
  "citing": {
    "law_id": "...", "law_name": "...", "version_id": "...",
    "version_interval": ["2021-01-01", null],
    "article_id": "...", "article_no": "第四十五条",
    "quote_span": { "start": 128, "end": 170, "text": "依照《中华人民共和国治安管理处罚法》第六十三条的规定" },
    "doc_id": "...", "sha256": "..."
  },
  "cited": {
    "written_name": "治安管理处罚法",
    "resolved_from": "alias|corpus-name|book-title",
    "law_id": "...", "law_status_at_T": "已修改",
    "written_article_no": "第六十三条", "article_number": 63,
    "current_article": { "exists": false, "searched_version_id": "..." },
    "last_version_having_it": { "version_id": "...", "effective": "2013-01-01", "expire": "2026-01-01", "doc_id": "...", "sha256": "..." }
  },
  "history": [ { "version_no": "...", "effective_date": "...", "expire_date": "...", "doc_id": "..." } ],
  "blame": {
    "changed_by": { "law_id": "...", "name": "关于修改…的决定", "doc_id": "...", "relation": "修改", "confirm_status": "confirmed|pending" },
    "note": ""   // relation 缺失或 pending 时如实写「归因未确认」，不得留空当无
  },
  "triage": { "verdict": null, "reviewer": null, "reason": null, "at": null }
}
```

要点：

- **反查锚点齐备**：citing 与 cited 两侧都有 `doc_id`+`sha256`，点击回官方 PDF——
  这是比 global-law（证书只到语料记录）多的一层；断链（OL-1006）时该 flag
  降级为「证据不足」，不得进缺陷计数。
- **blame** = global-law 的 git blame 等价物：被引目标的版本边界由哪部法写成，
  从 relation(修改/废止, based_on_doc_id) 取；relation 是 pending 或未挂时，
  归因照实标注 pending/缺失。
- `quote_span` 存原文偏移与原文句，供界面定位。

## 6. 分诊（triage）流程

1. **机跑**：`openlaw-refcheck`（默认只读，见 §8）→ 计数 + findings.jsonl。
2. **人判**：逐条或批量给三分类之一，**必须署名 + 结论依据**，全程写审计：
   - `defect`——真实缺陷（该回头改的是**引用方**文本）；
   - `intended`——预期内：过渡条款、「此前/废止前/原按照…执行」类时间错位引用；
   - `false_positive`——解析错误：把引文中的引文当引用、把「原《X》」当现行引用等。
   批量流转先干跑计数（BulkPreview 纪律）。
3. **复核面线索**：条文文本命中「原按照/此前/施行前/过渡/同时废止」等词时，
   在 flag 上预标 `hint=intended_candidate`，只作提示，不改 kind、不改计数。
4. **落判持久化**（P2，schema v12 加法式新增）：

```sql
CREATE TABLE IF NOT EXISTS ref_flag (
  flag_id     TEXT PRIMARY KEY,
  kind        TEXT NOT NULL,
  citing_article_id TEXT NOT NULL REFERENCES article(article_id),
  cited_law_id      TEXT REFERENCES law(law_id),
  verdict     TEXT,                    -- defect|intended|false_positive|NULL(=pending)
  reviewer    TEXT,                    -- 空 = 仅机器建议，界面必须显示「待复核」
  reason      TEXT,
  reviewed_at TEXT,
  corpus_release TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ref_flag_log ( ... );   -- 与 region_log 同构，batch 可 -undo
```

机器重跑**只 upsert 机器列**（kind/hint/flag 存在性），WHERE 含
`reviewer IS NULL`——人工结论不被重跑推翻（与 region 写入守卫同纪律）。

## 7. 头条数字的口径

- **缺陷数** = verdict=defect 的 flag 数（机跑阶段报「候选 N 处」，落判后才报最终数）；
- 报告必须同时给出五桶：defect / intended / false_positive / ambiguous / unresolved，
  并写明 unresolved 反映的是**语料覆盖**而非法律本身——两回事不得混计；
- 复跑增量：`-diff prev.jsonl` 报「新增 N / 消失 M」，新增即红灯，
  blame 指向写入它的法——这是「检查成为测试套件」的落点。

## 8. 代码落位与 CLI

- `validate/refcheck.go`（库层 runner，桌面端与 CLI 同一代码路径；只读，不开事务）；
- `cmd/openlaw-refcheck/main.go`（薄壳）：

```
openlaw-refcheck [-T 2026-11-01] [-out findings.jsonl] [-html report.html]
                 [-kind cited_article_moved,...] [-law <id>] [-limit N]
                 [-diff prev.jsonl]
```

默认**只读、试采语义**：不写 SQLite（盘点层与导入层分离，同 openlaw-scan）；
P2 才有 `-apply` 落 ref_flag。报告 HTML 首节即计数与三分类，缺失桶给补采指引。

## 9. 护栏与 Limits（报告必附）

- 解析有损：跨句引用（P3）、无书名号引用不覆盖，比例如实报「未覆盖引用估计」；
- 引文中的引文（「原文：《X》第N条修改为…」）会误命中——靠分诊 false_positive
  出口，不在 v1 加脆弱的引文检测；
- 目标法未入库 ≠ 已废止：unresolved 单列，绝不进缺陷；
- law_status=未知（无版本链）的目标不参与判定；
- whole 全文即一节、EU/英文通道不参与判定；
- 本审计不构成法律意见；落判由复核人署名负责，机器不裁决；
- T 用发布日语义，历史条文中指向「当时有效」的引用不在判定范围。

## 10. 分期

- **P1（一次可完成，出数）**：validate/refcheck + cmd/openlaw-refcheck +
  P1/P2 句式 + kind 表全量 + findings.jsonl + HTML 报告；离线临时语料 fixtures：
  废止链（A 引 B，B 已废）、改号链（C 引 B 第25条，B 修改后并入第22条）、
  条号从未存在、多候选别名、whole 排除、断链降级——各一测试。
- **P2**：ref_flag/ref_flag_log 落库 + 桌面「引用审计」面板（三分类落判、
  干跑批量、署名纪律、`binding_test.go` 契约同步）。
- **P3**：接入发布流水线——每次 pack 发布自动跑 `-diff`，新增缺陷阻断发布；
  报告页可点回官方 PDF。（已实施 2026-11-25：判据 `validate.RefGate` 只数新增里的
  缺陷候选，CLI 退出码 0=通过 / 2=错误 / 3=红灯；发布接线见 release-process.md §3
  与 `make refcheck-gate`；HTML 报告新增问题明细节，留证链接按 document.file_path
  以报告为基准解相对路径。）

验收门禁按 AGENTS.md：全量验证命令 + 新行为带同包离线测试。
