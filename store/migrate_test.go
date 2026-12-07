package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v1Schema 迁移前（schema_version=1）的表结构，用于测试 v1→v2 原地升级。
const v1Schema = `
CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE law (
  law_id TEXT PRIMARY KEY, name TEXT NOT NULL, short_name TEXT, issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他')),
  is_local INTEGER NOT NULL DEFAULT 0, remark TEXT
);
CREATE TABLE document (
  doc_id TEXT PRIMARY KEY, file_name TEXT NOT NULL, file_path TEXT NOT NULL,
  file_size INTEGER NOT NULL, sha256 TEXT NOT NULL, hash_algo TEXT NOT NULL DEFAULT 'SHA-256',
  hash_computed_at TEXT NOT NULL, source_url TEXT, source_type TEXT,
  is_gongbao INTEGER NOT NULL DEFAULT 0, publish_date TEXT,
  ocr_used INTEGER NOT NULL DEFAULT 0, ocr_confidence REAL,
  confirm_status TEXT NOT NULL DEFAULT 'pending'
    CHECK (confirm_status IN ('confirmed','pending','rejected'))
);
CREATE TABLE law_version (
  version_id TEXT PRIMARY KEY, law_id TEXT NOT NULL REFERENCES law(law_id),
  version_no TEXT NOT NULL, effective_date TEXT NOT NULL, expire_date TEXT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id), is_gongbao INTEGER NOT NULL DEFAULT 0,
  UNIQUE (law_id, version_no), CHECK (expire_date IS NULL OR expire_date > effective_date)
);
CREATE TABLE relation (
  src_law_id TEXT NOT NULL REFERENCES law(law_id),
  dst_law_id TEXT NOT NULL REFERENCES law(law_id),
  relation_type TEXT NOT NULL CHECK (relation_type IN ('修改','废止','解释','配套')),
  based_on_doc_id TEXT REFERENCES document(doc_id),
  confirm_status TEXT NOT NULL DEFAULT 'pending',
  PRIMARY KEY (src_law_id, dst_law_id, relation_type)
);
INSERT INTO meta(key,value) VALUES('schema_version','1');
INSERT INTO law(law_id,name,effect_level) VALUES ('law_x','测试法','法律');
INSERT INTO law(law_id,name,effect_level) VALUES ('law_y','被废法','行政法规');
INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
	VALUES ('doc_x','x.pdf','pdf/doc_x.pdf',1,'aa','2026-01-01T00:00:00Z');
INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
	VALUES ('law_x_2018版','law_x','2018版','2018-01-01','doc_x');
INSERT INTO relation(src_law_id,dst_law_id,relation_type) VALUES ('law_x','law_y','废止');
`

// TestMigrateV1ToV2 v1 库自动升级：新列出现、旧数据保留、CHECK 扩展、非法值仍拒绝。
func TestMigrateV1ToV2(t *testing.T) {
	path := filepath.Join(t.TempDir(), "openlaw.db")
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(v1Schema); err != nil {
		t.Fatalf("构造 v1 库失败: %v", err)
	}
	raw.Close()

	db, err := Open(path)
	if err != nil {
		t.Fatalf("打开 v1 库应自动迁移成功: %v", err)
	}
	defer db.Close()

	// 旧数据保留
	var name string
	if err := db.QueryRow(`SELECT name FROM law WHERE law_id='law_x'`).Scan(&name); err != nil || name != "测试法" {
		t.Fatalf("旧 law 数据丢失: %v %q", err, name)
	}
	var relType string
	if err := db.QueryRow(`SELECT relation_type FROM relation WHERE src_law_id='law_x'`).Scan(&relType); err != nil || relType != "废止" {
		t.Fatalf("旧 relation 数据丢失: %v %q", err, relType)
	}
	// 新列存在且可写欧盟类别（v2 CHECK）
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level,eli,celex)
		VALUES('eu_reg_2016_679','Regulation (EU) 2016/679','欧盟条例',
		'http://data.europa.eu/eli/reg/2016/679/oj','32016R0679')`); err != nil {
		t.Fatalf("v2 新列/新枚举应可写: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO relation(src_law_id,dst_law_id,relation_type)
		VALUES('eu_reg_2016_679','law_y','依据')`); err != nil {
		t.Fatalf("relation 新增枚举「依据」应可写: %v", err)
	}
	// v3：effect_level 新枚举「宪法」可写
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_const','中华人民共和国宪法','宪法')`); err != nil {
		t.Fatalf("v3 新枚举「宪法」应可写: %v", err)
	}
	// 非法枚举仍被拒绝
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('bad','坏','银河系法')`); err == nil {
		t.Fatal("非法 effect_level 应被 CHECK 拒绝")
	}
	// 版本记录升级
	var ver string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&ver); err != nil || ver != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %q (%v)", SchemaVersion, ver, err)
	}
	// 幂等：再次打开不报错、不重复迁移
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	db2.Close()
}

// v3Schema 迁移前（schema_version=3）的结构：law 已含「宪法」枚举但无地域标引列。
// 用于测试 v3→v4 加法式迁移与迁移前自动备份（store/backup.go）。
const v3Schema = `
CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE law (
  law_id TEXT PRIMARY KEY, name TEXT NOT NULL, short_name TEXT, issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定')),
  is_local INTEGER NOT NULL DEFAULT 0, remark TEXT, eli TEXT, celex TEXT
);
CREATE TABLE document (
  doc_id TEXT PRIMARY KEY, file_name TEXT NOT NULL, file_path TEXT NOT NULL,
  file_size INTEGER NOT NULL, sha256 TEXT NOT NULL, hash_algo TEXT NOT NULL DEFAULT 'SHA-256',
  hash_computed_at TEXT NOT NULL, source_url TEXT, source_type TEXT,
  is_gongbao INTEGER NOT NULL DEFAULT 0, publish_date TEXT,
  ocr_used INTEGER NOT NULL DEFAULT 0, ocr_confidence REAL,
  confirm_status TEXT NOT NULL DEFAULT 'pending'
    CHECK (confirm_status IN ('confirmed','pending','rejected'))
);
CREATE TABLE law_version (
  version_id TEXT PRIMARY KEY, law_id TEXT NOT NULL REFERENCES law(law_id),
  version_no TEXT NOT NULL, effective_date TEXT NOT NULL, expire_date TEXT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id), is_gongbao INTEGER NOT NULL DEFAULT 0,
  UNIQUE (law_id, version_no), CHECK (expire_date IS NULL OR expire_date > effective_date)
);
CREATE TABLE review_log (
  review_id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  action TEXT NOT NULL CHECK (action IN ('confirm','reject','reset')),
  from_status TEXT NOT NULL, to_status TEXT NOT NULL,
  reviewer TEXT NOT NULL, reason TEXT, created_at TEXT NOT NULL
);
INSERT INTO meta(key,value) VALUES('schema_version','3');
INSERT INTO law(law_id,name,effect_level) VALUES ('law_x','测试法','法律');
INSERT INTO law(law_id,name,effect_level) VALUES ('law_beijing','北京市河湖管理条例','地方性法规');
INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
	VALUES ('doc_x','x.pdf','pdf/doc_x.pdf',1,'aa','2026-01-01T00:00:00Z');
INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
	VALUES ('law_x_2018版','law_x','2018版','2018-01-01','doc_x');
`

// setupV3Raw 在 path 落一个真实的 v3 库（含样本数据）。
func setupV3Raw(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	if _, err := raw.Exec(v3Schema); err != nil {
		t.Fatalf("构造 v3 库失败: %v", err)
	}
}

// TestMigrateV3ToV4 v4 加法式迁移：旧数据保留、新列出现且可写、region_log 可用且
// 约束生效（law 级外键 + action 枚举）、重复打开幂等。
func TestMigrateV3ToV4(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "openlaw.db")
	setupV3Raw(t, path)

	db, err := Open(path)
	if err != nil {
		t.Fatalf("打开 v3 库应自动迁移成功: %v", err)
	}
	defer db.Close()

	// 旧数据保留，且新列默认空 = 地域未标注
	var name string
	var code sql.NullString
	if err := db.QueryRow(`SELECT name, region_code FROM law WHERE law_id='law_beijing'`).Scan(&name, &code); err != nil {
		t.Fatalf("旧 law 数据丢失或 region_code 列缺失: %v", err)
	}
	if name != "北京市河湖管理条例" || code.Valid {
		t.Errorf("迁移后地域应为空（未标注），实际 %q / %v", name, code)
	}
	// 机器建议写法：署名必须留空（人工落判才填）
	if _, err := db.Exec(`UPDATE law SET region_code='110100', region_source='auto', region_rule='name-prefix(R1)'
		WHERE law_id='law_beijing'`); err != nil {
		t.Fatalf("地域标引列应可写: %v", err)
	}
	var reviewer sql.NullString
	if err := db.QueryRow(`SELECT region_reviewer FROM law WHERE law_id='law_beijing'`).Scan(&reviewer); err != nil {
		t.Fatal(err)
	}
	if reviewer.Valid {
		t.Error("机器建议不得带复核署名（界面据此显示「机器建议 · 待复核」）")
	}
	// law 级审计可写
	if _, err := db.Exec(`INSERT INTO region_log(law_id,action,to_code,source,rule,actor,batch_id,created_at)
		VALUES('law_beijing','suggest','110100','auto','name-prefix(R1)','openlaw-region','b1','2026-10-29T00:00:00Z')`); err != nil {
		t.Fatalf("region_log 应可写: %v", err)
	}
	// 外键：不存在的 law 必须被拒（地域审计不能挂空）
	if _, err := db.Exec(`INSERT INTO region_log(law_id,action,source,actor,created_at)
		VALUES('law_missing','suggest','auto','openlaw-region','2026-10-29T00:00:00Z')`); err == nil {
		t.Error("region_log 必须拒绝不存在的 law_id")
	}
	// action 枚举：非法值必须被拒（confirm/reject/clear 属人工，机器侧禁写由应用层保证）
	if _, err := db.Exec(`INSERT INTO region_log(law_id,action,source,actor,created_at)
		VALUES('law_x','approve','auto','openlaw-region','2026-10-29T00:00:00Z')`); err == nil {
		t.Error("region_log.action 枚举应拒绝非法值")
	}
	// 版本记录 + 幂等
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	db2.Close()
}

// setupV4Raw 在 path 落一个真实的 v4 库（v3 结构 + 地域标引列/region_log，schema_version=4）。
// 用于测试 v4→v5 加法式迁移的真实链路（AGENTS.md：必须验证旧数据到新版本的真实链路）。
func setupV4Raw(t *testing.T, path string) {
	t.Helper()
	setupV3Raw(t, path)
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	stmts := []string{
		`ALTER TABLE law ADD COLUMN region_code TEXT`,
		`ALTER TABLE law ADD COLUMN region_source TEXT`,
		`ALTER TABLE law ADD COLUMN region_rule TEXT`,
		`ALTER TABLE law ADD COLUMN region_reviewer TEXT`,
		`ALTER TABLE law ADD COLUMN region_reviewed_at TEXT`,
		`CREATE TABLE region_log (
  log_id INTEGER PRIMARY KEY AUTOINCREMENT,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  action TEXT NOT NULL CHECK (action IN ('suggest','confirm','reject','clear','undo')),
  from_code TEXT, to_code TEXT, source TEXT NOT NULL, rule TEXT, actor TEXT NOT NULL,
  reason TEXT, batch_id TEXT, created_at TEXT NOT NULL
)`,
		`UPDATE meta SET value='4' WHERE key='schema_version'`,
	}
	for _, s := range stmts {
		if _, err := raw.Exec(s); err != nil {
			t.Fatalf("构造 v4 库失败: %v（语句: %.40s…）", err, s)
		}
	}
}

// TestMigrateV4ToV5 v5 加法式迁移：旧数据保留、confirm_source 列出现且可写、
// agent_review 表可用且约束生效（doc_id 外键 + verdict 枚举）、重复打开幂等。
func TestMigrateV4ToV5(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "openlaw.db")
	setupV4Raw(t, path)

	db, err := Open(path)
	if err != nil {
		t.Fatalf("打开 v4 库应自动迁移成功: %v", err)
	}
	defer db.Close()

	// 旧数据保留，confirm_source 默认空 = 历史数据（界面不得渲染成智能体确认）
	var status string
	var src sql.NullString
	if err := db.QueryRow(`SELECT confirm_status, confirm_source FROM document WHERE doc_id='doc_x'`).Scan(&status, &src); err != nil {
		t.Fatalf("旧 document 数据丢失或 confirm_source 列缺失: %v", err)
	}
	if status != "pending" || src.Valid {
		t.Errorf("迁移后 confirm_source 应为空，实际 %q / %v", status, src)
	}
	// 新列可写：agent/human 两种来源
	if _, err := db.Exec(`UPDATE document SET confirm_status='confirmed', confirm_source='agent' WHERE doc_id='doc_x'`); err != nil {
		t.Fatalf("confirm_source 应可写: %v", err)
	}
	// agent_review 留痕可写
	if _, err := db.Exec(`INSERT INTO agent_review(doc_id,verdict,confidence,classify,audit,model,created_at)
		VALUES('doc_x','confirm',0.95,'{}','{}','test-model','2026-10-30T00:00:00Z')`); err != nil {
		t.Fatalf("agent_review 应可写: %v", err)
	}
	// 外键：不存在的 doc 必须被拒（智能体留痕不能挂空）
	if _, err := db.Exec(`INSERT INTO agent_review(doc_id,verdict,confidence,classify,audit,model,created_at)
		VALUES('doc_missing','confirm',0.9,'{}','{}','m','2026-10-30T00:00:00Z')`); err == nil {
		t.Error("agent_review 必须拒绝不存在的 doc_id")
	}
	// verdict 枚举：非法裁决必须被拒（fail-closed 语义在库层同样成立）
	if _, err := db.Exec(`INSERT INTO agent_review(doc_id,verdict,confidence,classify,audit,model,created_at)
		VALUES('doc_x','approve',0.9,'{}','{}','m','2026-10-30T00:00:00Z')`); err == nil {
		t.Error("agent_review.verdict 枚举应拒绝非法值")
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	db2.Close()
}

// TestMigrateV5ToV6 v6 加法式升级：v5 库（无 pack_log）打开后自动补齐台账表、
// 版本升到当前值；旧数据保留，重复打开幂等。
func TestMigrateV5ToV6(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "openlaw.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO meta(key,value) VALUES('probe','keep')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE pack_log`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE meta SET value='5' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("打开 v5 库应自动补齐 v6 结构: %v", err)
	}
	defer db2.Close()
	if _, err := db2.Exec(`INSERT INTO pack_log(pack_id,kind,regions,since,until,key_id,total,imported,skipped,status,applied_at)
		VALUES('base-cn-2026','base','CN','','','k1',10,10,0,'applied','2026-10-31T00:00:00Z')`); err != nil {
		t.Fatalf("pack_log 应可用: %v", err)
	}
	if _, err := db2.Exec(`INSERT INTO pack_log(pack_id,kind,total,imported,skipped,status,applied_at)
		VALUES('bad','full',0,0,0,'done','2026-10-31T00:00:00Z')`); err == nil {
		t.Error("pack_log.status 枚举应拒绝非法值")
	}
	var probe string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='probe'`).Scan(&probe); err != nil || probe != "keep" {
		t.Errorf("迁移不得丢旧数据: %q %v", probe, err)
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
}

// TestMigrateV6ToV7 多法域升级：v6 库（law 无 jurisdiction、CHECK 无美国类别）打开后
// 自动重建 law 表并回填法域（欧盟三类/带 eli·celex → EU，其余 → CN），旧列旧值全保留；
// 美国类别效力与新法域可写；非法值仍被拒；重复打开幂等。
func TestMigrateV6ToV7(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db", "openlaw.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// 造 v6 现状：law 无 jurisdiction、CHECK 无美国类别（重建回 v6 形态）。
	// law_status 是 v11 视图，真实 v6 库不存在——回退形态必须先删，否则 RENAME 校验失败。
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP VIEW IF EXISTS law_status`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE law_v6 (
  law_id TEXT PRIMARY KEY, name TEXT NOT NULL, short_name TEXT, issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定')),
  is_local INTEGER NOT NULL DEFAULT 0, remark TEXT, eli TEXT, celex TEXT,
  region_code TEXT, region_source TEXT, region_rule TEXT, region_reviewer TEXT, region_reviewed_at TEXT
)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_v6 (law_id,name,effect_level,region_code,region_source)
		VALUES ('law_cn','测试法','法律','110000','auto')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_v6 (law_id,name,effect_level,celex)
		VALUES ('law_eu','GDPR','欧盟条例','32016R0679')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_v6 (law_id,name) VALUES ('law_nil','未标等级法')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE law`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ALTER TABLE law_v6 RENAME TO law`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=ON`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE meta SET value='6' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("打开 v6 库应自动迁移到 v7: %v", err)
	}
	defer db2.Close()

	// 回填口径：CN 条目、EU 条目（按效力+celex 判定）、等级未标条目按语料现状回填 CN。
	for _, want := range []struct{ id, jur string }{
		{"law_cn", "CN"}, {"law_eu", "EU"}, {"law_nil", "CN"},
	} {
		var got string
		if err := db2.QueryRow(`SELECT jurisdiction FROM law WHERE law_id=?`, want.id).Scan(&got); err != nil {
			t.Fatalf("法域回填缺失 %s: %v", want.id, err)
		}
		if got != want.jur {
			t.Errorf("%s 法域应回填 %s，实际 %q", want.id, want.jur, got)
		}
	}
	// 旧列旧值保留（地域标引不因重建丢失）。
	var rc, rs string
	if err := db2.QueryRow(`SELECT region_code, region_source FROM law WHERE law_id='law_cn'`).Scan(&rc, &rs); err != nil {
		t.Fatalf("地域标引列丢失: %v", err)
	}
	if rc != "110000" || rs != "auto" {
		t.Errorf("地域标引旧值丢失: %q %q", rc, rs)
	}
	// CHECK 扩展：美国类别可写；法域可写 US；非法效力仍拒。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level,jurisdiction)
		VALUES ('law_us','测试联邦法','联邦法律','US')`); err != nil {
		t.Fatalf("美国类别效力应可写: %v", err)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level)
		VALUES ('law_bad','非法等级','联邦州法')`); err == nil {
		t.Error("effect_level CHECK 应拒绝名单外取值")
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	db3.Close()
}

// TestMigrateV7ToV8 v7 库（element 无 confirm_status）自动升级：加法式加列、
// 存量要件一律 pending（旧库从未记录确认状态，不得默认视为已确认）。
func TestMigrateV7ToV8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "openlaw.db")
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`
		CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE element (
		  element_id TEXT PRIMARY KEY, article_id TEXT NOT NULL,
		  case_type TEXT NOT NULL, name TEXT NOT NULL,
		  description TEXT, how_to_attack TEXT);
		INSERT INTO meta(key,value) VALUES('schema_version','7');
		INSERT INTO element(element_id,article_id,case_type,name) VALUES('e1','a1','民间借贷','借贷合意');
	`); err != nil {
		t.Fatalf("构造 v7 库失败: %v", err)
	}
	raw.Close()

	db, err := Open(path)
	if err != nil {
		t.Fatalf("v7→v8 迁移失败: %v", err)
	}
	defer db.Close()
	if ok, _ := hasColumn(db.DB, "element", "confirm_status"); !ok {
		t.Fatal("confirm_status 列未出现")
	}
	var cs string
	if err := db.QueryRow(`SELECT confirm_status FROM element WHERE element_id='e1'`).Scan(&cs); err != nil {
		t.Fatal(err)
	}
	if cs != "pending" {
		t.Errorf("存量要件必须如实 pending（未确认≠已确认），实际 %q", cs)
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
}

// TestMigrateV13ToV14 v13 库（law 无 group_code、law_version 无 version_stage、
// 无 law_revision_point 表）自动升级：加法式加列、存量版本默认「正式」、
// revision 表可建且默认 pending、重复打开幂等。构造方式：先以当前版本建库，
// 再把三项 v14 特征删掉并回写 schema_version=13，模拟真实 v13 语料。
func TestMigrateV13ToV14(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		DELETE FROM law_revision_point;
		DROP TABLE law_revision_point;
		ALTER TABLE law_version DROP COLUMN version_stage;
		ALTER TABLE law DROP COLUMN group_code;
		UPDATE meta SET value='13' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v13 形态失败: %v", err)
	}
	if ok, _ := hasColumn(db.DB, "law", "group_code"); ok {
		db.Close()
		t.Fatal("构造失败：group_code 未删除")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_a','测试条例','行政法规')`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
		VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z')`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
		VALUES('v1','law_a','1996原文','1996-01-01','doc_a1')`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatalf("v13→v14 迁移失败: %v", err)
	}
	defer db.Close()

	if ok, _ := hasColumn(db.DB, "law", "group_code"); !ok {
		t.Fatal("group_code 列未出现")
	}
	if ok, _ := hasColumn(db.DB, "law_version", "version_stage"); !ok {
		t.Fatal("version_stage 列未出现")
	}
	// 存量版本必须如实「正式」，不得编造草案/修订
	var stage string
	if err := db.QueryRow(`SELECT version_stage FROM law_version WHERE version_id='v1'`).Scan(&stage); err != nil {
		t.Fatal(err)
	}
	if stage != "正式" {
		t.Errorf("存量版本默认必须为正式，实际 %q", stage)
	}
	if _, err := db.Exec(`INSERT INTO law_revision_point(law_id,src_version_id,dst_version_id,change_type,diff_summary,created_at)
		VALUES('law_a','v1','v1','修改','草案与正式稿在适用范围上的差异','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("law_revision_point 迁移后应可写入: %v", err)
	}
	if err := db.QueryRow(`SELECT confirm_status FROM law_revision_point LIMIT 1`).Scan(&stage); err != nil {
		t.Fatal(err)
	}
	if stage != "pending" {
		t.Errorf("revision_point 默认必须 pending（机器不裁决），实际 %q", stage)
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Errorf("schema_version 应为 %s，实际 %q", SchemaVersion, got)
	}
	db.Close()
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	db2.Close()
}

// v14LawDDL v14 形态的 law 表（列与 v15 完全一致，仅 effect_level CHECK 无 TW 五级）——
// 用于把当前库降级成真实 v14 语料形态，验证 upgradeToV15 十二步重建的「旧数据→新版本」链路。
const v14LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV14ToV15 v14 库自动升级：十二步重建保数据、旧 CHECK 换 TW 枚举、
// group_code 不丢、迁移报告如实、重复打开幂等。构造方式（v13 测试先例的「Open 后降级法」）：
// 先以当前版本建库并写入存量，再 DROP law_status 视图、以旧 CHECK 重建 law 并回写 schema_version=14。
func TestMigrateV14ToV15(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_cn','测试条例','某机关','行政法规','CN','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_cn','1996原文','1996-01-01','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	// 降级为 v14 形态。law_status 视图引用 law：重建前先删（migrate 链首同款处理）。
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v14LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='14' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v14 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒绝 TW 枚举（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_bad','中華民國憲法','TW憲法')`); err == nil {
		db.Close()
		t.Fatal("v14 形态不应接受 TW 枚举——构造失效")
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v14→v15 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	// 存量数据与列必须原样保留（十二步重建不得丢 group_code）。
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_cn'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "CN" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level) VALUES('law_tw','中華民國憲法','總統府','TW憲法')`); err != nil {
		t.Fatalf("迁移后 TW 枚举必须可写: %v", err)
	}
	// 各法域原文层级名不得撞进 CN 取值；TW 技术标识枚举外的写法必须仍被拒绝。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_bad2','x','地方自治法規')`); err == nil {
		t.Error("暂案名不在枚举内，迁移后仍应被拒绝")
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_bad3','x','TW地方自治法規')`); err == nil {
		t.Error("枚举外 TW 写法必须被拒绝")
	}
	// 迁移报告如实（真实发生过 v14→v15）。
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"14"`) {
		t.Errorf("迁移报告应注明 From=14: %s", raw)
	}
	db2.Close()

	db3, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开应幂等: %v", err)
	}
	defer db3.Close()
	var n int
	if err := db3.QueryRow(`SELECT count(*) FROM law WHERE law_id IN ('law_cn','law_tw')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("幂等打开不得动数据: %d", n)
	}
}

// v15LawDDL v15 形态的 law 表（列与 v16 完全一致，仅 effect_level CHECK 无 'TW條約協定'）——
// 用于把当前库降级成真实 v15 语料形态，验证 upgradeToV16 十二步重建链路。
const v15LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV15ToV16 v15 库自动升级：十二步重建保数据、旧 CHECK 换含條約協定枚举、
// 迁移报告如实（v14→v15 测试先例同款降级构造）。
func TestMigrateV15ToV16(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_tw15','中華民國憲法','總統府','TW憲法','TW','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_tw15','原文','1947-01-01','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v15LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='15' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v15 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒绝條約協定枚举而仍接受 TW憲法（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_bad','測試條約','TW條約協定')`); err == nil {
		db.Close()
		t.Fatal("v15 形态不应接受 TW條約協定——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_ok','中華民國憲法增修條文','TW憲法')`); err != nil {
		db.Close()
		t.Fatalf("v15 形态应仍接受 TW憲法: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v15→v16 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_y1','公民與政治權利國際公約','國際組織','TW條約協定','TW')`); err != nil {
		t.Fatalf("迁移后 TW條約協定 枚举必须可写: %v", err)
	}
	// 枚举外写法仍被拒；存量数据与列原样保留。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_bad2','x','條約協定')`); err == nil {
		t.Error("不带 TW 前缀的裸名不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_tw15'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "TW" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"15"`) {
		t.Errorf("迁移报告应注明 From=15: %s", raw)
	}
}

// v16LawDDL v16 形态的 law 表（列与 v17 完全一致，仅 effect_level CHECK 无 HK 三级）——
// 用于把当前库降级成真实 v16 语料形态，验证 upgradeToV17 十二步重建链路。
const v16LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV16ToV17 v16 库自动升级：十二步重建保数据、旧 CHECK 换含 HK 三级枚举、
// 迁移报告如实（v15→v16 测试先例同款降级构造）。
func TestMigrateV16ToV17(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_tw16','中華民國憲法','總統府','TW憲法','TW','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_tw16','原文','1947-01-01','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v16LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='16' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v16 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒绝 HK 三级枚举而仍接受 TW條約協定（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_hk_bad','测试条例','HK主法例')`); err == nil {
		db.Close()
		t.Fatal("v16 形态不应接受 HK主法例——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_tw_ok','公民與政治權利國際公約','TW條約協定')`); err != nil {
		db.Close()
		t.Fatalf("v16 形态应仍接受 TW條約協定: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v16→v17 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_hk1','釋義及通則條例',NULL,'HK主法例','HK')`); err != nil {
		t.Fatalf("迁移后 HK主法例 枚举必须可写: %v", err)
	}
	for _, lvl := range []string{"HK附屬法例", "HK文件"} {
		if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_hk2',?,?)`, "测试", lvl); err != nil {
			t.Fatalf("迁移后 %s 枚举必须可写: %v", lvl, err)
		}
		if _, err := db2.Exec(`DELETE FROM law WHERE law_id='law_hk2'`); err != nil {
			t.Fatal(err)
		}
	}
	// 枚举外写法仍被拒；存量数据与列原样保留。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_hk_bad2','x','HK条例')`); err == nil {
		t.Error("不带前缀的臆造写法不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_tw16'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "TW" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"16"`) {
		t.Errorf("迁移报告应注明 From=16: %s", raw)
	}
}

// v17LawDDL v17 形态的 law 表（列与 v18 完全一致，仅 effect_level CHECK 无 JP 六级）——
// 用于把当前库降级成真实 v17 语料形态，验证 upgradeToV18 十二步重建链路。
const v17LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV17ToV18 v17 库自动升级：十二步重建保数据、旧 CHECK 换含 JP 六级枚举、
// 迁移报告如实（v16→v17 测试先例同款降级构造）。
func TestMigrateV17ToV18(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_hk17','釋義及通則條例',NULL,'HK主法例','HK','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_hk17','原文','1968-11-15','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v17LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='17' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v17 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒绝 JP 六级枚举而仍接受 HK 三级（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_jp_bad','日本国憲法','JP憲法')`); err == nil {
		db.Close()
		t.Fatal("v17 形态不应接受 JP憲法——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_hk_ok','基本法','HK文件')`); err != nil {
		db.Close()
		t.Fatalf("v17 形态应仍接受 HK文件: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v17→v18 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_jp1','日本国憲法',NULL,'JP憲法','JP')`); err != nil {
		t.Fatalf("迁移后 JP憲法 枚举必须可写: %v", err)
	}
	for _, lvl := range []string{"JP法律", "JP政令", "JP勅令", "JP府省令", "JP規則"} {
		if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_jp2',?,?)`, "测试", lvl); err != nil {
			t.Fatalf("迁移后 %s 枚举必须可写: %v", lvl, err)
		}
		if _, err := db2.Exec(`DELETE FROM law WHERE law_id='law_jp2'`); err != nil {
			t.Fatal(err)
		}
	}
	// 枚举外写法仍被拒；存量数据与列原样保留。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_jp_bad2','x','JP条例')`); err == nil {
		t.Error("不带前缀的臆造写法不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_hk17'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "HK" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"17"`) {
		t.Errorf("迁移报告应注明 From=17: %s", raw)
	}
}

// v18LawDDL v18 形态的 law 表（列与 v19 完全一致，仅 effect_level CHECK 无 VN 十二级）——
// 用于把当前库降级成真实 v18 语料形态，验证 upgradeToV19 十二步重建链路。
const v18LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV18ToV19 v18 库自动升级：十二步重建保数据、旧 CHECK 换含 VN 十二级枚举、
// 迁移报告如实（v17→v18 测试先例同款降级构造）。
func TestMigrateV18ToV19(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_jp18','日本国憲法',NULL,'JP憲法','JP','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_jp18','原文','1946-11-03','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v18LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='18' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v18 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒绝 VN 十二级枚举而仍接受 JP 六级（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vn_bad','2013 Hiến pháp','VN宪法')`); err == nil {
		db.Close()
		t.Fatal("v18 形态不应接受 VN宪法——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_jp_ok','個人情報保護法','JP法律')`); err != nil {
		db.Close()
		t.Fatalf("v18 形态应仍接受 JP法律: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v18→v19 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_vn1','2013 Hiến pháp',NULL,'VN宪法','VN')`); err != nil {
		t.Fatalf("迁移后 VN宪法 枚举必须可写: %v", err)
	}
	for _, lvl := range []string{"VN法典", "VN法律", "VN法令", "VN决议", "VN政令", "VN决定", "VN指示", "VN通报", "VN联合通报", "VN合并文本", "VN公函"} {
		if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vn2',?,?)`, "测试", lvl); err != nil {
			t.Fatalf("迁移后 %s 枚举必须可写: %v", lvl, err)
		}
		if _, err := db2.Exec(`DELETE FROM law WHERE law_id='law_vn2'`); err != nil {
			t.Fatal(err)
		}
	}
	// 枚举外写法仍被拒；存量数据与列原样保留。
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vn_bad2','x','VN条例')`); err == nil {
		t.Error("不带前缀的臆造写法不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_jp18'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "JP" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"18"`) {
		t.Errorf("迁移报告应注明 From=18: %s", raw)
	}
}

// v19LawDDL v19 形态的 law 表（列与 v20 完全一致，仅 effect_level CHECK 无 VN行政文书）——
// 用于把当前库降级成真实 v19 语料形态，验证 upgradeToV20 十二步重建链路。
const v19LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV19ToV20 v19 库自动升级：十二步重建保数据，旧 CHECK 拒 VN行政文书、
// 迁移后可写（v18→v19 先例同款降级构造，docs/sources-vn.md §7.5）。
func TestMigrateV19ToV20(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_vn19','2013 Hiến pháp',NULL,'VN宪法','VN','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_a1','a1.md','md/a1.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
			VALUES('v1','law_vn19','原文','2013-12-31','doc_a1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v19LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='19' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v19 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒 VN行政文书而仍接受 VN公函（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vbh_bad','Công văn hợp nhất','VN行政文书')`); err == nil {
		db.Close()
		t.Fatal("v19 形态不应接受 VN行政文书——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_cv_ok','Công văn 123/CP','VN公函')`); err != nil {
		db.Close()
		t.Fatalf("v19 形态应仍接受 VN公函: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v19→v20 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_vbh1','Văn bản hành chính liên quan',NULL,'VN行政文书','VN')`); err != nil {
		t.Fatalf("迁移后 VN行政文书 枚举必须可写: %v", err)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vbh_bad2','x','VN行政文件')`); err == nil {
		t.Error("臆造写法不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_vn19'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "VN" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"19"`) {
		t.Errorf("迁移报告应注明 From=19: %s", raw)
	}
}

// v20VersionDDL v20 形态的 law_version 表（列与 v21 完全一致，仅时效 CHECK 仍是严格
// 晚于）——用于把当前库降级成真实 v20 语料形态，验证 upgradeToV21 十二步重建链路。
const v20VersionDDL = `CREATE TABLE law_version_old (
  version_id TEXT PRIMARY KEY,
  law_id TEXT NOT NULL REFERENCES law(law_id),
  version_no TEXT NOT NULL,
  effective_date TEXT NOT NULL,
  expire_date TEXT,
  doc_id TEXT NOT NULL REFERENCES document(doc_id),
  is_gongbao INTEGER NOT NULL DEFAULT 0,
  application_date TEXT,
  lang TEXT NOT NULL DEFAULT 'zho',
  version_stage TEXT NOT NULL DEFAULT '正式' CHECK (version_stage IN ('草案','正式','修订')),
  UNIQUE (law_id, version_no),
  CHECK (expire_date IS NULL OR expire_date > effective_date)
)`

// TestMigrateV20ToV21 v20 库自动升级：十二步重建 law_version 保数据、旧 CHECK 拒同日
// 零区间而迁移后可写（拍板 2026-12-02，docs/sources-tw.md §7.6；v19→v20 先例同款
// 降级构造）。
func TestMigrateV20ToV21(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,jurisdiction) VALUES('law_sd','同日废止条例','TW');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_sd','sd.md','md/sd.md',1,'aa','2026-01-01T00:00:00Z');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
			VALUES('v_sd','law_sd','20181031','2010-01-01','2018-10-31','doc_sd');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v20VersionDDL + `;
		INSERT INTO law_version_old SELECT version_id,law_id,version_no,effective_date,expire_date,
			doc_id,is_gongbao,application_date,lang,version_stage FROM law_version;
		DROP TABLE law_version;
		ALTER TABLE law_version_old RENAME TO law_version;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='20' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v20 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒同日零区间而仍接受正常区间（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
		VALUES('v_bad','law_sd','BAD','2018-10-31','2018-10-31','doc_sd')`); err == nil {
		db.Close()
		t.Fatal("v20 形态不应接受同日零区间——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
		VALUES('v_ok','law_sd','OK','2019-01-01','2020-01-01','doc_sd')`); err != nil {
		db.Close()
		t.Fatalf("v20 形态应仍接受正常区间: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM law_version WHERE version_id='v_ok'`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v20→v21 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
		VALUES('v_sd2','law_sd','V2','2018-10-31','2018-10-31','doc_sd')`); err != nil {
		t.Fatalf("迁移后同日零区间必须可写: %v", err)
	}
	if _, err := db2.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
		VALUES('v_bad2','law_sd','BAD2','2020-01-01','2019-01-01','doc_sd')`); err == nil {
		t.Error("失效日早于生效日仍必须拒写入")
	}
	// 存量数据原样保留（十二步重建不得丢列）。
	var eff, exp, stage string
	if err := db2.QueryRow(`SELECT effective_date, expire_date, version_stage FROM law_version WHERE version_id='v_sd'`).Scan(&eff, &exp, &stage); err != nil {
		t.Fatal(err)
	}
	if eff != "2010-01-01" || exp != "2018-10-31" || stage != "正式" {
		t.Errorf("存量版本行迁移后失真: [%s,%s) %s", eff, exp, stage)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"20"`) {
		t.Errorf("迁移报告应注明 From=20: %s", raw)
	}
	// 幂等：重复打开不得再动数据。
	db2.Close()
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("幂等打开失败: %v", err)
	}
	defer db3.Close()
	var n int
	if err := db3.QueryRow(`SELECT COUNT(*) FROM law_version`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("幂等打开不得动数据: %d %v", n, err)
	}
}

// v21LawDDL v21 形态的 law 表（列与 v22 完全一致，仅 effect_level CHECK 无 NMPA 四类；
// v21 未重建 law，此 DDL 即 v20 形态枚举）——用于把当前库降级成真实 v21 语料形态，
// 验证 upgradeToV22 十二步重建链路。
const v21LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV21ToV22 v21 库自动升级：十二步重建 law 保数据，旧 CHECK 拒 NMPA 四类而
// 仍接受既有 CN 级，迁移后可写（拍板 2026-12-02，docs/sources-nmpa.md §4；v19→v20 先例
// 同款降级构造）。
func TestMigrateV21ToV22(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_cn21','中华人民共和国药品管理法实施条例',NULL,'行政法规','CN','g1');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at)
			VALUES('doc_n1','n1.md','md/n1.md',1,'aa','2026-01-01T00:00:00Z');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v21LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='21' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v21 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒征求意见稿而仍接受既有 CN 级（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_nmpa_bad','医疗器械注册管理征求意见稿','征求意见稿')`); err == nil {
		db.Close()
		t.Fatal("v21 形态不应接受征求意见稿——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_cn_ok','某某部门公告','司法解释')`); err != nil {
		db.Close()
		t.Fatalf("v21 形态应仍接受既有 CN 级: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM law WHERE law_id='law_cn_ok'`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v21→v22 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	// 四类均可写（NMPA 全生命周期：征求意见→正式→废止解读链路）。
	for i, lvl := range []string{"规范性文件", "公告通告", "政策解读", "征求意见稿"} {
		if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES(?,'NMPA 测试条目','国家药监局',?,'CN')`,
			fmt.Sprintf("law_nmpa%d", i), lvl); err != nil {
			t.Fatalf("迁移后 %q 枚举必须可写: %v", lvl, err)
		}
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_nmpa_bad2','臆造条目','公示')`); err == nil {
		t.Error("臆造写法不得撞进枚举")
	}
	var gc, jl string
	if err := db2.QueryRow(`SELECT group_code, jurisdiction FROM law WHERE law_id='law_cn21'`).Scan(&gc, &jl); err != nil {
		t.Fatal(err)
	}
	if gc != "g1" || jl != "CN" {
		t.Errorf("存量列迁移后失真: group_code=%q jurisdiction=%q", gc, jl)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"21"`) {
		t.Errorf("迁移报告应注明 From=21: %s", raw)
	}
	// 幂等：重复打开不得再动数据。
	db2.Close()
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("幂等打开失败: %v", err)
	}
	defer db3.Close()
	var n int
	if err := db3.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil || n != 5 {
		t.Fatalf("幂等打开不得动数据: %d %v", n, err)
	}
}

// v22LawDDL v22 形态的 law 表（列与 v23 完全一致，仅 effect_level CHECK 无 VN 十四级）——
// 用于把当前库降级成真实 v22 语料形态，验证 upgradeToV23 十二步重建链路。
const v22LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','规范性文件','公告通告','政策解读','征求意见稿')),
  is_local INTEGER NOT NULL DEFAULT 0,
  remark TEXT,
  eli TEXT,
  celex TEXT,
  jurisdiction TEXT,
  region_code TEXT,
  region_source TEXT,
  region_rule TEXT,
  region_reviewer TEXT,
  region_reviewed_at TEXT,
  subject_code TEXT,
  subject_source TEXT,
  subject_rule TEXT,
  subject_reviewer TEXT,
  subject_reviewed_at TEXT,
  doc_form TEXT,
  group_code TEXT
)`

// TestMigrateV22ToV23 v22 库自动升级：十二步重建 law 保数据，旧 CHECK 拒 VN 十四级而
// 仍接受既有 NMPA 四类，迁移后新级可写（拍板 2026-12-06 扩表，docs/sources-vn.md §7.8；
// v21→v22 同款降级构造）。
func TestMigrateV22ToV23(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_vn22','Nghị định 112/2017/NĐ-CP','Chính phủ','VN政令','VN','g1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v22LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='22' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v22 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒 VN敕令而仍接受既有 VN政令（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_v23_bad','臆造敕令','VN敕令')`); err == nil {
		db.Close()
		t.Fatal("v22 形态不应接受 VN敕令——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_vn_ok','既有通报','VN通报')`); err != nil {
		t.Fatalf("v22 形态应仍接受既有 VN 级: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM law WHERE law_id='law_vn_ok'`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v22→v23 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	// 十四新级均可写（§7.8 逐项对应设级）。
	for i, lvl := range []string{"VN敕令", "VN令", "VN规划", "VN联合决议", "VN协定", "VN汇编文本",
		"VN公约", "VN其它文书", "VN通知", "VN部际通报", "VN敕律", "VN议定书", "VN备忘录", "VN协议"} {
		if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES(?,'VBPL 测试条目','Chính phủ',?,'VN')`,
			fmt.Sprintf("law_v23_%d", i), lvl); err != nil {
			t.Fatalf("迁移后 %q 枚举必须可写: %v", lvl, err)
		}
	}
	var jl string
	if err := db2.QueryRow(`SELECT jurisdiction FROM law WHERE law_id='law_vn22'`).Scan(&jl); err != nil || jl != "VN" {
		t.Errorf("存量 VN 条目迁移后失真: %q %v", jl, err)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"22"`) {
		t.Errorf("迁移报告应注明 From=22: %s", raw)
	}
	// 幂等：重复打开不得再动数据。
	db2.Close()
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("幂等打开失败: %v", err)
	}
	defer db3.Close()
	var n int
	if err := db3.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil || n != 15 {
		t.Fatalf("幂等打开不得动数据: %d %v", n, err)
	}
}
