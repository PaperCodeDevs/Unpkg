package fetch

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type PkgFile struct {
	URL   string `json:"file_url"`
	MD5   string `json:"file_md5"`
	Size  int64  `json:"file_size"`
	Ver   int64  `json:"file_ver"`
	Pre   int64  `json:"pre_ver"`
	Patch bool   `json:"-"`
}

type Entry struct {
	Type  string
	Base  PkgFile
	Patch PkgFile
}

type manifest struct {
	Pkgs map[string]entry `json:"pkgs"`
}

type entry struct {
	Pkg   *PkgFile `json:"pkg"`
	Patch *PkgFile `json:"patch"`
}

type checkResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Pkg *manifest `json:"pkg"`
	} `json:"data"`
}

func isMini1Host(h string) bool {
	h = strings.ToLower(h)
	return h == "mini1.cn" || strings.HasSuffix(h, ".mini1.cn")
}

func sameHostRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= MaxRedirect {
		return fmt.Errorf("重定向超过 %d 次", MaxRedirect)
	}
	if !validURL(req.URL.String()) {
		return fmt.Errorf("重定向到非法地址 %s", req.URL.Redacted())
	}
	return nil
}

func httpClient(c *http.Client) *http.Client {
	out := &http.Client{Timeout: TimeoutSecs * time.Second}
	if c != nil {
		*out = *c
		if out.Timeout == 0 {
			out.Timeout = TimeoutSecs * time.Second
		}
	}
	out.CheckRedirect = sameHostRedirect
	return out
}

func validMD5(s string) bool {
	if len(s) != 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	if u.Scheme != "https" {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	return isMini1Host(u.Hostname())
}

func sanitize(f *PkgFile) error {
	f.MD5 = strings.ToLower(strings.TrimSpace(f.MD5))
	if !validMD5(f.MD5) {
		return fmt.Errorf("非法 md5")
	}
	if f.Size <= 0 || f.Size > MaxPkgSize {
		return fmt.Errorf("非法大小 %d", f.Size)
	}
	if f.Ver <= 0 || f.Ver > 1<<40 || f.Pre < 0 || f.Pre > 1<<40 {
		return fmt.Errorf("非法版本 %d/%d", f.Ver, f.Pre)
	}
	if !validURL(f.URL) {
		return fmt.Errorf("非法 url")
	}
	return nil
}

func Fetch(ctx context.Context, client *http.Client, base string) ([]Entry, error) {
	key := tokenKey()
	if key == "" {
		return nil, fmt.Errorf("缺少 %s", keyEnv)
	}
	client = httpClient(client)
	if base == "" {
		base = DefaultAPIBase
	}
	want := make([]map[string]any, 0, len(Kinds))
	for _, k := range Kinds {
		want = append(want, map[string]any{"patch_ver": 0, "pkg_type": k.Type, "pkg_ver": 0})
	}
	raw, err := json.Marshal(want)
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"app_ver":    AppVer,
		"channel":    Channel,
		"check_type": CheckType,
		"env":        Env,
		"os_type":    OSType,
		"pkgs":       base64.StdEncoding.EncodeToString(raw),
		"uin":        "0",
	}
	tok, err := sign(params, key)
	if err != nil {
		return nil, err
	}
	params["token"] = tok
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+CheckPath+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("check: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("check read: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("check http %d", resp.StatusCode)
	}
	var out checkResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("check decode: %w", err)
	}
	if out.Code != 0 || out.Data.Pkg == nil {
		return nil, fmt.Errorf("check code=%d msg=%s", out.Code, out.Msg)
	}
	entries := make([]Entry, 0, len(Kinds))
	for _, k := range Kinds {
		e, ok := out.Data.Pkg.Pkgs[k.Type]
		if !ok || e.Pkg == nil {
			continue
		}
		ent := Entry{Type: k.Type, Base: *e.Pkg}
		if k.Patch && e.Patch != nil {
			ent.Patch = *e.Patch
			ent.Patch.Patch = true
		}
		if err := sanitize(&ent.Base); err != nil {
			return nil, fmt.Errorf("%s 主包: %w", k.Type, err)
		}
		if ent.Patch.URL != "" {
			if err := sanitize(&ent.Patch); err != nil {
				return nil, fmt.Errorf("%s patch: %w", k.Type, err)
			}
		}
		entries = append(entries, ent)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("check: 空清单")
	}
	return entries, nil
}
