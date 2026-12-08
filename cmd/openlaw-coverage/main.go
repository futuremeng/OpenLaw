// openlaw-coverage：台账覆盖报表（吸收自 lexifina/global-law 的生成式
// 覆盖台账，决策记录见 docs/upstream-lexifina.md）。
//
// 只读主库生成逐层级台账 coverage.csv（单一事实源）：条目、待复核、
// 已复核确认、驳回、缺公布日期、缺机关、机关数、日期范围，外加台账
// 恒等式核对。docs/sources-*.md 的人读解读以它为准，不再手维数字。
// 默认离线：绝不联网。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/futuremeng/OpenLaw/store"
)

func main() {
	fs := flag.NewFlagSet("openlaw-coverage", flag.ExitOnError)
	dataDir := fs.String("data", "data", "数据目录")
	out := fs.String("out", "", "CSV 输出路径（默认 <数据目录>/reports/coverage.csv）")
	asJSON := fs.Bool("json", false, "以 JSON 输出（stdout）")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: openlaw-coverage [-data 目录] [-out 路径] [-json]")
		fs.PrintDefaults()
	}
	fs.Parse(os.Args[1:])

	db, err := store.OpenReadOnly(filepath.Join(*dataDir, "db", "openlaw.db"))
	if err != nil {
		fatal(fmt.Errorf("打开主库失败: %w", err))
	}
	defer db.Close()

	rows, lawTotal, docOnly, err := CoverageRows(db)
	if err != nil {
		fatal(err)
	}

	outPath := *out
	if outPath == "" {
		outPath = filepath.Join(*dataDir, "reports", "coverage.csv")
	}
	if err := WriteCoverageCSV(outPath, rows); err != nil {
		fatal(err)
	}

	if *asJSON {
		b, err := json.MarshalIndent(map[string]any{
			"law_total": lawTotal, "document_only": docOnly,
			"levels": rows, "csv_path": outPath,
		}, "", " ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
		return
	}

	// 人读表（法言法语）+ 台账恒等式（诚实展示：逐层如实，缺失如实列）。
	fmt.Printf("台账覆盖报表（law 表 %d 条；逐层合计闭合）\n\n", lawTotal)
	fmt.Print(FormatCoverageTable(rows))
	fmt.Printf("\n台账恒等式: 逐层合计 = law 表 = %d；逐层 未关联+待复核+已复核确认+驳回 闭合\n", lawTotal)
	fmt.Printf("另报（不混入合计）: 无条目对应的留证行 %d 件（留证侧孤儿，键式未联所致）\n", docOnly)
	fmt.Printf("CSV 已写: %s（%d 个层级）\n", outPath, len(rows))
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "openlaw-coverage: %v\n", err)
	os.Exit(1)
}
