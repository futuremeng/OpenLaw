// twlevel.go pcode→层级清单：来源站官方批量 dump 的「法規層級」自署枚举
// （docs/sources-tw.md §7.6）。
//
// 依据 2026-12-01 实查：law.moj.gov.tw 详情页的面包屑「法規類別」只给分类路径
// （机关 ＞ X目），法律与法规命令形态完全相同——留证 11,818 件全量聚合证实，
// 面包屑不含任何层级字样。层级唯一权威来源是来源站页脚自署的批量 dump
// （/api/Ch/Law/json、/api/Ch/Order/json）里的 LawLevel 字段：
// 「憲法」→ TW憲法、「法律」→ TW法律、「命令」→ TW法規命令；其余 LawLevel
// 取值（如将来出现）映射为空转人工，绝不猜。manifest 在档时层级以 manifest
// 为准、面包屑文本规则不再参与裁决——与已拍板的 Y pcode guard 同构（站内清单
// 归属即官方口径）。manifest 不在档时退回面包屑规则并在 Notes 如实标注。
package ingest

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// twAPIDir 批量 dump 留证目录（ch_law.zip/ch_order.zip 解包后的 ChLaw.json /
// ChOrder.json 所在处）。
func twAPIDir(dataDir string) string {
	return filepath.Join(dataDir, "incoming", "tw", "api")
}

// twBulkLevels 来源 LawLevel 原文 → TW 层级枚举（fail-closed：表外取值映射为空）。
var twBulkLevels = map[string]string{
	"憲法": "TW憲法",
	"法律": "TW法律",
	"命令": "TW法規命令",
}

// TWLevelEntry 单 pcode 的 manifest 条目。Level 为空 = manifest 在档但 LawLevel
// 原文不在既定枚举（调用方 fail-closed 转人工）；ModDate 为 manifest 自署
// 發布/修正日期 ISO（页面日期缺失时的保守退路，推断标注）。
type TWLevelEntry struct {
	Level       string
	SourceLevel string // LawLevel 原文照录
	ModDate     string // ISO；空 = 无
}

// TWLevels pcode（大写）→ manifest 条目。Counts 按 LawLevel 原文计数（对账用）。
type TWLevels struct {
	Entries    map[string]TWLevelEntry
	Counts     map[string]int
	UpdateDate string
}

func (l *TWLevels) Get(pcode string) (TWLevelEntry, bool) {
	e, ok := l.Entries[strings.ToUpper(strings.TrimSpace(pcode))]
	return e, ok
}

func (l *TWLevels) Size() int { return len(l.Entries) }

// LoadTWLevelManifest 从 apiDir 读取 ChLaw.json + ChOrder.json 建 manifest。
// 两个 dump 必须同时在档——缺任一个返回 os.ErrNotExist（调用方退回面包屑规则
// 并如实标注）；在档但解析失败是硬错误，不做半份 manifest。流式扫描（ChOrder
// 全文 dump 上百 MB，条文正文不进内存）。
func LoadTWLevelManifest(apiDir string) (*TWLevels, error) {
	files := []string{filepath.Join(apiDir, "ChLaw.json"), filepath.Join(apiDir, "ChOrder.json")}
	for _, f := range files {
		if _, err := os.Stat(f); err != nil {
			if os.IsNotExist(err) {
				return nil, os.ErrNotExist
			}
			return nil, err
		}
	}
	lv := &TWLevels{Entries: map[string]TWLevelEntry{}, Counts: map[string]int{}}
	for _, f := range files {
		if err := scanTWLevelDump(f, lv); err != nil {
			return nil, fmt.Errorf("批量 dump %s: %w", filepath.Base(f), err)
		}
	}
	if len(lv.Entries) == 0 {
		return nil, fmt.Errorf("批量 dump 未提取到任何 pcode（结构变更？）")
	}
	return lv, nil
}

// scanTWLevelDump 流式走一个 dump：只取顶层 UpdateDate 与 Laws[] 内每个对象的
// LawURL/LawLevel/LawModifiedDate，其余字段（含 LawArticles 大段正文）跳过。
func scanTWLevelDump(path string, lv *TWLevels) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	br, err := twStripBOM(f)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(br)
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("顶层非对象")
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		switch key.(string) {
		case "UpdateDate":
			var s string
			if err := dec.Decode(&s); err != nil {
				return err
			}
			if s != "" && lv.UpdateDate == "" {
				lv.UpdateDate = strings.TrimSpace(s)
			}
		case "Laws":
			d, err := dec.Token()
			if dd, ok := d.(json.Delim); !ok || dd != '[' {
				return fmt.Errorf("Laws 非数组: %w", err)
			}
			for dec.More() {
				if err := scanTWLevelEntry(dec, lv); err != nil {
					return err
				}
			}
			if _, err := dec.Token(); err != nil { // ']'
				return err
			}
		default:
			// 跳过不关切的字段（含 LawArticles 大段正文）：RawMessage 只扫过字节不构值。
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return err
			}
		}
	}
	return nil
}

func scanTWLevelEntry(dec *json.Decoder, lv *TWLevels) error {
	if d, err := dec.Token(); err != nil {
		return err
	} else if dd, ok := d.(json.Delim); !ok || dd != '{' {
		return fmt.Errorf("Laws 元素非对象")
	}
	var pcode, level, mod string
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		switch key.(string) {
		case "LawURL":
			var s string
			if err := dec.Decode(&s); err != nil {
				return err
			}
			if m := twPcodeQuery.FindStringSubmatch(s); m != nil {
				pcode = strings.ToUpper(m[1])
			}
		case "LawLevel":
			var s string
			if err := dec.Decode(&s); err != nil {
				return err
			}
			level = strings.TrimSpace(s)
		case "LawModifiedDate":
			var s string
			if err := dec.Decode(&s); err != nil {
				return err
			}
			mod = twDumpDateISO(s)
		default:
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return err
			}
		}
	}
	if _, err := dec.Token(); err != nil { // '}'
		return err
	}
	if pcode == "" {
		return fmt.Errorf("条目缺 LawURL pcode")
	}
	lv.Counts[level]++
	lv.Entries[pcode] = TWLevelEntry{Level: twBulkLevels[level], SourceLevel: level, ModDate: mod}
	return nil
}

// twStripBOM 实查（2026-12-01）：官方 dump 文件带 UTF-8 BOM，而 encoding/json
// 不跳 BOM（直接报 invalid character），流式解析前先剥。
func twStripBOM(r io.Reader) (*bufio.Reader, error) {
	br := bufio.NewReader(r)
	b, err := br.Peek(3)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(b) == 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		if _, err := br.Discard(3); err != nil {
			return nil, err
		}
	}
	return br, nil
}

// twDumpDateISO 批量 dump 日期「yyyymmdd」→ ISO；其他形态返回空串（不猜）。
func twDumpDateISO(s string) string {
	s = strings.TrimSpace(s)
	if len(s) != 8 {
		return ""
	}
	for i := 0; i < 8; i++ {
		if s[i] < '0' || s[i] > '9' {
			return ""
		}
	}
	y, mo, d := s[0:4], s[4:6], s[6:8]
	if mo < "01" || mo > "12" || d < "01" || d > "31" {
		return ""
	}
	return y + "-" + mo + "-" + d
}

// RunTWRelabelOptions 改标参数。
type RunTWRelabelOptions struct {
	DryRun bool
}

type TWRelabelChange struct {
	LawID string `json:"law_id"`
	Name  string `json:"name"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// RunTWRelabelReport 改标台账。恒等式 Scanned = Same + Updated + NotInManifest +
// UnknownLevel + NotPending + BadID。
type RunTWRelabelReport struct {
	DryRun         bool              `json:"dry_run"`
	ManifestUpdate string            `json:"manifest_update_date"`
	Scanned        int               `json:"scanned"`
	Same           int               `json:"same"`
	Updated        int               `json:"updated"`
	NotInManifest  int               `json:"not_in_manifest"`
	UnknownLevel   int               `json:"unknown_level"`
	NotPending     int               `json:"not_pending"` // 有非 pending 文本行，人工落判过的不动
	BadID          int               `json:"bad_id"`
	Changes        []TWRelabelChange `json:"changes,omitempty"`
}

// RunTWRelabel 按 manifest 改标法域层（docs/sources-tw.md §7.6）：把历史批次按
// 面包屑规则入库的行改到 manifest 层级（主要是误标 TW法律 的法规命令）。
// 纪律：只动 document 全部 pending 的行（人工落判过的不改）；法域由新层级重新
// 推导（TW* 恒为 TW，无变化）；逐行 import_log 留痕；manifest 不在档直接拒绝。
// 幂等：重跑全部 Same。
func RunTWRelabel(dataDir string, db *store.DB, o RunTWRelabelOptions) (*RunTWRelabelReport, error) {
	lv, err := LoadTWLevelManifest(twAPIDir(dataDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("层级 manifest 不在档（incoming/tw/api/ChLaw.json/ChOrder.json），先 -fetchapi（本命令不联网）")
	}
	if err != nil {
		return nil, err
	}
	rep := &RunTWRelabelReport{DryRun: o.DryRun, ManifestUpdate: lv.UpdateDate}
	type row struct {
		lawID, name, cur string
	}
	var rows []row
	rs, err := db.Query(`SELECT law_id, name, effect_level FROM law WHERE jurisdiction = 'TW' ORDER BY law_id`)
	if err != nil {
		return nil, err
	}
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.lawID, &r.name, &r.cur); err != nil {
			rs.Close()
			return nil, err
		}
		rows = append(rows, r)
	}
	if err := rs.Err(); err != nil {
		rs.Close()
		return nil, err
	}
	rs.Close()
	for _, r := range rows {
		rep.Scanned++
		pcode := strings.ToUpper(strings.TrimPrefix(r.lawID, "tw_"))
		if !twPcodePattern.MatchString(pcode) {
			rep.BadID++
			continue
		}
		e, ok := lv.Get(pcode)
		if !ok {
			rep.NotInManifest++ // Y 系列條約与 manifest 外条目：层级来源不在此通道，不动
			continue
		}
		if e.Level == "" {
			rep.UnknownLevel++ // manifest 在档但 LawLevel 原文未映射：fail-closed 不标
			continue
		}
		if e.Level == r.cur {
			rep.Same++
			continue
		}
		var nonPending int
		if err := db.QueryRow(`SELECT COUNT(*) FROM law_version v JOIN document d ON d.doc_id = v.doc_id
			WHERE v.law_id = ? AND d.confirm_status <> 'pending'`, r.lawID).Scan(&nonPending); err != nil {
			return nil, err
		}
		if nonPending > 0 {
			rep.NotPending++
			continue
		}
		rep.Changes = append(rep.Changes, TWRelabelChange{LawID: r.lawID, Name: r.name, From: r.cur, To: e.Level})
		if o.DryRun {
			rep.Updated++
			continue
		}
		if _, err := db.Exec(`UPDATE law SET effect_level = ?, jurisdiction = ? WHERE law_id = ?`,
			e.Level, DeriveJurisdiction(e.Level), r.lawID); err != nil {
			return nil, err
		}
		// 留痕走 import_log 既有口径（result 枚举不可自改，表迁移不成比例）：
		// result='success' + 通道前缀 reason；doc_id 取真实文档行（FK 列，查不到置 NULL）。
		var docID any
		var d string
		if err := db.QueryRow(`SELECT doc_id FROM law_version WHERE law_id = ? LIMIT 1`, r.lawID).Scan(&d); err == nil {
			docID = d
		}
		if _, err := db.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
			http_status, content_type, result, reason, created_at)
			VALUES(?,NULL,NULL,NULL,NULL,NULL,NULL,'success',?,?)`,
			docID, fmt.Sprintf("[tw-moj doc_id=%s] 层级改标（law_id=%s）%s→%s，依批量 dump manifest LawLevel「%s」（UpdateDate %s）",
				r.lawID, r.lawID, r.cur, e.Level, e.SourceLevel, lv.UpdateDate),
			time.Now().UTC().Format(time.RFC3339)); err != nil {
			return nil, err
		}
		rep.Updated++
	}
	return rep, nil
}
