package parse

import (
	"strings"
	"testing"
)

// compsFixture 实核 COMPS 包形态的镜像（statuteCompilation 根 + meta 元数据 +
// main 顶层 section 含嵌套 subsection；样例 COMPS-16988 实包 schema 已校验）。
const compsFixture = `<?xml version="1.0" encoding="UTF-8"?>
<statuteCompilation xmlns="http://schemas.gpo.gov/xml/uslm" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <meta>
    <dc:title>PPP and Bank Fraud Enforcement Harmonization Act of 2022</dc:title>
    <citableAs>Public Law 117–166</citableAs>
    <docNumber>166</docNumber>
    <congress>117</congress>
    <currentThroughPublicLaw>117–166</currentThroughPublicLaw>
    <dc:type>Statute Compilation</dc:type>
    <approvedDate>2022-08-05</approvedDate>
    <processedDate>2022-09-23</processedDate>
    <property role="fileId">16988</property>
    <containsShortTitle>PPP and Bank Fraud Enforcement Harmonization Act of 2022</containsShortTitle>
    <containsShortTitle>Luke and Alex School Safety Act of 2022</containsShortTitle>
  </meta>
  <preface><citationNote>[(Public Law 117–166)]</citationNote></preface>
  <main>
    <longTitle><docTitle>AN ACT</docTitle><officialTitle>To amend the Small Business Act.</officialTitle></longTitle>
    <enactingFormula>Be it enacted by the Senate and House of Representatives in Congress assembled,</enactingFormula>
    <section identifier="/us/sComp/117/166/s1">
      <num value="1">SECTION 1. </num>
      <heading>SHORT TITLE.</heading>
      <content>This Act may be cited as the "Harmonization Act".</content>
    </section>
    <section identifier="/us/sComp/117/166/s2">
      <num value="2">SEC. 2. </num>
      <heading>FRAUD ENFORCEMENT HARMONIZATION.</heading>
      <content>Section 7(a)(36) is amended by adding the following new subparagraph:
        <subsection identifier="/us/sComp/117/166/s2/a">
          <num value="a">(a) </num>
          <heading>Paycheck Protection Program.—</heading>
          <content>Text of the new subparagraph as amended.</content>
        </subsection>
      .</content>
    </section>
  </main>
</statuteCompilation>`

// TestParseStatuteCompilation 元数据照录、顶层 section 成条、嵌套 subsection
// 并入外层 content 不重复成条（零重复纪律）。
func TestParseStatuteCompilation(t *testing.T) {
	act, err := ParseStatuteCompilation([]byte(compsFixture))
	if err != nil {
		t.Fatal(err)
	}
	if act.Title != "PPP and Bank Fraud Enforcement Harmonization Act of 2022" {
		t.Errorf("dc:title 应照录: %q", act.Title)
	}
	if act.CitableAs != "Public Law 117–166" || act.Congress != "117" || act.DocNumber != "166" {
		t.Errorf("元数据失真: %+v", act)
	}
	if act.ApprovedDate != "2022-08-05" || act.CurrentThrough != "117–166" || act.FileID != "16988" {
		t.Errorf("日期/截至/fileId 失真: %+v", act)
	}
	if len(act.ShortTitles) != 2 {
		t.Errorf("containsShortTitle 应全量照录: %+v", act.ShortTitles)
	}
	if act.OfficialTitle != "To amend the Small Business Act." {
		t.Errorf("长标题失真: %q", act.OfficialTitle)
	}
	if len(act.Sections) != 2 {
		t.Fatalf("顶层 section 应恰 2 条（嵌套不重复成条），实际 %d: %+v", len(act.Sections), act.Sections)
	}
	if act.Sections[0].No != "SECTION 1." {
		t.Errorf("条号应取 num 原文: %q", act.Sections[0].No)
	}
	if !strings.Contains(act.Sections[0].Content, "Harmonization Act") {
		t.Errorf("section 1 正文缺失: %q", act.Sections[0].Content)
	}
	// 嵌套 subsection 的编号与正文应并入 section 2 的 content（不造第三条）。
	c2 := act.Sections[1].Content
	if !strings.Contains(c2, "(a)") || !strings.Contains(c2, "Text of the new subparagraph") {
		t.Errorf("嵌套内容应全文并入外层: %q", c2)
	}
	if !strings.Contains(COMPSMD(act), "Public Law 117–166") {
		t.Error("md 应含引注")
	}
}

// TestParseStatuteCompilationFailClosed 根元素不符 / 零 section / 缺 meta 各自
// 如实失败，绝不产出「看起来成功」的空解析。
func TestParseStatuteCompilationFailClosed(t *testing.T) {
	if _, err := ParseStatuteCompilation([]byte(`<?xml version="1.0"?><uslm><body/></uslm>`)); err == nil ||
		!strings.Contains(err.Error(), "statuteCompilation") {
		t.Errorf("根元素不符必须报错: %v", err)
	}
	if _, err := ParseStatuteCompilation([]byte(`<?xml version="1.0"?><statuteCompilation><meta><dc:title>T</dc:title></meta></statuteCompilation>`)); err == nil {
		t.Error("缺 main 必须报错")
	}
	if _, err := ParseStatuteCompilation([]byte(compsFixture)); err != nil {
		t.Fatal(err)
	}
	// 只有 preface 没有 section：零条文即失败。
	cut := strings.Index(compsFixture, "<section")
	noSections := compsFixture[:cut] + compsFixture[strings.LastIndex(compsFixture, "</main>"):]
	if _, err := ParseStatuteCompilation([]byte(noSections)); err == nil ||
		!strings.Contains(err.Error(), "section") {
		t.Errorf("零 section 必须报错: %v", err)
	}
}

// compsPassthroughFixture 无编号节构透传形态夹具（实核 2026-12-31 拨款案
// 缩样）：undesignated 导文 section + 两个 compsdtd 透传 foreign 块 + 一个
// 无题透传块（重号「（续 N）」不在此列，另测）。approvedDate 合法。
const compsPassthroughFixture = `<?xml version="1.0" encoding="UTF-8"?>
<statuteCompilation xmlns="http://schemas.gpo.gov/xml/uslm">
  <meta><dc:title>DHS Appropriations Test</dc:title><docNumber>4</docNumber>
    <congress>114</congress><approvedDate>2015-03-04</approvedDate>
    <property role="fileId">11570</property></meta>
  <main>
    <longTitle><officialTitle>Test appropriations.</officialTitle></longTitle>
    <enactingFormula>Be it enacted.</enactingFormula>
    <section class="inline" role="undesignated-level"><content>That the following sums are appropriated, namely:</content></section>
    <foreign role="passthroughContent">
      <compsdtd:account xmlns:compsdtd="http://schemas.gpo.gov/xml/comps-dtd">
        <compsdtd:header>OFFICE OF TEST</compsdtd:header>
        <compsdtd:text>For necessary expenses, $100.</compsdtd:text>
      </compsdtd:account>
    </foreign>
    <foreign role="passthroughContent">
      <compsdtd:account xmlns:compsdtd="http://schemas.gpo.gov/xml/comps-dtd">
        <compsdtd:header>RESEARCH ACCOUNTS</compsdtd:header>
        <compsdtd:text>For research, $200.</compsdtd:text>
      </compsdtd:account>
    </foreign>
  </main>
</statuteCompilation>`

// TestParseStatuteCompilationPassthrough 无编号节构走透传兜底：导文块
// 无题显式打标「透传块 1」，两账号块条号=标题照录，全文照录；零编号
// section 不再是失败。
func TestParseStatuteCompilationPassthrough(t *testing.T) {
	act, err := ParseStatuteCompilation([]byte(compsPassthroughFixture))
	if err != nil {
		t.Fatal(err)
	}
	if !act.Passthrough || len(act.Sections) != 3 {
		t.Fatalf("透传块数失真: passthrough=%v n=%d", act.Passthrough, len(act.Sections))
	}
	if act.Sections[0].No != "透传块 1" {
		t.Errorf("无题导文块应显式打标: %+v", act.Sections[0])
	}
	if act.Sections[1].No != "OFFICE OF TEST" || !strings.Contains(act.Sections[1].Content, "$100") {
		t.Errorf("账号块条号/正文失真: %+v", act.Sections[1])
	}
	if act.Sections[2].No != "RESEARCH ACCOUNTS" {
		t.Errorf("第二账号块条号失真: %+v", act.Sections[2])
	}
}

// TestParseStatuteCompilationPassthroughDupNo 透传块重号标题以「（续 N）」
// 显式打标，不撞条号。
func TestParseStatuteCompilationPassthroughDupNo(t *testing.T) {
	dup := strings.Replace(compsPassthroughFixture,
		"<compsdtd:header>RESEARCH ACCOUNTS</compsdtd:header>",
		"<compsdtd:header>OFFICE OF TEST</compsdtd:header>", 1)
	act, err := ParseStatuteCompilation([]byte(dup))
	if err != nil {
		t.Fatal(err)
	}
	if len(act.Sections) != 3 || act.Sections[2].No != "OFFICE OF TEST（续 2）" {
		t.Fatalf("重号打标失真: %+v", act.Sections)
	}
}

// TestParseStatuteCompilationAltDate 替代制定日：approvedDate 不合法（"--"）
// 且包内脚注点名本法（dc:title 大小写不敏感同名）一致 → 取脚注照录日；
// 脚注不点名本法则不取（不猜）。
func TestParseStatuteCompilationAltDate(t *testing.T) {
	footnote := `<editorialNote><p>So in law. The reference to "this Act" means the DHS Appropriations Test, which was enacted March 4, 2015.</p></editorialNote>`
	withNote := strings.Replace(compsPassthroughFixture,
		"<approvedDate>2015-03-04</approvedDate>", "<approvedDate>--</approvedDate>", 1)
	withNote = strings.Replace(withNote, "</main>", footnote+"</main>", 1)
	act, err := ParseStatuteCompilation([]byte(withNote))
	if err != nil {
		t.Fatal(err)
	}
	if act.AltApprovedDate != "2015-03-04" || !strings.Contains(act.AltDateSource, "which was enacted March 4, 2015") {
		t.Fatalf("替代制定日未取: %+v", act)
	}
	// 脚注点名别法 → 不取。
	other := strings.Replace(withNote, "means the DHS Appropriations Test,", "means the Other Act,", 1)
	act2, err := ParseStatuteCompilation([]byte(other))
	if err != nil {
		t.Fatal(err)
	}
	if act2.AltApprovedDate != "" {
		t.Fatalf("点名别法不得取: %+v", act2)
	}
	// 日期不唯一 → 不取。
	ambig := strings.Replace(withNote,
		"means the DHS Appropriations Test, which was enacted March 4, 2015.</p>",
		"means the DHS Appropriations Test, which was enacted March 4, 2015.</p><p>means the DHS Appropriations Test, which was enacted March 5, 2015.</p>", 1)
	act3, err := ParseStatuteCompilation([]byte(ambig))
	if err != nil {
		t.Fatal(err)
	}
	if act3.AltApprovedDate != "" {
		t.Fatalf("不唯一不得取: %+v", act3)
	}
}
