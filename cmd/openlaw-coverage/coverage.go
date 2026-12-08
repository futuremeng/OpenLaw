// coverage.go 台账覆盖报表的聚合层（cmd/openlaw-coverage）。
//
// 吸收自 lexifina/global-law 的生成式覆盖台账（其 COVERAGE.md 由
// data/coverage.csv 生成、随文档提交再生，docs/upstream-lexifina.md §2）：
// 差额与恒等式不靠手维——本文件从主库既有留痕生成机器可读的
// coverage.csv（单一事实源），人手只写 docs/sources-*.md 的解读。
//
// 默认离线：只读 db/openlaw.db，绝不联网。诚实展示纪律逐层落实：
//
//	条目与留证的关联口径双侧如实——精确键（document.doc_id = law.law_id，
//	NMPA/VN/TW 等新通道）与版本后缀键（document.doc_id 以 law_id 加
//	「_日期」或「_日期_哈希」为前缀，flk 批量/JP 批量通道的既有键式）
//	皆可联；联不上的（govcn 双侧各自键等）计入「未关联」，不伪装。
//	复核状态取该条目最近一份留证（发布日期最新者）的自署状态；未关联
//	条目无复核状态可言，如实单列，不借邻行充数。
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/futuremeng/OpenLaw/store"
)

// CoverageRow 一个层级（effect_level）的台账行。列名即 coverage.csv 表头
// （技术标识不受法言法语约束）；stdout 的人读表另译。
type CoverageRow struct {
	EffectLevel        string `json:"effect_level"`
	Total              int    `json:"total"`
	Unlinked           int    `json:"unlinked"`
	Pending            int    `json:"pending"`
	Confirmed          int    `json:"confirmed"`
	Rejected           int    `json:"rejected"`
	MissingPublishDate int    `json:"missing_publish_date"`
	MissingIssuer      int    `json:"missing_issuer"`
	DistinctIssuers    int    `json:"distinct_issuers"`
	OldestPublish      string `json:"oldest_publish"`
	NewestPublish      string `json:"newest_publish"`
}

var coverageCSVHeader = []string{
	"effect_level", "total", "unlinked", "pending", "confirmed", "rejected",
	"missing_publish_date", "missing_issuer", "distinct_issuers",
	"oldest_publish", "newest_publish",
}

// 两遍扫描 + 排序二分（2026-12-08 实库性能定案：相关子查询 × LIKE 前缀在
// 25 万级表上 600 秒不返回，改为 Go 侧全量取数后确定性聚合）：
//   遍 1：law 全量（law_id, effect_level, issuer）；
//   遍 2：document 全量按 doc_id 升序（doc_id, publish_date, confirm_status）；
// 关联：精确键（doc_id = law_id）+ 版本后缀前缀键（doc_id 以 law_id+「_」
// 为前缀，二分区间扫描）。复核状态取最近一份可联留证（发布日期最新；
// 日期并列取 doc_id 大者，确定性）。

type coverageDoc struct{ id, pub, status string }

// newerThan 留证新旧比较：发布日期新者胜；日期并列（含双缺）取 doc_id 大者。
func newerThan(a, b coverageDoc) bool {
	if a.pub != b.pub {
		return a.pub > b.pub
	}
	return a.id > b.id
}

func CoverageRows(db *store.DB) ([]CoverageRow, int, int, error) {
	// 遍 1：law 全量。
	// 层级/机关缺失如实以空串入表（诚实展示：层级缺失的 1,123 件
	// 旧批次条目不再因 NULL 中断聚合）。
	lawRows, err := db.Query("SELECT law_id, COALESCE(effect_level,''), COALESCE(issuer,'') FROM law")
	if err != nil {
		return nil, 0, 0, fmt.Errorf("law 全量读取失败: %w", err)
	}
	type lawRec struct{ id, level, issuer string }
	var laws []lawRec
	for lawRows.Next() {
		var r lawRec
		if err := lawRows.Scan(&r.id, &r.level, &r.issuer); err != nil {
			lawRows.Close()
			return nil, 0, 0, fmt.Errorf("law 行解析失败: %w", err)
		}
		laws = append(laws, r)
	}
	if err := lawRows.Err(); err != nil {
		lawRows.Close()
		return nil, 0, 0, fmt.Errorf("law 行遍历失败: %w", err)
	}
	lawRows.Close()
	lawSet := make(map[string]struct{}, len(laws))
	for _, l := range laws {
		lawSet[l.id] = struct{}{}
	}

	// 遍 2：document 全量按 doc_id 升序。
	docRows, err := db.Query("SELECT doc_id, COALESCE(publish_date,''), confirm_status FROM document ORDER BY doc_id")
	if err != nil {
		return nil, 0, 0, fmt.Errorf("document 全量读取失败: %w", err)
	}
	var docs []coverageDoc
	for docRows.Next() {
		var d coverageDoc
		if err := docRows.Scan(&d.id, &d.pub, &d.status); err != nil {
			docRows.Close()
			return nil, 0, 0, fmt.Errorf("document 行解析失败: %w", err)
		}
		docs = append(docs, d)
	}
	if err := docRows.Err(); err != nil {
		docRows.Close()
		return nil, 0, 0, fmt.Errorf("document 行遍历失败: %w", err)
	}
	docRows.Close()
	exact := make(map[string]*coverageDoc, len(docs))
	for i := range docs {
		exact[docs[i].id] = &docs[i]
	}
	// prefixStart：排序数组中首个 ≥ s 的下标（sort.Search 要求谓词单调）。
	search := func(s string) int {
		return sort.Search(len(docs), func(i int) bool { return docs[i].id >= s })
	}

	// 逐条目关联：精确键 + 「_」前缀区间（flk/JP 批量通道键式）。
	byLevel := map[string]*CoverageRow{}
	issuersByLevel := map[string]map[string]struct{}{}
	for _, l := range laws {
		r := byLevel[l.level]
		if r == nil {
			r = &CoverageRow{EffectLevel: l.level}
			byLevel[l.level] = r
			issuersByLevel[l.level] = map[string]struct{}{}
		}
		r.Total++
		if l.issuer == "" {
			r.MissingIssuer++
		} else {
			issuersByLevel[l.level][l.issuer] = struct{}{}
		}
		var best *coverageDoc
		if d := exact[l.id]; d != nil {
			best = d
		}
		i := search(l.id + "_")
		prefix := l.id + "_"
		for ; i < len(docs) && strings.HasPrefix(docs[i].id, prefix); i++ {
			if best == nil || newerThan(docs[i], *best) {
				best = &docs[i]
			}
		}
		if best == nil {
			r.Unlinked++
			continue
		}
		switch best.status {
		case "pending":
			r.Pending++
		case "confirmed":
			r.Confirmed++
		case "rejected":
			r.Rejected++
		default:
			return nil, 0, 0, fmt.Errorf("复核态越界（%s/%s）: %q", l.level, l.id, best.status)
		}
		if best.pub == "" {
			r.MissingPublishDate++
		} else {
			if r.OldestPublish == "" || best.pub < r.OldestPublish {
				r.OldestPublish = best.pub
			}
			if best.pub > r.NewestPublish {
				r.NewestPublish = best.pub
			}
		}
	}

	// 恒等式 1（逐层）：未关联 + 复核三分 = total。
	for _, r := range byLevel {
		if r.Unlinked+r.Pending+r.Confirmed+r.Rejected != r.Total {
			return nil, 0, 0, fmt.Errorf("台账恒等式不闭合（%s）: %d+%d+%d+%d ≠ %d",
				r.EffectLevel, r.Unlinked, r.Pending, r.Confirmed, r.Rejected, r.Total)
		}
		r.DistinctIssuers = len(issuersByLevel[r.EffectLevel])
	}
	// 恒等式 2（全库）：逐层合计 = law 表总数。
	joined := 0
	for _, r := range byLevel {
		joined += r.Total
	}
	if joined != len(laws) {
		return nil, 0, 0, fmt.Errorf("台账恒等式不闭合（全库）: 逐层合计 %d ≠ law 表 %d",
			joined, len(laws))
	}

	// 留证侧孤儿：逐留证反向核——doc_id 非任何 law_id 精确键、且去掉
	// 尾段（_日期 / _日期_哈希）后也非任何 law_id 前缀键。
	docOnly := 0
	for i := range docs {
		id := docs[i].id
		if _, ok := lawSet[id]; ok {
			continue
		}
		orphan := true
		for j := strings.Index(id[1:], "_") + 1; j > 0; {
			// 逐个「_」切点试前缀（后缀至多两段）。
			if _, ok := lawSet[id[:j]]; ok {
				orphan = false
				break
			}
			rest := id[j:]
			k := strings.Index(rest[1:], "_")
			if k < 0 {
				break
			}
			j += k + 1
		}
		if orphan {
			docOnly++
		}
	}

	out := make([]CoverageRow, 0, len(byLevel))
	for _, r := range byLevel {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EffectLevel < out[j].EffectLevel })
	return out, len(laws), docOnly, nil
}

// WriteCoverageCSV 台账行写 CSV（确定性列序与排序；原子替换）。
func WriteCoverageCSV(path string, rows []CoverageRow) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("建目录失败 %s: %w", dir, err)
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("建文件失败 %s: %w", tmp, err)
	}
	w := csv.NewWriter(f)
	if err := w.Write(coverageCSVHeader); err != nil {
		f.Close()
		return err
	}
	for _, r := range rows {
		rec := []string{
			r.EffectLevel,
			strconv.Itoa(r.Total), strconv.Itoa(r.Unlinked),
			strconv.Itoa(r.Pending), strconv.Itoa(r.Confirmed),
			strconv.Itoa(r.Rejected), strconv.Itoa(r.MissingPublishDate),
			strconv.Itoa(r.MissingIssuer), strconv.Itoa(r.DistinctIssuers),
			r.OldestPublish, r.NewestPublish,
		}
		if err := w.Write(rec); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return fmt.Errorf("CSV 写入失败: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// FormatCoverageTable 人读表（法言法语表头；stdout 用）。
func FormatCoverageTable(rows []CoverageRow) string {
	sorted := make([]CoverageRow, len(rows))
	copy(sorted, rows)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Total > sorted[j].Total })
	pad := func(s string, n int) string {
		w := 0
		for _, r := range s {
			if r > 0x7F {
				w += 2
			} else {
				w++
			}
		}
		if w >= n {
			return s
		}
		return s + repeat(" ", n-w)
	}
	out := pad("层级", 16) + pad("条目", 9) + pad("未关联", 8) + pad("待复核", 8) +
		pad("已复核确认", 11) + pad("驳回", 7) + pad("缺公布日期", 11) +
		pad("缺机关", 8) + pad("机关数", 8) + "日期范围\n"
	for _, r := range sorted {
		dates := "—"
		if r.OldestPublish != "" {
			dates = r.OldestPublish + " … " + r.NewestPublish
		}
		out += pad(r.EffectLevel, 16) +
			pad(strconv.Itoa(r.Total), 9) +
			pad(strconv.Itoa(r.Unlinked), 8) +
			pad(strconv.Itoa(r.Pending), 8) +
			pad(strconv.Itoa(r.Confirmed), 11) +
			pad(strconv.Itoa(r.Rejected), 7) +
			pad(strconv.Itoa(r.MissingPublishDate), 11) +
			pad(strconv.Itoa(r.MissingIssuer), 8) +
			pad(strconv.Itoa(r.DistinctIssuers), 8) +
			dates + "\n"
	}
	return out
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
