package lua

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	luajit "github.com/PaperCodeDevs/Unpkg"
	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/script"
)

type GameScriptLuaResult struct {
	SourceOK   int
	Bytecode   int
	Decompiled int
	Failed     []string
}

func DumpGameScriptLua(pkgPaths []string, outDir string) (GameScriptLuaResult, error) {
	var res GameScriptLuaResult
	srcDir := filepath.Join(outDir, "source")
	bcDir := filepath.Join(outDir, "luajit")
	decDir := filepath.Join(outDir, "decompiled")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		return res, err
	}
	if err := os.MkdirAll(bcDir, 0o755); err != nil {
		return res, err
	}
	if err := os.MkdirAll(decDir, 0o755); err != nil {
		return res, err
	}

	type bcEntry struct {
		name string
		body []byte
	}
	latestBC := map[string]bcEntry{}
	seenSrc := map[string]bool{}

	for _, path := range pkgPaths {
		p, err := core.ParseFile(path)
		if err != nil {
			return res, err
		}
		r, err := core.OpenReader(p)
		if err != nil {
			res.Failed = append(res.Failed, filepath.Base(path)+": "+err.Error())
			continue
		}
		plain, err := r.ConcatPlain()
		if err != nil {
			res.Failed = append(res.Failed, filepath.Base(path)+": lz4: "+err.Error())
			continue
		}
		for _, e := range extractEmbeddedLuaSources(plain) {
			key := strings.ToLower(e.Path)
			if seenSrc[key] {
				continue
			}
			dst := filepath.Join(srcDir, script.SanitizeScriptOutPath(e.Path))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return res, err
			}
			if err := os.WriteFile(dst, e.Body, 0o644); err != nil {
				return res, err
			}
			seenSrc[key] = true
			res.SourceOK++
		}
		for _, n := range r.Names("") {
			ln := strings.ToLower(n)
			if !strings.HasSuffix(ln, ".lua") {
				continue
			}
			body, err := r.Lookup(n)
			if err != nil || !bytes.HasPrefix(body, luaJITFileMagic) {
				continue
			}
			latestBC[ln] = bcEntry{name: n, body: body}
		}
	}

	for _, entry := range latestBC {
		rel := script.SanitizeScriptOutPath(entry.name)
		bcPath := filepath.Join(bcDir, rel+".ljbc")
		if err := os.MkdirAll(filepath.Dir(bcPath), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(bcPath, entry.body, 0o644); err != nil {
			return res, err
		}
		res.Bytecode++

		src, err := luajit.Decompile(entry.body)
		if err != nil || len(src) == 0 {
			msg := "empty"
			if err != nil {
				msg = err.Error()
			}
			res.Failed = append(res.Failed, entry.name+": "+msg)
			continue
		}
		luaRel := rel
		if !strings.HasSuffix(strings.ToLower(luaRel), ".lua") {
			luaRel += ".lua"
		}
		decPath := filepath.Join(decDir, luaRel)
		if err := os.MkdirAll(filepath.Dir(decPath), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(decPath, src, 0o644); err != nil {
			return res, err
		}
		res.Decompiled++
	}

	return res, nil
}

func DumpDecompilePkg(pkgPaths []string, outDir string) (GameScriptLuaResult, error) {
	var res GameScriptLuaResult
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return res, err
	}

	type bcEntry struct {
		name string
		body []byte
	}
	latestBC := map[string]bcEntry{}
	seenSrc := map[string]bool{}

	for _, path := range pkgPaths {
		p, err := core.ParseFile(path)
		if err != nil {
			return res, err
		}
		r, err := core.OpenReader(p)
		if err != nil {
			res.Failed = append(res.Failed, filepath.Base(path)+": "+err.Error())
			continue
		}
		plain, err := r.ConcatPlain()
		if err == nil {
			srcRoot := filepath.Join(outDir, "source")
			for _, e := range extractEmbeddedLuaSources(plain) {
				key := strings.ToLower(e.Path)
				if seenSrc[key] {
					continue
				}
				dst := filepath.Join(srcRoot, script.SanitizeScriptOutPath(e.Path))
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
					_ = os.WriteFile(dst, e.Body, 0o644)
					seenSrc[key] = true
					res.SourceOK++
				}
			}
		}
		for _, n := range r.Names("") {
			ln := strings.ToLower(n)
			if !strings.HasSuffix(ln, ".lua") {
				continue
			}
			body, err := r.Lookup(n)
			if err != nil || !bytes.HasPrefix(body, luaJITFileMagic) {
				continue
			}
			latestBC[ln] = bcEntry{name: n, body: body}
		}
	}

	for _, entry := range latestBC {
		src, err := luajit.Decompile(entry.body)
		if err != nil || len(src) == 0 {
			msg := "empty"
			if err != nil {
				msg = err.Error()
			}
			res.Failed = append(res.Failed, entry.name+": "+msg)
			continue
		}
		luaRel := script.SanitizeScriptOutPath(entry.name)
		if !strings.HasSuffix(strings.ToLower(luaRel), ".lua") {
			luaRel += ".lua"
		}
		decPath := filepath.Join(outDir, luaRel)
		if err := os.MkdirAll(filepath.Dir(decPath), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(decPath, src, 0o644); err != nil {
			return res, err
		}
		res.Decompiled++
		res.Bytecode++
	}

	return res, nil
}

func SummarizeDump(label string, ok int, failed []string) string {
	return fmt.Sprintf("%s ok=%d fail=%d", label, ok, len(failed))
}
