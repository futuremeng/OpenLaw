// refcheck_test.go 僵尸引用审计的离线临时语料测试（design §10 P1 fixtures）。
// 布景直接 SQL（同 chain_test 纪律，不依赖网络与真实语料）：
// 废止链、改号链、条号从未存在、多候选、whole/lang 排除、断链降级、T 依据、增量。
package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/futuremeng/OpenLaw/store"
)

type refFixture struct {
	t   *testing.T
	dir string
	db  *store.DB
}

// setupRefFixture 语料（判定日 2026-01-01 语义）：
//
//	lA 引用办法（现行）第一条..第十条 = 十种判定场景
//	lB 废止法（2015–2020，已废止；lX 废止关系 pending）
//	lC 改号法（v1 有第二十五条，v2 现行只有第二十二条；lY 修改关系 confirmed）
//	lD 缺号法（现行，从无第九十九条，无 relation）
//	lE1/lE2 同名法（都现行 → 多候选）
//	lF 未生效法（2027 生效）  lG 无链法（无版本行）
//	lW whole 全文即一节（排除）  lEU 英文版本（lang 排除）
func setupRefFixture(t *testing.T) *refFixture {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"pdf", "db"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := &refFixture{t: t, dir: dir, db: db}

	for _, id := range []string{"dA", "dB", "dC1", "dC2", "dD", "dE1", "dE2", "dF", "dW", "dEU", "dX", "dY"} {
		f.doc(id)
	}

	f.law("lA", "引用办法")
	f.law("lB", "废止法")
	f.law("lC", "改号法")
	f.law("lD", "缺号法")
	f.law("lE1", "同名法")
	f.law("lE2", "同名法")
	f.law("lF", "未生效法")
	f.law("lG", "无链法")
	f.law("lW", "整部决定")
	f.law("lEU", "EU Rule")
	f.law("lX", "关于废止《废止法》的决定")
	f.law("lY", "关于修改《改号法》的决定")

	f.version("lA_v1", "lA", "v1", "2021-01-01", "", "dA", "zho")
	f.version("lB_v1", "lB", "v1", "2015-01-01", "2020-01-01", "dB", "zho")
	f.version("lC_v1", "lC", "v1", "2015-01-01", "2023-01-01", "dC1", "zho")
	f.version("lC_v2", "lC", "v2", "2023-01-01", "", "dC2", "zho")
	f.version("lD_v1", "lD", "v1", "2018-01-01", "", "dD", "zho")
	f.version("lE1_v1", "lE1", "v1", "2020-01-01", "", "dE1", "zho")
	f.version("lE2_v1", "lE2", "v1", "2019-01-01", "", "dE2", "zho")
	f.version("lF_v1", "lF", "v1", "2027-01-01", "", "dF", "zho")
	f.version("lW_v1", "lW", "v1", "2022-01-01", "", "dW", "zho")
	f.version("lEU_v1", "lEU", "v1", "2022-01-01", "", "dEU", "eng")

	f.article("a1", "lA_v1", "第一条", "依照《废止法》第五条的规定，予以处理。", "dA", "test")
	f.article("a2", "lA_v1", "第二条", "《废止法》有关规定继续参照执行。", "dA", "test")
	f.article("a3", "lA_v1", "第三条", "适用《改号法》第二十五条。", "dA", "test")
	f.article("a4", "lA_v1", "第四条", "适用《改号法》第二十二条。", "dA", "test")
	f.article("a5", "lA_v1", "第五条", "适用《缺号法》第九十九条。", "dA", "test")
	f.article("a6", "lA_v1", "第六条", "适用《同名法》第八条。", "dA", "test")
	f.article("a7", "lA_v1", "第七条", "适用《未入库法》第十一条。", "dA", "test")
	f.article("a8", "lA_v1", "第八条", "过渡期内原按照《废止法》第七条执行。", "dA", "test")
	f.article("a9", "lA_v1", "第九条", "适用《未生效法》第三条。", "dA", "test")
	f.article("a10", "lA_v1", "第十条", "适用《无链法》第二条。", "dA", "test")
	f.article("b5", "lB_v1", "第五条", "被引条文五。", "dB", "test")
	f.article("b7", "lB_v1", "第七条", "被引条文七。", "dB", "test")
	f.article("c25", "lC_v1", "第二十五条", "旧编号条文。", "dC1", "test")
	f.article("c22", "lC_v2", "第二十二条", "新编号条文。", "dC2", "test")
	f.article("d1", "lD_v1", "第一条", "缺号法条文一。", "dD", "test")
	f.article("d10", "lD_v1", "第十条", "缺号法条文十。", "dD", "test")
	f.article("e11", "lE1_v1", "第十一条", "同名法一。", "dE1", "test")
	f.article("e12", "lE2_v1", "第十二条", "同名法二。", "dE2", "test")
	f.article("f3", "lF_v1", "第三条", "未生效条文。", "dF", "test")
	f.article("w1", "lW_v1", "全文", "一、废止《废止法》第五条的规定。", "dW", "test+whole")
	f.article("eu1", "lEU_v1", "Article 1", "Under 《废止法》 Article 5 rules apply.", "dEU", "test")

	f.exec(`INSERT INTO relation(src_law_id, dst_law_id, relation_type, based_on_doc_id, confirm_status)
		VALUES('lX','lB','废止','dX','pending')`)
	f.exec(`INSERT INTO relation(src_law_id, dst_law_id, relation_type, based_on_doc_id, confirm_status)
		VALUES('lY','lC','修改','dY','confirmed')`)

	if err := BuildManifest(dir, keyPath(t), "", ""); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *refFixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *refFixture) doc(id string) {
	f.t.Helper()
	content := []byte("%PDF-1.4 refcheck " + id + "\n")
	if err := os.WriteFile(filepath.Join(f.dir, "pdf", id+".pdf"), content, 0o644); err != nil {
		f.t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	f.exec(`INSERT INTO document(doc_id, file_name, file_path, file_size, sha256, hash_algo, hash_computed_at, confirm_status)
		VALUES(?,?,?,?,?, 'SHA-256', '2026-01-01T00:00:00Z', 'confirmed')`,
		id, id+".pdf", "pdf/"+id+".pdf", len(content), hex.EncodeToString(sum[:]))
}

func (f *refFixture) law(id, name string) {
	f.exec(`INSERT INTO law(law_id, name) VALUES(?, ?)`, id, name)
}

func (f *refFixture) version(id, lawID, no, eff, exp, docID, lang string) {
	if exp == "" {
		f.exec(`INSERT INTO law_version(version_id, law_id, version_no, effective_date, doc_id, lang)
			VALUES(?,?,?,?,?,?)`, id, lawID, no, eff, docID, lang)
		return
	}
	f.exec(`INSERT INTO law_version(version_id, law_id, version_no, effective_date, expire_date, doc_id, lang)
		VALUES(?,?,?,?,?,?,?)`, id, lawID, no, eff, exp, docID, lang)
}

func (f *refFixture) article(id, versionID, no, content, docID, parser string) {
	f.exec(`INSERT INTO article(article_id, version_id, article_no, content, md_path, doc_id, parser_version)
		VALUES(?,?,?,?,?,?,?)`, id, versionID, no, content, "md/"+id+".md", docID, parser)
}

// refFlagBy 按引用方条文取 flag（找不到即测试失败）。
func refFlagBy(t *testing.T, rep *RefCheckReport, articleID string) *RefFlag {
	t.Helper()
	for i := range rep.Flags {
		if rep.Flags[i].Citing.ArticleID == articleID {
			return &rep.Flags[i]
		}
	}
	t.Fatalf("条文 %s 应产出 flag，实际 kind 计数 %v", articleID, rep.Counts.ByKind)
	return nil
}

func TestRefCheckKinds(t *testing.T) {
	f := setupRefFixture(t)
	rep, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]int{
		RefKindLawRepealed:    3, // a1 条级 + a2 法级 + a8 过渡提示
		RefKindArticleMoved:   1, // a3 现行无、历史有
		RefKindArticleMissing: 1, // a5 条号从未存在
		RefKindAmbiguous:      1, // a6 同名两法
		RefKindUnresolved:     1, // a7 库内无名
		RefKindNotYet:         1, // a9 现行版本尚未生效
		RefKindStatusUnknown:  1, // a10 无版本链
	}
	if rep.Counts.ByKind == nil {
		t.Fatal("ByKind 未初始化")
	}
	for k, n := range want {
		if rep.Counts.ByKind[k] != n {
			t.Errorf("kind %s 计数 %d，期望 %d", k, rep.Counts.ByKind[k], n)
		}
	}
	for k, n := range rep.Counts.ByKind {
		if want[k] != n {
			t.Errorf("多出 kind %s: %d", k, n)
		}
	}
	if rep.Counts.Flags != 9 || rep.Counts.DefectCandidates != 5 {
		t.Errorf("flag %d 缺陷候选 %d，期望 9/5", rep.Counts.Flags, rep.Counts.DefectCandidates)
	}
	// a4 现行版本有此条号 → 不 flag；whole 与英文版本不参与。
	for _, fl := range rep.Flags {
		if fl.Citing.ArticleID == "a4" || fl.Citing.LawID == "lW" || fl.Citing.LawID == "lEU" {
			t.Errorf("不应产出的条目出现了: %+v", fl.Citing)
		}
	}
	if rep.Tool.T != "2026-01-01" || rep.Tool.TSource != TSourceFlag {
		t.Errorf("T 依据未如实标注: %+v", rep.Tool)
	}
	if rep.Counts.ChainBroken != 0 {
		t.Errorf("完整链不应有降级，实得 %d", rep.Counts.ChainBroken)
	}

	t.Run("废止链证书", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a1")
		if fl.Kind != RefKindLawRepealed || !fl.Defect {
			t.Fatalf("判据错: %s defect=%v", fl.Kind, fl.Defect)
		}
		if fl.Cited.LawStatusAtT != "已废止" || fl.Cited.WrittenArticleNo != "第五条" || fl.Cited.ArticleNumber != 5 {
			t.Errorf("被引快照错: %+v", fl.Cited)
		}
		if !strings.HasPrefix(fl.Citing.QuoteSpan.Text, "《废止法》") || !strings.HasSuffix(fl.Citing.QuoteSpan.Text, "规定") {
			t.Errorf("quote_span 应为引用短语，实得 %q", fl.Citing.QuoteSpan.Text)
		}
		if fl.Citing.DocID != "dA" || fl.Citing.SHA256 == "" {
			t.Errorf("引用方反查锚点缺失: %+v", fl.Citing)
		}
		if fl.Chain.Status != ChainStatusOK {
			t.Errorf("溯源核验状态 %s", fl.Chain.Status)
		}
		// blame：废止关系 pending → 归因未确认必须写进 note。
		if fl.Blame == nil || fl.Blame.ChangedBy == nil || fl.Blame.ChangedBy.Name != "关于废止《废止法》的决定" {
			t.Fatalf("blame 缺失: %+v", fl.Blame)
		}
		if !strings.Contains(fl.Blame.Note, "归因未确认") {
			t.Errorf("pending 归因必须如实标注，note=%q", fl.Blame.Note)
		}
	})

	t.Run("法级引用", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a2")
		if fl.Kind != RefKindLawRepealed || fl.Cited.WrittenArticleNo != "" || fl.Cited.LawStatusAtT != "已废止" {
			t.Errorf("P2 应为法级废止 flag: %+v", fl.Cited)
		}
	})

	t.Run("改号链证书", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a3")
		if fl.Kind != RefKindArticleMoved || !fl.Defect {
			t.Fatalf("判据错: %s", fl.Kind)
		}
		if fl.Cited.LawStatusAtT != "已修改" {
			t.Errorf("T 日应为已修改: %q", fl.Cited.LawStatusAtT)
		}
		ca := fl.Cited.CurrentArticle
		if ca == nil || ca.Exists || ca.SearchedVersionID != "lC_v2" {
			t.Fatalf("现行版本查证记录错: %+v", ca)
		}
		last := fl.Cited.LastVersionHavingIt
		if last == nil || last.VersionID != "lC_v1" || last.DocID != "dC1" || last.SHA256 == "" {
			t.Fatalf("最后含条号版本锚点缺失: %+v", last)
		}
		if fl.Blame == nil || fl.Blame.ChangedBy == nil || fl.Blame.ChangedBy.ConfirmStatus != "confirmed" ||
			fl.Blame.Note != "" {
			t.Errorf("confirmed 归因不应带未确认标注: %+v", fl.Blame)
		}
		if len(fl.History) != 2 {
			t.Errorf("history 应含版本链 2 行: %+v", fl.History)
		}
	})

	t.Run("条号从未存在", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a5")
		if fl.Kind != RefKindArticleMissing || !fl.Defect {
			t.Fatalf("判据错: %s", fl.Kind)
		}
		if fl.Cited.LastVersionHavingIt != nil {
			t.Errorf("历史不应有该条号: %+v", fl.Cited.LastVersionHavingIt)
		}
		if fl.Blame == nil || fl.Blame.ChangedBy != nil || !strings.Contains(fl.Blame.Note, "归因未确认") {
			t.Errorf("relation 缺失必须标注归因未确认: %+v", fl.Blame)
		}
	})

	t.Run("多候选与未入库", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a6")
		if fl.Kind != RefKindAmbiguous || fl.Defect || len(fl.Cited.Candidates) != 2 {
			t.Errorf("多候选应并列交人工且不进缺陷: %+v", fl.Cited.Candidates)
		}
		fl7 := refFlagBy(t, rep, "a7")
		if fl7.Kind != RefKindUnresolved || fl7.Defect || fl7.Cited.LawID != "" {
			t.Errorf("unresolved 不得进缺陷: %+v", fl7.Cited)
		}
	})

	t.Run("尚未生效与无版本链", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a9")
		if fl.Kind != RefKindNotYet || fl.Defect || fl.Cited.LawStatusAtT != "尚未生效" {
			t.Errorf("not_yet 桶错: %+v", fl.Cited)
		}
		fl10 := refFlagBy(t, rep, "a10")
		if fl10.Kind != RefKindStatusUnknown || fl10.Defect || fl10.Cited.LawStatusAtT != "未知" {
			t.Errorf("未知状态不应参与判定: %+v", fl10.Cited)
		}
	})

	t.Run("过渡条款提示", func(t *testing.T) {
		fl := refFlagBy(t, rep, "a8")
		if fl.Kind != RefKindLawRepealed || fl.Hint != "intended_candidate" {
			t.Errorf("hint 预标缺失: %+v", fl)
		}
	})
}

// TestRefCheckChainDowngrade 断链 = 证据不足：kind 保留、不进缺陷计数。
func TestRefCheckChainDowngrade(t *testing.T) {
	f := setupRefFixture(t)
	// 破坏引用方留证文件（模拟数据目录被外部破坏）。
	if err := os.Remove(filepath.Join(f.dir, "pdf", "dA.pdf")); err != nil {
		t.Fatal(err)
	}
	rep, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Counts.DefectCandidates != 0 {
		t.Errorf("断链后缺陷候选必须归零，实得 %d", rep.Counts.DefectCandidates)
	}
	if rep.Counts.ChainBroken != 5 {
		t.Errorf("5 个缺陷 kind 应全部降级，实得 %d", rep.Counts.ChainBroken)
	}
	fl := refFlagBy(t, rep, "a1")
	if fl.Kind != RefKindLawRepealed || fl.Chain.Status != ChainStatusBroken || len(fl.Chain.Issues) == 0 {
		t.Errorf("断链 flag 应保留 kind 并记录断点: %+v", fl.Chain)
	}
}

// TestRefCheckChainUnchecked 未给数据目录时溯源未核验，候选照常计数但状态必须标明。
func TestRefCheckChainUnchecked(t *testing.T) {
	f := setupRefFixture(t)
	rep, err := RunRefCheck(f.db, RefCheckOptions{T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	fl := refFlagBy(t, rep, "a1")
	if fl.Chain.Status != ChainStatusUnchecked || !fl.Defect {
		t.Errorf("unchecked 语义错: %+v", fl.Chain)
	}
}

// TestRefCheckTSource T 三级来源：-T > meta corpus_release_date > 语料 max(effective_date)。
func TestRefCheckTSource(t *testing.T) {
	t.Run("兜底用语料最晚生效日", func(t *testing.T) {
		f := setupRefFixture(t)
		rep, err := RunRefCheck(f.db, RefCheckOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tool.T != "2027-01-01" || rep.Tool.TSource != TSourceMax {
			t.Errorf("应回退到语料内最晚版本生效日: %+v", rep.Tool)
		}
	})
	t.Run("meta 标注发布日优先于兜底", func(t *testing.T) {
		f := setupRefFixture(t)
		f.exec(`INSERT INTO meta(key, value) VALUES('corpus_release_date', '2024-06-01')`)
		f.exec(`INSERT INTO meta(key, value) VALUES('corpus_release', 'rel-2024-06')`)
		rep, err := RunRefCheck(f.db, RefCheckOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tool.T != "2024-06-01" || rep.Tool.TSource != TSourceMeta {
			t.Errorf("meta 发布日应优先: %+v", rep.Tool)
		}
		if rep.Tool.CorpusRelease != "rel-2024-06" {
			t.Errorf("corpus_release 未带出: %q", rep.Tool.CorpusRelease)
		}
	})
	t.Run("非法 -T 必须报错而不是拿脏值判定", func(t *testing.T) {
		f := setupRefFixture(t)
		if _, err := RunRefCheck(f.db, RefCheckOptions{T: "2026-13-99"}); err == nil {
			t.Fatal("脏日期应报错")
		}
	})
}

// TestRefCheckDiff 复跑增量：语料里新写入一处僵尸引用 → 新增即红灯。
func TestRefCheckDiff(t *testing.T) {
	f := setupRefFixture(t)
	prev, err := RunRefCheck(f.db, RefCheckOptions{T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	f.article("a11", "lA_v1", "第十一条", "适用《缺号法》第五十条。", "dA", "test")
	cur, err := RunRefCheck(f.db, RefCheckOptions{T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	added, gone := RefDiff(prev.Flags, cur.Flags)
	if len(added) != 1 || added[0].Citing.ArticleID != "a11" || added[0].Kind != RefKindArticleMissing {
		t.Fatalf("应新增 a11 一处 missing，实得 %+v", added)
	}
	if len(gone) != 0 {
		t.Errorf("无消失项: %+v", gone)
	}
}

// TestRefCheckHTMLReport 报告首节即计数，corpus 未标注必须显示缺失。
func TestRefCheckHTMLReport(t *testing.T) {
	f := setupRefFixture(t)
	rep, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	html := RenderRefHTML(rep, nil)
	for _, s := range []string{"缺陷候选", "待复核", "缺失", "unresolved", "护栏"} {
		if !strings.Contains(html, s) {
			t.Errorf("HTML 报告缺少「%s」", s)
		}
	}
}

// TestRefGateOnlyDefects 闸口只数新增里的缺陷候选；unresolved/ambiguous 与断链降级不阻断。
func TestRefGateOnlyDefects(t *testing.T) {
	added := []RefFlag{
		{Kind: RefKindLawRepealed, Defect: true},
		{Kind: RefKindArticleMoved, Defect: true},
		{Kind: RefKindArticleMissing, Defect: true},
		{Kind: RefKindUnresolved},
		{Kind: RefKindAmbiguous},
		{Kind: RefKindNotYet},
		{Kind: RefKindStatusUnknown},
		{Kind: RefKindLawRepealed, Defect: false}, // 断链降级：证据不足，不阻断
	}
	if got := RefGate(added); got != 3 {
		t.Errorf("新增缺陷候选应只计 Defect=true 的 3 条，实得 %d", got)
	}
	if got := RefGate(nil); got != 0 {
		t.Errorf("无新增应 0，实得 %d", got)
	}
}

// TestRefCheckGateEndToEnd 真实语料复跑：新增缺陷候选由 RefDiff+RefGate 给出红灯数；
// 同基准重跑新增为 0；HTML 明细带指向留证文件的相对链接。
func TestRefCheckGateEndToEnd(t *testing.T) {
	f := setupRefFixture(t)
	prev, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2018-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	cur, err := RunRefCheck(f.db, RefCheckOptions{DataDir: f.dir, T: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	added, _ := RefDiff(prev.Flags, cur.Flags)
	if n := RefGate(added); n == 0 {
		t.Fatal("判定日前移后复跑应有新增缺陷候选")
	}
	added2, _ := RefDiff(cur.Flags, cur.Flags)
	if n := RefGate(added2); n != 0 {
		t.Errorf("同基准重跑红灯数应为 0，实得 %d", n)
	}

	link := func(docID string) string {
		if docID == "" {
			return ""
		}
		return "../pdf/" + docID + ".pdf"
	}
	html := RenderRefHTML(cur, link)
	for _, s := range []string{"问题明细", `<a href="../pdf/dA.pdf">引用方留证</a>`,
		"末含所引条文版本留证", "链完好", "待复核"} {
		if !strings.Contains(html, s) {
			t.Errorf("HTML 明细缺少 %q", s)
		}
	}
	if strings.Contains(html, "file://") {
		t.Error("明细不应出现绝对路径")
	}
	// link 返回空串（路径不可解析）时必须如实显示条目号，不得编链接。
	html2 := RenderRefHTML(cur, func(string) string { return "" })
	if !strings.Contains(html2, "留证路径不可解析") {
		t.Error("无路径时应如实标注，实得片段见上一断言")
	}
}
