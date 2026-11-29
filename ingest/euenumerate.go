// euenumerate.go SPARQL 全量枚举生成 EU 队列（RL-4 队列自动化，docs/sources-eu.md §六：
// CELLAR/EUR-Lex 无公开 bulk dump，批量唯一已知路径=枚举队列+四步链逐部限速）。
// 纪律：
//   - 只发 SPARQL SELECT（GET，robots 强制 + 2s 礼貌限速 + import_log 留痕，走 Cellar.sparql），
//     不抓正文不入库——枚举是规划动作，配额花在 FetchText 上；
//   - fail-closed：任何一页查询失败即整次失败，**不产出半成品队列**（队列是断点续传
//     的真相源，半个队列比没有队列更危险）；429 时如实报错，改窗口重跑（枚举成本低）；
//   - 诚实对账：先 COUNT 声明总数，分页收集后如实报告有效条目/无效跳过/重复合并；
//     0 条 = 失败，绝不产出「看起来成功」的空队列（与 LoadEUQueue 同纪律）；
//   - 分页用 keyset（CELEX 字典序 > 上一批末尾）而非 OFFSET：Virtuoso 大表 OFFSET
//     每页都要全扫，keyset 只前进不回退；页大小受 sparql() 16MB 响应上限保护；
//   - 队列文件拒绝覆盖已存在路径——进行中的批量队列是不可覆盖的续传状态。
package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/store"
)

// cdmProp CDM 属性完整 URI（查询不依赖前缀声明，端点方言无关）。
const cdmProp = "http://publications.europa.eu/ontology/cdm#"

// EUEnumerateOptions 枚举参数。PageSize ≤0 用默认 5000。
type EUEnumerateOptions struct {
	QueuePath   string // 队列输出路径（必填，已存在则拒绝——续传纪律）
	InForceOnly bool   // 默认 true：只枚举现行有效（in-force="1"）；false 含已失效/已废止
	PageSize    int    // 每页 CELEX 数
}

// EUEnumerateResult 枚举结果（对账口径全部如实外报）。
type EUEnumerateResult struct {
	QueuePath      string   `json:"queue_path"`
	Declared       int64    `json:"declared"`        // COUNT 查询声明的 CELEX 数
	Collected      int      `json:"collected"`       // 去重后写入队列的有效 CELEX 数
	InvalidSkipped int      `json:"invalid_skipped"` // 不符 CELEX 格式被跳过（含样本，最多 10 个）
	InvalidSample  []string `json:"invalid_sample,omitempty"`
	DupesMerged    int      `json:"dupes_merged"` // 同一 CELEX 多绑定合并
	Pages          int      `json:"pages"`
}

// RunEUEnumerate 枚举 in-force（或全部）欧盟法规 CELEX，原子写出 RL-4 队列。
func RunEUEnumerate(ctx context.Context, dataDir string, db *store.DB, c *Cellar,
	o EUEnumerateOptions, progress func(pages, collected int)) (*EUEnumerateResult, error) {
	if o.QueuePath == "" {
		return nil, errors.New("-enumerate 需要队列输出路径")
	}
	if _, err := os.Stat(o.QueuePath); err == nil {
		return nil, fmt.Errorf("队列文件已存在，拒绝覆盖（断点续传状态不可覆盖）: %s——换路径或先人工处置旧队列", o.QueuePath)
	}
	pageSize := o.PageSize
	if pageSize <= 0 {
		pageSize = 5000
	}

	where := fmt.Sprintf(
		"{ ?w <%sresource_legal_id_celex> ?celex . ?w <%sresource_legal_in-force> ?inf . FILTER(STR(?inf)=\"1\") }",
		cdmProp, cdmProp)
	if !o.InForceOnly {
		// -all：含已失效/已废止（用户口径：已终止的也要整理入库），不加在效过滤。
		where = fmt.Sprintf("{ ?w <%sresource_legal_id_celex> ?celex }", cdmProp)
	}

	// 1) 声明总数（对账基准）。
	rows, err := c.sparql(ctx, fmt.Sprintf("SELECT (COUNT(DISTINCT ?celex) AS ?n) WHERE %s", where))
	if err != nil {
		return nil, fmt.Errorf("枚举对账查询失败: %w", err)
	}
	var declared int64
	if len(rows) > 0 {
		fmt.Sscanf(rows[0]["n"].Value, "%d", &declared)
	}
	if declared == 0 {
		return nil, errors.New("枚举声明总数为 0——端点异常或过滤过窄，绝不产出空队列")
	}

	res := &EUEnumerateResult{QueuePath: o.QueuePath, Declared: declared}
	// 留证先写临时页（incoming/ 已有 FetchWork 建目录惯例，这里兼容首跑）；
	// 成功后原子改名——fail-closed 时不留半个非法 JSON。
	incoming := filepath.Join(dataDir, "incoming")
	if err := os.MkdirAll(incoming, 0o755); err != nil {
		return nil, err
	}
	rawPath := filepath.Join(incoming, "eu_enumerate_raw.json")
	rawTmp := rawPath + ".tmp"
	rawFile, err := os.Create(rawTmp)
	if err != nil {
		return nil, err
	}
	rawOK := false
	defer func() {
		rawFile.Close()
		if rawOK {
			os.Rename(rawTmp, rawPath)
		} else {
			os.Remove(rawTmp)
		}
	}()
	fmt.Fprint(rawFile, "[")
	rawFirst := true

	seen := map[string]bool{}
	last := ""
	for {
		filterExtra := ""
		if last != "" {
			filterExtra = fmt.Sprintf(" FILTER(?celex > \"%s\")", last)
		}
		rows, err := c.sparql(ctx, fmt.Sprintf(
			"SELECT DISTINCT ?celex WHERE %s%s ORDER BY ?celex LIMIT %d", where, filterExtra, pageSize))
		if err != nil {
			// fail-closed：不写队列，如实报告已收集的规模（仅日志意义，不构成产物）。
			return nil, fmt.Errorf("枚举第 %d 页失败（已收集 %d 条，未写出队列，改窗口重跑）: %w", res.Pages+1, res.Collected, err)
		}
		res.Pages++
		if !rawFirst {
			fmt.Fprint(rawFile, ",")
		}
		rawFirst = false
		raw, _ := json.Marshal(rows)
		rawFile.Write(raw)
		if len(rows) == 0 {
			break
		}
		pageLast := ""
		for _, b := range rows {
			celex := strings.ToUpper(strings.TrimSpace(b["celex"].Value))
			if celex > pageLast {
				pageLast = celex
			}
			if !celexPattern.MatchString(celex) {
				res.InvalidSkipped++
				if len(res.InvalidSample) < 10 {
					res.InvalidSample = append(res.InvalidSample, celex)
				}
				continue
			}
			if seen[celex] {
				res.DupesMerged++
				continue
			}
			seen[celex] = true
			res.Collected++
		}
		if len(rows) < pageSize {
			break // 末页
		}
		if pageLast <= last { // 防御：keyset 必须严格前进，否则永动
			return nil, fmt.Errorf("枚举第 %d 页未前进（last=%q）——端点排序异常，中止以免死循环", res.Pages, last)
		}
		last = pageLast
		if progress != nil {
			progress(res.Pages, res.Collected)
		}
	}
	fmt.Fprint(rawFile, "]")

	if res.Collected == 0 {
		return nil, fmt.Errorf("枚举收集 0 条有效 CELEX（声明 %d，跳过无效 %d）——异常，不产出空队列", res.Declared, res.InvalidSkipped)
	}
	if int64(res.Collected)+int64(res.InvalidSkipped)+int64(res.DupesMerged) < declared {
		// 对不上账必须外报（诚实展示），但不静默失败——差值来自端点绑定折叠等不可见因素。
		res.InvalidSample = append(res.InvalidSample,
			fmt.Sprintf("!对账缺口 %d（声明 %d − 有效 %d − 无效 %d − 重复合并 %d）",
				declared-int64(res.Collected)-int64(res.InvalidSkipped)-int64(res.DupesMerged),
				declared, res.Collected, res.InvalidSkipped, res.DupesMerged))
	}

	items := make([]EUQueueItem, 0, len(seen))
	for celex := range seen {
		items = append(items, EUQueueItem{Celex: celex, Lang: "eng", Status: "pending"})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Celex < items[j].Celex })
	tmp := o.QueuePath + ".tmp"
	if err := os.MkdirAll(filepath.Dir(o.QueuePath), 0o755); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, o.QueuePath); err != nil {
		return nil, err
	}
	rawOK = true
	return res, nil
}
