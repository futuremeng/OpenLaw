package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadWorksheetHeaderTolerant worksheet 表头用中文列名、带 BOM、夹空行都必须读通；
// 单边缺失（只有引用名）要原样交给库层如实拒绝，而不是本地静默丢弃。
func TestReadWorksheetHeaderTolerant(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ws.csv")
	content := "\ufeff引用名,法规编号,结论依据,确认,复核人\r\n" +
		"〈反外国制裁法〉,l_pbf,官方文本沿用此名,,\r\n" +
		",,,,\r\n" +
		"某某条例,,依上下文判断,,\r\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := readWorksheet(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("空行应跳过，实得 %d 行：%+v", len(rows), rows)
	}
	if rows[0].AliasRaw != "〈反外国制裁法〉" || rows[0].LawID != "l_pbf" || rows[0].Basis != "官方文本沿用此名" {
		t.Fatalf("首行解析不符：%+v", rows[0])
	}
	if rows[1].AliasRaw != "某某条例" || rows[1].LawID != "" {
		t.Fatalf("单边缺失行应原样交给库层拒绝：%+v", rows[1])
	}
}

func TestReadWorksheetMissingColumns(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ws.csv")
	if err := os.WriteFile(path, []byte("名称,编号\nfoo,bar\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readWorksheet(path); err == nil {
		t.Fatal("表头不认识（无引用名/法规编号列）必须报错，不得把无意义行交给库层")
	}
}
