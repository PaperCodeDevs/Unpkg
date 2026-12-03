package discover

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const cacheEnv = "MW_PKGCACHE"

type cacheEntry struct {
	Type  string `json:"type"`
	Base  string `json:"base"`
	Patch string `json:"patch"`
}

var (
	cacheOnce sync.Once
	cacheMap  map[string]cacheEntry
)

func CacheRoot() string {
	if v := strings.TrimSpace(os.Getenv(cacheEnv)); v != "" {
		return v
	}
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	root := ""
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
	if root == "" {
		return ""
	}
	return filepath.Join(root, ".temp", "pkgcache")
}

func loadCache() map[string]cacheEntry {
	cacheOnce.Do(func() {
		cacheMap = map[string]cacheEntry{}
		root := CacheRoot()
		if root == "" {
			return
		}
		raw, err := os.ReadFile(filepath.Join(root, "state.json"))
		if err != nil {
			return
		}
		var st struct {
			Entries []cacheEntry `json:"entries"`
		}
		if json.Unmarshal(raw, &st) != nil {
			return
		}
		for _, e := range st.Entries {
			e.Base = inRoot(root, e.Base)
			e.Patch = inRoot(root, e.Patch)
			if e.Base == "" || !exists(e.Base) {
				continue
			}
			if e.Patch != "" && !exists(e.Patch) {
				e.Patch = ""
			}
			cacheMap[e.Type] = e
		}
	})
	return cacheMap
}

func inRoot(root, p string) string {
	if p == "" {
		return ""
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, filepath.FromSlash(p))
	}
	p = filepath.Clean(p)
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return p
}

func exists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func Resolve(kind string) (base, patch string) {
	if e, ok := loadCache()[kind]; ok {
		return e.Base, e.Patch
	}
	for _, dir := range appDataDirs() {
		b := filepath.Join(dir, kind+".pkg")
		if !exists(b) {
			continue
		}
		p := filepath.Join(dir, "patch_"+kind+".pkg")
		if !exists(p) {
			p = ""
		}
		return b, p
	}
	return "", ""
}

func ResolvePath(name string) string {
	low := strings.ToLower(strings.TrimSuffix(filepath.Base(name), ".pkg"))
	patch := strings.HasPrefix(low, "patch_")
	kind := strings.TrimPrefix(low, "patch_")
	b, p := Resolve(kind)
	if patch {
		return p
	}
	return b
}

func appDataDirs() []string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return nil
	}
	return []string{
		filepath.Join(appdata, "miniworddata110", "pkg_assets"),
		filepath.Join(appdata, "miniworddata121", "pkg_assets"),
	}
}

func pair(kind string) []string {
	b, p := Resolve(kind)
	if b == "" {
		return nil
	}
	if p == "" {
		return []string{b}
	}
	return []string{b, p}
}
