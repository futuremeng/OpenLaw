// openlaw-jp 日本法令数据库通道（e-Gov 法令検索 bulk + API v2；docs/sources-jp.md §5）。
// 默认离线：本命令不运行则绝不联网。联网绑定用户显式配置的代理出口
// （由用户在运行环境设 HTTPS_PROXY 等，Go 默认传输层经 ProxyFromEnvironment 走该出口；
// 程序自身不探测网络、不自动重试绕过）。
// 四种模式：
//   - bulk 模式（-bulk）：现行全量 XML zip 留证 incoming/jp/jp_bulk_all_xml.zip（约 285MB）；
//   - 枚举（-enumerate）：/api/2/laws?limit=1000 逐页留证 incoming/jp/laws_p<N>.json；
//   - 补采（-fetch-missing）：zip 无正文的 revision（废止/失効侧 + 对账差异）逐条
//     law_data XML 留证 incoming/jp/lawdata/（≥2s/条）；
//   - 解析入库（-ingest <law_id|all>）：只解析留证 zip/CSV/枚举页/lawdata 入库
//     （法域 JP、层级两源互证、一律 pending），全程离线绝不抓取；
//     层级/日期/条目缺失逐条如实转人工（ingest.RunJPIngest）。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/ingest"
	"github.com/futuremeng/OpenLaw/store"
)

func main() {
	var (
		dataDir    = flag.String("data", "data", "数据目录")
		bulk       = flag.Bool("bulk", false, "bulk 模式：现行全量 XML zip 留证（联网，约 285MB）")
		enumerate  = flag.Bool("enumerate", false, "枚举模式：/laws 逐页留证 laws_p<N>.json（联网）")
		fetchMiss  = flag.Bool("fetch-missing", false, "补采模式：zip 无正文的 revision 逐条 law_data 留证（联网，≥2s/条）")
		force      = flag.Bool("force", false, "联网模式：忽略留证重新下载")
		limit      = flag.Int("limit", 0, "入库模式：最多处理法数（0 = 全部）")
		timeout    = flag.Duration("timeout", 300*time.Second, "单次请求超时（bulk 包大，可上调）")
		delay      = flag.Duration("delay", 2*time.Second, "请求间隔（礼貌限速，不得低于 2s）")
		asJSON     = flag.Bool("json", false, "以 JSON 输出结果")
		ingestMode = flag.String("ingest", "", "解析入库：<law_id|jp_lawid> 单法；all = 按清单批量（离线只解析留证）")
		dryRun     = flag.Bool("dry-run", false, "入库模式：只解析计数不入库")
	)
	flag.Parse()

	nets := 0
	for _, b := range []bool{*bulk, *enumerate, *fetchMiss} {
		if b {
			nets++
		}
	}
	if nets == 0 && *ingestMode == "" {
		fmt.Println("openlaw-jp：日本法令数据库（e-Gov 法令検索）bulk/枚举/补采与解析入库通道（默认离线）。")
		fmt.Println("  -bulk            现行全量 XML zip 留证 → incoming/jp/（约 285MB，联网）")
		fmt.Println("  -enumerate       /laws 枚举逐页留证 → incoming/jp/laws_p<N>.json（联网）")
		fmt.Println("  -fetch-missing   废止/失効侧与对账差异逐条 law_data 留证（联网，≥2s/条）")
		fmt.Println("  -ingest <id|all> 解析留证入库（离线；层级/日期 fail-closed 转人工；-dry-run 只计数）")
		fmt.Println("提示：联网绑定用户显式配置的代理（HTTPS_PROXY）；未配置或出口不通时如实报错。")
		return
	}
	if nets > 1 {
		fatal(fmt.Errorf("-bulk/-enumerate/-fetch-missing 请分步跑（每步留证独立核验）"))
	}

	if err := os.MkdirAll(filepath.Join(*dataDir, "db"), 0o755); err != nil {
		fatal(err)
	}
	db, err := store.Open(filepath.Join(*dataDir, "db", "openlaw.db"))
	if err != nil {
		fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s := &ingest.JPSource{DataDir: *dataDir, DB: db, Policy: ingest.FetchPolicy{Timeout: *timeout},
		MinInterval: *delay, Force: *force}

	switch {
	case *bulk:
		res, err := s.FetchBulk(ctx)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(res)
		} else {
			fmt.Printf("bulk 包 %s（%d 字节，SHA-256 %s，%s）\n", res.Path, res.Size, res.SHA256, res.Status)
		}
		return
	case *enumerate:
		rep, err := s.FetchLawsPages(ctx)
		if *asJSON && rep != nil {
			printJSON(rep)
		}
		if rep != nil {
			fmt.Printf("枚举 %d/%d 页（total_count %d）：新采 %d，复用 %d，中断未跑 %d\n",
				rep.Pages, (rep.Total+999)/1000, rep.Total, rep.Fetched, rep.FromCache, rep.Cancelled)
		}
		if err != nil {
			fatal(err)
		}
		return
	case *fetchMiss:
		rep, err := s.FetchMissing(ctx)
		if *asJSON && rep != nil {
			printJSON(rep)
		}
		if rep != nil {
			fmt.Printf("补采：待补 %d，新采 %d（%d 字节），复用 %d，失败 %d，中断 %d；未施行版 %d 个不入库（bulk 包已留证，施行日合并后补采，sources-jp.md §6）\n",
				rep.Total, rep.Downloaded, rep.Bytes, rep.FromCache, len(rep.Failed), rep.Cancelled, rep.SkippedFuture)
			shown := 0
			for _, f := range rep.Failed {
				if shown == 10 {
					fmt.Printf("  …其余 %d 条失败见 JSON 报告\n", len(rep.Failed)-10)
					break
				}
				fmt.Printf("  失败 %s：%s\n", f.RevID, f.Reason)
				shown++
			}
			if rep.Partial {
				fmt.Println("说明：partial——失败/中断条目如实保留，已采文件不动，可重跑续采。")
			}
		}
		if err != nil {
			fatal(err)
		}
		if rep != nil && len(rep.Failed) > 0 {
			os.Exit(1)
		}
		return
	}

	opts := ingest.JPIngestOptions{DryRun: *dryRun, Limit: *limit}
	if !strings.EqualFold(*ingestMode, "all") {
		opts.Law = *ingestMode
	}
	rep, err := ingest.RunJPIngest(*dataDir, db, opts)
	if err != nil {
		fatal(err)
	}
	if *asJSON {
		printJSON(rep)
	} else {
		fmt.Printf("目录 %d 法：处理 %d 法，入库 %d 版：%s\n", rep.CatalogTotal, rep.Laws, rep.Imported, countLine(rep.Counts))
		shown := 0
		for _, it := range rep.Items {
			if it.Status == "ok" || it.Status == "dry_run" || it.Status == "skip_dup_db" {
				continue
			}
			if shown == 20 {
				fmt.Println("  …其余非 ok 条目见 JSON 报告")
				break
			}
			fmt.Printf("  %s law %s：%s\n", it.Status, it.LawID, it.Reason)
			shown++
		}
		if rep.Counts["conflict"]+rep.Counts["skip_no_meta"]+rep.Counts["skip_no_date"] > 0 {
			fmt.Println("说明：层级/日期两源不符的条目未入库（fail-closed，转人工，见 docs/sources-jp.md §5）；入库条目一律待复核。")
		}
		if *dryRun {
			fmt.Println("说明：dry-run 未写库。")
		}
	}
	if rep.Counts["failed"] > 0 {
		os.Exit(1)
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fatal(err)
	}
}

// countLine 入库报告计数行（按状态名字典序，确定性输出）。
func countLine(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, counts[k]))
	}
	if len(parts) == 0 {
		return "空报告"
	}
	return strings.Join(parts, "，")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "openlaw-jp:", err)
	os.Exit(1)
}
