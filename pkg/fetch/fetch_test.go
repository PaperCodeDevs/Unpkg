package fetch

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSign(t *testing.T) {
	params := map[string]string{
		"app_ver": "81152", "channel": "110", "env": "0", "os_type": "1", "uin": "100108500",
	}
	if got := sign(params); got != "8f38621deb2834dbf3ed83a79940f864" {
		t.Fatalf("sign = %s", got)
	}
}

func TestSyncLive(t *testing.T) {
	if os.Getenv("MW_PKG_FETCH_TEST") != "1" {
		t.Skip("set MW_PKG_FETCH_TEST=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	st, err := Sync(ctx, Options{Kinds: []string{"game_script"}})
	if err != nil {
		t.Fatal(err)
	}
	gs, ok := st.Find("game_script")
	if !ok {
		t.Fatal("缺 game_script")
	}
	for _, p := range []string{gs.Base, gs.Patch} {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("缺文件 %s", p)
		}
	}
	t.Logf("base=%s patch=%s", filepath.Base(gs.Base), filepath.Base(gs.Patch))
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestVerifiedRejectsWrongMD5(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.pkg")
	if err := os.WriteFile(p, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if verified(p, PkgFile{Size: 6, MD5: md5Hex("hello")}) {
		t.Fatal("长度不符仍命中")
	}
	if verified(p, PkgFile{Size: 5, MD5: md5Hex("hellp")}) {
		t.Fatal("md5 不符仍命中")
	}
	if !verified(p, PkgFile{Size: 5, MD5: md5Hex("hello")}) {
		t.Fatal("正确 md5 未命中")
	}
}
