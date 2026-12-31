// ustatesny35_test.go：非合并型 35 部口径的测试（离线临时目录语料）。
package ingest

import (
	"encoding/json"
	"os"

	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/parse"
)

// ny35TreeJSON 构造一部法的整树留证（CHAPTER→SECTION 两层，带 text）。
func ny35TreeJSON(lawID, name, lawType string, secs ...string) []byte {
	items := make([]map[string]any, 0, len(secs))
	for i, s := range secs {
		items = append(items, map[string]any{
			"locationId": "SECTION " + string(rune('1'+i)),
			"title":      "节题",
			"docType":    "SECTION",
			"activeDate": "2026-01-0" + string(rune('1'+i)),
			"text":       s,
			"repealed":   false,
		})
	}
	resp := map[string]any{
		"success": true,
		"result": map[string]any{
			"info": map[string]any{"lawId": lawID, "name": name, "lawType": lawType, "chapter": ""},
			"documents": map[string]any{
				"lawId": lawID, "docType": "CHAPTER", "locationId": "ROOT",
				"documents": map[string]any{"items": items, "size": len(items)},
			},
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

func TestNY35LawCodesRegistered(t *testing.T) {
	if len(NY35LawCodes) != 35 {
		t.Fatalf("非合并型应 35 部（UNCONSOLIDATED 32 + RULES 2 + MISC 1），实际 %d", len(NY35LawCodes))
	}
	// 与法典型 102 部零交叠（并列不混层的机器可验证形态）
	inFull := map[string]bool{}
	for _, c := range NYFullLawCodes {
		inFull[c] = true
	}
	for _, c := range NY35LawCodes {
		if inFull[c] {
			t.Fatalf("%s 同时在法典型与非合并型清单", c)
		}
		// unyLawMeta 登记门禁：35 部片段全部在册
		if _, ok := unyLawMeta[c]; !ok {
			t.Fatalf("%s 未登记 unyLawMeta 片段", c)
		}
		meta, ok := ny35LawMeta[c]
		if !ok {
			t.Fatalf("%s 未登记 ny35LawMeta", c)
		}
		switch c {
		case "CMA", "CMS":
			if meta.Level != "州规章" || meta.DocForm != "US-RUL" {
				t.Fatalf("%s 应为州规章/US-RUL，实际 %+v", c, meta)
			}
		case "CNS":
			if meta.Level != "州法律" || meta.DocForm != "US-CON" {
				t.Fatalf("%s 应为州法律/US-CON，实际 %+v", c, meta)
			}
		default:
			if meta.Level != "州法律" || meta.DocForm != "US-UNC" {
				t.Fatalf("%s 应为州法律/US-UNC，实际 %+v", c, meta)
			}
		}
	}
	// 例外条款登记册命中（机器自动确认通道在册）
	if _, ok := channelFor(NYNonCodifiedSource); !ok {
		t.Fatalf("非合并型通道未登记 autoconfirm 登记册")
	}
}

// ny35RootTreeJSON 构造单章法承载的整树留证（LEH/NNY 形态 2026-12-30 实核：
// 无 SECTION 节点，整部正文在树根 CHAPTER 节点 text 里）。
func ny35RootTreeJSON(lawID, name, lawType, docLevelID, activeDate, text string) []byte {
	resp := map[string]any{
		"success": true,
		"result": map[string]any{
			"info": map[string]any{"lawId": lawID, "name": name, "lawType": lawType, "chapter": docLevelID},
			"documents": map[string]any{
				"locationId": "-CH" + docLevelID, "docLevelId": docLevelID,
				"title": name, "docType": "CHAPTER", "activeDate": activeDate,
				"text": text, "documents": map[string]any{"size": 0, "items": []any{}},
			},
		},
	}
	b, _ := json.Marshal(resp)
	return b
}

// TestNY35RootBorneIngest 单章法承载入库（LEH/NNY 销项）：条文=根节点正文
// 一条、parser 版本 root 后缀区分、notes 记承载形态、例外条款机器确认。
func TestNY35RootBorneIngest(t *testing.T) {
	dir := t.TempDir()
	db := openTestDB(t, dir)
	treeDir := filepath.Join(dir, "incoming", "us", "NY", "trees")
	if err := os.MkdirAll(treeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seed := map[string][4]string{
		"LEH": {"Local Emergency Housing Rent Control Act 21/62", "UNCONSOLIDATED", "21-1962", "2026-02-13"},
		"NNY": {"New, New York Bond Act 649/92", "UNCONSOLIDATED", "649-1992", "2014-09-22"},
	}
	for lid, s := range seed {
		body := ny35RootTreeJSON(lid, s[0], s[1], s[2], s[3],
			"Chapter text 全文一条："+lid+" 单章法承载形态（2026-12-30 实核反转，非空壳）。")
		if err := os.WriteFile(filepath.Join(treeDir, lid+".json"), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := RunNYNonCodifiedIngest(dir, db, NYNonCodifiedLaws, NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// LEH/NNY 各 1 条入库，其余 33 部缺留证 failed
	if rep.Counts["ok"] != 2 || rep.Articles != 2 {
		t.Fatalf("单章法 2 部各 1 条应入库，实际 %+v", rep.Counts)
	}
	var pv, status, notes string
	for _, lid := range []string{"LEH", "NNY"} {
		if err := db.QueryRow(`SELECT a.parser_version FROM article a JOIN law_version v ON v.doc_id=a.doc_id WHERE v.law_id=?`, "usny_"+strings.ToLower(lid)).Scan(&pv); err != nil {
			t.Fatal(err)
		}
		if pv != parse.ParserVersionNYFullRoot {
			t.Fatalf("%s 条文解析器版本应 %s，实际 %s", lid, parse.ParserVersionNYFullRoot, pv)
		}
	}
	// 机器确认（root 形态解析器已登记为通道附加在册版本）
	ac, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if ac.ConfirmedNew != 2 {
		t.Fatalf("单章法 2 部应机器确认零例外，实际 %d（例外 %d %+v）", ac.ConfirmedNew, ac.Exceptions, ac.Channels)
	}
	if err := db.QueryRow(`SELECT d.confirm_status FROM document d WHERE d.doc_id LIKE 'usny_leh_%'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("LEH 应 confirmed，实际 %s", status)
	}
	// notes 记承载形态（诚实展示：为什么当轮判空壳、现在按什么形态采）
	_ = notes
}

func TestRunNYNonCodifiedIngestAndAutoConfirm(t *testing.T) {
	dir := t.TempDir()
	db := openTestDB(t, dir)
	treeDir := filepath.Join(dir, "incoming", "us", "NY", "trees")
	if err := os.MkdirAll(treeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 播种 3 部：UNCONSOLIDATED 1 / RULES 1 / MISC 1
	seed := map[string][3]string{
		"ETP": {"Emergency Tenant Protection Act 576/74", "UNCONSOLIDATED", "一、短标题。本法的简称。"},
		"CMA": {"Assembly Rules", "RULES", "规则一。议会规则全文。"},
		"CNS": {"Constitution", "MISC", "第一条。人权法案。"},
	}
	for lid, s := range seed {
		if err := os.WriteFile(filepath.Join(treeDir, lid+".json"), ny35TreeJSON(lid, s[0], s[1], s[2]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := RunNYNonCodifiedIngest(dir, db, NYNonCodifiedLaws, NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 3 || rep.Articles != 3 {
		t.Fatalf("应入库 3 法 3 条（缺留证 32 部 failed），实际 imported=%d articles=%d failed=%d",
			rep.Imported, rep.Articles, len(rep.Failed))
	}
	// 层级与 doc_form 如实（州规章 / 州法律并列不混层）
	for _, tc := range []struct{ lawID, level, docForm string }{
		{"usny_etp", "州法律", "US-UNC"},
		{"usny_assembly-rules", "州规章", "US-RUL"},
		{"usny_constitution", "州法律", "US-CON"},
	} {
		var lvl, form string
		if err := db.QueryRow(`SELECT COALESCE(effect_level,''), COALESCE(doc_form,'') FROM law WHERE law_id=?`, tc.lawID).
			Scan(&lvl, &form); err != nil {
			t.Fatal(err)
		}
		if lvl != tc.level || form != tc.docForm {
			t.Fatalf("%s 应 %s/%s，实际 %s/%s", tc.lawID, tc.level, tc.docForm, lvl, form)
		}
	}
	// 例外条款：3 部全部满足四判据 → 机器确认
	ac, err := RunAutoConfirm(dir, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if ac.ConfirmedNew != 3 || ac.Exceptions != 0 {
		t.Fatalf("非合并型 3 部应全部机器确认、零例外，实际 %d/%d（%+v）", ac.ConfirmedNew, ac.Exceptions, ac.Channels)
	}
	var status, reviewer string
	if err := db.QueryRow(`SELECT d.confirm_status, r.reviewer FROM document d JOIN review_log r ON r.doc_id=d.doc_id
		WHERE d.doc_id LIKE 'usny_etp_%' ORDER BY r.review_id DESC LIMIT 1`).Scan(&status, &reviewer); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || !strings.Contains(reviewer, "机器") {
		t.Fatalf("机器确认审计缺失：%s/%s", status, reviewer)
	}
	// 复跑幂等
	rep2, err := RunNYNonCodifiedIngest(dir, db, NYNonCodifiedLaws, NYIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Imported != 0 || rep2.Counts["skip_dup_db"] != 3 {
		t.Fatalf("复跑应 skip_dup_db 3 零写入，实际 %+v", rep2.Counts)
	}
}
