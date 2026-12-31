package ingest

// EO 同号重刊版本链入账（拍板 559 选②，2026-12-31，item 497 续棒）：
// 同 EO 号两份留证（刊期日不同、签署日同）= 同号重刊 → 第二份按版本链入账
// 为版本 2（生效日=重刊刊期日照录），已入库版本闭合于该日（依据照录），
// 版本序 1/2。文本比对判据逐例照录：正文全等 → 重刊同文；不等 → 修订重刊。
//
// 边界（546 那棒同仓做 EO 节级拆分与派生层）：本通道只做 law/law_version 侧，
// 全文即一节显式打标（同既有 EO 入库口径），不碰节级结构字段与派生层。

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// frIngestedIssue 已入库 EO 版本的刊期日（document.publish_date，取生效日最早的存量版本）。
func frIngestedIssue(db *store.DB, lawID string) string {
	var s string
	_ = db.QueryRow(`SELECT COALESCE(d.publish_date,'') FROM law_version v JOIN document d ON d.doc_id=v.doc_id
		WHERE v.law_id=? ORDER BY v.effective_date LIMIT 1`, lawID).Scan(&s)
	return s
}

// frTextSame 重刊两份正文比对：已入库版本条文全文与本份正文是否全等
// （判据照录：同 → 重刊同文；异 → 修订重刊）。
func frTextSame(db *store.DB, lawID string, body string) bool {
	var ing string
	err := db.QueryRow(`SELECT GROUP_CONCAT(a.content, char(10)) FROM article a JOIN law_version v ON v.version_id=a.version_id WHERE v.law_id=?`, lawID).Scan(&ing)
	if err != nil || ing == "" {
		return false
	}
	return strings.TrimSpace(ing) == strings.TrimSpace(body)
}

// frVersionIngest 把同号重刊第二份按版本链入账（版本 2）：先闭合已入库版本
// （失效日=重刊刊期日，依据照录），再入新 document + law_version（生效日=
// 重刊刊期日，至现行），版本序 1/2。返回新 doc_id。
func frVersionIngest(dataDir string, db *store.DB, lawID, year, entry string, set *parse.FRPresDocSet, eo parse.FRExecutiveOrder, raw []byte, textSame bool) (string, error) {
	if set.IssueDate == "" {
		return "", fmt.Errorf("重刊刊期日解不出（不猜生效日）")
	}
	docID := lawID + "_r2"
	rel := filepath.Join("incoming", "us", "FR", "FR-"+year+".zip")
	kind := "重刊同文"
	if !textSame {
		kind = "修订重刊"
	}
	sum := sha256.Sum256([]byte(eo.Body()))
	notes := fmt.Sprintf("govinfo Federal Register 行政命令同号重刊按版本链入账（%s：%s；刊期日不同签署日同）：%s；刊期 %s（%s 期）；留证 %s 内 %s（命令正文 sha256 %s）；版本序 2（已入库版本闭合于本重刊刊期日，依据照录）；解析器 %s",
		kind, eo.IdentText, eo.IdentText, set.IssueDateText, entry, rel, entry, hex.EncodeToString(sum[:]), parse.ParserVersionFR)
	if eo.SignDateText != "" {
		notes += "；签署日原文照录：" + eo.SignDateText
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("EXECORD 原文字节切片缺失（切片器缺陷），拒入不归档假证")
	}
	// 闭合已入库版本（失效日=重刊刊期日）并编版本序 1——依据照录，不猜。
	if _, err := db.Exec(`UPDATE law_version SET expire_date=?, version_seq=1 WHERE law_id=? AND expire_date IS NULL`,
		set.IssueDate, lawID); err != nil {
		return "", fmt.Errorf("闭合已入库版本失败: %w", err)
	}
	arts := []parse.Article{{No: parse.WholeArticleNo, Content: eo.Body()}}
	fragment := filepath.Join(dataDir, "tmp-fr-eo-fragment.xml")
	if err := os.WriteFile(fragment, raw, 0o644); err != nil {
		return "", fmt.Errorf("切片落盘失败: %w", err)
	}
	defer os.Remove(fragment)
	im := &Importer{DataDir: dataDir, DB: db}
	_, err := im.Import(Request{
		DocID: docID, LawID: lawID, LawName: frEOLawName(eo),
		EffectLevel: "行政命令", VersionNo: set.IssueDate + "重刊",
		EffectiveDate: set.IssueDate, PublishDate: set.IssueDate, VersionSeq: 2,
		AllowParallel: true, // 已入库版本已闭合，区间不重叠；重刊两份同为现行文本
		SourceURL:     fmt.Sprintf("https://www.govinfo.gov/bulkdata/FR/%s/FR-%s.zip", year, year),
		SourceType:    "us-govinfo-fr", ConfirmStatus: "pending", Lang: "eng", Notes: notes,
		WholeTextMode: true, Articles: arts, PDFPath: fragment,
		MDContent:     frEOMD(eo, set),
		DocForm:       "US-EO",
		ParserVersion: parse.ParserVersionFR,
	})
	if err != nil {
		return "", fmt.Errorf("版本链入账失败: %w", err)
	}
	return docID, nil
}
