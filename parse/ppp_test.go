package parse

import (
	"strings"
	"testing"
)

// pppTestBook 实核形态夹具（2026-12-31，2009 book1 缩样）：书前冠 + 三份
// item-head 文书——① 正常（head/date/para 齐）；② head 与 date 之间隔
// PRTPAGE 页码标记；③ 附录类（无 item-date，如实 no_date）。另含内联
// <A> 标记与表格内段落（照录不筛）。
const pppTestBook = `<?xml version="1.0" encoding="UTF-8"?>
<XML>
<TITLE> </TITLE>
<para>PUBLIC PAPERS OF THE PRESIDENTS</para>
<president>Barack Obama</president>
<para>2009</para>
<bookinfo>BOOK I--JANUARY 20 TO JUNE 30, 2009</bookinfo>
<titlehd1> Foreword</titlehd1>
<para> I was sworn into office.</para>
<PRTPAGE P="3"/><item-head> Inaugural<A ID="marker-1000017"/> Address</item-head>
<item-date> January 20, 2009</item-date>
<para> My fellow citizens, I stand here today.</para>
<para2> Second paragraph here.</para2>
<PRTPAGE P="398"/><item-head> Statement on the Budget</item-head>
<item-date> April 2, 2009</item-date>
<para> Tonight the House took another step.</para>
<TABLE><ROW><CELL><para> Table cell paragraph.</para></CELL></ROW></TABLE>
<item-head> Appendix item without date</item-head>
<para> Appendix body text.</para>
</XML>`

func TestParsePPPBook(t *testing.T) {
	bk, err := ParsePPPBook("PPP-2009-book1.xml", []byte(pppTestBook))
	if err != nil {
		t.Fatal(err)
	}
	if len(bk.Docs) != 3 {
		t.Fatalf("文书数失真: %d", len(bk.Docs))
	}
	d1 := bk.Docs[0]
	if d1.Head != "Inaugural Address" || d1.DateText != "January 20, 2009" || d1.Date != "2009-01-20" {
		t.Fatalf("首份文书字段失真: %+v", d1)
	}
	if !strings.Contains(d1.Body, "My fellow citizens") || !strings.Contains(d1.Body, "Second paragraph here") {
		t.Fatalf("正文段落未收齐: %q", d1.Body)
	}
	d2 := bk.Docs[1]
	if d2.Date != "2009-04-02" { // PRTPAGE 隔在 head 与 date 之间仍可解
		t.Fatalf("跨页码标记日期未解: %+v", d2)
	}
	if !strings.Contains(d2.Body, "Table cell paragraph") {
		t.Fatalf("表格内段落未照录: %q", d2.Body)
	}
	d3 := bk.Docs[2]
	if d3.DateText != "" || d3.Date != "" || d3.Head != "Appendix item without date" {
		t.Fatalf("无日期文书应如实留空: %+v", d3)
	}
	// 书前冠（Foreword）不成文书。
	for _, d := range bk.Docs {
		if strings.Contains(d.Head, "Foreword") {
			t.Fatal("书前冠不得成文书")
		}
	}
}

func TestParsePPPBookBadRoot(t *testing.T) {
	if _, err := ParsePPPBook("x.xml", []byte(`<FEDREG><VOL>1</VOL></FEDREG>`)); err == nil {
		t.Fatal("根元素不是 XML 应 fail-closed")
	}
}

func TestPPPBookSlicesGuard(t *testing.T) {
	sl, err := PPPBookSlices([]byte(pppTestBook))
	if err != nil {
		t.Fatal(err)
	}
	bk, err := ParsePPPBook("PPP-2009-book1.xml", []byte(pppTestBook))
	if err != nil {
		t.Fatal(err)
	}
	if len(sl) != len(bk.Docs) {
		t.Fatalf("切片数与解析数不等: %d/%d", len(sl), len(bk.Docs))
	}
	for i, s := range sl {
		if !strings.Contains(string(s), bk.Docs[i].Head[:8]) {
			t.Fatalf("第 %d 切片错位", i)
		}
	}
}
