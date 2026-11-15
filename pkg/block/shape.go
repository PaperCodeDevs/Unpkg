package block

import (
	"strconv"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/csv"
	"github.com/PaperCodeDevs/Unpkg/pkg/lz4"
	"github.com/PaperCodeDevs/Unpkg/pkg/shape"
)

func LoadBlockShapes(basePath, patchPath string) map[int]uint8 {
	out := map[int]uint8{}
	scanShapeFile(basePath, out)
	scanShapeFile(patchPath, out)
	return out
}

func LoadBlockTypes(basePath, patchPath string) map[int]string {
	out := map[int]string{}
	scanTypeFile(basePath, out)
	scanTypeFile(patchPath, out)
	dt, _ := LoadBlockDefDump(DefaultDefDumpPaths()...)
	for id, t := range dt {
		if out[id] == "" {
			out[id] = t
		}
	}
	return out
}

func scanTypeFile(path string, out map[int]string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	p, err := core.ParseFile(path)
	if err != nil {
		return
	}
	plain, err := lz4.Decompress(p.Data, 128<<20)
	if err != nil {
		return
	}
	raw := csv.SliceCsvByHeader(plain, csv.CsvBlockDefHeader)
	lines := strings.Split(string(raw), "\n")
	for i, ln := range lines {
		if i == 0 {
			continue
		}
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || ln[0] < '0' || ln[0] > '9' {
			continue
		}
		fs := strings.Split(ln, ",")
		if len(fs) < 8 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(fs[0]))
		if err != nil || id < 0 {
			continue
		}
		typ := shape.PickType(fs)
		if typ == "" {
			continue
		}
		out[id] = typ
	}
}

func scanShapeFile(path string, out map[int]uint8) {
	if strings.TrimSpace(path) == "" {
		return
	}
	p, err := core.ParseFile(path)
	if err != nil {
		return
	}
	plain, err := lz4.Decompress(p.Data, 128<<20)
	if err != nil {
		return
	}
	raw := csv.SliceCsvByHeader(plain, csv.CsvBlockDefHeader)
	lines := strings.Split(string(raw), "\n")
	for i, ln := range lines {
		if i == 0 {
			continue
		}
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || ln[0] < '0' || ln[0] > '9' {
			continue
		}
		fs := strings.Split(ln, ",")
		if len(fs) < 8 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(fs[0]))
		if err != nil || id < 0 {
			continue
		}
		typ := shape.PickType(fs)
		if typ == "" {
			if _, ok := out[id]; ok {
				continue
			}
		}
		s := shape.DrawShape(typ)
		if prev, ok := out[id]; ok && s == shape.DrawCube && prev != shape.DrawCube {
			continue
		}
		out[id] = s
	}
}
