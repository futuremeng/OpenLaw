// openlaw-vn 越南国家法规库通道（vbpl.vn，越南司法部国家法规库；docs/sources-vn.md §5）。
// 默认离线：本命令不运行则绝不联网。联网绑定用户显式配置的代理出口
// （由用户在运行环境设 HTTPS_PROXY 等，Go 默认传输层经 ProxyFromEnvironment 走该出口；
// 程序自身不探测网络、不自动重试绕过）。
// 两种模式：
//   - 采集（-harvest <scope>）：按 sitemap 切片抓留证（联网动作：robots 前置
//     fail-closed、≥2s 限速；partial 报告如实保留已采条目，可重跑续采）；
//   - 解析入库（-ingest）：只解析已留证文件入库（全程离线绝不抓取；法域 VN、
//     层级按来源 docType.code 归类、一律 pending），日期/类型/条目缺失逐条
//     如实转人工（ingest.RunVNIngest）。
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
		harvest    = flag.String("harvest", "central", "采集模式（联网）：<scope> = central|local|all|片号（默认 central）")
		maxN       = flag.Int("max", 0, "最多处理条数（0 = 全部）")
		interval   = flag.Duration("interval", 2*time.Second, "请求间隔（礼貌限速，不得低于 2s）")
		ingestMode = flag.Bool("ingest", false, "解析入库：只解析已留证文件（离线；-dry-run 只计数）")
		dryRun     = flag.Bool("dry-run", false, "入库模式：只解析计数不入库")
		asJSON     = flag.Bool("json", false, "以 JSON 输出结果")
	)
	flag.Parse()
	// 区分“显式给了 -harvest”与“仅默认值”：未显式给且未 -ingest 时只报用法，不默默联网。
	hyHarvest := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "harvest" {
			hyHarvest = true
		}
	})

	if !hyHarvest && !*ingestMode {
		fmt.Println("openlaw-vn：越南国家法规库（vbpl.vn）采集与解析入库通道（默认离线）。")
		fmt.Println("  -harvest[=<scope>] 采集留证 → incoming/vn/（联网动作：central|local|all|片号，默认 central）")
		fmt.Println("  -ingest            解析留证入库（离线；层级按来源 docType 归类；fail-closed 转人工；-dry-run 只计数）")
		fmt.Println("提示：联网模式：robots 前置 fail-closed、≥2s 限速；绑定用户显式配置的代理（HTTPS_PROXY），出口不通时如实报错。")
		fmt.Println("-ingest 纯离线：不发起任何网络请求。")
		return
	}
	if hyHarvest && *ingestMode {
		fatal(fmt.Errorf("-harvest 与 -ingest 请分步跑（先采集留证，再离线入库）"))
	}
	// 采集范围：未显式给片号则按默认 central。
	scope := *harvest
	if scope == "" {
		scope = "central"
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

	if !*ingestMode {
		fmt.Println("联网模式：robots 前置 fail-closed、≥2s 限速；中断时已获取部分如实保留，可重跑续采。")
		rep, err := ingest.RunVNHarvest(ctx, *dataDir, db,
			ingest.VNHarvestOptions{Scope: scope, Limit: *maxN, Interval: *interval})
		if *asJSON && rep != nil {
			printJSON(rep)
		}
		if rep != nil {
			fmt.Printf("站点 %s：sitemap 切片 %d，URL 共 %d，已存复用 %d，新采 %d，旧库死链 %d，失败 %d\n",
				rep.Base, rep.SitemapSlices, rep.URLsTotal, rep.AlreadyStored, rep.Downloaded, rep.DeadLegacy, len(rep.Failed))
			printItems("旧库死链（不采，待人工复核）", rep.DeadLegacyItems)
			printItems("失败", rep.Failed)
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

	rep, err := ingest.RunVNIngest(*dataDir, db, ingest.VNIngestOptions{DryRun: *dryRun, Limit: *maxN})
	if err != nil {
		fatal(err)
	}
	if *asJSON {
		printJSON(rep)
	} else {
		fmt.Printf("页 %d：入库 %d 条，条文 %d，整篇全文 %d：%s\n",
			rep.Pages, rep.Imported, rep.Articles, rep.WholeText, countLine(rep.Counts))
		printItems("无日期跳过", rep.SkippedNoDate)
		printItems("未知类型", rep.UnknownTypes)
		printItems("冲突", rep.Conflicts)
		printItems("失败", rep.Failed)
		printItems("空正文", rep.Empty)
		if len(rep.SkippedNoDate)+len(rep.UnknownTypes)+len(rep.Conflicts)+len(rep.Failed) > 0 {
			fmt.Println("说明：层级/日期不符或类型名单外的条目未入库（fail-closed，转人工，见 docs/sources-vn.md §5）；入库条目一律待复核。")
		}
		if *dryRun {
			fmt.Println("说明：dry-run 未写库。")
		}
	}
	if len(rep.Failed) > 0 {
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

// printItems 每类清单的人类输出：超过 20 条截断并指路 JSON 全量报告。
func printItems(label string, items []ingest.VNItem) {
	shown := 0
	for _, it := range items {
		if shown == 20 {
			fmt.Printf("  %s：其余 %d 条见 JSON 报告\n", label, len(items)-20)
			return
		}
		fmt.Printf("  %s %s：%s\n", label, it.ID, it.Reason)
		shown++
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
	fmt.Fprintln(os.Stderr, "openlaw-vn:", err)
	os.Exit(1)
}
