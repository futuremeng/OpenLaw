// 法名别名人工登记（OL-4 写路径，人工复核纪律）。构建路径（BuildLawAliases）只镜像
// 语料内可溯源信息；本路径承接人工核对过的「引用名 → 法规编号」映射（缺法管线
// worksheet 行）。纪律：
//   - 机器不裁决：登记必须人工署名（apply 时 reviewer 必填，否则报错且不写）；
//     每行的结论依据逐条写入 alias_log（v13 审计：谁、何时、依据什么登记了什么）；
//   - 默认干跑（只出「将会」计数与拒绝清单），-apply 才写库；写入在单事务内，
//     半途失败整批回滚，不得出现「law_alias 写了、alias_log 没写」的半截状态；
//   - 别名按 NormalizeLawName 规范化入库，与解析路径同口径——引用原文写法原样保留
//     （书名号变体 〈〉/<> 不被规范化剥除，登记与解析同写法才命中，不做猜测改写）；
//   - 与语料既有名称/简称冲突或已被其他法规占用的别名一律拒绝并列明原因，
//     由人工改判后再登记；同一映射重复登记幂等跳过。
package validate

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// ManualAliasRow 人工确认 worksheet 的一行：引用名 → 法规编号 + 结论依据。
type ManualAliasRow struct {
	AliasRaw string // 引用名原文写法（登记时按解析同口径规范化）
	LawID    string
	Basis    string // 人工结论依据（入 alias_log.reason；空 = 未填依据，如实登记）
}

// AliasRegisterRow 登记报告逐行结果。Status 如实口径：will_add（apply=false 时「将会新增」）
// | already | rejected:* | error:*。
type AliasRegisterRow struct {
	Alias  string `json:"alias"`
	LawID  string `json:"law_id"`
	Basis  string `json:"basis,omitempty"`
	Status string `json:"status"`
}

// AliasRegisterReport 登记报告。Applied=false 表示干跑（计数为「将会」口径）。
type AliasRegisterReport struct {
	Reviewer string             `json:"reviewer,omitempty"`
	Total    int                `json:"total"`
	Added    int                `json:"added"`
	Already  int                `json:"already"` // 同名同号已登记：幂等跳过，不重复写
	Rejected int                `json:"rejected"`
	Rows     []AliasRegisterRow `json:"rows,omitempty"`
	Applied  bool               `json:"applied"`
}

// RegisterManualAliases 登记一批人工确认的「引用名 → 法规」映射。apply=false 绝不写库。
// apply=true 时 reviewer 必须署名（人工复核纪律：未署名拒绝执行，机器不代签）。
// 逐行规则（拒绝都在报告里列明原因，不改判不重试）：
//
//	① 引用名规范化后为空、法规编号为空、编号不在法规库 → 拒；
//	② 引用名命中语料既有 name/short_name → 拒（指向本法 = 冗余无需登记；
//	   指向他法 = 名称冲突，登记后解析会按名称优先命中他法，构成误导）；
//	③ 别名已在 law_alias：指向同一法规 = 幂等跳过；指向名称不同的法规 = 并列冲突拒；
//	   指向语料内同名的另一部法规（同名多法）允许并列登记——解析层仍并列候选交人工，
//	   不得静默丢掉另一候选；
//	④ 其余 = 新增（law_alias source=manual-review + alias_log action=add 单事务写入）。
func RegisterManualAliases(db *store.DB, rows []ManualAliasRow, reviewer string, apply bool) (*AliasRegisterReport, error) {
	rep := &AliasRegisterReport{Reviewer: strings.TrimSpace(reviewer), Total: len(rows)}
	if apply && rep.Reviewer == "" {
		return nil, errors.New("写入登记必须人工署名（-reviewer 姓名）：机器不裁决，也不代签")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	type pending struct {
		alias, lawID, basis string
	}
	var writes []pending

	for _, row := range rows {
		out := AliasRegisterRow{LawID: strings.TrimSpace(row.LawID), Basis: strings.TrimSpace(row.Basis)}
		out.Alias = NormalizeLawName(row.AliasRaw)
		switch {
		case out.Alias == "":
			out.Status = "rejected: 引用名为空"
		case out.LawID == "":
			out.Status = "rejected: 法规编号为空"
		default:
			kind, detail, err := registerRowVerdict(db, out.Alias, out.LawID)
			if err != nil {
				return nil, err
			}
			switch kind {
			case "":
				out.Status = "will_add"
				writes = append(writes, pending{out.Alias, out.LawID, out.Basis})
			case "already":
				out.Status = "already: " + detail
			default:
				out.Status = "rejected: " + detail
			}
		}
		switch {
		case strings.HasPrefix(out.Status, "rejected"):
			rep.Rejected++
		case strings.HasPrefix(out.Status, "already"):
			rep.Already++
		case out.Status == "will_add":
			rep.Added++
		}
		rep.Rows = append(rep.Rows, out)
	}

	if apply && len(writes) > 0 {
		tx, err := db.Begin()
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		for _, w := range writes {
			if _, err := tx.Exec(`INSERT INTO law_alias(alias, law_id, source, source_article_id, built_at)
				VALUES(?,?,?,NULL,?)`, w.alias, w.lawID, AliasSourceManual, now); err != nil {
				return nil, fmt.Errorf("写入别名失败（%s → %s）: %w", w.alias, w.lawID, err)
			}
			if _, err := tx.Exec(`INSERT INTO alias_log(alias, law_id, action, source, actor, reason, created_at)
				VALUES(?,?,'add',?,?,?,?)`, w.alias, w.lawID, AliasSourceManual, rep.Reviewer,
				nilIfEmpty(w.basis), now); err != nil {
				return nil, fmt.Errorf("写入登记审计失败（%s → %s）: %w", w.alias, w.lawID, err)
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
	}
	rep.Applied = apply
	return rep, nil
}

// registerRowVerdict 单行核对，只读绝不写。kind：""=可登记，"already"=已登记同一映射，
// "reject"=拒绝（detail 为原因）。
func registerRowVerdict(db *store.DB, alias, lawID string) (kind, detail string, err error) {
	var name string
	err = db.QueryRow(`SELECT name FROM law WHERE law_id=?`, lawID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "reject", fmt.Sprintf("法规编号 %s 不在法规库", lawID), nil
	}
	if err != nil {
		return "", "", err
	}
	// ② 与语料既有名称/简称的关系
	clash, err := lawRowsBy(db, "name", []string{alias})
	if err != nil {
		return "", "", err
	}
	short, err := lawRowsBy(db, "short_name", []string{alias})
	if err != nil {
		return "", "", err
	}
	clash = append(clash, short...)
	if len(clash) > 0 {
		own := true
		for _, c := range clash {
			if c.LawID != lawID {
				own = false
			}
		}
		if own {
			return "reject", fmt.Sprintf("与《%s》自身名称/简称相同，无需登记", name), nil
		}
		return "reject", fmt.Sprintf("与语料名称冲突（该名称已是 %s《%s》的名称/简称）", clash[0].LawID, clash[0].Name), nil
	}
	// ③ 别名表现状
	rows, err := db.Query(`SELECT law_id FROM law_alias WHERE alias=? ORDER BY law_id`, alias)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	var targets []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", "", err
		}
		targets = append(targets, id)
	}
	if err := rows.Err(); err != nil {
		return "", "", err
	}
	rows.Close()
	if len(targets) > 0 {
		has := false
		for _, t := range targets {
			if t == lawID {
				has = true
				break
			}
			var tName string
			if err := db.QueryRow(`SELECT name FROM law WHERE law_id=?`, t).Scan(&tName); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return "reject", fmt.Sprintf("别名表悬挂：%s 已指向不存在的法规 %s，先人工核表", alias, t), nil
				}
				return "", "", err
			}
			if NormalizeLawName(tName) != NormalizeLawName(name) {
				return "reject", fmt.Sprintf("并列冲突：该引用名已指向法规 %s《%s》，不自动改判", t, tName), nil
			}
		}
		if has {
			return "already", "该引用名已指向本法规，无需重复登记", nil
		}
		// 同名多法：语料内两部法规本就同名，解析层已并列交人工；登记第二目标
		// 是保留并列候选，不是改判。
	}
	return "", "", nil
}
