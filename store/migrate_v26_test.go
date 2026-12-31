package store

import (
	"path/filepath"
	"testing"
)

// TestMigrateV25ToV26 v25 库自动升级：law_version +version_seq（版本链 版本序，
// 拍板 559 选②）。加法式纯 ALTER：存量行 NULL（未编序如实），既有版本/条文/区间
// 零扰动，迁移后版本序可写、按版本序可查（docs/sources-us.md §6.5 版本链入账）。
func TestMigrateV25ToV26(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// 存量：一法两版本（修订链）+ 条文——迁移前后逐一对账。
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,effect_level,jurisdiction) VALUES('law_chain','既有法','联邦法律','US');
		INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at,confirm_status)
			VALUES('law_chain_v1','v1.xml','xml/v1.xml',1,'s1','2026-01-01T00:00:00Z','pending'),
			       ('law_chain_v2','v2.xml','xml/v2.xml',2,'s2','2026-01-01T00:00:00Z','pending');
		INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id,lang)
			VALUES('law_chain_2020制定','law_chain','2020制定','2020-01-01','2023-01-01','law_chain_v1','zho'),
			       ('law_chain_2023修订','law_chain','2023修订','2023-01-01',NULL,'law_chain_v2','zho');
		INSERT INTO article(article_id,version_id,article_no,content,md_path,doc_id,parser_version)
			VALUES('a1','law_chain_2020制定','SEC. 1','旧文','md/law_chain.md','law_chain_v1','p'),
			       ('a2','law_chain_2023修订','SEC. 1','新文','md/law_chain.md','law_chain_v2','p');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	// 降级构造 v25 形态：删列后重建（模拟 v25 库无 version_seq）。
	if _, err := db.Exec(`
		PRAGMA foreign_keys=OFF;
		CREATE TABLE law_version_v25 AS SELECT version_id,law_id,version_no,effective_date,expire_date,
			doc_id,is_gongbao,application_date,lang,version_stage FROM law_version;
		DROP TABLE law_version;
		CREATE TABLE law_version (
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
		  CHECK (expire_date IS NULL OR expire_date >= effective_date)
		);
		INSERT INTO law_version SELECT * FROM law_version_v25;
		DROP TABLE law_version_v25;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='25' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v25 形态失败: %v", err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v25→v26 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	// 列在位且存量行 NULL（未编序如实）。
	var n int
	if err := db2.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('law_version') WHERE name='version_seq'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("version_seq 列缺失: %d %v", n, err)
	}
	if err := db2.QueryRow(`SELECT COUNT(*) FROM law_version WHERE version_seq IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("存量行不应被编序: %d %v", n, err)
	}
	// 零扰动对账：法/版本/条文/区间逐一。
	for _, q := range []struct{ sql, want string }{
		{`SELECT COUNT(*) FROM law`, "1"},
		{`SELECT COUNT(*) FROM law_version`, "2"},
		{`SELECT COUNT(*) FROM article`, "2"},
		{`SELECT GROUP_CONCAT(version_no||'|'||effective_date||'|'||COALESCE(expire_date,''), ';') FROM (SELECT version_no,effective_date,expire_date FROM law_version ORDER BY effective_date)`, "2020制定|2020-01-01|2023-01-01;2023修订|2023-01-01|"},
	} {
		var got string
		if err := db2.QueryRow(q.sql).Scan(&got); err != nil {
			t.Fatalf("对账查询失败 %s: %v", q.sql, err)
		}
		if got != q.want {
			t.Errorf("零扰动失真: %s = %q，期望 %q", q.sql, got, q.want)
		}
	}
	// 迁移后版本序可写、按版本序可查。
	if _, err := db2.Exec(`UPDATE law_version SET version_seq=1 WHERE version_id='law_chain_2020制定'`); err != nil {
		t.Fatalf("版本序可写: %v", err)
	}
	if _, err := db2.Exec(`UPDATE law_version SET version_seq=2 WHERE version_id='law_chain_2023修订'`); err != nil {
		t.Fatalf("版本序可写: %v", err)
	}
	var vid string
	if err := db2.QueryRow(`SELECT version_id FROM law_version WHERE law_id='law_chain' ORDER BY version_seq DESC LIMIT 1`).Scan(&vid); err != nil || vid != "law_chain_2023修订" {
		t.Fatalf("按版本序取最新版本失真: %q %v", vid, err)
	}
	// 幂等：重复打开不得再动数据。
	db2.Close()
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("幂等打开失败: %v", err)
	}
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("幂等打开后版本失真: %s", got)
	}
	if err := db3.QueryRow(`SELECT COUNT(*) FROM law_version WHERE version_seq IS NOT NULL`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("幂等打开动了版本序: %d %v", n, err)
	}
	db3.Close()
}
