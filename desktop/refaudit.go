// refaudit.go 「引用审计」面板绑定（design-stale-ref-audit.md §6.4，P2）。
//
// 纪律：
//   - 与 CLI 同一代码路径（validate.RunRefCheck / RefApply / RefJudge），
//     桌面端不是第二条写路径；
//   - 面板里的扫描默认**不落库**：只产证书并把已有人工落判合并进 Triage 槽展示；
//     落库入口是 CLI -apply，逐条/批量落判是人工进入审计表的正当入口；
//   - 确认缺陷/预期内/误报必须由人工署名（复核人）+ 结论依据，库层同样强制；
//   - 批量先干跑计数（RefBulkPreview），执行时把预览数带回来（expected），
//     数变了就中止——不拿旧计数当授权；
//   - 表里没有的行显示为「本机尚未记录」由前端如实渲染，不得渲染成 0。
package main

import (
	"errors"
	"strings"

	"github.com/futuremeng/OpenLaw/validate"
)

// RefAuditRun 跑一次僵尸引用审计并返回证书全集：判定日 T 留空 = 语料标注 →
// 语料内最晚版本生效日兜底（绝不拿本机时间冒充当期日）。证书顺带缓存进
// a.refLast，供逐条落判取证据；Triage 槽合并的是审计表里的既有落判，
// 扫描本身不改写任何行。
func (a *App) RefAuditRun(t string) ([]validate.RefFlag, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	rep, err := validate.RunRefCheck(a.db, validate.RefCheckOptions{DataDir: a.dataDir, T: strings.TrimSpace(t)})
	if err != nil {
		return nil, err
	}
	vs, err := validate.RefVerdicts(a.db)
	if err != nil {
		return nil, err
	}
	for i := range rep.Flags {
		if st, ok := vs[rep.Flags[i].FlagID]; ok {
			verdict, reviewer, reason, at := st.Verdict, st.Reviewer, st.Reason, st.ReviewedAt
			rep.Flags[i].Triage = validate.RefTriage{
				Verdict: &verdict, Reviewer: &reviewer, Reason: &reason, At: &at,
			}
		}
	}
	a.refMu.Lock()
	a.refLast = rep.Flags
	a.refMu.Unlock()
	return rep.Flags, nil
}

// JudgeRef 逐条落判。verdict：defect / intended / false_positive / reset。
// 证书取自最近一次扫描缓存：条目不在缓存里必须重扫，不得凭 flag_id 空写一行。
func (a *App) JudgeRef(flagIDs []string, verdict, reviewer, reason string) (*validate.RefReviewSummary, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	if strings.TrimSpace(reviewer) == "" || strings.TrimSpace(reason) == "" {
		return nil, errors.New("引用落判须填写复核人与结论依据")
	}
	if len(flagIDs) == 0 {
		return nil, errors.New("未选择条目")
	}
	want := map[string]bool{}
	for _, id := range flagIDs {
		want[id] = true
	}
	a.refMu.Lock()
	var certs []validate.RefFlag
	for _, fl := range a.refLast {
		if want[fl.FlagID] {
			certs = append(certs, fl)
		}
	}
	a.refMu.Unlock()
	if len(certs) != len(want) {
		return nil, errors.New("有条目不在最近一次扫描结果里，请重新扫描后再落判")
	}
	return validate.RefJudge(a.db, certs, strings.TrimSpace(verdict), reviewer, reason)
}

// RefAuditStats 审计表统计。表缺失/未初始化时如实报错，由前端显示
// 「本机尚未记录」，不得折成 0 条。
func (a *App) RefAuditStats() (*validate.RefTableStats, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	st, err := validate.RefStats(a.db)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

// RefAuditLog 单条 flag 的审计流水（最新在前），供预览面板展示。
func (a *App) RefAuditLog(flagID string) ([]string, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	return validate.RefLog(a.db, strings.TrimSpace(flagID))
}

// RefBulkPreview 批量落判干跑：只数审计表里的待复核行，不写库。
func (a *App) RefBulkPreview(kind string) (int, error) {
	if a.db == nil {
		return 0, errors.New(a.openErr)
	}
	return validate.RefReviewMatch(a.db, strings.TrimSpace(kind))
}

// RefBulkApply 批量落判执行：expected 必须是刚才预览的条数，不符即中止。
// reset 不得批量（库层同样拒绝）。
func (a *App) RefBulkApply(kind, verdict, reviewer, reason string, expected int) (*validate.RefReviewSummary, error) {
	if a.db == nil {
		return nil, errors.New(a.openErr)
	}
	if strings.TrimSpace(reviewer) == "" || strings.TrimSpace(reason) == "" {
		return nil, errors.New("批量落判须填写复核人与结论依据")
	}
	return validate.RefReviewBulk(a.db, strings.TrimSpace(kind), strings.TrimSpace(verdict), reviewer, reason, expected)
}
