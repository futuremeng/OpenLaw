package ingest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

// 本文件 fixture 镜像 2026-11-28 经用户代理出口实采详情页形态（div.row 条文行、
// 元数据 th/td 表、民國纪年阿拉伯数字、跨条文引用链接）；样本 HTML 本身不入仓。

// twTestPage 组装一页详情页形态：meta 行为 th/td 对，rows 为条文行。
func twTestPage(title string, meta [][2]string, rows []string) string {
	var m strings.Builder
	for _, kv := range meta {
		m.WriteString("<tr><th>" + kv[0] + "：</th><td>" + kv[1] + "</td></tr>")
	}
	return `<!DOCTYPE html><html lang="zh-Hant-TW"><head><title>` + title +
		`-全國法規資料庫</title></head><body><table class="table">` + m.String() +
		`</table>` + strings.Join(rows, "") + `</body></html>`
}

func twTestRow(no, link, text string) string {
	noCell := no
	if link != "" {
		noCell = `<a href="` + link + `">` + no + `</a>`
	}
	return `<div class="row"><div class="col-no"> ` + noCell +
		`</div><div class="col-data"><div class="law-article"><div class="line-0000">` +
		text + `</div></div></div></div>`
}

func TestParseTWMojDetailLaw(t *testing.T) {
	h := twTestPage("教育部組織法",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=H0000001">教育部組織法</a><span class="label-eng"><a href="#">Ministry</a></span>`},
			{"修正日期", "民國 114 年 01 月 24 日 "},
			{"法規類別", "行政 ＞ 教育部 ＞ 組織目"},
		},
		[]string{
			twTestRow("第 1 條", "LawSingle.aspx?pcode=H0000001&flno=1", "行政院為辦理全國教育業務，特設教育部。"),
			twTestRow("第 2 條", "LawSingle.aspx?pcode=H0000001&flno=2", `本部之職掌依<a href="LawClass/LawAll.aspx?pcode=D0000163">中央標準法</a>之規定。`),
		})
	p, err := ParseTWMojDetail(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "教育部組織法" || p.Category != "行政 ＞ 教育部 ＞ 組織目" || p.Level != "TW法律" {
		t.Fatalf("名称/类别/层级: %q %q %q", p.Name, p.Category, p.Level)
	}
	if p.AmendDate != "2025-01-24" || p.PublishDate != "" || p.RepealDate != "" {
		t.Fatalf("日期照录换算: amend=%q pub=%q rep=%q", p.AmendDate, p.PublishDate, p.RepealDate)
	}
	if len(p.Articles) != 2 || p.Articles[0].No != "第1條" {
		t.Fatalf("条文: %+v", p.Articles)
	}
	if !strings.Contains(p.Articles[1].Content, "中央標準法") {
		t.Fatalf("引用链接文字须保留: %q", p.Articles[1].Content)
	}
	if !strings.Contains(p.Markdown, "修正日期：民國 114 年 01 月 24 日") {
		t.Fatalf("md 须带民國原样: %q", p.Markdown)
	}
}

func TestParseTWMojDetailConstitutionPreamble(t *testing.T) {
	h := twTestPage("中華民國憲法",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=A0000001">中華民國憲法</a>`},
			{"公布日期", "民國 36 年 01 月 01 日 "},
			{"法規類別", "憲法"},
		},
		[]string{
			twTestRow("　", "", "中華民國國民大會受全體國民之付託，依據孫中山先生創立中華民國之遺教，制定憲法。"),
			twTestRow("第 1 條", "LawSingle.aspx?pcode=A0000001&flno=1", "中華民國基於三民主義，為民權之國。"),
		})
	p, err := ParseTWMojDetail(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.Level != "TW憲法" || p.PublishDate != "1947-01-01" || p.AmendDate != "" {
		t.Fatalf("宪法页: level=%q pub=%q amend=%q", p.Level, p.PublishDate, p.AmendDate)
	}
	if len(p.Articles) != 1 || !strings.Contains(p.Markdown, "受全體國民之付託") {
		t.Fatalf("序言须并入正文且不进条文: %+v", p.Articles)
	}
}

func TestParseTWMojDetailErrorAndRepealed(t *testing.T) {
	if _, err := ParseTWMojDetail(twTestPage("系統訊息", nil, nil)); err == nil ||
		!strings.Contains(err.Error(), "系統訊息") {
		t.Fatalf("错误页必须拒绝: %v", err)
	}
	if _, err := ParseTWMojDetail(twTestPage("中華民國憲法", [][2]string{{"法規類別", "憲法"}}, nil)); err == nil {
		t.Fatal("缺法規名稱必须拒绝（不得造名）")
	}
	h := twTestPage("行政院勞工委員會組織條例",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=N0000001">行政院勞工委員會組織條例</a>`},
			{"廢止日期", "民國 107 年 10 月 31 日 "},
			{"法規類別", "廢止法規 ＞ 勞動部"},
		},
		[]string{twTestRow("第 1 條", "x", "本條例之主管機關為勞動部。")})
	p, err := ParseTWMojDetail(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.Level != "" || p.RepealDate != "2018-10-31" {
		t.Fatalf("废止单元必须 fail-closed: level=%q rep=%q", p.Level, p.RepealDate)
	}
}

func setupTWTest(t *testing.T, evidence map[string]string) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "md", "db", "provenance", "incoming/tw"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for docID, html := range evidence {
		if err := os.WriteFile(filepath.Join(dir, "incoming", "tw", docID+".html"), []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, db
}

// TestRunTWMojIngest TW 入库真实链路（全程离线）：法域 TW 由层级真实推导、
// 一律 pending、生效日 Inferred 标注；重复条目 skip_dup_db；缺留证不联网如实
// 标注；废止单元 fail-closed 转人工不入库；dry-run 不写库。
func TestRunTWMojIngest(t *testing.T) {
	lawPage := twTestPage("教育部組織法",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=H0000001">教育部組織法</a>`},
			{"修正日期", "民國 114 年 01 月 24 日 "},
			{"法規類別", "行政 ＞ 教育部 ＞ 組織目"},
		},
		[]string{twTestRow("第 1 條", "x", "行政院為辦理全國教育業務，特設教育部。")})
	repealedPage := twTestPage("行政院勞工委員會組織條例",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=N0000001">行政院勞工委員會組織條例</a>`},
			{"廢止日期", "民國 107 年 10 月 31 日 "},
			{"法規類別", "廢止法規 ＞ 勞動部"},
		},
		[]string{twTestRow("第 1 條", "x", "本條例之主管機關為勞動部。")})
	dir, db := setupTWTest(t, map[string]string{"tw_h0000001": lawPage, "tw_n0000001": repealedPage})

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{DryRun: true,
		Pcodes: []string{"H0000001", "N0000001", "K0000001"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["dry_run"] != 1 || rep.Counts["skip_no_meta"] != 1 || rep.Counts["skip_no_evidence"] != 1 {
		t.Fatalf("dry-run 计数: %+v", rep.Counts)
	}
	if n := countRows(t, db, "law"); n != 0 {
		t.Fatalf("dry-run 不得写库: %d", n)
	}

	rep, err = RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"tw_h0000001"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["ok_inferred"] != 1 {
		t.Fatalf("正式入库计数: %+v", rep.Counts)
	}
	var jur, level, confirm, eff string
	var inferred int
	if err := db.QueryRow(`SELECT l.jurisdiction, l.effect_level, d.confirm_status, v.effective_date
		FROM law l JOIN law_version v ON v.law_id=l.law_id JOIN document d ON d.doc_id=v.doc_id
		WHERE l.law_id='tw_h0000001'`).Scan(&jur, &level, &confirm, &eff); err != nil {
		t.Fatal(err)
	}
	if jur != "TW" || level != "TW法律" || confirm != "pending" || eff != "2025-01-24" {
		t.Fatalf("库内事实: jur=%q level=%q confirm=%q eff=%q", jur, level, confirm, eff)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM article WHERE doc_id IN
		(SELECT doc_id FROM law_version WHERE law_id='tw_h0000001')
		AND parser_version='tw-moj-v2'`).Scan(&inferred); err != nil {
		t.Fatal(err)
	}
	if inferred != 1 {
		t.Fatalf("条文应带解析器版本入库: %d", inferred)
	}
	provPath := filepath.Join(dir, "provenance", "tw_h0000001.json")
	provRaw, err := os.ReadFile(provPath)
	if err != nil {
		t.Fatal(err)
	}
	if prov := string(provRaw); !strings.Contains(prov, "民國 114 年 01 月 24 日") ||
		!strings.Contains(prov, "生效日按推断标注") {
		t.Fatalf("provenance 须留民國原样与推断标注: %q", prov)
	}

	rep, err = RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"H0000001"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["skip_dup_db"] != 1 || rep.Total != 1 {
		t.Fatalf("幂等: %+v", rep.Counts)
	}
	if _, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcode: "坏形态"}); err == nil {
		t.Fatal("条目形态不符必须报错")
	}
}

func TestParseTWMojDetailNoBody(t *testing.T) {
	// 实采实证编制表类表格页：条文与正文行皆零 → 类型化 sentinel，供 runner
	// 归 skip_no_body fail-closed，而非入库失败。
	p := twTestPage("國家發展委員會編制表",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=A0010110">國家發展委員會編制表</a>`},
			{"公布日期", "民國 113 年 09 月 16 日 "},
			{"法規類別", "行政 ＞ 國家發展委員會 ＞ 組織目"},
		},
		nil)
	if _, err := ParseTWMojDetail(p); !errors.Is(err, ErrTWNobody) {
		t.Fatalf("零条文/零正文页必须报 ErrTWNobody: %v", err)
	}
}

// TestRunTWMojIngestWholeTextAndNoBody 「令」类一页式文书走全文即一节
// （article_no=全文，防引文「第X条」误切）；编制表类零正文页 skip_no_body
// fail-closed 转人工，不计入库失败。
func TestRunTWMojIngestWholeTextAndNoBody(t *testing.T) {
	orderPage := twTestPage("全國戒嚴令",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=A0000015">全國戒嚴令</a>`},
			{"公布日期", "民國 38 年 07 月 07 日 "},
			{"法規類別", "憲法"},
		},
		[]string{twTestRow(" ", "", "查全國各省除新疆、西康、青海、臺灣四省及西藏外，均予實施戒嚴。此令。")})
	tablePage := twTestPage("國家發展委員會編制表",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=A0010110">國家發展委員會編制表</a>`},
			{"法規類別", "行政 ＞ 國家發展委員會 ＞ 組織目"},
		},
		nil)
	dir, db := setupTWTest(t, map[string]string{"tw_a0000015": orderPage, "tw_a0010110": tablePage})

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"A0000015", "A0010110"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["ok_inferred"] != 1 || rep.Counts["skip_no_body"] != 1 || rep.Counts["failed"] != 0 {
		t.Fatalf("计数: %+v", rep.Counts)
	}
	if no := queryString(t, db, `SELECT article_no FROM article WHERE doc_id IN
		(SELECT doc_id FROM law_version WHERE law_id='tw_a0000015')`); no != "全文" {
		t.Fatalf("令类须以全文即一节入库: %q", no)
	}
	if n := countRows(t, db, "article"); n != 1 {
		t.Fatalf("编制表页不得入库任何内容: %d", n)
	}
	if r := queryString(t, db, `SELECT result || ' ' || coalesce(reason,'') FROM import_log WHERE doc_id='tw_a0000015' ORDER BY import_id DESC LIMIT 1`); !strings.Contains(r, "全文即一节") {
		t.Fatalf("溯源成功原因须标注全文即一节: %q", r)
	}
}

// twTestTreatyPage 镜像 2026-11-29 实采 Y 系列「條約協定」详情页形态（样本 Y0000039）：
// meta 无「法規類別」、有簽訂/生效日期与「簽約國」；正文容器 law-content law-agree 内
// 沿革行用 col-td text-pre、全文行用 col-data text-pre 整块预排版文本，无 line- 行结构。
func twTestTreatyPage(nameURL, title string, meta [][2]string, pre string) string {
	var m strings.Builder
	m.WriteString("<tr><th>法規名稱：</th><td>" + nameURL + "</td></tr>")
	for _, kv := range meta {
		m.WriteString("<tr><th>" + kv[0] + "：</th><td>" + kv[1] + "</td></tr>")
	}
	return `<!DOCTYPE html><html lang="zh-Hant-TW"><head><title>` + title +
		`-全國法規資料庫</title></head><body><table class="table">` + m.String() +
		`</table><div class="law-content law-agree"><div class="row"><div class="col-xs-2 col-th">沿革：</div><div class="col-xs-10 col-td text-pre">1.一九六六年十二月十六日聯合國大會決議通過；` +
		"\n中華民國九十八年三月三十一日經立法院第 7 屆第 3 會期第 6 次會議審議通過</div></div><hr/><div class=\"row\"><div class=\"col-no\">&nbsp;</div><div class=\"col-data text-pre\">" + pre +
		`</div></div></div></body></html>`
}

func TestParseTWMojDetailTreaty(t *testing.T) {
	h := twTestTreatyPage(`<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=Y0000039">公民與政治權利國際公約</a>`,
		"公民與政治權利國際公約",
		[][2]string{
			{"簽訂日期", "民國 55 年 12 月 16 日"},
			{"生效日期", "民國 98 年 12 月 10 日"},
			{"簽約國", "國際組織 ＞ 聯合國"},
		},
		"前  文\n本公約締約國，\n鑒於依據聯合國憲章揭示之原則，人類一家，\n爰議定條款如下：\n\n第一條\n一  所有民族均享有自決權。")
	p, err := ParseTWMojDetail(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.Level != "TW條約協定" || p.Category != "" {
		t.Fatalf("條約页层级/类别: %q %q", p.Level, p.Category)
	}
	if p.EffectDate != "2009-12-10" || p.SignDate != "1966-12-16" || p.PublishDate != "" {
		t.Fatalf("條約日期换算: eff=%q sign=%q pub=%q", p.EffectDate, p.SignDate, p.PublishDate)
	}
	if len(p.Articles) != 0 {
		t.Fatalf("條約整块预排版文本不得拆条文（防引用误切）: %+v", p.Articles)
	}
	for _, want := range []string{"前  文", "爰議定條款如下", "第一條", "簽約國：國際組織 ＞ 聯合國", "1.一九六六年十二月十六日聯合國大會決議通過", "生效日期：民國 98 年 12 月 10 日"} {
		if !strings.Contains(p.Markdown, want) {
			t.Fatalf("md 应含 %q，实际: %q", want, p.Markdown)
		}
	}
}

func TestParseTWMojDetailTreatyNoContainer(t *testing.T) {
	// meta 像條約但无 law-agree 正文容器：层级可映射而正文零块 → 仍 ErrTWNobody
	// fail-closed 转人工，不得凭 meta 造正文。
	h := twTestPage("某條約",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=Y0000111">某條約</a>`},
			{"生效日期", "民國 90 年 01 月 01 日"},
			{"簽約國", "日本"},
		},
		nil)
	if _, err := ParseTWMojDetail(h); !errors.Is(err, ErrTWNobody) {
		t.Fatalf("无正文容器必须报 ErrTWNobody: %v", err)
	}
}

// TestRunTWMojIngestTreaty 條約協定入库真实链路：明示生效日不推断（ok）、仅簽訂日
// 时推断（ok_inferred）、皆缺 skip_no_date；全文即一节、pending、法域 TW。
func TestRunTWMojIngestTreaty(t *testing.T) {
	nameMeta := `<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=%s">%s</a>`
	full := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0000039", "公民與政治權利國際公約"),
		"公民與政治權利國際公約",
		[][2]string{{"簽訂日期", "民國 55 年 12 月 16 日"}, {"生效日期", "民國 98 年 12 月 10 日"}, {"簽約國", "國際組織 ＞ 聯合國"}},
		"前  文\n本公約締約國，\n爰議定條款如下：\n第一條\n一  所有民族均享有自決權。")
	signOnly := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0070428", "AGREEMENT ON NUCLEAR DECOMMISSIONING"),
		"AGREEMENT ON NUCLEAR DECOMMISSIONING",
		[][2]string{{"簽訂日期", "民國 93 年 11 月 17 日"}, {"簽約國", "國際組織 ＞ 經濟合作暨發展組織"}},
		"AGREEMENT FOR THE EXCHANGE ...\nArticle 1\nThe Parties shall ...")
	noDate := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0000111", "某條約"),
		"某條約",
		[][2]string{{"簽約國", "日本"}},
		"本文……")
	dir, db := setupTWTest(t, map[string]string{"tw_y0000039": full, "tw_y0070428": signOnly, "tw_y0000111": noDate})

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"Y0000039", "Y0070428", "Y0000111"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["ok"] != 1 || rep.Counts["ok_inferred"] != 1 || rep.Counts["skip_no_date"] != 1 || rep.Counts["failed"] != 0 {
		t.Fatalf("计数: %+v", rep.Counts)
	}
	var jur, level, confirm, eff string
	if err := db.QueryRow(`SELECT l.jurisdiction, l.effect_level, d.confirm_status, v.effective_date
		FROM law l JOIN law_version v ON v.law_id=l.law_id JOIN document d ON d.doc_id=v.doc_id
		WHERE l.law_id='tw_y0000039'`).Scan(&jur, &level, &confirm, &eff); err != nil {
		t.Fatal(err)
	}
	if jur != "TW" || level != "TW條約協定" || confirm != "pending" || eff != "2009-12-10" {
		t.Fatalf("库内事实: jur=%q level=%q confirm=%q eff=%q", jur, level, confirm, eff)
	}
	if no := queryString(t, db, `SELECT article_no FROM article WHERE doc_id IN
		(SELECT doc_id FROM law_version WHERE law_id='tw_y0000039')`); no != "全文" {
		t.Fatalf("條約须以全文即一节入库: %q", no)
	}
	if eff := queryString(t, db, `SELECT v.effective_date FROM law_version v WHERE v.law_id='tw_y0070428'`); eff != "2004-11-17" {
		t.Fatalf("仅簽訂日应取簽訂日: %q", eff)
	}
	for docID, want := range map[string]string{
		"tw_y0000039": "生效日取页面明示「生效日期」",
		"tw_y0070428": "生效日按簽訂日期推断标注",
	} {
		raw, err := os.ReadFile(filepath.Join(dir, "provenance", docID+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), want) {
			t.Fatalf("%s 溯源应注明 %q: %s", docID, want, raw)
		}
	}
}

func TestParseTWMojDetailTerminatedTreaty(t *testing.T) {
	// 已终止條約页形态（438 条 skip_no_meta 实证主体）：无「法規類別」「簽約國」，
	// 自署「簽訂日期/終止日期」。解析层只照录日期并输出原文，层级 fail-closed
	// 交由入库层按 Y pcode 归属拍板（站内 Y 系列=條約協定单元，§7.5）。
	h := twTestTreatyPage(`<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=Y0010012">中西友好通商條約</a>`,
		"中西友好通商條約",
		[][2]string{{"簽訂日期", "民國 17 年 12 月 27 日"}, {"終止日期", "民國 42 年 09 月 21 日"}},
		"本約各條\n一  兩國人民往來通商，听其自便。")
	p, err := ParseTWMojDetail(h)
	if err != nil {
		t.Fatal(err)
	}
	if p.SignDate != "1928-12-27" || p.TerminateDate != "1953-09-21" {
		t.Fatalf("终止條約日期换算: sign=%q terminate=%q", p.SignDate, p.TerminateDate)
	}
	if p.Level != "" || p.Category != "" {
		t.Fatalf("解析层不得凭簽訂日期臆断层级: level=%q cat=%q", p.Level, p.Category)
	}
	if !strings.Contains(p.Markdown, "終止日期：民國 42 年 09 月 21 日") {
		t.Fatalf("md 应照录終止日期原文: %q", p.Markdown)
	}
}

// TestRunTWMojIngestTerminatedTreaty 已终止條約協定纳入真实链路（用户拍板
// 2026-11-29，订正 §7.5 原 fail-closed 口径）：Y pcode + 页有簽訂日期而层级
// 未映射 → TW條約協定；生效日明示优先，缺失退簽訂日（推断）；終止日期 →
// law_version.expire_date；終止日不可解析仍 fail-closed；X pcode 不得走此分支。
func TestRunTWMojIngestTerminatedTreaty(t *testing.T) {
	nameMeta := `<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=%s">%s</a>`
	terminated := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0010012", "中西友好通商條約"),
		"中西友好通商條約",
		[][2]string{{"簽訂日期", "民國 17 年 12 月 27 日"}, {"終止日期", "民國 42 年 09 月 21 日"}},
		"本約各條\n一  兩國人民往來通商。")
	regionCat := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0060031", "中華民國與阿根廷共和國文化專約"),
		"中華民國與阿根廷共和國文化專約",
		[][2]string{{"法規類別", "拉丁美洲及加勒比海地區 ＞ 阿根廷"}, {"簽訂日期", "民國 55 年 03 月 19 日"}, {"生效日期", "民國 56 年 10 月 10 日"}},
		"第一条\n兩締約國同意文化合作。")
	badEnd := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0099999", "某未定期條約"),
		"某未定期條約",
		[][2]string{{"簽訂日期", "民國 60 年 01 月 01 日"}, {"終止日期", "未定"}},
		"本文……")
	lawSignOnly := twTestTreatyPage(fmt.Sprintf(nameMeta, "H0000099", "某非条约页"),
		"某非条约页",
		[][2]string{{"簽訂日期", "民國 60 年 01 月 01 日"}},
		"第一条……")
	dir, db := setupTWTest(t, map[string]string{
		"tw_y0010012": terminated, "tw_y0060031": regionCat,
		"tw_y0099999": badEnd, "tw_h0000099": lawSignOnly})

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"Y0010012", "Y0060031", "Y0099999", "H0000099"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["ok_inferred"] != 1 || rep.Counts["ok"] != 1 || rep.Counts["skip_no_meta"] != 2 || rep.Counts["failed"] != 0 {
		t.Fatalf("计数: %+v", rep.Counts)
	}
	var eff, exp string
	if err := db.QueryRow(`SELECT v.effective_date, COALESCE(v.expire_date,'') FROM law_version v WHERE v.law_id='tw_y0010012'`).Scan(&eff, &exp); err != nil {
		t.Fatal(err)
	}
	if eff != "1928-12-27" || exp != "1953-09-21" {
		t.Fatalf("终止條約时效: eff=%q expire=%q", eff, exp)
	}
	if level := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_y0010012'`); level != "TW條約協定" {
		t.Fatalf("层级: %q", level)
	}
	if confirm := queryString(t, db, `SELECT confirm_status FROM document WHERE doc_id='tw_y0010012'`); confirm != "pending" {
		t.Fatalf("入库应 pending: %q", confirm)
	}
	if eff := queryString(t, db, `SELECT v.effective_date FROM law_version v WHERE v.law_id='tw_y0060031'`); eff != "1967-10-10" {
		t.Fatalf("明示生效日应优先且不推断: %q", eff)
	}
	if exp := queryString(t, db, `SELECT COALESCE(v.expire_date,'') FROM law_version v WHERE v.law_id='tw_y0060031'`); exp != "" {
		t.Fatalf("无終止日期页 expire 须为 NULL: %q", exp)
	}
	for docID, want := range map[string]string{
		"tw_y0010012": "生效日按簽訂日期推断标注",
		"tw_y0060031": "生效日取页面明示「生效日期」",
	} {
		raw, err := os.ReadFile(filepath.Join(dir, "provenance", docID+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), want) {
			t.Fatalf("%s 溯源应注明 %q: %s", docID, want, raw)
		}
	}
	if !strings.Contains(string(mustReadProv(t, dir, "tw_y0010012")), "終止日期") {
		t.Fatal("溯源 Notes 应含終止日期原文")
	}
}

// TestRunTWMojIngestTerminatedTreatyContradiction 实证 5 页时效矛盾形态
// （签订=终止同日 3 页、终止早于签订 2 页）：左闭右开区间要求 expire 严格晚于
// 生效日，矛盾属页面自相矛盾，机器不裁决——不得臆造次日失效日或置空 expire
// （已终止而 expire NULL 会假装仍生效），fail-closed 转人工核对。
func TestRunTWMojIngestTerminatedTreatyContradiction(t *testing.T) {
	nameMeta := `<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=%s">%s</a>`
	sameDay := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0090125", "某同日终止條約"),
		"某同日终止條約",
		[][2]string{{"簽訂日期", "民國 90 年 01 月 01 日"}, {"終止日期", "民國 90 年 01 月 01 日"}},
		"第一条……")
	backDate := twTestTreatyPage(fmt.Sprintf(nameMeta, "Y0120009", "某终止早于签订條約"),
		"某终止早于签订條約",
		[][2]string{{"簽訂日期", "民國 88 年 06 月 08 日"}, {"終止日期", "民國 88 年 05 月 29 日"}},
		"第一条……")
	dir, db := setupTWTest(t, map[string]string{"tw_y0090125": sameDay, "tw_y0120009": backDate})

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"Y0090125", "Y0120009"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts["skip_no_meta"] != 2 || rep.Counts["failed"] != 0 {
		t.Fatalf("矛盾条目应全部 fail-closed 转人工: %+v", rep.Counts)
	}
	for _, it := range rep.Items {
		if it.Status != "skip_no_meta" || !strings.Contains(it.Reason, "时效区间矛盾") {
			t.Fatalf("%s 应 fail-closed 并注明时效区间矛盾: %+v", it.Pcode, it)
		}
	}
	if n := countRows(t, db, "law"); n != 0 {
		t.Fatalf("矛盾条目不得入库: law=%d", n)
	}
}

func mustReadProv(t *testing.T, dir, docID string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "provenance", docID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func countRows(t *testing.T, db *store.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func queryString(t *testing.T, db *store.DB, q string) string {
	t.Helper()
	var s string
	if err := db.QueryRow(q).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// TestRunTWMojIngestWithManifest 批量 dump manifest 在档时的层级裁决（§7.6）：
// manifest 优先于面包屑（法、令面包屑同形已实证）；pcode 不在 manifest /
// LawLevel 表外均 fail-closed 转人工；废止条目 manifest 在档即照录失效日入库；
// 页面无可解析日期时用 manifest 日期退路（推断标注）；Y 系列不走 manifest；
// manifest 缺失退回面包屑规则并在报告如实标注。
func TestRunTWMojIngestWithManifest(t *testing.T) {
	// 面包屑「行政 ＞ 經濟部 ＞ 產業目」：旧规则判 TW法律；manifest 自署「命令」→ TW法規命令。
	orderPage := twTestPage("經濟部組織法",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=H0000001">經濟部組織法</a>`},
			{"修正日期", "民國 110 年 06 月 09 日 "},
			{"法規類別", "行政 ＞ 經濟部 ＞ 產業目"},
		},
		[]string{twTestRow("第 1 條", "x", "經濟部為經濟部所轄業務之主管機關。")})
	// pcode 不在 manifest。
	ghostPage := twTestPage("某未知層級法規",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=G0000001">某未知層級法規</a>`},
			{"公布日期", "民國 90 年 01 月 01 日 "},
			{"法規類別", "行政 ＞ 經濟部 ＞ 產業目"},
		},
		[]string{twTestRow("第 1 條", "x", "本法规條文。")})
	// manifest 有档但 LawLevel 表外。
	rulePage := twTestPage("某行政規則",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=Z0000001">某行政規則</a>`},
			{"發布日期", "民國 95 年 05 月 05 日 "},
			{"法規類別", "行政 ＞ 經濟部 ＞ 行政規則目"},
		},
		[]string{twTestRow("一", "", "本規則自發布日施行。")})
	// 废止条目：manifest 在档 → 照录失效日入库。
	repealed := twTestPage("行政院勞工委員會組織條例",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=N0000001">行政院勞工委員會組織條例</a>`},
			{"修正日期", "民國 100 年 02 月 03 日 "},
			{"廢止日期", "民國 107 年 10 月 31 日 "},
			{"法規類別", "廢止法規 ＞ 勞動部"},
		},
		[]string{twTestRow("第 1 條", "x", "本條例之主管機關為勞動部。")})
	// 同日废止（废止日 == 生效日）：2026-12-02 拍板「废止时间落到条上」→ 零区间入库。
	repealedSame := twTestPage("同日废止条例",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=N0000002">同日废止条例</a>`},
			{"公布日期", "民國 107 年 10 月 31 日 "},
			{"廢止日期", "民國 107 年 10 月 31 日 "},
			{"法規類別", "廢止法規 ＞ 勞動部"},
		},
		[]string{twTestRow("第 1 條", "x", "本條例。")})
	// 页面无可解析日期，manifest LawModifiedDate 在档 → 退路推断。
	noDatePage := twTestPage("無日期法規",
		[][2]string{
			{"法規名稱", `<a id="hlLawName" href="LawAll.aspx?pcode=M0000001">無日期法規</a>`},
			{"法規類別", "行政 ＞ 經濟部 ＞ 產業目"},
		},
		[]string{twTestRow("第 1 條", "x", "本法规條文。")})
	// Y 系列：manifest 不参与裁决，條約 guard 照旧。
	treatyPage := twTestTreatyPage(`<a id="hlLawName" href="LawClass/LawAll.aspx?pcode=Y0000039">測試條約</a>`,
		"測試條約",
		[][2]string{{"簽訂日期", "民國 90 年 01 月 01 日"}, {"生效日期", "民國 90 年 06 月 01 日"}},
		"一、本條約對缔约国全面有效。")

	dir, db := setupTWTest(t, map[string]string{
		"tw_h0000001": orderPage, "tw_g0000001": ghostPage, "tw_z0000001": rulePage,
		"tw_n0000001": repealed, "tw_n0000002": repealedSame, "tw_m0000001": noDatePage,
		"tw_y0000039": treatyPage,
	})
	twWriteDumpManifest(t, dir,
		twDumpJSON("2026-11-20 上午 12:00:00",
			twDumpEntry("Z0000001", "行政規則", ""),
			twDumpEntry("N0000001", "法律", "20110203"),
			twDumpEntry("N0000002", "法律", "20181031")),
		twDumpJSON("2026-11-20 上午 12:00:00",
			twDumpEntry("H0000001", "命令", "20210609"),
			twDumpEntry("M0000001", "命令", "20200305")))

	rep, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{
		"H0000001", "G0000001", "Z0000001", "N0000001", "N0000002", "M0000001", "Y0000039"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Manifest, "2026-11-20 上午 12:00:00") || !strings.Contains(rep.Manifest, "5 件") {
		t.Fatalf("报告须声明 manifest 来源与条目数: %q", rep.Manifest)
	}
	want := map[string]int{"ok_inferred": 4, "ok": 1, "skip_no_meta": 2}
	for k, v := range want {
		if rep.Counts[k] != v {
			t.Fatalf("计数 %s=%d want %d（%+v）", k, rep.Counts[k], v, rep.Counts)
		}
	}
	// manifest 覆盖面包屑：法 → 命令。
	if got := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_h0000001'`); got != "TW法規命令" {
		t.Fatalf("manifest 应优先于面包屑: %s", got)
	}
	notes := string(mustReadProv(t, dir, "tw_h0000001"))
	if !strings.Contains(notes, "批量 dump LawLevel原文「命令」") || !strings.Contains(notes, "法規類別原文「行政 ＞ 經濟部 ＞ 產業目」") {
		t.Fatalf("provenance 须同时留层级来源与類別原文: %q", notes)
	}
	// pcode 不在 manifest → skip_no_meta；同日废止已拍板零区间入库故 law=5。
	if n := countRows(t, db, "law"); n != 5 {
		t.Fatalf("manifest 外/表外条目不得入库: law=%d", n)
	}
	// 同日废止零区间：生效=废止同日原样入库，notes 如实披露零区间与 UNKNOWN。
	if p, e := queryString(t, db, `SELECT effective_date FROM law_version WHERE law_id='tw_n0000002'`),
		queryString(t, db, `SELECT COALESCE(expire_date,'') FROM law_version WHERE law_id='tw_n0000002'`); p != "2018-10-31" || e != "2018-10-31" {
		t.Fatalf("同日废止零区间应原样入库: [%s,%s)", p, e)
	}
	if n := string(mustReadProv(t, dir, "tw_n0000002")); !strings.Contains(n, "同日") || !strings.Contains(n, "UNKNOWN") {
		t.Fatalf("同日废止需零区间与 UNKNOWN 待人工披露: %q", n)
	}
	// 废止照录失效日。
	exp := queryString(t, db, `SELECT COALESCE(expire_date,'') FROM law_version WHERE law_id='tw_n0000001'`)
	if exp != "2018-10-31" {
		t.Fatalf("废止日照录: %q", exp)
	}
	if lv := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_n0000001'`); lv != "TW法律" {
		t.Fatalf("废止条目层级按 manifest: %s", lv)
	}
	if n := string(mustReadProv(t, dir, "tw_n0000001")); !strings.Contains(n, "法規废止照录") {
		t.Fatalf("废止注记缺失: %q", n)
	}
	// manifest 日期退路（推断）。
	if eff := queryString(t, db, `SELECT effective_date FROM law_version WHERE law_id='tw_m0000001'`); eff != "2020-03-05" {
		t.Fatalf("manifest 日期退路: %q", eff)
	}
	if n := string(mustReadProv(t, dir, "tw_m0000001")); !strings.Contains(n, "批量 dump 自署") {
		t.Fatalf("退路须推断标注: %q", n)
	}
	// Y 條約不受 manifest 影响。
	if lv := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_y0000039'`); lv != "TW條約協定" {
		t.Fatalf("Y guard: %s", lv)
	}

	// manifest 撤除后重跑：退回面包屑规则并如实标注（新增条目用 G 页）。
	api := filepath.Join(dir, "incoming", "tw", "api")
	if err := os.RemoveAll(api); err != nil {
		t.Fatal(err)
	}
	rep2, err := RunTWMojIngest(dir, db, TWMojIngestOptions{Pcodes: []string{"G0000001"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep2.Manifest, "manifest 缺失") {
		t.Fatalf("报告须如实声明 manifest 缺失: %q", rep2.Manifest)
	}
	if rep2.Counts["ok_inferred"] != 1 {
		t.Fatalf("manifest 缺失退回面包屑: %+v", rep2.Counts)
	}
	if got := queryString(t, db, `SELECT effect_level FROM law WHERE law_id='tw_g0000001'`); got != "TW法律" {
		t.Fatalf("面包屑退路层级: %s", got)
	}
	if n := string(mustReadProv(t, dir, "tw_g0000001")); !strings.Contains(n, "面包屑文本规则（manifest 缺失）") {
		t.Fatalf("退路须在 Notes 标注: %q", n)
	}
}
