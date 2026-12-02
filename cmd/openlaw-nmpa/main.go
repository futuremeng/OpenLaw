// openlaw-nmpa 国家药监局 nmpa.gov.cn 通道（docs/sources-nmpa.md §4 拍板：
// 全生命周期——已废止也收、征求意见也收、政策解读也收；datasearch 数据服务库不采）。
//
// 站点 robots.txt 实返 403（WAF）→ 程序化抓取 fail-closed 不可行，本 CLI 只编排
// BrowserOS 真实浏览器浏览（browser.RunNMPAListAgent / RunNMPAHarvest，govlist 先例，
// ≥2s/页限速）与离线入库（ingest.RunNMPAIngest，桌面端后续共用同一 runner）。
// 默认离线：端点未配置直接报错并给指引，绝不降级到其他抓取方式。
//
// 阶段（可分开跑，跨会话续接）：
//
//	-list=zhqyj [-max-pages 1 -start-page 2]   栏目清单浏览 → incoming/nmpa/<栏目>/list.json
//	-harvest=zhqyj [-limit 20]                 详情页真实浏览留证 → incoming/nmpa/<栏目>/<slug>.html.gz
//	-ingest [-section zhqyj] [-dry-run]        离线解析入库（一律 pending，人工闸口）
//	-section/list/harvest 取 all = 八栏目顺序全跑。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/futuremeng/OpenLaw/browser"
	"github.com/futuremeng/OpenLaw/ingest"
	"github.com/futuremeng/OpenLaw/store"
)

func main() {
	var (
		dataDir   = flag.String("data", "data", "数据目录（留证 incoming/nmpa/）")
		endpoint  = flag.String("endpoint", os.Getenv("OPENLAW_BROWSEROS_ENDPOINT"), "BrowserOS neo MCP 端点（默认读环境变量 OPENLAW_BROWSEROS_ENDPOINT）")
		list      = flag.String("list", "", "栏目清单浏览：栏目码或 all（xzhgfxwj|gzwjyp|gzwjylqx|gzwjhzhp|gzwjzh|ggtg|zhcjd|zhqyj）")
		harvest   = flag.String("harvest", "", "详情留证浏览：栏目码或 all")
		section   = flag.String("section", "", "入库栏目过滤（空/all = 全部已留证栏目）")
		ingestOn  = flag.Bool("ingest", false, "离线解析入库（绝不联网；一律待复核）")
		maxPages  = flag.Int("max-pages", 200, "清单浏览单会话翻页上限（硬上限 2000）")
		startPage = flag.Int("start-page", 1, "清单起始页（跨会话续接）")
		delay     = flag.Duration("delay", 2500*time.Millisecond, "页间隔（礼貌限速，下限 2s）")
		interval  = flag.Duration("interval", 2500*time.Millisecond, "详情篇间隔（下限 2s）")
		limit     = flag.Int("limit", 0, "清单/入库只处理前 N 件（0 = 不限）")
		dryRun    = flag.Bool("dry-run", false, "入库试跑：解析统计，不写库")
	)
	flag.Parse()

	network := *list != "" || *harvest != ""
	if network {
		b := browser.NewBrowserOS(*endpoint)
		if !b.Enabled() {
			fatal(fmt.Errorf("%s", browser.Guidance))
		}
	}
	if *list != "" {
		ctx := context.Background()
		for _, code := range expandSections(*list) {
			rep, err := browser.RunNMPAListAgent(ctx, browser.NewBrowserOS(*endpoint), code,
				browser.NMPAListOptions{MaxPages: *maxPages, Delay: *delay, StartPage: *startPage},
				browser.DefaultNMPAListOutPath(*dataDir, code), func(pages, entries int) {
					fmt.Printf("  [%s] 页 %d 条 %d\n", code, pages, entries)
				})
			if err != nil {
				fatal(fmt.Errorf("栏目 %s 清单浏览失败（已采条目已如实落盘 %s）: %w", code, rep.OutPath, err))
			}
			fmt.Printf("栏目 %s 清单: 页 %d 条 %d 停止原因 %s → %s\n",
				code, rep.Pages, len(rep.Entries), rep.StoppedAt, rep.OutPath)
			if *limit > 0 && len(rep.Entries) >= *limit {
				break
			}
		}
	}
	if *harvest != "" {
		ctx := context.Background()
		for _, code := range expandSections(*harvest) {
			rep, err := browser.RunNMPAHarvest(ctx, browser.NewBrowserOS(*endpoint), *dataDir, code,
				browser.NMPAHarvestOptions{Limit: *limit, Interval: *interval}, func(done, total int) {
					fmt.Printf("  [%s] 详情 %d/%d\n", code, done, total)
				})
			if rep.ReportPath != "" {
				fmt.Printf("栏目 %s 留证报告: %s\n", code, rep.ReportPath)
			}
			if err != nil {
				fatal(fmt.Errorf("栏目 %s 详情留证失败（已采 %d 件如实保留，可重跑续采）: %w", code, rep.Fetched, err))
			}
			body, _ := json.Marshal(rep)
			fmt.Printf("栏目 %s 详情留证: 新采 %d 复用跳过 %d partial=%v 失败 %d\n%s\n",
				code, rep.Fetched, rep.Skipped, rep.Partial, len(rep.Failed), body)
		}
	}
	if *ingestOn {
		db, err := store.Open(filepath.Join(*dataDir, "db", "openlaw.db"))
		if err != nil {
			fatal(err)
		}
		defer db.Close()
		rep, err := ingest.RunNMPAIngest(*dataDir, db, ingest.NMPAIngestOptions{
			Section: *section, Limit: *limit, DryRun: *dryRun,
		})
		if rep != nil {
			body, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(body))
			fmt.Printf("台账恒等式: files=%d = 入库 %d + 跳过 %d + 失败 %d + 试跑 %d\n",
				rep.Files, rep.Imported, rep.Skipped, rep.Failed, rep.Counts["dry_run"])
		}
		if err != nil {
			fatal(err)
		}
		if !*dryRun {
			fmt.Println("说明：层级/日期缺失或未知栏目的条目未入库（fail-closed 转人工，见 docs/sources-nmpa.md §4/§5）；入库条目一律待复核。")
		}
	}
	if !network && !*ingestOn {
		flag.Usage()
		os.Exit(2)
	}
}

// expandSections 栏目码展开（all = NMPASections 固定顺序；未知码原样透传交 runner 报错）。
func expandSections(s string) []string {
	if s != "all" {
		return []string{s}
	}
	var out []string
	for _, sec := range browser.NMPASections {
		out = append(out, sec.Code)
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
