package parse

import "testing"

// 权威清单 27 条标识行（reports/eo-unparsed-27-audit-20261231.json 照录）的
// 分类钉死：4 真 EO 走 FREOIdentNumber，23 份非 EO 走 ClassifyFRPresIdent。
var frAuditIdents = []struct{ ident, kind, number, signDate string }{
	{"Military Order of November 13, 2001", PresDocKindMilitaryOrder, "", "2001-11-13"},
	{"Order of December 10, 2001", PresDocKindUnnumbered, "", "2001-12-10"},
	{"Order of September 17, 2003", PresDocKindUnnumbered, "", "2003-09-17"},
	{"Executive Order 13494 of Economy in Government Contracting", "", "", ""},
	{"Executive Order 13516—Amending Executive Order 13462", "", "", ""},
	{"Executive Order 13523—Half-Day Closing of Executive Departments and Agencies on Thursday, December 24, 2009", "", "", ""},
	{"Proclamation 8485 of March 24, 2010—Greek Independence Day: A National Day of Celebration", PresDocKindProclamation, "8485", "2010-03-24"},
	{"Presidential Determination No. 2010-11 of August 10, 2010—Continuation of U.S. Drug Interdiction", PresDocKindPresDet, "2010-11", "2010-08-10"},
	{"Presidential Determination No. 2010-12 of August 26, 2010—Unexpected Urgent Refugee and Migration Needs", PresDocKindPresDet, "2010-12", "2010-08-26"},
	{"Presidential Determination No. 2010-14 of September 3, 2010—Unexpected Urgent Refugee And Migration Needs", PresDocKindPresDet, "2010-14", "2010-09-03"},
	{"Presidential Determination No. 2010-15 of September 10, 2010—Presidential Determination", PresDocKindPresDet, "2010-15", "2010-09-10"},
	{"Presidential Determination No. 2010-16 of September 15, 2010—Presidential Determination on Dangerous", PresDocKindPresDet, "2010-16", "2010-09-15"},
	{"Proclamation 8770 of December 29, 2012—To Modify Duty-Free Treatment Under the GSP", PresDocKindProclamation, "8770", "2012-12-29"},
	{"Notice of November 21, 2012—Waiver From Rescission of Unobligated Funds", PresDocKindUnnumbered, "", "2012-11-21"},
	{"Presidential Determination No. 2013-8 of April 11, 2013—Drawdown Pursuant to Section 552(c)", PresDocKindPresDet, "2013-8", "2013-04-11"},
	{"Presidential Determination No. 2013-12 of August 9, 2013—Continuation of U.S. Drug Interdiction", PresDocKindPresDet, "2013-12", "2013-08-09"},
	{"Proclamation 9198—United Nations Day, 2014", PresDocKindProclamation, "9198", ""},
	{"Proclamation 9215—National Impaired Driving Prevention Month, 2014", PresDocKindProclamation, "9215", ""},
	{"Proclamation 9216—World AIDS Day, 2014", PresDocKindProclamation, "9216", ""},
	{"Order of February 9, 2016", PresDocKindUnnumbered, "", "2016-02-09"},
	{"Executive Order 13739 September 14, 2016", "", "", ""},
	{"Proclamation 9527—National Historically Black Colleges and Universities Week, 2016", PresDocKindProclamation, "9527", ""},
	{"Order of December 2, 2016", PresDocKindUnnumbered, "", "2016-12-02"},
	{"Order of February 10, 2020", PresDocKindUnnumbered, "", "2020-02-10"},
	{"Order of August 14, 2020", PresDocKindUnnumbered, "", "2020-08-14"},
	{"Decision of October 6, 2025", PresDocKindUnnumbered, "", "2025-10-06"},
	{"Order of January 2, 2026", PresDocKindUnnumbered, "", "2026-01-02"},
}

func TestClassifyFRPresIdent27(t *testing.T) {
	// 恒等基座：27 条＝4 真 EO ＋ 14 有编号非 EO ＋ 9 无编号。
	nEO, nPresDoc, nUnnum := 0, 0, 0
	for _, tc := range frAuditIdents {
		if FREOIdentNumber(tc.ident) != "" {
			nEO++
			continue
		}
		id, ok := ClassifyFRPresIdent(tc.ident)
		if !ok {
			t.Fatalf("%q：分类解不出（应命中四类之一）", tc.ident)
		}
		if id.Kind != tc.kind || id.Number != tc.number || id.SignDate != tc.signDate {
			t.Errorf("%q：得 kind=%q number=%q signDate=%q，应 kind=%q number=%q signDate=%q",
				tc.ident, id.Kind, id.Number, id.SignDate, tc.kind, tc.number, tc.signDate)
		}
		if id.Kind == PresDocKindUnnumbered {
			nUnnum++
		} else {
			nPresDoc++
		}
	}
	if nEO != 4 || nPresDoc != 14 || nUnnum != 9 {
		t.Errorf("分层恒等不闭合：EO=%d 有编号=%d 无编号=%d（应 4/14/9）", nEO, nPresDoc, nUnnum)
	}
}

func TestClassifyFRPresIdentNegative(t *testing.T) {
	// EO 标识行不归本分类器（归 FREOIdentNumber/parseExecord）；类型解不出不猜。
	for _, bad := range []string{
		"Executive Order 14145 of January 19, 2025",
		"Miscellaneous Notice Something Else",
		"",
	} {
		if FREOIdentNumber(bad) == "" {
			if _, ok := ClassifyFRPresIdent(bad); ok {
				t.Errorf("%q：不应命中任何非 EO 类型", bad)
			}
		}
	}
	// 无编号文书的自署首词照录。
	id, ok := ClassifyFRPresIdent("Notice of November 21, 2012—Waiver")
	if !ok || id.Subtype != "Notice" {
		t.Errorf("无编号 Notice 自署首词应照录，得 %+v", id)
	}
}

func frEOFixtureXML(ident string) []byte {
	return []byte(`<FEDREG><VOL>90</VOL><NO>45</NO><DATE>September 14, 2016</DATE>
<PRESDOCS><PRESDOCU><EXECORD>
<EXECORDR>` + ident + `</EXECORDR>
<HD SOURCE="HED">Fixture Title</HD>
<P>Fixture body paragraph one.</P>
<P>Fixture body paragraph two.</P>
</EXECORD></PRESDOCU></PRESDOCS></FEDREG>`)
}

func TestParseExecordIdentRelaxed(t *testing.T) {
	cases := []struct {
		ident    string
		number   string
		signDate string
		variant  bool
	}{
		{"Executive Order 14145 of January 19, 2025", "14145", "2025-01-19", false},
		{"Executive Order 13739 September 14, 2016", "13739", "2016-09-14", true},
		{"Executive Order 13494 of Economy in Government Contracting", "13494", "", true},
		{"Executive Order 13516—Amending Executive Order 13462", "13516", "", true},
		// 尾文日期不误读：December 24, 2009 是休业日非签署日（实核钉住）。
		{"Executive Order 13523—Half-Day Closing of Executive Departments and Agencies on Thursday, December 24, 2009", "13523", "", true},
	}
	for _, tc := range cases {
		set, err := ExtractFRResDocs(frEOFixtureXML(tc.ident))
		if err != nil || len(set.EOs) != 1 {
			t.Fatalf("%q：抽取失败 %v / EOs=%d", tc.ident, err, len(set.EOs))
		}
		eo := set.EOs[0]
		if eo.Number != tc.number || eo.SignDate != tc.signDate || eo.IdentVariant != tc.variant {
			t.Errorf("%q：得 number=%q signDate=%q variant=%v，应 %q/%q/%v",
				tc.ident, eo.Number, eo.SignDate, eo.IdentVariant, tc.number, tc.signDate, tc.variant)
		}
	}
}

func TestFRPresDocRawAndSliceIdent(t *testing.T) {
	slices, err := ExecutiveOrderSlices(frEOFixtureXML("Proclamation 8485 of March 24, 2010—Fixture"))
	if err != nil || len(slices) != 1 {
		t.Fatalf("切片失败: %v / %d", err, len(slices))
	}
	ident := ExecordrIdentText(slices[0])
	if ident != "Proclamation 8485 of March 24, 2010—Fixture" {
		t.Errorf("标识行照录不符：%q", ident)
	}
	ident2, title, blocks, ok := FRPresDocRaw(slices[0])
	if !ok || ident2 != ident || title != "Fixture Title" || len(blocks) != 3 {
		t.Fatalf("FRPresDocRaw 不符：ok=%v ident=%q title=%q blocks=%d", ok, ident2, title, len(blocks))
	}
	// 结构异常 fail-closed：非 EXECORD 根、无标识行。
	if _, _, _, ok := FRPresDocRaw([]byte(`<HD>x</HD>`)); ok {
		t.Error("非 EXECORD 根应 fail-closed")
	}
	if _, _, _, ok := FRPresDocRaw([]byte(`<EXECORD><P>no ident</P></EXECORD>`)); ok {
		t.Error("标识行缺失应 fail-closed")
	}
}
