// refstore_test.go 落库与落判路径的离线测试（design §6.4，P2）：
// 机器 upsert 不推翻人工结论、批次可撤销且落判行不删、署名+依据强制、
// 批量先干跑且范围变化即中止、统计与审计文案如实。
package validate

import (
	"strings"
	"testing"
)

func runFixtureFlags(t *testing.T, f *refFixture) []RefFlag {
	t.Helper()
	rep, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	return rep.Flags
}

func flagByKind(t *testing.T, flags []RefFlag, kind string) RefFlag {
	t.Helper()
	for _, fl := range flags {
		if fl.Kind == kind {
			return fl
		}
	}
	t.Fatalf("flags 中没有 kind=%s", kind)
	return RefFlag{}
}

func TestRefApplyUpsertKeepsHumanVerdict(t *testing.T) {
	f := setupRefFixture(t)
	flags := runFixtureFlags(t, f)
	if len(flags) != 9 {
		t.Fatalf("fixture 应产 9 个 flag，实际 %d", len(flags))
	}
	sum, err := RefApply(f.db, flags)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Inserted != 9 || sum.Updated != 0 || sum.Kept != 0 {
		t.Fatalf("首跑应全为新增: %+v", sum)
	}
	// 人工落判一条（缺陷）——重跑必须原样保留。
	mov := flagByKind(t, flags, RefKindArticleMoved)
	if _, err := RefJudge(f.db, []RefFlag{mov}, RefVerdictDefect, "张三", "对照官方修订说明"); err != nil {
		t.Fatal(err)
	}
	sum2, err := RefApply(f.db, flags)
	if err != nil {
		t.Fatal(err)
	}
	if sum2.Kept != 1 || sum2.Inserted != 0 || sum2.Updated != 8 {
		t.Fatalf("重跑应保留 1 条人工结论、刷新其余: %+v", sum2)
	}
	vs, err := RefVerdicts(f.db)
	if err != nil {
		t.Fatal(err)
	}
	st := vs[mov.FlagID]
	if st.Verdict != RefVerdictDefect || st.Reviewer != "张三" {
		t.Fatalf("人工结论被重跑推翻: %+v", st)
	}
	// 未落判行 Triage 槽为空 = 待复核。
	rep := flagByKind(t, flags, RefKindArticleMissing)
	if got, ok := vs[rep.FlagID]; !ok || got.Verdict != "" {
		t.Fatalf("未落判行应为待复核: %+v ok=%v", got, ok)
	}
}

func TestRefUndoOnlyMachineRows(t *testing.T) {
	f := setupRefFixture(t)
	flags := runFixtureFlags(t, f)
	sum, err := RefApply(f.db, flags)
	if err != nil {
		t.Fatal(err)
	}
	amb := flagByKind(t, flags, RefKindAmbiguous)
	if _, err := RefJudge(f.db, []RefFlag{amb}, RefVerdictIntended, "李四", "同名法待消歧，暂记预期内"); err != nil {
		t.Fatal(err)
	}
	n, err := RefUndo(f.db, sum.BatchID, false)
	if err != nil {
		t.Fatal(err)
	}
	if n != 8 {
		t.Fatalf("干跑应报可撤销 8 条（落判那条除外），实际 %d", n)
	}
	n, err = RefUndo(f.db, sum.BatchID, true)
	if err != nil {
		t.Fatal(err)
	}
	if n != 8 {
		t.Fatalf("撤销应删 8 条，实际 %d", n)
	}
	vs, err := RefVerdicts(f.db)
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 1 {
		t.Fatalf("撤销后应只剩已落判的 1 行，实际 %d", len(vs))
	}
	if vs[amb.FlagID].Verdict != RefVerdictIntended {
		t.Fatal("已落判行被撤销误删")
	}
	// 审计历史必须保留（flag_id 不带外键即为此）。
	logs, err := RefLog(f.db, amb.FlagID)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 || !strings.Contains(logs[0], "人工落判") || !strings.Contains(logs[1], "机器写入") {
		t.Fatalf("审计历史不如实: %v", logs)
	}
}

func TestRefJudgeGuards(t *testing.T) {
	f := setupRefFixture(t)
	flags := runFixtureFlags(t, f)
	rep := flagByKind(t, flags, RefKindArticleMissing)
	if _, err := RefJudge(f.db, []RefFlag{rep}, RefVerdictDefect, "", "依据"); err == nil ||
		!strings.Contains(err.Error(), "复核人") {
		t.Fatalf("缺复核人必须拒: %v", err)
	}
	if _, err := RefJudge(f.db, []RefFlag{rep}, RefVerdictDefect, "张三", ""); err == nil {
		t.Fatal("缺结论依据必须拒")
	}
	if _, err := RefJudge(f.db, []RefFlag{rep}, "whatever", "张三", "依据"); err == nil {
		t.Fatal("非法结论必须拒")
	}
	if _, err := RefJudge(f.db, nil, RefVerdictDefect, "张三", "依据"); err == nil {
		t.Fatal("未选条目必须拒")
	}
	// 落判即入库（flag 表此时为空——人工落判是进入审计表的正当入口）。
	if _, err := RefJudge(f.db, []RefFlag{rep}, RefVerdictFalsePositive, "张三", "引文中的引文误命中"); err != nil {
		t.Fatal(err)
	}
	st, err := RefStats(f.db)
	if err != nil {
		t.Fatal(err)
	}
	if st.Total != 1 || st.FalsePositive != 1 || st.Pending != 0 {
		t.Fatalf("落判后统计不符: %+v", st)
	}
	// reset 清除落判回到待复核，行保留、署名清空。
	if _, err := RefJudge(f.db, []RefFlag{rep}, RefVerdictReset, "张三", "重新核对"); err != nil {
		t.Fatal(err)
	}
	st, _ = RefStats(f.db)
	if st.Total != 1 || st.Pending != 1 {
		t.Fatalf("reset 后应为待复核: %+v", st)
	}
	vs, _ := RefVerdicts(f.db)
	if vs[rep.FlagID].Reviewer != "" {
		t.Fatal("reset 后行内署名必须清空（审计里仍有记录）")
	}
}

func TestRefBulkPreviewAndAbort(t *testing.T) {
	f := setupRefFixture(t)
	flags := runFixtureFlags(t, f)
	if _, err := RefApply(f.db, flags); err != nil {
		t.Fatal(err)
	}
	n, err := RefReviewMatch(f.db, "")
	if err != nil || n != 9 {
		t.Fatalf("干跑应 9 条: n=%d err=%v", n, err)
	}
	nk, err := RefReviewMatch(f.db, RefKindLawRepealed)
	if err != nil || nk != 3 {
		t.Fatalf("按 kind 干跑应 3 条: n=%d err=%v", nk, err)
	}
	// 预览数与执行时不符 → 中止，一条都不动。
	if _, err := RefReviewBulk(f.db, "", RefVerdictIntended, "王五", "过渡期统一口径", n-1); err == nil ||
		!strings.Contains(err.Error(), "影响范围已变化") {
		t.Fatalf("范围变化必须中止: %v", err)
	}
	// 复核人/依据强制。
	if _, err := RefReviewBulk(f.db, "", RefVerdictIntended, "", "x", n); err == nil {
		t.Fatal("批量缺署名必须拒")
	}
	// 正常执行：9 条里除已…全部落判；其中已落判 0 条。
	sum, err := RefReviewBulk(f.db, "", RefVerdictIntended, "王五", "过渡期统一口径", n)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Intended != 9 {
		t.Fatalf("批量落判计数不符: %+v", sum)
	}
	// 再执行 → 待复核 0，与旧预览数不符即中止。
	if _, err := RefReviewBulk(f.db, "", RefVerdictIntended, "王五", "过渡期统一口径", n); err == nil {
		t.Fatal("已无待复核行，旧预览数不得再授权")
	}
	st, _ := RefStats(f.db)
	if st.Pending != 0 || st.Intended != 9 {
		t.Fatalf("批量后统计不符: %+v", st)
	}
}
