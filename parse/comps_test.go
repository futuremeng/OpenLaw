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
