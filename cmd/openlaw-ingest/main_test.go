package main

// 薄壳 CLI 的透传契约：参数必须原样落到 ingest.Request 字段（尤其 -whole-text →
// WholeTextMode——xzfg 留证复用靠它把无「第X条」结构的办法按全文即一节入库，
// 错绑会静默退化为报错或误拆）。
import (
	"flag"
	"testing"
)

func TestIngestFlagsPassthrough(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	dir, req := ingestFlags(fs)
	err := fs.Parse([]string{
		"-doc-id", "xzfg_53", "-law-id", "xzfg_6f758f15bee5",
		"-law-name", "国务院关于开展全民义务植树运动的实施办法",
		"-version", "1982-02-27", "-effective", "1982-02-27",
		"-whole-text", "-source-type", "司法部国家行政法规库",
	})
	if err != nil {
		t.Fatal(err)
	}
	if *dir != "data" {
		t.Fatalf("-data 默认值不符：%q", *dir)
	}
	if req.DocID != "xzfg_53" || req.LawID != "xzfg_6f758f15bee5" {
		t.Fatalf("标识透传不符：%+v", req)
	}
	if !req.WholeTextMode {
		t.Fatal("-whole-text 未绑定 WholeTextMode")
	}
	if req.ConfirmStatus != "pending" {
		t.Fatalf("confirm 默认必须 pending（机器不得直接确认）：%q", req.ConfirmStatus)
	}
	if req.SourceType != "司法部国家行政法规库" {
		t.Fatalf("source-type 覆盖未生效：%q", req.SourceType)
	}
}

func TestIngestFlagsDefaults(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	_, req := ingestFlags(fs)
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	if req.SourceType != "本地导入" || req.ConfirmStatus != "pending" || req.WholeTextMode {
		t.Fatalf("默认值不符：%+v", req)
	}
}
