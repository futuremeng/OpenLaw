package parse

import (
	"strings"
	"testing"
)

// frIssueFixture 实核日报形态的镜像（FEDREG 根 + PRESDOCS/EXECORD 两份行政命令，
// 样例 FR-2025-01-24 实包）。
const frIssueFixture = `<?xml version="1.0" encoding="UTF-8"?>
<FEDREG>
  <VOL>90</VOL>
  <NO>15</NO>
  <DATE>Friday, January 24, 2025</DATE>
  <PRESDOCS>
    <PRESDOCU>
      <EXECORD>
        <PRES>The President</PRES>
        <EXECORDR>Executive Order 14145 of January 19, 2025</EXECORDR>
        <HD SOURCE="HED">Helping Left-Behind Communities Make a Comeback</HD>
        <FP>By the authority vested in me as President, it is hereby ordered as follows:</FP>
        <FP><E T="04">Section 1</E>. <E T="03">Policy.</E> Whole-of-government approach.</FP>
        <FP SOURCE="FP1">(i) municipalities or other local areas.</FP>
      </EXECORD>
      <EXECORD>
        <EXECORDR>Executive Order 14146 of January 19, 2025</EXECORDR>
        <HD SOURCE="HED">Preserving American Data Centers</HD>
        <P>Section 2 of EO 14145 is revoked.</P>
      </EXECORD>
    </PRESDOCU>
  </PRESDOCS>
</FEDREG>`

// TestExtractFRResDocs 卷期/刊期日与两份 EO 的编号、签署日、标题、正文块
// 按原文顺序抽取；原文字节切片与遍历顺序一致。
func TestExtractFRResDocs(t *testing.T) {
	set, err := ExtractFRResDocs([]byte(frIssueFixture))
	if err != nil {
		t.Fatal(err)
	}
	if set.Volume != "90" || set.IssueNo != "15" || set.IssueDate != "2025-01-24" ||
		set.IssueDateText != "Friday, January 24, 2025" {
		t.Errorf("卷期失真: %+v", set)
	}
	if len(set.EOs) != 2 {
		t.Fatalf("应抽出 2 份 EO，实际 %d", len(set.EOs))
	}
	e0 := set.EOs[0]
	if e0.Number != "14145" || e0.SignDate != "2025-01-19" || e0.SignDateText != "January 19, 2025" {
		t.Errorf("EO 编号/签署日失真: %+v", e0)
	}
	if e0.Title != "Helping Left-Behind Communities Make a Comeback" {
		t.Errorf("标题应取首个 HD 原文: %q", e0.Title)
	}
	body := e0.Body()
	for _, want := range []string{"hereby ordered", "Section 1", "Policy.", "(i) municipalities"} {
		if !strings.Contains(body, want) {
			t.Errorf("正文块缺 %q（顺序即原文顺序）: %q", want, body)
		}
	}
	if set.EOs[1].Number != "14146" || set.EOs[1].SignDate != "2025-01-19" {
		t.Errorf("第二份 EO 失真: %+v", set.EOs[1])
	}
	slices, err := ExecutiveOrderSlices([]byte(frIssueFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(slices) != 2 || !strings.Contains(string(slices[0]), "14145") ||
		!strings.Contains(string(slices[1]), "14146") {
		t.Errorf("原文切片应与遍历顺序一致: %d 段", len(slices))
	}
}

// TestExtractFRResDocsZeroEO 多数日子无总统文书：零 EO 是常态，不算失败。
func TestExtractFRResDocsZeroEO(t *testing.T) {
	set, err := ExtractFRResDocs([]byte(strings.Replace(frIssueFixture,
		frIssueFixture[strings.Index(frIssueFixture, "<PRESDOCS>"):strings.Index(frIssueFixture, "</FEDREG>")],
		"", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if len(set.EOs) != 0 {
		t.Errorf("无总统文书的日报应零 EO: %+v", set.EOs)
	}
	// 根元素不符才 fail-closed。
	if _, err := ExtractFRResDocs([]byte(`<?xml version="1.0"?><uslm/>`)); err == nil ||
		!strings.Contains(err.Error(), "FEDREG") {
		t.Errorf("根元素不符必须报错: %v", err)
	}
}

// TestExecutiveOrderSlicesGuard 起止不配平 fail-closed（同 ECFRPartSlices 纪律）。
func TestExecutiveOrderSlicesGuard(t *testing.T) {
	bad := `<FEDREG><PRESDOCS><EXECORD><EXECORDR>Executive Order 1 of January 1, 2000</EXECORDR></PRESDOCS></FEDREG>`
	if _, err := ExecutiveOrderSlices([]byte(bad)); err == nil ||
		!strings.Contains(err.Error(), "数量不等") {
		t.Errorf("起止不配平必须报错: %v", err)
	}
	// 月份名单外的签署日解不出（不猜）。
	set, err := ExtractFRResDocs([]byte(`<?xml version="1.0"?><FEDREG><DATE>Monday, January 6, 2025</DATE>
		<PRESDOCS><PRESDOCU><EXECORD><EXECORDR>Executive Order 99 of Smoctober 2, 2025</EXECORDR></EXECORD></PRESDOCU></PRESDOCS></FEDREG>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(set.EOs) != 1 || set.EOs[0].Number != "99" || set.EOs[0].SignDate != "" {
		t.Errorf("名单外月份应解不出签署日而非乱猜: %+v", set.EOs)
	}
}
