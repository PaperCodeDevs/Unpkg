package fetch

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	cacheEnv  = "MW_PKGCACHE"
	chunkSize = 256 << 10
	workers   = 3
)

type Local struct {
	Type     string
	Base     string
	Patch    string
	BaseVer  int64
	PatchVer int64
}

func CacheDir() string {
	if v := strings.TrimSpace(os.Getenv(cacheEnv)); v != "" {
		return v
	}
	wd, err := os.Getwd()
	if err != nil {
		return filepath.Join(".temp", "pkgcache")
	}
	root := wd
	for dir := wd; ; {
		if st, err := os.Stat(filepath.Join(dir, ".git")); err == nil && st.IsDir() {
			root = dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join(root, ".temp", "pkgcache")
}

func fileName(kind string, f PkgFile) string {
	name := fmt.Sprintf("%s_%d_%s.pkg", kind, f.Ver, f.MD5)
	if f.Patch {
		name = fmt.Sprintf("%s_patch_%d_%d_%s.pkg", kind, f.Pre, f.Ver, f.MD5)
	}
	return name
}

func localPath(root, kind string, f PkgFile) string {
	return filepath.Join(root, kind, fileName(kind, f))
}

func md5File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	buf := make([]byte, chunkSize)
	if _, err := io.CopyBuffer(h, f, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func verified(path string, f PkgFile) bool {
	st, err := os.Stat(path)
	if err != nil || st.Size() != f.Size {
		return false
	}
	got, err := md5File(path)
	return err == nil && got == f.MD5
}

func partFile(dest string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}
	return os.CreateTemp(filepath.Dir(dest), filepath.Base(dest)+".*.part")
}

func download(ctx context.Context, client *http.Client, f PkgFile, dest string) error {
	out, err := partFile(dest)
	if err != nil {
		return err
	}
	tmp := out.Name()
	ok := false
	defer func() {
		out.Close()
		if !ok {
			os.Remove(tmp)
		}
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s http %d", filepath.Base(dest), resp.StatusCode)
	}
	if resp.ContentLength > f.Size {
		return fmt.Errorf("%s content-length %d > %d", filepath.Base(dest), resp.ContentLength, f.Size)
	}
	h := md5.New()
	buf := make([]byte, chunkSize)
	n, err := io.CopyBuffer(io.MultiWriter(out, h), io.LimitReader(resp.Body, f.Size+1), buf)
	if err != nil {
		return err
	}
	if n != f.Size {
		return fmt.Errorf("%s size %d != %d", filepath.Base(dest), n, f.Size)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != f.MD5 {
		return fmt.Errorf("%s md5 %s != %s", filepath.Base(dest), got, f.MD5)
	}
	if err := out.Sync(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}

func seedFrom(dirs []string, kind string, f PkgFile) string {
	name := kind + ".pkg"
	if f.Patch {
		name = "patch_" + kind + ".pkg"
	}
	for _, dir := range dirs {
		p := filepath.Join(dir, name)
		if verified(p, f) {
			return p
		}
	}
	return ""
}

func adopt(src, dest string, f PkgFile) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := partFile(dest)
	if err != nil {
		return err
	}
	tmp := out.Name()
	h := md5.New()
	buf := make([]byte, chunkSize)
	_, err = io.CopyBuffer(io.MultiWriter(out, h), io.LimitReader(in, f.Size+1), buf)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != f.MD5 {
		os.Remove(tmp)
		return fmt.Errorf("%s 校验失败", filepath.Base(src))
	}
	return os.Rename(tmp, dest)
}

func Ensure(ctx context.Context, client *http.Client, root string, entries []Entry, seedDirs []string) ([]Local, error) {
	client = httpClient(client)
	if root == "" {
		root = CacheDir()
	}
	type job struct {
		kind string
		file PkgFile
		dest string
	}
	var jobs []job
	out := make([]Local, len(entries))
	for i, e := range entries {
		out[i] = Local{Type: e.Type, Base: localPath(root, e.Type, e.Base), BaseVer: e.Base.Ver, PatchVer: -1}
		if e.Patch.URL != "" {
			out[i].Patch = localPath(root, e.Type, e.Patch)
			out[i].PatchVer = e.Patch.Ver
		}
		for _, f := range []PkgFile{e.Base, e.Patch} {
			if f.URL == "" {
				continue
			}
			dest := localPath(root, e.Type, f)
			if verified(dest, f) {
				continue
			}
			if src := seedFrom(seedDirs, e.Type, f); src != "" {
				if err := adopt(src, dest, f); err == nil {
					continue
				}
			}
			jobs = append(jobs, job{e.Type, f, dest})
		}
	}
	if len(jobs) == 0 {
		return out, nil
	}
	sem := make(chan struct{}, workers)
	errs := make(chan error, len(jobs))
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := download(ctx, client, j.file, j.dest); err != nil {
				errs <- err
			}
		}(j)
	}
	wg.Wait()
	close(errs)
	var all []error
	for err := range errs {
		all = append(all, err)
	}
	if len(all) > 0 {
		return nil, errors.Join(all...)
	}
	return out, nil
}
