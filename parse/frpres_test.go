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

// ---- 节级拆分测试（P3 第二件）----

// frEoFixtureFromXML 从日报形态解析出指定 EO（走真实解析链，非手造 Blocks）。
func frEoFixtureFromXML(t *testing.T, xml string, number string) *FRExecutiveOrder {
	t.Helper()
	set, err := ExtractFRResDocs([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	for i := range set.EOs {
		if set.EOs[i].Number == number {
			return &set.EOs[i]
		}
	}
	t.Fatalf("夹具中无 EO %s", number)
	return nil
}

const frEOSplitFixture = `<?xml version="1.0" encoding="UTF-8"?>
<FEDREG>
  <PRESDOCS><PRESDOCU>
    <EXECORD>
      <EXECORDR>Executive Order 14335 of August 14, 2025</EXECORDR>
      <HD SOURCE="HED">Restoring American Space Leadership</HD>
      <FP>By the authority vested in me, it is hereby ordered:</FP>
      <FP><E T="04">Section 1</E>. <E T="03">Purpose.</E> In 1969 the United States landed on the moon.</FP>
      <FP>(a) Subsection text of section one.</FP>
      <FP><E T="04">Sec. 2</E>. <E T="03">Policy.</E> It is the policy of the United States.</FP>
      <FP>Section 1 of this order may be cited freely herein.</FP>
      <FP><E T="04">Sec. 3</E>. <E T="03">General Provisions.</E> Nothing herein shall be construed.</FP>
    </EXECORD>
    <EXECORD>
      <EXECORDR>Executive Order 13526 of December 29, 2009</EXECORDR>
      <HD SOURCE="HED">Classified National Security Information</HD>
      <FP>Section 1.1. Classification Standards. (a) Information may be classified.</FP>
      <FP><E T="04">Sec. 1.2</E>. Classification Levels. (a) Information may be classified top secret.</FP>
      <FP><E T="04">Sec. 2.1</E>. Use of Derivative Classification. (a) Persons who derive.</FP>
    </EXECORD>
    <EXECORD>
      <EXECORDR>Executive Order 13286 of March 20, 2003</EXECORDR>
      <HD SOURCE="HED">Delegation of Responsibilities</HD>
      <FP>Sec. 1. Delegation. Authority delegated.</FP>
      <FP>Sec. 2. Second section.</FP>
      <FP>Section 1.4 of Executive Order 12958, as amended, is further amended.</FP>
    </EXECORD>
    <EXECORD>
      <EXECORDR>Executive Order 13167 of September 15, 2000</EXECORDR>
      <HD SOURCE="HED">Amendment to Executive Order 13147</HD>
      <FP>Executive Order 13147 is amended by adding at the end the following.</FP>
    </EXECORD>
  </PRESDOCU></PRESDOCS>
</FEDREG>`

// TestSplitFREOSectionsNormal 常规拆分：序言归 Preamble、三节按标记切、
// 节号条文与恒等自检全部成立。
func TestSplitFREOSectionsNormal(t *testing.T) {
	eo := frEoFixtureFromXML(t, frEOSplitFixture, "14335")
	sp, ok := SplitFREOSections(eo)
	if !ok {
		t.Fatal("应可拆")
	}
	// 恒等绝对纪律：首标记前的全部块（含文档标题 heading 块）归 Preamble，
	// 拼接才能逐字节还原 Body()。
	if len(sp.Preamble) != 2 || !strings.Contains(sp.Preamble[0], "Space Leadership") ||
		!strings.Contains(sp.Preamble[1], "hereby ordered") {
		t.Errorf("序言段应含标题块+权威段且按原文顺序: %+v", sp.Preamble)
	}
	if len(sp.Sections) != 3 {
		t.Fatalf("应拆 3 节，实际 %d", len(sp.Sections))
	}
	want := []struct {
		no   string
		num  string
		need string
	}{
		{"SEC. 1.", "1", "Subsection text of section one."},
		{"SEC. 2.", "2", "It is the policy of the United States."},
		{"SEC. 3.", "3", "Nothing herein shall be construed."},
	}
	for i, w := range want {
		if sp.Sections[i].EOSectionNo() != w.no || sp.Sections[i].Number != w.num {
			t.Errorf("第 %d 节条号/节号失真: %+v", i, sp.Sections[i])
		}
		if !strings.Contains(sp.Sections[i].Text, w.need) {
			t.Errorf("第 %d 节缺正文 %q: %q", i, w.need, sp.Sections[i].Text)
		}
	}
	// 段内引用（"Section 1 of this order"）不得被切成节
	if strings.Contains(sp.Sections[1].Text, "") && !strings.Contains(sp.Sections[1].Text, "cited freely") {
		t.Errorf("第 2 节应含引用段原文（引用不切割）: %q", sp.Sections[1].Text)
	}
	if !sp.VerifyIdentity(eo) {
		t.Error("恒等自检失败：拼接不能还原 Body()")
	}
}

// TestSplitFREOSectionsDecimal 小数节号（13526 形态）可拆且序保持。
func TestSplitFREOSectionsDecimal(t *testing.T) {
	eo := frEoFixtureFromXML(t, frEOSplitFixture, "13526")
	sp, ok := SplitFREOSections(eo)
	if !ok {
		t.Fatal("小数节号应可拆")
	}
	if len(sp.Sections) != 3 || sp.Sections[0].EOSectionNo() != "SEC. 1.1." ||
		sp.Sections[1].EOSectionNo() != "SEC. 1.2." || sp.Sections[2].EOSectionNo() != "SEC. 2.1." {
		t.Fatalf("小数节号拆分失真: %+v", sp.Sections)
	}
	if !sp.VerifyIdentity(eo) {
		t.Error("恒等自检失败")
	}
}

// TestSplitFREOSectionsFailClosed 假阳性（复合节点内引文段 "Section 4(b)"）
// 与零标记令 fail-closed：ok=false，不硬造层级。
func TestSplitFREOSectionsFailClosed(t *testing.T) {
	eo := frEoFixtureFromXML(t, frEOSplitFixture, "13286")
	if _, ok := SplitFREOSections(eo); ok {
		t.Error("引文段假阳性（1→2→1.4 非递增）应被严格递增闸拦下")
	}
	eo2 := frEoFixtureFromXML(t, frEOSplitFixture, "13167")
	if _, ok := SplitFREOSections(eo2); ok {
		t.Error("零标记令应 ok=false")
	}
}

// TestSplitFREOSectionsIdentityReal 恒等自检在真包形态上机器可证：
// 拼接结果与 Body() 逐字节一致（夹具即实包镜像）。
func TestSplitFREOSectionsIdentityReal(t *testing.T) {
	eo := frEoFixtureFromXML(t, frEOSplitFixture, "14335")
	sp, ok := SplitFREOSections(eo)
	if !ok {
		t.Fatal("应可拆")
	}
	var parts []string
	parts = append(parts, sp.Preamble...)
	for _, s := range sp.Sections {
		parts = append(parts, s.Text)
	}
	if strings.Join(parts, "\n\n") != eo.Body() {
		t.Error("恒等：拆分拼接 != 原文 Body()")
	}
}
