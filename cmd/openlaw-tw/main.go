// openlaw-tw 「全国法规数据库」（law.moj.gov.tw）通道（docs/sources-tw.md §4）。
// 默认离线：本命令不运行则绝不联网。通道可用性绑定用户显式配置的代理出口
// （sources-tw.md §7.2——由用户在运行环境设 HTTPS_PROXY 等，Go 默认传输层经
// ProxyFromEnvironment 走该出口；程序自身不探测网络、不自动重试绕过）。
// 三种模式：
//   - 清单模式（-sitemap）：robots 显式 Allow 的清单入口 → incoming/tw_sitemap.xml
//     留证 + import_log 留痕，供发版流水线核对可采范围；
//   - 详情留证模式（-fetch）：按 pcode 清单抓详情页留证 incoming/tw/；清单来源为
//     留证清单文件或 -manifest 文件（每行 pcode 或详情页 URL）；留证已存在即复用
//     （fromCache 续跑，不重复请求）；partial 报告如实保留已采条目；
//   - 全文入库（-ingest <pcode|tw_xxx|all>）：只解析 incoming/tw/ 已留证详情页入库
//     （法域 TW、一律 pending），全程离线绝不抓取；层级按来源页原文 fail-closed
//     映射，映射不出/无日期/错误页逐条如实转人工或失败（ingest.RunTWMojIngest）。
//   - 批量 dump 留证（-fetchapi）：拉取来源站页脚自署的层级/列表批量 dump
//     （§7.6）→ incoming/tw/api/ 留证 + import_log 留痕，幂等复用；
//   - 层级改标（-relabel）：按批量 dump manifest 改 pending 行的 effect_level
//     （离线；-dry-run 只报告；人工落判过的行不动）。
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
		sitemap    = flag.Bool("sitemap", false, "清单模式：拉取清单并留证")
		fetch      = flag.Bool("fetch", false, "详情留证模式：按清单逐条抓详情页留证")
		manifest   = flag.String("manifest", "", "详情留证模式：pcode 清单文件（每行 pcode 或详情页 URL；留空用留证清单）")
		limit      = flag.Int("limit", 0, "详情留证模式：最多处理条数（0 = 全部）")
		timeout    = flag.Duration("timeout", 30*time.Second, "单次请求超时")
		delay      = flag.Duration("delay", 2*time.Second, "请求间隔（礼貌限速，不得低于 2s）")
		asJSON     = flag.Bool("json", false, "以 JSON 输出结果")
		ingestMode = flag.String("ingest", "", "全文入库：<pcode|详情页 URL|tw_xxx> 单条；all = 按清单批量（只解析留证，全程离线不抓取）")
		fetchAPI   = flag.Bool("fetchapi", false, "批量 dump 留证：拉取来源站页脚自署的层级/列表批量 dump（≥2s 限速；§7.6）")
		relabel    = flag.Bool("relabel", false, "层级改标：按批量 dump manifest 改 pending 行的 effect_level（离线；-dry-run 只报告）")
		dryRun     = flag.Bool("dry-run", false, "入库/改标模式：只解析或只报告，不写库")
	)
	flag.Parse()

	if !*sitemap && !*fetch && *ingestMode == "" && !*fetchAPI && !*relabel {
		fmt.Println("openlaw-tw：全国法规数据库（law.moj.gov.tw）清单、详情留证与解析入库通道（默认离线）。")
		fmt.Println("  -sitemap          拉取清单 → incoming/tw_sitemap.xml 留证")
		fmt.Println("  -fetch            按留证清单或 -manifest 抓详情页 → incoming/tw/ 留证")
		fmt.Println("  -ingest <条目|all> 解析留证入库（离线；层级映射不出 fail-closed 转人工；-dry-run 只解析）")
		fmt.Println("  -fetchapi         拉取官方批量 dump（层级 manifest 数据源；联网需代理出口）")
		fmt.Println("  -relabel          按批量 dump manifest 改标 pending 行层级（离线；-dry-run 只报告）")
		fmt.Println("提示：留证联网绑定用户显式配置的代理（HTTPS_PROXY）；未配置或出口不通时如实报错。")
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

	t := &ingest.TWMoj{
		DataDir:     *dataDir,
		DB:          db,
		Policy:      ingest.FetchPolicy{Timeout: *timeout},
		MinInterval: *delay,
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if *sitemap {
		if *fetchAPI || *relabel {
			fatal(fmt.Errorf("-sitemap 与 -fetchapi/-relabel 不混用：各自是独立步骤"))
		}
		sm, err := t.FetchSitemap(ctx)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(sm)
			return
		}
		fmt.Printf("清单 %d 项（pcode 命中 %d 项）\n", sm.Locs, len(sm.Entries))
		fmt.Printf("留证：%s（SHA-256 %s）\n", filepath.Join(*dataDir, sm.RawPath), sm.SHA256)
		shown := sm.Entries
		if len(shown) > 5 {
			shown = shown[:5]
		}
		for _, e := range shown {
			fmt.Printf("   %s  %s\n", e.Pcode, e.URL)
		}
		if len(sm.Entries) > len(shown) {
			fmt.Printf("   …其余 %d 项见留证文件\n", len(sm.Entries)-len(shown))
		}
		fmt.Println("说明：清单已留证可核对；详情留证用 -fetch（默认读该留证清单）。")
		return
	}

	if *ingestMode != "" {
		if *sitemap || *fetch || *fetchAPI || *relabel {
			fatal(fmt.Errorf("-ingest 与 -sitemap/-fetch/-fetchapi/-relabel 不混用：入库是离线解析步骤，留证请单独跑 -sitemap/-fetch/-fetchapi，改标单独跑 -relabel"))
		}
		opts := ingest.TWMojIngestOptions{DryRun: *dryRun, Limit: *limit}
		if strings.EqualFold(*ingestMode, "all") {
			if *manifest != "" {
				pcodes, err := loadPcodes(*dataDir, *manifest)
				if err != nil {
					fatal(err)
				}
				opts.Pcodes = pcodes
			}
		} else {
			opts.Pcode = *ingestMode
		}
		rep, err := ingest.RunTWMojIngest(*dataDir, db, opts)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(rep)
		} else {
			fmt.Printf("共 %d 条：%s\n", rep.Total, countLine(rep.Counts))
			shown := 0
			for _, it := range rep.Items {
				if it.Status == "ok" || it.Status == "ok_inferred" {
					continue
				}
				if shown == 20 {
					fmt.Println("  …其余非 ok 条目见 JSON 报告")
					break
				}
				fmt.Printf("  %s %s：%s\n", it.Status, it.DocID, it.Reason)
				shown++
			}
			if rep.Counts["skip_no_meta"]+rep.Counts["skip_no_date"] > 0 {
				fmt.Println("说明：映射不出层级/缺日期的条目未入库（fail-closed，转人工，见 docs/sources-tw.md §5）；入库条目一律待复核。")
			}
			if *dryRun {
				fmt.Println("说明：dry-run 未写库。")
			}
		}
		if rep.Counts["failed"] > 0 {
			os.Exit(1)
		}
		return
	}

	if *fetchAPI {
		if *sitemap || *fetch || *relabel {
			fatal(fmt.Errorf("-fetchapi 单独模式：与 -sitemap/-fetch/-relabel 不混用"))
		}
		rep, err := t.FetchBulkAPI(ctx)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(rep)
		} else {
			for _, it := range rep.Items {
				fmt.Printf("  %s %s：%s\n", it.Status, it.Name, it.Reason)
			}
			fmt.Printf("共 %d 项：新留证 %d，复用留证 %d，失败 %d\n", len(rep.Items), rep.OK, rep.Cached, rep.Failed)
			fmt.Println("说明：解包 ChLaw.json/ChOrder.json 即层级 manifest，供 -ingest 层级裁决与 -relabel 改标（§7.6）。")
		}
		if rep.Failed > 0 {
			os.Exit(1)
		}
		return
	}

	if *relabel {
		if *sitemap || *fetch || *ingestMode != "" {
			fatal(fmt.Errorf("-relabel 与 -sitemap/-fetch/-ingest 不混用：改标是独立离线步骤"))
		}
		rep, err := ingest.RunTWRelabel(*dataDir, db, ingest.RunTWRelabelOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			printJSON(rep)
		} else {
			fmt.Printf("扫描 TW 行 %d（manifest UpdateDate %s）：不变 %d，改标 %d，manifest 外 %d，层级映射不出 %d，已人工落判 %d，条目编号形态异常 %d\n",
				rep.Scanned, rep.ManifestUpdate, rep.Same, rep.Updated, rep.NotInManifest, rep.UnknownLevel, rep.NotPending, rep.BadID)
			shown := 0
			for _, c := range rep.Changes {
				if shown == 20 {
					fmt.Println("  …其余改标条目见 JSON 报告")
					break
				}
				fmt.Printf("  %s %s：%s → %s\n", c.LawID, c.Name, c.From, c.To)
				shown++
			}
			if *dryRun {
				fmt.Println("说明：dry-run 未写库。")
			} else {
				fmt.Println("说明：改标行逐条 import_log 留痕；重跑幂等（应全部「不变」）。")
			}
		}
		return
	}

	pcodes, err := loadPcodes(*dataDir, *manifest)
	if err != nil {
		fatal(err)
	}
	if *limit > 0 && *limit < len(pcodes) {
		pcodes = pcodes[:*limit]
	}
	rep, err := t.FetchDetails(ctx, pcodes)
	if rep != nil {
		if *asJSON {
			printJSON(rep)
		} else {
			fmt.Printf("共 %d 条：新留证 %d，复用留证 %d，失败 %d，未跑 %d\n",
				rep.Total, rep.Fetched, rep.FromCache, len(rep.Failed), rep.Cancelled)
			for i, f := range rep.Failed {
				if i == 10 {
					fmt.Printf("  …其余 %d 条失败见 JSON 报告\n", len(rep.Failed)-10)
					break
				}
				fmt.Printf("  失败 %s：%s\n", f.Pcode, f.Reason)
			}
			if rep.Partial {
				fmt.Println("说明：partial——已采条目如实保留在 incoming/tw/，失败与未跑逐条列出，续跑用 -fetch 复用留证。")
			} else {
				fmt.Println("说明：详情留证完成；入库用 -ingest all（默认离线只解析留证）。")
			}
		}
	}
	if err != nil {
		fatal(err)
	}
	if rep != nil && rep.Partial {
		os.Exit(1)
	}
}

// loadPcodes 详情模式的 pcode 清单：-manifest 文件（每行 pcode 或 URL，不合形态的行
// 如实报错而非静默丢弃；# 开头为注释），留空则读 incoming/tw_sitemap.xml 留证。
func loadPcodes(dataDir, manifest string) ([]string, error) {
	if manifest != "" {
		raw, err := os.ReadFile(manifest)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		out := []string{}
		for i, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			p := ingest.TWNormPcode(line)
			if p == "" {
				return nil, fmt.Errorf("清单第 %d 行不是 pcode 或详情页 URL: %q", i+1, line)
			}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("清单文件为空：%s", manifest)
		}
		return out, nil
	}
	rawPath := filepath.Join(dataDir, "incoming", "tw_sitemap.xml")
	raw, err := os.ReadFile(rawPath)
	if err != nil {
		return nil, fmt.Errorf("无 -manifest 且留证清单缺失（%s）——先跑 -sitemap，或用 -manifest 指定 pcode 清单", rawPath)
	}
	pcodes := ingest.TWPcodesFromSitemap(raw)
	if len(pcodes) == 0 {
		return nil, fmt.Errorf("留证清单无可用 pcode（%s）——格式或已变更，先重跑 -sitemap", rawPath)
	}
	return pcodes, nil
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
	fmt.Fprintln(os.Stderr, "openlaw-tw:", err)
	os.Exit(1)
}
