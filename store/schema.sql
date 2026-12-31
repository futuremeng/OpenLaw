-- OpenLaw SQLite 模式（开发文档 13.1、13.2）
-- 幂等：全部 IF NOT EXISTS；迁移策略见 store/migrate.go
PRAGMA foreign_keys = ON;

-- 元信息（模式版本等）
CREATE TABLE IF NOT EXISTS meta (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

-- law 法规主表（v2：新增 eli/celex 欧盟标识列；effect_level 扩展欧盟类别；
-- v4：新增地域标引 5 列，见 docs/design-region-write.md §3；
-- v7：新增法域列 + effect_level 扩展美国类别，见 docs/design-multi-jurisdiction.md；
-- v15：effect_level 扩展 TW 法域五级，见 docs/sources-tw.md §5；
-- v16：effect_level 扩展 TW條約協定（Y 系列條約協定单元），见 docs/sources-tw.md §5；
-- v17：effect_level 扩展 HK 法域三级（主法例/附屬法例/文件），见 docs/sources-hk.md §5；
-- v18：effect_level 扩展 JP 法域六级（憲法/法律/政令/勅令/府省令/規則），见 docs/sources-jp.md §5；
-- v19：effect_level 扩展 VN 法域十二级（宪法/法典/法律/法令/决议/政令/决定/指示/通报/联合通报/合并文本/公函），见 docs/sources-vn.md §5）
-- v20：effect_level 扩展 VN行政文书（来源自署非规范文件树 VBHC，见 docs/sources-vn.md §5/§7.5）
-- v21：law_version 时效 CHECK 放宽为 expire_date >= effective_date，允许同日零区间
-- （公布即同日废止如实入库，见 docs/sources-tw.md §7.6、docs/sources-vn.md §8 拍板 2026-12-02）
-- v22：effect_level 扩展 NMPA 四类（规范性文件/公告通告/政策解读/征求意见稿，栏目自署照录，见 docs/sources-nmpa.md §4）
-- v23：effect_level 扩展 VN 十四级（vbpl.vn 平铺历史归类 17 类实查逐项对应，见 docs/sources-vn.md §7.8）
-- v24：effect_level 扩展美国州法两级（州法律/州规章，NY 州法通道落地，见 docs/sources-states.md §1）
CREATE TABLE IF NOT EXISTS law (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约','VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议','规范性文件','公告通告','政策解读','征求意见稿','州法律','州规章','总统文书')), -- v15 扩展 TW 五级、v16 扩展條約協定、v17 扩展 HK 三级、v18 扩展 JP 六级、v19 扩展 VN 十二级、v20 扩展 VN行政文书、v22 扩展 NMPA 四类、v23 扩展 VN 十四级、v24 扩展州法两级、v25 扩展总统文书
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,      -- 欧盟 European Legislation Identifier（docs/sources-eu.md）
  celex TEXT,    -- 欧盟 CELEX 编号
  -- v7 法域：CN=中国 EU=欧盟 US=美国；空 = 法域未标注（界面必须如实显示）。
  -- 刻意不加 CHECK（同 v4 地域列策略）：取值合法性放应用层与门禁测试，
  -- 法域加列走纯 ALTER，不为此再重建表。
  jurisdiction TEXT,
  -- v4 地域标引：机器建议与人工落判共用同一组列，靠 region_source/region_reviewer 区分。
  -- 空 = 地域未标注，界面必须如实显示，不得留白或渲染占位。
  -- 刻意不加 CHECK、不重建表（v2/v3 改 CHECK 需重建表，风险高）：取值合法性放应用层与门禁测试。
  region_code TEXT,         -- GB/T 2260 区划码（与 geo 包一致）；空 = 未标注
  region_source TEXT,       -- auto（真实坐标判定）|manual（人工）|trial（试判定）
  region_rule TEXT,         -- 依据与规则号，如 name-prefix(R1)
  region_reviewer TEXT,     -- 人工落判署名；空 = 仅机器建议，界面须显示「机器建议 · 待复核」
  region_reviewed_at TEXT,  -- 人工落判时间
  -- v11 部门法标引与文档形态（docs/design-taxonomy.md §4）：subject_* 五列与 region_*
  -- 完全同构（auto|manual|trial|pack；reviewer 空 = 仅机器建议）；doc_form 为机器判定
  -- 单列（全自动，无人工落判）。空 = 未标注，界面必须如实显示，不得留白或渲染占位。
  -- 刻意不加 CHECK（同 v4/v7 策略）：取值合法性放应用层与门禁测试。
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT
);

-- document 原始文档与溯源（开发文档 4.3；MD5 仅判下载损坏，SHA-256 为防篡改依据）
-- v5：+confirm_source（复核结论出自谁：agent=智能体自审核，human=人工落判；
-- 空=历史数据或未经复核）。诚实展示纪律：界面必须区分「智能体确认」与「人工确认」，
-- 不得把智能体确认渲染成人工复核。取值合法性放应用层（刻意不加 CHECK，与 v4 地域列同策略）。
CREATE TABLE IF NOT EXISTS document (
  doc_id TEXT PRIMARY KEY,
  file_name TEXT NOT NULL,
  file_path TEXT NOT NULL,          -- 相对数据目录，如 pdf/<doc_id>.pdf
  file_size INTEGER NOT NULL,
  sha256 TEXT NOT NULL,
  hash_algo TEXT NOT NULL DEFAULT 'SHA-256',
  hash_computed_at TEXT NOT NULL,
  source_url TEXT,
  source_type TEXT,
  is_gongbao INTEGER NOT NULL DEFAULT 0,
  publish_date TEXT,
  ocr_used INTEGER NOT NULL DEFAULT 0,
  ocr_confidence REAL,
  confirm_status TEXT NOT NULL DEFAULT 'pending'
    CHECK (confirm_status IN ('confirmed','pending','rejected')),
  lang TEXT NOT NULL DEFAULT 'zho',  -- 文本语言（ISO 639-3；欧盟 24 语同等作准，v2）
  confirm_source TEXT,               -- v5：agent|human；空=历史/未复核
  group_code TEXT                    -- v14：沿革组归并键；同一组内的草案/正式版/修订版共享；空=未归并（不编假数据）
);

-- law_version 版本表（时效左闭右开 [effective_date, expire_date)，未失效留 NULL，不用 9999 占位）
-- v21：expire == effective 为零区间 [X,X)：该版任何日从未生效（来源自署公布即同日
-- 废止，拍板 2026-12-02），效力状态层无关系佐证时如实 UNKNOWN 待人工，不猜。
CREATE TABLE IF NOT EXISTS law_version (
  version_id TEXT PRIMARY KEY,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  version_no TEXT NOT NULL,
  effective_date TEXT NOT NULL,
  expire_date TEXT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  is_gongbao INTEGER NOT NULL DEFAULT 0,
  application_date TEXT,             -- 欧盟「适用日」（≠生效日，v2；中国法留空）
  lang TEXT NOT NULL DEFAULT 'zho',  -- 版本正文语言（v2）
  version_stage TEXT NOT NULL DEFAULT '正式' CHECK (version_stage IN ('草案','正式','修订')),  -- v14：该版本在沿革组中的阶段；历史数据默认「正式」，缺口如实显示「版本阶段未标注」
  version_seq INTEGER,                 -- v26：版本序（同法版本链内 1..n 升序；NULL=未编序，如实显示不造数）。
                                       -- 仅版本链入账法编序（COMPS 同号异文本定档 / EO 同号重刊），单版本法保持 NULL；
                                       -- 依据与生效区间在 provenance/notes 逐包照录，不猜。
  UNIQUE (law_id, version_no),
  CHECK (expire_date IS NULL OR expire_date >= effective_date)
);

-- article 条文表（parser_version 强制版本化，开发文档 7）
CREATE TABLE IF NOT EXISTS article (
  article_id TEXT PRIMARY KEY,
  version_id TEXT NOT NULL REFERENCES law_version(version_id),
  article_no TEXT NOT NULL,
  content TEXT NOT NULL,
  md_path TEXT NOT NULL,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  parser_version TEXT NOT NULL,
  UNIQUE (version_id, article_no)
);

-- element 构成要件表
-- v8（OL-2，docs/tasks-opencourt-bridge.md）：+confirm_status——导入的要件一律 pending，
-- 人工确认后才 confirmed（机器不裁决）。刻意不加 CHECK（同 v4/v7 策略：取值合法性放
-- 应用层与门禁测试，加列走纯 ALTER 不重建表）。取值 pending|confirmed|rejected。
CREATE TABLE IF NOT EXISTS element (
  element_id TEXT PRIMARY KEY,
  article_id TEXT NOT NULL REFERENCES article(article_id),
  case_type TEXT NOT NULL,
  name TEXT NOT NULL,
  description TEXT,
  how_to_attack TEXT,
  confirm_status TEXT NOT NULL DEFAULT 'pending'
);

-- case_fact 案件事实表（状态：已支撑/缺证据/相互矛盾）
CREATE TABLE IF NOT EXISTS case_fact (
  fact_id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL,
  description TEXT NOT NULL,
  element_id TEXT REFERENCES element(element_id),
  evidence TEXT,
  status TEXT NOT NULL DEFAULT 'unsupported'
    CHECK (status IN ('supported','unsupported','conflict'))
);

-- relation 关系表（不自动采信，默认 pending 待人工确认）
CREATE TABLE IF NOT EXISTS relation (
  src_law_id TEXT NOT NULL REFERENCES law(law_id),
  dst_law_id TEXT NOT NULL REFERENCES law(law_id),
  relation_type TEXT NOT NULL CHECK (relation_type IN ('修改','废止','解释','配套','依据')),
  based_on_doc_id TEXT REFERENCES document(doc_id),
  confirm_status TEXT NOT NULL DEFAULT 'pending',
  PRIMARY KEY (src_law_id, dst_law_id, relation_type)
);

-- conflict 冲突表（多源不一致并列记录，不自动采信任一方）
CREATE TABLE IF NOT EXISTS conflict (
  conflict_id INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  article_no TEXT,
  source_a TEXT,
  source_b TEXT,
  diff_summary TEXT,
  found_at TEXT NOT NULL,
  handle_status TEXT NOT NULL DEFAULT 'open'
    CHECK (handle_status IN ('open','resolved','ignored'))
);

-- import_log 导入日志
CREATE TABLE IF NOT EXISTS import_log (
  import_id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_id TEXT REFERENCES document(doc_id),
  source_url TEXT,
  file_path TEXT,
  file_size INTEGER,
  sha256 TEXT,
  http_status INTEGER,
  content_type TEXT,
  result TEXT NOT NULL CHECK (result IN ('success','failed','rolled_back')),
  reason TEXT,
  created_at TEXT NOT NULL
);
-- review_log 人工确认审计（confirm 流程）：谁在何时依据什么把哪个文档确认/驳回/重置。
-- 批量确认必须写明过滤条件与理由；绝不允许无审计痕迹的整库确认。
CREATE TABLE IF NOT EXISTS review_log (
  review_id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  action TEXT NOT NULL CHECK (action IN ('confirm','reject','reset')),
  from_status TEXT NOT NULL,
  to_status TEXT NOT NULL,
  reviewer TEXT NOT NULL,
  reason TEXT,
  created_at TEXT NOT NULL
);

-- agent_log 智能体自审核留痕（v5，docs/design-agent-review.md）。
-- 与 review_log 并列而非复用：review_log 记「状态流转」（谁把条目从什么改成什么），
-- agent_log 记「智能体每次审核的完整结论」（分类建议 + 审核裁决 + 置信度），
-- 无论是否落判都留痕——例外队列、纠正界面与事后抽查都以它为依据。
-- classify/audit 为两智能体的原始 JSON 结论（诚实留证，不做美化）。
CREATE TABLE IF NOT EXISTS agent_review (
  review_id   INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_id      TEXT NOT NULL REFERENCES document(doc_id),
  verdict     TEXT NOT NULL CHECK (verdict IN ('confirm','escalate')),
  confidence  REAL NOT NULL,          -- 审核智能体置信度（0–1）
  classify    TEXT NOT NULL,          -- 分类智能体结论 JSON
  audit       TEXT NOT NULL,          -- 审核智能体结论 JSON
  model       TEXT NOT NULL,          -- 使用的模型标识（如实记录）
  created_at  TEXT NOT NULL
);

-- region_log 地域标引审计（law 级，docs/design-region-write.md §3）。
-- 与 review_log 并列而非复用：review_log 外键是 doc_id（文档级复核），
-- 地域是法规级判定——正文已复核 ≠ 地域已复核，两者不得混同。
-- 机器写入 actor 固定为 openlaw-region 且 region_reviewer 留空；人工落判必须署名 + 依据。
CREATE TABLE IF NOT EXISTS region_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  action TEXT NOT NULL CHECK (action IN ('suggest','confirm','reject','clear','undo')),
  from_code TEXT,
  to_code   TEXT,
  source    TEXT NOT NULL,          -- auto|manual|trial
  rule      TEXT,                   -- 机器：规则号；人工：依据
  actor     TEXT NOT NULL,          -- 机器固定 openlaw-region；人工必须署名
  reason    TEXT,
  batch_id  TEXT,                   -- 同一次批量写入/撤销的关联号（-undo 依此回滚）
  created_at TEXT NOT NULL
);

-- pack_log 更新包安装台账（基础包/增量包分发模型）。
-- 与 import_log（逐条入库留痕）、region_log（地域批次审计）并列而非复用：
-- pack_log 记「包级事实」——哪个包、什么种类（base=基础包 | delta=增量包 | full=旧整包）、
-- 覆盖范围、装了多少。它是幂等依据：status=applied 的 pack_id 再导入直接跳过；
-- 中断的包记 partial，重放时已装条目按哈希比对跳过（内容不一致 = 冲突，中止转人工）。
CREATE TABLE IF NOT EXISTS pack_log (
  pack_id    TEXT PRIMARY KEY,          -- 包标识（manifest.pack_id；旧整包回退 "pack:"+generated_at）
  kind       TEXT NOT NULL CHECK (kind IN ('base','delta','full')),
  regions    TEXT,                      -- 覆盖地域（区划码逗号连接；空=全部地域）
  since      TEXT,                      -- 增量窗口起（publish_date，含）；空=非增量窗口
  until      TEXT,                      -- 增量窗口止（含）
  key_id     TEXT,                      -- 命中的受信发布者 key ID；空=未查信任（本地自验）
  total      INTEGER NOT NULL,          -- changes.csv 条目数
  imported   INTEGER NOT NULL,          -- 最近一次实际导入条数
  skipped    INTEGER NOT NULL,          -- 库内已存在且哈希一致而跳过的条数
  status     TEXT NOT NULL CHECK (status IN ('applied','partial')),
  applied_at TEXT NOT NULL
);

-- law_alias 法名规范化表（OL-4，docs/tasks-opencourt-bridge.md）：全称 ↔ 简称/别名。
-- 纪律：别名来源必须**可溯源**——语料内溯源只允许 corpus-short_name（law.short_name 列）
-- 与 corpus-text（该法规文本中的「以下简称」条款，附出处条文 source_article_id）；
-- 人工复核溯源为 manual-review（人工确认的「引用名 → 法规」映射，署名与结论依据逐条
-- 记入 alias_log，与 corpus-text/corpus-short_name 并列）；禁止由模型生成别名。
-- 多行同 alias = 多候选，解析层必须并列交人工，不得自动采信。
-- 加法式：不加 CHECK（取值合法性放应用层与门禁测试）、仅新表经 schemaSQL IF NOT EXISTS
-- 自动补齐，无需结构迁移。只读消费方读 v8 及更早语料时本表不存在 → 解析层按「无别名」
-- 如实处理并给出构建指引（诚实展示纪律：查不到就说查不到，不猜）。
CREATE TABLE IF NOT EXISTS law_alias (
  alias TEXT NOT NULL,             -- 规范化别名（去书名号与空白后）
  law_id TEXT NOT NULL REFERENCES law(law_id),
  source TEXT NOT NULL,            -- corpus-short_name | corpus-text
  source_article_id TEXT,          -- corpus-text 的出处条文；空 = 出处未留
  built_at TEXT NOT NULL,
  PRIMARY KEY (alias, law_id)
);

-- validate_log 校验日志
CREATE TABLE IF NOT EXISTS validate_log (
  validate_id INTEGER PRIMARY KEY AUTOINCREMENT,
  target_type TEXT NOT NULL,
  target_id TEXT,
  validate_type TEXT NOT NULL,
  result TEXT NOT NULL CHECK (result IN ('pass','fail')),
  reason TEXT,
  created_at TEXT NOT NULL
);

-- usage_event 本机使用事件台账（schema v10，产品评审「度量体系」）。
-- 隐私与纪律：只记**计数与结论**，不记检索词、不记案件内容、不记原文；默认离线，
-- 绝不上传（AGENTS.md 默认离线）。只读消费方读 v9 及更早语料时本表不存在——
-- 度量层必须如实报「本机尚未记录」，不得把「没有记录」渲染成「0%」。
CREATE TABLE IF NOT EXISTS usage_event (
  event_id   INTEGER PRIMARY KEY AUTOINCREMENT,
  kind       TEXT NOT NULL,           -- app_open|setup_route|pack_install|search|verify|review_run
  outcome    TEXT NOT NULL DEFAULT '',-- ok|zero|fail|installed|…（结论，不含内容）
  detail     TEXT NOT NULL DEFAULT '',-- 白话细节（不含检索词与案件内容）
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_version_law_date ON law_version(law_id, effective_date, expire_date);
CREATE INDEX IF NOT EXISTS idx_version_law_seq ON law_version(law_id, version_seq); -- v26：版本链按版本序取
CREATE INDEX IF NOT EXISTS idx_article_version ON article(version_id);
CREATE INDEX IF NOT EXISTS idx_article_doc ON article(doc_id);      -- 按文档反查条文（复核清单/断链检测热点）
CREATE INDEX IF NOT EXISTS idx_document_confirm ON document(confirm_status); -- pending 队列统计与抽样
CREATE INDEX IF NOT EXISTS idx_import_log_doc ON import_log(doc_id); -- 例外条款判据②逐文档回放热点（加法，v24 内）
CREATE INDEX IF NOT EXISTS idx_element_case ON element(case_type);
CREATE INDEX IF NOT EXISTS idx_relation_src ON relation(src_law_id);
CREATE INDEX IF NOT EXISTS idx_law_region_code ON law(region_code); -- 按区划码浏览/过滤（v4）
CREATE INDEX IF NOT EXISTS idx_law_jurisdiction ON law(jurisdiction); -- 按法域浏览/统计（v7）
CREATE INDEX IF NOT EXISTS idx_region_log_law ON region_log(law_id);
CREATE INDEX IF NOT EXISTS idx_region_log_batch ON region_log(batch_id); -- 按批次撤销
CREATE INDEX IF NOT EXISTS idx_agent_review_doc ON agent_review(doc_id); -- 例外队列按条目取最近结论
CREATE INDEX IF NOT EXISTS idx_law_alias_alias ON law_alias(alias); -- 按别名反查法规（OL-4 解析热点）
CREATE INDEX IF NOT EXISTS idx_law_alias_law ON law_alias(law_id);  -- 按法规列别名

CREATE INDEX IF NOT EXISTS idx_document_confirm_source ON document(confirm_source); -- 智能体/人工确认分开统计

-- 全文检索（开发文档 13.2）。中文分词不足由 search 层 LIKE 兜底，术语辅助列为后续版本。
CREATE VIRTUAL TABLE IF NOT EXISTS article_fts USING fts5(
  article_id UNINDEXED,
  article_no,
  content,
  tokenize = 'unicode61 remove_diacritics 2'
);

CREATE TRIGGER IF NOT EXISTS article_ai AFTER INSERT ON article BEGIN
  INSERT INTO article_fts(article_id, article_no, content)
  VALUES (new.article_id, new.article_no, new.content);
END;

CREATE TRIGGER IF NOT EXISTS article_ad AFTER DELETE ON article BEGIN
  DELETE FROM article_fts WHERE article_id = old.article_id;
END;

CREATE TRIGGER IF NOT EXISTS article_au AFTER UPDATE ON article BEGIN
  DELETE FROM article_fts WHERE article_id = old.article_id;
  INSERT INTO article_fts(article_id, article_no, content)
  VALUES (new.article_id, new.article_no, new.content);
END;

-- ============ v11 多维标引（docs/design-taxonomy.md，拍板 2026-11-04） ============

-- dict_subject 部门法词表（拍板项 1：按法域全覆盖；词表可扩展，禁止兜底「其他」——
-- 判不出留空进回填队列，界面如实显示「部门法未标注」）。
CREATE TABLE IF NOT EXISTS dict_subject (
  code         TEXT PRIMARY KEY,   -- 如 CN-CIV；法言语文案与代码一一对应
  name         TEXT NOT NULL,      -- UI 展示名（法言法语）
  jurisdiction TEXT NOT NULL,      -- CN|EU|US
  parent_code  TEXT,               -- 预留二级部门法；当前全部为空
  ordinal      INTEGER NOT NULL    -- 界面固定顺序
);

-- dict_doc_form 文档形态词表（拍板项 2：全自动机器判定，无人工落判）。
CREATE TABLE IF NOT EXISTS dict_doc_form (
  code         TEXT PRIMARY KEY,
  name         TEXT NOT NULL,
  jurisdiction TEXT NOT NULL
);

-- subject_log 部门法标引审计（law 级，与 region_log 并列而非复用——
-- 正文/地域/部门法是三种独立判定，不得混同）。
CREATE TABLE IF NOT EXISTS subject_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  action TEXT NOT NULL CHECK (action IN ('suggest','confirm','reject','clear','undo')),
  from_code TEXT,
  to_code   TEXT,
  source    TEXT NOT NULL,          -- auto|manual|trial|pack
  rule      TEXT,                   -- 机器：规则号；人工：依据
  actor     TEXT NOT NULL,          -- 机器固定 openlaw-subject；人工必须署名
  reason    TEXT,
  batch_id  TEXT,                   -- 同一次批量写入/撤销的关联号（-undo 依此回滚）
  created_at TEXT NOT NULL
);

-- law_status 时效状态派生视图（拍板项 3/4：纯派生不缓存；「已修改」按版本链判定，
-- relation 不参与时效派生，仅作「关联法规」展示）。判定顺序即优先级：
-- 无版本或施行日期全缺→未知；现行版本前有历史版本→已修改；现行版本→现行有效；
-- 全部版本未到施行日→尚未生效；曾有生效版本但现行区间为空→已废止（含换代空窗）。
-- 日期比较用 ISO-8601 字典序，与既有列格式一致。
CREATE VIEW IF NOT EXISTS law_status AS
SELECT l.law_id,
  CASE
    WHEN NOT EXISTS (SELECT 1 FROM law_version v WHERE v.law_id = l.law_id
                     AND v.effective_date IS NOT NULL) THEN '未知'
    WHEN EXISTS (SELECT 1 FROM law_version cur
                 WHERE cur.law_id = l.law_id
                   AND cur.effective_date <= date('now')
                   AND (cur.expire_date IS NULL OR cur.expire_date > date('now'))
                   AND EXISTS (SELECT 1 FROM law_version prev
                               WHERE prev.law_id = cur.law_id
                                 AND prev.effective_date < cur.effective_date)) THEN '已修改'
    WHEN EXISTS (SELECT 1 FROM law_version v WHERE v.law_id = l.law_id
                 AND v.effective_date <= date('now')
                 AND (v.expire_date IS NULL OR v.expire_date > date('now'))) THEN '现行有效'
    WHEN NOT EXISTS (SELECT 1 FROM law_version v WHERE v.law_id = l.law_id
                     AND v.effective_date <= date('now')) THEN '尚未生效'
    ELSE '已废止'
  END AS timeliness
FROM law l;

CREATE INDEX IF NOT EXISTS idx_law_subject_code ON law(subject_code);
CREATE INDEX IF NOT EXISTS idx_law_doc_form ON law(doc_form);
CREATE INDEX IF NOT EXISTS idx_subject_log_law ON subject_log(law_id);
CREATE INDEX IF NOT EXISTS idx_subject_log_batch ON subject_log(batch_id);

-- 词表种子（幂等：INSERT OR IGNORE，重跑不覆盖既有词条；扩展词条走后续回填任务）。
-- CN：「宪法相关法 + 七个法律部门」官方口径（docs/design-taxonomy.md §8 拍板项 1）。
INSERT OR IGNORE INTO dict_subject(code,name,jurisdiction,parent_code,ordinal) VALUES
  ('CN-CON','宪法相关法','CN',NULL,1),
  ('CN-CIV','民法商法','CN',NULL,2),
  ('CN-CRI','刑法','CN',NULL,3),
  ('CN-ADM','行政法','CN',NULL,4),
  ('CN-ECO','经济法','CN',NULL,5),
  ('CN-SOC','社会法','CN',NULL,6),
  ('CN-PRO','诉讼与非诉讼程序法','CN',NULL,7);
-- EU：按政策领域初版全覆盖词表（回填任务中按条目验证并扩展，缺口如实计入「未标注」）。
INSERT OR IGNORE INTO dict_subject(code,name,jurisdiction,parent_code,ordinal) VALUES
  ('EU-INT','内部市场与货物自由流动','EU',NULL,1),
  ('EU-CMP','竞争与国家援助','EU',NULL,2),
  ('EU-AGR','农业与渔业','EU',NULL,3),
  ('EU-ENV','环境与气候','EU',NULL,4),
  ('EU-COM','贸易政策','EU',NULL,5),
  ('EU-SOC','就业与社会事务','EU',NULL,6),
  ('EU-FIN','经济与金融','EU',NULL,7),
  ('EU-JUS','司法与基本权利','EU',NULL,8),
  ('EU-MIG','移民与庇护','EU',NULL,9),
  ('EU-ETR','能源与交通','EU',NULL,10),
  ('EU-RTP','研究与技术','EU',NULL,11),
  ('EU-EXT','对外关系与发展','EU',NULL,12);
-- US：按主题领域初版全覆盖词表（同上，缺口如实计入「未标注」）。
INSERT OR IGNORE INTO dict_subject(code,name,jurisdiction,parent_code,ordinal) VALUES
  ('US-CRI','刑事','US',NULL,1),
  ('US-CVR','民权','US',NULL,2),
  ('US-GOV','政府与行政','US',NULL,3),
  ('US-TAX','税收','US',NULL,4),
  ('US-COM','商业与贸易','US',NULL,5),
  ('US-DEF','国防','US',NULL,6),
  ('US-SOC','社会福利','US',NULL,7),
  ('US-ENV','环境与能源','US',NULL,8),
  ('US-INT','国际关系','US',NULL,9),
  ('US-IPR','知识产权','US',NULL,10),
  ('US-FIN','金融与银行','US',NULL,11),
  ('US-LAB','劳动','US',NULL,12);

INSERT OR IGNORE INTO dict_doc_form(code,name,jurisdiction) VALUES
  ('CN-LAW','法','CN'),('CN-CODE','法典','CN'),('CN-AMD','修正案','CN'),
  ('CN-DEC','决定','CN'),('CN-INT','解释','CN'),('CN-REG','条例','CN'),
  ('CN-PRO','规定','CN'),('CN-MEA','办法','CN'),('CN-RUL','规则','CN'),
  ('CN-DET','细则','CN'),('CN-REP','批复','CN'),('CN-NOT','通知','CN'),
  ('EU-REG','条例','EU'),('EU-DIR','指令','EU'),('EU-DEC','决定','EU'),
  ('EU-REC','建议','EU'),('EU-OPN','意见','EU'),('EU-TRT','条约','EU'),
  ('US-ACT','法律（Act）','US'),('US-PL','公法（Public Law）','US'),
  ('US-EO','行政命令','US'),('US-CFR','规章（CFR）','US'),('US-TRT','条约','US'),
  -- 纽约州法非合并型口径（2026-12-29 拍板，ingest/ustatesny35.go）：加法登记
  ('US-UNC','单行法（非合并承载）','US'),('US-RUL','议会/法院规则','US'),('US-CON','宪法','US'),
  -- FR 通道文书类型分层（item 584 拍板方案①，2027-01-01，docs/sources-us.md §7.4）：
  -- 行政命令层 US-EO 存量已登记；非 EO 总统文书四层加法登记（军令/通告/总统
  -- 决定/无编号文书），引证以「文书类型 + 编号」区分（与 EO 两套独立编号空间）。
  ('US-MO','军令（Military Order）','US'),('US-PROCL','通告（Proclamation）','US'),
  ('US-PDET','总统决定（Presidential Determination）','US'),('US-NDOC','无编号文书','US');

-- ============ v12 僵尸引用审计落库（docs/design-stale-ref-audit.md §6.4） ============

-- ref_flag flag 证书落库（引用审计 P2）。机器重跑只 upsert 机器列
-- （kind/hint/defect/存在性），人工落判四列由 WHERE reviewer IS NULL 护栏保护，
-- 与 region_* 写入守卫同纪律——重跑不得推翻人工结论。verdict 空 = 待复核，
-- 界面必须显示「待复核」而非留白。cited_law_id 空 = 被引法规未入库（unresolved）
-- 或未消歧（ambiguous）；citing_article_id 是证书锚点，正常写入链路不删条文行。
-- 刻意不加 CHECK（同 v4/v7 策略）：取值合法性放应用层与门禁测试。
CREATE TABLE IF NOT EXISTS ref_flag (
  flag_id     TEXT PRIMARY KEY,          -- sha1(条目编号|被引法规|书写标记|kind) 前 12 位，机器生成
  kind        TEXT NOT NULL,
  hint        TEXT,                      -- intended_candidate：复核面线索，只提示不改判
  defect      INTEGER NOT NULL DEFAULT 0,-- 机器缺陷候选（0/1）；最终缺陷数由人工落判给出
  citing_article_id TEXT NOT NULL REFERENCES article(article_id),
  cited_law_id      TEXT REFERENCES law(law_id),
  written_name       TEXT,               -- 文中书写的被引法名（分诊展示用）
  written_article_no TEXT,               -- 书写条号；空 = 法级引用
  corpus_release TEXT NOT NULL,          -- 本 flag 所属语料发布标识；空 = 未标注（界面显示缺失）
  verdict     TEXT,                      -- defect|intended|false_positive|NULL(=pending)
  reviewer    TEXT,                      -- 人工落判署名；空 = 仅机器建议
  reason      TEXT,                      -- 结论依据
  reviewed_at TEXT
);

-- ref_flag_log flag 审计（与 region_log 同构；flag_id 刻意不带外键——撤销机器批次
-- 要删 flag 行，审计历史不得被连带删除）。机器写入 actor 固定 openlaw-refcheck
-- 且 reviewer 留空；人工落判必须署名 + 依据（机器不裁决，AGENTS.md）。
CREATE TABLE IF NOT EXISTS ref_flag_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  flag_id TEXT NOT NULL,
  kind    TEXT,
  action  TEXT NOT NULL CHECK (action IN ('suggest','verdict','reset','undo')),
  from_verdict TEXT,
  to_verdict   TEXT,
  source  TEXT NOT NULL,               -- auto|manual
  actor   TEXT NOT NULL,               -- 机器固定 openlaw-refcheck；人工必须署名
  reason  TEXT,
  batch_id TEXT,                       -- 机器写入/撤销的批次号（-undo 依此回滚）
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ref_flag_citing ON ref_flag(citing_article_id);
CREATE INDEX IF NOT EXISTS idx_ref_flag_verdict ON ref_flag(verdict);
CREATE INDEX IF NOT EXISTS idx_ref_flag_log_batch ON ref_flag_log(batch_id); -- 按批次撤销

-- ============ v13 法名别名人工登记审计（docs/tasks-opencourt-bridge.md，OL-4） ============
-- alias_log 人工登记审计（与 ref_flag_log 同构；law_id 刻意不带外键——法规条目被清理
-- 不得连带删审计历史）。人工登记必须署名 actor + 结论依据 reason（机器不裁决，
-- AGENTS.md）；机器构建路径（corpus-short_name/corpus-text）不走本表，幂等重建无需逐次留痕。
-- 当前只记 action='add'；撤销路径（remove）尚未实现，谁在何时登记了什么已在表中可追溯。
CREATE TABLE IF NOT EXISTS alias_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  alias  TEXT NOT NULL,             -- 规范化别名（与 law_alias.alias 同口径）
  law_id TEXT NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('add','remove')),
  source TEXT NOT NULL,             -- manual-review（人工复核登记）
  actor  TEXT NOT NULL,             -- 人工登记署名；未署名不得写入（应用层强制）
  reason TEXT,                      -- 结论依据（worksheet 行预填，人工可改）
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_alias_log_alias ON alias_log(alias); -- 按别名查登记史
CREATE INDEX IF NOT EXISTS idx_alias_log_law  ON alias_log(law_id); -- 按法规查登记史

-- ============ v14 沿革组归并与修订点记录（对标“征求意见稿→正式版→修订版”归并） ============
-- law.group_code（加法式 ALTER ADD COLUMN，同 v4/v11 策略）：沿革组归并键，同一组内的
-- 草案/正式版/修订版共享；空=未归并，界面如实显示「未归并」，不编假数据。
-- law_version.version_stage（加法式 ALTER ADD COLUMN）：该版本在沿革组中的阶段，草案/正式/修订；
-- 历史数据默认「正式」，缺口如实显示「版本阶段未标注」。
-- law_revision_point：版本间条文级差异候选（机器 diff 生成，default pending，人工确认后
-- confirmed，须写 review_log——机器不裁决，AGENTS.md 人工复核纪律）。law_id 刻意不带外键，
-- 法规条目被清理不得连带删修订点历史。diff_summary 记人类可读的变化摘要；article_no
-- 为空 = 法级差异。
CREATE TABLE IF NOT EXISTS law_revision_point (
  point_id    INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id      TEXT NOT NULL,
  src_version_id TEXT NOT NULL REFERENCES law_version(version_id),
  dst_version_id TEXT NOT NULL REFERENCES law_version(version_id),
  article_no  TEXT,                       -- 空 = 法级差异
  change_type TEXT NOT NULL CHECK (change_type IN ('增设','修改','废止','解释')),
  diff_summary TEXT,                      -- 机器生成的候选摘要，人工确认后方可发布
  confirm_status TEXT NOT NULL DEFAULT 'pending' CHECK (confirm_status IN ('confirmed','pending','rejected')),
  reviewer    TEXT,                       -- 人工确认署名；pending 时留空
  reason      TEXT,                       -- 结论依据
  created_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_revision_point_law ON law_revision_point(law_id);
CREATE INDEX IF NOT EXISTS idx_revision_point_version ON law_revision_point(dst_version_id);
CREATE INDEX IF NOT EXISTS idx_revision_point_status ON law_revision_point(confirm_status);

-- revision_log 修订点人工落判审计（与 ref_flag_log/alias_log 同构；point_id 刻意不带
-- 外键——修订点条目被清理不得连带删审计历史）。人工落判必须署名 reviewer + 结论依据
-- reason（机器不裁决，AGENTS.md）；review_log.doc_id 有外键，修订点不是文档，另立此表。
CREATE TABLE IF NOT EXISTS revision_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  point_id INTEGER NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('confirm','reject','reset')),
  from_status TEXT NOT NULL,
  to_status TEXT NOT NULL,
  source TEXT NOT NULL,               -- agent|human
  reviewer TEXT NOT NULL,             -- 人工落判署名；未署名不得写入（应用层强制）
  reason TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_revision_log_point ON revision_log(point_id);

-- 只读消费方读 v13 语料时 group_code/version_stage/law_revision_point/revision_log 缺失，沿革层按
-- 「未归并/版本阶段未标注/无修订点记录」如实处理，不得渲染成 0 或假占位；需要写归并
-- 则必须升到 v14（结构迁移前自动备份，见 store/db.go migrate / store/backup.go）。

-- ============ v15 TW 法域层级（docs/sources-tw.md §5、docs/design-multi-jurisdiction.md §2） ============
-- law.effect_level CHECK 扩展 TW 五级（改 CHECK 须十二步重建表，v2/v3/v7 先例；迁移前自动备份）。
-- 枚举技术标识带 TW 前缀：来源站层级原文「憲法/法律/法規命令/行政規則/地方法規」中「憲法」「法律」
-- 与 CN 既有取值撞值，撞值即串法域，故用带前缀的技术标识（技术标识不受法言法语限制，AGENTS.md）；
-- UI 展示按来源原文（§2 各法域各自表述，原文照录不改写）。法域由枚举推导
-- （ingest.DeriveJurisdiction → TW），不靠层级名文本匹配；TW 条目不进地域列（design-multi-jurisdiction.md
-- §3 同美/欧口径），TW 层级入 nationalEffectLevels 护栏：名称前缀规则对其永不生效。
-- 只读消费方读 v14 语料不受影响（SchemaMin 不变）；要写 TW 条目必须升到 v15。

-- ============ v16 TW條約協定层级（docs/sources-tw.md §5、docs/design-multi-jurisdiction.md §2） ============
-- law.effect_level CHECK 扩展 'TW條約協定'（改 CHECK 须十二步重建表，v2/v3/v7/v15 先例；迁移前自动备份）。
-- 依据：law.moj.gov.tw「條約協定」单元（Y 系列 pcode）详情页实查（样本 Y0000039/Y0070428）——页面元数据
-- 无「法規類別」、有「簽約國」字段，属独立文书形态，与 TW法律/TW法規命令等五级皆不同；单元页首自署
-- 「僅提供由我國與其他國家所簽署的條約協定之中、英文版本…」，名称照来源原文（§2 各法域各自表述）。
-- 技术标识带 TW 前缀避撞 v7 既有「联邦条约」取值，UI 展示来源原文「條約協定」；法域由枚举推导
-- （DeriveJurisdiction → TW），TW 条目不进地域列（与 v15 同口径）。
-- 只读消费方读 v15 语料不受影响（SchemaMin 不变）；要写條約協定条目必须升到 v16。

-- ============ v17 HK法域三级（docs/sources-hk.md §5、docs/design-multi-jurisdiction.md §2） ============
-- law.effect_level CHECK 扩展 'HK主法例','HK附屬法例','HK文件'（改 CHECK 须十二步重建表，
-- v2/v3/v7/v15/v16 先例；迁移前自动备份）。
-- 依据：data.gov.hk DOJ/HKeL 现行清单（hkel_list_c_all_zh-Hant.json）实查——LegislationType
-- 三取值 O（条例等主法例，840 章）/ S（附屬法例，2271 章）/ I（「文件」类，62 条，清单
-- CapNoDisplay 自署「文件A1」式，含《中華人民共和國憲法》等跨法域文件）；各法域各自表述、
-- 原文照录（§2），层级名带 HK 前缀是技术标识避撞既有取值，UI 展示按来源原文。
-- 法域由枚举推导（DeriveJurisdiction → HK），HK 条目不进地域列，HK 三级入 nationalEffectLevels
-- 护栏：名称前缀规则对其永不生效（同 TW/US/EU 口径）。
-- 只读消费方读 v16 语料不受影响（SchemaMin 不变）；要写 HK 条目必须升到 v17。

-- ============ v18 JP法令六级（docs/sources-jp.md §5、docs/design-multi-jurisdiction.md §2） ============
-- law.effect_level CHECK 扩展 'JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則'（改 CHECK
-- 须十二步重建表，v2/v3/v7/v15–v17 先例；迁移前自动备份）。
-- 依据：e-Gov 法令検索 /api/2/laws 的 law_type 枚举实查（Constitution/Act/CabinetOrder/
-- ImperialOrder/MinisterialOrdinance/Rule）与 registdb 种别逐项吻合（憲法 1/法律 2166/政令 2449/
-- 府省令 4456/規則 454/勅令 74，docs/sources-jp.md §3 三方对账）；按来源自行归类逐一对应，
-- 名称照来源原文（§2 各法域各自表述）。层级名带 JP 前缀是技术标识避撞既有取值，UI 展示按原文。
-- 法域由枚举推导（DeriveJurisdiction → JP），JP 条目不进地域列，JP 六级入 nationalEffectLevels
-- 护栏：名称前缀规则对其永不生效（同 HK/TW/US/EU 口径）。
-- 只读消费方读 v17 语料不受影响（SchemaMin 不变）；要写 JP 条目必须升到 v18。

-- ============ v19 VN法令十二级（docs/sources-vn.md §5、docs/design-multi-jurisdiction.md §2） ============
-- law.effect_level CHECK 扩展 'VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定',
-- 'VN指示','VN通报','VN联合通报','VN合并文本','VN公函'（改 CHECK 须十二步重建表，
-- v2/v3/v7/v15–v18 先例；迁移前自动备份）。
-- 依据：vbpl.vn（越南司法部国家法规库）initialDoc.docType.code 枚举实查
-- （HP/BL/L/PL/NQ/NĐ/QĐ/CT/TT/TTLT/VBHN/CV）按来源自行归类逐一对应，
-- 名称照来源原文（§2 各法域各自表述）。层级名带 VN 前缀是技术标识避撞既有取值，UI 展示按原文。
-- 法域由枚举推导（DeriveJurisdiction → VN），VN 条目不进地域列，VN 十二级入 nationalEffectLevels
-- 护栏：名称前缀规则对其永不生效（同 JP/HK/TW/US/EU 口径）。
-- 只读消费方读 v18 语料不受影响（SchemaMin 不变）；要写 VN 条目必须升到 v19。

-- ============ v20 VN行政文书（docs/sources-vn.md §5/§7.5） ============
-- law.effect_level CHECK 扩展 'VN行政文书'（改 CHECK 须十二步重建表，v2/v3/v7/v15–v19 先例；
-- 迁移前自动备份）。依据：vbpl.vn 清单实收中 docType.code 变体 Lu/TTLT_TW 的自署名
-- 即 Luật / Thông tư liên tịch（docGroup VBQPPL），归既有 VN法律/VN联合通报无需新枚举；
-- VBHC（name "Văn bản hành chính liên quan"，parentCode VBHC）由来源自置于非规范文件
-- 树，照来源自行归类设 VN行政文书（TW行政規則 v15 先例同口径：非规范层级入枚举、
-- 不进地域列）。层级名带 VN 前缀是技术标识避撞既有取值，UI 展示按来源原文。
-- 法域由枚举推导（DeriveJurisdiction → VN），入 nationalEffectLevels 护栏。
-- 只读消费方读 v19 语料不受影响（SchemaMin 不变）；要写 VBHC 条目必须升到 v20。

-- ============ v22 NMPA 全生命周期四类（docs/sources-nmpa.md §4，拍板 2026-12-02） ============
-- law.effect_level CHECK 扩展 '规范性文件','公告通告','政策解读','征求意见稿'（改 CHECK 须
-- 十二步重建表，v2/v3/v7/v15–v21 先例；迁移前自动备份）。依据：www.nmpa.gov.cn 栏目
-- 自署实查：法规文件与公文详情页面包屑自署「法规文件 / 规范性文件」（公文归规范性文件，
-- 不另设「公文」值）；公告通告详情页无面包屑、按栏目名自署「公告通告」（自署口径如实
-- 注明为栏目自署）；政策解读列表页自署「政策解读」；征求意见列表页自署「征求意见」，
-- 条目含「征求意见稿」（枚举取征求意见稿，草案阶段经 v14 沿革组关联后续正式版）。
-- CN 自署层级名无撞值不加前缀（同 CN 既有各级），UI 展示按来源原文。
-- 法域由枚举推导（DeriveJurisdiction → CN），四级入 nationalEffectLevels 护栏：NMPA 为
-- 中央机关，名称开头地名永不触发地域规则（若日后 CN 通道收录地方规范性文件，再议）。
-- 只读消费方读 v21 语料不受影响（SchemaMin 不变）；要写 NMPA 全生命周期条目必须升到 v22。

-- ============ v23 VN 十四级（docs/sources-vn.md §7.8，拍板 2026-12-06 用户拍板「可以扩表」） ============
-- law.effect_level CHECK 扩展 'VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约',
-- 'VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议'（改 CHECK 须
-- 十二步重建表，v2/v3/v7/v15–v22 先例；迁移前自动备份）。依据：入库 2,314 件未知类型
-- 逐类实查——17 类 code 的 parentCode 几乎全 null（来源平铺历史归类，非规范树），
-- 「同源同级」先例不能直接套，改按自署名逐项对应：同称归既有级（LVBM-CV Công văn
-- 与 CV 同称归 VN公函；LVB-VBLQ Văn bản liên quan 与行政文书自署同族归 VN行政文书），
-- 异称设新级（敕令/令/规划/联合决议/协定/汇编文本/公约/其它文书/通知/部际通报/敕律/
-- 议定书/备忘录/协议），自署「未定」的 CHUA_XAC_DINH 不猜留人工。
-- 层级名带 VN 前缀是技术标识避撞既有取值，UI 展示按来源原文。
-- 法域由枚举推导（DeriveJurisdiction → VN），十四级入 nationalEffectLevels 护栏。
-- 只读消费方读 v22 语料不受影响（SchemaMin 不变）；要写新级条目必须升到 v23。

-- ============ v24 美国州法两级（docs/sources-states.md §1，拍板 2026-12-28 主人「把州法域也搞进来」） ============
-- law.effect_level CHECK 扩展 '州法律','州规章'（改 CHECK 须十二步重建表，
-- v2/v3/v7/v15–v23 先例；迁移前自动备份）。依据：design-multi-jurisdiction.md §2 预留
-- 「美国州法不在本期范围：如接入，另立「州法律/州规章」层级并在本表登记，不得借用
-- 联邦层级」——本期纽约州通道落地：Penal Law/Criminal Procedure Law/Family Court Act
-- 等 Consolidated Laws 为州法律；22 NYCRR 法院规则等（取源挂账中）归州规章。
-- 层级名无州前缀（美利坚合众国「州」层级不与其他法域撞值，同 CN 既有各级不加前缀
-- 的口径）；UI 展示按来源原文。
-- 法域由枚举推导（DeriveJurisdiction → US，与联邦各级同法域），两级入
-- nationalEffectLevels 护栏（州法不进地域列：「纽约」不是中国行政区划）。
-- 只读消费方读 v23 语料不受影响（SchemaMin 不变）；要写州法条目必须升到 v24。
