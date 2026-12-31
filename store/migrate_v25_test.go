package store

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// v24LawDDL v24 形态的 law 表（列与 v25 完全一致，仅 effect_level CHECK 无
// 「总统文书」）——TestMigrateV24ToV25 的降级构造。
const v24LawDDL = `CREATE TABLE law_old (
  law_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT,
  issuer TEXT,
  effect_level TEXT CHECK (effect_level IN ('宪法','法律','行政法规','监察法规','地方性法规','部门规章','地方政府规章','司法解释','其他','欧盟条例','欧盟指令','欧盟决定','美国宪法','联邦法律','联邦规章','行政命令','联邦条约','TW憲法','TW法律','TW法規命令','TW行政規則','TW地方法規','TW條約協定','HK主法例','HK附屬法例','HK文件','JP憲法','JP法律','JP政令','JP勅令','JP府省令','JP規則','VN宪法','VN法典','VN法律','VN法令','VN决议','VN政令','VN决定','VN指示','VN通报','VN联合通报','VN合并文本','VN公函','VN行政文书','VN敕令','VN令','VN规划','VN联合决议','VN协定','VN汇编文本','VN公约','VN其它文书','VN通知','VN部际通报','VN敕律','VN议定书','VN备忘录','VN协议','规范性文件','公告通告','政策解读','征求意见稿','州法律','州规章')),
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

// TestMigrateV24ToV25 v24 库自动升级：十二步重建 law 保数据，旧 CHECK 拒
// 「总统文书」而仍接受既有联邦五级，迁移后「总统文书」可写（PPP 通道落地，
// docs/sources-us.md §6.2；v23→v24 同款降级构造）。
func TestMigrateV24ToV25(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "openlaw.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction,group_code)
			VALUES('law_us24','Test Federal Regulation','GPO','联邦规章','US','g1');
	`); err != nil {
		db.Close()
		t.Fatalf("构造存量失败: %v", err)
	}
	if _, err := db.Exec(`DROP VIEW law_status; PRAGMA foreign_keys=OFF;` + v24LawDDL + `;
		INSERT INTO law_old SELECT law_id,name,short_name,issuer,effect_level,is_local,remark,eli,celex,
			jurisdiction,region_code,region_source,region_rule,region_reviewer,region_reviewed_at,
			subject_code,subject_source,subject_rule,subject_reviewer,subject_reviewed_at,doc_form,group_code
			FROM law;
		DROP TABLE law;
		ALTER TABLE law_old RENAME TO law;
		PRAGMA foreign_keys=ON;
		UPDATE meta SET value='24' WHERE key='schema_version';
	`); err != nil {
		db.Close()
		t.Fatalf("构造 v24 形态失败: %v", err)
	}
	// 旧 CHECK 必须拒「总统文书」而仍接受既有「联邦法律」（证明降级构造真实有效）。
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_v25_bad','臆造总统文书','总统文书')`); err == nil {
		db.Close()
		t.Fatal("v24 形态不应接受 总统文书——构造失效")
	}
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level) VALUES('law_us_ok','既有联邦法','联邦法律')`); err != nil {
		t.Fatalf("v24 形态应仍接受既有联邦级: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM law WHERE law_id='law_us_ok'`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("v24→v25 迁移失败: %v", err)
	}
	defer db2.Close()
	if got := getVersion(t, path); got != SchemaVersion {
		t.Fatalf("schema_version 应为 %s，实际 %s", SchemaVersion, got)
	}
	if _, err := db2.Exec(`INSERT INTO law(law_id,name,issuer,effect_level,jurisdiction) VALUES('law_v25_ppp','Inaugural Address','Office of the Press Secretary','总统文书','US')`); err != nil {
		t.Fatalf("迁移后「总统文书」枚举必须可写: %v", err)
	}
	var jl string
	if err := db2.QueryRow(`SELECT jurisdiction FROM law WHERE law_id='law_us24'`).Scan(&jl); err != nil || jl != "US" {
		t.Errorf("存量联邦条目迁移后失真: %q %v", jl, err)
	}
	var raw string
	if err := db2.QueryRow(`SELECT value FROM meta WHERE key='migration_report'`).Scan(&raw); err != nil {
		t.Fatalf("应留迁移报告: %v", err)
	}
	if !strings.Contains(raw, `"from":"24"`) {
		t.Errorf("迁移报告应注明 From=24: %s", raw)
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
	var n int
	if err := db3.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("幂等打开动了数据: %d %v", n, err)
	}
	db3.Close()
	_ = fmt.Sprint() // 保持 import 组稳定（与 v24 测试同型）
}
