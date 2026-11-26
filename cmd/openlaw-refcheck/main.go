// openlaw-refcheck：僵尸引用审计（docs/design-stale-ref-audit.md，P1/P2/P3）。
// 判定现行有效条文里指向已废止/已改号条文的引用，产出可复验的证书。
// 默认**只读、试采语义**：不写 SQLite（盘点层与导入层分离，同 openlaw-scan）；
// 产出 findings.jsonl / HTML 报告均为盘点文件。-apply 才把机器 flag 落库到
// 审计表 ref_flag（已有人工落判的行原样保留）；-undo <批次号> 只撤销机器写入行。
// 判定是机械的，不是法律意见：一切结论 pending，真实缺陷由复核人在桌面面板署名落判。
//
//	T 的三级来源：-T > 语料标注（meta corpus_release_date）> 语料内最晚版本生效日；
//	输出必须标明依据，绝不拿本机时间冒充当期日。
//
//	退出码：0=通过；2=参数/库/IO 错误；3=发布红灯——-diff 相比上一版基准出现
//	**新增缺陷候选**（design §7：新增即红灯，闸口只数 Defect，unresolved/ambiguous
//	不阻断）。pack 发布前必须跑到 0（docs/release-process.md §3）。
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/futuremeng/OpenLaw/store"
	"github.com/futuremeng/OpenLaw/validate"
)

func main() { os.Exit(run(os.Args[1:])) }

// run 承载全部流程，返回退出码（0/2/3），便于发布闸口在测试里断言。
func run(argv []string) int {
	flags := flag.NewFlagSet("openlaw-refcheck", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), usage)
	}
	var (
		dataDir  = flags.String("data", "data", "数据目录")
		tFlag    = flags.String("T", "", "判定日 YYYY-MM-DD（缺省用语料标注，无标注按语料内最晚版本生效日并声明）")
		outPath  = flags.String("out", "findings.jsonl", "机器 flag 证书全集（JSONL）")
		htmlPath = flags.String("html", "", "HTML 报告路径（留空不产出；明细可点回留证原文与官方 PDF）")
		kinds    = flags.String("kind", "", "只输出这些 kind（逗号分隔；计数仍按全量）")
		lawID    = flags.String("law", "", "只看引用方为该法规标识的条文")
		limit    = flags.Int("limit", 0, "flag 数上限（0=不限）")
		prev     = flags.String("diff", "", "与上一版 findings.jsonl 对比：报新增/消失并跑发布闸口（新增缺陷候选退出码 3）")
		noChain  = flags.Bool("no-chain", false, "跳过溯源核验（候选照常计数，但报告注明未经反查官方文件核验）")
		apply    = flags.Bool("apply", false, "把机器 flag 落入审计表（已有人工落判的行原样保留）；与 -undo 同用则执行撤销")
		undo     = flags.String("undo", "", "撤销指定批次的机器写入行（已人工落判的行不删，审计历史保留）；未加 -apply 仅干跑计数")
	)
	if err := flags.Parse(argv); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	dbPath := filepath.Join(*dataDir, "db", "openlaw.db")
	writable := *apply // 只有 -apply/-undo -apply 才打开可写连接
	if *undo != "" {
		db, err := openDB(dbPath, writable)
		if err != nil {
			return fail(err)
		}
		defer db.Close()
		n, err := validate.RefUndo(db, *undo, *apply)
		if err != nil {
			return fail(err)
		}
		if *apply {
			fmt.Printf("撤销完成：批次 %s 删除机器写入行 %d 条；已人工落判的行保留，审计历史不删。\n", *undo, n)
		} else {
			fmt.Printf("批次 %s 可撤销 %d 条（已人工落判的行除外）。加 -apply 执行。\n", *undo, n)
		}
		return 0
	}
	db, err := openDB(dbPath, writable)
	if err != nil {
		return fail(err)
	}
	defer db.Close()

	opts := validate.RefCheckOptions{
		T:     *tFlag,
		LawID: *lawID,
		Limit: *limit,
	}
	if !*noChain {
		opts.DataDir = *dataDir
	}
	if s := strings.TrimSpace(*kinds); s != "" {
		opts.Kinds = strings.Split(s, ",")
	}
	rep, err := validate.RunRefCheck(db, opts)
	if err != nil {
		return fail(err)
	}

	if *outPath != "" {
		if err := writeFindings(*outPath, rep.Flags); err != nil {
			return fail(err)
		}
	}
	if *htmlPath != "" {
		page := validate.RenderRefHTML(rep, refDocLinks(db, *dataDir, *htmlPath))
		if err := os.WriteFile(*htmlPath, []byte(page), 0o644); err != nil {
			return fail(err)
		}
	}

	printSummary(rep, *noChain, *outPath, writable)
	gate := 0
	if *prev != "" {
		gate, err = diffGate(*prev, rep.Flags)
		if err != nil {
			return fail(err)
		}
	}
	if *htmlPath != "" {
		fmt.Printf("\nHTML 报告: %s（明细行可点回留证原文与官方 PDF）\n", *htmlPath)
	}
	if *apply {
		sum, err := validate.RefApply(db, rep.Flags)
		if err != nil {
			return fail(err)
		}
		fmt.Printf("\n落库：新增 %d 刷新 %d 保留人工结论 %d；批次号 %s。\n",
			sum.Inserted, sum.Updated, sum.Kept, sum.BatchID)
		fmt.Printf("如需撤销本次机器写入：openlaw-refcheck -undo %s -apply\n", sum.BatchID)
		fmt.Println("人工分诊在桌面「引用审计」面板进行；机器落判只给建议，不推翻人工结论。")
		return gate
	}
	fmt.Printf("\n试采（不写库）：未修改法规库。要落入审计表请加 -apply；" +
		"人工分诊在桌面「引用审计」面板进行；" +
		"每条证书都带条目编号与 SHA-256，可回官方文件复验。\n")
	return gate
}

// diffGate 复跑增量并发布闸口判定（design §7：新增即红灯；§10 P3：阻断 pack 发布）。
// 返回退出码：0=通过；3=新增缺陷候选。unresolved/ambiguous 与断链降级的新增
// 如实列出但不阻断——它们是覆盖与消歧问题，不是失效引用。上一版基准不存在或
// 为空 = 首次跑，全部算新增，照常判定（报告须如实说明基准缺失）。
func diffGate(prevPath string, cur []validate.RefFlag) (int, error) {
	prevFlags, err := readFindings(prevPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Printf("\n对上一版增量：基准 %s 不存在，按首次审计计（全部 flag 视为新增）。\n", prevPath)
		} else {
			return 0, fmt.Errorf("读取上一版失败: %w", err)
		}
	}
	added, gone := validate.RefDiff(prevFlags, cur)
	fmt.Printf("\n对上一版增量：新增 %d | 消失 %d\n", len(added), len(gone))
	for _, fl := range added {
		fmt.Printf("  新增 %s｜%s《%s》%s → %s %s\n", fl.Kind, fl.Citing.LawName,
			fl.Cited.WrittenName, fl.Cited.WrittenArticleNo, fl.Cited.LawStatusAtT, fl.Citing.QuoteSpan.Text)
	}
	n := validate.RefGate(added)
	if n > 0 {
		fmt.Printf("\n红灯：%d 条新增缺陷候选，本次发布阻断（退出码 3）。逐条在桌面「引用审计」面板落判\n", n)
		fmt.Printf("或修复引用后复跑本命令；覆盖/消歧类新增不阻断，但仍须人工处理。\n")
		return 3, nil
	}
	if len(added) > 0 {
		fmt.Println("闸口判定：新增均不构成缺陷候选（覆盖/消歧类），发布不阻断；逐条仍须在面板处理。")
	} else {
		fmt.Println("闸口判定：无新增，发布不阻断。")
	}
	return 0, nil
}

// refDocLinks 把 doc_id 解成 HTML 报告里指向留证文件的相对链接。
// file_path 以 document 表为准（pdf/ 还是 md/ 由入库决定，不得凭目录猜）；
// 查不到记录或路径为空的文档返回空串，由报告如实显示条目编号而非编造链接。
func refDocLinks(db *store.DB, dataDir, htmlPath string) func(docID string) string {
	type row struct{ docID, path string }
	rows, err := db.Query(`SELECT doc_id, file_path FROM document`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.docID, &r.path); err == nil && r.path != "" {
			all = append(all, r)
		}
	}
	if err := rows.Err(); err != nil {
		return nil
	}
	rows.Close() // 单连接池：游标必须先关，后续查询才不排队
	paths := make(map[string]string, len(all))
	for _, r := range all {
		paths[r.docID] = r.path
	}
	baseDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil
	}
	linkDir, err := filepath.Abs(filepath.Dir(htmlPath))
	if err != nil {
		return nil
	}
	return func(docID string) string {
		p, ok := paths[docID]
		if !ok {
			return ""
		}
		rel, err := filepath.Rel(linkDir, filepath.Join(baseDir, filepath.FromSlash(p)))
		if err != nil {
			return ""
		}
		return filepath.ToSlash(rel)
	}
}

func openDB(dbPath string, writable bool) (*store.DB, error) {
	if writable {
		db, err := store.Open(dbPath)
		if err != nil {
			return nil, fmt.Errorf("打开法规库失败（%s）: %w", dbPath, err)
		}
		return db, nil
	}
	db, err := store.OpenReadOnly(dbPath)
	if err != nil {
		return nil, fmt.Errorf("只读打开法规库失败（%s）: %w", dbPath, err)
	}
	return db, nil
}

func printSummary(rep *validate.RefCheckReport, noChain bool, outPath string, writable bool) {
	fmt.Printf("判定日 T = %s（依据：%s）\n", rep.Tool.T, rep.Tool.TSource)
	if rep.Tool.CorpusRelease == "" {
		fmt.Println("语料标识：缺失（该语料未标注发布批次，报告如实列明）")
	} else {
		fmt.Printf("语料标识：%s\n", rep.Tool.CorpusRelease)
	}
	if noChain {
		fmt.Println("溯源核验：已跳过（-no-chain）——候选未与官方留证文件反查，缺陷数偏乐观")
	}
	c := rep.Counts
	fmt.Printf("现行有效条文（参与判定）%d | 识别出的跨法引用 %d\n", c.CitingArticles, c.Citations)
	fmt.Printf("缺陷候选 %d（链未断）| 证据不足降级 %d | 输出 flag %d\n",
		c.DefectCandidates, c.ChainBroken, c.Flags)
	fmt.Println("分桶（落判前「缺陷」只能叫候选；unresolved=语料覆盖问题，不是缺陷）：")
	for _, k := range []string{validate.RefKindLawRepealed, validate.RefKindArticleMoved,
		validate.RefKindArticleMissing, validate.RefKindAmbiguous, validate.RefKindUnresolved,
		validate.RefKindStatusUnknown, validate.RefKindNotYet} {
		n := c.ByKind[k]
		hit := "不计入"
		switch k {
		case validate.RefKindLawRepealed, validate.RefKindArticleMoved, validate.RefKindArticleMissing:
			hit = "计入"
		}
		fmt.Printf("  %-24s %d（%s缺陷候选）\n", k, n, hit)
	}
	if c.ByKind[validate.RefKindAmbiguous] > 0 {
		fmt.Println("  ambiguous：法名多候选已并列给出，必须人工消歧，系统不自动采信。")
	}
	if c.ByKind[validate.RefKindUnresolved] > 0 {
		fmt.Println("  unresolved：目标法规未入库≠已废止。请在「按条件筛选」确认缺失，" +
			"再经「获取最新法规」从官方渠道补采。")
	}
	if c.ChainBroken > 0 {
		fmt.Printf("  证据不足降级 %d：引用方留证断链（OL-1006），请先在「维护法规库 → 库总览」跑数据自检补齐。\n", c.ChainBroken)
		if !writable {
			fmt.Println("  注：本命令只读打开法规库，断链的复核记录（validate_log）本次未写入；证据以报告与证书为准。")
		}
	}
	fmt.Println("护栏：")
	for _, s := range rep.LimitNotes {
		fmt.Println("  · " + s)
	}
	if outPath != "" {
		fmt.Printf("\n证书全集: %s（每行一条，可 diff 与落判）\n", outPath)
	}
}

const usage = `openlaw-refcheck —— 僵尸引用审计（只读试采；docs/design-stale-ref-audit.md）

用法: openlaw-refcheck [-data 数据目录] [-T 判定日] [-out findings.jsonl]
                       [-html 报告.html] [-diff 上一版.jsonl] [-apply | -undo 批次号]

退出码: 0=通过；2=参数/库/IO 错误；3=发布红灯（-diff 出现新增缺陷候选，禁止发布，
        逐条在桌面「引用审计」面板落判或修复引用后复跑）。pack 发布前必须跑到 0。
`

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "错误:", err)
	return 2
}

func writeFindings(path string, flags []validate.RefFlag) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	for _, fl := range flags {
		if err := enc.Encode(fl); err != nil {
			return err
		}
	}
	return w.Flush()
}

func readFindings(path string) ([]validate.RefFlag, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []validate.RefFlag
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 0, 64*1024), 16*1024*1024) // 证书可能较长
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" {
			continue
		}
		var fl validate.RefFlag
		if err := json.Unmarshal([]byte(line), &fl); err != nil {
			return nil, fmt.Errorf("%s 第 %d 行不是证书: %w", path, len(out)+1, err)
		}
		out = append(out, fl)
	}
	return out, scan.Err()
}
