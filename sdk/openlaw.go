package sdk

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/element"
	"github.com/futuremeng/OpenLaw/search"
	"github.com/futuremeng/OpenLaw/store"
	"github.com/futuremeng/OpenLaw/validate"
)

// OpenLaw 能力层统一入口（3.4）。进程内调用，不启动任何网络服务。
type OpenLaw struct {
	dataDir string
	db      *store.DB
}

// New 打开数据目录（包含 db/、pdf/、md/、provenance/、manifest/）。
// 这是**写入路径**（本仓库自己的 ingest / confirm / pack import / check 用）：
// 会执行 schema 迁移链。上层应用（OpenCourt 等消费方）必须用 OpenReadOnly——
// 用 New 打开他人语料属于越权（docs/tasks-opencourt-bridge.md OL-7）。
func New(dataDir string) (*OpenLaw, error) {
	if _, err := os.Stat(dataDir); err != nil {
		return nil, fmt.Errorf("数据目录不存在: %s", dataDir)
	}
	dbPath := filepath.Join(dataDir, "db", "openlaw.db")
	db, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}
	return &OpenLaw{dataDir: dataDir, db: db}, nil
}

// OpenReadOnly 只读打开语料（OL-7，消费方唯一合法入口）：
// query_only pragma、不跑迁移、不写 meta；schema 不在
// [SchemaMin, SchemaMax] 内直接报错（fail-closed，错误文案给出两条出路）。
func OpenReadOnly(dataDir string) (*OpenLaw, error) {
	if _, err := os.Stat(dataDir); err != nil {
		return nil, fmt.Errorf("数据目录不存在: %s", dataDir)
	}
	dbPath := filepath.Join(dataDir, "db", "openlaw.db")
	db, err := store.OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	return &OpenLaw{dataDir: dataDir, db: db}, nil
}

// SchemaMin / SchemaMax 本 SDK 的 schema 支持范围（消费方版本协商用，OL-8）。
const (
	SchemaMin = store.SchemaMin
	SchemaMax = store.SchemaMax
)

// Close 关闭数据库。
func (o *OpenLaw) Close() error { return o.db.Close() }

// DataDir 返回数据目录（界面「打开 PDF」按钮需要）。
func (o *OpenLaw) DataDir() string { return o.dataDir }

// ResolveVersion 版本解析（5.3）：按法规名称与时间点解析当时生效版本。
// 名称解析含简称/别名（OL-4）：命中依据在 Data.resolved_from 如实标注；
// 多候选且时间点无法唯一确定 → need_manual + Data.candidates[]（并列交人工，不自动采信）。
func (o *OpenLaw) ResolveVersion(lawName, atDate string) Result {
	rv, lr, err := validate.ResolveNamedVersion(o.db, lawName, atDate)
	if errors.Is(err, validate.ErrAmbiguousLawName) {
		return needManualCandidates(lr)
	} else if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	if rv == nil {
		if len(lr.Candidates) == 0 {
			return fail(StatusNotFound, CodeLawNotFound, ErrorHints[CodeLawNotFound])
		}
		return fail(StatusNotFound, CodeNoVersionAtDate, ErrorHints[CodeNoVersionAtDate])
	}
	cand := lr.Candidates[0]

	trace := o.traceFor(rv.DocID, rv.PDFPath)
	data := map[string]any{
		"version_id": rv.VersionID, "version_no": rv.VersionNo,
		"effective_date": rv.EffectiveDate, "expire_date": rv.ExpireDate,
		"confirm_status": rv.ConfirmStatus,
		"effect_status":  o.effectStatusFor(rv.LawID, rv.EffectiveDate, rv.ExpireDate), // OL-1
		"law_id":         rv.LawID, "law_name": cand.Name,
		"resolved_from": cand.ResolvedFrom, // OL-4：按全称/简称/别名哪一层命中
	}
	if !trace.ChainOK {
		return brokenChain(data, trace)
	}
	res := ok(data, trace)
	if rv.ConfirmStatus != "confirmed" {
		res.Warnings = append(res.Warnings, "该文本确认状态为待人工确认，仅提示不报错（12.3）")
	}
	if w := resolvedWarning(cand, lr); w != "" {
		res.Warnings = append(res.Warnings, w)
	}
	return res
}

// resolvedWarning 别名/简称解析与同名收敛必须如实提示依据（OL-4：依据进 warnings，不粉饰）。
func resolvedWarning(cand validate.LawCandidate, lr *validate.LawResolution) string {
	switch cand.ResolvedFrom {
	case validate.ResolvedFromName:
		if lr.DateDisambiguated {
			return "法规库中有多部同名法规，已按所给日期唯一确定；如非所指请从候选中人工选择"
		}
		return ""
	case validate.ResolvedFromShortName:
		return fmt.Sprintf("按简称命中《%s》（依据：法规库简称登记）", cand.Name)
	case validate.ResolvedFromAlias:
		src := "官方文本「以下简称」条款"
		if cand.AliasSource == validate.AliasSourceShortName {
			src = "法规库简称登记"
		}
		if cand.BasedOnArticleID != "" {
			src += fmt.Sprintf("，出处条文 %s", cand.BasedOnArticleID)
		}
		return fmt.Sprintf("按简称/别名命中《%s》（依据：%s）——请确认为所指法规", cand.Name, src)
	case validate.ResolvedFromNameRule:
		return fmt.Sprintf("按国名省略式简称命中《%s》（确定性名称规则 %s）——请确认为所指法规",
			cand.Name, validate.AliasSourceNameRule)
	}
	return ""
}

// needManualCandidates 多候选结果：status=need_manual + 并列候选（OL-4，交人工选择）。
func needManualCandidates(lr *validate.LawResolution) Result {
	res := ok(map[string]any{
		"query": lr.Query, "candidates": candidateMaps(lr.Candidates),
	}, nil)
	res.Status = StatusNeedManual
	res.ErrorCode = CodeAmbiguousLawName
	res.Warnings = append(res.Warnings, ErrorHints[CodeAmbiguousLawName])
	return res
}

func candidateMaps(cs []validate.LawCandidate) []map[string]any {
	out := make([]map[string]any, 0, len(cs))
	for _, c := range cs {
		m := map[string]any{
			"law_id": c.LawID, "name": c.Name, "issuer": c.Issuer,
			"resolved_from": c.ResolvedFrom,
		}
		if c.AliasSource != "" {
			m["alias_source"] = c.AliasSource
		}
		if c.BasedOnArticleID != "" {
			m["based_on_article_id"] = c.BasedOnArticleID
		}
		out = append(out, m)
	}
	return out
}

// CheckCitation 引用校验（5.3、6.2）：法规名 + 条款号 + 引用文本 + 时间点。
func (o *OpenLaw) CheckCitation(lawName, articleNo, quote, atDate string) Result {
	today := time.Now().Format("2006-01-02")
	c, err := validate.CheckCitation(o.db, o.dataDir, lawName, articleNo, quote, atDate, today)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	switch c.ErrorCode {
	case validate.CodeLawNotFound:
		return fail(StatusNotFound, CodeLawNotFound, ErrorHints[CodeLawNotFound])
	case validate.CodeNoVersionAtDate:
		return fail(StatusNotFound, CodeNoVersionAtDate, ErrorHints[CodeNoVersionAtDate])
	case validate.CodeArticleNotFound:
		return fail(StatusNotFound, CodeArticleNotFound, ErrorHints[CodeArticleNotFound])
	case validate.CodeAmbiguousLawName:
		// OL-4：多候选不返回单一结果——并列候选交人工选择
		res := ok(map[string]any{"candidates": candidateMaps(c.Candidates)}, nil)
		res.Status = StatusNeedManual
		res.ErrorCode = CodeAmbiguousLawName
		res.Warnings = append(res.Warnings, ErrorHints[CodeAmbiguousLawName])
		return res
	}

	trace := o.traceFor(c.DocID, c.PDFPath)
	if len(c.ChainIssues) > 0 {
		trace.BreakReason = c.ChainIssues[0].Reason
		trace.ChainOK = false
	}
	data := map[string]any{
		"hit": c.Hit, "similarity": c.Similarity, "expired": c.Expired,
		"article_id": c.ArticleID, "article_no": c.ArticleNo, "content": c.Content,
		"version_no": c.VersionNo, "current_version": c.CurrentVersion,
		"confirm_status": c.ConfirmStatus,
	}
	if c.ResolvedFrom != "" && c.ResolvedFrom != validate.ResolvedFromName {
		// OL-4：按简称/别名命中必须把依据带出来，让人看得出「凭什么认定这部法」
		data["resolved_from"] = c.ResolvedFrom
		data["alias_source"] = c.AliasSource
		if c.AliasArticle != "" {
			data["alias_article_id"] = c.AliasArticle
		}
	}

	if !trace.ChainOK {
		// 6.2：溯源失败直接 OL-1006/OL-1007，禁止输出结论
		code := CodeBrokenChain
		if len(c.ChainIssues) > 0 && c.ChainIssues[0].ErrorCode != "" {
			code = c.ChainIssues[0].ErrorCode
		}
		res := brokenChain(data, trace)
		res.ErrorCode = code
		return res
	}

	res := ok(data, trace)
	switch c.ErrorCode {
	case validate.CodeVersionExpired:
		res.Status = StatusExpired
		res.ErrorCode = CodeVersionExpired
		res.Warnings = append(res.Warnings, ErrorHints[CodeVersionExpired])
	case validate.CodeQuoteMismatch:
		res.ErrorCode = CodeQuoteMismatch
		res.Warnings = append(res.Warnings, ErrorHints[CodeQuoteMismatch])
	}
	if c.ConfirmStatus != "confirmed" {
		res.Warnings = append(res.Warnings, "该文本确认状态为待人工确认，仅提示不报错（12.3）")
	}
	if w := resolvedWarning(validate.LawCandidate{LawID: c.LawID, Name: c.LawName,
		ResolvedFrom: c.ResolvedFrom, AliasSource: c.AliasSource,
		BasedOnArticleID: c.AliasArticle}, &validate.LawResolution{DateDisambiguated: c.DateDisambiguated}); w != "" {
		res.Warnings = append(res.Warnings, w)
	}
	return res
}

// AnalyzeElements 要件比对（5.3、6.3）：按案由加载构成要件，比对案件事实。
// 输出风险假设清单（缺失要件与突破方向），不输出胜诉结论。
func (o *OpenLaw) AnalyzeElements(caseType string, facts []string) Result {
	elements, err := element.LoadElements(o.db, caseType)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("加载要件失败: %v", err))
	}
	if len(elements) == 0 {
		return fail(StatusNotFound, "", "案由无已录入构成要件，请先人工确认并导入要件")
	}

	matches := element.MatchFacts(elements, facts)
	covered := []map[string]any{}
	missing := []map[string]any{}
	unconfirmed := 0
	for _, m := range matches {
		if m.Element.ConfirmStatus != "confirmed" {
			unconfirmed++
		}
		if m.Matched {
			covered = append(covered, map[string]any{
				"element_id": m.Element.ElementID, "name": m.Element.Name, "fact": m.Fact,
				"confirm_status": m.Element.ConfirmStatus,
			})
		} else {
			missing = append(missing, map[string]any{
				"element_id": m.Element.ElementID, "name": m.Element.Name,
				"how_to_attack": m.MissHint, "confirm_status": m.Element.ConfirmStatus,
			})
		}
	}
	res := ok(map[string]any{
		"case_type": caseType, "covered": covered, "missing_elements": missing,
	}, nil)
	if unconfirmed > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("%d 项要件待人工确认（导入要件一律 pending，确认后才视为定论；本清单仍如实给出）", unconfirmed))
	}
	res.Warnings = append(res.Warnings, "本结果为风险假设清单，不构成胜诉/败诉结论（2.3）")
	return res
}

// ListElements 要件清单（OL-3）：按案由列出**已复核确认**的构成要件，供外部系统
// 作为封闭候选集使用。只读、不裁决——待复核（pending）要件一律不进入候选。
// 语义区分：案由未登记 → not_found；已登记但无已确认要件 → ok + 空表 + 提示。
func (o *OpenLaw) ListElements(caseType string) Result {
	caseType = strings.TrimSpace(caseType)
	if caseType == "" {
		return fail(StatusNotFound, "", "缺少案由，无法列出构成要件")
	}
	known, err := element.CaseTypeKnown(o.db, caseType)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询要件失败: %v", err))
	}
	if !known {
		return fail(StatusNotFound, "", "案由未在要件库中登记，请先人工确认并导入要件")
	}
	items, err := element.ListConfirmedElements(o.db, caseType)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("加载要件失败: %v", err))
	}
	out := []map[string]any{}
	for _, e := range items {
		out = append(out, map[string]any{"element_id": e.ElementID, "name": e.Name})
	}
	res := ok(map[string]any{"case_type": caseType, "elements": out}, nil)
	if len(out) == 0 {
		knownStatus, err := element.ConfirmStatusKnown(o.db)
		if err != nil {
			return fail(StatusNotFound, "", fmt.Sprintf("查询要件状态失败: %v", err))
		}
		if !knownStatus {
			res.Warnings = append(res.Warnings,
				"该语料未记录要件确认状态（旧版本语料），全部按待复核处理，故无可引用要件")
		} else {
			res.Warnings = append(res.Warnings,
				"该案下的要件尚未复核确认（导入要件一律待复核），确认后才可作为引用依据")
		}
	}
	return res
}

// ResolveLawName 法名解析（OL-4）：把文书里的法规名称/简称解析为语料内法规。
// 唯一命中 → ok + 命中依据；多候选 → need_manual + 并列候选（交人工，不自动采信）。
func (o *OpenLaw) ResolveLawName(lawName string) Result {
	lr, err := validate.ResolveLawName(o.db, lawName)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("解析失败: %v", err))
	}
	data := map[string]any{
		"query": lr.Query, "normalized": lr.Normalized,
		"candidates": candidateMaps(lr.Candidates),
	}
	if lr.AliasTableMissing {
		data["alias_table_missing"] = true
	}
	res := ok(data, nil)
	switch {
	case len(lr.Candidates) == 0:
		return fail(StatusNotFound, CodeLawNotFound, ErrorHints[CodeLawNotFound])
	case lr.Ambiguous:
		res.Status = StatusNeedManual
		res.ErrorCode = CodeAmbiguousLawName
		res.Warnings = append(res.Warnings, ErrorHints[CodeAmbiguousLawName])
	default:
		if w := resolvedWarning(lr.Candidates[0], lr); w != "" {
			res.Warnings = append(res.Warnings, w)
		}
	}
	if lr.AliasTableMissing {
		res.Warnings = append(res.Warnings,
			"该语料无法名别名表（数据版本早于 v9），简称仅按法规库既有名称匹配；可在数据目录执行 openlaw-alias -apply 构建")
	}
	return res
}

// FindRelation 关联查询（5.3）：修改、废止、解释、配套关系。
// 机器不自动判定废止关系，pending 状态必须提示人工确认（10 章）。
func (o *OpenLaw) FindRelation(lawID string) Result {
	rows, err := o.db.Query(`SELECT src_law_id, dst_law_id, relation_type,
		COALESCE(based_on_doc_id, ''), confirm_status
		FROM relation WHERE src_law_id = ? OR dst_law_id = ?`, lawID, lawID)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	defer rows.Close()
	var rels []map[string]any
	pending := 0
	for rows.Next() {
		var src, dst, typ, doc, cs string
		if err := rows.Scan(&src, &dst, &typ, &doc, &cs); err != nil {
			return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
		}
		if cs != "confirmed" {
			pending++
		}
		rels = append(rels, map[string]any{
			"src_law_id": src, "dst_law_id": dst, "relation_type": typ,
			"based_on_doc_id": doc, "confirm_status": cs,
		})
	}
	if err := rows.Err(); err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
	}
	res := ok(map[string]any{"law_id": lawID, "relations": rels}, nil)
	if pending > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("%d 条关系待人工确认：修改决定并不必然导致原司法解释废止，机器不自动判定（10 章）", pending))
	}
	return res
}

// GroupMembers 沿革组成员（10 章）：同一 group_code 的所有法规版本，按发布时间从新到旧，
// 携带 version_stage（草案/正式/修订）与 confirm_status。空 group_code 返回空列表并提示
// 「未归并」——不渲染占位，不猜。
func (o *OpenLaw) GroupMembers(groupCode string) Result {
	if strings.TrimSpace(groupCode) == "" {
		res := ok(map[string]any{"group_code": "", "laws": []map[string]any{}}, nil)
		res.Warnings = append(res.Warnings,
			"该法规未加入任何沿革组（group_code 为空），界面应如实显示「未归并」")
		return res
	}
	rows, err := o.db.Query(`SELECT l.law_id, l.name, COALESCE(l.short_name,''), l.group_code, v.version_no, v.version_stage,
		v.effective_date, COALESCE(v.expire_date,''), d.confirm_status, v.doc_id
		FROM law l JOIN law_version v ON v.law_id = l.law_id
		JOIN document d ON d.doc_id = v.doc_id
		WHERE l.group_code = ?
		ORDER BY v.effective_date DESC, v.version_no DESC`, groupCode)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	defer rows.Close()
	var members []map[string]any
	for rows.Next() {
		var lid, name, short, gc, vno, stage, eff, exp, cs, doc string
		if err := rows.Scan(&lid, &name, &short, &gc, &vno, &stage, &eff, &exp, &cs, &doc); err != nil {
			return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
		}
		members = append(members, map[string]any{
			"law_id": lid, "name": name, "short_name": short, "group_code": gc,
			"version_no": vno, "version_stage": stage, "effective_date": eff, "expire_date": exp,
			"confirm_status": cs, "doc_id": doc,
		})
	}
	if err := rows.Err(); err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
	}
	res := ok(map[string]any{"group_code": groupCode, "laws": members}, nil)
	if len(members) == 0 {
		res.Warnings = append(res.Warnings, "该沿革组下无版本记录")
	}
	return res
}

// LawVersionsWithStage 某法规的全部版本，带版本阶段与确认状态，供详情页沿革时间线。
func (o *OpenLaw) LawVersionsWithStage(lawID string) Result {
	rows, err := o.db.Query(`SELECT v.version_id, v.version_no, v.version_stage, v.effective_date,
		COALESCE(v.expire_date,''), d.confirm_status, v.doc_id
		FROM law_version v JOIN document d ON d.doc_id = v.doc_id
		WHERE v.law_id = ? ORDER BY v.effective_date DESC, v.version_no DESC`, lawID)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	defer rows.Close()
	var vers []map[string]any
	for rows.Next() {
		var vid, vno, stage, eff, exp, cs, doc string
		if err := rows.Scan(&vid, &vno, &stage, &eff, &exp, &cs, &doc); err != nil {
			return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
		}
		vers = append(vers, map[string]any{
			"version_id": vid, "version_no": vno, "version_stage": stage, "effective_date": eff,
			"expire_date": exp, "confirm_status": cs, "doc_id": doc,
		})
	}
	if err := rows.Err(); err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
	}
	return ok(map[string]any{"law_id": lawID, "versions": vers}, nil)
}

// RevisionPointCandidates 两版之间的修订点候选（default pending，未经人工确认）。
// 机器只出候选，不自动发布；界面必须显示「待复核」而非当作权威。
func (o *OpenLaw) RevisionPointCandidates(srcVersionID, dstVersionID string) Result {
	rows, err := o.db.Query(`SELECT point_id, law_id, COALESCE(article_no,''), change_type, COALESCE(diff_summary,''),
		confirm_status, COALESCE(reviewer,''), COALESCE(reason,''), created_at
		FROM law_revision_point WHERE src_version_id = ? AND dst_version_id = ?
		ORDER BY point_id`, srcVersionID, dstVersionID)
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	defer rows.Close()
	var pts []map[string]any
	pending := 0
	for rows.Next() {
		var lid, ano, ctype, summary, cs, rev, reason, at string
		var pid int64
		if err := rows.Scan(&pid, &lid, &ano, &ctype, &summary, &cs, &rev, &reason, &at); err != nil {
			return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
		}
		if cs != "confirmed" {
			pending++
		}
		pts = append(pts, map[string]any{
			"point_id": pid, "law_id": lid, "article_no": ano, "change_type": ctype,
			"diff_summary": summary, "confirm_status": cs, "reviewer": rev, "reason": reason, "created_at": at,
		})
	}
	if err := rows.Err(); err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("读取失败: %v", err))
	}
	res := ok(map[string]any{"src_version_id": srcVersionID, "dst_version_id": dstVersionID, "points": pts}, nil)
	if pending > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("%d 处修订点待人工确认：机器生成的 diff 仅供参考，人工落判后方可发布", pending))
	}
	return res
}

// ConfirmRevisionPoint 人工确认单条修订点（库层强制署名 + 依据，全程写 revision_log——
// 修订点不是文档，不进 review_log 的外键表）。action：confirm/reject/reset；source：agent|human（必填）。
func (o *OpenLaw) ConfirmRevisionPoint(pointID int64, action, reviewer, reason, source string) error {
	revToStatus := map[string]string{"confirm": "confirmed", "reject": "rejected", "reset": "pending"}
	if source != "agent" && source != "human" {
		return fmt.Errorf("source 须为 agent 或 human（落判来源必须可区分）")
	}
	if reviewer == "" || reason == "" {
		return fmt.Errorf("落判必须署名（reviewer）并写明依据（reason）")
	}
	to, ok := revToStatus[action]
	if !ok {
		return fmt.Errorf("action 须为 confirm/reject/reset")
	}
	tx, err := o.db.Begin()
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
		return nil // 幂等：已是目标状态，不产生空转审计
	}
	if _, err := tx.Exec(`UPDATE law_revision_point SET confirm_status=?,
		reviewer=?, reason=? WHERE point_id=?`, to, reviewer, reason, pointID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO revision_log(point_id, action, from_status, to_status, source, reviewer, reason, created_at)
		VALUES(?,?,?,?,?,?,?,?)`, pointID, action, from, to, source, reviewer, reason,
		time.Now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	return tx.Commit()
}

// DetectBreak 断链检测（5.3、13.4）：返回断链环节与原因。
func (o *OpenLaw) DetectBreak(articleID string) Result {
	issues := validate.CheckArticle(o.db, o.dataDir, articleID)
	if len(issues) == 0 {
		return ok(map[string]any{"article_id": articleID, "chain_ok": true}, nil)
	}
	steps := make([]map[string]string, 0, len(issues))
	for _, is := range issues {
		steps = append(steps, map[string]string{
			"step": is.Step, "reason": is.Reason, "error_code": is.ErrorCode,
		})
	}
	var docID, pdfPath string
	_ = o.db.QueryRow(`SELECT doc_id, (SELECT file_path FROM document WHERE doc_id = a.doc_id)
		FROM article a WHERE article_id = ?`, articleID).Scan(&docID, &pdfPath)
	trace := &Trace{DocID: docID, PDFPath: o.abs(pdfPath), ChainOK: false, BreakReason: issues[0].Reason}
	res := brokenChain(map[string]any{"article_id": articleID, "chain_ok": false, "breaks": steps}, trace)
	if issues[0].ErrorCode != "" {
		res.ErrorCode = issues[0].ErrorCode
	}
	return res
}

// Desensitize 一键脱敏（FR-08）：姓名、案号、身份证号、企业名称。
// 全部本地完成；还原映射仅返回给调用方，不写入日志（7 章）。
func (o *OpenLaw) Desensitize(text string, extraNames ...string) Result {
	redacted, mapping := element.Desensitize(text, extraNames)
	return ok(map[string]any{
		"text": redacted, "restore_map": mapping,
	}, nil)
}

// Search 全文检索（search/ 能力暴露：FTS5 + LIKE 兜底，docs/api.md）。
// 每条命中携带法规名、版本区间、确认状态与 lang——上层（OpenCourt 法条源插件）
// 据此映射生效状态；pending 命中以 warnings 提示（12.3 只提示不报错）。
func (o *OpenLaw) Search(query string, topK int) Result {
	if topK <= 0 {
		topK = 10
	}
	if topK > 50 {
		topK = 50 // 上限礼貌：界面一屏可览
	}
	var hits []search.Hit
	var err error
	if words := strings.Fields(query); len(words) > 1 && hasCJK(query) {
		// 中文多词（空格分词）：unicode61 不切 CJK，FTS 短语必失败 →
		// LIKE 多词 AND（语料量级小，全表可接受；英文多词仍走 FTS 短语）
		hits, err = o.likeAndSearch(words, topK)
	} else {
		hits, err = search.Search(o.db, query, topK)
	}
	if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("检索失败: %v", err))
	}
	items := make([]map[string]any, 0, len(hits))
	pending := 0
	today := time.Now().Format("2006-01-02")
	for _, h := range hits {
		var name, versionID, versionNo, eff, exp, cs, lang, lawID string
		err := o.db.QueryRow(`SELECT l.name, v.version_id, v.version_no, v.effective_date,
			COALESCE(v.expire_date,''), d.confirm_status, d.lang, l.law_id
			FROM article a
			JOIN law_version v ON v.version_id = a.version_id
			JOIN law l ON l.law_id = v.law_id
			JOIN document d ON d.doc_id = a.doc_id
			WHERE a.article_id = ?`, h.ArticleID).Scan(&name, &versionID, &versionNo, &eff, &exp, &cs, &lang, &lawID)
		if err != nil {
			continue // 条文存在但关联缺失（理论上不该发生）：跳过而非中断
		}
		if cs != "confirmed" {
			pending++
		}
		es, err := EffectStatus(o.db, lawID, eff, exp, today) // OL-1：判不出如实 UNKNOWN
		if err != nil {
			es = EffectUnknown
		}
		items = append(items, map[string]any{
			"article_id": h.ArticleID, "article_no": h.ArticleNo, "doc_id": h.DocID,
			"law_name": name, "version_id": versionID, "version_no": versionNo,
			"effective_date": eff, "expire_date": exp, "confirm_status": cs,
			"effect_status": es, "lang": lang, "snippet": h.Snippet,
		})
	}
	res := ok(map[string]any{"query": query, "hits": items}, nil)
	if len(items) == 0 {
		res.Warnings = append(res.Warnings, "无命中：核对检索词，或确认法规库收录范围（无结果不是错误）")
	}
	if pending > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("%d 条命中为待人工确认文本，仅提示不报错（12.3）", pending))
	}
	return res
}

// likeAndSearch 多词 AND 检索（中文空格分词场景）：每词 LIKE，命中须含全部词。
func (o *OpenLaw) likeAndSearch(words []string, topK int) ([]search.Hit, error) {
	where := strings.Repeat("a.content LIKE '%' || ? || '%' AND ", len(words)-1) + "a.content LIKE '%' || ? || '%'"
	args := make([]any, 0, len(words)+1)
	for _, w := range words {
		args = append(args, w)
	}
	args = append(args, topK)
	rows, err := o.db.Query(`SELECT a.article_id, a.article_no, substr(a.content, 1, 80), a.doc_id
		FROM article a WHERE `+where+` ORDER BY a.article_id LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []search.Hit
	for rows.Next() {
		var h search.Hit
		if err := rows.Scan(&h.ArticleID, &h.ArticleNo, &h.Snippet, &h.DocID); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

// hasCJK 含中日韩字符（判定多词查询是否中文分词场景）。
func hasCJK(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

// GetArticle 条文详情（按 article_id）：全文 + 法规名 + 版本区间 + 确认状态 +
// 溯源（trace.doc_id/pdf_path）。OpenCourt GetLawDetail 对接面。
func (o *OpenLaw) GetArticle(articleID string) Result {
	var docID, versionID, versionNo, name, artNo, content, eff, exp, cs, lang, lawID string
	err := o.db.QueryRow(`SELECT a.doc_id, a.version_id, a.article_no, a.content,
		v.version_no, v.effective_date, COALESCE(v.expire_date,''), d.confirm_status,
		l.name, d.lang, l.law_id
		FROM article a
		JOIN law_version v ON v.version_id = a.version_id
		JOIN law l ON l.law_id = v.law_id
		JOIN document d ON d.doc_id = a.doc_id
		WHERE a.article_id = ?`, articleID).
		Scan(&docID, &versionID, &artNo, &content, &versionNo, &eff, &exp, &cs, &name, &lang, &lawID)
	if errors.Is(err, sql.ErrNoRows) {
		return fail(StatusNotFound, CodeArticleNotFound, ErrorHints[CodeArticleNotFound])
	} else if err != nil {
		return fail(StatusNotFound, "", fmt.Sprintf("查询失败: %v", err))
	}
	var pdfPath string
	_ = o.db.QueryRow(`SELECT file_path FROM document WHERE doc_id = ?`, docID).Scan(&pdfPath)
	trace := o.traceFor(docID, pdfPath)
	data := map[string]any{
		"article_id": articleID, "article_no": artNo, "content": content, "doc_id": docID,
		"law_name": name, "version_id": versionID, "version_no": versionNo,
		"effective_date": eff, "expire_date": exp, "confirm_status": cs, "lang": lang,
		"effect_status": o.effectStatusFor(lawID, eff, exp), // OL-1
	}
	if !trace.ChainOK {
		return brokenChain(data, trace)
	}
	res := ok(data, trace)
	if cs != "confirmed" {
		res.Warnings = append(res.Warnings, "该文本确认状态为待人工确认，仅提示不报错（12.3）")
	}
	return res
}

// effectStatusFor OL-1：按当下日期计算效力状态；查询失败如实返回 UNKNOWN（不装懂）。
func (o *OpenLaw) effectStatusFor(lawID, effectiveDate, expireDate string) string {
	es, err := EffectStatus(o.db, lawID, effectiveDate, expireDate, time.Now().Format("2006-01-02"))
	if err != nil {
		return EffectUnknown
	}
	return es
}

// traceFor 构建溯源信息并顺带执行断链检测（所有输出必须携带 doc_id）。
func (o *OpenLaw) traceFor(docID, relPDF string) *Trace {
	issues := validate.CheckDocument(o.db, o.dataDir, docID)
	t := &Trace{DocID: docID, PDFPath: o.abs(relPDF), ChainOK: len(issues) == 0}
	if !t.ChainOK {
		t.BreakReason = issues[0].Reason
	}
	return t
}

func (o *OpenLaw) abs(rel string) string {
	if rel == "" {
		return ""
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(o.dataDir, filepath.FromSlash(rel))
}

func brokenChain(data map[string]any, trace *Trace) Result {
	res := ok(data, trace)
	res.Status = StatusBrokenChain
	res.ErrorCode = CodeBrokenChain
	res.Warnings = append(res.Warnings, ErrorHints[CodeBrokenChain])
	return res
}
