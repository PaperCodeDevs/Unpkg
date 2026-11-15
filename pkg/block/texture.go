package block

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/script"
	"github.com/PaperCodeDevs/Unpkg/pkg/tex"
	"github.com/PaperCodeDevs/Unpkg/pkg/zip"
)

type BlockTexOpt struct {
	Prefix  string
	Suffix  string
	Zip     zip.ZipKeys
	Rainbow tex.RainbowKeys
}

type BlockTexResult struct {
	OK     int
	Failed []string
}

func ExtractBlockTexture(data []byte, textureKey string, opt BlockTexOpt) ([]byte, error) {
	return extractBlockTexture(core.DataZipSource(data), textureKey, opt)
}

func ExtractBlockTexturePkg(p *core.Pkg, textureKey string, opt BlockTexOpt) ([]byte, error) {
	return extractBlockTexture(core.OpenZipSource(p), textureKey, opt)
}

func extractBlockTexture(src core.ZipSource, textureKey string, opt BlockTexOpt) ([]byte, error) {
	want := opt.Prefix + textureKey + opt.Suffix
	ents, err := src.Entries()
	if err != nil {
		return nil, fmt.Errorf("ExtractBlockTexture %s: %w", textureKey, err)
	}
	for _, e := range ents {
		if e.Name != want {
			continue
		}
		plain, err := src.Extract(e, opt.Zip)
		if err != nil {
			return nil, err
		}
		png := tex.DecodeRainbow(plain, opt.Rainbow)
		if png == nil {
			return nil, fmt.Errorf("ExtractBlockTexture %s: unknown container head=%x", textureKey, plain[:tex.HexHeadLen(plain)])
		}
		return png, nil
	}
	return nil, fmt.Errorf("ExtractBlockTexture %s: not found", textureKey)
}

func DumpBlockTextures(pkgPaths []string, outDir string, filterPrefix string, opt BlockTexOpt) (int, error) {
	res, err := DumpBlockTexturesReport(pkgPaths, outDir, filterPrefix, opt)
	return res.OK, err
}

func DumpBlockTexturesReport(pkgPaths []string, outDir string, filterPrefix string, opt BlockTexOpt) (BlockTexResult, error) {
	var res BlockTexResult
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return res, err
	}
	entries := make(map[string][]byte)
	for _, path := range pkgPaths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		p, err := core.ParseFile(path)
		if err != nil {
			return res, err
		}
		src := core.OpenZipSource(p)
		ents, err := src.Entries()
		if err != nil {
			res.Failed = append(res.Failed, filepath.Base(path)+": "+err.Error())
			continue
		}
		for _, e := range ents {
			if !strings.HasPrefix(e.Name, opt.Prefix) {
				continue
			}
			if !strings.HasSuffix(e.Name, opt.Suffix) {
				continue
			}
			key := strings.TrimSuffix(strings.TrimPrefix(e.Name, opt.Prefix), opt.Suffix)
			if filterPrefix != "" && !strings.HasPrefix(key, filterPrefix) {
				continue
			}
			plain, err := src.Extract(e, opt.Zip)
			if err != nil {
				res.Failed = append(res.Failed, key+": "+err.Error())
				continue
			}
			png := tex.DecodeRainbow(plain, opt.Rainbow)
			if png == nil {
				res.Failed = append(res.Failed, key+": unknown container")
				continue
			}
			entries[key] = png
		}
	}
	names := make([]string, 0, len(entries))
	for k := range entries {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		rel := script.SanitizeScriptOutPath(k + ".png")
		dst := filepath.Join(outDir, rel)
		if !script.PathInDir(outDir, dst) {
			res.Failed = append(res.Failed, k+": path")
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(dst, entries[k], 0o644); err != nil {
			return res, err
		}
		res.OK++
	}
	return res, nil
}
