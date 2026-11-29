// openlaw-hk 香港法例数据库通道（data.gov.hk DOJ/HKeL bulk；docs/sources-hk.md §5）。
// 默认离线：本命令不运行则绝不联网。联网绑定用户显式配置的代理出口
// （由用户在运行环境设 HTTPS_PROXY 等，Go 默认传输层经 ProxyFromEnvironment 走该出口；
// 程序自身不探测网络、不自动重试绕过）。
// 两种模式：
//   - bulk 模式（-bulk）：现行中文清单留证 incoming/hk/list_c_zh-Hant.json +
//     按清单自署 sha256/大小核验下载四个 bulk zip → incoming/hk/*.zip；留证即复用
//     （-force 忽略留证重下载）；
//   - 解析入库（-ingest <capNo|hk_capX|all>）：只解析留证清单与留证 zip 入库
//     （法域 HK、效力三级照来源原文、一律 pending），全程离线绝不抓取；
//     形态异常/枚举外层级/无日期/zip 条目缺失逐条如实转人工（ingest.RunHKIngest）。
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
		bulk       = flag.Bool("bulk", false, "bulk 模式：拉清单留证并核验下载 bulk zip（联网）")
		force      = flag.Bool("force", false, "bulk 模式：忽略留证重新下载")
		limit      = flag.Int("limit", 0, "入库模式：最多处理条数（0 = 全部）")
		timeout    = flag.Duration("timeout", 600*time.Second, "单次请求超时（bulk 包大，默认 600s）")
		delay      = flag.Duration("delay", 2*time.Second, "请求间隔（礼貌限速，不得低于 2s）")
		asJSON     = flag.Bool("json", false, "以 JSON 输出结果")
		ingestMode = flag.String("ingest", "", "解析入库：<capNo|cap1|hk_cap1> 单条；all = 按清单批量（离线只解析留证）")
		dryRun     = flag.Bool("dry-run", false, "入库模式：只解析计数不入库")
	)
	flag.Parse()

	if !*bulk && *ingestMode == "" {
		fmt.Println("openlaw-hk：香港法例数据库（data.gov.hk DOJ/HKeL）bulk 留证与解析入库通道（默认离线）。")
		fmt.Println("  -bulk             清单留证 + 四个 bulk zip 核验下载 → incoming/hk/（约 950MB，联网）")
		fmt.Println("  -ingest <cap|all> 解析留证入库（离线；三级映射不出 fail-closed 转人工；-dry-run 只计数）")
		fmt.Println("提示：联网绑定用户显式配置的代理（HTTPS_PROXY）；未配置或出口不通时如实报错。")
		return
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

	if *bulk {
		if *ingestMode != "" {
			fatal(fmt.Errorf("-bulk 与 -ingest 不混用：入库是离线解析步骤，留证请单独跑 -bulk"))
		}
		h := &ingest.HKBulk{DataDir: *dataDir, DB: db, Force: *force,
			Policy:      ingest.FetchPolicy{Timeout: *timeout},
			MinInterval: *delay}
		lr, err := h.FetchList(ctx)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(lr)
		} else {
			fmt.Printf("清单 %d 章（UpdatedDateTime %s，%v）\n", lr.Chapters, lr.Updated, lr.CountsByType)
			fmt.Printf("留证：%s（SHA-256 %s）\n", filepath.Join(*dataDir, lr.RawPath), lr.SHA256)
		}
		br, err := h.FetchBulks(ctx)
		if br != nil {
			if *asJSON {
				printJSON(br)
			} else {
				fmt.Printf("bulk 包：共 %d，新下载 %d（%d 字节），复用 %d，失败 %d，未跑 %d\n",
					br.Total, br.Downloaded, br.Bytes, br.FromCache, len(br.Failed), br.Cancelled)
				for i, f := range br.Failed {
					if i == 10 {
						fmt.Printf("  …其余 %d 条失败见 JSON 报告\n", len(br.Failed)-10)
						break
					}
					fmt.Printf("  失败 %s：%s\n", f.Name, f.Reason)
				}
			}
		}
		if err != nil {
			fatal(err)
		}
		if br != nil && len(br.Failed) > 0 {
			os.Exit(1)
		}
		return
	}

	opts := ingest.HKIngestOptions{DryRun: *dryRun, Limit: *limit}
	if !strings.EqualFold(*ingestMode, "all") {
		opts.Cap = *ingestMode
	}
	rep, err := ingest.RunHKIngest(*dataDir, db, opts)
	if err != nil {
		fatal(err)
	}
	if *asJSON {
		printJSON(rep)
	} else {
		fmt.Printf("清单 %s（共 %d 章）：处理 %d 条：%s\n", rep.ListUpdated, rep.Chapters, rep.Total, countLine(rep.Counts))
		shown := 0
		for _, it := range rep.Items {
			if it.Status == "ok_inferred" || it.Status == "dry_run" || it.Status == "skip_dup_db" {
				continue
			}
			if shown == 20 {
				fmt.Println("  …其余非 ok 条目见 JSON 报告")
				break
			}
			fmt.Printf("  %s cap %s：%s\n", it.Status, it.Cap, it.Reason)
			shown++
		}
		if rep.Counts["skip_no_meta"]+rep.Counts["skip_no_date"] > 0 {
			fmt.Println("说明：三级映射不出/缺日期的条目未入库（fail-closed，转人工，见 docs/sources-hk.md §5）；入库条目一律待复核。")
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
	fmt.Fprintln(os.Stderr, "openlaw-hk:", err)
	os.Exit(1)
}
