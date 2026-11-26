// refstore.go 僵尸引用审计的落库与落判路径（docs/design-stale-ref-audit.md §6.4，P2）。
// 桌面端与 CLI 必须共用这里——桌面端不是第二条写路径（AGENTS.md 架构纪律）。
//
// 纪律（与 ingest/region.go 同构）：
//   - 机器重跑只 upsert 机器列（kind/hint/defect/存在性），WHERE reviewer IS NULL 护栏
//     保护人工结论——重跑绝不推翻已落判的 flag；
//   - 人工落判必须署名（复核人）+ 结论依据，逐笔写 ref_flag_log；机器写入 actor 固定
//     openlaw-refcheck 且 reviewer 留空（界面据此显示「待复核」）；
//   - 批量先干跑计数（RefReviewMatch），执行时把预览数带回（expected），数变了即中止；
//   - -undo 按批次撤机器写入：只删仍是机器建议（reviewer IS NULL）的行，
//     审计日志与被人工落判的行绝不清除。
package validate

import (
	"crypto/sha1"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// 落判结论（UI 与库层共用一份取值，避免各处自造说法）。
const (
	RefVerdictDefect        = "defect"         // 真实缺陷：该回头改的是引用方文本
	RefVerdictIntended      = "intended"       // 预期内：过渡条款、时间错位引用
	RefVerdictFalsePositive = "false_positive" // 解析误报：引文中的引文等
	RefVerdictReset         = "reset"          // 清除落判，回到待复核
)

// RefActorMachine ref_flag_log.actor：机器写入的固定署名（非人工，不得冒充复核人）。
const RefActorMachine = "openlaw-refcheck"

// RefBulkLimit 批量落判上限（与 RegionBulkLimit 同纪律）。
const RefBulkLimit = 500

// refFlagIDFor 与 refcheck.go 内 flag_id 同一算式（落判路径按证书原样入库，
// 此处仅兜底校验：证书缺 flag_id 时按同一 key 重算）。
func refFlagIDFor(articleID, lawID, mark, kind string) string {
	sum := sha1.Sum([]byte(articleID + "|" + lawID + "|" + mark + "|" + kind))
	return fmt.Sprintf("%x", sum[:])[:12]
}

// RefApplySummary 机器 upsert 的结果。Kept = 已有人工结论、本次原样保留的行数。
type RefApplySummary struct {
	BatchID  string `json:"batch_id"`
	Inserted int    `json:"inserted"`
	Updated  int    `json:"updated"`
	Kept     int    `json:"kept"`
}

// RefReviewSummary 落判计数（缺陷/预期内/误报/清除）。
type RefReviewSummary struct {
	Defect        int `json:"defect"`
	Intended      int `json:"intended"`
	FalsePositive int `json:"false_positive"`
	Reset         int `json:"reset"`
}

// RefTableStats 审计表统计（落判口径的头条数字；机跑阶段只能报候选）。
type RefTableStats struct {
	Total         int `json:"total"`
	Pending       int `json:"pending"`
	Defect        int `json:"defect"`
	Intended      int `json:"intended"`
	FalsePositive int `json:"false_positive"`
}

// RefFlagState 已入库 flag 的落判状态（merge 展示用）。
type RefFlagState struct {
	Kind       string
	Verdict    string // 空 = 待复核
	Reviewer   string
	Reason     string
	ReviewedAt string
}

func refNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// RefApply 机器 upsert flag（-apply；调用方负责先出报告给用户看过）。
// 已落判行（reviewer 非空）只保留不动；新行写机器列并记 suggest 审计（可整批 -undo）。
func RefApply(db *store.DB, flags []RefFlag) (*RefApplySummary, error) {
	batchID := fmt.Sprintf("refcheck-%s", time.Now().UTC().Format("20060102T150405Z"))
	now := time.Now().UTC().Format(time.RFC3339)
	sum := &RefApplySummary{BatchID: batchID}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, fl := range flags {
		if fl.FlagID == "" {
			return nil, fmt.Errorf("证书缺 flag_id（%s→%s），拒绝入库", fl.Citing.ArticleID, fl.Kind)
		}
		var reviewer sql.NullString
		if err := tx.QueryRow(`SELECT reviewer FROM ref_flag WHERE flag_id=?`, fl.FlagID).Scan(&reviewer); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("查询 flag %s 失败: %w", fl.FlagID, err)
		} else if err == nil && reviewer.Valid && reviewer.String != "" {
			sum.Kept++ // 已有人工结论：机器列也不得覆盖（重跑不推翻人工，§6.4）
			continue
		}
		res, err := tx.Exec(`UPDATE ref_flag SET kind=?, hint=?, defect=?, citing_article_id=?,
			cited_law_id=?, written_name=?, written_article_no=?, corpus_release=?
			WHERE flag_id=? AND reviewer IS NULL`,
			fl.Kind, refNull(fl.Hint), boolInt(fl.Defect), fl.Citing.ArticleID,
			refNull(fl.Cited.LawID), fl.Cited.WrittenName, refNull(fl.Cited.WrittenArticleNo),
			fl.Tool.CorpusRelease, fl.FlagID)
		if err != nil {
			return nil, fmt.Errorf("刷新 flag 失败（%s）: %w", fl.FlagID, err)
		}
		if aff, _ := res.RowsAffected(); aff == 1 {
			sum.Updated++
			continue
		}
		if _, err := tx.Exec(`INSERT INTO ref_flag(flag_id,kind,hint,defect,citing_article_id,
			cited_law_id,written_name,written_article_no,corpus_release)
			VALUES(?,?,?,?,?,?,?,?,?)`,
			fl.FlagID, fl.Kind, refNull(fl.Hint), boolInt(fl.Defect), fl.Citing.ArticleID,
			refNull(fl.Cited.LawID), fl.Cited.WrittenName, refNull(fl.Cited.WrittenArticleNo),
			fl.Tool.CorpusRelease); err != nil {
			return nil, fmt.Errorf("写入 flag 失败（%s）: %w", fl.FlagID, err)
		}
		if _, err := tx.Exec(`INSERT INTO ref_flag_log(flag_id,kind,action,source,actor,batch_id,created_at)
			VALUES(?,?, 'suggest','auto',?,?,?)`,
			fl.FlagID, fl.Kind, RefActorMachine, batchID, now); err != nil {
			return nil, fmt.Errorf("写 flag 审计失败（%s）: %w", fl.FlagID, err)
		}
		sum.Inserted++
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return sum, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// RefUndo 撤销某批次的机器写入。apply=false 只计数（干跑）。
// 只删仍是机器建议的行（reviewer IS NULL）——已人工落判的绝不清除；
// ref_flag_log 的审计历史保留（flag_id 不带外键即为此）。
func RefUndo(db *store.DB, batchID string, apply bool) (int, error) {
	rows, err := db.Query(`SELECT r.flag_id FROM ref_flag_log r JOIN ref_flag f ON f.flag_id = r.flag_id
		WHERE r.batch_id = ? AND r.action = 'suggest' AND f.reviewer IS NULL`, batchID)
	if err != nil {
		return 0, fmt.Errorf("查询批次失败: %w", err)
	}
	var targets []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		targets = append(targets, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if !apply {
		return len(targets), nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, id := range targets {
		res, err := tx.Exec(`DELETE FROM ref_flag WHERE flag_id=? AND reviewer IS NULL`, id)
		if err != nil {
			return 0, fmt.Errorf("撤销失败（%s）: %w", id, err)
		}
		if aff, _ := res.RowsAffected(); aff == 1 {
			n++
			if _, err := tx.Exec(`INSERT INTO ref_flag_log(flag_id,action,source,actor,batch_id,reason,created_at)
				VALUES(?, 'undo','auto',?,?,?,?)`,
				id, RefActorMachine, batchID, "撤销批次 "+batchID, now); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}

// RefVerdicts 读全表落判状态（引用审计面板把在机结果与本机结论合并展示用）。
// 表不存在（v11 及更早语料）时返回空 map——引用审计按「本机尚未记录」如实处理。
func RefVerdicts(db *store.DB) (map[string]RefFlagState, error) {
	rows, err := db.Query(`SELECT flag_id, kind, COALESCE(verdict,''), COALESCE(reviewer,''),
		COALESCE(reason,''), COALESCE(reviewed_at,'') FROM ref_flag`)
	if err != nil {
		return nil, fmt.Errorf("读取落判状态失败: %w", err)
	}
	defer rows.Close()
	out := map[string]RefFlagState{}
	for rows.Next() {
		var id string
		var st RefFlagState
		if err := rows.Scan(&id, &st.Kind, &st.Verdict, &st.Reviewer, &st.Reason, &st.ReviewedAt); err != nil {
			return nil, err
		}
		out[id] = st
	}
	return out, rows.Err()
}

// RefJudge 逐条/小批人工落判：按证书写入机器列 + 落判列 + 审计，全部同一事务。
// 行不存在时连机器列一并落判写入（人工落判是 flag 进入审计表的正当入口之一）。
// 复核人与结论依据必填；reset = 清除落判回到待复核（署名进审计，行内署名清空）。
func RefJudge(db *store.DB, certs []RefFlag, verdict, reviewer, reason string) (*RefReviewSummary, error) {
	if !validRefVerdict(verdict) {
		return nil, fmt.Errorf("引用落判结论不合法: %q（须 defect|intended|false_positive|reset）", verdict)
	}
	if reviewer == "" || reason == "" {
		return nil, errors.New("引用落判必须填写复核人与结论依据")
	}
	if len(certs) == 0 {
		return nil, errors.New("未选择条目")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	sum := &RefReviewSummary{}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, fl := range certs {
		var cur string
		err := tx.QueryRow(`SELECT COALESCE(verdict,'') FROM ref_flag WHERE flag_id=?`, fl.FlagID).Scan(&cur)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("查询 flag %s 失败: %w", fl.FlagID, err)
		}
		action := "verdict"
		if verdict == RefVerdictReset {
			action = "reset"
		}
		if verdict == RefVerdictReset {
			res, err := tx.Exec(`UPDATE ref_flag SET verdict=NULL, reviewer=NULL, reason=NULL, reviewed_at=NULL
				WHERE flag_id=?`, fl.FlagID)
			if err != nil {
				return nil, fmt.Errorf("清除落判失败（%s）: %w", fl.FlagID, err)
			}
			if aff, _ := res.RowsAffected(); aff == 0 {
				return nil, fmt.Errorf("flag %s 不在审计表内，无需清除", fl.FlagID)
			}
			sum.Reset++
		} else {
			res, err := tx.Exec(`UPDATE ref_flag SET verdict=?, reviewer=?, reason=?, reviewed_at=?
				WHERE flag_id=?`, verdict, reviewer, reason, now, fl.FlagID)
			if err != nil {
				return nil, fmt.Errorf("落判失败（%s）: %w", fl.FlagID, err)
			}
			if aff, _ := res.RowsAffected(); aff == 0 {
				if _, err := tx.Exec(`INSERT INTO ref_flag(flag_id,kind,hint,defect,citing_article_id,
					cited_law_id,written_name,written_article_no,corpus_release,verdict,reviewer,reason,reviewed_at)
					VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
					fl.FlagID, fl.Kind, refNull(fl.Hint), boolInt(fl.Defect), fl.Citing.ArticleID,
					refNull(fl.Cited.LawID), fl.Cited.WrittenName, refNull(fl.Cited.WrittenArticleNo),
					fl.Tool.CorpusRelease, verdict, reviewer, reason, now); err != nil {
					return nil, fmt.Errorf("落判写入失败（%s）: %w", fl.FlagID, err)
				}
			}
			switch verdict {
			case RefVerdictDefect:
				sum.Defect++
			case RefVerdictIntended:
				sum.Intended++
			case RefVerdictFalsePositive:
				sum.FalsePositive++
			}
		}
		to := verdict
		if verdict == RefVerdictReset {
			to = ""
		}
		if _, err := tx.Exec(`INSERT INTO ref_flag_log(flag_id,kind,action,from_verdict,to_verdict,source,actor,reason,created_at)
			VALUES(?,?,?,?,?,'manual',?,?,?)`,
			fl.FlagID, fl.Kind, action, cur, refNull(to), reviewer, reason, now); err != nil {
			return nil, fmt.Errorf("写 flag 审计失败（%s）: %w", fl.FlagID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return sum, nil
}

func validRefVerdict(v string) bool {
	switch v {
	case RefVerdictDefect, RefVerdictIntended, RefVerdictFalsePositive, RefVerdictReset:
		return true
	}
	return false
}

// RefReviewMatch 批量落判干跑：只计数（审计表内待复核行；kind 空 = 全部）。
func RefReviewMatch(db *store.DB, kind string) (int, error) {
	q := `SELECT count(*) FROM ref_flag WHERE verdict IS NULL AND reviewer IS NULL`
	args := []any{}
	if kind != "" {
		q += ` AND kind=?`
		args = append(args, kind)
	}
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// RefReviewBulk 批量落判执行：先重数，与预览数不符即中止（不拿旧计数当授权）。
// 只动待复核且无人工署名的行——与机器写入同一道 reviewer IS NULL 护栏。
func RefReviewBulk(db *store.DB, kind, verdict, reviewer, reason string, expected int) (*RefReviewSummary, error) {
	if !validRefVerdict(verdict) || verdict == RefVerdictReset {
		return nil, fmt.Errorf("批量落判结论不合法: %q（reset 只用于逐条清除）", verdict)
	}
	if reviewer == "" || reason == "" {
		return nil, errors.New("批量落判必须填写复核人与结论依据")
	}
	n, err := RefReviewMatch(db, kind)
	if err != nil {
		return nil, err
	}
	if n != expected {
		return nil, fmt.Errorf("影响范围已变化（预览 %d 条，实际 %d 条），请重新查看范围后再执行", expected, n)
	}
	if n > RefBulkLimit {
		return nil, fmt.Errorf("一次最多批量处理 %d 条（当前 %d 条），请缩小范围或分批复核", RefBulkLimit, n)
	}
	rows, err := db.Query(`SELECT flag_id, kind FROM ref_flag
		WHERE verdict IS NULL AND reviewer IS NULL`+kindCond(kind), refArgs(kind)...)
	if err != nil {
		return nil, err
	}
	type target struct{ flagID, kind string }
	var targets []target
	for rows.Next() {
		var x target
		if err := rows.Scan(&x.flagID, &x.kind); err != nil {
			rows.Close()
			return nil, err
		}
		targets = append(targets, x)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	sum := &RefReviewSummary{}
	for _, x := range targets {
		res, err := tx.Exec(`UPDATE ref_flag SET verdict=?, reviewer=?, reason=?, reviewed_at=?
			WHERE flag_id=? AND verdict IS NULL AND reviewer IS NULL`,
			verdict, reviewer, reason, now, x.flagID)
		if err != nil {
			return nil, fmt.Errorf("批量落判失败（%s）: %w", x.flagID, err)
		}
		if aff, _ := res.RowsAffected(); aff == 1 {
			switch verdict {
			case RefVerdictDefect:
				sum.Defect++
			case RefVerdictIntended:
				sum.Intended++
			case RefVerdictFalsePositive:
				sum.FalsePositive++
			}
			if _, err := tx.Exec(`INSERT INTO ref_flag_log(flag_id,kind,action,from_verdict,to_verdict,source,actor,reason,created_at)
				VALUES(?,?, 'verdict',NULL,?,'manual',?,?,?)`,
				x.flagID, x.kind, verdict, reviewer, reason, now); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return sum, nil
}

func kindCond(kind string) string {
	if kind == "" {
		return ""
	}
	return ` AND kind=?`
}

func refArgs(kind string) []any {
	if kind == "" {
		return nil
	}
	return []any{kind}
}

// RefStats 审计表统计（面板头条数字；缺陷数以人工落判为准）。
func RefStats(db *store.DB) (RefTableStats, error) {
	var s RefTableStats
	err := db.QueryRow(`SELECT count(*),
		COALESCE(SUM(CASE WHEN verdict IS NULL THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verdict='defect' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verdict='intended' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verdict='false_positive' THEN 1 ELSE 0 END),0)
		FROM ref_flag`).
		Scan(&s.Total, &s.Pending, &s.Defect, &s.Intended, &s.FalsePositive)
	if err != nil {
		return RefTableStats{}, fmt.Errorf("读取审计表统计失败: %w", err)
	}
	return s, nil
}

// RefLog 单条 flag 的审计记录（复核记录列展示，最新在前）。
func RefLog(db *store.DB, flagID string) ([]string, error) {
	rows, err := db.Query(`SELECT action, source, actor, COALESCE(from_verdict,''),
		COALESCE(to_verdict,''), COALESCE(reason,''), created_at
		FROM ref_flag_log WHERE flag_id=? ORDER BY log_id DESC LIMIT 50`, flagID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var action, source, actor, from, to, reason, at string
		if err := rows.Scan(&action, &source, &actor, &from, &to, &reason, &at); err != nil {
			return nil, err
		}
		line := fmt.Sprintf("%s｜%s｜%s", at, refActionText(action), actor)
		if to != "" {
			line += "：" + refVerdictText(from) + "→" + refVerdictText(to)
		}
		if reason != "" {
			line += "（" + reason + "）"
		}
		out = append(out, line)
	}
	return out, rows.Err()
}

func refActionText(a string) string {
	switch a {
	case "suggest":
		return "机器写入"
	case "verdict":
		return "人工落判"
	case "reset":
		return "清除落判"
	case "undo":
		return "撤销批次"
	}
	return a
}

func refVerdictText(v string) string {
	switch v {
	case RefVerdictDefect:
		return "真实缺陷"
	case RefVerdictIntended:
		return "预期内"
	case RefVerdictFalsePositive:
		return "误报"
	case "":
		return "待复核"
	}
	return v
}
