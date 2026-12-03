package fetch

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

func httpClient() *http.Client {
	return &http.Client{Timeout: TimeoutSecs * time.Second}
}

func Fetch(ctx context.Context, client *http.Client, base string) ([]Entry, error) {
	if client == nil {
		client = httpClient()
	}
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
	params["token"] = sign(params)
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
		entries = append(entries, ent)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("check: 空清单")
	}
	return entries, nil
}
