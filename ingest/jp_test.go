package ingest

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// jp_test.go JP 通道测试（合成 fixture，全部离线，不依赖真实 bulk 包/枚举页）。
// 形态依据 docs/sources-jp.md 实查：zip 每 law_revision 一目录一 XML（<full>/<full>.xml），
// 目录名 = law_id + "_" + 施行日8位 + "_" + 改正元（公布原版为 15 位 0 串）；
// all_law_list.csv 14 列（未施行列「○」与未来施行日实测一一对应）；laws_p<N>.json
// 顶层 total_count/count + laws[].law_info/current_revision_info。
// 未施行版（施行日在未来）不入库：尾个已施行版 expire 取最早未来施行日，
// 未施行文本留证不解析——夹具刻意只为已施行版准备 zip 条目，任何对未来版的
// 误入库企图都会暴露为 skip_no_entry 而破坏预期状态。

// jpTestXML 一版的最小法令 XML（题 + 一条正文，marker 用于内容断言）。
func jpTestXML(title, marker string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Law Era="Reiwa" Lang="ja" LawType="Act" Num="032" Year="07" PromulgateMonth="03" PromulgateDay="31">
<LawNum>テスト番号</LawNum>
<LawBody><LawTitle>%s</LawTitle>
<MainProvision>
<Article Num="1"><ArticleTitle>第一条</ArticleTitle>
<Paragraph Num="1"><ParagraphNum/>
<ParagraphSentence><Sentence>%s。</Sentence></ParagraphSentence>
</Paragraph></Article>
</MainProvision>
</LawBody></Law>`, title, marker)
}

// jpTestFull full revision id：lawID + "_" + seg。
func jpTestFull(lawID, seg string) string { return lawID + "_" + seg }

// jpTestRevRow 一版 CSV 行（14 列）。
func jpTestRevRow(kind, num, name, promW, amendName, amendNum, amendPromW, effW, lawID, seg, notYet string) []string {
	return []string{kind, num, name, "", "", promW, amendName, amendNum, amendPromW,
		effW, "", lawID, "https://laws.e-gov.go.jp/law/" + lawID + "/" + seg, notYet}
}

type jpTestLawMeta struct {
	lawID, lawNum, promDate, apiType, revID, title, eff, repealStatus, repealDate string
}

// jpTestLawsJSON laws_p1.json 留证页形态（count/total_count 恒等由夹具保证）。
func jpTestLawsJSON(laws []jpTestLawMeta) string {
	var b strings.Builder
	fmt.Fprintf(&b, `{"total_count":%d,"count":%d,"next_offset":null,"laws":[`, len(laws), len(laws))
	for i, l := range laws {
		if i > 0 {
			b.WriteByte(',')
		}
		rp, rd := "null", "null"
		if l.eff != "" {
			rp = fmt.Sprintf("%q", l.eff)
		}
		if l.repealDate != "" {
			rd = fmt.Sprintf("%q", l.repealDate)
		}
		fmt.Fprintf(&b, `{"law_info":{"law_type":%q,"law_id":%q,"law_num":%q,"promulgation_date":%q},`+
			`"current_revision_info":{"law_revision_id":%q,"law_type":%q,"law_title":%q,`+
			`"amendment_enforcement_date":%s,"repeal_status":%q,"repeal_date":%s,"mission":"","current_revision_status":""}}`,
			l.apiType, l.lawID, l.lawNum, l.promDate, l.revID, l.apiType, l.title, rp, l.repealStatus, rd)
	}
	b.WriteString("]}")
	return b.String()
}

// jpFixture 十法夹具（目录/CSV/zip 三方一致的留证形态）：
//
//	A 507AC0000000032 两已施行版 + 一未施行版 → partial_ok（链 + 尾版 expire=最早未来施行日）
//	B 129AC0000000099 已废止一版 → ok（expire=repeal_date）
//	C 350AC0000000005 zip 无条目 → skip_no_entry（fetch-missing 指引）
//	D 360AC0000000007 CSV 法律 vs API Cabinet Order → conflict（两源层级相左）
//	E 429AC0000000030 已施行版同日两版 → conflict（真冲突人工）
//	F 508AC0000000099 整法未施行 → skip_future
//	G 507AC0000000021 一已施行版 + 同日两未施行版 → partial_ok（未来同日不算冲突）
//	H 361AC0000000013 已废止却有未来版 → conflict（两源相左）
//	I 387AC0000000011 已施行版 + 尾个废止标记版（施行=废止同日）→ partial_ok：
//	  尾版不入库不解析（zip 有条目也不取），前版 expire 按该日截止
//	J 388AC0000000012 仅废止标记版（目录侧）→ conflict 不入库（TW 同日废止判例）
func jpFixture(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "incoming", "jp"), 0o755); err != nil {
		t.Fatal(err)
	}

	var rows [][]string
	add := func(r []string) { rows = append(rows, r) }
	add(jpTestRevRow("法律", "令和五年法律第三十二号", "テスト法A", "令和五年三月三十一日", "", "", "", "令和五年四月一日", "507AC0000000032", "20230401_000000000000000", ""))
	add(jpTestRevRow("法律", "令和五年法律第三十二号", "テスト法A", "令和五年三月三十一日", "令和七年法律第一号", "令和七年法律第一号", "令和七年三月二十八日", "令和七年四月一日", "507AC0000000032", "20250401_507AC0000000001", ""))
	add(jpTestRevRow("法律", "令和五年法律第三十二号", "テスト法A（改正後）", "令和五年三月三十一日", "令和八年法律第二号", "令和八年法律第二号", "令和八年六月十二日", "令和九年四月一日", "507AC0000000032", "20270401_508AC0000000002", "○"))
	add(jpTestRevRow("法律", "明治二十九年法律第九十九号", "廃止テスト法", "明治二十九年十二月二十二日", "", "", "", "明治三十三年一月一日", "129AC0000000099", "19000101_000000000000000", ""))
	add(jpTestRevRow("法律", "昭和五十年法律第五号", "zip欠テスト法", "昭和五十年九月三十日", "", "", "", "昭和五十年十月一日", "350AC0000000005", "19751001_000000000000000", ""))
	add(jpTestRevRow("法律", "昭和六十年法律第七号", "層級相左法", "昭和六十年九月三十日", "", "", "", "昭和六十年十月一日", "360AC0000000007", "19851001_000000000000000", ""))
	add(jpTestRevRow("法律", "平成二十九年法律第三十号", "同日多版法", "平成二十九年六月六日", "平成三十年法律第十号", "平成三十年法律第十号", "平成三十年六月一日", "平成三十年九月一日", "429AC0000000030", "20180901_430AC0000000010", ""))
	add(jpTestRevRow("法律", "平成二十九年法律第三十号", "同日多版法", "平成二十九年六月六日", "平成三十年法律第十一号", "平成三十年法律第十一号", "平成三十年六月一日", "平成三十年九月一日", "429AC0000000030", "20180901_430AC0000000011", ""))
	add(jpTestRevRow("法律", "令和八年法律第九十九号", "未施行法", "令和八年六月十二日", "", "", "", "令和十年四月一日", "508AC0000000099", "20280401_000000000000000", "○"))
	add(jpTestRevRow("法律", "令和七年法律第二十一号", "未来同日法", "令和七年三月三十一日", "", "", "", "令和七年四月一日", "507AC0000000021", "20250401_000000000000000", ""))
	add(jpTestRevRow("法律", "令和七年法律第二十一号", "未来同日法（改正後）", "令和七年三月三十一日", "令和八年法律第一号", "令和八年法律第一号", "令和八年六月十二日", "令和十年四月一日", "507AC0000000021", "20280401_508AC0000000001", "○"))
	add(jpTestRevRow("法律", "令和七年法律第二十一号", "未来同日法（改正後）", "令和七年三月三十一日", "令和八年法律第二号", "令和八年法律第二号", "令和八年六月十二日", "令和十年四月一日", "507AC0000000021", "20280401_508AC0000000002", "○"))
	add(jpTestRevRow("法律", "昭和六十一年法律第十三号", "废止却有未来法", "昭和六十一年九月三十日", "", "", "", "昭和六十一年十月一日", "361AC0000000013", "19861001_000000000000000", ""))
	add(jpTestRevRow("法律", "昭和六十一年法律第十三号", "废止却有未来法（改正後）", "昭和六十一年九月三十日", "令和八年法律第十三号", "令和八年法律第十三号", "令和八年六月十二日", "令和十年四月一日", "361AC0000000013", "20280401_508AC0000000013", "○"))
	add(jpTestRevRow("法律", "昭和六十二年法律第十一号", "廃止マーク法", "昭和六十二年九月三十日", "", "", "", "昭和六十二年十月一日", "387AC0000000011", "19871001_000000000000000", ""))
	add(jpTestRevRow("法律", "昭和六十二年法律第十一号", "廃止マーク法", "昭和六十二年九月三十日", "平成十二年法律第百一号", "平成十二年法律第百一号", "平成十一年十二月一日", "平成十二年一月一日", "387AC0000000011", "20000101_412AC0000000001", ""))

	header := []string{"法令種別", "法令番号", "法令名", "法令名読み", "旧法令名", "公布日",
		"改正法令名", "改正法令番号", "改正法令公布日", "施行日", "施行日備考", "法令ID", "本文URL", "未施行"}
	var csvBuf bytes.Buffer
	cw := csv.NewWriter(&csvBuf)
	if err := cw.Write(header); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if err := cw.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		t.Fatal(err)
	}

	// zip：仅已施行且应入库的版本有条目（C 缺席 = 有意缺漏；未来版缺席 = 误入库探针）。
	entries := map[string]string{
		jpTestFull("507AC0000000032", "20230401_000000000000000"): jpTestXML("テスト法A", "甲一"),
		jpTestFull("507AC0000000032", "20250401_507AC0000000001"): jpTestXML("テスト法A", "甲二"),
		jpTestFull("129AC0000000099", "19000101_000000000000000"): jpTestXML("廃止テスト法", "乙一"),
		jpTestFull("507AC0000000021", "20250401_000000000000000"): jpTestXML("未来同日法", "丙一"),
		jpTestFull("360AC0000000007", "19851001_000000000000000"): jpTestXML("層級相左法", "丁一"),
		jpTestFull("429AC0000000030", "20180901_430AC0000000010"): jpTestXML("同日多版法", "戊一"),
		jpTestFull("429AC0000000030", "20180901_430AC0000000011"): jpTestXML("同日多版法", "戊二"),
		jpTestFull("361AC0000000013", "19861001_000000000000000"): jpTestXML("废止却有未来法", "己一"),
		jpTestFull("508AC0000000099", "20280401_000000000000000"): jpTestXML("未施行法", "庚一"),
		jpTestFull("387AC0000000011", "19871001_000000000000000"): jpTestXML("廃止マーク法", "辛一"),
		// 废止标记版即使 zip 有条目也不得被解析/落盘/入库（探针）。
		jpTestFull("387AC0000000011", "20000101_412AC0000000001"): jpTestXML("廃止マーク法", "辛二"),
	}
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, err := zw.Create(jpCSVNameInZip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(csvBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	for full, xmlTxt := range entries {
		f, err := zw.Create(full + "/" + full + ".xml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(xmlTxt)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "incoming", "jp", JPBulkZipName), zbuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	laws := jpTestLawsJSON([]jpTestLawMeta{
		{"507AC0000000032", "令和五年法律第三十二号", "2023-03-31", "Act",
			jpTestFull("507AC0000000032", "20250401_507AC0000000001"), "テスト法A", "2025-04-01", "", ""},
		{"129AC0000000099", "明治二十九年法律第九十九号", "1896-12-22", "Act",
			jpTestFull("129AC0000000099", "19000101_000000000000000"), "廃止テスト法", "1900-01-01", "Repeal", "1947-05-03"},
		{"350AC0000000005", "昭和五十年法律第五号", "1975-09-30", "Act",
			jpTestFull("350AC0000000005", "19751001_000000000000000"), "zip欠テスト法", "1975-10-01", "", ""},
		{"360AC0000000007", "昭和六十年法律第七号", "1985-09-30", "CabinetOrder",
			jpTestFull("360AC0000000007", "19851001_000000000000000"), "層級相左法", "1985-10-01", "", ""},
		{"429AC0000000030", "平成二十九年法律第三十号", "2017-06-06", "Act",
			jpTestFull("429AC0000000030", "20180901_430AC0000000011"), "同日多版法", "2018-09-01", "", ""},
		{"508AC0000000099", "令和八年法律第九十九号", "2026-06-12", "Act",
			jpTestFull("508AC0000000099", "20280401_000000000000000"), "未施行法", "2028-04-01", "", ""},
		{"507AC0000000021", "令和七年法律第二十一号", "2025-03-31", "Act",
			jpTestFull("507AC0000000021", "20250401_000000000000000"), "未来同日法", "2025-04-01", "", ""},
		{"361AC0000000013", "昭和六十一年法律第十三号", "1986-09-30", "Act",
			jpTestFull("361AC0000000013", "19861001_000000000000000"), "废止却有未来法", "1986-10-01", "Repeal", "2028-04-01"},
		{"387AC0000000011", "昭和六十二年法律第十一号", "1987-09-30", "Act",
			jpTestFull("387AC0000000011", "20000101_412AC0000000001"), "廃止マーク法", "2000-01-01", "Repeal", "2000-01-01"},
		{"388AC0000000012", "昭和六十三年法律第十二号", "1988-05-20", "Act",
			jpTestFull("388AC0000000012", "20010101_413AC0000000001"), "スタンプのみ法", "2001-01-01", "Repeal", "2001-01-01"},
	})
	if err := os.WriteFile(filepath.Join(dir, "incoming", "jp", "laws_p1.json"), []byte(laws), 0o644); err != nil {
		t.Fatal(err)
	}
}

func jpOpenDB(t *testing.T, dir string) *store.DB {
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

func TestRunJPIngestOffline(t *testing.T) {
	dir := t.TempDir()
	jpFixture(t, dir)
	db := jpOpenDB(t, dir)

	rep, err := RunJPIngest(dir, db, JPIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.CatalogTotal != 10 || rep.Laws != 10 {
		t.Fatalf("目录/法数失真: %+v", rep)
	}
	want := map[string]int{"ok": 1, "partial_ok": 3, "skip_no_entry": 1, "conflict": 4, "skip_future": 1}
	for k, v := range want {
		if rep.Counts[k] != v {
			t.Errorf("counts[%s]=%d want %d items=%+v", k, rep.Counts[k], v, rep.Items)
		}
	}
	if len(rep.Counts) != len(want) {
		t.Errorf("不应出现预期外状态: %+v", rep.Counts)
	}

	byID := map[string]JPIngestItem{}
	for _, it := range rep.Items {
		byID[it.LawID] = it
	}
	// A：两已施行版入库 + 1 未施行版如实列明。
	if it := byID["507AC0000000032"]; it.Status != "partial_ok" || it.Imported != 2 ||
		!strings.Contains(it.Reason, "skip_future: 1 个未施行版未入库（最早施行日 2027-04-01") {
		t.Errorf("A 状态失真: %+v", byID["507AC0000000032"])
	}
	// G：同日两未施行版不得判为冲突；reason 计数如实为 2。
	if it := byID["507AC0000000021"]; it.Status != "partial_ok" || it.Imported != 1 ||
		!strings.Contains(it.Reason, "skip_future: 2 个未施行版未入库") || strings.Contains(it.Reason, "no_entry") {
		t.Errorf("G 状态失真（未来同日不得按冲突处置，不得误解析未施行文本）: %+v", byID["507AC0000000021"])
	}
	// F：整法未施行。
	if it := byID["508AC0000000099"]; it.Status != "skip_future" || !strings.Contains(it.Reason, "最早施行日 2028-04-01") {
		t.Errorf("F 状态失真: %+v", byID["508AC0000000099"])
	}
	// C：zip 缺条目 → 指引 fetch-missing。
	if it := byID["350AC0000000005"]; it.Status != "skip_no_entry" || !strings.Contains(it.Reason, "-fetch-missing") {
		t.Errorf("C 状态失真: %+v", byID["350AC0000000005"])
	}
	// D/E/H：三类 conflict。
	if it := byID["360AC0000000007"]; it.Status != "conflict" || !strings.Contains(it.Reason, "两源层级相左") {
		t.Errorf("D 层级冲突失真: %+v", byID["360AC0000000007"])
	}
	if it := byID["429AC0000000030"]; it.Status != "conflict" || !strings.Contains(it.Reason, "已施行版真冲突") {
		t.Errorf("E 同日冲突失真: %+v", byID["429AC0000000030"])
	}
	// H：废止却有未来版。
	if it := byID["361AC0000000013"]; it.Status != "conflict" || !strings.Contains(it.Reason, "未来施行版") {
		t.Errorf("H 废止+未来版失真: %+v", byID["361AC0000000013"])
	}
	// I：尾个废止标记版不入库，前版 expire 按该日截止；J：仅标记版 → 不入库转人工。
	if it := byID["387AC0000000011"]; it.Status != "partial_ok" || it.Imported != 1 ||
		!strings.Contains(it.Reason, "施行=废止同日") {
		t.Errorf("I 废止标记分区失真: %+v", byID["387AC0000000011"])
	}
	if it := byID["388AC0000000012"]; it.Status != "conflict" || !strings.Contains(it.Reason, "前版") {
		t.Errorf("J 仅标记版失真: %+v", byID["388AC0000000012"])
	}

	// 版本链与 expire 语义。
	type ver struct{ eff, exp, no string }
	vers := func(lawID string) []ver {
		t.Helper()
		rowsQ, err := db.Query(`SELECT effective_date, coalesce(expire_date,''), version_no FROM law_version
			WHERE law_id=? ORDER BY effective_date, version_no`, lawID)
		if err != nil {
			t.Fatal(err)
		}
		defer rowsQ.Close()
		var out []ver
		for rowsQ.Next() {
			var v ver
			if err := rowsQ.Scan(&v.eff, &v.exp, &v.no); err != nil {
				t.Fatal(err)
			}
			out = append(out, v)
		}
		return out
	}
	if v := vers("jp_507ac0000000032"); len(v) != 2 ||
		v[0].eff != "2023-04-01" || v[0].exp != "2025-04-01" ||
		v[1].eff != "2025-04-01" || v[1].exp != "2027-04-01" {
		t.Errorf("A 版本链/未施行接续失真: %+v", v)
	}
	if v := vers("jp_129ac0000000099"); len(v) != 1 || v[0].exp != "1947-05-03" {
		t.Errorf("B 废止 expire 失真: %+v", v)
	}
	if v := vers("jp_507ac0000000021"); len(v) != 1 || v[0].exp != "2028-04-01" {
		t.Errorf("G 尾版 expire=最早未来施行日失真: %+v", v)
	}
	if v := vers("jp_387ac0000000011"); len(v) != 1 || v[0].eff != "1987-10-01" || v[0].exp != "2000-01-01" {
		t.Errorf("I 链尾版 expire 按废止标记日截止失真: %+v", v)
	}
	var nStampDoc int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id IN
		('jp_387ac0000000011_20000101_412ac0000000001','jp_388ac0000000012_20010101_413ac0000000001')`).Scan(&nStampDoc); err != nil || nStampDoc != 0 {
		t.Errorf("废止标记版不得入库: %v %d", err, nStampDoc)
	}
	if _, err := os.Stat(filepath.Join(dir, "incoming", "jp", "lawdata",
		"jp_387ac0000000011_20000101_412ac0000000001.xml")); !os.IsNotExist(err) {
		t.Errorf("废止标记版 zip 条目不得被解析落盘（零区间不入库）: %v", err)
	}
	for _, gone := range []string{"jp_350ac0000000005", "jp_360ac0000000007", "jp_429ac0000000030",
		"jp_508ac0000000099", "jp_361ac0000000013", "jp_388ac0000000012"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM law WHERE law_id=?`, gone).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s 不得入库: %v %d", gone, err, n)
		}
	}

	// law/document/article 形态。
	var level, juris, name string
	if err := db.QueryRow(`SELECT effect_level, jurisdiction, name FROM law WHERE law_id='jp_507ac0000000032'`).
		Scan(&level, &juris, &name); err != nil || level != "JP法律" || juris != "JP" || name != "テスト法A" {
		t.Errorf("A law 行失真: %v %s %s %q", err, level, juris, name)
	}
	var confirm, lang string
	if err := db.QueryRow(`SELECT confirm_status, lang FROM document WHERE doc_id='jp_507ac0000000032_20250401_507ac0000000001'`).
		Scan(&confirm, &lang); err != nil || confirm != "pending" || lang != "jpn" {
		t.Errorf("A 现行版 document 失真: %v %s %s", err, confirm, lang)
	}
	var clen int
	if err := db.QueryRow(`SELECT LENGTH(content) FROM article WHERE doc_id='jp_507ac0000000032_20250401_507ac0000000001'`).
		Scan(&clen); err != nil || clen == 0 {
		t.Errorf("A 条文内容为空: %v %d", err, clen)
	}
	// zip 条目解出必须落盘留证（lawdata 层）。
	if _, err := os.Stat(filepath.Join(dir, "incoming", "jp", "lawdata",
		"jp_129ac0000000099_19000101_000000000000000.xml")); err != nil {
		t.Errorf("zip 条目应原子落盘留证: %v", err)
	}

	// 幂等：再跑 = skip_dup_db ×4，失败项如实保留；未来版仍逐法列明。
	// 模拟旧轮次尾版 expire 缺失：重跑应按废止标记日补截止（不推翻已有值）。
	if _, err := db.Exec(`UPDATE law_version SET expire_date=NULL WHERE law_id='jp_387ac0000000011'`); err != nil {
		t.Fatal(err)
	}
	rep2, err := RunJPIngest(dir, db, JPIngestOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want2 := map[string]int{"skip_dup_db": 4, "skip_no_entry": 1, "conflict": 4, "skip_future": 1}
	for k, v := range want2 {
		if rep2.Counts[k] != v {
			t.Errorf("幂等 counts[%s]=%d want %d items=%+v", k, rep2.Counts[k], v, rep2.Items)
		}
	}
	if len(rep2.Counts) != len(want2) {
		t.Errorf("幂等不应出现预期外状态: %+v", rep2.Counts)
	}
	for _, it := range rep2.Items {
		if it.LawID == "507AC0000000032" && !strings.Contains(it.Reason, "skip_future") {
			t.Errorf("幂等轮应保留未施行列明: %+v", it)
		}
		if it.LawID == "387AC0000000011" && !strings.Contains(it.Reason, "施行=废止同日") {
			t.Errorf("幂等轮应保留废止标记版转人工列明: %+v", it)
		}
	}
	if v := vers("jp_387ac0000000011"); len(v) != 1 || v[0].exp != "2000-01-01" {
		t.Errorf("幂等轮前版 expire 应按废止标记日补截止: %+v", v)
	}
	var nDoc int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id LIKE 'jp_%'`).Scan(&nDoc); err != nil || nDoc != 5 {
		t.Errorf("文档总数失真（A2+B1+G1+I1）: %v %d", err, nDoc)
	}

	// 单法模式（jp_ 前缀归一化）+ dry-run：不入库。
	dir2 := t.TempDir()
	jpFixture(t, dir2)
	db2 := jpOpenDB(t, dir2)
	rep3, err := RunJPIngest(dir2, db2, JPIngestOptions{Law: "jp_507ac0000000032"})
	if err != nil {
		t.Fatal(err)
	}
	if rep3.Laws != 1 || rep3.Counts["partial_ok"] != 1 || rep3.Imported != 2 {
		t.Errorf("单法模式失真: %+v", rep3)
	}
	dir3 := t.TempDir()
	jpFixture(t, dir3)
	db3 := jpOpenDB(t, dir3)
	rep4, err := RunJPIngest(dir3, db3, JPIngestOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	want4 := map[string]int{"dry_run": 4, "skip_no_entry": 1, "conflict": 4, "skip_future": 1}
	for k, v := range want4 {
		if rep4.Counts[k] != v {
			t.Errorf("dry-run counts[%s]=%d want %d items=%+v", k, rep4.Counts[k], v, rep4.Items)
		}
	}
	if err := db3.QueryRow(`SELECT COUNT(*) FROM document`).Scan(&nDoc); err != nil || nDoc != 0 {
		t.Errorf("dry-run 不得入库: %v %d", err, nDoc)
	}
}

// ---- 单元：和历换算 / law_id 制式 / XML 解析 ----

func TestJPParseWareki(t *testing.T) {
	ok := [][2]string{
		{"令和八年四月一日", "2026-04-01"},
		{"令和元年五月一日", "2019-05-01"},
		{"明治五年十一月九日", "1872-11-09"},
		{"大正元年八月一日", "1912-08-01"},
		{"昭和四十一年十二月二十六日", "1966-12-26"},
		{"平成三十一年四月三十日", "2019-04-30"},
	}
	for _, c := range ok {
		if iso, good := JPParseWareki(c[0]); !good || iso != c[1] {
			t.Errorf("换算失真 %q → %q (%v)", c[0], iso, good)
		}
	}
	for _, bad := range []string{"令和8年4月1日", "平成三十一年十三月一日", "令和元年十一月三十一日",
		"昭和四十年二月三十日", "2026年4月1日", ""} {
		if _, good := JPParseWareki(bad); good {
			t.Errorf("形态不符必须 fail-closed: %q", bad)
		}
	}
}

func TestJPResolveLawID(t *testing.T) {
	for _, s := range []string{"507AC0000000032", "jp_122m10000001012", " 348AC0000000070 "} {
		if got := JPResolveLawID(s); got == "" {
			t.Errorf("应接受真实制式 %q got %q", s, got)
		}
	}
	for _, s := range []string{"507AC000000003", "507AC00000000321", "5071C0000000032", "abc"} {
		if got := JPResolveLawID(s); got != "" {
			t.Errorf("形态不符应拒: %q → %q", s, got)
		}
	}
}

func TestJPParseLawXML(t *testing.T) {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Law Era="Reiwa" Lang="ja" LawType="Act" Num="032" Year="07" PromulgateMonth="03" PromulgateDay="31">
<LawNum>令和七年法律第三十二号</LawNum>
<LawBody>
<LawTitle>テスト法</LawTitle>
<EnactStatement>これを公布する。</EnactStatement>
<MainProvision>
<Preamble>憲法の改正に際し、前文として定める。</Preamble>
<Chapter Num="1">
<ChapterTitle>第一章　総則</ChapterTitle>
<Article Num="1"><ArticleTitle>第一条</ArticleTitle>
<Paragraph Num="1"><ParagraphNum/>
<ParagraphSentence><Sentence>第一条本文。</Sentence></ParagraphSentence></Paragraph>
</Article>
</Chapter>
<Chapter Num="2"><ChapterTitle>第二章　空章</ChapterTitle></Chapter>
<Article Num="2"><ArticleTitle>第二条</ArticleTitle>
<Paragraph Num="1"><ParagraphNum/>
<ParagraphSentence><Sentence>第二条第一項。</Sentence></ParagraphSentence></Paragraph>
<Paragraph Num="2"><ParagraphNum>二</ParagraphNum>
<ParagraphSentence><Sentence>第二条第二項。</Sentence></ParagraphSentence></Paragraph>
</Article>
<Article Num="3"><ArticleTitle>第二条</ArticleTitle>
<Paragraph><ParagraphSentence><Sentence>同号重复（原样如此）。</Sentence></ParagraphSentence></Paragraph>
</Article>
</MainProvision>
<SupplProvision>
<SupplProvisionLabel>附則</SupplProvisionLabel>
<Article Num="1"><ArticleTitle>第一条</ArticleTitle>
<Paragraph><ParagraphSentence><Sentence>この法律は、施行する。</Sentence></ParagraphSentence></Paragraph>
</Article>
</SupplProvision>
</LawBody></Law>`)
	p, err := JPParseLawXML(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if p.RootPromISO != "2025-03-31" || !p.HasEnact {
		t.Errorf("根属性/公布文失真: %q %v", p.RootPromISO, p.HasEnact)
	}
	if len(p.EmptyChapters) != 1 || p.EmptyChapters[0] != "第二章 空章" {
		t.Errorf("空章应如实标注不凭空成条: %+v", p.EmptyChapters)
	}
	nos := make([]string, 0, len(p.Articles))
	byNo := map[string]string{}
	for _, a := range p.Articles {
		nos = append(nos, a.No)
		byNo[a.No] = a.Content
	}
	wantNos := []string{"前文", "第二条", "第二条(2)", "第一条", "附則第一条"}
	if strings.Join(nos, "|") != strings.Join(wantNos, "|") {
		t.Fatalf("条目号序列失真: %v", nos)
	}
	if !strings.HasPrefix(byNo["第一条"], "第一章 総則") {
		t.Errorf("章题应冠入章内首条: %q", byNo["第一条"])
	}
	if !strings.Contains(byNo["第二条"], "二\n第二条第二項。") {
		t.Errorf("项号照录缺失: %q", byNo["第二条"])
	}
	if len(p.DupNos) != 1 || p.DupNos[0] != "第二条(2)" {
		t.Errorf("同号补注记录失真: %+v", p.DupNos)
	}
	if !strings.Contains(p.Markdown, "公布文：これを公布する。") || !strings.Contains(p.Markdown, "## 附則第一条") {
		t.Errorf("md 层缺公布文/附則: %q", p.Markdown)
	}
	if _, err := JPParseLawXML([]byte(`<Law><LawBody></LawBody></Law>`)); err == nil {
		t.Errorf("空结构必须 fail-closed")
	}
}

func TestJPUnwrapLawData(t *testing.T) {
	law := `<Law Year="07"><LawNum>テスト</LawNum><LawBody><MainProvision><Article Num="1"><ArticleTitle>第一条</ArticleTitle></Article></MainProvision></LawBody></Law>`
	// 纯 Law（bulk zip 条目形态）：原样返回。
	if got, err := jpUnwrapLawData([]byte(law), "507AC0000000032"); err != nil || string(got) != law {
		t.Errorf("纯 Law 应原样: %q %v", got, err)
	}
	// law_data_response 包装：拆出内层 Law；revision_id 大小写不敏感互证。
	shell := []byte(`<?xml version="1.0" encoding="UTF-8"?><law_data_response><law_revision_id>507AC0000000032</law_revision_id><law_full_text version="20250331" xmllang="ja">` + law + `</law_full_text></law_data_response>`)
	got, err := jpUnwrapLawData(shell, "507ac0000000032")
	if err != nil || string(got) != law {
		t.Errorf("包装层拆包失败: %q %v", got, err)
	}
	// revision_id 不符 = 留证错位 fail-closed。
	bad := bytes.Replace(shell, []byte("507AC0000000032<"), []byte("999AC9999999999<"), 1)
	if _, err := jpUnwrapLawData(bad, "507AC0000000032"); err == nil {
		t.Errorf("revision_id 不符必须 fail-closed")
	}
	// 有壳无 Law fail-closed。
	if _, err := jpUnwrapLawData([]byte(`<law_data_response><law_revision_id>A1</law_revision_id></law_data_response>`), "A1"); err == nil {
		t.Errorf("壳内无 Law 必须 fail-closed")
	}
}

func TestJPLawTypeLevels(t *testing.T) {
	set, unparsed := jpLawTypeLevels("Act,CabinetOrder")
	if len(unparsed) != 0 || len(set) != 2 || !set["JP法律"] || !set["JP政令"] {
		t.Errorf("复合自署拆集失真: %v %v", set, unparsed)
	}
	if set, _ := jpLawTypeLevels("Act"); len(set) != 1 || !set["JP法律"] {
		t.Errorf("单值拆集失真: %v", set)
	}
	if _, unparsed := jpLawTypeLevels("Act,Misc"); len(unparsed) != 1 || unparsed[0] != "Misc" {
		t.Errorf("Misc 应入 unparsed 不得默默归类: %v", unparsed)
	}
}
