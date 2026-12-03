package fetch

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSign(t *testing.T) {
	params := map[string]string{
		"app_ver": "81152", "channel": "110", "env": "0", "os_type": "1", "uin": "100108500",
	}
	const key = "placeholder-key"
	got, err := sign(params, key)
	if err != nil {
		t.Fatal(err)
	}
	sum := md5.Sum([]byte("app_ver=81152&channel=110&env=0&os_type=1&uin=100108500" + key))
	if want := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("sign = %s want %s", got, want)
	}
	if _, err := sign(params, ""); err == nil {
		t.Fatal("空密钥应报错")
	}
}

func TestSanitizeRejectsBadInput(t *testing.T) {
	ok := PkgFile{
		URL:  "https://mwu-cdn-pre.mini1.cn/basic/pkg/a.pkg",
		MD5:  "ffdad853bd416720d603088517e80963",
		Size: 1024, Ver: 160086,
	}
	if err := sanitize(&ok); err != nil {
		t.Fatalf("合法包被拒: %v", err)
	}
	cases := []PkgFile{
		{URL: "http://mwu-cdn-pre.mini1.cn/a.pkg", MD5: ok.MD5, Size: 1024, Ver: 1},
		{URL: "https://evil.com/a.pkg", MD5: ok.MD5, Size: 1024, Ver: 1},
		{URL: "https://mini1.cn.evil.com/a.pkg", MD5: ok.MD5, Size: 1024, Ver: 1},
		{URL: "https://mwu-cdn-pre.mini1.cn:8443/a.pkg", MD5: ok.MD5, Size: 1024, Ver: 1},
		{URL: "https://user@mwu-cdn-pre.mini1.cn/a.pkg", MD5: ok.MD5, Size: 1024, Ver: 1},
		{URL: ok.URL, MD5: "zz", Size: 1024, Ver: 1},
		{URL: ok.URL, MD5: ok.MD5, Size: MaxPkgSize + 1, Ver: 1},
		{URL: ok.URL, MD5: ok.MD5, Size: 0, Ver: 1},
	}
	for i, c := range cases {
		if err := sanitize(&c); err == nil {
			t.Fatalf("用例 %d 应被拒: %+v", i, c)
		}
	}
}

func TestRedirectRejectsOffHost(t *testing.T) {
	mk := func(raw string) *http.Request {
		r, err := http.NewRequest(http.MethodGet, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if err := sameHostRedirect(mk("https://mwu-cdn-pre.mini1.cn/a.pkg"), nil); err != nil {
		t.Fatalf("同域重定向被拒: %v", err)
	}
	if err := sameHostRedirect(mk("http://127.0.0.1/a.pkg"), nil); err == nil {
		t.Fatal("回环重定向未拦")
	}
	if err := sameHostRedirect(mk("http://169.254.169.254/latest"), nil); err == nil {
		t.Fatal("元数据地址重定向未拦")
	}
	for _, raw := range []string{"http://mwu-cdn-pre.mini1.cn/a.pkg", "https://mwu-cdn-pre.mini1.cn:8443/a.pkg", "https://u:p@mwu-cdn-pre.mini1.cn/a.pkg"} {
		if err := sameHostRedirect(mk(raw), nil); err == nil {
			t.Fatalf("降级重定向未拦 %s", raw)
		}
	}
	via := make([]*http.Request, MaxRedirect)
	if err := sameHostRedirect(mk("https://mwu-cdn-pre.mini1.cn/a.pkg"), via); err == nil {
		t.Fatal("超次数重定向未拦")
	}
	own := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }}
	if c := httpClient(own); c.CheckRedirect == nil || c.Timeout == 0 || own.Timeout != 0 {
		t.Fatal("自带客户端未加重定向约束或被原地改写")
	}
}

func TestLoadDropsUnknownType(t *testing.T) {
	root := t.TempDir()
	raw := `{"entries":[{"type":"../../x","base":"a.pkg"},{"type":"game_script","base":"game_script/a.pkg"}]}`
	if err := os.WriteFile(filepath.Join(root, stateName), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Entries) != 1 || s.Entries[0].Type != "game_script" {
		t.Fatalf("%+v", s.Entries)
	}
}

func TestAbsConfinesToRoot(t *testing.T) {
	root := t.TempDir()
	if got := abs(root, "game_script/a.pkg"); got == "" {
		t.Fatal("根内相对路径被拒")
	}
	if got := abs(root, "../../etc/passwd"); got != "" {
		t.Fatalf("越界路径未拦: %s", got)
	}
	if got := abs(root, filepath.Join(root, "..", "x.pkg")); got != "" {
		t.Fatalf("绝对越界路径未拦: %s", got)
	}
}

func TestPruneKeepsNonPkg(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "common_res")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	keepA := filepath.Join(dir, "a.pkg")
	old := filepath.Join(dir, "b.pkg")
	mesh := filepath.Join(dir, "blocks.mesh")
	for _, p := range []string{keepA, old, mesh} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prune(root, State{Entries: []LocalState{{Type: "common_res", Base: "common_res/a.pkg"}}})
	for _, p := range []string{keepA, mesh} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("应保留 %s", p)
		}
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("过期 pkg 未被清理")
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
