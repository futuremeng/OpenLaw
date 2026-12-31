package parse

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParserVersionNY 纽约州法通道解析器版本（Laws API JSON 留证 → 条文切片；
// 条文边界来自 API 文档结构（逐 Section 一次 detail 调用），非文本切分——
// 与 USLM/ECFR 解析器同列版本化，article.parser_version 可追溯）。
const ParserVersionNY = ParserVersion + "+ny-us"

// ParserVersionNYFull 纽约州法全量解析器版本（逐法整树 ?full=true 留证 →
// 逐 SECTION 节点切片）。与 ParserVersionNY 分版本：条文来源形态不同
// （整树 vs 逐文档 detail），article.parser_version 必须可区分。
const ParserVersionNYFull = ParserVersionNY + "+full"

// ParserVersionNYFullRoot 单章法承载的整树解析器版本（2026-12-30 实核反转：
// LEH/NNY 两部并非空壳——整部正文在树根 CHAPTER 节点 text 里、子节点为零，
// 当轮 fail-closed 拒入是因旧版只走 SECTION 节点）。条文=根节点正文一条，
// 定位号取根 docLevelId 照录，修订日取根 activeDate 照录。与 ParserVersionNYFull
// 分版本：条文来源形态不同（根节点承载 vs 逐 SECTION），可追溯。
const ParserVersionNYFullRoot = ParserVersionNYFull + "+root"

// UNYTreeSection 整树里的一个 SECTION 节点（全量入库的条文单位）。
type UNYTreeSection struct {
	LocationID string // 定位号照录（如 120.55）
	Title      string
	Text       string
	ActiveDate string // 现行修订日（节点 activeDate 照录）
}

// unyTreeNode Laws API 结构树节点（只取用到的字段）。
type unyTreeNode struct {
	LocationID string      `json:"locationId"`
	DocLevelID string      `json:"docLevelId"` // 章级定位码（如 21-1962；单章法条文定位用）
	Title      string      `json:"title"`
	DocType    string      `json:"docType"`
	ActiveDate string      `json:"activeDate"`
	Text       *string     `json:"text"`
	Documents  *unyTreeSub `json:"documents"`
}

type unyTreeSub struct {
	Items []unyTreeNode `json:"items"`
	Size  int           `json:"size"`
}

// UNYTreeBody 整树 result 体（info + 结构树根）。
type UNYTreeBody struct {
	Info struct {
		LawID   string `json:"lawId"`
		Name    string `json:"name"`
		LawType string `json:"lawType"`
		Chapter string `json:"chapter"`
	} `json:"info"`
	Documents unyTreeNode `json:"documents"`
}

// UNYTreeLawInfo 整树元数据（入库用）。
type UNYTreeLawInfo struct {
	LawID   string
	Name    string
	LawType string
	Chapter string
}

// UNYTreeSections 整树抽取结果。
type UNYTreeSections struct {
	Law     UNYTreeLawInfo
	Section []UNYTreeSection
	Skipped int // 无 text 的 SECTION 节点数（结构噪声，非缺采）
	// RootBorne 单章法承载标记：无任何 SECTION 节点、整部正文在树根节点
	// text 里（LEH/NNY 形态），Section 恰为根节点正文一条。调用方据此选
	// 解析器版本与 notes 口径（article.parser_version 可追溯）。
	RootBorne bool
}

// ParseUNYTreeResponse 解析整树留证（/api/3/laws/{lawId}?full=true 的原始
// 响应字节）并抽取全部 SECTION 节点。fail-closed 纪律（与逐文档解析同源）：
//   - envelope 不成功 / result 为空 → 错误；
//   - 结构树分页截断（各层 items 数 != size）→ 错误（不许静默少条）；
//   - 无任何带正文的 SECTION 节点时，如实分两种形态：
//     · 根节点自身带正文（单章法承载，LEH/NNY 形态 2026-12-30 实核）→
//     条文=根节点正文一条（RootBorne=true），定位号取 docLevelId 照录；
//     · 根节点也无正文 → 错误（真空壳，不采）；
//   - 无 text 的 SECTION 节点跳过并计数（Skipped 由调用方记账，不静默）。
func ParseUNYTreeResponse(body []byte) (*UNYTreeSections, error) {
	var resp struct {
		Success bool         `json:"success"`
		Message string       `json:"message"`
		Result  *UNYTreeBody `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("整树留证不是合法 JSON: %w", err)
	}
	if !resp.Success || resp.Result == nil || resp.Result.Documents.LocationID == "" {
		return nil, fmt.Errorf("整树留证无效（success=%v）", resp.Success)
	}
	out := &UNYTreeSections{Law: UNYTreeLawInfo{
		LawID: resp.Result.Info.LawID, Name: resp.Result.Info.Name,
		LawType: resp.Result.Info.LawType, Chapter: resp.Result.Info.Chapter,
	}}
	root := &resp.Result.Documents
	if err := out.walk(root); err != nil {
		return nil, err
	}
	if len(out.Section) == 0 {
		// 单章法承载回退（2026-12-30 实核）：整部正文在树根节点 text 里、
		// 子节点为零——不是空壳，是另一种承载形态（LEH 54,741 字节 /
		// NNY 4,784 字节实核在案）。条文=一条，边界来自来源结构（根节点
		// text 字段），非文本切分；修订日取根 activeDate 照录。
		if root.Text != nil && strings.TrimSpace(*root.Text) != "" {
			loc := strings.TrimSpace(root.DocLevelID)
			if loc == "" {
				loc = strings.TrimSpace(root.LocationID)
			}
			out.Section = append(out.Section, UNYTreeSection{
				LocationID: loc,
				Title:      strings.TrimSpace(root.Title),
				Text:       *root.Text,
				ActiveDate: strings.TrimSpace(root.ActiveDate),
			})
			out.RootBorne = true
			return out, nil
		}
		return nil, fmt.Errorf("整树无任何带正文的 SECTION 节点且根节点无正文（%s）——真空壳不采", resp.Result.Info.LawID)
	}
	return out, nil
}

func (out *UNYTreeSections) walk(n *unyTreeNode) error {
	if n.Documents == nil {
		return nil
	}
	if len(n.Documents.Items) != n.Documents.Size {
		return fmt.Errorf("结构树截断：%s 层 items %d != size %d",
			n.LocationID, len(n.Documents.Items), n.Documents.Size)
	}
	for _, y := range n.Documents.Items {
		if y.DocType == "SECTION" {
			if y.Text != nil && strings.TrimSpace(*y.Text) != "" {
				out.Section = append(out.Section, UNYTreeSection{
					LocationID: strings.TrimSpace(y.LocationID),
					Title:      strings.TrimSpace(y.Title),
					Text:       *y.Text,
					ActiveDate: strings.TrimSpace(y.ActiveDate),
				})
			} else {
				out.Skipped++
			}
		}
		if err := out.walk(&y); err != nil {
			return err
		}
	}
	return nil
}
