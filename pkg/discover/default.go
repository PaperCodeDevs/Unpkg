package discover

import (
	"os"
	"path/filepath"
	"strings"
)

func DefaultGameScriptPkgs() []string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(appdata, "miniworddata110", "pkg_assets"),
		filepath.Join(appdata, "miniworddata121", "pkg_assets"),
	}
	for _, dir := range candidates {
		var out []string
		for _, name := range []string{"game_script.pkg", "patch_game_script.pkg"} {
			p := filepath.Join(dir, name)
			if _, err := os.Stat(p); err == nil {
				out = append(out, p)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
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
	return defaultResPkgs("common_res.pkg", "patch_common_res.pkg")
}

func DefaultCoreResPkgs() []string {
	return defaultResPkgs("core_res.pkg", "patch_core_res.pkg")
}

func defaultResPkgs(names ...string) []string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(appdata, "miniworddata110", "pkg_assets"),
		filepath.Join(appdata, "miniworddata121", "pkg_assets"),
	}
	for _, dir := range candidates {
		var out []string
		for _, name := range names {
			p := filepath.Join(dir, name)
			if _, err := os.Stat(p); err == nil {
				out = append(out, p)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func DefaultAssetPkgDir() string {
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
	dir := DefaultAssetPkgDir()
	if dir == "" {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if !strings.EqualFold(filepath.Ext(n), ".pkg") {
			continue
		}
		out = append(out, filepath.Join(dir, n))
	}
	return out
}
