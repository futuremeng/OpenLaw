// openlaw-ingest：导入 CLI（开发文档 3.5、6.1）。
// 流程：PDF → 哈希 → 溯源 JSON → 解析拆分 → 事务入库 → import_log → 断链检测。
// 任一环节失败整批标记失败并回滚写入。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/futuremeng/OpenLaw/ingest"
	"github.com/futuremeng/OpenLaw/store"
)

// ingestFlags 把 CLI 参数直接绑定到 ingest.Request 字段（薄壳：字段语义唯一出处在
// 库层，CLI 不做二次加工；-whole-text 暴露库层已有的全文即一节模式）。
func ingestFlags(fs *flag.FlagSet) (*string, *ingest.Request) {
	req := &ingest.Request{SourceType: "本地导入", ConfirmStatus: "pending"}
	dataDir := fs.String("data", "data", "数据目录")
	fs.StringVar(&req.DocID, "doc-id", "", "文档唯一标识（必填）")
	fs.StringVar(&req.LawID, "law-id", "", "法规标识（必填）")
	fs.StringVar(&req.LawName, "law-name", "", "法规名称（必填）")
	fs.StringVar(&req.ShortName, "short-name", "", "法规简称")
	fs.StringVar(&req.Issuer, "issuer", "", "制定机关")
	fs.StringVar(&req.EffectLevel, "level", "", "效力等级：法律/行政法规/地方性法规/司法解释等")
	fs.StringVar(&req.VersionNo, "version", "", "版本号，如 2023修正（必填）")
	fs.StringVar(&req.EffectiveDate, "effective", "", "生效日期 YYYY-MM-DD 或 YYYY年M月D日（必填）")
	fs.StringVar(&req.ExpireDate, "expire", "", "失效日期（留空表示未失效，左闭右开）")
	fs.StringVar(&req.SourceURL, "source-url", "", "来源 URL（本地导入可留空）")
	fs.StringVar(&req.SourceType, "source-type", req.SourceType, "来源类型")
	fs.BoolVar(&req.IsGongbao, "gongbao", false, "是否公报文本")
	fs.StringVar(&req.PublishDate, "publish", "", "公布日期")
	fs.StringVar(&req.ConfirmStatus, "confirm", req.ConfirmStatus, "确认状态：confirmed/pending")
	fs.StringVar(&req.PDFPath, "pdf", "", "PDF 路径（必填）")
	fs.StringVar(&req.MDPath, "md", "", "Markdown 正文路径（留空则自动提取 PDF 文本层；扫描件须先 OCR）")
	fs.BoolVar(&req.WholeTextMode, "whole-text", false, "全文即一节：无「第X条」结构的文档（办法/决定/名单类）以单条 article 承载全文")
	return dataDir, req
}

func main() {
	dataDir, req := ingestFlags(flag.CommandLine)
	flag.Parse()

	if err := os.MkdirAll(filepath.Join(*dataDir, "db"), 0o755); err != nil {
		fatal(err)
	}
	db, err := store.Open(filepath.Join(*dataDir, "db", "openlaw.db"))
	if err != nil {
		fatal(err)
	}
	defer db.Close()

	im := &ingest.Importer{DataDir: *dataDir, DB: db}
	res, err := im.Import(*req)
	if err != nil {
		fatal(err)
	}

	out, _ := json.MarshalIndent(map[string]any{
		"status":       "success",
		"doc_id":       res.DocID,
		"version_id":   res.VersionID,
		"sha256":       res.SHA256,
		"articles":     len(res.ArticleIDs),
		"chain_issues": res.ChainIssues,
	}, "", "  ")
	fmt.Println(string(out))
	if len(res.ChainIssues) > 0 {
		fmt.Fprintln(os.Stderr, "警告：导入成功但溯源链存在断点（如 manifest 尚未生成），请执行 openlaw-check")
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "导入失败:", err)
	os.Exit(1)
}
