package parse

// ParserVersionNY 纽约州法通道解析器版本（Laws API JSON 留证 → 条文切片；
// 条文边界来自 API 文档结构（逐 Section 一次 detail 调用），非文本切分——
// 与 USLM/ECFR 解析器同列版本化，article.parser_version 可追溯）。
const ParserVersionNY = ParserVersion + "+ny-us"
