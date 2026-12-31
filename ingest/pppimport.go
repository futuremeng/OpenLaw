// pppimport.go Public Papers of the Presidents 批量解析入库（读 incoming/us/PPP/
// 年度 zip 留证包，默认离线；docs/sources-us.md P4 联邦侧小尾巴清零轮，
// 2026-12-31）。law 粒度 = 一份总统文书一法（与 FR 行政命令「一令一法」同
// 口径）：每册书内每个 <item-head>+<item-date> 是一份文书，effect_level 一律
// 「总统文书」，生效日取 item-date 原文（月份全称日年）解析 ISO，解不出
// skip_no_date（附录类无日期条目如实上报），全文即一节显式打标（同 EO 纪律，
// 卷册/顺序照录 notes），一律 pending。
//
// 写路径纪律：与 govcn/cellar/jp/ecfr/comps/fr 同一 Importer；年度 zip 留证
// （incoming/us/PPP/PPP-YYYY.zip + import_log 逐包 sha256）在采证阶段已完成
// （RunPPPEvidenceYears），本 runner 默认离线，zip 内册 XML 从留证读取。
// 零猜测：item-head 空 skip_noname（不造名）；item-date 解不出 skip_no_date；
// 根元素不符 / 切片数与解析数不等 failed 逐条列明，绝不静默错切。
package ingest

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// PPPIngestOptions PPP 批量入库参数。
type PPPIngestOptions struct {
	DryRun bool // 只解析计数，不入库
}

// PPPDocResult 单份文书的处置结果。
type PPPDocResult struct {
	LawID  string `json:"law_id"`
	Status string `json:"status"` // ok/dry_run/skip_dup_db/skip_no_date/skip_noname/failed
	Reason string `json:"reason,omitempty"`
	Book   string `json:"book,omitempty"` // 册文件名（定位用）
	Doc    string `json:"doc,omitempty"`  // 文书标题（skip 类定位用）
}

// PPPIngestReport 批量目录全量入库报告（恒等式：每份文书恰一条状态）。
type PPPIngestReport struct {
	Packages int            `json:"packages"` // 年度 zip 留证包数
	Books    int            `json:"books"`    // 解析的册数
	Docs     int            `json:"docs"`     // 文书总数
	Imported int            `json:"imported"` // 入库的文书数
	Articles int            `json:"articles"`
	Bytes    int64          `json:"bytes"`
	Years    []string       `json:"years"` // 实际入库的年度（如实盘点）
	Counts   map[string]int `json:"counts"`
	NoDate   []PPPDocResult `json:"skipped_no_date,omitempty"`
	NoName   []PPPDocResult `json:"skipped_noname,omitempty"`
	Failed   []PPPDocResult `json:"failed,omitempty"`
	DryRun   bool           `json:"dry_run,omitempty"`
}

var (
	pppZipNameRe  = regexp.MustCompile(`^PPP-(\d{4})\.zip$`)
	pppBookNameRe = regexp.MustCompile(`^PPP-(\d{4})-book(\d+)\.xml$`)
)

// RunPPPIngest 解析入库 incoming/us/PPP/ 全部年度 zip 留证包（按年度升序）。
// 单册失败不停摆；结束后计数与逐条清单如实（partial 语义 = Failed 非空）。
func RunPPPIngest(dataDir string, db *store.DB, o PPPIngestOptions) (*PPPIngestReport, error) {
	dir := filepath.Join(dataDir, "incoming", "us", "PPP")
	matches, err := filepath.Glob(filepath.Join(dir, "PPP-*.zip"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("未找到 PPP 年度 zip 留证包（%s）——先跑 openlaw-us -collection PPP -bulk 采证", dir)
	}
	sort.Slice(matches, func(i, j int) bool {
		return pppZipNameRe.FindStringSubmatch(filepath.Base(matches[i]))[1] <
			pppZipNameRe.FindStringSubmatch(filepath.Base(matches[j]))[1]
	})
	rep := &PPPIngestReport{Counts: map[string]int{}, DryRun: o.DryRun}
	yearsSeen := map[string]bool{}
	for _, zpath := range matches {
		m := pppZipNameRe.FindStringSubmatch(filepath.Base(zpath))
		if m == nil {
			rep.record(&rep.Failed, PPPDocResult{Status: "failed", Reason: "留证包名不符 PPP-<年度>.zip：" + filepath.Base(zpath)})
			continue
		}
		year := m[1]
		data, err := os.ReadFile(zpath)
		if err != nil {
			rep.record(&rep.Failed, PPPDocResult{Status: "failed", Reason: "读取留证包失败: " + err.Error()})
			continue
		}
		rep.Packages++
		rep.Bytes += int64(len(data))
		zr, err := zip.OpenReader(zpath)
		if err != nil {
			rep.record(&rep.Failed, PPPDocResult{Status: "failed", Reason: "年度 zip 打开失败: " + err.Error()})
			continue
		}
		zf := map[string]*zip.File{}
		var entries []string
		for _, fe := range zr.File {
			if !fe.FileInfo().IsDir() {
				entries = append(entries, fe.Name)
				zf[fe.Name] = fe
			}
		}
		sort.Strings(entries)
		nBooks := 0
		for _, name := range entries {
			bm := pppBookNameRe.FindStringSubmatch(filepath.Base(name))
			if bm == nil || bm[1] != year {
				continue // zip 内附属条目不成册不失败（同 FR 纪律，如实不入册）
			}
			nBooks++
			rc, err := zf[name].Open()
			if err != nil {
				rep.record(&rep.Failed, PPPDocResult{Book: name, Status: "failed", Reason: "册条目打开失败: " + err.Error()})
				continue
			}
			raw, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				rep.record(&rep.Failed, PPPDocResult{Book: name, Status: "failed", Reason: "册条目读取失败: " + err.Error()})
				continue
			}
			book, perr := parse.ParsePPPBook(name, raw)
			if perr != nil {
				rep.record(&rep.Failed, PPPDocResult{Book: name, Status: "failed", Reason: perr.Error()})
				continue
			}
			slices, sliceErr := parse.PPPBookSlices(raw)
			if sliceErr != nil && len(slices) == 0 {
				rep.record(&rep.Failed, PPPDocResult{Book: name, Status: "failed", Reason: sliceErr.Error()})
				continue
			}
			rep.Books++
			rep.Docs += len(book.Docs)
			for i := range book.Docs {
				doc := &book.Docs[i]
				var rawSlice []byte
				if sliceErr == nil && doc.RawIndex < len(slices) {
					rawSlice = slices[doc.RawIndex]
				}
				st := pppIngestDoc(db, dataDir, year, bm[2], zpath, book, doc, rawSlice, o, rep)
				if st == "ok" && !yearsSeen[year] {
					yearsSeen[year] = true
					rep.Years = append(rep.Years, year)
				}
			}
		}
		if nBooks == 0 {
			rep.record(&rep.Failed, PPPDocResult{Status: "failed", Reason: "年度 zip 内无册 XML（PPP-<年度>-book<N>.xml）"})
		}
		zr.Close()
	}
	sort.Strings(rep.Years)
	return rep, nil
}

// pppIngestDoc 单份文书的处置（返回终态，计数已记入报告）。rawSlice 为该文书
// 的原文字节切片（归档 xml/ 层用；缺失时 fail-closed 拒入）。
func pppIngestDoc(db *store.DB, dataDir, year, bookNo, zpath string, book *parse.PPPBook,
	doc *parse.PPPDoc, rawSlice []byte, o PPPIngestOptions, rep *PPPIngestReport) string {
	lawID := fmt.Sprintf("us_ppp%s_b%s_%04d", year, bookNo, doc.RawIndex+1)
	bookLabel := fmt.Sprintf("PPP-%s 第 %s 册（%s，文书序 %d）", year, bookNo, book.Book, doc.RawIndex+1)
	bodySum := sha256.Sum256([]byte(doc.Body))
	notes := fmt.Sprintf("govinfo Public Papers of the Presidents 文书入库：%s（item-head 照录）；%s；留证 %s 内 %s（文书正文 sha256 %s）；解析器 %s",
		doc.Head, bookLabel, filepath.Base(zpath), book.Book, hex.EncodeToString(bodySum[:]), parse.ParserVersionPPP)
	if doc.DateText != "" {
		notes += "；发布日期原文照录：" + doc.DateText
	}
	switch {
	case strings.TrimSpace(doc.Head) == "":
		rep.record(&rep.NoName, PPPDocResult{LawID: lawID, Status: "skip_noname", Book: book.Book, Doc: doc.Head,
			Reason: "item-head 为空（不造名）"})
		return "skip_noname"
	case doc.Date == "":
		rep.record(&rep.NoDate, PPPDocResult{LawID: lawID, Status: "skip_no_date", Book: book.Book, Doc: doc.Head,
			Reason: "item-date 缺失或解不出（附录/书前冠类条目，如实上报不猜）"})
		return "skip_no_date"
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id=?`, lawID).Scan(&n); err != nil {
		rep.record(&rep.Failed, PPPDocResult{LawID: lawID, Status: "failed", Book: book.Book, Reason: err.Error()})
		return "failed"
	}
	if n > 0 {
		rep.record(nil, PPPDocResult{LawID: lawID, Status: "skip_dup_db", Book: book.Book})
		return "skip_dup_db"
	}
	if o.DryRun {
		rep.record(nil, PPPDocResult{LawID: lawID, Status: "dry_run", Book: book.Book})
		return "dry_run"
	}
	if len(rawSlice) == 0 {
		rep.record(&rep.Failed, PPPDocResult{LawID: lawID, Status: "failed", Book: book.Book,
			Reason: "文书原文字节切片缺失（切片器缺陷），拒入不归档假证"})
		return "failed"
	}
	// 全文即一节：单条 article 承载文书全文（同 EO 显式打标纪律）。
	// 原始层归档：文书原文切片经 Importer 落 xml/ 层（同 FR/ECFR 片段归档纪律）。
	arts := []parse.Article{{No: parse.WholeArticleNo, Content: doc.Body}}
	fragment := filepath.Join(dataDir, "tmp-ppp-doc-fragment.xml")
	if err := os.WriteFile(fragment, rawSlice, 0o644); err != nil {
		rep.record(&rep.Failed, PPPDocResult{LawID: lawID, Status: "failed", Book: book.Book, Reason: "切片落盘失败: " + err.Error()})
		return "failed"
	}
	defer os.Remove(fragment)
	im := &Importer{DataDir: dataDir, DB: db}
	_, err := im.Import(Request{
		DocID: lawID, LawID: lawID, LawName: doc.Head,
		EffectLevel: "总统文书", VersionNo: doc.Date + "发布",
		EffectiveDate: doc.Date,
		SourceURL:     fmt.Sprintf("https://www.govinfo.gov/bulkdata/PPP/%s/PPP-%s.zip", year, year),
		SourceType:    "us-govinfo-ppp", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		WholeTextMode: true, Articles: arts, PDFPath: fragment,
		MDContent:     parse.PPPMD(bookLabel, doc.Head, doc.DateText, doc.Body),
		ParserVersion: parse.ParserVersionPPP,
	})
	if err != nil {
		status, reason := "failed", fmt.Sprintf("导入失败已回滚: %v", err)
		if strings.Contains(err.Error(), "doc_id 已存在") {
			status, reason = "skip_dup_db", ""
		}
		var list *[]PPPDocResult
		if status != "skip_dup_db" {
			list = &rep.Failed
		}
		rep.record(list, PPPDocResult{LawID: lawID, Status: status, Book: book.Book, Doc: doc.Head, Reason: reason})
		return status
	}
	rep.Imported++
	rep.Articles++
	rep.count("ok")
	return "ok"
}

func (r *PPPIngestReport) record(list *[]PPPDocResult, res PPPDocResult) {
	r.count(res.Status)
	if list != nil {
		*list = append(*list, res)
	}
}

func (r *PPPIngestReport) count(status string) { r.Counts[status]++ }
