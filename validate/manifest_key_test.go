// manifest_key_test.go 跨工具密钥格式兼容（部署实测缺口）：openlaw-pack keygen
// 写的私钥带行尾换行，validate 必须同样容忍（pack 自身加载点早已 TrimSpace），
// 否则按 deploy.md 用同一把独立存储私钥构建 manifest 必然报「格式错误」。
package validate

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildManifestAcceptsNewlineTerminatedKey(t *testing.T) {
	dir, db, _ := setupChainFixture(t)
	_ = db

	key := filepath.Join(t.TempDir(), "sign.key")
	if err := GenerateKey(key); err != nil {
		t.Fatal(err)
	}
	seed, err := os.ReadFile(key)
	if err != nil {
		t.Fatal(err)
	}
	// pack keygen 的落盘形态：hex + 行尾换行。
	if err := os.WriteFile(key, []byte(hex.EncodeToString(hexTrim(seed))+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := BuildManifest(dir, key, "", ""); err != nil {
		t.Fatalf("pack 写的带换行私钥必须可构建 manifest: %v", err)
	}
	if err := VerifyManifest(dir); err != nil {
		t.Fatalf("构建后验签应通过: %v", err)
	}
}

func TestLoadPrivateKeyRejectsGarbage(t *testing.T) {
	dir, db, _ := setupChainFixture(t)
	_ = db
	key := filepath.Join(t.TempDir(), "bad.key")
	if err := os.WriteFile(key, []byte("not-hex\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := BuildManifest(dir, key, "", ""); err == nil {
		t.Fatal("非法私钥必须拒绝")
	}
}

func hexTrim(b []byte) []byte {
	s, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		panic(err)
	}
	return s
}
