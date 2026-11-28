// openlaw-group-merge：沿革组归并候选盘点（对标“征求意见稿→正式版→修订版”归并）。
// 按法规名+发文机关聚类，按 publish_date 从新到旧排列，标注版本阶段（version_stage），
// 产出可复核的归并候选报告。默认**只读、试采语义**：不写 SQLite、不改 group_code；
// -apply 当前拒绝执行——归并确认必须走桌面端人工复核面板（审批人+依据，写 review_log），
// CLI 不提供自动写库路径，避免绕过机器不裁决纪律。
//
//	T 的三级来源：-T > 语料标注（meta corpus_release_date）> 语料内最晚版本生效日。
//
//	退出码：0=通过；2=参数/库/IO 错误。
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/store"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(argv []string) int {
	flags := flag.NewFlagSet("openlaw-group-merge", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), usage)
	}
	var (
		dataDir = flags.String("data", "data", "数据目录")
		outPath = flags.String("out", "group_merge_report.csv", "归并候选报告输出路径（CSV）")
		apply   = flags.Bool("apply", false, "写入数据库（当前不支持：归并确认须走桌面端人工复核面板）")
	)
	if err := flags.Parse(argv); err != nil {
		fmt.Fprintln(os.Stderr, "参数错误:", err)
		return 2
	}
	if *apply {
		fmt.Fprintln(os.Stderr, "拒绝：-apply 暂不支持。归并确认须在桌面端人工复核面板完成（审批人+依据，写 review_log），CLI 不提供自动写库路径。")
		return 2
	}

	if err := os.MkdirAll(filepath.Join(*dataDir, "db"), 0o755); err != nil {
		fatal(err)
	}
	db, err := store.Open(filepath.Join(*dataDir, "db", "openlaw.db"))
	if err != nil {
		fatal(err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT l.law_id, l.name, l.short_name, l.issuer, l.publish_date,
		l.group_code, v.version_no, v.version_stage, v.effective_date, v.confirm_status
		FROM law l JOIN law_version v ON v.law_id = l.law_id
		ORDER BY l.name, l.issuer, v.publish_date DESC, v.version_no DESC`)
	if err != nil {
		fatal(fmt.Errorf("查询法规版本失败: %w", err))
	}
	defer rows.Close()

	type ver struct {
		lawID, name, short, issuer, pubDate, groupCode, vno, stage, effDate, confirm string
	}
	type cluster struct {
		key    string
		name   string
		issuer string
		vers   []ver
	}
	cls := map[string]*cluster{}
	var order []string
	for rows.Next() {
		var v ver
		if err := rows.Scan(&v.lawID, &v.name, &v.short, &v.issuer, &v.pubDate,
			&v.groupCode, &v.vno, &v.stage, &v.effDate, &v.confirm); err != nil {
			fatal(fmt.Errorf("读取失败: %w", err))
		}
		key := strings.TrimSpace(v.name) + "||" + strings.TrimSpace(v.issuer)
		c, ok := cls[key]
		if !ok {
			c = &cluster{key: key, name: v.name, issuer: v.issuer}
			cls[key] = c
			order = append(order, key)
		}
		c.vers = append(c.vers, v)
	}
	if err := rows.Err(); err != nil {
		fatal(fmt.Errorf("读取失败: %w", err))
	}

	// 每个簇内按 publish_date 从新到旧；空日期排最后。
	sort.Slice(order, func(i, j int) bool {
		return cls[order[i]].name < cls[order[j]].name
	})
	for _, c := range cls {
		sort.Slice(c.vers, func(a, b int) bool {
			return c.vers[a].pubDate > c.vers[b].pubDate
		})
	}

	f, err := os.Create(*outPath)
	if err != nil {
		fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"沿革组(聚类键)", "法规名", "发文机关", "版本号", "版本阶段", "生效日期", "发布日期", "确认状态", "现有group_code", "建议"})
	if err := w.Error(); err != nil {
		fatal(err)
	}
	total := 0
	mergedClusters := 0
	for _, key := range order {
		c := cls[key]
		if len(c.vers) < 2 {
			continue
		}
		mergedClusters++
		for i, v := range c.vers {
			suggest := "保留"
			if i == 0 {
				suggest = "正式版候选（最新发布）"
			} else if strings.Contains(strings.ToLower(v.stage), "草案") {
				suggest = "草案候选"
			} else if strings.Contains(strings.ToLower(v.stage), "修订") {
				suggest = "修订版候选"
			}
			w.Write([]string{key, c.name, c.issuer, v.vno, v.stage, v.effDate, v.pubDate, v.confirm, v.groupCode, suggest})
			total++
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		fatal(err)
	}
	fmt.Printf("归并候选报告已写入 %s：%d 个疑似同一沿革组，共 %d 个版本候选（dry-run：未改库）\n", *outPath, mergedClusters, total)
	return 0
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "错误:", err)
	os.Exit(2)
}

const usage = `用法：openlaw-group-merge [选项]

  -data  string   数据目录（缺省 data）
  -out   string   归并候选报告输出路径（缺省 group_merge_report.csv）
  -apply          写入数据库（当前不支持；归并确认须走桌面端人工复核面板）

说明：只读盘点，不写库。对同一法规名+发文机关的多个版本按发布时间从新到旧排列，
标注版本阶段，供人工复核决定归并（group_code）与修订点确认。
`
