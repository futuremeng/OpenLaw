package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

// newGroupDB 构造带沿革组与修订点的临时法规库（离线，不依赖真实语料）。
// 沿革组 g1：草案 D1 + 正式版 D2（law_a 两个版本）；修订点 pending 一条。
func newGroupDB(t *testing.T) *OpenLaw {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	o, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.db.Close() })
	stmts := []string{
		`INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at,confirm_status)
		 VALUES('d1','d1.md','md/d1.md',1,'aa','2026-01-01T00:00:00Z','pending')`,
		`INSERT INTO document(doc_id,file_name,file_path,file_size,sha256,hash_computed_at,confirm_status)
		 VALUES('d2','d2.md','md/d2.md',1,'bb','2026-01-01T00:00:00Z','pending')`,
		`INSERT INTO law(law_id,name,effect_level,group_code) VALUES('law_a','测试条例','行政法规','g1')`,
		`INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id,version_stage)
		 VALUES('v1','law_a','征求意见稿','2018-01-01','d1','草案')`,
		`INSERT INTO law_version(version_id,law_id,version_no,effective_date,doc_id,version_stage)
		 VALUES('v2','law_a','正式','2019-05-01','d2','正式')`,
		`INSERT INTO law_revision_point(law_id,src_version_id,dst_version_id,article_no,change_type,diff_summary,created_at)
		 VALUES('law_a','v1','v2','第五条','修改','适用范围由甲扩至甲乙','2026-01-01T00:00:00Z')`,
	}
	for _, s := range stmts {
		if _, err := o.db.Exec(s); err != nil {
			t.Fatalf("种子失败: %v\n%.60s", err, s)
		}
	}
	return o
}

func TestGroupMembers(t *testing.T) {
	o := newGroupDB(t)
	res := o.GroupMembers("g1")
	if res.Status != StatusOK {
		t.Fatalf("GroupMembers 应成功: %+v", res)
	}
	laws, _ := res.Data["laws"].([]map[string]any)
	if len(laws) != 2 {
		t.Fatalf("沿革组成员应为 2: %+v", laws)
	}
	if laws[0]["version_stage"] != "正式" || laws[1]["version_stage"] != "草案" {
		t.Errorf("成员必须按发布时间从新到旧且带阶段: %+v", laws)
	}
	// 空 group_code 必须如实提示未归并，不渲染假数据。
	res = o.GroupMembers("")
	if res.Status != StatusOK || len(res.Warnings) == 0 {
		t.Errorf("空 group_code 必须带未归并提示: %+v", res)
	}
}

func TestLawVersionsWithStage(t *testing.T) {
	o := newGroupDB(t)
	res := o.LawVersionsWithStage("law_a")
	if res.Status != StatusOK {
		t.Fatalf("应成功: %+v", res)
	}
	vers, _ := res.Data["versions"].([]map[string]any)
	if len(vers) != 2 || vers[0]["version_stage"] != "正式" {
		t.Errorf("版本应带阶段且从新到旧: %+v", vers)
	}
}

func TestRevisionPointConfirm(t *testing.T) {
	o := newGroupDB(t)
	res := o.RevisionPointCandidates("v1", "v2")
	if res.Status != StatusOK || len(res.Warnings) == 0 {
		t.Fatalf("pending 修订点必须带待复核提示: %+v", res)
	}
	pts, _ := res.Data["points"].([]map[string]any)
	if len(pts) != 1 || pts[0]["confirm_status"] != "pending" {
		t.Fatalf("修订点候选不符: %+v", pts)
	}
	var pid int64
	if err := o.db.QueryRow(`SELECT point_id FROM law_revision_point LIMIT 1`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if err := o.ConfirmRevisionPoint(pid, "confirm", "", "依据", "human"); err == nil {
		t.Error("未署名必须拒绝")
	}
	if err := o.ConfirmRevisionPoint(pid, "confirm", "张三", "", "human"); err == nil {
		t.Error("未写依据必须拒绝")
	}
	if err := o.ConfirmRevisionPoint(pid, "confirm", "张三", "与官网比对", "x"); err == nil {
		t.Error("source 非法必须拒绝")
	}
	if err := o.ConfirmRevisionPoint(pid, "confirm", "张三", "与官网比对", "human"); err != nil {
		t.Fatalf("确认应成功: %v", err)
	}
	var cs, rev string
	if err := o.db.QueryRow(`SELECT confirm_status, reviewer FROM law_revision_point WHERE point_id=?`, pid).Scan(&cs, &rev); err != nil {
		t.Fatal(err)
	}
	if cs != "confirmed" || rev != "张三" {
		t.Errorf("落判状态/署名错: %s %s", cs, rev)
	}
	var n int
	var src string
	if err := o.db.QueryRow(`SELECT COUNT(*), MAX(source) FROM revision_log WHERE point_id=?`, pid).Scan(&n, &src); err != nil || n != 1 {
		t.Errorf("必须写 revision_log: %v %d", err, n)
	}
	if src != "human" {
		t.Errorf("落判来源必须可区分，实际 %q", src)
	}
	if err := o.ConfirmRevisionPoint(pid, "confirm", "张三", "与官网比对", "human"); err != nil {
		t.Errorf("重复确认应幂等: %v", err)
	}
}
