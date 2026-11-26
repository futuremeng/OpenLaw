// refaudit_test.go 桌面引用审计绑定的离线测试：扫描产证书、Triage 合并既有落判、
// 署名强制、批量 expected 不符即中止；断链（本 fixture 无留证文件）照常出 flag。
package main

import (
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/validate"
)

func seedRefAudit(t *testing.T, a *App) {
	t.Helper()
	seed := []string{
		`INSERT INTO law(law_id,name,effect_level) VALUES('LB','旧保险条例','行政法规')`,
		`INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at,source_type,publish_date,confirm_status)
		 VALUES('docb','docb.pdf','pdf/docb.pdf',10,'dd','2026-01-01T00:00:00Z','flk','1990-01-01','confirmed')`,
		`INSERT INTO law_version(version_id,law_id,version_no,effective_date,expire_date,doc_id)
		 VALUES('VB','LB','1990 原文','1990-01-01','2003-01-01','docb')`,
		// A1 补上跨法引用：已废止的《旧保险条例》第5条 + 库内不存在的《缺失办法》第3条。
		`UPDATE article SET content='第一条 依照《旧保险条例》第五条和《缺失办法》第三条执行' WHERE article_id='A1'`,
	}
	for _, s := range seed {
		if _, err := a.db.Exec(s); err != nil {
			t.Fatalf("种子失败: %v\n%.60s", err, s)
		}
	}
}

func refFlagByKind(t *testing.T, flags []validate.RefFlag, kind string) validate.RefFlag {
	t.Helper()
	for _, fl := range flags {
		if fl.Kind == kind {
			return fl
		}
	}
	t.Fatalf("没有 kind=%s 的 flag", kind)
	return validate.RefFlag{}
}

func TestRefAuditRunAndJudge(t *testing.T) {
	a := newTestApp(t)
	seedRefAudit(t, a)
	flags, err := a.RefAuditRun("2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	rep := refFlagByKind(t, flags, validate.RefKindLawRepealed)
	if refFlagByKind(t, flags, validate.RefKindUnresolved).FlagID == "" {
		t.Fatal("缺失法应出 unresolved flag")
	}
	// 未 apply 前审计表为空 = 本机尚未记录，不得显示成待复核。
	st, err := a.RefAuditStats()
	if err != nil {
		t.Fatal(err)
	}
	if st.Total != 0 {
		t.Fatalf("扫描不得写表: %+v", st)
	}
	if _, err := a.JudgeRef([]string{rep.FlagID}, validate.RefVerdictDefect, "", "依据"); err == nil ||
		!strings.Contains(err.Error(), "复核人") {
		t.Fatalf("缺署名必须拒: %v", err)
	}
	sum, err := a.JudgeRef([]string{rep.FlagID}, validate.RefVerdictDefect, "张三", "对照废止决定")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Defect != 1 {
		t.Fatalf("落判计数不符: %+v", sum)
	}
	st, _ = a.RefAuditStats()
	if st.Total != 1 || st.Defect != 1 || st.Pending != 0 {
		t.Fatalf("落判后统计不符: %+v", st)
	}
	// 重扫必须把人工落判合并进 Triage 槽（扫描不推翻人工结论）。
	flags2, err := a.RefAuditRun("2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	fl := refFlagByKind(t, flags2, validate.RefKindLawRepealed)
	if fl.Triage.Verdict == nil || *fl.Triage.Verdict != validate.RefVerdictDefect ||
		fl.Triage.Reviewer == nil || *fl.Triage.Reviewer != "张三" {
		t.Fatalf("Triage 未合并人工落判: %+v", fl.Triage)
	}
	// reset 回到待复核。
	if _, err := a.JudgeRef([]string{rep.FlagID}, validate.RefVerdictReset, "张三", "重新核对"); err != nil {
		t.Fatal(err)
	}
	st, _ = a.RefAuditStats()
	if st.Total != 1 || st.Pending != 1 {
		t.Fatalf("reset 后应为待复核: %+v", st)
	}
	// 不在最近一次扫描缓存里的 flag_id 必须拒（不得凭空写行）。
	if _, err := a.JudgeRef([]string{"ref-不存在"}, validate.RefVerdictDefect, "张三", "依据"); err == nil ||
		!strings.Contains(err.Error(), "重新扫描") {
		t.Fatalf("陈旧证书必须拒: %v", err)
	}
	if _, err := a.RefAuditLog(rep.FlagID); err != nil {
		t.Fatal(err)
	}
}

func TestRefAuditBulkGuards(t *testing.T) {
	a := newTestApp(t)
	seedRefAudit(t, a)
	if _, err := a.RefAuditRun("2026-01-01"); err != nil {
		t.Fatal(err)
	}
	n, err := a.RefBulkPreview("")
	if err != nil || n != 0 {
		t.Fatalf("未落库前待复核应为 0: n=%d err=%v", n, err)
	}
	if _, err := a.RefBulkApply("", validate.RefVerdictIntended, "王五", "过渡期统一口径", n+1); err == nil ||
		!strings.Contains(err.Error(), "影响范围已变化") {
		t.Fatalf("范围变化必须中止: %v", err)
	}
	if _, err := a.RefBulkApply("", validate.RefVerdictIntended, "", "x", n); err == nil ||
		!strings.Contains(err.Error(), "复核人") {
		t.Fatalf("批量缺署名必须拒: %v", err)
	}
	if _, err := a.RefBulkApply("", validate.RefVerdictReset, "王五", "x", n); err == nil {
		t.Fatal("reset 不得批量")
	}
}
