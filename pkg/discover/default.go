package discover

import (
	"os"
	"path/filepath"
	"strings"
)

func DefaultGameScriptPkgs() []string {
	return pair("game_script")
}

func DefaultAppDataRoot() string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return ""
	}
	for _, name := range []string{"miniworddata110", "miniworddata121"} {
		p := filepath.Join(appdata, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(appdata, "miniworddata110")
}

func DefaultCommonResPkgs() []string {
	return pair("common_res")
}

func DefaultCoreResPkgs() []string {
	return pair("core_res")
}

func DefaultAssetPkgDir() string {
	if root := CacheRoot(); root != "" {
		if ents, err := os.ReadDir(root); err == nil && len(ents) > 0 {
			return root
		}
	}
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return ""
	}
	for _, name := range []string{"miniworddata110", "miniworddata121"} {
		dir := filepath.Join(appdata, name, "pkg_assets")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	return ""
}

func ListAssetPkgs() []string {
	var out []string
	seen := map[string]bool{}
	dirs := []string{DefaultAssetPkgDir()}
	dirs = append(dirs, appDataDirs()...)
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		if len(ents) > 0 && dir == dirs[0] && dir == CacheRoot() {
			for _, e := range loadCache() {
				for _, p := range []string{e.Base, e.Patch} {
					if p != "" && !seen[p] {
						seen[p] = true
						out = append(out, p)
					}
				}
			}
			continue
		}
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			n := e.Name()
			if !strings.EqualFold(filepath.Ext(n), ".pkg") {
				continue
			}
			p := filepath.Join(dir, n)
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}
