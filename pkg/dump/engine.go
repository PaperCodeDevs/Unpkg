package dump

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/engine"
	"github.com/PaperCodeDevs/Unpkg/pkg/index"
)

const engineInterestFn = "catalog.txt"

func DumpEngineCatalog(pkgPath, outDir string) (string, int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", 0, err
	}
	p, err := core.ParseFile(pkgPath)
	if err != nil {
		return "", 0, err
	}
	strs := engine.ScanRainbowStrings(p.Data)
	out := filepath.Join(outDir, engineInterestFn)
	var sb strings.Builder
	for _, s := range strs {
		sb.WriteString(s)
		sb.WriteByte('\n')
	}
	if err := os.WriteFile(out, []byte(sb.String()), 0o644); err != nil {
		return "", 0, err
	}
	if err := os.WriteFile(filepath.Join(outDir, "data.bin"), p.Data, 0o644); err != nil {
		return "", 0, err
	}
	plain, err := index.Decode(p.Index)
	if err == nil {
		_ = os.WriteFile(filepath.Join(outDir, "index_plain.bin"), plain, 0o644)
	}
	var objs []engine.EngineObject
	lookOK, lookN := 0, 0
	if rd, e := core.OpenReader(p); e == nil {
		objs = rd.EngineObjects()
		ns := rd.Names("")
		lookN = len(ns)
		for _, n := range ns {
			if _, e2 := rd.Lookup(n); e2 == nil {
				lookOK++
			}
		}
	}
	var ob strings.Builder
	for _, o := range objs {
		fmt.Fprintf(&ob, "%d\t0x%x\t%d\t%s\t%s\t%d\n", o.Offset, o.Type, o.Count, o.ID, o.Name, len(o.Fields))
	}
	_ = os.WriteFile(filepath.Join(outDir, "objects.tsv"), []byte(ob.String()), 0o644)
	meta := fmt.Sprintf("version=%d subtype=%d data=%d index=%d strings=%d objmark=%d objects=%d lookup=%d/%d ratio=%.3f\n",
		p.Version, p.Subtype, len(p.Data), len(p.Index), len(strs), engine.CountEngineObjectMarks(p.Data), len(objs), lookOK, lookN, p.ReadableRatio(8000))
	if err := os.WriteFile(filepath.Join(outDir, "meta.txt"), []byte(meta), 0o644); err != nil {
		return "", 0, err
	}
	return out, len(strs), nil
}
