package main

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// GroupMemberRow 沿革组成员一行（同 group_code 的全部版本）。
type GroupMemberRow struct {
	GroupCode     string `json:"group_code"`
	LawID         string `json:"law_id"`
	Name          string `json:"name"`
	ShortName     string `json:"short_name"`
	VersionNo     string `json:"version_no"`
	VersionStage  string `json:"version_stage"` // 草案/正式/修订
	Effective     string `json:"effective_date"`
	Expire        string `json:"expire_date"`    // 空 = 现行有效
	ConfirmStatus string `json:"confirm_status"` // confirmed/pending/rejected
	DocID         string `json:"doc_id"`
}

// GroupMembers 沿革组全部成员，按发布时间从新到旧。group_code 为空返回空列表（前端按「未归并」如实显示）。
func (a *App) GroupMembers(groupCode string) ([]GroupMemberRow, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	if groupCode == "" {
		return []GroupMemberRow{}, nil
	}
	rows, err := a.db.Query(`SELECT l.group_code, l.law_id, l.name, COALESCE(l.short_name,''), v.version_no, v.version_stage,
		COALESCE(v.effective_date,''), COALESCE(v.expire_date,''), d.confirm_status, v.doc_id
		FROM law l JOIN law_version v ON v.law_id = l.law_id
		JOIN document d ON d.doc_id = v.doc_id
		WHERE l.group_code = ?
		ORDER BY v.effective_date DESC, v.version_no DESC`, groupCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GroupMemberRow
	for rows.Next() {
		var r GroupMemberRow
		if err := rows.Scan(&r.GroupCode, &r.LawID, &r.Name, &r.ShortName, &r.VersionNo,
			&r.VersionStage, &r.Effective, &r.Expire, &r.ConfirmStatus, &r.DocID); err != nil {
			return out, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// VersionDetailRow 版本详情一行（扩展 VersionRow，带版本阶段与确认状态）。
type VersionDetailRow struct {
	VersionID     string `json:"version_id"`
	VersionNo     string `json:"version_no"`
	VersionStage  string `json:"version_stage"`
	Effective     string `json:"effective_date"`
	Expire        string `json:"expire_date"`
	Publish       string `json:"publish_date"`
	DocID         string `json:"doc_id"`
	ConfirmStatus string `json:"confirm_status"`
	VersionSeq    int    `json:"version_seq"` // v26 版本链内版本序；0 = 未编序
}

// LawVersionDetail 某法规的全部版本，带版本阶段与确认状态（供详情页沿革时间线）。
func (a *App) LawVersionDetail(lawID string) ([]VersionDetailRow, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	rows, err := a.db.Query(`SELECT v.version_id, v.version_no, v.version_stage, COALESCE(v.effective_date,''),
		COALESCE(v.expire_date,''), COALESCE(d.publish_date,''), v.doc_id, COALESCE(d.confirm_status,'pending'), COALESCE(v.version_seq,0)
		FROM law_version v LEFT JOIN document d ON d.doc_id=v.doc_id
		WHERE v.law_id=? ORDER BY v.effective_date, v.version_no`, lawID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VersionDetailRow
	for rows.Next() {
		var r VersionDetailRow
		if err := rows.Scan(&r.VersionID, &r.VersionNo, &r.VersionStage, &r.Effective,
			&r.Expire, &r.Publish, &r.DocID, &r.ConfirmStatus, &r.VersionSeq); err != nil {
			return out, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RevisionPointRow 修订点候选/已确认一行。
type RevisionPointRow struct {
	PointID       int64  `json:"point_id"`
	LawID         string `json:"law_id"`
	ArticleNo     string `json:"article_no"`  // 空 = 法级差异
	ChangeType    string `json:"change_type"` // 增设/修改/废止/解释
	DiffSummary   string `json:"diff_summary"`
	ConfirmStatus string `json:"confirm_status"` // confirmed/pending/rejected
	Reviewer      string `json:"reviewer"`
	Reason        string `json:"reason"`
	CreatedAt     string `json:"created_at"`
}

// RevisionPoints 两版之间的修订点（default pending，界面须显示「待复核」）。
func (a *App) RevisionPoints(srcVersionID, dstVersionID string) ([]RevisionPointRow, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	rows, err := a.db.Query(`SELECT point_id, law_id, COALESCE(article_no,''), change_type, COALESCE(diff_summary,''),
		confirm_status, COALESCE(reviewer,''), COALESCE(reason,''), COALESCE(created_at,'')
		FROM law_revision_point WHERE src_version_id=? AND dst_version_id=? ORDER BY point_id`,
		srcVersionID, dstVersionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RevisionPointRow
	for rows.Next() {
		var r RevisionPointRow
		var pid int64
		if err := rows.Scan(&pid, &r.LawID, &r.ArticleNo, &r.ChangeType, &r.DiffSummary,
			&r.ConfirmStatus, &r.Reviewer, &r.Reason, &r.CreatedAt); err != nil {
			return out, err
		}
		r.PointID = pid
		out = append(out, r)
	}
	return out, rows.Err()
}

// ConfirmRevisionPoint 人工确认单条修订点（库层强制署名 + 依据，写 revision_log；
// 修订点不是文档，不进 review_log 的外键表）。action：confirm/reject/reset；落判来源固定 human。
func (a *App) ConfirmRevisionPoint(pointID int64, action, reviewer, reason string) error {
	if a.db == nil {
		return errors.New(a.openErr)
	}
	if reviewer == "" || reason == "" {
		return errors.New("落判必须署名（reviewer）并写明依据（reason）")
	}
	to, ok := map[string]string{"confirm": "confirmed", "reject": "rejected", "reset": "pending"}[action]
	if !ok {
		return fmt.Errorf("action 须为 confirm/reject/reset")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var from string
	err = tx.QueryRow(`SELECT confirm_status FROM law_revision_point WHERE point_id=?`, pointID).Scan(&from)
	if err == sql.ErrNoRows {
		return fmt.Errorf("point_id 不存在")
	} else if err != nil {
		return err
	}
	if from == to {
		return nil // 幂等
	}
	if _, err := tx.Exec(`UPDATE law_revision_point SET confirm_status=?, reviewer=?, reason=? WHERE point_id=?`,
		to, reviewer, reason, pointID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO revision_log(point_id, action, from_status, to_status, source, reviewer, reason, created_at)
			VALUES(?,?,?,?,?,?,?,?)`, pointID, action, from, to, "human", reviewer, reason, sqlTime()); err != nil {
		return err
	}
	return tx.Commit()
}

func sqlTime() string { return time.Now().UTC().Format(time.RFC3339) }
