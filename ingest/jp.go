package ingest

// jp.go 「日本法令」e-Gov 法令検索通道（docs/sources-jp.md §2–§5）。
// 来源：laws.e-gov.go.jp 官方 bulk 全量 XML 包（bulkdownload?file_section=1，
// 日次构建 zip：all_law_list.csv + 每 law_revision 一目录一 XML）与法令 API v2
// （/api/2/laws 枚举、/api/2/law_data 正文；无需鉴权）。zip 只含现行法；废止/
// 失効/実効性喪失侧由 /laws 枚举定位 revision、law_data 逐条限速补齐
// （docs/sources-jp.md §3 对账差 571+13 逐条实证，不得默默吞掉）。
// 纪律与 govcn/twmoj/hklm 同源：默认离线（本命令不运行则绝不联网；联网模式
// 绑定用户显式配置的代理出口）、robots 前置 fail-closed（laws 子域实测无 robots
// 规则，取证 sources-jp.md §7）、≥2s 礼貌限速、主机锁死 laws.e-gov.go.jp
// （重定向逐跳复查）、bulk zip/枚举页/正文 XML 均落 incoming/jp/ 留证、每次访问
// 写 import_log、失败逐条如实。zip 与 CSV 以同一留证包为准（CSV 从 zip 内读，
// 杜绝清单与正文错位）。多版本全收：一法一 law、每 revision 一 document+
// law_version（761 法多改订版；HK 每章一版、JP 每法 N 版，doc_id 版本级）。
// 效力层级按来源自行归类（sources-jp.md §5 拍板）：CSV 法令種別与 API law_type
// 两源交叉一致后映射 JP憲法/JP法律/JP政令/JP勅令/JP府省令/JP規則（schema v18；
// 带 JP 前缀是避撞技术标识，UI 展示按来源原文）；不一致 fail-closed 转人工。
// 生效日取来源明示施行日（CSV 和历原文经年号偏移换 ISO——明确日期的确定性换算，
// 非推断，effective_date_inferred=false；与 law_revision_id 内置施行日及 API
// amendment_enforcement_date 三方互证，不符转人工）。repeal_status Repeal/Expire
// 且有 repeal_date → 末版 expire 照录；LossOfEffectiveness/Suspend → 原文照录
// 标注不猜失效日；一律 pending。许可：公共数据利用規約 PDL 1.0 + 出典记载
// （sources-jp.md §7），来源标注入 SourceType。

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/futuremeng/OpenLaw/parse"
	"github.com/futuremeng/OpenLaw/store"
)

// JPHost bulk/API 主机锁：仅此一站。
const JPHost = "laws.e-gov.go.jp"

// JPBase 固定基址（测试经 Base 注入）。
const JPBase = "https://" + JPHost

// jpMinIntervalFloor 本通道礼貌限速下限（不可绕过，同 govcn/tw/hk ≥2s 纪律）。
const jpMinIntervalFloor = 2 * time.Second

// jpPageSize /laws 枚举分页大小（实测 limit=1000 生效）。
const jpPageSize = 1000

// jpLawsPageMaxBytes 单页 JSON 上限（实测量级数 MB，64MB 从严）。
const jpLawsPageMaxBytes = 64 << 20

// jpBulkMaxBytes bulk zip 上限（实采 285,520,145 B，512MB 从严；超限失败不截断）。
const jpBulkMaxBytes = 512 << 20

// jpXMLMaxBytes 单条法令 XML 上限（样本约 100KB，64MB 从严）。
const jpXMLMaxBytes = 64 << 20

// JPBulkZipName bulk 全量包留证文件名（相对 incoming/jp/）。
const JPBulkZipName = "jp_bulk_all_xml.zip"

// jpCSVNameInZip zip 内清单文件名（与 XML 同构建，读它即读包）。
const jpCSVNameInZip = "all_law_list.csv"

// JPCSVName 清单解出留证名（人读便利件，入库不依赖）。
const JPCSVName = "all_law_list.csv"

// JPParserVersion 法令 XML 解析器版本（进入 article.parser_version，口径同 HK/TW/EU）。
const JPParserVersion = "jplaw1-0.1"

var (
	// jpLawIDPattern e-Gov law_id 制式（15 位：3 位年 + 1 位起字母 + 11 位字母数字；
	// 新法两字母种别（105DF0000000337/326AC1000000285）与旧法单字母（122M10000001012）共存）。
	jpLawIDPattern = regexp.MustCompile(`^[0-9]{3}[A-Z][A-Z0-9]{11}$`)
	// jpWarekiPattern 和历日期原文「明治五年十一月九日」式。
	jpWarekiPattern = regexp.MustCompile(`^(明治|大正|昭和|平成|令和)(元|[一二三四五六七八九十百]+)年([一二三四五六七八九十]+)月([一二三四五六七八九十]+)日$`)
	// jpDateSegPattern law_revision_id 内嵌施行日段（8 位西年月日）。
	jpDateSegPattern = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})$`)
	// jpWSRe 折叠空白（含全角空格与不换行空格）为单空格。
	jpWSRe = regexp.MustCompile(`[\s\x{00a0}\x{3000}]+`)
	// jpRevIDInShellRE law_data_response 包装层内的 law_revision_id。
	jpRevIDInShellRE = regexp.MustCompile(`<law_revision_id>([^<]*)</law_revision_id>`)
)

// jpEraOffsets 年号→西历偏移（元年=offset+1）。和历→ISO 是明确日期的确定性
// 换算（非推断），入 notes 声明口径（docs/sources-jp.md §5）。
var jpEraOffsets = map[string]int{"明治": 1867, "大正": 1911, "昭和": 1925, "平成": 1988, "令和": 2018}

// jpKanjiNum 和数字（一二三…十…五十三…百式，兼容 ASCII 与「元」）→ 整数。
func jpKanjiNum(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if s == "元" {
		return 1, true
	}
	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return n, true
	}
	digit := func(t string) int {
		switch t {
		case "一":
			return 1
		case "二":
			return 2
		case "三":
			return 3
		case "四":
			return 4
		case "五":
			return 5
		case "六":
			return 6
		case "七":
			return 7
		case "八":
			return 8
		case "九":
			return 9
		}
		return 0
	}
	total := 0
	rest := s
	if i := strings.Index(rest, "百"); i >= 0 {
		d := 1
		if i > 0 {
			if d = digit(rest[:i]); d == 0 {
				return 0, false
			}
		}
		total += d * 100
		rest = rest[i+len("百"):]
		if rest == "" {
			return total, true
		}
	}
	if i := strings.Index(rest, "十"); i >= 0 {
		d := 1
		if i > 0 {
			if d = digit(rest[:i]); d == 0 {
				return 0, false
			}
		}
		total += d * 10
		rest = rest[i+len("十"):]
		if rest == "" {
			return total, true
		}
	}
	if rest != "" {
		d := digit(rest)
		if d == 0 {
			return 0, false
		}
		total += d
	}
	if total == 0 {
		return 0, false
	}
	return total, true
}

// JPParseWareki 和历日期原文 → ISO（确定性换算）；形态不符返回 false（fail-closed 转人工）。
func JPParseWareki(s string) (string, bool) {
	m := jpWarekiPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", false
	}
	off, ok := jpEraOffsets[m[1]]
	if !ok {
		return "", false
	}
	y, ok1 := jpKanjiNum(m[2])
	mo, ok2 := jpKanjiNum(m[3])
	d, ok3 := jpKanjiNum(m[4])
	if !ok1 || !ok2 || !ok3 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return "", false
	}
	iso := fmt.Sprintf("%04d-%02d-%02d", off+y, mo, d)
	if _, err := time.Parse("2006-01-02", iso); err != nil {
		return "", false
	}
	return iso, true
}

// JPResolveLawID 接受 e-Gov law_id（任意大小写）或 jp_ 前缀形态，归一化为
// e-Gov 制式大写 law_id；形态不符返回空串。
func JPResolveLawID(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(strings.ToLower(s), "jp_")
	s = strings.ToUpper(s)
	if jpLawIDPattern.MatchString(s) {
		return s
	}
	return ""
}

// jpFullRevID 由 CSV「本文URL」第二段与 law_id 推导 law_revision_id 全形态
// （zip 目录名实证 = law_id + "_" + URL 第二段；已带前缀则照原样）。
func jpFullRevID(lawID, rawURL string) (string, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Path == "" {
		return "", "", fmt.Errorf("本文URL 形态异常: %q", rawURL)
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segs) < 2 || segs[len(segs)-1] == "" {
		return "", "", fmt.Errorf("本文URL 缺 revision 段: %q", rawURL)
	}
	seg := segs[len(segs)-1]
	if seg == lawID {
		return "", "", fmt.Errorf("本文URL 第二段即 law_id（无 revision 段）: %q", rawURL)
	}
	if strings.HasPrefix(seg, lawID+"_") {
		return seg, seg, nil
	}
	return lawID + "_" + seg, seg, nil
}

// jpRevEmbeddedDate law_revision_id 内嵌施行日（倒数第二段 8 位西年月日）。
func jpRevEmbeddedDate(fullRevID string) string {
	parts := strings.Split(fullRevID, "_")
	if len(parts) < 2 {
		return ""
	}
	seg := parts[len(parts)-2]
	if len(parts) == 2 {
		seg = parts[0]
	}
	m := jpDateSegPattern.FindStringSubmatch(seg)
	if m == nil {
		return ""
	}
	iso := m[1] + "-" + m[2] + "-" + m[3]
	if _, err := time.Parse("2006-01-02", iso); err != nil {
		return ""
	}
	return iso
}

// JPLevelFromKind CSV 法令種別 → 效力层级（按来源自行归类，sources-jp.md §5）；
// 枚举外 fail-closed 返回空串（机器不重新定性，转人工）。
func JPLevelFromKind(kind string) string {
	switch strings.TrimSpace(kind) {
	case "憲法":
		return "JP憲法"
	case "法律":
		return "JP法律"
	case "政令":
		return "JP政令"
	case "勅令":
		return "JP勅令"
	case "府省令":
		return "JP府省令"
	case "規則":
		return "JP規則"
	}
	return ""
}

// jpLawTypeLevels API law_type 原文拆集：实测存在逗号复合自署（一 law_id 多类，
// 如「Act,CabinetOrder」16 例、「Act,ImperialOrder」3 例、「Act,MinisterialOrdinance」2 例）。
// CSV 行自署值命中集合 = 两源相容（sources-jp.md §7）；集合外 token 如实列入 fail。
func jpLawTypeLevels(lt string) (map[string]bool, []string) {
	set := map[string]bool{}
	var unparsed []string
	for _, tok := range strings.Split(lt, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if lv := JPLevelFromLawType(tok); lv != "" {
			set[lv] = true
		} else {
			unparsed = append(unparsed, tok)
		}
	}
	return set, unparsed
}

// JPLevelFromLawType API law_type 枚举 → 效力层级（与 CSV 种别两源互证用）；
// Misc 与未知值 fail-closed 返回空串。复合自署（「Act,CabinetOrder」）由
// jpLawTypeLevels 拆集，不在此处裁决。
func JPLevelFromLawType(lt string) string {
	switch lt {
	case "Constitution":
		return "JP憲法"
	case "Act":
		return "JP法律"
	case "CabinetOrder":
		return "JP政令"
	case "ImperialOrder":
		return "JP勅令"
	case "MinisterialOrdinance":
		return "JP府省令"
	case "Rule":
		return "JP規則"
	}
	return ""
}

// jpCollapse 折叠空白（XML 缩进与折行不进正文）。
func jpCollapse(s string) string {
	return strings.TrimSpace(jpWSRe.ReplaceAllString(s, " "))
}

// ---- bulk zip 与 CSV ----

func jpDir(dataDir string) string { return filepath.Join(dataDir, "incoming", "jp") }

func jpZipPath(dataDir string) string { return filepath.Join(jpDir(dataDir), JPBulkZipName) }

func jpLawdataPath(dataDir, docID string) string {
	return filepath.Join(jpDir(dataDir), "lawdata", docID+".xml")
}

func jpLawsPagePath(dataDir string, n int) string {
	return filepath.Join(jpDir(dataDir), fmt.Sprintf("laws_p%d.json", n))
}

// jpOpenZip 打开留证包并按条目名索引。
func jpOpenZip(p string) (*os.File, map[string]*zip.File, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	r, err := zip.NewReader(f, st.Size())
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	byName := make(map[string]*zip.File, len(r.File))
	for _, zf := range r.File {
		byName[zf.Name] = zf
	}
	return f, byName, nil
}

// jpCSVRow all_law_list.csv 一行（列名照来源原文，sources-jp.md §2）。
type jpCSVRow struct {
	Kind            string // 法令種別
	Num             string // 法令番号（原文）
	Name            string // 法令名（该版原文标题）
	Promulgated     string // 公布日（和历原文）
	AmendName       string // 改正法令名
	AmendNum        string // 改正法令番号
	AmendPromW      string // 改正法令公布日（和历原文）
	Enforcement     string // 施行日（和历原文）
	EnforcementNote string // 施行日備考
	LawID           string // 法令ID
	URL             string // 本文URL
	NotYet          string // 未施行（非空=尚未生效）
}

// jpLoadCSV 解析 zip 内清单（encoding/csv 处理引号内逗号；每行须 14 列）。
func jpLoadCSV(r io.Reader) ([]jpCSVRow, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 14
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("解析 all_law_list.csv 失败: %w", err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("清单为空（仅表头或残缺）——格式变更嫌疑，拒绝产出假成功")
	}
	out := make([]jpCSVRow, 0, len(rows)-1)
	for i, rec := range rows[1:] {
		row := jpCSVRow{
			Kind: rec[0], Num: rec[1], Name: rec[2], Promulgated: rec[5],
			AmendName: rec[6], AmendNum: rec[7], AmendPromW: rec[8],
			Enforcement: rec[9], EnforcementNote: rec[10], LawID: rec[11],
			URL: rec[12], NotYet: rec[13],
		}
		if jpResolveLawIDLocal(row.LawID) == "" {
			return nil, fmt.Errorf("清单第 %d 行法令ID 制式不符: %q", i+2, row.LawID)
		}
		out = append(out, row)
	}
	return out, nil
}

func jpResolveLawIDLocal(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if jpLawIDPattern.MatchString(s) {
		return s
	}
	return ""
}

// ---- /laws 枚举页 ----

type jpLawsPage struct {
	TotalCount int  `json:"total_count"`
	Count      int  `json:"count"`
	NextOffset *int `json:"next_offset"`
	Laws       []struct {
		LawInfo struct {
			LawType          string `json:"law_type"`
			LawID            string `json:"law_id"`
			LawNum           string `json:"law_num"`
			PromulgationDate string `json:"promulgation_date"`
		} `json:"law_info"`
		CurrentRevisionInfo struct {
			LawRevisionID               string  `json:"law_revision_id"`
			LawType                     string  `json:"law_type"`
			LawTitle                    string  `json:"law_title"`
			Category                    string  `json:"category"`
			AmendmentPromulgateDate     *string `json:"amendment_promulgate_date"`
			AmendmentEnforcementDate    *string `json:"amendment_enforcement_date"`
			AmendmentEnforcementComment *string `json:"amendment_enforcement_comment"`
			RepealStatus                string  `json:"repeal_status"`
			RepealDate                  *string `json:"repeal_date"`
			Mission                     string  `json:"mission"`
			CurrentRevisionStatus       string  `json:"current_revision_status"`
		} `json:"current_revision_info"`
	} `json:"laws"`
}

// jpLawMeta /laws 目录中一条法的元数据。
type jpLawMeta struct {
	LawID            string
	LawNum           string
	PromulgationDate string
	LawTypeEN        string
	Title            string
	CurrentRevID     string
	CurrEnforcement  string // current_revision_info.amendment_enforcement_date
	RepealStatus     string
	RepealDate       string
	Mission          string
}

// jpLoadLawsCatalog 读留证枚举页 laws_p<N>.json 并核验三方一致（total_count 恒等、
// 页内 laws 数与声明 count 一致、law_id 不重复、页数覆盖 total_count）。
// 任何漂移 fail-closed（先跑 openlaw-jp -enumerate，本命令不联网）。
func jpLoadLawsCatalog(dataDir string) (map[string]*jpLawMeta, int, error) {
	matches, err := filepath.Glob(filepath.Join(jpDir(dataDir), "laws_p*.json"))
	if err != nil || len(matches) == 0 {
		return nil, 0, fmt.Errorf("未找到 /laws 枚举留证页（先跑 openlaw-jp -enumerate，本命令不联网）")
	}
	total := 0
	totalCount := -1
	seen := map[string]bool{}
	meta := map[string]*jpLawMeta{}
	for _, p := range matches {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, 0, fmt.Errorf("枚举留证页复读失败 %s: %w", p, err)
		}
		var pg jpLawsPage
		if err := json.Unmarshal(raw, &pg); err != nil {
			return nil, 0, fmt.Errorf("枚举留证页解析失败 %s: %w", p, err)
		}
		if totalCount >= 0 && pg.TotalCount != totalCount {
			return nil, 0, fmt.Errorf("枚举页 total_count 漂移: %s = %d ≠ %d", filepath.Base(p), pg.TotalCount, totalCount)
		}
		totalCount = pg.TotalCount
		if pg.Count != len(pg.Laws) {
			return nil, 0, fmt.Errorf("枚举页 %s 声明 count=%d 实有 %d", filepath.Base(p), pg.Count, len(pg.Laws))
		}
		for _, l := range pg.Laws {
			id := jpResolveLawIDLocal(l.LawInfo.LawID)
			if id == "" {
				return nil, 0, fmt.Errorf("枚举页 law_id 制式不符: %q", l.LawInfo.LawID)
			}
			if seen[id] {
				return nil, 0, fmt.Errorf("枚举页 law_id 重复: %s", id)
			}
			seen[id] = true
			m := &jpLawMeta{
				LawID: id, LawNum: l.LawInfo.LawNum, PromulgationDate: l.LawInfo.PromulgationDate,
				LawTypeEN: l.LawInfo.LawType, Title: jpCollapse(l.CurrentRevisionInfo.LawTitle),
				CurrentRevID: l.CurrentRevisionInfo.LawRevisionID,
				RepealStatus: l.CurrentRevisionInfo.RepealStatus, Mission: l.CurrentRevisionInfo.Mission,
			}
			if l.CurrentRevisionInfo.AmendmentEnforcementDate != nil {
				m.CurrEnforcement = strings.TrimSpace(*l.CurrentRevisionInfo.AmendmentEnforcementDate)
			}
			if l.CurrentRevisionInfo.RepealDate != nil {
				m.RepealDate = strings.TrimSpace(*l.CurrentRevisionInfo.RepealDate)
			}
			meta[id] = m
		}
		total += len(pg.Laws)
	}
	if totalCount < 0 {
		return nil, 0, fmt.Errorf("枚举页均无 total_count——不可解析为有效目录")
	}
	if total != totalCount {
		return nil, 0, fmt.Errorf("枚举留证不完整：laws 合计 %d ≠ total_count %d（补跑 openlaw-jp -enumerate）", total, totalCount)
	}
	return meta, totalCount, nil
}

// ---- 法令 XML 解析 ----

type jpXMLSentence struct {
	Inner string `xml:",innerxml"`
}

// jpSentenceText 句子容器内部 XML → 正文行序：展平所有字符数据（Sentence/AppendedSentence
// 等子元素逐段成行，<Br> 换行，实体解码）。实测 e-Gov 正文在 <ParagraphSentence><Sentence>
// 子元素内，直接 chardata 会丢失全部本文，故取 innerxml 展平。
func jpSentenceText(s *jpXMLSentence) string {
	if s == nil {
		return ""
	}
	return jpFlattenInner(s.Inner)
}

// jpFlattenInner 子树 innerxml → 照录文本（每段 CharData 独立成行；不改写语义）。
func jpFlattenInner(inner string) string {
	var b strings.Builder
	dec := xml.NewDecoder(strings.NewReader(inner))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "" // 非法子树 = fail-closed，不产出半截正文
		}
		if cd, ok := tok.(xml.CharData); ok {
			if ln := jpCollapse(string(cd)); ln != "" {
				b.WriteString(ln + "\n")
			}
		}
	}
	return b.String()
}

type jpXMLSubitem struct {
	Title    string         `xml:"SubitemTitle"`
	Sentence *jpXMLSentence `xml:"SubitemSentence"`
}

type jpXMLItem struct {
	Title    string         `xml:"ItemTitle"`
	Sentence *jpXMLSentence `xml:"ItemSentence"`
	Subitems []jpXMLSubitem `xml:"Subitem"`
}

type jpXMLColumn struct {
	Num      string         `xml:"Num,attr"`
	Sentence *jpXMLSentence `xml:"Sentence"`
}

type jpXMLParagraph struct {
	Caption  string         `xml:"ParagraphCaption"`
	NumText  string         `xml:"ParagraphNum"`
	Sentence *jpXMLSentence `xml:"ParagraphSentence"`
	Columns  []jpXMLColumn  `xml:"Column"`
	Items    []jpXMLItem    `xml:"Item"`
}

type jpXMLArticle struct {
	Num        string           `xml:"Num,attr"`
	Caption    string           `xml:"ArticleCaption"`
	Title      string           `xml:"ArticleTitle"`
	Paragraphs []jpXMLParagraph `xml:"Paragraph"`
}

type jpXMLSection struct {
	Title    string         `xml:"SectionTitle"`
	Articles []jpXMLArticle `xml:"Article"`
}

type jpXMLChapter struct {
	Title    string         `xml:"ChapterTitle"`
	Articles []jpXMLArticle `xml:"Article"`
	Sections []jpXMLSection `xml:"Section"`
}

type jpXMLSuppl struct {
	Label      string           `xml:"SupplProvisionLabel"`
	Articles   []jpXMLArticle   `xml:"Article"`
	Paragraphs []jpXMLParagraph `xml:"Paragraph"`
}

type jpXMLLaw struct {
	XMLName         xml.Name `xml:"Law"`
	Era             string   `xml:"Era,attr"`
	Lang            string   `xml:"Lang,attr"`
	LawType         string   `xml:"LawType,attr"`
	Num             string   `xml:"Num,attr"`
	Year            string   `xml:"Year,attr"`
	PromulgateMonth string   `xml:"PromulgateMonth,attr"`
	PromulgateDay   string   `xml:"PromulgateDay,attr"`
	LawNum          string   `xml:"LawNum"`
	LawBody         struct {
		LawTitle       string `xml:"LawTitle"`
		EnactStatement string `xml:"EnactStatement"`
		MainProvision  *struct {
			Preamble *jpXMLSentence `xml:"Preamble"`
			Articles []jpXMLArticle `xml:"Article"`
			Chapters []jpXMLChapter `xml:"Chapter"`
			Sections []jpXMLSection `xml:"Section"`
		} `xml:"MainProvision"`
		SupplProvisions     []jpXMLSuppl `xml:"SupplProvision"`
		EnactmentProvisions *struct {
			SupplProvisions []jpXMLSuppl `xml:"SupplProvision"`
		} `xml:"EnactmentProvisions"`
		AmendmentProvisions []struct {
			Inner string `xml:",innerxml"`
		} `xml:"AmendmentProvisions>AmendmentProvision"`
	} `xml:"LawBody"`
}

// jpParseText 本法规解析产出（Articles 预置模式，条文边界来自 XML 结构）。
type jpParseText struct {
	Title         string
	LawNum        string
	RootEra       string
	RootLawType   string
	RootNum       string
	RootYear      string
	RootPromISO   string // 根属性 Era/Year/PromulgateMonth/PromulgateDay 拼合（有值才拼）
	Articles      []parse.Article
	Markdown      string
	DupNos        []string // 条目号碰撞原样补注记录
	EmptyChapters []string // 有章题无条文的章（如实标注，章题不凭空成条）
	HasEnact      bool     // 公布文仅入 md 层
}

// jpRenderParagraphs 项/号/款按原文行序展开（每 Sentence 独立行；标签为原文照录）。
func jpRenderParagraphs(b *strings.Builder, ps []jpXMLParagraph) {
	for _, p := range ps {
		if c := jpCollapse(p.Caption); c != "" {
			b.WriteString(c + "\n")
		}
		if n := jpCollapse(p.NumText); n != "" {
			b.WriteString(n + "\n")
		}
		if p.Sentence != nil {
			for _, ln := range strings.Split(jpSentenceText(p.Sentence), "\n") {
				if ln = jpCollapse(ln); ln != "" {
					b.WriteString(ln + "\n")
				}
			}
		}
		for _, c := range p.Columns {
			if c.Num != "" {
				b.WriteString(c.Num + "\n")
			}
			if c.Sentence != nil {
				for _, ln := range strings.Split(jpSentenceText(c.Sentence), "\n") {
					if ln = jpCollapse(ln); ln != "" {
						b.WriteString(ln + "\n")
					}
				}
			}
		}
		for _, it := range p.Items {
			if t := jpCollapse(it.Title); t != "" {
				b.WriteString(t + "\n")
			}
			if it.Sentence != nil {
				for _, ln := range strings.Split(jpSentenceText(it.Sentence), "\n") {
					if ln = jpCollapse(ln); ln != "" {
						b.WriteString(ln + "\n")
					}
				}
			}
			for _, si := range it.Subitems {
				if t := jpCollapse(si.Title); t != "" {
					b.WriteString(t + "\n")
				}
				if si.Sentence != nil {
					if ln := jpCollapse(jpSentenceText(si.Sentence)); ln != "" {
						b.WriteString(ln + "\n")
					}
				}
			}
		}
	}
}

// jpRenderArticle 一条 Article 正文（见出し原文行 + 各项）。
func jpRenderArticle(b *strings.Builder, a *jpXMLArticle) {
	if c := jpCollapse(a.Caption); c != "" {
		b.WriteString(c + "\n")
	}
	jpRenderParagraphs(b, a.Paragraphs)
}

// JPParseLawXML 解析 e-Gov 法令 XML → 条目 + md 层全文。第/項/号层级照原文；
// 附則按 SupplProvisionLabel 原文成条（改正 XML 的 AmendmentProvisions 按出现
// 顺序「改正N」展平照录，机器不改写语义）；前文入「前文」条目。
func JPParseLawXML(raw []byte) (*jpParseText, error) {
	var lx jpXMLLaw
	if err := xml.Unmarshal(raw, &lx); err != nil {
		return nil, fmt.Errorf("法令 XML 解析失败: %w", err)
	}
	if lx.LawBody.LawTitle == "" && lx.LawNum == "" {
		return nil, fmt.Errorf("法令 XML 无 LawTitle/LawNum——结构漂移嫌疑，拒绝产出空文")
	}
	p := &jpParseText{
		Title: jpCollapse(lx.LawBody.LawTitle), LawNum: jpCollapse(lx.LawNum),
		RootEra: lx.Era, RootLawType: lx.LawType, RootNum: lx.Num, RootYear: lx.Year,
		HasEnact: strings.TrimSpace(lx.LawBody.EnactStatement) != "",
	}
	if lx.Era != "" && lx.Year != "" && lx.PromulgateMonth != "" && lx.PromulgateDay != "" {
		if off, ok := jpEraOffsets[jpEraJPName(lx.Era)]; ok {
			if y, e := strconv.Atoi(lx.Year); e == nil {
				p.RootPromISO = fmt.Sprintf("%04d-%s-%s", off+y, lx.PromulgateMonth, lx.PromulgateDay)
			}
		}
	}
	seq := map[string]int{}
	flush := func(no, content string) {
		content = strings.TrimSpace(content)
		if no == "" || content == "" {
			return
		}
		if seq[no] > 0 {
			base := no
			for seq[base] > 0 {
				seq[base]++
				base = fmt.Sprintf("%s(%d)", no, seq[base])
			}
			no = base
			p.DupNos = append(p.DupNos, no)
		} else {
			seq[no] = 1
		}
		p.Articles = append(p.Articles, parse.Article{No: no, Content: content})
	}
	addArticle := func(a *jpXMLArticle) {
		no := jpCollapse(a.Title)
		if no == "" {
			no = "第" + a.Num + "条"
		}
		var b strings.Builder
		jpRenderArticle(&b, a)
		flush(no, b.String())
	}
	addSuppl := func(s *jpXMLSuppl) {
		label := jpCollapse(s.Label)
		if label == "" {
			label = "附則"
		}
		if len(s.Articles) > 0 {
			for _, a := range s.Articles {
				no := label + jpCollapse(a.Title)
				var b strings.Builder
				jpRenderArticle(&b, &a)
				flush(no, b.String())
			}
			return
		}
		var b strings.Builder
		jpRenderParagraphs(&b, s.Paragraphs)
		flush(label, b.String())
	}
	if mp := lx.LawBody.MainProvision; mp != nil {
		if pw := jpCollapse(jpSentenceText(mp.Preamble)); pw != "" {
			flush("前文", pw)
		}
		for _, a := range mp.Articles {
			a := a
			addArticle(&a)
		}
		addScopes := func(title string, arts []jpXMLArticle, secs []jpXMLSection) {
			t := jpCollapse(title)
			counted := len(arts)
			for _, s := range secs {
				counted += len(s.Articles)
			}
			if t != "" && counted == 0 {
				p.EmptyChapters = append(p.EmptyChapters, t)
			}
			first := true
			emit := func(a *jpXMLArticle) {
				no := jpCollapse(a.Title)
				if no == "" {
					no = "第" + a.Num + "条"
				}
				var b strings.Builder
				if first && t != "" {
					b.WriteString(t + "\n")
				}
				first = false
				jpRenderArticle(&b, a)
				flush(no, b.String())
			}
			for i := range arts {
				emit(&arts[i])
			}
			for _, s := range secs {
				st := jpCollapse(s.Title)
				sfirst := true
				for i := range s.Articles {
					a := s.Articles[i]
					no := jpCollapse(a.Title)
					if no == "" {
						no = "第" + a.Num + "条"
					}
					var b strings.Builder
					if first && t != "" {
						b.WriteString(t + "\n")
					} else if sfirst && st != "" {
						b.WriteString(st + "\n")
					}
					first, sfirst = false, false
					jpRenderArticle(&b, &a)
					flush(no, b.String())
				}
			}
		}
		for _, c := range mp.Chapters {
			addScopes(c.Title, c.Articles, c.Sections)
		}
		for _, s := range mp.Sections {
			addScopes("", nil, []jpXMLSection{s})
		}
	}
	for _, s := range lx.LawBody.SupplProvisions {
		addSuppl(&s)
	}
	if ep := lx.LawBody.EnactmentProvisions; ep != nil {
		for _, s := range ep.SupplProvisions {
			addSuppl(&s)
		}
	}
	for i, ap := range lx.LawBody.AmendmentProvisions {
		// 改正条文案：子树文本展平照录（改正语义不改写；条目号「改正N」为顺序标识）。
		txt := jpFlattenInner(ap.Inner)
		flush(fmt.Sprintf("改正%d", i+1), txt)
	}

	var md strings.Builder
	if p.Title != "" {
		md.WriteString("# " + p.Title + "\n\n")
	}
	if p.LawNum != "" {
		md.WriteString("法令番号：" + p.LawNum + "\n\n")
	}
	if enact := jpCollapse(lx.LawBody.EnactStatement); enact != "" {
		md.WriteString("公布文：" + enact + "\n\n")
	}
	for _, a := range p.Articles {
		md.WriteString("## " + a.No + "\n\n")
		if p.LawNum != "" {
			md.WriteString(a.Content + "\n\n")
			continue
		}
		md.WriteString(a.Content + "\n\n")
	}
	p.Markdown = strings.TrimSpace(md.String())
	return p, nil
}

// jpEraJPName 根属性 Era 拉丁名 → 和历汉字年号（RootPromISO 拼合用）。
func jpEraJPName(en string) string {
	switch en {
	case "Meiji":
		return "明治"
	case "Taisho":
		return "大正"
	case "Showa":
		return "昭和"
	case "Heisei":
		return "平成"
	case "Reiwa":
		return "令和"
	}
	return ""
}

// ---- 联网模式（枚举留证 / law_data 补正文 / bulk 包）----

// JPSource e-Gov 客户端。默认离线：只有显式跑联网模式才发请求。
type JPSource struct {
	DataDir     string
	DB          *store.DB
	Policy      FetchPolicy
	MinInterval time.Duration // 礼貌限速；低于 2s 一律按 2s
	Base        string        // 空 = JPBase（仅测试注入 httptest）
	Force       bool
	robots      *RobotsCache
	lastFetch   time.Time
}

func (s *JPSource) base() string {
	if s.Base != "" {
		return strings.TrimRight(s.Base, "/")
	}
	return JPBase
}

func (s *JPSource) host() string {
	if s.Base != "" {
		if u, err := url.Parse(s.Base); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	return JPHost
}

func (s *JPSource) interval() time.Duration {
	if s.MinInterval < jpMinIntervalFloor {
		return jpMinIntervalFloor
	}
	return s.MinInterval
}

func (s *JPSource) wait(ctx context.Context) error {
	if d := s.interval() - time.Since(s.lastFetch); d > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d):
		}
	}
	s.lastFetch = time.Now()
	return nil
}

func (s *JPSource) client(pol FetchPolicy) *http.Client {
	return &http.Client{Timeout: pol.Timeout, Transport: transportOf(pol), CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return fmt.Errorf("重定向次数过多")
		}
		if hh := req.URL.Hostname(); hh != s.host() {
			return fmt.Errorf("重定向离开允许主机（%s），拒绝: %s", s.host(), req.URL.String())
		}
		return nil
	}}
}

func (s *JPSource) fetchToFile(ctx context.Context, pol FetchPolicy, endpoint, dst string, maxBytes int64) (int, string, int64, string, error) {
	if pol.Timeout == 0 {
		pol.Timeout = 300 * time.Second
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, "", 0, "", err
	}
	if pol.UserAgent == "" {
		pol.UserAgent = defaultUserAgent()
	}
	req.Header.Set("User-Agent", pol.UserAgent)
	resp, err := s.client(pol).Do(req)
	if err != nil {
		return 0, "", 0, "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode != http.StatusOK {
		trunc, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return resp.StatusCode, "", 0, ct, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(trunc)))
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return resp.StatusCode, "", 0, ct, err
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return resp.StatusCode, "", 0, ct, err
	}
	hasher := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(resp.Body, maxBytes+1))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp)
		return resp.StatusCode, "", n, ct, fmt.Errorf("下载中断: %w", err)
	}
	if n > maxBytes {
		os.Remove(tmp)
		return resp.StatusCode, hex.EncodeToString(hasher.Sum(nil)), n, ct, fmt.Errorf("响应超过 %d 字节上限（实际 %d）", maxBytes, n)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return resp.StatusCode, "", n, ct, fmt.Errorf("落盘失败: %w", err)
	}
	return resp.StatusCode, hex.EncodeToString(hasher.Sum(nil)), n, ct, nil
}

func (s *JPSource) logFetch(endpoint, result, reason string, status int, sha string, size int64, contentType string) {
	if s.DB == nil {
		return
	}
	_, _ = s.DB.Exec(`INSERT INTO import_log(doc_id, source_url, file_path, file_size, sha256,
		http_status, content_type, result, reason, created_at)
		VALUES(NULL,?,NULL,?,?,?,?,?,?,?)`,
		endpoint, size, nullable(sha), status, nullable(contentType), result,
		"[jp] "+reason, time.Now().UTC().Format(time.RFC3339))
}

func (s *JPSource) robotsAllowed(ctx context.Context, endpoint string) error {
	if s.robots == nil {
		s.robots = NewRobotsCache(s.Policy)
	}
	if ok, why := s.robots.Allowed(ctx, endpoint); !ok {
		return fmt.Errorf("robots 策略拒绝: %s", why)
	}
	return nil
}

// JPPageResult 单枚举页结果。
type JPPageResult struct {
	Page      int    `json:"page"`
	URL       string `json:"url"`
	RawPath   string `json:"raw_path"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
	Count     int    `json:"count"`
	Total     int    `json:"total"`
	FromCache bool   `json:"from_cache"`
}

// JPEnumReport 枚举留证汇总。
type JPEnumReport struct {
	Total     int            `json:"total"`
	Pages     int            `json:"pages"`
	Fetched   int            `json:"fetched"`
	FromCache int            `json:"from_cache"`
	Cancelled int            `json:"cancelled"`
	Partial   bool           `json:"partial"`
	Files     []JPPageResult `json:"files"`
}

// FetchLawsPages GET /api/2/laws?limit=1000&offset=… 逐页留证 incoming/jp/laws_p<N>.json。
// 留证存在且可核验即复用（不请求、不写日志）；中断 = partial 如实保留已采页。
func (s *JPSource) FetchLawsPages(ctx context.Context) (*JPEnumReport, error) {
	rep := &JPEnumReport{}
	// 第 1 页拿 total_count。
	total, res, err := s.fetchLawsPage(ctx, 1)
	if err != nil {
		return rep, err
	}
	rep.Files = append(rep.Files, *res)
	rep.Pages++
	if res.FromCache {
		rep.FromCache++
	} else {
		rep.Fetched++
	}
	rep.Total = total
	pages := (total + jpPageSize - 1) / jpPageSize
	for n := 2; n <= pages; n++ {
		if err := ctx.Err(); err != nil {
			rep.Cancelled = pages - n + 1
			rep.Partial = true
			return rep, fmt.Errorf("枚举中断（partial）: %w", err)
		}
		t2, res, err := s.fetchLawsPage(ctx, n)
		if err != nil {
			rep.Partial = true
			return rep, fmt.Errorf("第 %d 页失败（已留证 %d 页）: %w", n, rep.Pages, err)
		}
		if t2 != total {
			return rep, fmt.Errorf("第 %d 页 total_count 漂移: %d ≠ %d", n, t2, total)
		}
		rep.Files = append(rep.Files, *res)
		rep.Pages++
		if res.FromCache {
			rep.FromCache++
		} else {
			rep.Fetched++
		}
	}
	return rep, nil
}

func (s *JPSource) fetchLawsPage(ctx context.Context, n int) (int, *JPPageResult, error) {
	dst := jpLawsPagePath(s.DataDir, n)
	endpoint := fmt.Sprintf("%s/api/2/laws?limit=%d&offset=%d", s.base(), jpPageSize, (n-1)*jpPageSize)
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 && !s.Force {
		raw, err := os.ReadFile(dst)
		if err != nil {
			return 0, nil, fmt.Errorf("留证复读失败: %w", err)
		}
		var pg jpLawsPage
		if err := json.Unmarshal(raw, &pg); err != nil || pg.Count != len(pg.Laws) || pg.TotalCount <= 0 {
			return 0, nil, fmt.Errorf("留证枚举页不可用（%s；可 -force 重拉）", filepath.Base(dst))
		}
		sum, err := fileSHA256(dst)
		if err != nil {
			return 0, nil, err
		}
		rel, _ := filepath.Rel(s.DataDir, dst)
		return pg.TotalCount, &JPPageResult{Page: n, URL: endpoint, RawPath: rel, SHA256: sum,
			Size: st.Size(), Count: len(pg.Laws), Total: pg.TotalCount, FromCache: true}, nil
	}
	pol := s.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 120 * time.Second
	}
	if err := s.wait(ctx); err != nil {
		return 0, nil, err
	}
	if err := s.robotsAllowed(ctx, endpoint); err != nil {
		s.logFetch(endpoint, "failed", err.Error(), 0, "", 0, "application/json")
		return 0, nil, err
	}
	status, sha, size, ct, err := s.fetchToFile(ctx, pol, endpoint, dst, jpLawsPageMaxBytes)
	if err != nil {
		s.logFetch(endpoint, "failed", err.Error(), status, sha, size, ct)
		return 0, nil, err
	}
	raw, err := os.ReadFile(dst)
	if err != nil {
		s.logFetch(endpoint, "failed", "留证复读失败: "+err.Error(), status, sha, size, ct)
		return 0, nil, err
	}
	var pg jpLawsPage
	if err := json.Unmarshal(raw, &pg); err != nil {
		s.logFetch(endpoint, "failed", "枚举页解析失败: "+err.Error(), status, sha, size, ct)
		return 0, nil, fmt.Errorf("枚举页已下载但解析失败: %w", err)
	}
	if pg.Count != len(pg.Laws) || pg.TotalCount <= 0 {
		s.logFetch(endpoint, "failed", "枚举页口径异常", status, sha, size, ct)
		return 0, nil, fmt.Errorf("枚举页口径异常（count=%d laws=%d total=%d）——API 格式漂移嫌疑", pg.Count, len(pg.Laws), pg.TotalCount)
	}
	s.logFetch(endpoint, "success", fmt.Sprintf("枚举页 p%d（count %d / total %d）", n, pg.Count, pg.TotalCount), status, sha, size, ct)
	rel, _ := filepath.Rel(s.DataDir, dst)
	return pg.TotalCount, &JPPageResult{Page: n, URL: endpoint, RawPath: rel, SHA256: sha,
		Size: size, Count: pg.Count, Total: pg.TotalCount}, nil
}

// JPFileResult law_data 补正文单条结果。
type JPFileResult struct {
	RevID  string `json:"rev_id"`
	DocID  string `json:"doc_id"`
	URL    string `json:"url"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Status string `json:"status"` // downloaded/from_cache/failed
	Reason string `json:"reason,omitempty"`
}

// JPFetchReport law_data 补正文汇总。
type JPFetchReport struct {
	Total         int            `json:"total"`
	Downloaded    int            `json:"downloaded"`
	FromCache     int            `json:"from_cache"`
	SkippedFuture int            `json:"skipped_future"` // 未施行版不入库（sources-jp.md §6），不耗限速请求
	Bytes         int64          `json:"bytes"`
	Cancelled     int            `json:"cancelled"`
	Partial       bool           `json:"partial"`
	Failed        []JPFileResult `json:"failed"`
}

// FetchMissing 对 zip 无正文的 revision（废止/失効侧 + 对账差异）逐条
// GET /api/2/law_data?law_revision_id=…&response_format=xml 留证 lawdata/。
// ≥2s/条；单条失败不停摆；中断 = partial 如实保留。调用方显式触发才联网。
func (s *JPSource) FetchMissing(ctx context.Context) (*JPFetchReport, error) {
	meta, _, err := jpLoadLawsCatalog(s.DataDir)
	if err != nil {
		return nil, err
	}
	zipFile, byName, zerr := jpOpenZip(jpZipPath(s.DataDir))
	if zerr != nil {
		return nil, fmt.Errorf("打开 bulk 留证包失败: %w（先下载留证）", zerr)
	}
	defer zipFile.Close()
	// 需要正文的 revision 全集 = CSV 各行 + 目录现行 revision（zip 无条目者）。
	want := map[string]string{} // fullRevID → lawID
	for _, m := range meta {
		if m.CurrentRevID != "" {
			want[m.CurrentRevID] = m.LawID
		}
	}
	if f := byName[jpCSVNameInZip]; f != nil {
		if rc, err := f.Open(); err == nil {
			rows, cerr := jpLoadCSV(rc)
			rc.Close()
			if cerr == nil {
				for _, row := range rows {
					lawID := jpResolveLawIDLocal(row.LawID)
					if full, _, perr := jpFullRevID(lawID, row.URL); perr == nil {
						want[full] = lawID
					}
				}
			}
		}
	}
	var missing []string
	today := time.Now().UTC().Format("2006-01-02")
	skippedFuture := 0
	for full := range want {
		if d := jpRevEmbeddedDate(full); d != "" && d > today {
			skippedFuture++ // 未施行版：入库侧不采，限速请求也不耗（bulk 包已留文本）
			continue
		}
		docID := "jp_" + strings.ToLower(full)
		if _, err := os.Stat(jpLawdataPath(s.DataDir, docID)); err == nil {
			continue
		}
		if _, ok := byName[full+"/"+full+".xml"]; ok {
			continue
		}
		missing = append(missing, full)
	}
	sort.Strings(missing)
	rep := &JPFetchReport{Total: len(missing), SkippedFuture: skippedFuture}
	pol := s.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 120 * time.Second
	}
	for i, full := range missing {
		if err := ctx.Err(); err != nil {
			rep.Cancelled = len(missing) - i
			rep.Partial = true
			return rep, fmt.Errorf("补采中断（partial）: %w", err)
		}
		docID := "jp_" + strings.ToLower(full)
		dst := jpLawdataPath(s.DataDir, docID)
		endpoint := fmt.Sprintf("%s/api/2/law_data/%s?response_format=xml", s.base(), url.PathEscape(full))
		if st, err := os.Stat(dst); err == nil && st.Size() > 0 && !s.Force {
			rep.FromCache++
			rep.Bytes += st.Size()
			continue
		}
		if err := s.wait(ctx); err != nil {
			rep.Cancelled = len(missing) - i
			rep.Partial = true
			return rep, fmt.Errorf("补采中断（partial）: %w", err)
		}
		if err := s.robotsAllowed(ctx, endpoint); err != nil {
			s.logFetch(endpoint, "failed", err.Error(), 0, "", 0, "application/xml")
			rep.Failed = append(rep.Failed, JPFileResult{RevID: full, DocID: docID, URL: endpoint, Status: "failed", Reason: err.Error()})
			continue
		}
		status, sha, size, ct, ferr := s.fetchToFile(ctx, pol, endpoint, dst, jpXMLMaxBytes)
		if ferr != nil {
			s.logFetch(endpoint, "failed", ferr.Error(), status, sha, size, ct)
			rep.Failed = append(rep.Failed, JPFileResult{RevID: full, DocID: docID, URL: endpoint, Status: "failed", Reason: ferr.Error()})
			continue
		}
		s.logFetch(endpoint, "success", "law_data 补正文 "+full, status, sha, size, ct)
		rep.Downloaded++
		rep.Bytes += size
	}
	if len(rep.Failed) > 0 {
		rep.Partial = true
	}
	return rep, nil
}

// FetchBulk 下载 bulk 全量包留证 incoming/jp/jp_bulk_all_xml.zip（留证存在即复用）。
func (s *JPSource) FetchBulk(ctx context.Context) (*JPFileResult, error) {
	dst := jpZipPath(s.DataDir)
	endpoint := s.base() + "/bulkdownload?file_section=1&only_xml_flag=true"
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 && !s.Force {
		sum, err := fileSHA256(dst)
		if err != nil {
			return nil, fmt.Errorf("留证复读失败: %w", err)
		}
		rel, _ := filepath.Rel(s.DataDir, dst)
		return &JPFileResult{DocID: "", URL: endpoint, Path: rel, SHA256: sum, Size: st.Size(), Status: "from_cache"}, nil
	}
	pol := s.Policy
	if pol.Timeout == 0 {
		pol.Timeout = 900 * time.Second
	}
	if err := s.wait(ctx); err != nil {
		return nil, err
	}
	if err := s.robotsAllowed(ctx, endpoint); err != nil {
		s.logFetch(endpoint, "failed", err.Error(), 0, "", 0, "application/zip")
		return nil, err
	}
	status, sha, size, ct, err := s.fetchToFile(ctx, pol, endpoint, dst, jpBulkMaxBytes)
	if err != nil {
		s.logFetch(endpoint, "failed", err.Error(), status, sha, size, ct)
		return nil, err
	}
	s.logFetch(endpoint, "success", fmt.Sprintf("bulk 包留证 %d 字节", size), status, sha, size, ct)
	rel, _ := filepath.Rel(s.DataDir, dst)
	return &JPFileResult{URL: endpoint, Path: rel, SHA256: sha, Size: size, Status: "downloaded"}, nil
}

// ---- 入库 ----

// JPIngestOptions 入库选项（全程离线：只读留证 zip/枚举页/lawdata）。
type JPIngestOptions struct {
	Law    string // 单法模式：e-Gov law_id（任意大小写）或 jp_ 前缀；空 = 批量
	Limit  int    // 最多处理法数（0 = 全部）
	DryRun bool   // 只解析计数不入库
}

// JPIngestItem 单法结果（逐法如实；版本级异常在 Reason 里逐版列出）。
type JPIngestItem struct {
	LawID    string `json:"law_id"`
	Status   string `json:"status"` // ok/dry_run/partial_ok/skip_dup_db/skip_no_meta/skip_no_zip/skip_no_entry/skip_no_date/skip_future/conflict/failed
	Versions int    `json:"versions"`
	Imported int    `json:"imported"`
	Articles int    `json:"articles"`
	Reason   string `json:"reason,omitempty"`
}

// JPIngestReport 批量入库报告。
type JPIngestReport struct {
	CatalogTotal int            `json:"catalog_total"`
	Laws         int            `json:"laws"`
	Imported     int            `json:"imported"`
	Counts       map[string]int `json:"counts"`
	Items        []JPIngestItem `json:"items"`
}

func (r *JPIngestReport) add(it JPIngestItem) {
	r.Items = append(r.Items, it)
	r.Laws++
	r.Imported += it.Imported
	if r.Counts == nil {
		r.Counts = map[string]int{}
	}
	r.Counts[it.Status]++
}

// jpRevPlan 一个 revision 的入库计划（生效日三方：rev_id 内置/CSV 和历/API，
// 逐法解析时互证；出处全部入 notes 留痕）。
type jpRevPlan struct {
	FullID      string
	Seg         string // URL 第二段（拼 SourceURL）
	Eff         string // 互证结果
	EffEmbed    string
	EffCSV      string
	EffCSVRaw   string
	EffCSVBad   string // 和历原文存在但换算失败（如实列出）
	EffAPI      string
	EffSrc      []string
	Kind        string // CSV 法令種別原文（空 = 无 CSV 行，仅 API 侧）
	Title       string // 版法令名原文
	PromW       string // 公布日和历原文
	PromISO     string
	AmendName   string
	AmendNum    string
	AmendPromW  string
	EnforceNote string
	NotYet      string
	Src         string // zip 条目 / law_data
}

// RunJPIngest 解析留证 zip/CSV/枚举页/lawdata 并入库。绝不联网；幂等（doc_id 已在库
// = skip_dup_db 版级）；一律 pending；zip 缺失/条目缺失/日期不符/两源层级冲突都
// fail-closed 转对应状态，不产出假成功。多版本按生效日升序 AutoExpirePrior 接续；
// 已施行版同法同日多版 = 真冲突转人工。未施行版（CSV「未施行」列「○」，与未来
// 施行日实测一一对应）不入库：e-Gov 于施行日当日才合并同日多改正，合并前文本未定，
// 且同日多未施行版无法进入严格版本链（importer 不变量）；尾个已施行版 expire 取
// 最早未来施行日（该日起本文失效为来源明示事实），其后区间如实留缺，未施行文本
// 已在 bulk 包留证，施行日后补采。
func RunJPIngest(dataDir string, db *store.DB, o JPIngestOptions) (*JPIngestReport, error) {
	meta, total, err := jpLoadLawsCatalog(dataDir)
	if err != nil {
		return nil, err
	}
	zf, byName, zerr := jpOpenZip(jpZipPath(dataDir))
	if zerr != nil {
		return nil, fmt.Errorf("打开 bulk 留证包失败: %w（先跑 openlaw-jp -bulk 下载留证，本命令不联网）", zerr)
	}
	defer zf.Close()
	cf := byName[jpCSVNameInZip]
	if cf == nil {
		return nil, fmt.Errorf("留证包内缺 %s——格式漂移嫌疑，拒绝按 namelist 猜测入库", jpCSVNameInZip)
	}
	craw, err := func() ([]byte, error) {
		rc, err := cf.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, jpBulkMaxBytes))
	}()
	if err != nil {
		return nil, fmt.Errorf("读取 zip 内清单失败: %w", err)
	}
	rows, err := jpLoadCSV(strings.NewReader(string(craw)))
	if err != nil {
		return nil, err
	}
	filter := ""
	if strings.TrimSpace(o.Law) != "" {
		filter = JPResolveLawID(o.Law)
		if filter == "" {
			return nil, fmt.Errorf("law_id 形态不符（e-Gov 制式或 jp_ 前缀）: %q", o.Law)
		}
	}
	revs := map[string][]*jpRevPlan{} // lawID → 计划（按 FullID 去重）
	seen := map[string]bool{}
	kinds := map[string]map[string]bool{}
	for _, row := range rows {
		lawID := jpResolveLawIDLocal(row.LawID)
		if lawID == "" {
			continue // jpLoadCSV 已拒
		}
		if filter != "" && lawID != filter {
			continue
		}
		full, seg, perr := jpFullRevID(lawID, row.URL)
		if perr != nil {
			continue
		}
		if seen[full] {
			continue // CSV 内重复行（正常包不应有；入库幂等由 doc_id 检查兑底）
		}
		seen[full] = true
		if kinds[lawID] == nil {
			kinds[lawID] = map[string]bool{}
		}
		kinds[lawID][row.Kind] = true
		pl := &jpRevPlan{
			FullID: full, Seg: seg, Kind: strings.TrimSpace(row.Kind), Title: jpCollapse(row.Name),
			PromW: strings.TrimSpace(row.Promulgated), AmendName: strings.TrimSpace(row.AmendName),
			AmendNum: strings.TrimSpace(row.AmendNum), AmendPromW: strings.TrimSpace(row.AmendPromW),
			NotYet: strings.TrimSpace(row.NotYet), EnforceNote: strings.TrimSpace(row.EnforcementNote),
			EffEmbed: jpRevEmbeddedDate(full), Src: "bulk zip 条目",
		}
		if e := strings.TrimSpace(row.Enforcement); e != "" {
			if iso, ok := JPParseWareki(e); ok {
				pl.EffCSV, pl.EffCSVRaw = iso, e
			} else {
				pl.EffCSVBad = e
			}
		}
		if p := strings.TrimSpace(row.Promulgated); p != "" {
			if iso, ok := JPParseWareki(p); ok {
				pl.PromISO = iso
			}
		}
		revs[lawID] = append(revs[lawID], pl)
	}
	// 废止/失効侧 + zip 现行差异：目录有法而 CSV 无现行 revision 者 → 补一条 api 源版本。
	for lawID, m := range meta {
		if filter != "" && lawID != filter {
			continue
		}
		if m.CurrentRevID == "" || seen[m.CurrentRevID] {
			continue
		}
		seen[m.CurrentRevID] = true
		pl := &jpRevPlan{
			FullID: m.CurrentRevID, Seg: strings.TrimPrefix(m.CurrentRevID, lawID+"_"),
			EffAPI: m.CurrEnforcement, EffEmbed: jpRevEmbeddedDate(m.CurrentRevID), Src: "law_data",
		}
		revs[lawID] = append(revs[lawID], pl)
	}
	lawIDs := make([]string, 0, len(revs))
	for id := range revs {
		lawIDs = append(lawIDs, id)
	}
	sort.Strings(lawIDs)

	im := &Importer{DataDir: dataDir, DB: db}
	rep := &JPIngestReport{CatalogTotal: total}
	done := 0
	for _, lawID := range lawIDs {
		if o.Limit > 0 && done >= o.Limit {
			continue
		}
		done++
		m := meta[lawID]
		plans := revs[lawID]
		it := JPIngestItem{LawID: lawID, Versions: len(plans)}
		var fail []string
		if m == nil {
			it.Status, it.Reason = "skip_no_meta", "CSV 法令ID 不在 /laws 目录（两源对不上，逐条如实转人工）"
			rep.add(it)
			continue
		}
		// 层级两源互证（按来源自行归类；机器不重新定性）。
		level := ""
		levels := map[string]bool{}
		for k := range kinds[lawID] {
			lv := JPLevelFromKind(k)
			if lv == "" {
				fail = append(fail, fmt.Sprintf("conflict: CSV 法令種別「%s」不在枚举归类（sources-jp.md §5）", k))
				continue
			}
			levels[lv] = true
		}
		if len(levels) > 1 {
			var ls []string
			for l := range levels {
				ls = append(ls, l)
			}
			sort.Strings(ls)
			fail = append(fail, "conflict: CSV 内同法法令種別不一致 "+strings.Join(ls, "/"))
		}
		for l := range levels {
			level = l
		}
		apiLevels, apiUnparsed := jpLawTypeLevels(m.LawTypeEN)
		switch {
		case len(apiLevels) == 0 && len(apiUnparsed) > 0:
			fail = append(fail, fmt.Sprintf("conflict: API law_type「%s」不在枚举归类", m.LawTypeEN))
		case level != "" && len(apiLevels) > 0 && !apiLevels[level]:
			fail = append(fail, fmt.Sprintf("conflict: 两源层级相左 CSV「%s」API「%s」，不裁决转人工", level, m.LawTypeEN))
		case level == "" && len(apiLevels) == 1:
			for l := range apiLevels {
				level = l
			}
		case level == "" && len(apiLevels) > 1:
			fail = append(fail, fmt.Sprintf("conflict: API law_type「%s」自署多类而 CSV 无行可裁，不裁决转人工", m.LawTypeEN))
		}
		if level == "" && len(fail) == 0 {
			fail = append(fail, "skip_no_meta: 两源皆无法定层级（不猜，转人工）")
		}
		if len(fail) > 0 {
			it.Status, it.Reason = jpFailStatus(fail), strings.Join(fail, "; ")
			rep.add(it)
			continue
		}
		name := m.Title
		if name == "" {
			for _, pl := range plans {
				if pl.Title != "" {
					name = pl.Title
					break
				}
			}
		}
		if name == "" {
			it.Status, it.Reason = "skip_no_meta", "现行版 law_title 与 CSV 法令名均空，转人工"
			rep.add(it)
			continue
		}
		// 生效日三方互证（rev_id 内置 × CSV 和历换算 × API enforcement date）。
		var bad string
		for _, pl := range plans {
			var cands, srcs []string
			if pl.EffEmbed != "" {
				cands = append(cands, pl.EffEmbed)
				srcs = append(srcs, "law_revision_id 内置施行日")
			}
			if pl.EffCSV != "" {
				cands = append(cands, pl.EffCSV)
				srcs = append(srcs, "CSV 施行日和历原文「"+pl.EffCSVRaw+"」")
			}
			if pl.EffAPI != "" {
				cands = append(cands, pl.EffAPI)
				srcs = append(srcs, "API amendment_enforcement_date")
			}
			if len(cands) == 0 {
				if pl.EffCSVBad != "" {
					bad = fmt.Sprintf("revision %s CSV 施行日「%s」和历换算失败", pl.FullID, pl.EffCSVBad)
				} else {
					bad = fmt.Sprintf("revision %s 各源均无明示施行日", pl.FullID)
				}
				break
			}
			same := true
			for _, c := range cands[1:] {
				if c != cands[0] {
					same = false
					bad = fmt.Sprintf("revision %s 生效日多源不符 %v（不裁决，转人工）", pl.FullID, cands)
					break
				}
			}
			if !same {
				break
			}
			pl.Eff, pl.EffSrc = cands[0], srcs
		}
		if bad != "" {
			st := "skip_no_date"
			if strings.Contains(bad, "多源不符") {
				st = "conflict"
			}
			it.Status, it.Reason = st, bad
			rep.add(it)
			continue
		}
		sort.Slice(plans, func(i, j int) bool {
			if plans[i].Eff != plans[j].Eff {
				return plans[i].Eff < plans[j].Eff
			}
			return plans[i].FullID < plans[j].FullID
		})
		// 未施行（施行日在未来）版分区：plans 已按 Eff 升序，future 保序。
		today := time.Now().UTC().Format("2006-01-02")
		var live, future []*jpRevPlan
		for _, pl := range plans {
			if pl.Eff > today {
				future = append(future, pl)
			} else {
				live = append(live, pl)
			}
		}
		if len(future) > 0 && (m.RepealStatus == "Repeal" || m.RepealStatus == "Expire") {
			fail = append(fail, fmt.Sprintf("conflict: API repeal_status「%s」但 CSV 存在 %d 个未来施行版，两源相左，不裁决转人工", m.RepealStatus, len(future)))
			it.Status, it.Reason = "conflict", strings.Join(fail, "; ")
			rep.add(it)
			continue
		}
		tie := false
		for i := 1; i < len(live); i++ {
			if live[i].Eff == live[i-1].Eff {
				tie = true
			}
		}
		if tie {
			it.Status, it.Reason = "conflict", "同法同日多版（已施行版真冲突，须人工裁定）"
			rep.add(it)
			continue
		}
		if len(live) == 0 {
			it.Status = "skip_future"
			it.Reason = fmt.Sprintf("整法未施行（N=%d 版，最早施行日 %s），bulk 包已留证，施行日合并后补采", len(future), future[0].Eff)
			rep.add(it)
			continue
		}
		// 废止标记版分区（TW 同日废止判例 2026-11-29：左闭右开零区间机器不裁决——
		// 不得臆造次日失效日，也不得置空 expire 假装仍生效）。尾个已施行版
		// 施行日 == repeal_date 时即 e-Gov 废止标记版（废止法同日施行，
		// amendment_type 8/3）：该版不入库，链取前缀，入库尾版 expire 按该日截止；
		// 标记版本体留证 lawdata 层，报告 conflict 行转人工。
		stampEff, stampFull := "", ""
		chain := live
		if (m.RepealStatus == "Repeal" || m.RepealStatus == "Expire") && m.RepealDate != "" &&
			live[len(live)-1].Eff == m.RepealDate {
			stampEff, stampFull = m.RepealDate, live[len(live)-1].FullID
			chain = live[:len(live)-1]
		}
		if len(future) > 0 {
			fail = append(fail, fmt.Sprintf("skip_future: %d 个未施行版未入库（最早施行日 %s；e-Gov 施行日当日合并同日多改正，文本未定；bulk 包已留证，施行后补采）", len(future), future[0].Eff))
		}
		nextFuture := ""
		if len(future) > 0 {
			nextFuture = future[0].Eff
		}
		imported, dup, dry, arts := 0, 0, 0, 0
		for i, pl := range chain {
			docID := "jp_" + strings.ToLower(pl.FullID)
			var n int
			if err := db.QueryRow(`SELECT COUNT(*) FROM document WHERE doc_id = ?`, docID).Scan(&n); err != nil {
				fail = append(fail, fmt.Sprintf("failed: %s 查重失败: %v", docID, err))
				continue
			}
			if n > 0 {
				dup++
				continue
			}
			raw, srcNote, xerr := jpRevXML(dataDir, byName, pl.FullID, docID)
			if xerr != nil {
				fail = append(fail, fmt.Sprintf("skip_no_entry: %s %v", docID, xerr))
				continue
			}
			parsed, perr := JPParseLawXML(raw)
			if perr != nil {
				fail = append(fail, fmt.Sprintf("failed: %s %v", docID, perr))
				continue
			}
			expire := ""
			if i == len(chain)-1 {
				switch {
				case stampEff != "":
					expire = stampEff
				case (m.RepealStatus == "Repeal" || m.RepealStatus == "Expire") && m.RepealDate != "":
					if m.RepealDate > pl.Eff {
						expire = m.RepealDate
					} else {
						fail = append(fail, fmt.Sprintf("conflict: %s 施行日 %s 不早于废止日 %s（时效区间矛盾，机器不裁决转人工）", docID, pl.Eff, m.RepealDate))
						continue
					}
				case nextFuture != "" && nextFuture > pl.Eff:
					expire = nextFuture
				}
			}
			promISO := pl.PromISO
			if promISO == "" {
				promISO = m.PromulgationDate
			}
			notes := jpBuildNotes(m, lawID, pl, level, name, parsed, srcNote)
			if i == len(chain)-1 && stampEff != "" {
				notes += "；e-Gov 废止标记版于 " + stampEff + " 同日施行并废止（零区间不入库，本版区间按该日截止）"
			}
			if expire == nextFuture && nextFuture != "" {
				notes += "；未施行版定于 " + nextFuture + " 施行并取代本文（未施行文本 bulk 包留证未入库，该日起区间如实留缺待补）"
			}
			if o.DryRun {
				dry++
				arts += len(parsed.Articles)
				continue
			}
			if _, ierr := im.Import(Request{
				DocID:           docID,
				LawID:           "jp_" + strings.ToLower(lawID),
				LawName:         name,
				EffectLevel:     level,
				VersionNo:       strings.ToLower(pl.FullID),
				EffectiveDate:   pl.Eff,
				ExpireDate:      expire,
				SourceURL:       JPBase + "/law/" + lawID + "/" + pl.Seg,
				SourceType:      "e-Gov 法令検索 bulk XML / law_data（公共数据利用規約 PDL 1.0，出典：デジタル庁）",
				PublishDate:     promISO,
				ConfirmStatus:   "pending",
				Notes:           notes,
				PDFPath:         jpLawdataPath(dataDir, docID),
				AutoExpirePrior: true,
				Lang:            "jpn",
				WholeTextForce:  len(parsed.Articles) == 0,
				Articles:        parsed.Articles,
				MDContent:       parsed.Markdown,
				ParserVersion:   JPParserVersion,
			}); ierr != nil {
				fail = append(fail, fmt.Sprintf("failed: %s %v", docID, ierr))
				continue
			}
			imported++
			arts += len(parsed.Articles)
		}
		if stampEff != "" {
			if !o.DryRun && len(chain) > 0 {
				// 前版已在库（dup）时补 expire 截止：仅在缺失时写入，不推翻已有值。
				if _, err := db.Exec(`UPDATE law_version SET expire_date=?
					WHERE law_id=? AND effective_date=? AND expire_date IS NULL`,
					stampEff, "jp_"+strings.ToLower(lawID), chain[len(chain)-1].Eff); err != nil {
					fail = append(fail, fmt.Sprintf("failed: %s 前版 expire 按废止标记日 %s 截止失败: %v", lawID, stampEff, err))
				}
			}
			docS := "jp_" + strings.ToLower(stampFull)
			extra := fmt.Sprintf("前版 expire 已按该日截止；标记版正文留证 lawdata/%s.xml", docS)
			if len(chain) == 0 {
				extra = fmt.Sprintf("本法无机读层留证的前版（目录侧仅 /laws 现行版一条，law_data 原版修订号 404 实证）；标记版正文留证 lawdata/%s.xml，原版待补录", docS)
			}
			fail = append(fail, fmt.Sprintf("conflict: %s 施行=废止同日 %s（e-Gov 废止标记版：左闭右开零区间不入库，%s；转人工）", docS, stampEff, extra))
		}
		it.Imported, it.Articles = imported, arts
		switch {
		case imported == 0 && len(chain) > 0 && dup == len(chain):
			it.Status = "skip_dup_db"
			if len(fail) > 0 {
				it.Reason = strings.Join(fail, "; ")
			}
		case dry > 0:
			it.Status = "dry_run"
			it.Reason = fmt.Sprintf("name=%s level=%s versions=%d articles=%d", name, level, len(plans), arts)
			if len(fail) > 0 {
				it.Reason += "; " + strings.Join(fail, "; ")
			}
		case imported > 0 && len(fail) == 0:
			it.Status = "ok"
		case imported > 0:
			it.Status, it.Reason = "partial_ok", strings.Join(fail, "; ")
		default:
			it.Status, it.Reason = jpFailStatus(fail), strings.Join(fail, "; ")
		}
		rep.add(it)
	}
	return rep, nil
}

// jpFailStatus 从逐版失败行归一级状态（conflict > skip_* > failed）。
func jpFailStatus(fail []string) string {
	st := "failed"
	for _, f := range fail {
		if strings.HasPrefix(f, "conflict:") {
			return "conflict"
		}
		if strings.HasPrefix(f, "skip_no_entry") {
			st = "skip_no_entry"
		}
		if strings.HasPrefix(f, "skip_no_meta") && st == "failed" {
			st = "skip_no_meta"
		}
		if strings.HasPrefix(f, "skip_future") && st == "failed" {
			st = "skip_future"
		}
	}
	return st
}

// jpUnwrapLawData law_data 留证 raw 拆包装：该端点返回 <law_data_response> 外壳，
// 内层 <law_full_text> 才嵌 <Law>（bulk zip 条目是纯 Law 原文，不经此函数）。
// law_revision_id 与请求 full 不符 = 留证错位，fail-closed；shell 内找不到
// <law_full_text>/<Law> 同样 fail-closed，不返回半截原文。
func jpUnwrapLawData(raw []byte, wantFull string) ([]byte, error) {
	if !bytes.Contains(raw, []byte("<law_data_response")) {
		return raw, nil
	}
	m := jpRevIDInShellRE.FindSubmatch(raw)
	if m == nil || !strings.EqualFold(string(m[1]), wantFull) {
		got := "<缺失>"
		if m != nil {
			got = string(m[1])
		}
		return nil, fmt.Errorf("law_data 留证 law_revision_id「%s」与请求「%s」不符（留证错位，fail-closed）", got, wantFull)
	}
	i := bytes.Index(raw, []byte("<law_full_text"))
	if i < 0 {
		return nil, fmt.Errorf("law_data 包装层内无 <law_full_text>")
	}
	seg := raw[i:]
	j := bytes.Index(seg, []byte("<Law "))
	if j < 0 {
		j = bytes.Index(seg, []byte("<Law>"))
	}
	if j < 0 {
		return nil, fmt.Errorf("law_data 包装层内无 <Law>")
	}
	k := bytes.LastIndex(seg, []byte("</Law>"))
	if k <= j {
		return nil, fmt.Errorf("law_data 包装层内 </Law> 缺失")
	}
	return seg[j : k+len("</Law>")], nil
}

// jpRevXML 取一版正文：lawdata 留证层优先（law_data raw 拆包装后解析，落盘文件
// 保持原样），其次 zip 条目解出并原子落盘留证（zip 条目即原文不拆）。
// 两处皆空 = fail-closed（废止侧提示先跑 -fetch-missing，本命令不联网）。
func jpRevXML(dataDir string, byName map[string]*zip.File, full, docID string) ([]byte, string, error) {
	p := jpLawdataPath(dataDir, docID)
	if raw, err := os.ReadFile(p); err == nil && len(raw) > 0 {
		u, uerr := jpUnwrapLawData(raw, full)
		if uerr != nil {
			return nil, "", uerr
		}
		return u, "lawdata 留证层", nil
	}
	zf := byName[full+"/"+full+".xml"]
	if zf == nil {
		return nil, "", fmt.Errorf("zip 无该版条目且 lawdata 留证缺失（如属废止/失効侧：先跑 openlaw-jp -fetch-missing 补采，本命令不联网）")
	}
	rc, err := zf.Open()
	if err != nil {
		return nil, "", fmt.Errorf("zip 条目打开失败: %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(rc, jpXMLMaxBytes+1))
	rc.Close()
	if err != nil {
		return nil, "", fmt.Errorf("zip 条目读取失败: %w", err)
	}
	if len(raw) > jpXMLMaxBytes {
		return nil, "", fmt.Errorf("条目超过 %d 字节上限", jpXMLMaxBytes)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, "", err
	}
	tmp := p + ".part"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		os.Remove(tmp)
		return nil, "", fmt.Errorf("留证写入失败: %w", err)
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return nil, "", fmt.Errorf("留证落盘失败: %w", err)
	}
	return raw, "bulk zip 条目 " + full + "/" + full + ".xml", nil
}

// jpBuildNotes 溯源说明（原文照录 + 两源互证口径 + 诚实标注）。
func jpBuildNotes(m *jpLawMeta, lawID string, pl *jpRevPlan, level, name string, parsed *jpParseText, src string) string {
	b := []string{fmt.Sprintf("e-Gov 法令検索 bulk/API 入库：law_id %s / law_revision_id %s", lawID, pl.FullID)}
	num := m.LawNum
	if strings.TrimSpace(num) == "" {
		num = parsed.LawNum
	}
	b = append(b, "法令番号原文「"+num+"」")
	if pl.Kind != "" {
		b = append(b, fmt.Sprintf("层级：CSV 法令種別「%s」+API law_type「%s」→「%s」（按来源自行归类，sources-jp.md §5）", pl.Kind, m.LawTypeEN, level))
		if strings.Contains(m.LawTypeEN, ",") {
			b = append(b, "API law_type 为复合自署（一 law_id 多类），CSV 种别值命中其 token 集合=两源相容（sources-jp.md §7）")
		}
	} else {
		b = append(b, fmt.Sprintf("层级：API law_type「%s」→「%s」（CSV 无该版行，仅单源，sources-jp.md §5）", m.LawTypeEN, level))
	}
	b = append(b, "版本法令名原文「"+pl.Title+"」；现行名「"+name+"」；版 XML 题「"+parsed.Title+"」")
	if pl.PromW != "" {
		b = append(b, fmt.Sprintf("公布日和历原文「%s」→ISO %s（年号偏移确定性换算，非推断）", pl.PromW, pl.PromISO))
		if m.PromulgationDate != "" && pl.PromISO != "" && pl.PromISO != m.PromulgationDate {
			b = append(b, "注意：CSV 公布日换算与 API promulgation_date 不符，两者照录待人工")
		}
	} else if m.PromulgationDate != "" {
		b = append(b, "公布日（API）"+m.PromulgationDate)
	}
	if pl.AmendName != "" || pl.AmendNum != "" {
		b = append(b, fmt.Sprintf("改正法令「%s／%s／公布 %s」", pl.AmendName, pl.AmendNum, pl.AmendPromW))
	}
	if len(pl.EffSrc) > 0 {
		b = append(b, "施行日 "+pl.Eff+"（出处："+strings.Join(pl.EffSrc, " × ")+"，三方互证一致）")
	}
	if pl.EnforceNote != "" {
		b = append(b, "施行日备考「"+pl.EnforceNote+"」")
	}
	if pl.NotYet != "" {
		b = append(b, "未施行原文「"+pl.NotYet+"」（尚未生效，施行日按源列明）")
	}
	b = append(b, fmt.Sprintf("repeal_status「%s」repeal_date「%s」mission「%s」", m.RepealStatus, m.RepealDate, m.Mission))
	switch m.RepealStatus {
	case "LossOfEffectiveness":
		b = append(b, "来源状态「LossOfEffectiveness（実効性喪失）」照录，不猜 expire_date，人工落判")
	case "Suspend":
		b = append(b, "来源状态「Suspend（停止中）」照录，不猜 expire_date，人工落判")
	}
	b = append(b, fmt.Sprintf("版 XML 根属性 Era=%s Year=%s LawType=%s Num=%s", parsed.RootEra, parsed.RootYear, parsed.RootLawType, parsed.RootNum))
	if parsed.RootPromISO != "" {
		b = append(b, "根属性公布日 "+parsed.RootPromISO)
	}
	b = append(b, "来源："+src)
	if parsed.HasEnact {
		b = append(b, "公布文入 md 层，未单独成条")
	}
	if len(parsed.Articles) == 0 {
		b = append(b, "XML 无条文边界结构，全文即一节（whole-text 模式）")
	}
	if len(parsed.DupNos) > 0 {
		b = append(b, "条目号按出现顺序原样补注 "+strings.Join(parsed.DupNos, "、"))
	}
	if len(parsed.EmptyChapters) > 0 {
		b = append(b, "有章题无条文之章未凭空成条："+strings.Join(parsed.EmptyChapters, "、"))
	}
	b = append(b, "解析器 "+JPParserVersion)
	b = append(b, "出典：デジタル庁 e-Gov 法令検索（公共数据利用規約 PDL 1.0）")
	return strings.Join(b, "；")
}
