package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// 本文件 fixture 镜像 2026-12-01 实查的官方批量 dump 形态：UTF-8 BOM、顶层
// UpdateDate + Laws[]、逐件 LawLevel/LawURL/LawModifiedDate（yyyymmdd）。

// twWriteDumpManifest 在 dataDir 的 api 目录写两份 dump fixture。
func twWriteDumpManifest(t *testing.T, dir, lawJSON, orderJSON string) {
	t.Helper()
	api := filepath.Join(dir, "incoming", "tw", "api")
	if err := os.MkdirAll(api, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(api, "ChLaw.json"), []byte(lawJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(api, "ChOrder.json"), []byte(orderJSON), 0o644); err != nil {
		t.Fatal(err)
	}
}

// twDumpJSON 组装 dump fixture：带真实文件同款 BOM，条目为 twDumpEntry 串。
func twDumpJSON(update string, entries ...string) string {
	return "\ufeff{\"UpdateDate\":\"" + update + "\",\"Laws\":[" + strings.Join(entries, ",") + "]}"
}

func twDumpEntry(pcode, level, mod string) string {
	s := `{"LawLevel":"` + level +
		`","LawURL":"https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=` + pcode + `"`
	if mod != "" {
		s += `,"LawModifiedDate":"` + mod + `"`
	}
	return s + `,"LawArticles":"list"}`
}

func TestLoadTWLevelManifest(t *testing.T) {
	dir := t.TempDir()
	twWriteDumpManifest(t, dir,
		twDumpJSON("2026-11-20 上午 12:00:00",
			twDumpEntry("A0000001", "憲法", "19470101"),
			twDumpEntry("H0000001", "法律", "20250124"),
			twDumpEntry("Z0000001", "行政規則", "")),
		twDumpJSON("2026-11-20 上午 12:00:00",
			twDumpEntry("O0000001", "命令", "20200305")))
	lv, err := LoadTWLevelManifest(filepath.Join(dir, "incoming", "tw", "api"))
	if err != nil {
		t.Fatal(err)
	}
	if lv.Size() != 4 {
		t.Fatalf("条目数: %d", lv.Size())
	}
	if lv.UpdateDate != "2026-11-20 上午 12:00:00" {
		t.Fatalf("UpdateDate: %q", lv.UpdateDate)
	}
	for _, tc := range []struct {
		pcode, level, src, mod string
	}{
		{"A0000001", "TW憲法", "憲法", "1947-01-01"},
		{"H0000001", "TW法律", "法律", "2025-01-24"},
		{"Z0000001", "", "行政規則", ""}, // 表外 LawLevel：Level 空串 fail-closed
		{"O0000001", "TW法規命令", "命令", "2020-03-05"},
	} {
		e, ok := lv.Get(tc.pcode)
		if !ok {
			t.Fatalf("pcode %s 不在 manifest", tc.pcode)
		}
		if e.Level != tc.level || e.SourceLevel != tc.src || e.ModDate != tc.mod {
			t.Fatalf("pcode %s: %+v", tc.pcode, e)
		}
	}
	if lv.Counts["命令"] != 1 || lv.Counts["法律"] != 1 || lv.Counts["行政規則"] != 1 {
		t.Fatalf("LawLevel 计数: %+v", lv.Counts)
	}
	if _, ok := lv.Get("x9999999"); ok {
		t.Fatal("小写 pcode 查得命中不应扩大")
	}
}

func TestLoadTWLevelManifestErrors(t *testing.T) {
	dir := t.TempDir()
	api := filepath.Join(dir, "incoming", "tw", "api")
	if err := os.MkdirAll(api, 0o755); err != nil {
		t.Fatal(err)
	}
	// 只有 Law 一份 = manifest 不完整，按缺失处理（调用方退回面包屑规则）。
	if err := os.WriteFile(filepath.Join(api, "ChLaw.json"),
		[]byte(twDumpJSON("x", twDumpEntry("A0000001", "憲法", ""))), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTWLevelManifest(api); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("缺 ChOrder.json 必须报 ErrNotExist: %v", err)
	}
	// 两份在档但坏 JSON：硬错误，不做半份 manifest。
	if err := os.WriteFile(filepath.Join(api, "ChOrder.json"), []byte(`{"Laws":[`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTWLevelManifest(api); err == nil || !strings.Contains(err.Error(), "ChOrder.json") {
		t.Fatalf("坏 JSON 必须报硬错误并指名文件: %v", err)
	}
	// 结构在但 Laws 为空 → 0 条目按结构变更硬错误。
	if err := os.WriteFile(filepath.Join(api, "ChLaw.json"), []byte(twDumpJSON("x")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(api, "ChOrder.json"), []byte(twDumpJSON("x")), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTWLevelManifest(api); err == nil || !strings.Contains(err.Error(), "pcode") {
		t.Fatalf("空 dump 必须报结构变更: %v", err)
	}
}

func TestTWDumpDateISO(t *testing.T) {
	for in, want := range map[string]string{
		"19470101":  "1947-01-01",
		"20250124":  "2025-01-24",
		"":          "",
		"1140124":   "", // 6 位民國年不猜
		"2025-1-24": "",
		"20251301":  "", // 月份越界
		"20250132":  "", // 日越界
		"20x50124":  "",
	} {
		if got := twDumpDateISO(in); got != want {
			t.Fatalf("twDumpDateISO(%q)=%q want %q", in, got, want)
		}
	}
}

// seedTWLaw SQL 直插一行 TW 法（document 落判态可控），供改标测试。
func seedTWLaw(t *testing.T, db *store.DB, lawID, name, level, confirm string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO law(law_id,name,effect_level,jurisdiction) VALUES(?,?,?,'TW')`,
		lawID, name, level); err != nil {
		t.Fatal(err)
	}
	docID := lawID
	if _, err := db.Exec(`INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at,confirm_status)
		VALUES(?,?,?,10,'aa','2026-01-01T00:00:00Z',?)`, docID, docID+".md", "md/"+docID+".md", confirm); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id)
		VALUES(?,?, '现行','2020-01-01',?)`, "v_"+lawID, lawID, docID); err != nil {
		t.Fatal(err)
	}
}

// TestRunTWRelabel 历史批次按面包屑误标的行按 manifest 改标：只动 pending 行、
// 逐行 import_log 留痕、重跑幂等；Y 系列/manifest 外/表外 LawLevel/编号形态异常
// 各归各账，恒等式成立；manifest 不在档直接拒绝。
func TestRunTWRelabel(t *testing.T) {
	dir, db := setupTWTest(t, nil)

	if _, err := RunTWRelabel(dir, db, RunTWRelabelOptions{}); err == nil ||
		!strings.Contains(err.Error(), "-fetchapi") {
		t.Fatalf("manifest 缺失必须拒绝并给 -fetchapi 指引: %v", err)
	}

	twWriteDumpManifest(t, dir,
		twDumpJSON("2026-11-20 上午 12:00:00",
			twDumpEntry("H0000001", "命令", ""),    // 历史误标 TW法律 → 改标 TW法規命令
			twDumpEntry("G0000001", "法律", ""),    // 本就正确 → Same
			twDumpEntry("A0000001", "憲法", ""),    // 误标 TW法律 → 改标 TW憲法
			twDumpEntry("N0000002", "命令", ""),    // 已人工落判：层级虽应改也不动
			twDumpEntry("Z0000001", "行政規則", "")), // 表外 LawLevel → UnknownLevel
		twDumpJSON("2026-11-20 上午 12:00:00"))
	seedTWLaw(t, db, "tw_h0000001", "經濟部組織法", "TW法律", "pending")
	seedTWLaw(t, db, "tw_g0000001", "中央標準法", "TW法律", "pending")
	seedTWLaw(t, db, "tw_a0000001", "中華民國憲法", "TW法律", "pending")
	seedTWLaw(t, db, "tw_z0000001", "某行政規則", "TW法律", "pending")
	seedTWLaw(t, db, "tw_n0000002", "已人工落判法", "TW法律", "confirmed") // 不动
	seedTWLaw(t, db, "tw_y1234567", "已终止條約", "TW條約協定", "pending")  // manifest 外
	seedTWLaw(t, db, "tw_12345678", "编号形态异常", "TW法律", "pending")   // BadID

	dry, err := RunTWRelabel(dir, db, RunTWRelabelOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if dry.Scanned != 7 || dry.Updated != 2 || dry.Same != 1 ||
		dry.NotInManifest != 1 || dry.UnknownLevel != 1 || dry.NotPending != 1 || dry.BadID != 1 {
		t.Fatalf("dry-run 计数: %+v", dry)
	}
	if dry.Scanned != dry.Same+dry.Updated+dry.NotInManifest+dry.UnknownLevel+dry.NotPending+dry.BadID {
		t.Fatal("恒等式不成立（dry-run）")
	}
	if n := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_h0000001'`); n != "TW法律" {
		t.Fatalf("dry-run 不得写库: %s", n)
	}
	if n := countRows(t, db, "import_log"); n != 0 {
		t.Fatalf("dry-run 不得留痕: %d", n)
	}

	rep, err := RunTWRelabel(dir, db, RunTWRelabelOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Updated != 2 || rep.ManifestUpdate != "2026-11-20 上午 12:00:00" {
		t.Fatalf("改标计数: %+v", rep)
	}
	for id, want := range map[string]string{"tw_h0000001": "TW法規命令", "tw_a0000001": "TW憲法",
		"tw_z0000001": "TW法律", "tw_n0000002": "TW法律", "tw_y1234567": "TW條約協定"} {
		if got := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='`+id+`'`); got != want {
			t.Fatalf("%s 层级 %q want %q", id, got, want)
		}
	}
	if n := countRows(t, db, "import_log"); n != 2 {
		t.Fatalf("改标须逐行 import_log 留痕: %d", n)
	}
	if n := queryString(t, db, `SELECT result FROM import_log ORDER BY import_id LIMIT 1`); n != "success" {
		t.Fatalf("留痕 result 按既有枚举应为 success: %s", n)
	}
	// 改标按 law_id 字典序执行，第一行是 tw_a0000001（憲法）。
	if j := queryString(t, db, `SELECT reason FROM import_log ORDER BY import_id LIMIT 1`); !strings.Contains(j, "层级改标") || !strings.Contains(j, "憲法") {
		t.Fatalf("留痕须带改标说明与 LawLevel 原文: %s", j)
	}
	if j := queryString(t, db, `SELECT reason FROM import_log ORDER BY import_id LIMIT 1 OFFSET 1`); !strings.Contains(j, "tw_h0000001") || !strings.Contains(j, "「命令」") {
		t.Fatalf("改标留痕须指名条目与 LawLevel 原文: %s", j)
	}
	if n := queryString(t, db, `SELECT COALESCE(doc_id,'') FROM import_log ORDER BY import_id LIMIT 1`); n != "tw_h0000001" && n != "tw_a0000001" {
		t.Fatalf("留痕须挂真实 doc_id: %s", n)
	}
	// 法域由新层级重新推导（TW* 恒 TW）。
	if got := queryString(t, db, `SELECT jurisdiction FROM law WHERE law_id='tw_h0000001'`); got != "TW" {
		t.Fatalf("法域: %s", got)
	}

	// 重跑幂等：全部归 Same/各归各账，Updated=0。
	again, err := RunTWRelabel(dir, db, RunTWRelabelOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Updated != 0 || again.Same != 3 {
		t.Fatalf("重跑幂等: %+v", again)
	}
	if n := countRows(t, db, "import_log"); n != 2 {
		t.Fatalf("幂等重跑不得重复留痕: %d", n)
	}
}
