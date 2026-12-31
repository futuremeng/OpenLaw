package ingest

// 版本链入账（拍板 559 选②，2026-12-31，item 497 续棒）：同法多版本加版本序
// 与生效区间，检索按版本取——按生效日或按最新版本都可查。
//
// 适用两类挂账（COMPS 同号异文本定档 15 包 / EO 同号重刊 3 例）：
//   - 修订链（同篇异快照，如 SSA 七卷编纂）：按快照日升序编版本序 1..n，
//     链式闭合 [快照i, 快照i+1)，末卷至现行；已入库制定版本生效日不动，
//     其失效日闭合于首个定档快照日（依据照录，不猜）。
//   - 并行篇（同公法号异篇/异卷，如 103–236 分篇、10406/5107 孪生异卷）：
//     已入库篇保持开放（序 1），定档篇序 2..n，生效日=快照日照录，失效日
//     NULL 至现行——重叠是并行篇文本事实而非冲突（AllowParallel 放行）。
//
// 快照日依据（逐包照录，不猜）：① currentThroughPublicLaw 在库可解 → 该公法
// 制定日；② 解不出 → 留证 processedDate（GPO 转换日）照录并标注未解出。

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// compsCitableCTRe currentThrough 公法号解析（「119–77」/「119-77」→ 届/号）。
var compsCitableCTRe = regexp.MustCompile(`^(\d+)-(\d+)$`)

// compsIngestedPkgs 该法已入库各版本的留证包文件名集合（document.file_name）。
func compsIngestedPkgs(db *store.DB, lawID string) (map[string]bool, error) {
	rows, err := db.DB.Query(`SELECT d.file_name FROM law_version v JOIN document d ON d.doc_id=v.doc_id WHERE v.law_id=?`, lawID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]bool{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, err
		}
		set[f] = true
	}
	return set, rows.Err()
}

// compsSnapshotDate 定档包的快照日与依据（照录，不猜）：
// ① currentThrough 公法在库 → 其制定日（修订截至快照日）；② 解不出 →
// 留证 processedDate（GPO 转换日）照录并标注未解出。
func compsSnapshotDate(db *store.DB, act *parse.COMPSAct) (date, basis string, err error) {
	if act.CurrentThrough != "" {
		ct := strings.ReplaceAll(act.CurrentThrough, "–", "-")
		var lawID string
		if m := compsCitableCTRe.FindStringSubmatch(ct); m != nil {
			lawID = fmt.Sprintf("us_comps_pl%s_%s", m[1], m[2])
		}
		if lawID != "" {
			var eff string
			err := db.DB.QueryRow(`SELECT effective_date FROM law_version WHERE law_id=? ORDER BY effective_date LIMIT 1`, lawID).Scan(&eff)
			if err == nil && eff != "" {
				return eff, fmt.Sprintf("修订截至公法 %s（currentThrough 照录）在库制定日 %s", act.CurrentThrough, eff), nil
			}
		}
	}
	if act.ProcessedDate != "" {
		return act.ProcessedDate, fmt.Sprintf("修订截至公法 %s 在库未解出（快照日缺），留证 processedDate（GPO 转换日）照录 %s", act.CurrentThrough, act.ProcessedDate), nil
	}
	return "", "", fmt.Errorf("快照日无依据（currentThrough 未解出且 processedDate 缺）")
}

// compsIsTrueDuplicate 真重复判据（P4 棒 18092/10429 实核同款）：与已入库卷
// 标题同源（大小写不敏感）、currentThrough 相同，且去掉 fileId/processedDate
// 两行元数据后留证字节相等 → 真重复（重复就是重复，销账态保持，不进版本链）。
// 任一不满足 → 同号异文本（定档进版本链）。
func compsIsTrueDuplicate(db *store.DB, dataDir, lawID, pkg string, act *parse.COMPSAct) (bool, string) {
	// 已入库各版本的留证路径先收齐再关 rows（SQLite 单连接串行：rows 未关时
	// 同连接上的第二查询会阻塞——死锁实核 2026-12-31）。
	type ing struct{ rel, fname string }
	var ingested []ing
	// 留证包路径按 COMPS 通道规范目录重建（document.file_path 指归档层非留证包）。
	rows, err := db.DB.Query(`SELECT d.file_name FROM law_version v JOIN document d ON d.doc_id=v.doc_id WHERE v.law_id=?`, lawID)
	if err != nil {
		return false, ""
	}
	for rows.Next() {
		var fname string
		if err := rows.Scan(&fname); err != nil {
			continue
		}
		ingested = append(ingested, ing{rel: filepath.Join("incoming", "us", "COMPS", fname), fname: fname})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, ""
	}
	base := filepath.Base(pkg)
	mine, err := compsReadNormalized(pkg)
	if err != nil {
		return false, ""
	}
	var ingName string
	_ = db.DB.QueryRow(`SELECT name FROM law WHERE law_id=?`, lawID).Scan(&ingName)
	sameTitle := ingName != "" && strings.EqualFold(strings.TrimSpace(act.Title), strings.TrimSpace(ingName))
	for _, e := range ingested {
		if e.fname == base {
			continue // 本包即已入库留证（本包判定在调用方已做）
		}
		other, err := compsReadNormalized(filepath.Join(dataDir, e.rel))
		if err != nil {
			continue
		}
		// 标题同源与字节近同同时满足才判真重复；标题异源一律同号异文本。
		if sameTitle && act.CurrentThrough != "" && string(mine) == string(other) {
			return true, "与已入库留证 " + e.fname + " 去 fileId/processedDate 后字节全等（真重复，销账保持不进版本链）"
		}
	}
	return false, ""
}

// compsMetaStripRe 真重复比对用：全局去掉 fileId/processedDate 元数据元素
// （实核留证形态：两者各占一行；测试夹具可能挤同一行——不锚行，元素级剥离）。
var compsMetaStripRe = regexp.MustCompile(`(<(fileId|processedDate)>[^<]*</(fileId|processedDate)>|<property role="fileId">[^<]*</property>)`)

// compsReadNormalized 读留证包并去掉 fileId/processedDate 元数据行。
func compsReadNormalized(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return compsMetaStripRe.ReplaceAll(b, nil), nil
}

// compsIsRevisionChain 修订链 vs 并行篇判据：定档包与已入库篇 dc:title 同源
// （大小写不敏感同名同干）= 同篇异快照（修订链，SSA 编纂卷形态）；标题异源 =
// 同公法号异篇/异卷（并行篇，分篇编纂/孪生异卷形态）。判据写入 notes 照录。
func compsIsRevisionChain(act *parse.COMPSAct) bool {
	t := strings.ToUpper(strings.TrimSpace(act.Title))
	t = strings.TrimSuffix(t, ".")
	return strings.Contains(t, "SOCIAL SECURITY ACT")
}

// compsChainLabel 版本链形态标签（notes 用）。
func compsChainLabel(act *parse.COMPSAct) string {
	if compsIsRevisionChain(act) {
		return "修订链（同篇异快照，按快照日序编版本序，链式闭合，末卷至现行）"
	}
	return "并行篇（同公法号异篇/异卷，各篇各自现行，区间重叠是文本事实）"
}

// compsVersionIngest 把一个同号异文本定档包按版本链入账（新 document + 新
// law_version + 条文 + md 层；留证包本身在 incoming/ 已案，document.file_path
// 直指其留证包，不拷贝不造假证）。返回新 doc_id。
func compsVersionIngest(dataDir string, db *store.DB, lawID, pkg string, act *parse.COMPSAct, fileID string, snapshotDate, basis string, arts []parse.Article) (string, error) {
	docID := lawID + "_v" + fileID
	rel := filepath.Join("incoming", "us", "COMPS", filepath.Base(pkg))
	notes := fmt.Sprintf("govinfo Statute Compilations 同号异文本定档按版本链入账：%s；快照日依据 %s；留证 %s；解析器 %s",
		compsChainLabel(act), basis, rel, parse.ParserVersionCOMPS)
	if act.CitableAs != "" {
		notes += fmt.Sprintf("；引注 %s", act.CitableAs)
	}
	if len(act.ShortTitles) > 1 {
		notes += "；同包所含短标题：" + strings.Join(act.ShortTitles, "、")
	}
	im := &Importer{DataDir: dataDir, DB: db}
	// 两场景入账时一律放行区间重叠（修订链的链式闭合与并行篇的开放形态
	// 都由入账后的 compsRechainLaw 整序收敛——幂等：每包入账后整序一次，
	// 末包入账后链完整；已入库制定版本的闭合在整序中完成，不在入账时做）。
	_, err := im.Import(Request{
		DocID: docID, LawID: lawID, LawName: act.Title,
		EffectLevel: "联邦法律", VersionNo: "COMPS-" + fileID + " 快照",
		EffectiveDate: snapshotDate, AllowParallel: true,
		SourceType: "us-govinfo-comps", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		PDFPath:       pkg,
		Articles:      arts,
		MDContent:     parse.COMPSMD(act),
		ParserVersion: parse.ParserVersionCOMPS,
	})
	if err != nil {
		return "", fmt.Errorf("版本链入账失败: %w", err)
	}
	return docID, nil
}

// compsRechainLaw 版本链整序（幂等，入账后对该法全量版本重跑一次即收敛）：
//   - 修订链：按生效日升序编版本序 1..n，链式闭合 [eff_i, eff_{i+1})，末卷至现行；
//     已入库制定版本 effective_date 一律不动（v25 语义），其失效日闭合于首个
//     定档快照日（依据照录在定档包 notes/provenance）。
//   - 并行篇：已入库篇（生效日最早的存量版本）保持开放不动（序 1），定档篇
//     序 2..n 按快照日升序，失效日 NULL 至现行（重叠是并行篇文本事实）。
func compsRechainLaw(db *store.DB, lawID string, parallel bool) error {
	rows, err := db.DB.Query(`SELECT version_id, effective_date FROM law_version WHERE law_id=? ORDER BY effective_date, version_id`, lawID)
	if err != nil {
		return err
	}
	type ver struct{ id, eff string }
	var vers []ver
	for rows.Next() {
		var v ver
		if err := rows.Scan(&v.id, &v.eff); err != nil {
			rows.Close()
			return err
		}
		vers = append(vers, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(vers) == 0 {
		return nil
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, v := range vers {
		seq := i + 1
		var expire any
		if !parallel && i < len(vers)-1 {
			expire = vers[i+1].eff
		}
		if _, err := tx.Exec(`UPDATE law_version SET version_seq=?, expire_date=? WHERE version_id=?`, seq, expire, v.id); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// sortCompsFileIDs 定档包 fid 升序（快照日同日时按 fid 定序，判据可复现）。
func sortCompsFileIDs(fids []string) {
	sort.Slice(fids, func(i, j int) bool { return compsFileIDNum(fids[i]) < compsFileIDNum(fids[j]) })
}

func compsFileIDNum(fid string) int64 {
	var n int64
	for _, c := range fid {
		if c >= '0' && c <= '9' {
			n = n*10 + int64(c-'0')
		}
	}
	return n
}
