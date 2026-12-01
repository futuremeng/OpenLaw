// twbulk.go 全国法规数据库官方批量 dump 通道（docs/sources-tw.md §7.6）。
//
// 入口系来源站页脚自署「API文件」（https://law.moj.gov.tw/api/swagger，
// 实查 2026-12-01）：GET /api/Ch/Law/json 与 /api/Ch/Order/json 各返回一个
// zip，内含全量列表 dump（ChLaw.json / ChOrder.json，逐件自署 LawLevel、
// pcode、日期与条文）。这是来源对批量获取的明示供给，与欧盟 cellar SPARQL、
// 日本 e-Gov API 同类。
//
// robots 例外（如实登记，§7.6）：/api/ 路径在 robots.txt 的 `Disallow: /`
// 之内——robots 约束的是爬虫，站内页脚明示供给的数据 API 是另一类通道；
// 本通道不做 robots 预检，但其余纪律不降：≥2s 礼貌限速、主机锁死逐跳复查、
// UA 如实、每次访问 import_log 留痕、tmp+rename 原子落盘、幂等复用留证。
// 详情页与 sitemap 的 robots fail-closed 预检维持原样，不受本文件影响。
package ingest

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// twBulkMaxBytes 单个批量 dump 响应上限（zip；ChOrder zip 实量 ~26 MiB，64 MiB 从严）。
const twBulkMaxBytes = 64 << 20

// twBulkSpec 单个 dump 的端点与留证文件名。
type twBulkSpec struct {
	name    string // 报告与日志标识：Law / Order
	path    string // 端点路径
	rawName string // zip 留证文件名（incoming/tw/api/ 下）
	json    string // 解包目标文件名（manifest 读取同名文件）
}

var twBulkSpecs = []twBulkSpec{
	{name: "Law", path: "/api/Ch/Law/json", rawName: "ch_law.zip", json: "ChLaw.json"},
	{name: "Order", path: "/api/Ch/Order/json", rawName: "ch_order.zip", json: "ChOrder.json"},
}

// TWBulkItem 单个 dump 的留证结果（逐条如实，不静默丢弃）。
type TWBulkItem struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Status  string `json:"status"` // ok / from_cache / failed
	Reason  string `json:"reason,omitempty"`
	RawPath string `json:"raw_path,omitempty"` // 相对数据目录
	Size    int    `json:"bytes,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	JSON    string `json:"json_path,omitempty"`
}

// TWBulkReport 批量 dump 留证报告。
type TWBulkReport struct {
	Items  []TWBulkItem `json:"items"`
	OK     int          `json:"ok"`
	Cached int          `json:"from_cache"`
	Failed int          `json:"failed"`
}

// FetchBulkAPI 拉取两个官方批量 dump 并解包落盘。幂等：zip 与解出 JSON 同时在档
// 且非空即 from_cache 复用（manifest 校验由调用方负责）。限速点与 FetchDetails
// 同源（MinInterval，地板 2s）。ctx 取消贯穿。
func (t *TWMoj) FetchBulkAPI(ctx context.Context) (*TWBulkReport, error) {
	apiDir := twAPIDir(t.DataDir)
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		return nil, err
	}
	rep := &TWBulkReport{}
	for _, sp := range twBulkSpecs {
		endpoint := t.base() + sp.path
		it := TWBulkItem{Name: sp.name, URL: endpoint}
		rawPath := filepath.Join(apiDir, sp.rawName)
		jsonPath := filepath.Join(apiDir, sp.json)
		if twFileNonEmpty(rawPath) && twFileNonEmpty(jsonPath) {
			it.Status, it.Reason = "from_cache", "留证在档，直接复用（-fetchapi 无需联网）"
			if st, err := os.Stat(rawPath); err == nil {
				it.Size = int(st.Size())
			}
			it.RawPath, it.JSON = twRelPath(t.DataDir, rawPath), twRelPath(t.DataDir, jsonPath)
			rep.Cached++
			rep.Items = append(rep.Items, it)
			continue
		}
		if err := t.wait(ctx); err != nil {
			return nil, err
		}
		body, status, ct, err := t.get(ctx, t.Policy, endpoint, twBulkMaxBytes)
		if err != nil {
			it.Status, it.Reason = "failed", err.Error()
			t.logFetch(endpoint, "", "failed", "[bulk "+sp.name+"] "+err.Error(), status, "", len(body), ct)
			rep.Failed++
			rep.Items = append(rep.Items, it)
			continue
		}
		sum := sha256.Sum256(body)
		sha := hex.EncodeToString(sum[:])
		jsonBytes, err := twUnzipSingleJSON(body)
		if err != nil {
			it.Status, it.Reason = "failed", "zip 解包失败: "+err.Error()
			t.logFetch(endpoint, "", "failed", "[bulk "+sp.name+"] "+it.Reason, status, sha, len(body), ct)
			rep.Failed++
			rep.Items = append(rep.Items, it)
			continue
		}
		if err := twAtomicWrite(rawPath, body); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			t.logFetch(endpoint, "", "failed", "[bulk "+sp.name+"] 落盘失败: "+err.Error(), status, sha, len(body), ct)
			rep.Failed++
			rep.Items = append(rep.Items, it)
			continue
		}
		if err := twAtomicWrite(jsonPath, jsonBytes); err != nil {
			it.Status, it.Reason = "failed", err.Error()
			t.logFetch(endpoint, "", "failed", "[bulk "+sp.name+"] 解包落盘失败: "+err.Error(), status, sha, len(body), ct)
			rep.Failed++
			rep.Items = append(rep.Items, it)
			continue
		}
		it.Status, it.RawPath, it.JSON, it.Size, it.SHA256 =
			"ok", twRelPath(t.DataDir, rawPath), twRelPath(t.DataDir, jsonPath), len(body), sha
		it.Reason = fmt.Sprintf("zip %d bytes → %s %d bytes", len(body), sp.json, len(jsonBytes))
		t.logFetch(endpoint, "", "ok", fmt.Sprintf("[bulk %s] zip %d bytes → %s %d bytes", sp.name, len(body), sp.json, len(jsonBytes)),
			status, sha, len(body), ct)
		rep.OK++
		rep.Items = append(rep.Items, it)
	}
	return rep, nil
}

// twUnzipSingleJSON 取 zip 中唯一的 *.json 成员（实查各 zip 恰一个成员）。
func twUnzipSingleJSON(body []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	var found *zip.File
	for _, f := range zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".json") {
			if found != nil {
				return nil, fmt.Errorf("zip 含多个 json 成员（结构变更？）: %s / %s", found.Name, f.Name)
			}
			found = f
		}
	}
	if found == nil {
		return nil, fmt.Errorf("zip 内无 json 成员")
	}
	rc, err := found.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, twBulkMaxBytes+1))
}

func twFileNonEmpty(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Size() > 0
}

// twRelPath 数据目录相对路径（报告用，与 hk/jp 同口径）。
func twRelPath(dataDir, path string) string {
	rel, _ := filepath.Rel(dataDir, path)
	return rel
}

func twAtomicWrite(path string, data []byte) error {
	tmp := path + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("落盘 %s: %w", filepath.Base(path), err)
	}
	return nil
}
