package validate

import (
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// countWhere 通用计数（测试断言用，失败即致命）。
func countWhere(t *testing.T, db *store.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRegisterManualAliasesDryRunWritesNothing(t *testing.T) {
	db := setupLawNameDB(t)
	rows := []ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf", Basis: "官方文本沿用此名"}}
	rep, err := RegisterManualAliases(db, rows, "张三", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Applied || rep.Added != 1 || rep.Total != 1 || rep.Rejected != 0 {
		t.Fatalf("干跑应为「将会新增 1」：%+v", rep)
	}
	if !strings.HasPrefix(rep.Rows[0].Status, "will_add") {
		t.Fatalf("行状态应如实标 will_add：%s", rep.Rows[0].Status)
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM law_alias WHERE source=?`, AliasSourceManual); n != 0 {
		t.Fatalf("干跑不得写 law_alias，实得 %d", n)
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM alias_log`); n != 0 {
		t.Fatalf("干跑不得写 alias_log，实得 %d", n)
	}
}

func TestRegisterManualAliasesApplyWritesAliasAndSignedLog(t *testing.T) {
	db := setupLawNameDB(t)
	rows := []ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf", Basis: "官方新闻稿引用名核对"}}
	rep, err := RegisterManualAliases(db, rows, "张三", true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Applied || rep.Added != 1 {
		t.Fatalf("应已写入 1 条：%+v", rep)
	}
	var source string
	var art any
	if err := db.QueryRow(`SELECT source, source_article_id FROM law_alias WHERE alias=? AND law_id=?`,
		"〈反外国制裁法〉", "l_pbf").Scan(&source, &art); err != nil {
		t.Fatalf("law_alias 应有人工登记行: %v", err)
	}
	if source != AliasSourceManual {
		t.Fatalf("来源应为 %s，实得 %s", AliasSourceManual, source)
	}
	var action, actor, reason string
	if err := db.QueryRow(`SELECT action, actor, COALESCE(reason,'') FROM alias_log WHERE alias=?`,
		"〈反外国制裁法〉").Scan(&action, &actor, &reason); err != nil {
		t.Fatalf("alias_log 应有登记审计行: %v", err)
	}
	if action != "add" || actor != "张三" || reason != "官方新闻稿引用名核对" {
		t.Fatalf("审计行署名/依据不符: %s %s %s", action, actor, reason)
	}
}

func TestRegisterManualAliasesApplyRequiresSignature(t *testing.T) {
	db := setupLawNameDB(t)
	rows := []ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf"}}
	for _, r := range []string{"", "   "} {
		if _, err := RegisterManualAliases(db, rows, r, true); err == nil {
			t.Fatalf("未署名（%q）apply 必须拒绝执行", r)
		}
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM alias_log`); n != 0 {
		t.Fatalf("未署名拒绝后不得有任何写入，实得 %d", n)
	}
	// 干跑不受署名强制约束（不写库无需署名）
	if _, err := RegisterManualAliases(db, rows, "", false); err != nil {
		t.Fatalf("干跑无需署名: %v", err)
	}
}

func TestRegisterManualAliasesRejections(t *testing.T) {
	db := setupLawNameDB(t)
	rows := []ManualAliasRow{
		{AliasRaw: "某某条例", LawID: "l_nope"},           // 编号不存在
		{AliasRaw: "《》 ", LawID: "l_pbf"},             // 引用名规范化后为空
		{AliasRaw: "反外国制裁法", LawID: ""},               // 编号为空
		{AliasRaw: "《中华人民共和国反外国制裁法》", LawID: "l_pbf"}, // 与自身名称相同（冗余）
		{AliasRaw: "公司法", LawID: "l_pbf"},             // 该简称已属另一部法规
	}
	rep, err := RegisterManualAliases(db, rows, "张三", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rejected != 5 || rep.Added != 0 {
		t.Fatalf("5 行应全部拒绝：%+v", rep)
	}
	want := []string{"不在法规库", "引用名为空", "法规编号为空", "自身名称/简称相同", "与语料名称冲突"}
	for i, w := range want {
		if !strings.Contains(rep.Rows[i].Status, w) {
			t.Errorf("第 %d 行拒绝原因应含 %q，实得 %s", i+1, w, rep.Rows[i].Status)
		}
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM law_alias`); n != 0 {
		t.Fatalf("整批拒绝不得写库，实得 %d", n)
	}
}

func TestRegisterManualAliasesIdempotent(t *testing.T) {
	db := setupLawNameDB(t)
	rows := []ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf", Basis: "首次登记"}}
	if _, err := RegisterManualAliases(db, rows, "张三", true); err != nil {
		t.Fatal(err)
	}
	rep, err := RegisterManualAliases(db, rows, "李四", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Already != 1 || rep.Added != 0 {
		t.Fatalf("重复登记应幂等跳过：%+v", rep)
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM law_alias WHERE alias=?`, "〈反外国制裁法〉"); n != 1 {
		t.Fatalf("law_alias 应仍只有 1 行，实得 %d", n)
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM alias_log`); n != 1 {
		t.Fatalf("幂等跳过不得追加审计，实得 %d", n)
	}
}

// 同名多法（语料自身两部同名法规）：允许并列登记，解析必须仍并列候选交人工，
// 不得静默丢掉另一候选。
func TestRegisterManualAliasesSameNameParallel(t *testing.T) {
	db := setupLawNameDB(t)
	for _, lawID := range []string{"l_aqf1", "l_aqf2"} {
		rep, err := RegisterManualAliases(db,
			[]ManualAliasRow{{AliasRaw: "〈安全生产法〉", LawID: lawID, Basis: "同名两部逐条登记交人工"}}, "张三", true)
		if err != nil {
			t.Fatal(err)
		}
		if rep.Added != 1 {
			t.Fatalf("同名多法第二目标应并列新增：%+v", rep)
		}
	}
	res, err := ResolveLawName(db, "〈安全生产法〉")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Candidates) != 2 || !res.Ambiguous {
		t.Fatalf("解析必须并列两部同名候选交人工：%+v", res.Candidates)
	}
}

// 指向名称不同的另一部法规：并列冲突，必须拒（不自动改判）。
func TestRegisterManualAliasesParallelConflict(t *testing.T) {
	db := setupLawNameDB(t)
	if _, err := RegisterManualAliases(db,
		[]ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf", Basis: "确认指向反外国制裁法"}}, "张三", true); err != nil {
		t.Fatal(err)
	}
	rep, err := RegisterManualAliases(db,
		[]ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_gssf", Basis: "误标"}}, "李四", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Rejected != 1 || !strings.Contains(rep.Rows[0].Status, "并列冲突") {
		t.Fatalf("指向不同名法规必须按并列冲突拒绝：%s", rep.Rows[0].Status)
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM alias_log WHERE actor='李四'`); n != 0 {
		t.Fatalf("拒绝行不得留登记审计，实得 %d", n)
	}
}

// TestResolveLawNameAfterManualRegister 端到端：登记后的书名号变体引用名必须经别名层
// 命中（〈〉不被规范化剥除，登记与解析同口径才命中——这正是人工登记承接的场景）。
func TestResolveLawNameAfterManualRegister(t *testing.T) {
	db := setupLawNameDB(t)
	if _, err := RegisterManualAliases(db,
		[]ManualAliasRow{{AliasRaw: "〈反外国制裁法〉", LawID: "l_pbf", Basis: "引用原文写法"}}, "张三", true); err != nil {
		t.Fatal(err)
	}
	res, err := ResolveLawName(db, "〈反外国制裁法〉")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Candidates) != 1 || res.Candidates[0].LawID != "l_pbf" {
		t.Fatalf("应唯一命中 l_pbf：%+v", res.Candidates)
	}
	if res.Candidates[0].ResolvedFrom != ResolvedFromAlias || res.Candidates[0].AliasSource != AliasSourceManual {
		t.Fatalf("命中依据应为别名层人工登记：%+v", res.Candidates[0])
	}
}
