package dump

import (
	"fmt"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/census"
	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/discover"
)

func CensusCommonRes(pkgPath string) (*census.TexCensus, error) {
	if strings.TrimSpace(pkgPath) == "" {
		pkgs := discover.DefaultCommonResPkgs()
		if len(pkgs) == 0 {
			return nil, fmt.Errorf("no common_res.pkg")
		}
		pkgPath = pkgs[0]
	}
	p, err := core.ParseFile(pkgPath)
	if err != nil {
		return nil, err
	}
	r, err := core.OpenReader(p)
	if err != nil {
		return nil, err
	}
	return r.CensusTextures()
}
