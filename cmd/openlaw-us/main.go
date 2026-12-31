// openlaw-us：美国官方通道（docs/sources-us.md、docs/design-multi-jurisdiction.md §6）。
// 默认离线：本命令不运行则绝不联网。数据源为 govinfo（GPO）批量数据——
// robots.txt 开放批量目录并显式公布 sitemap 入口（与 flk 的「禁止自动化」性质相反）。
// 两种模式：
//   - 清单模式（默认）：sitemapindex → incoming/ 留证 + import_log 留痕，供发版流水线核对可采范围；
//   - 全文模式（-ingest）：解析批量包解出的 USLM XML 入库（law.jurisdiction=US、
//     confirm_status=pending 人工闸口、原始 XML 归档 xml/ 层）——与桌面端共用
//     ingest.RunUSLMImport。批量包本体的下载仍由用户经官方渠道自行完成（体积与
//     配额纪律），本命令不代下载。
//   - 留证模式（-bulk）：以留证的集合清单为底（离线可解析），逐 title 拉
//     title 清单并下载现行 XML 包落 incoming/us/<COL>/；单点失败不停摆，
//     中断 = partial 如实保留已留证部分。同样与桌面端共用库层 runner
//     （ingest.RunUSBulkEvidence）。
//   - ECFR 入库（-ingest-ecfr）：读 incoming/us/ECFR/ 现行包，逐 part 解析入库
//     （law=part、效力等级「联邦规章」、生效日取注记 FR 引用 ≤今日 最新日期，
//     一律 pending）；默认离线，同一库层 runner（ingest.RunECFRIngest）。
//   - COMPS 入库（-ingest-comps）：读 incoming/us/COMPS/ 留证包，一包一公法
//     解析入库（效力等级「联邦法律」、生效日取 meta approvedDate，一律 pending）
//     （ingest.RunCOMPSIngest）。
//   - FR 行政命令入库（-ingest-fr-eo）：读 incoming/us/FR/ 年度 zip 留证包，
//     逐份 EXECORD 解析入库（效力等级「行政命令」、生效日取 EXECORDR 签署日，
//     全文即一节，一律 pending）（ingest.RunFROPSEIngest）。
//     留证模式 -collection FR 走年度 zip 留证（RunFRAnnualEvidenceYears，
//     -fr-years 可限定年度分批实跑）。
//   - 纽约州法（-ny-collect / -ny-ingest 最小集；-ny-collect-full / -ny-ingest-full
//     全量 102 法典）：Open Legislation Laws API 州法通道
//     （docs/sources-states.md §1、§1.1）。-ny-collect 逐文档留证 incoming/us/NY/
//     （免费 key 经 -ny-key 或环境变量 OPENLAW_NY_API_KEY，留痕 URL 剥 key）；
//     -ny-ingest 读留证解析入库（law=Consolidated Law、效力等级「州法律」、
//     版本生效日=采集日，一律 pending，默认离线）——库层 runner
//     ingest.RunNYCollect / ingest.RunNYStatesIngest。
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
		collection = flag.String("collection", "", "govinfo 批量集合名（如 ECFR/CFR/STATUTE/PLAW/FR）")
		list       = flag.Bool("list", false, "列出收录的集合名后退出")
		bulk       = flag.Bool("bulk", false, "留证模式：逐 title 拉 title 清单并下载现行 XML 包（集合清单优先复用留证）")
		timeout    = flag.Duration("timeout", 30*time.Second, "单次请求超时")
		delay      = flag.Duration("delay", 2*time.Second, "请求间隔（礼貌限速，不得低于 2s）")
		asJSON     = flag.Bool("json", false, "以 JSON 输出结果")
		// ECFR 批量入库（part 级解析入库，读 incoming/us/ECFR/ 留证包，默认离线）。
		ingestECFR = flag.Bool("ingest-ecfr", false, "ECFR 批量入库：逐包逐 part 解析入库（law=part，效力等级「联邦规章」，一律待复核）")
		// COMPS 批量入库（一包一公法，读 incoming/us/COMPS/ 留证包，默认离线）。
		ingestCOMPS = flag.Bool("ingest-comps", false, "COMPS 批量入库：Statute Compilations 逐包解析（law=公法，效力等级「联邦法律」，一律待复核）")
		// FR 行政命令批量入库（读 incoming/us/FR/ 年度 zip 留证包，默认离线）。
		ingestFREO = flag.Bool("ingest-fr-eo", false, "FR 行政命令批量入库：年度 zip 逐份 EXECORD 解析（law=行政命令，全文即一节，一律待复核）")
		// FR 总统文书 27 份归档执行（item 584 拍板方案①；读权威清单
		// reports/eo-unparsed-27-audit-20261231.json，默认离线）。
		ingestFRPresDocs = flag.Bool("ingest-fr-presdocs", false, "FR 总统文书 27 份归档执行：按权威清单逐份定档（14 有编号归总统文书档／9 无编号按公布日+序位显式打标／4 真 EO 归 EO 通道）")
		eoSplit          = flag.Bool("eo-split", false, "行政命令节级拆分重建：库内已入库的 EO 逐份按原文节标记拆到节级（可拆才拆，恒等自检不过拒重建；复跑幂等，默认离线读年度 zip 留证）")
		// FR 年度留证的年度限定（-collection FR -bulk 时生效；留空 = 全部年度）。
		frYears = flag.String("fr-years", "", "-collection FR -bulk 时限定年度（逗号分隔，如 2024,2025,2026）")
		eoYears = flag.String("eo-years", "", "-ingest-fr-eo 时限定年度（逗号分隔，如 2010,2016,2026；版本链重刊入账只跑涉事年度）")
		// PPP 批量入库（一总统文书一法，读 incoming/us/PPP/ 年度 zip 留证包，默认离线）。
		ingestPPP = flag.Bool("ingest-ppp", false, "PPP 文书批量入库：年度 zip 逐册 item-head/item-date 解析（law=总统文书，全文即一节，一律待复核）")
		// PPP 年度留证的年度限定（-collection PPP -bulk 时生效；留空 = 默认 8 卷 2009–2016）。
		pppYears = flag.String("ppp-years", "", "-collection PPP -bulk 时限定年度（逗号分隔；留空 = 默认 8 卷 2009–2016）")
		// 纽约州法通道（docs/sources-states.md §1；清单 = ingest.NYLiangMinimalSet）。
		nyCollect = flag.Bool("ny-collect", false, "纽约州法采证：按最小集清单逐文档留证 incoming/us/NY/（需 -ny-key 或环境变量 "+ingest.UNYEnvAPIKey+"）")
		nyIngest  = flag.Bool("ny-ingest", false, "纽约州法入库：读 incoming/us/NY/ 留证按法典分组解析入库（州法律，一律待复核，默认离线）")
		nyKey     = flag.String("ny-key", "", "纽约州法采证的 Open Legislation 免费 API key（留空读环境变量 "+ingest.UNYEnvAPIKey+"；只经此传入，不进仓库不进日志）")
		// 纽约州法全量通道（docs/sources-states.md §1.1；清单 = ingest.NYFullLawCodes 102 部）。
		NyFullCollect = flag.Bool("ny-collect-full", false, "纽约州法全量采证：逐法整树留证 incoming/us/NY/trees/（法典 102 部，需 -ny-key 或环境变量 "+ingest.UNYEnvAPIKey+"）")
		NyFullIngest  = flag.Bool("ny-ingest-full", false, "纽约州法全量入库：读整树留证逐法解析入库（同日重建 PEN/CPL/FCT 三法为超集，一律待复核，默认离线）")
		Ny35Collect   = flag.Bool("ny-collect-noncodified", false, "纽约州法非合并型采证：35 部（UNCONSOLIDATED 32/RULES 2/MISC 1）逐法整树留证（需 -ny-key 或环境变量 "+ingest.UNYEnvAPIKey+"）")
		Ny35Ingest    = flag.Bool("ny-ingest-noncodified", false, "纽约州法非合并型入库：「流」层口径（UNCONSOLIDATED/CNS 州法律、RULES 州规章，doc_form 逐法记，默认离线）")
		Ny22Collect   = flag.Bool("ny-collect-22nycrr", false, "22 NYCRR 采证：试点批（Court of Appeals 500–540 与 Appellate Division 600–1500）逐节留证 incoming/us/NY/rules22/（LII 承载，程序化直取）")
		Ny22Ingest    = flag.Bool("ny-ingest-22nycrr", false, "22 NYCRR 入库：逐 part 一文档（州规章，doc_form US-RUL，默认离线）")
		// 全文模式（USLM 解析入库）。
		autoConfirm = flag.Bool("auto-confirm", false,
			"例外条款追溯执行：官方结构化源通道逐文档实核四判据，满足者机器自动确认（默认离线，复跑幂等）")
		ingestPath  = flag.String("ingest", "", "全文模式：批量包解出的 USLM XML 文件路径")
		docID       = flag.String("doc-id", "", "全文模式：条目编号（如 us_ecfr_title12_2025）")
		lawName     = flag.String("name", "", "全文模式：法规名称（留空用文件标题）")
		lawID       = flag.String("law-id", "", "全文模式：法规标识（留空同条目编号）")
		issuer      = flag.String("issuer", "", "全文模式：发布机关")
		level       = flag.String("effect-level", "联邦规章", "全文模式：效力等级（决定法域推导 US）")
		versionNo   = flag.String("version-no", "", "全文模式：版本号（如 2025 annual edition；留空=生效日期版）")
		effective   = flag.String("effective", "", "全文模式：版本生效日期 ISO（必填，来自批量包元数据，不得猜）")
		publishDate = flag.String("publish-date", "", "全文模式：公布日期 ISO（可空=未知）")
		sourceURL   = flag.String("source-url", "", "全文模式：批量包来源地址")
		dryRun      = flag.Bool("dry-run", false, "全文模式：只解析不入库")
	)
	flag.Parse()

	if *list {
		names := make([]string, 0, len(ingest.USBulkCollections))
		for k := range ingest.USBulkCollections {
			names = append(names, k)
		}
		sort.Strings(names)
		fmt.Println("govinfo 批量集合（收录清单见 docs/sources-us.md）：\n  " + strings.Join(names, "\n  "))
		fmt.Println("注意：USCODE 无批量包；联邦法律现行文本以 Statute Compilations（beta）承载。")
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

	if *ingestECFR {
		rep, err := ingest.RunECFRIngest(*dataDir, db, ingest.ECFRIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("留证包    %d 个，part 切片 %d 个\n", rep.Packages, rep.Parts)
		if rep.DryRun {
			fmt.Printf("dry-run   应入库 %d 法（条文 %d 条），未入库（去掉 -dry-run 执行导入）\n", rep.Counts["dry_run"], rep.Articles)
		} else {
			fmt.Printf("入库      %d 法（条文 %d 条）\n", rep.Imported, rep.Articles)
		}
		fmt.Printf("跳过      占位 %d / 空壳 %d / 解不出生效日 %d / 库内已存在 %d / 无名空壳 %d\n",
			rep.Counts["skip_reserved"], rep.Counts["skip_empty"], rep.Counts["skip_no_date"], rep.Counts["skip_dup_db"], rep.Counts["skip_noname"])
		if rep.Counts["merged"] > 0 {
			fmt.Printf("分段并入  %d 个原文片段已并入所属法（源码分段/重复印刷，notes 逐法披露）\n", rep.Counts["merged"])
		}
		if rep.FutureNoteParts > 0 {
			fmt.Printf("未来生效注记 %d 个 part（生效日取 ≤今日 最新，注记照录原文）\n", rep.FutureNoteParts)
		}
		if len(rep.Failed) > 0 {
			fmt.Printf("失败      %d（partial，逐条列明，全量见 -json）\n", len(rep.Failed))
			printECFRItems(rep.Failed)
		}
		if len(rep.SkippedNoName) > 0 {
			fmt.Printf("N/HEAD 原文皆空的结构性空壳 %d（不造名，NODE 定位转人工，全量见 -json）：\n", len(rep.SkippedNoName))
			printECFRItems(rep.SkippedNoName)
		}
		if len(rep.SkippedNoDate) > 0 {
			fmt.Printf("解不出生效日 %d（逐条，全量见 -json）：\n", len(rep.SkippedNoDate))
			printECFRItems(rep.SkippedNoDate)
		}
		if len(rep.Conflicts) > 0 {
			fmt.Printf("law_id 冲突 %d（未入库，转人工，全量见 -json）：\n", len(rep.Conflicts))
			printECFRItems(rep.Conflicts)
		}
		if len(rep.OrphanAppendix) > 0 {
			fmt.Printf("part 外章级附录 %d 项（按拍板粒度不成法，转人工核对，全量见 -json）：\n", len(rep.OrphanAppendix))
			shown := rep.OrphanAppendix
			if len(shown) > 20 {
				shown = shown[:20]
			}
			for _, a := range shown {
				fmt.Printf("  %s: %s\n", a.File, a.Ref)
			}
			if len(shown) < len(rep.OrphanAppendix) {
				fmt.Printf("  …其余 %d 项见 -json\n", len(rep.OrphanAppendix)-len(shown))
			}
		}
		if !rep.DryRun {
			fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		}
		return
	}

	if *ingestCOMPS {
		rep, err := ingest.RunCOMPSIngest(*dataDir, db, ingest.COMPSIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("留证包    %d 个（%.1f MB）\n", rep.Packages, float64(rep.Bytes)/(1<<20))
		if rep.DryRun {
			fmt.Printf("dry-run   应入库 %d 法（section %d 条），未入库（去掉 -dry-run 执行导入）\n", rep.Counts["dry_run"], rep.Articles)
		} else {
			fmt.Printf("入库      %d 法（section %d 条）\n", rep.Imported, rep.Articles)
		}
		fmt.Printf("跳过      库内已存在 %d / 解不出生效日 %d / 无标题 %d\n",
			rep.Counts["skip_dup_db"], rep.Counts["skip_no_date"], rep.Counts["skip_noname"])
		for _, group := range []struct {
			name  string
			items []ingest.COMPSActResult
		}{
			{"解不出生效日", rep.SkippedNoDate}, {"无标题", rep.SkippedNoName},
			{"失败", rep.Failed}, {"law_id 撞号", rep.Conflicts},
		} {
			if len(group.items) == 0 {
				continue
			}
			fmt.Printf("%s %d（逐条，全量见 -json）：\n", group.name, len(group.items))
			shown := group.items
			if len(shown) > 20 {
				shown = shown[:20]
			}
			for _, s := range shown {
				fmt.Printf("  %s: %s\n", s.LawID, s.Reason)
			}
			if len(shown) < len(group.items) {
				fmt.Printf("  …其余 %d 条见 -json\n", len(group.items)-len(shown))
			}
		}
		if !rep.DryRun {
			fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		}
		return
	}

	if *eoSplit {
		rep, err := ingest.RunFROSectionSplit(*dataDir, db, ingest.FROSectionSplitOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("节级拆分  留证包 %d 个，日报 %d 期，EXECORD %d 份\n", rep.Packages, rep.Issues, rep.Execords)
		if rep.DryRun {
			fmt.Printf("dry-run  可拆重建 %d 令（拆后条文 %d 条），未重建（去掉 -dry-run 执行）\n", rep.Rebuilt, rep.ArticlesAfter)
		} else {
			fmt.Printf("重建      %d 令（拆后条文 %d 条）\n", rep.Rebuilt, rep.ArticlesAfter)
		}
		fmt.Printf("保持      全文即一节 %d / 库内无此令 %d / 已拆分复跑 %d / 失败 %d\n",
			rep.KeptWhole, rep.SkipNotInDB, rep.SkipAlreadySplit, rep.Failed)
		for _, s := range rep.KeptDetail {
			fmt.Printf("  不可拆 %s: %s\n", s.LawID, s.Reason)
		}
		for _, s := range rep.FailedDetail {
			fmt.Printf("  异常 %s: %s\n", s.LawID, s.Reason)
		}
		if !rep.DryRun && rep.Rebuilt > 0 {
			fmt.Println("说明：重建后回落待复核——例外条款机器确认复跑用 openlaw-us -auto-confirm（幂等）。")
		}
		return
	}

	if *ingestPPP {
		rep, err := ingest.RunPPPIngest(*dataDir, db, ingest.PPPIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("留证包    %d 个年度 zip，册 %d，文书 %d 份\n", rep.Packages, rep.Books, rep.Docs)
		if rep.DryRun {
			fmt.Printf("dry-run   应入库 %d 法，未入库（去掉 -dry-run 执行导入）\n", rep.Counts["dry_run"])
		} else {
			fmt.Printf("入库      %d 法（总统文书，年度 %s）\n", rep.Imported, strings.Join(rep.Years, "/"))
		}
		fmt.Printf("跳过      库内已存在 %d / 无发布日期 %d / 无标题空壳 %d\n",
			rep.Counts["skip_dup_db"], rep.Counts["skip_no_date"], rep.Counts["skip_noname"])
		for _, group := range []struct {
			name  string
			items []ingest.PPPDocResult
		}{
			{"无发布日期（附录/书前冠类）", rep.NoDate}, {"无标题空壳", rep.NoName}, {"失败", rep.Failed},
		} {
			if len(group.items) == 0 {
				continue
			}
			fmt.Printf("%s %d（逐条，全量见 -json）：\n", group.name, len(group.items))
			shown := group.items
			if len(shown) > 20 {
				shown = shown[:20]
			}
			for _, s := range shown {
				fmt.Printf("  %s [%s]: %s\n", s.LawID, s.Book, s.Reason)
			}
			if len(shown) < len(group.items) {
				fmt.Printf("  …其余 %d 条见 -json\n", len(group.items)-len(shown))
			}
		}
		if !rep.DryRun {
			fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		}
		return
	}

	if *ingestFREO {
		rep, err := ingest.RunFROPSEIngest(*dataDir, db, ingest.FROPSEOptions{DryRun: *dryRun, Years: splitYears(*eoYears)})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("留证包    %d 个年度 zip，日报 %d 期，EXECORD %d 份\n", rep.Packages, rep.Issues, rep.Execords)
		if rep.DryRun {
			fmt.Printf("dry-run   应入库 %d 令，未入库（去掉 -dry-run 执行导入）\n", rep.Counts["dry_run"])
		} else {
			fmt.Printf("入库      %d 令（年度 %s）\n", rep.Imported, strings.Join(rep.EOYears, "/"))
		}
		fmt.Printf("跳过      库内已存在 %d / 签署日解不出 %d / 无标题空壳 %d\n",
			rep.Counts["skip_dup_db"], rep.Counts["skip_no_date"], rep.Counts["skip_noname"])
		for _, group := range []struct {
			name  string
			items []ingest.FROEOResult
		}{
			{"签署日解不出", rep.NoDate}, {"无标题空壳", rep.NoName},
			{"未成令（EXECORD 标识解不出）", rep.Unparsed}, {"失败", rep.Failed},
		} {
			if len(group.items) == 0 {
				continue
			}
			fmt.Printf("%s %d（逐条，全量见 -json）：\n", group.name, len(group.items))
			shown := group.items
			if len(shown) > 20 {
				shown = shown[:20]
			}
			for _, s := range shown {
				fmt.Printf("  %s: %s\n", s.LawID, s.Reason)
			}
			if len(shown) < len(group.items) {
				fmt.Printf("  …其余 %d 条见 -json\n", len(group.items)-len(shown))
			}
		}
		if !rep.DryRun {
			fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		}
		return
	}

	if *ingestFRPresDocs {
		rep, err := ingest.RunFRPresArchive(*dataDir, db, ingest.FRPresArchiveOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("权威清单  %s（%d 份）\n", rep.AuditPath, rep.AuditItems)
		fmt.Printf("分层恒等  %d = %d 有编号总统文书 + %d 无编号文书 + %d 真 EO 标识行（闭合：%v）\n",
			rep.AuditItems, rep.PresDocs, rep.Unnumbered, rep.EOChannel, rep.IdentityOK)
		if rep.DryRun {
			fmt.Printf("试采      逐份已定档，未入库（去掉 -dry-run 执行）\n")
		} else {
			fmt.Printf("入库      新入 %d 件 ＋ 版本链第二本 %d 件；挂账定档 %d 件；生效日推断转人工 %d 件\n",
				rep.Imported, rep.VersionDocs, rep.HeldNoDate, rep.ManualReview)
			fmt.Printf("分层回填  行政命令层 doc_form=US-EO 补录 %d 件；别名登记 %d 条\n",
				rep.EOBackfill, len(rep.Aliases))
		}
		for _, it := range rep.Items {
			fmt.Printf("  [%s/%s] %s %s: %s\n", it.Layer, it.DocKind, it.LawID, it.Status, it.Reason)
		}
		if !rep.DryRun {
			fmt.Println("说明：新条目默认待复核，例外条款满足者用 -auto-confirm 机器确认；挂账件人工复核落判。")
		}
		return
	}

	if *nyCollect || *nyIngest {
		key := *nyKey
		if key == "" {
			key = os.Getenv(ingest.UNYEnvAPIKey)
		}
		u := &ingest.UNYLegislation{DataDir: *dataDir, DB: db, APIKey: key,
			Policy: ingest.FetchPolicy{Timeout: *timeout}, MinInterval: *delay}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if *nyCollect {
			rep, err := ingest.RunNYCollect(ctx, u, ingest.NYLiangMinimalSet)
			if rep != nil && *asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(rep)
			}
			if err != nil {
				fatal(err)
			}
			if *asJSON {
				return
			}
			fmt.Printf("纽约州法采证（清单 %s，采集日 %s）：文档 %d（新采 %d，复用 %d），共 %.1f KB\n",
				rep.Collection, rep.CollectedDate, rep.Docs, rep.Downloaded, rep.FromCache, float64(rep.Bytes)/1024)
			for _, f := range rep.Failed {
				fmt.Printf("  失败 %s %s: %s\n", f.LawID, f.LocationID, f.Reason)
			}
			if rep.Partial {
				fmt.Println("partial：中断/失败如实保留已留证部分，重跑自动补缺口")
			}
			fmt.Printf("留证目录：%s（只追加）\n", filepath.Join(*dataDir, "incoming", "us", "NY"))
			fmt.Println("说明：入库用 openlaw-us -ny-ingest（默认离线读留证）。")
			return
		}
		// -ny-ingest
		rep, err := ingest.RunNYStatesIngest(*dataDir, db, ingest.NYLiangMinimalSet,
			ingest.NYIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		for _, r := range rep.Results {
			fmt.Printf("%s %-12s %s（%s，条文 %d）\n", r.Status, r.LawID, r.LawName, r.DocID, r.Articles)
			if r.ActiveMap != "" {
				fmt.Printf("  现行修订日照录：%s\n", r.ActiveMap)
			}
			if r.Reason != "" {
				fmt.Printf("  %s\n", r.Reason)
			}
		}
		if rep.DryRun {
			fmt.Printf("dry-run 应入库 %d 法（条文 %d 条），未入库（去掉 -dry-run 执行导入）\n", rep.Imported+rep.Counts["dry_run"], rep.Articles)
			return
		}
		fmt.Printf("入库 %d 法（条文 %d 条）；跳过 已存在 %d；失败 %d\n",
			rep.Imported, rep.Articles, rep.Counts["skip_dup_db"], len(rep.Failed))
		fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		return
	}

	// 纽约州法全量（-ny-collect-full / -ny-ingest-full）：同一客户端同一纪律。
	if *Ny22Collect || *Ny22Ingest {
		c22 := &ingest.NY22CRR{DataDir: *dataDir, DB: db,
			Policy: ingest.FetchPolicy{Timeout: *timeout}, MinInterval: *delay}
		collectedDate := time.Now().UTC().Format("2006-01-02")
		if *Ny22Collect {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
			defer cancel()
			rep22, err := ingest.RunNY22Collect(ctx, c22, collectedDate)
			if rep22 != nil && *asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(rep22)
			}
			if err != nil {
				fatal(err)
			}
			if *asJSON {
				return
			}
			fmt.Printf("22 NYCRR 试点批采证：在册 %d 节，新采 %d，复用 %d，共 %.1f MB\n",
				rep22.Enumerated, rep22.Downloaded, rep22.FromCache, float64(rep22.Bytes)/(1<<20))
			for _, f := range rep22.Failed {
				fmt.Printf("  失败 %s\n", f)
			}
			if rep22.Partial {
				fmt.Println("partial：中断/失败如实保留已留证部分，重跑自动补缺口")
			}
			fmt.Println("说明：入库用 openlaw-us -ny-ingest-22nycrr（默认离线读留证）。")
			return
		}
		// -ny-ingest-22nycrr
		rep22i, err := ingest.RunNY22Ingest(*dataDir, db, collectedDate, ingest.NYIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep22i); err != nil {
				fatal(err)
			}
			return
		}
		if rep22i.DryRun {
			fmt.Printf("dry-run 应入库 %d part（条文 %d 条），未入库（去掉 -dry-run 执行导入）\n", rep22i.Counts["dry_run"], rep22i.Articles)
			return
		}
		fmt.Printf("22 NYCRR 入库 %d part（节 %d 条）；跳过 已存在 %d；失败 %d\n",
			rep22i.Imported, rep22i.Articles, rep22i.Counts["skip_dup_db"], len(rep22i.Failed))
		for _, f := range rep22i.Failed {
			fmt.Printf("  失败 %s: %s\n", f.LawID, f.Reason)
		}
		fmt.Println("说明：例外条款机器确认用 openlaw-us -auto-confirm（本通道已登记）。")
		return
	}

	if *Ny35Collect || *Ny35Ingest {
		key := *nyKey
		if key == "" {
			key = os.Getenv(ingest.UNYEnvAPIKey)
		}
		u := &ingest.UNYLegislation{DataDir: *dataDir, DB: db, APIKey: key,
			Policy: ingest.FetchPolicy{Timeout: *timeout}, MinInterval: *delay}
		if *Ny35Collect {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer cancel()
			rep, err := ingest.RunNYCollectFull(ctx, u, ingest.NYNonCodifiedLaws)
			if rep != nil && *asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(rep)
			}
			if err != nil {
				fatal(err)
			}
			if *asJSON {
				return
			}
			fmt.Printf("纽约州法非合并型采证（%d 部，采集日 %s）：新采 %d，复用 %d，共 %.1f MB，条文节点 %d\n",
				rep.Docs, rep.CollectedDate, rep.Downloaded, rep.FromCache, float64(rep.Bytes)/(1<<20), rep.Sections)
			for _, f := range rep.Failed {
				fmt.Printf("  失败 %s: %s\n", f.LawID, f.Reason)
			}
			if rep.Partial {
				fmt.Println("partial：中断/失败如实保留已留证部分，重跑自动补缺口")
			}
			fmt.Println("说明：入库用 openlaw-us -ny-ingest-noncodified（默认离线读留证）。")
			return
		}
		// -ny-ingest-noncodified
		rep35, err := ingest.RunNYNonCodifiedIngest(*dataDir, db, ingest.NYNonCodifiedLaws,
			ingest.NYIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep35); err != nil {
				fatal(err)
			}
			return
		}
		if rep35.DryRun {
			fmt.Printf("dry-run 应入库 %d 法（条文 %d 条），未入库（去掉 -dry-run 执行导入）\n", rep35.Counts["dry_run"], rep35.Articles)
			return
		}
		fmt.Printf("非合并型入库 %d 法（条文 %d 条）；跳过 已存在 %d；失败 %d\n",
			rep35.Imported, rep35.Articles, rep35.Counts["skip_dup_db"], len(rep35.Failed))
		for _, f := range rep35.Failed {
			fmt.Printf("  失败 %s: %s\n", f.LawID, f.Reason)
		}
		for _, s := range rep35.Skipped {
			fmt.Printf("  跳过 %s: %s\n", s.LawID, s.Reason)
		}
		fmt.Println("说明：例外条款机器确认用 openlaw-us -auto-confirm（本通道已登记）。")
		return
	}

	if *NyFullCollect || *NyFullIngest {
		key := *nyKey
		if key == "" {
			key = os.Getenv(ingest.UNYEnvAPIKey)
		}
		u := &ingest.UNYLegislation{DataDir: *dataDir, DB: db, APIKey: key,
			Policy: ingest.FetchPolicy{Timeout: *timeout}, MinInterval: *delay}
		if *NyFullCollect {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
			defer cancel()
			rep, err := ingest.RunNYCollectFull(ctx, u, ingest.NYFullLaws)
			if rep != nil && *asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(rep)
			}
			if err != nil {
				fatal(err)
			}
			if *asJSON {
				return
			}
			fmt.Printf("纽约州法全量采证（法典 %d 部，采集日 %s）：新采 %d，复用 %d，共 %.1f MB，条文节点 %d\n",
				rep.Docs, rep.CollectedDate, rep.Downloaded, rep.FromCache, float64(rep.Bytes)/(1<<20), rep.Sections)
			for _, f := range rep.Failed {
				fmt.Printf("  失败 %s: %s\n", f.LawID, f.Reason)
			}
			if rep.Partial {
				fmt.Println("partial：中断/失败如实保留已留证部分，重跑自动补缺口")
			}
			fmt.Printf("留证目录：%s（只追加）\n", filepath.Join(*dataDir, "incoming", "us", "NY", "trees"))
			fmt.Println("说明：入库用 openlaw-us -ny-ingest-full（默认离线读留证）。")
			return
		}
		// -ny-ingest-full
		rep, err := ingest.RunNYFullIngest(*dataDir, db, ingest.NYFullLaws,
			ingest.NYIngestOptions{DryRun: *dryRun})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		if rep.DryRun {
			fmt.Printf("dry-run 应入库 %d 法（条文 %d 条），未入库（去掉 -dry-run 执行导入）\n", rep.Counts["dry_run"], rep.Articles)
			return
		}
		fmt.Printf("入库 %d 法（含同日重建 %d，条文 %d 条）；跳过 已存在 %d；失败 %d\n",
			rep.Imported, rep.Rebuilt, rep.Articles, rep.Counts["skip_dup_db"], len(rep.Failed))
		for _, f := range rep.Failed {
			fmt.Printf("  失败 %s: %s\n", f.LawID, f.Reason)
		}
		fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		return
	}

	if *autoConfirm {
		rep, err := ingest.RunAutoConfirm(*dataDir, db, *dryRun)
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fatal(err)
			}
			return
		}
		if rep.DryRun {
			fmt.Printf("dry-run（不写入）：应确认 %d 件，例外 %d 件\n", rep.ConfirmedNew, rep.Exceptions)
			for _, ch := range rep.Channels {
				fmt.Printf("  %s：pending %d，应确认 %d，已确认 %d，例外 %d\n",
					ch.SourceType, ch.Pending, ch.ConfirmedNew, ch.Already, len(ch.Exceptions))
			}
			return
		}
		fmt.Printf("例外条款（官方结构化源）机器确认 %d 件；例外照旧待复核 %d 件；已确认零写入 %d 件\n",
			rep.ConfirmedNew, rep.Exceptions, rep.AlreadySum())
		for _, ch := range rep.Channels {
			fmt.Printf("  %-28s 确认 %5d｜已确认 %6d｜例外 %d\n", ch.SourceType, ch.ConfirmedNew, ch.Already, len(ch.Exceptions))
			for _, e := range ch.Exceptions {
				if len(ch.Exceptions) <= 20 {
					fmt.Printf("    例外 %s（%s）：%s\n", e.DocID, e.Exception, e.Reason)
				}
			}
		}
		fmt.Println("说明：机器署名逐件落 review_log（依据可回放）；例外类转人工 openlaw confirm。")
		return
	}

	if *ingestPath != "" {
		if *docID == "" {
			fatal(fmt.Errorf("-ingest 必须配 -doc-id（条目编号，如 us_ecfr_title12_2025）"))
		}
		res, err := ingest.RunUSLMImport(*dataDir, db, ingest.USLMImportOptions{
			XMLPath: *ingestPath, DocID: *docID, LawID: *lawID, Name: *lawName,
			Issuer: *issuer, EffectLevel: *level, VersionNo: *versionNo,
			EditionDate: *effective, PublishDate: *publishDate,
			SourceURL: *sourceURL, DryRun: *dryRun,
		})
		if err != nil {
			fatal(err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(res); err != nil {
				fatal(err)
			}
			return
		}
		fmt.Printf("标题        %s\n", res.Title)
		fmt.Printf("引注        %s\n", res.Citation)
		fmt.Printf("条文        %d 条（解析器 %s）\n", res.Articles, res.ParserVersion)
		if res.DryRun {
			fmt.Println("dry-run     未入库（去掉 -dry-run 执行导入）")
			return
		}
		fmt.Printf("条目        %s（law_id %s，待复核）\n", res.DocID, res.LawID)
		fmt.Printf("断链检查    %d 项问题\n", res.ChainIssues)
		fmt.Println("说明：新条目一律待复核——请在界面或 openlaw confirm 复核落判。")
		return
	}

	if *collection == "" {
		fatal(fmt.Errorf("-collection 必填（-list 可查收录集合）；全文导入用 -ingest <USLM XML>（批量包文件需自行解出）"))
	}

	u := &ingest.USGovinfo{
		DataDir:     *dataDir,
		DB:          db,
		Policy:      ingest.FetchPolicy{Timeout: *timeout},
		MinInterval: *delay,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if *bulk {
		// 全量留证按百级请求与百 MB 级下载计，预算按小时级；中断 = partial 如实。
		cancel()
		ctx, cancel = context.WithTimeout(context.Background(), 8*time.Hour)
		defer cancel()
		// FR 集合清单逐年混列嵌套索引与年度清单，走年度 zip 专用 runner。
		var rep *ingest.USBulkEvidence
		var err error
		if strings.EqualFold(*collection, "FR") {
			var years []string
			if *frYears != "" {
				for _, y := range strings.Split(*frYears, ",") {
					if y = strings.TrimSpace(y); y != "" {
						years = append(years, y)
					}
				}
			}
			rep, err = ingest.RunFRAnnualEvidenceYears(ctx, u, years)
		} else if strings.EqualFold(*collection, "PPP") {
			// PPP 集合清单 0 字节（实核 2026-12-31），走年度卷直取专用 runner。
			var years []string
			if *pppYears != "" {
				for _, y := range strings.Split(*pppYears, ",") {
					if y = strings.TrimSpace(y); y != "" {
						years = append(years, y)
					}
				}
			}
			rep, err = ingest.RunPPPEvidenceYears(ctx, u, years)
		} else {
			rep, err = ingest.RunUSBulkEvidence(ctx, u, *collection)
		}
		if rep != nil && *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rep)
		}
		if err != nil {
			if rep != nil && !*asJSON {
				fmt.Printf("集合 %s 留证中断（partial）：title 清单 %d（复用 %d），包下载 %d（复用 %d），失败 %d，取消 %d\n",
					rep.Collection, rep.TitleSitemaps, rep.TitleFromCache, rep.PkgDownloaded, rep.PkgFromCache, len(rep.Failed), rep.Cancelled)
			}
			fatal(err)
		}
		if *asJSON {
			return
		}
		fmt.Printf("集合 %s：title 清单 %d 份（复用 %d），现行包下载 %d 个（复用 %d），共 %.1f MB\n",
			rep.Collection, rep.TitleSitemaps, rep.TitleFromCache, rep.PkgDownloaded, rep.PkgFromCache, float64(rep.Bytes)/(1<<20))
		for _, f := range rep.Failed {
			fmt.Printf("  失败 %s: %s\n", f.URL, f.Reason)
		}
		fmt.Printf("留证目录：%s\n", filepath.Join(*dataDir, "incoming", "us", strings.ToUpper(*collection)))
		fmt.Println("说明：包已留证待解析入库；入库属写路径，需另行拍板后跑。")
		return
	}

	idx, err := u.FetchSitemapIndex(ctx, *collection)
	if err != nil {
		fatal(err)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(idx); err != nil {
			fatal(err)
		}
	} else {
		fmt.Printf("集合 %s：批量清单 %d 项\n", idx.Collection, len(idx.Locs))
		fmt.Printf("留证：%s（SHA-256 %s）\n", filepath.Join(*dataDir, idx.RawPath), idx.SHA256)
		shown := idx.Locs
		if len(shown) > 5 {
			shown = shown[:5]
		}
		for _, l := range shown {
			fmt.Println("  ", l)
		}
		if len(idx.Locs) > len(shown) {
			fmt.Printf("   …其余 %d 项见留证文件\n", len(idx.Locs)-len(shown))
		}
		fmt.Println("说明：清单已留证可核对；全文导入用 -ingest 指向批量包解出的 USLM 文件。")
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "openlaw-us:", err)
	os.Exit(1)
}

// printECFRItems 逐条清单只展示前 20 条，全量走 -json 报告。
func printECFRItems(items []ingest.ECFRPartResult) {
	shown := items
	if len(shown) > 20 {
		shown = shown[:20]
	}
	for _, s := range shown {
		fmt.Printf("  %s: %s\n", s.LawID, s.Reason)
	}
	if len(shown) < len(items) {
		fmt.Printf("  …其余 %d 条见 -json\n", len(items)-len(shown))
	}
}

// splitYears 逗号分隔年度串 → 切片（空串 → nil=全部年度）。
func splitYears(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
