// autoconfirm_test.go：例外条款四判据与追溯执行的测试（离线临时目录语料）。
package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// seedStructuredDoc 走同一 Importer 写一个官方结构化通道文档
// （Articles 预置 + 通道解析器版本 + 采证留证目录/切片齐备）。
func seedStructuredDoc(t *testing.T, dataDir string, db *store.DB, req Request, evidDir, evidFile string) {
	t.Helper()
	if evidDir != "" {
		if err := os.MkdirAll(filepath.Join(dataDir, evidDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dataDir, evidDir, evidFile), []byte("<evidence/>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	frag := filepath.Join(dataDir, "frag-"+req.DocID+".xml")
	if err := os.WriteFile(frag, []byte("<slice/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	req.PDFPath = frag
	req.Articles = []parse.Article{{No: "§ 1", Content: "条文正文。"}, {No: "§ 2", Content: "第二条。"}}
	im := &Importer{DataDir: dataDir, DB: db}
	if _, err := im.Import(req); err != nil {
		t.Fatalf("播种导入失败 %s: %v", req.DocID, err)
	}
}

func openTestDB(t *testing.T, dir string) *store.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRunAutoConfirmEligibleAndExceptions(t *testing.T) {
	dir := t.TempDir()
	db := openTestDB(t, dir)

	// 满足四判据：NY 全量通道文档 → 应机器确认
	seedStructuredDoc(t, dir, db, Request{
		DocID: "usny_pen_20261229", LawID: "usny_penal_law", LawName: "Penal Law",
		Issuer: "New York State Legislature", EffectLevel: "州法律",
		VersionNo: "2026-12-29采集", EffectiveDate: "2026-12-29",
		SourceURL:  "https://legislation.nysenate.gov/api/3/laws/PEN?full=true",
		SourceType: "us-ny-openlegislation-full", ConfirmStatus: "pending", Lang: "eng",
		Notes:         "NY Open Legislation Laws API 州法全量入库：PEN（lawType CONSOLIDATED）",
		ParserVersion: parse.ParserVersionNYFull,
	}, "incoming/us/NY/trees", "PEN.json")

	// 例外①：非官方结构化源（人工保存的在线全文类）→ 照旧 pending
	seedStructuredDoc(t, dir, db, Request{
		DocID: "usny_misc_20261229", LawID: "usny_misc", LawName: "Misc Law",
		EffectLevel: "州法律", VersionNo: "2026-12-29采集", EffectiveDate: "2026-12-29",
		SourceURL:  "https://legislation.nysenate.gov/api/3/laws/MISC?full=true",
		SourceType: "us-ny-openlegislation-full", ConfirmStatus: "pending", Lang: "eng",
		Notes: "解析器错配场景播种（例外③：结构化校验未过）",
	}, "incoming/us/NY/trees", "MISC.json")

	// 例外③：解析器非结构化标记（条文边界来自文本切分而非来源结构）→ 结构化校验未过
	// 例外②：登记通道但原始层切片缺失（入库后删切片）→ 采证留证缺失
	seedStructuredDoc(t, dir, db, Request{
		DocID: "usny_cpl_20261229", LawID: "usny_cpl", LawName: "CPL",
		EffectLevel: "州法律", VersionNo: "2026-12-29采集", EffectiveDate: "2026-12-29",
		SourceURL:  "https://legislation.nysenate.gov/api/3/laws/CPL?full=true",
		SourceType: "us-ny-openlegislation-full", ConfirmStatus: "pending", Lang: "eng",
		Notes:         "CPL 播种",
		ParserVersion: parse.ParserVersionNYFull,
	}, "", "")
	if err := os.Remove(filepath.Join(dir, "xml", "usny_cpl_20261229.xml")); err != nil {
		t.Fatalf("删 CPL 原始层切片失败: %v", err)
	}

	// 例外④：登记通道、留证齐备，但溯源 notes 含未决标记「挂账」
	seedStructuredDoc(t, dir, db, Request{
		DocID: "us_govinfo_fr_eo99999", LawID: "us_fr_eo99999", LawName: "EO 99999",
		EffectLevel: "行政命令", VersionNo: "2026-12-01签署", EffectiveDate: "2026-12-01",
		SourceURL:  "https://www.govinfo.gov/bulkdata/FR/2026/FR-2026.zip",
		SourceType: "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng",
		Notes:         "govinfo Federal Register 行政命令入库；节级拆分挂账见 sources-us.md",
		ParserVersion: parse.ParserVersionFR,
	}, "incoming/us/FR", "FR-2026.zip")

	// 干跑
	dry, err := RunAutoConfirm(dir, db, true)
	if err != nil {
		t.Fatal(err)
	}
	if !dry.DryRun || dry.ConfirmedNew != 1 {
		t.Fatalf("dry-run 应确认 1 件（NY 文档），实际 %+v", dry)
	}
	var pend int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE confirm_status='pending'`).Scan(&pend); err != nil {
		t.Fatal(err)
	}
	if pend != 4 {
		t.Fatalf("dry-run 不得写入：pending 应仍为 4，实际 %d", pend)
	}

	// 实跑
	rep, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ConfirmedNew != 1 {
		t.Fatalf("应确认 1 件，实际 %d", rep.ConfirmedNew)
	}
	var status, source string
	if err := db.QueryRow(`SELECT confirm_status, COALESCE(confirm_source,'') FROM document WHERE doc_id='usny_pen_20261229'`).
		Scan(&status, &source); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || source != "agent" {
		t.Fatalf("机器确认应 confirmed/agent，实际 %s/%s", status, source)
	}
	// 例外清单：3 件，类别各异且依据可回放
	if rep.Exceptions != 3 {
		t.Fatalf("例外应 3 件，实际 %d（%+v）", rep.Exceptions, rep.Channels)
	}
	got := map[string]string{}
	for _, ch := range rep.Channels {
		for _, e := range ch.Exceptions {
			got[e.DocID] = e.Exception
		}
	}
	if got["usny_misc_20261229"] != "结构化校验未过" {
		t.Fatalf("解析器错配文档应归「结构化校验未过」，实际 %q", got["usny_misc_20261229"])
	}
	if got["usny_cpl_20261229"] != "采证留证缺失" {
		t.Fatalf("usny_cpl_20261229 应归「采证留证缺失」，实际 %q", got["usny_cpl_20261229"])
	}
	if got["us_govinfo_fr_eo99999"] != "未决注记" {
		t.Fatalf("挂账 notes 的 EO 应归「未决注记」，实际 %q", got["us_govinfo_fr_eo99999"])
	}
	// 确认依据可回放：review_log 落机器署名 + 四判据事实
	var reviewer, reason string
	if err := db.QueryRow(`SELECT reviewer, reason FROM review_log WHERE doc_id='usny_pen_20261229'
		ORDER BY review_id DESC LIMIT 1`).Scan(&reviewer, &reason); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reviewer, "机器") || !strings.Contains(reason, "例外条款") ||
		!strings.Contains(reason, "schema 校验全过") || !strings.Contains(reason, "零冲突") {
		t.Fatalf("review_log 依据不可回放：%q / %q", reviewer, reason)
	}

	// 复跑幂等：已确认计入 Already，零写入
	rep2, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.ConfirmedNew != 0 || rep2.AlreadySum() != 1 {
		t.Fatalf("复跑应 0 写入 / Already=1，实际 %d / %d", rep2.ConfirmedNew, rep2.AlreadySum())
	}
}

func TestAutoConfirmVerdictNonEmptyArticles(t *testing.T) {
	dir := t.TempDir()
	db := openTestDB(t, dir)
	// 空条文文档：Import 拒绝空文（wholeText 之外），此处直接构造含空条文的场景——
	// 用 Articles 预置一条非空一条空验证判据③。
	seedStructuredDoc(t, dir, db, Request{
		DocID: "usny_fct_20261229", LawID: "usny_family_court_act", LawName: "FCT",
		EffectLevel: "州法律", VersionNo: "2026-12-29采集", EffectiveDate: "2026-12-29",
		SourceType: "us-ny-openlegislation-full", ConfirmStatus: "pending", Lang: "eng",
		Notes: "FCT 播种", ParserVersion: parse.ParserVersionNYFull,
	}, "incoming/us/NY/trees", "FCT.json")
	if _, err := db.Exec(`UPDATE article SET content='' WHERE doc_id='usny_fct_20261229' AND article_no='§ 2'`); err != nil {
		t.Fatal(err)
	}
	v, err := AutoConfirmVerdictFor(db, dir, "usny_fct_20261229")
	if err != nil {
		t.Fatal(err)
	}
	if v.Eligible || v.Exception != "结构化校验未过" {
		t.Fatalf("含空条文应例外「结构化校验未过」，实际 %+v", v)
	}
}

// TestAutoConfirmFRSectionsVersion 例外条款③对 EO 节级拆分派生形态的血缘认可：
// parser_version=fr-us-sec 的 EO 照常机器确认；未登记版本仍 fail-closed 转人工。
func TestAutoConfirmFRSectionsVersion(t *testing.T) {
	dir, db := setupFRTest(t, nil)
	seedStructuredDoc(t, dir, db, Request{
		DocID: "us_fr_eo14151", LawID: "us_fr_eo14151", LawName: "EO 14151",
		EffectLevel: "行政命令", VersionNo: "2026-12-01签署", EffectiveDate: "2026-12-01",
		SourceURL:   "https://www.govinfo.gov/bulkdata/FR/2026/FR-2026.zip",
		SourceType:  "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng",
		Notes:         "govinfo Federal Register 行政命令入库；节级拆分重建",
		ParserVersion: parse.ParserVersionFRSections,
	}, "incoming/us/FR", "FR-2026.zip")
	seedStructuredDoc(t, dir, db, Request{
		DocID: "us_fr_eo14152", LawID: "us_fr_eo14152", LawName: "EO 14152",
		EffectLevel: "行政命令", VersionNo: "2026-12-01签署", EffectiveDate: "2026-12-01",
		SourceURL:   "https://www.govinfo.gov/bulkdata/FR/2026/FR-2026.zip",
		SourceType:  "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng",
		Notes:         "govinfo Federal Register 行政命令入库",
		ParserVersion: "openlaw-parse/0.1.0+fr-us-textcut",
	}, "incoming/us/FR", "FR-2026.zip")
	rep, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ConfirmedNew != 1 {
		t.Fatalf("派生形态应确认 1 件，实际 %d（%+v）", rep.ConfirmedNew, rep)
	}
	var st1 string
	_ = db.QueryRow(`SELECT confirm_status FROM document WHERE doc_id='us_fr_eo14151'`).Scan(&st1)
	var st2 string
	_ = db.QueryRow(`SELECT confirm_status FROM document WHERE doc_id='us_fr_eo14152'`).Scan(&st2)
	if st1 != "confirmed" || st2 != "pending" {
		t.Fatalf("fr-us-sec 应 confirmed、未登记版本应 pending，实际 %s/%s", st1, st2)
	}
	// 审计回放：review_log 依据里如实展示命中的派生版本。
	var reason string
	_ = db.QueryRow(`SELECT reason FROM review_log WHERE doc_id='us_fr_eo14151' ORDER BY rowid DESC LIMIT 1`).Scan(&reason)
	if !strings.Contains(reason, parse.ParserVersionFRSections) {
		t.Errorf("确认依据应含命中版本 %q: %q", parse.ParserVersionFRSections, reason)
	}
}
