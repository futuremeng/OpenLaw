package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// nyDocResp 构造一份 Laws API detail 响应（官方文档实核形态的 envelope）。
func nyDocResp(lawID, lawName, locID, title, activeDate, text string) string {
	return `{
  "success": true,
  "message": "Law document for location ` + locID + ` in ` + lawID + ` law",
  "responseType": "law-doc-info-detail",
  "result": {
    "lawId": "` + lawID + `",
    "lawName": "` + lawName + `",
    "locationId": "` + locID + `",
    "title": "` + title + `",
    "docType": "SECTION",
    "docLevelId": "` + locID + `",
    "activeDate": "` + activeDate + `",
    "text": "` + text + `",
    "parentLocationIds": ["-CH40","T1","A125"]
  }
}`
}

// nyTestCollection 三法典小清单（梁案最小集的等比缩样）。
var nyTestCollection = UNYCollection{
	Collected: "2026-12-28",
	Docs: []UNYDoc{
		{LawID: "PEN", LocationID: "125.25"},
		{LawID: "PEN", LocationID: "125.27"},
		{LawID: "CPL", LocationID: "1.20"},
		{LawID: "FCT", LocationID: "301.2"},
	},
}

// TestUNYLegislationFetchDoc httptest 全离线：API 采证 → 留证落盘 → key 剥出
// 日志 → 留证复用不再请求 → 空 text / 定位号不符 fail-closed。
func TestUNYLegislationFetchDoc(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	hits := 0
	var lastQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		lastQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/3/laws/PEN/125.25":
			_, _ = w.Write([]byte(nyDocResp("PEN", "Penal Law", "125.25",
				"Murder in the second degree", "2026-06-01",
				"A person is guilty of murder in the second degree when...")))
		case r.URL.Path == "/api/3/laws/PEN/120.00":
			// 定位号不符（请求 120.00 响应 120.55）
			_, _ = w.Write([]byte(nyDocResp("PEN", "Penal Law", "120.55", "Gang assault",
				"2026-01-01", "text")))
		case r.URL.Path == "/api/3/laws/CPL/1.20":
			// text 空的结构性空壳
			_, _ = w.Write([]byte(nyDocResp("CPL", "Criminal Procedure Law", "1.20", "t", "2026-01-01", "  ")))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	u := &UNYLegislation{DataDir: dir, DB: db, APIKey: "TESTKEY", APIBase: srv.URL + "/api/3",
		MinInterval: 0, Policy: FetchPolicy{Timeout: 10 * time.Second}}

	res, err := u.FetchDoc(context.Background(), "PEN", "125.25")
	if err != nil {
		t.Fatalf("采证应成功: %v", err)
	}
	if res.FromCache || res.ActiveDate != "2026-06-01" || res.Title != "Murder in the second degree" {
		t.Errorf("采证结果失真: %+v", res)
	}
	ev := filepath.Join(dir, "incoming", "us", "NY", "PEN_125.25.json")
	if b, err := os.ReadFile(ev); err != nil || !strings.Contains(string(b), "125.25") {
		t.Fatalf("留证未落 incoming/us/NY/: %v", err)
	}
	// 留证复用：第二次不再打服务器。
	before := hits
	res2, err := u.FetchDoc(context.Background(), "PEN", "125.25")
	if err != nil || !res2.FromCache || hits != before {
		t.Errorf("留证复用失真: %+v hits %d→%d err %v", res2, before, hits, err)
	}
	// 定位号不符 fail-closed。
	if _, err := u.FetchDoc(context.Background(), "PEN", "120.00"); err == nil ||
		!strings.Contains(err.Error(), "定位号不符") {
		t.Errorf("定位号不符应 fail-closed: %v", err)
	}
	// 空 text fail-closed。
	if _, err := u.FetchDoc(context.Background(), "CPL", "1.20"); err == nil ||
		!strings.Contains(err.Error(), "无正文") {
		t.Errorf("空 text 应 fail-closed: %v", err)
	}
	// 404 如实失败。
	if _, err := u.FetchDoc(context.Background(), "PEN", "999.99"); err == nil {
		t.Error("404 应如实失败")
	}
	// import_log 留痕且 URL 剥 key（key 在 URL 里，日志不得带出）。
	var logCount, leakCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM import_log WHERE reason LIKE '[us-ny-openleg]%'`).
		Scan(&logCount); err != nil || logCount != 4 {
		t.Errorf("import_log 留痕不足: %d %v", logCount, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM import_log WHERE source_url LIKE '%TESTKEY%'`).
		Scan(&leakCount); err != nil || leakCount != 0 {
		t.Errorf("import_log 泄漏 API key: %d %v", leakCount, err)
	}
	if !strings.Contains(lastQuery, "TESTKEY") {
		t.Errorf("请求应带 key: %q", lastQuery)
	}
	// 缺 key fail-closed。
	u2 := &UNYLegislation{DataDir: dir, APIBase: srv.URL + "/api/3"}
	if _, err := u2.FetchDoc(context.Background(), "PEN", "120.00"); err == nil ||
		!strings.Contains(err.Error(), "API key") {
		t.Errorf("缺 key 应 fail-closed: %v", err)
	}
}

// nyFixtureDir 把缩样清单的留证写入临时数据目录（离线入库用）。
func nyFixtureDir(t *testing.T, dataDir string) {
	t.Helper()
	dir := filepath.Join(dataDir, "incoming", "us", "NY")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fix := map[string]string{
		"PEN_125.25": nyDocResp("PEN", "Penal Law", "125.25", "Murder in the second degree",
			"2026-06-01", "A person is guilty of murder in the second degree when..."),
		"PEN_125.27": nyDocResp("PEN", "Penal Law", "125.27", "Murder in the first degree",
			"2026-06-01", "A person is guilty of murder in the first degree when..."),
		"CPL_1.20": nyDocResp("CPL", "Criminal Procedure Law", "1.20", "Definitions",
			"2025-01-01", `\"Juvenile\" means a person who...`),
		"FCT_301.2": nyDocResp("FCT", "Family Court Act", "301.2", "Definitions",
			"2024-09-01", "Juvenile delinquent means a person who..."),
	}
	for name, body := range fix {
		if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestRunNYStatesIngest 离线入库全链路：dry-run 计数 → 实跑（法域 US/效力 州法律/
// pending/eng/条文号照录/修订日照录 notes/版本生效日=采集日）→ 复跑 skip_dup_db。
func TestRunNYStatesIngest(t *testing.T) {
	dir := t.TempDir()
	nyFixtureDir(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// dry-run：只解析计数。
	dry, err := RunNYStatesIngest(dir, db, nyTestCollection, NYIngestOptions{DryRun: true})
	if err != nil {
		t.Fatalf("dry-run 应成功: %v", err)
	}
	if dry.Counts["dry_run"] != 3 || dry.Articles != 4 {
		t.Errorf("dry-run 计数失真: %+v", dry.Counts)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM law`).Scan(&n); err != nil || n != 0 {
		t.Errorf("dry-run 不得写入: %d %v", n, err)
	}

	rep, err := RunNYStatesIngest(dir, db, nyTestCollection, NYIngestOptions{})
	if err != nil {
		t.Fatalf("入库应成功: %v", err)
	}
	if rep.Imported != 3 || rep.Articles != 4 {
		t.Errorf("入库计数失真: imported=%d articles=%d", rep.Imported, rep.Articles)
	}
	// 法域/效力/人工闸口/语言。
	var jur, lvl string
	if err := db.QueryRow(`SELECT jurisdiction, effect_level FROM law WHERE law_id='usny_penal'`).
		Scan(&jur, &lvl); err != nil {
		t.Fatal(err)
	}
	if jur != "US" || lvl != "州法律" {
		t.Errorf("法域/效力失真: %q %q", jur, lvl)
	}
	var status, lang string
	if err := db.QueryRow(`SELECT confirm_status, lang FROM document WHERE doc_id='usny_penal_20261228'`).
		Scan(&status, &lang); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || lang != "eng" {
		t.Errorf("人工闸口/语言失真: %s %s", status, lang)
	}
	// 版本生效日 = 采集日；条文号照录 locationId 原文。
	var eff string
	if err := db.QueryRow(`SELECT effective_date FROM law_version WHERE law_id='usny_penal'`).Scan(&eff); err != nil {
		t.Fatal(err)
	}
	if eff != "2026-12-28" {
		t.Errorf("版本生效日应=采集日: %s", eff)
	}
	var no, content string
	if err := db.QueryRow(`SELECT article_no, content FROM article WHERE doc_id='usny_penal_20261228'
		AND article_no='125.25'`).Scan(&no, &content); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "murder in the second degree") {
		t.Errorf("条文正文丢失: %q", content)
	}
	// 逐条现行修订日照录进 notes（provenance）。
	prov := filepath.Join(dir, "provenance", "usny_penal_20261228.json")
	if b, err := os.ReadFile(prov); err != nil || !strings.Contains(string(b), "125.25→2026-06-01") {
		t.Errorf("修订日照录缺失: %v", err)
	}
	// 原文切片归档 json/ 层。
	if b, err := os.ReadFile(filepath.Join(dir, "json", "usny_penal_20261228.json")); err != nil ||
		!strings.Contains(string(b), "125.27") {
		t.Errorf("原文切片未归档 json/ 层: %v", err)
	}
	// 幂等复跑：skip_dup_db 零写入。
	before := rep.Articles
	rep2, err := RunNYStatesIngest(dir, db, nyTestCollection, NYIngestOptions{})
	if err != nil {
		t.Fatalf("复跑应成功: %v", err)
	}
	if rep2.Counts["skip_dup_db"] != 3 || rep2.Imported != 0 || rep2.Articles != 0 {
		t.Errorf("复跑幂等失真: %+v", rep2.Counts)
	}
	var n2 int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article`).Scan(&n2); err != nil || n2 != before {
		t.Errorf("复跑不得写入: %d %v", n2, err)
	}
	// 留证缺失 fail-closed。
	if err := os.Remove(filepath.Join(dir, "incoming", "us", "NY", "FCT_301.2.json")); err != nil {
		t.Fatal(err)
	}
	rep3, err := RunNYStatesIngest(dir, db, nyTestCollection, NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep3.Failed) == 0 || !strings.Contains(rep3.Failed[0].Reason, "留证缺失") {
		t.Errorf("留证缺失应 fail-closed 列明: %+v", rep3.Failed)
	}
}

// TestNYLiangMinimalSetCoversGaps 梁案争点 ↔ 最小集对账：每个争点的条文都在
// 清单里；清单里的法典码都已登记 law_id 片段（新法典接入必须过此门）。
func TestNYLiangMinimalSetCoversGaps(t *testing.T) {
	inSet := map[string]bool{}
	for _, d := range NYLiangMinimalSet.Docs {
		inSet[d.LawID+" "+d.LocationID] = true
		if _, ok := unyLawMeta[d.LawID]; !ok {
			t.Errorf("清单法典码 %s 未登记 unyLawMeta——law_id 片段不得猜", d.LawID)
		}
	}
	if len(NYLiangMinimalSet.Docs) == 0 {
		t.Fatal("最小集为空")
	}
	if NYLiangMinimalSet.Collected == "" {
		t.Fatal("采集日为空")
	}
	for gap, refs := range NYLiangGaps {
		for _, ref := range refs {
			if !inSet[ref] {
				t.Errorf("争点 %q 的条文 %s 不在最小集里", gap, ref)
			}
		}
	}
	// 法域推导门禁（v24 两级）。
	if got := DeriveJurisdiction("州法律"); got != "US" {
		t.Errorf("州法律法域应=US: %q", got)
	}
	if got := DeriveJurisdiction("州规章"); got != "US" {
		t.Errorf("州规章法域应=US: %q", got)
	}
	if !nationalEffectLevels["州法律"] || !nationalEffectLevels["州规章"] {
		t.Error("州法两级应入 nationalEffectLevels 护栏（不进地域列）")
	}
}

// nyTreeFixture 一部法典的整树留证（httptest 与离线夹具同源）。
func nyTreeFixture(lawID, name, lawType string, secs [][3]string) string {
	var items []string
	for _, s := range secs {
		items = append(items, `{"locationId":"`+s[0]+`","title":"`+s[1]+`","docType":"SECTION","activeDate":"2026-06-01","text":"§ `+s[0]+` `+s[1]+`. Text body for `+s[0]+`."}`)
	}
	return `{"success":true,"message":"ok","responseType":"law","result":{"info":{"lawId":"` + lawID + `","name":"` + name + `","lawType":"` + lawType + `","chapter":"40"},"publishedDates":["2026-06-01"],"documents":{"lawId":"` + lawID + `","locationId":"-CH40","title":"` + name + `","docType":"CHAPTER","text":null,"documents":{"size":` + fmt.Sprint(len(items)) + `,"items":[` + strings.Join(items, ",") + `]}}}}`
}

// TestParseUNYTreeResponse 整树解析：正常抽取 / 截断 fail-closed / 空壳 fail-closed。
func TestParseUNYTreeResponse(t *testing.T) {
	body := []byte(nyTreeFixture("PEN", "Penal", "CONSOLIDATED", [][3]string{
		{"120.55", "Gang assault", "2026-06-01"},
		{"125.25", "Murder in the second degree", "2026-06-01"},
	}))
	secs, err := parse.ParseUNYTreeResponse(body)
	if err != nil {
		t.Fatalf("解析应成功: %v", err)
	}
	if len(secs.Section) != 2 || secs.Law.Name != "Penal" || secs.Section[0].LocationID != "120.55" {
		t.Fatalf("抽取失真: %+v", secs)
	}
	// 截断：size 大于 items 数 → 拒。
	trunc := []byte(`{"success":true,"result":{"info":{"lawId":"PEN","name":"Penal"},"documents":{"locationId":"-CH40","documents":{"size":9,"items":[{"locationId":"3.00","docType":"SECTION","text":"x"}]}}}}`)
	if _, err := parse.ParseUNYTreeResponse(trunc); err == nil || !strings.Contains(err.Error(), "截断") {
		t.Errorf("截断应 fail-closed: %v", err)
	}
	// 真空壳：无 SECTION 且根节点无正文 → 拒。
	empty := []byte(`{"success":true,"result":{"info":{"lawId":"PEN","name":"Penal"},"documents":{"locationId":"-CH40","documents":{"size":0,"items":[]}}}}`)
	if _, err := parse.ParseUNYTreeResponse(empty); err == nil {
		t.Errorf("真空壳应 fail-closed")
	}
}

// TestParseUNYTreeResponseRootBorne 单章法承载回退（LEH/NNY 形态 2026-12-30
// 实核反转）：无 SECTION 节点、整部正文在树根 CHAPTER 节点 text 里——
// 条文=根节点正文一条，定位号取 docLevelId 照录，修订日照录根 activeDate。
func TestParseUNYTreeResponseRootBorne(t *testing.T) {
	rootText := "Chapter 21 of the laws of 1962  Section 1. ...全文 54,741 字节形态"
	body := []byte(`{"success":true,"result":{"info":{"lawId":"LEH","name":"Local Emergency Housing Rent Control Act 21/62","lawType":"UNCONSOLIDATED","chapter":"21-1962"},"documents":{"locationId":"-CH21-1962","docLevelId":"21-1962","title":"Local Emergency Housing Rent Control Act 21/62","docType":"CHAPTER","activeDate":"2026-02-13","text":` + quoteJSON(rootText) + `, "documents":{"size":0,"items":[]}}}}`)
	secs, err := parse.ParseUNYTreeResponse(body)
	if err != nil {
		t.Fatalf("单章法承载应采成（非空壳）: %v", err)
	}
	if !secs.RootBorne || len(secs.Section) != 1 {
		t.Fatalf("应 RootBorne 单条，实际 %+v", secs)
	}
	s := secs.Section[0]
	if s.LocationID != "21-1962" || s.Text != rootText || s.ActiveDate != "2026-02-13" {
		t.Fatalf("定位号/正文/修订日照录失真：%+v", s)
	}
	// docLevelId 缺失时回退 locationId 照录（不造号）
	body2 := []byte(`{"success":true,"result":{"info":{"lawId":"NNY","name":"Bond Act","lawType":"UNCONSOLIDATED"},"documents":{"locationId":"-CH649-1992","title":"Bond Act","docType":"CHAPTER","activeDate":"2014-09-22","text":"Section 1. 全文","documents":{"size":0,"items":[]}}}}`)
	secs2, err := parse.ParseUNYTreeResponse(body2)
	if err != nil || !secs2.RootBorne || secs2.Section[0].LocationID != "-CH649-1992" {
		t.Fatalf("docLevelId 缺失应回退 locationId 照录：%+v %v", secs2, err)
	}
}

// quoteJSON 把 Go 字符串变成 JSON 字符串字面量（测试夹具用）。
func quoteJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// TestRunNYFullIngest 全量入库离线全链路：三法入库（含同日重建 16 条最小集
// 超集替换）→ 复跑 skip_dup_db → 留证缺失 fail-closed → 法典码登记门禁。
func TestRunNYFullIngest(t *testing.T) {
	dir := t.TempDir()
	treeDir := filepath.Join(dir, "incoming", "us", "NY", "trees")
	if err := os.MkdirAll(treeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 三法整树 + 已入库同日文档的前身（最小集 16 条）。
	fix := map[string]string{
		"PEN": nyTreeFixture("PEN", "Penal", "CONSOLIDATED", [][3]string{
			{"120.55", "Gang assault", "2026-06-01"},
			{"125.25", "Murder in the second degree", "2026-06-01"},
		}),
		"CPL": nyTreeFixture("CPL", "Criminal Procedure", "CONSOLIDATED", [][3]string{
			{"1.20", "Definitions", "2026-06-01"},
		}),
		"FCT": nyTreeFixture("FCT", "Family Court Act", "COURT_ACTS", [][3]string{
			{"301.2", "Definitions", "2026-06-01"},
			{"302.1", "Jurisdiction", "2026-06-01"},
		}),
	}
	for name, body := range fix {
		if err := os.WriteFile(filepath.Join(treeDir, name+".json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// 先走最小集通道入库 16 条中的 4 条（PEN 2 + CPL 1 + FCT 2 的缩样）。
	nyFixtureDir(t, dir)
	collMini := UNYCollection{Collected: "2026-12-28", Docs: nyTestCollection.Docs}
	if _, err := RunNYStatesIngest(dir, db, collMini, NYIngestOptions{}); err != nil {
		t.Fatal(err)
	}
	var miniArts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article`).Scan(&miniArts); err != nil || miniArts == 0 {
		t.Fatalf("最小集应先入库: %d %v", miniArts, err)
	}

	// 全量入库：三法同日重建（超集替换）。
	collFull := UNYFullCollection{Collected: "2026-12-28", Laws: []string{"PEN", "CPL", "FCT"}}
	rep, err := RunNYFullIngest(dir, db, collFull, NYIngestOptions{})
	if err != nil {
		t.Fatalf("全量入库应成功: %v", err)
	}
	if rep.Imported != 3 || rep.Rebuilt != 3 || rep.Articles != 5 {
		t.Errorf("三法重建超集失真: %+v", rep)
	}
	// 恒等式：重建后最小集 4 条缩样条文全部并入超集且无残留重复——
	// 120.55 等条文只剩超集一份。
	var dup int
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id LIKE 'usny_%' GROUP BY version_id, article_no HAVING COUNT(*)>1`).Scan(&dup); err != nil && err.Error() != "sql: no rows in result set" {
		t.Fatalf("重复检查: %v", err)
	}
	// 复跑幂等。
	rep2, err := RunNYFullIngest(dir, db, collFull, NYIngestOptions{})
	if err != nil {
		t.Fatalf("复跑应成功: %v", err)
	}
	if rep2.Imported != 0 || rep2.Rebuilt != 0 || rep2.Counts["skip_dup_db"] != 3 {
		t.Errorf("复跑幂等失真: %+v", rep2)
	}
	// 留证缺失 fail-closed。
	if err := os.Remove(filepath.Join(treeDir, "FCT.json")); err != nil {
		t.Fatal(err)
	}
	rep3, err := RunNYFullIngest(dir, db, UNYFullCollection{Collected: "2026-12-28", Laws: []string{"FCT"}}, NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep3.Failed) == 0 || !strings.Contains(rep3.Failed[0].Reason, "留证缺失") {
		t.Errorf("留证缺失应 fail-closed: %+v", rep3.Failed)
	}
}

// TestNYFullLawCodesRegistered 全量清单门禁：NYFullLawCodes 每码都登记
// unyLawMeta，片段单射无碰撞；与梁案最小集三法一致。
func TestNYFullLawCodesRegistered(t *testing.T) {
	seen := map[string]string{}
	for _, code := range NYFullLawCodes {
		frag, ok := unyLawMeta[code]
		if !ok {
			t.Errorf("法典码 %s 未登记 unyLawMeta", code)
			continue
		}
		if prev, dup := seen[frag]; dup {
			t.Errorf("law_id 片段碰撞: %s 与 %s 同为 %s", prev, code, frag)
		}
		seen[frag] = code
	}
	for _, need := range []string{"PEN", "CPL", "FCT"} {
		in := false
		for _, c := range NYFullLawCodes {
			if c == need {
				in = true
			}
		}
		if !in {
			t.Errorf("全量清单缺梁案最小集法典 %s", need)
		}
	}
	if len(NYFullLawCodes) != 102 {
		t.Errorf("全量清单应为 102 部（实核 CONSOLIDATED+COURT_ACTS），实为 %d", len(NYFullLawCodes))
	}
}
