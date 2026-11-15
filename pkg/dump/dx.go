package dump

import (
	"path/filepath"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/discover"
	"github.com/PaperCodeDevs/Unpkg/pkg/dx"
)

func ScanDXResFile(path string) (dx.DXResStats, error) {
	p, err := core.ParseFile(path)
	if err != nil {
		return dx.DXResStats{}, err
	}
	rd, err := core.OpenReader(p)
	if err != nil {
		return dx.DXResStats{}, err
	}
	st := dx.ScanDXRes(rd)
	st.Path = path
	return st, nil
}

func DumpDXRes(path, outDir string) (dx.DXResStats, error) {
	p, err := core.ParseFile(path)
	if err != nil {
		return dx.DXResStats{}, err
	}
	rd, err := core.OpenReader(p)
	if err != nil {
		return dx.DXResStats{}, err
	}
	st := dx.ScanDXRes(rd)
	st.Path = path
	if err := dx.WriteDXResStats(st, outDir); err != nil {
		return st, err
	}
	return st, nil
}

func FindDXResPath() string {
	for _, p := range discover.DiscoverPkgPaths() {
		if strings.EqualFold(filepath.Base(p), "dx_res.pkg") {
			return p
		}
	}
	return ""
}
