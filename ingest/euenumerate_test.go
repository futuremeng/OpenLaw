package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/futuremeng/OpenLaw/store"
)

// fakeCellarEnumerate 假 Cellar SPARQL：COUNT 报 declared，SELECT DISTINCT 按
// keyset（FILTER(?celex > "last") + ORDER BY + LIMIT）从有序列表切页；
// failAfter 非空时，从该值之后发起的下一页返回 429。记录每次 SELECT 查询文本。
func fakeCellarEnumerate(t *testing.T, celexes []string, declared int, failAfter string) (*httptest.Server, *[]string) {
	t.Helper()
	var queries []string
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nAllow: /\n")
	})
	mux.HandleFunc("/sparql", func(w http.ResponseWriter, r *http.Request) {
		q, _ := url.QueryUnescape(r.URL.Query().Get("query"))
		w.Header().Set("Content-Type", "application/sparql-results+json")
		if strings.Contains(q, "COUNT(DISTINCT ?celex)") {
			fmt.Fprintf(w, `{"head":{"vars":["n"]},"results":{"bindings":[{"n":{"type":"literal","value":"%d"}}]}}`, declared)
			return
		}
		queries = append(queries, q)
		if failAfter != "" && strings.Contains(q, fmt.Sprintf(`> "%s"`, failAfter)) {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		last := ""
		if m := regexp.MustCompile(`> "([^"]+)"`).FindStringSubmatch(q); m != nil {
			last = m[1]
		}
		limit := 0
		if m := regexp.MustCompile(`LIMIT (\d+)`).FindStringSubmatch(q); m != nil {
			limit, _ = strconv.Atoi(m[1])
		}
		var out []map[string]string
		for _, x := range celexes {
			if x <= last {
				continue
			}
			out = append(out, map[string]string{"celex": x})
			if limit > 0 && len(out) >= limit {
				break
			}
		}
		fmt.Fprint(w, sparqlJSON([]string{"celex"}, out...))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &queries
}

func enumCellar(t *testing.T, srv *httptest.Server) (string, *store.DB, *Cellar) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "db", "openlaw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return dir, db, &Cellar{DataDir: dir, DB: db, MinInterval: time.Millisecond,
		Endpoint: srv.URL + "/sparql"}
}

// TestEUEnumerateQueue 正常路：keyset 分页、队列原子产出（pending/eng 有序）、
// 留证 JSON 合法、拒绝覆盖已有队列。
func TestEUEnumerateQueue(t *testing.T) {
	all := []string{"32016R0001", "32016R0002", "32016R0003", "32016R0004", "32016R0005"}
	srv, queries := fakeCellarEnumerate(t, all, 5, "")
	dir, db, c := enumCellar(t, srv)
	queuePath := filepath.Join(dir, "eu-queue.json")

	res, err := RunEUEnumerate(context.Background(), dir, db, c, EUEnumerateOptions{
		QueuePath: queuePath, InForceOnly: true, PageSize: 2,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Declared != 5 || res.Collected != 5 || res.InvalidSkipped != 0 || res.Pages != 3 {
		t.Fatalf("对账口径异常: %+v", res)
	}
	items, err := LoadEUQueue(queuePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Fatalf("队列条目 %d", len(items))
	}
	for i, it := range items {
		if it.Celex != all[i] || it.Lang != "eng" || it.Status != "pending" {
			t.Fatalf("队列第 %d 项异常: %+v", i, it)
		}
	}
	// keyset 纪律：分页只前进不回退，不得出现 OFFSET。
	for i, q := range *queries {
		if strings.Contains(q, "OFFSET") {
			t.Fatalf("第 %d 页查询用了 OFFSET: %s", i, q)
		}
	}
	if strings.Contains((*queries)[0], `> "`) {
		t.Fatalf("首页不应带 keyset 过滤: %s", (*queries)[0])
	}
	if !strings.Contains((*queries)[1], `> "32016R0002"`) {
		t.Fatalf("第 2 页 keyset 起点异常: %s", (*queries)[1])
	}
	// 留证：合法 JSON 数组的数组。
	raw, err := os.ReadFile(filepath.Join(dir, "incoming", "eu_enumerate_raw.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pages []json.RawMessage
	if err := json.Unmarshal(raw, &pages); err != nil || len(pages) != 3 {
		t.Fatalf("留证文件非法或页数异常: %v %d", err, len(pages))
	}
	// 拒绝覆盖：进行中的队列是续传真相源。
	if _, err := RunEUEnumerate(context.Background(), dir, db, c, EUEnumerateOptions{
		QueuePath: queuePath, InForceOnly: true, PageSize: 2,
	}, nil); err == nil || !strings.Contains(err.Error(), "拒绝覆盖") {
		t.Fatalf("应拒绝覆盖已有队列, got %v", err)
	}
}

// TestEUEnumerateFailClosed 中途 429：整次失败、不写队列、不留半个留证文件。
func TestEUEnumerateFailClosed(t *testing.T) {
	all := []string{"32016R0001", "32016R0002", "32016R0003", "32016R0004", "32016R0005"}
	srv, _ := fakeCellarEnumerate(t, all, 5, "32016R0004")
	dir, db, c := enumCellar(t, srv)
	queuePath := filepath.Join(dir, "eu-queue.json")

	_, err := RunEUEnumerate(context.Background(), dir, db, c, EUEnumerateOptions{
		QueuePath: queuePath, InForceOnly: true, PageSize: 2,
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "第 3 页") {
		t.Fatalf("应如实报告第 3 页失败: %v", err)
	}
	if _, err := os.Stat(queuePath); !os.IsNotExist(err) {
		t.Fatal("fail-closed：不得写出队列文件")
	}
	incoming, _ := os.ReadDir(filepath.Join(dir, "incoming"))
	for _, e := range incoming {
		if strings.HasSuffix(e.Name(), ".tmp") || strings.Contains(e.Name(), "enumerate") {
			t.Fatalf("不得残留半成品留证: %s", e.Name())
		}
	}
}

// TestEUEnumerateHonestReconciliation 无效 CELEX 跳过留样、重复合并计数、
// 对账缺口如实外报（不静默）。
func TestEUEnumerateHonestReconciliation(t *testing.T) {
	all := []string{"32016R0001", "32016R0001", "3201R0002"} // 5 位缺一位 → 无效
	srv, _ := fakeCellarEnumerate(t, all, 10, "")
	dir, db, c := enumCellar(t, srv)
	queuePath := filepath.Join(dir, "eu-queue.json")

	res, err := RunEUEnumerate(context.Background(), dir, db, c, EUEnumerateOptions{
		QueuePath: queuePath, InForceOnly: true, PageSize: 2,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Collected != 1 || res.DupesMerged != 1 || res.InvalidSkipped != 1 {
		t.Fatalf("计数异常: %+v", res)
	}
	if len(res.InvalidSample) != 2 || res.InvalidSample[0] != "3201R0002" ||
		!strings.Contains(res.InvalidSample[1], "!对账缺口 7") {
		t.Fatalf("无效样本/对账缺口外报异常: %+v", res.InvalidSample)
	}
	items, err := LoadEUQueue(queuePath)
	if err != nil || len(items) != 1 || items[0].Celex != "32016R0001" {
		t.Fatalf("队列应只含有效 CELEX: %+v %v", items, err)
	}
}

// TestEUEnumerateNoEmptyQueue 声明 0 条 = 失败，绝不产出「看起来成功」的空队列。
func TestEUEnumerateNoEmptyQueue(t *testing.T) {
	srv, _ := fakeCellarEnumerate(t, nil, 0, "")
	dir, db, c := enumCellar(t, srv)
	queuePath := filepath.Join(dir, "eu-queue.json")
	if _, err := RunEUEnumerate(context.Background(), dir, db, c, EUEnumerateOptions{
		QueuePath: queuePath, InForceOnly: true,
	}, nil); err == nil {
		t.Fatal("声明 0 条必须失败")
	}
	if _, err := os.Stat(queuePath); !os.IsNotExist(err) {
		t.Fatal("不得产出空队列")
	}
}
