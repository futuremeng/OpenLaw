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
//   - 全文入库（-ingest）：本阶段未开通——解析入库是写路径高风险变更，另行实施
//     并带真实链路测试，此处如实拒绝，不产出假成功。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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
		ingestMode = flag.String("ingest", "", "全文入库（本阶段未开通，任何取值都如实拒绝）")
	)
	flag.Parse()

	if *ingestMode != "" {
		fatal(fmt.Errorf("TW 全文解析入库未开通（docs/sources-tw.md §5：解析器与人工闸口另行实施）；" +
			"本命令只做清单与详情页留证，不产出条目入库"))
	}
	if !*sitemap && !*fetch {
		fmt.Println("openlaw-tw：全国法规数据库（law.moj.gov.tw）清单与详情留证通道（默认离线）。")
		fmt.Println("  -sitemap          拉取清单 → incoming/tw_sitemap.xml 留证")
		fmt.Println("  -fetch            按留证清单或 -manifest 抓详情页 → incoming/tw/ 留证")
		fmt.Println("  -ingest <路径>    全文入库未开通（另行实施，见 docs/sources-tw.md）")
		fmt.Println("提示：出口绑定用户显式配置的代理（HTTPS_PROXY）；未配置或出口不通时如实报错。")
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
				fmt.Println("说明：详情留证完成；全文入库未开通（见 docs/sources-tw.md §5）。")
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

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "openlaw-tw:", err)
	os.Exit(1)
}
