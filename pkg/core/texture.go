package core

import (
	"fmt"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/census"
	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
)

func (r *Reader) initBases() {
	r.bases = make(map[string]string)
	if r.idx == nil {
		return
	}
	for n, flag := range r.idx.ByName {
		if flag&0x80000000 != 0 {
			continue
		}
		if !strings.HasPrefix(n, cube.MinigameBlocks) {
			continue
		}
		low := strings.ToLower(n)
		if !strings.HasSuffix(low, ".png") {
			continue
		}
		base := strings.TrimSuffix(low[len(cube.MinigameBlocks):], ".png")
		if _, ok := r.bases[base]; !ok {
			r.bases[base] = n
		}
	}
}

func (r *Reader) ResolveTex(key string) (string, []byte, error) {
	if r == nil || r.bases == nil {
		return "", nil, fmt.Errorf("nil reader")
	}
	base := strings.ToLower(strings.TrimSpace(key))
	if base == "" || base == "-" {
		return "", nil, fmt.Errorf("empty")
	}
	cands := []string{
		base, base + "_top", base + "_side", base + "_bottom",
		base + "_normal", base + "_still", base + "_s0", base + "_s1",
		base + "_0", base + "_1", base + "1", base + "_lower",
		base + "_empty", base + "_middle", base + "_full",
	}
	for _, suf := range []string{"_flow", "_still", "_normal"} {
		if strings.HasSuffix(base, suf) {
			cands = append(cands, strings.TrimSuffix(base, suf))
		}
	}
	for _, c := range cands {
		if name, ok := r.bases[c]; ok {
			b, err := r.Lookup(name)
			if err == nil {
				return name, b, nil
			}
		}
	}
	prefix := base + "_"
	var hit string
	n := 0
	for b, name := range r.bases {
		if !strings.HasPrefix(b, prefix) {
			continue
		}
		if strings.HasSuffix(b, "_mix") || strings.HasSuffix(b, "_emi") {
			continue
		}
		n++
		hit = name
		if n > 1 {
			break
		}
	}
	if n == 1 {
		b, err := r.Lookup(hit)
		if err == nil {
			return hit, b, nil
		}
	}
	return "", nil, fmt.Errorf("no png for %s", key)
}

func (r *Reader) AbsorbBases(extra *Reader) {
	if r == nil || extra == nil || r.bases == nil || extra.bases == nil {
		return
	}
	for b, n := range extra.bases {
		r.bases[b] = n
	}
	r.alt = extra
}

func (r *Reader) LookupTex(name string) ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("nil reader")
	}
	if r.alt != nil {
		if b, err := r.alt.Lookup(name); err == nil {
			return b, nil
		}
	}
	return r.Lookup(name)
}

func (r *Reader) HasBase(base string) bool {
	if r == nil || r.bases == nil {
		return false
	}
	_, ok := r.bases[base]
	return ok
}

func (r *Reader) BaseNames() map[string]bool {
	out := map[string]bool{}
	if r == nil || r.bases == nil {
		return out
	}
	for b := range r.bases {
		out[b] = true
	}
	return out
}

func (r *Reader) Bases() map[string]string {
	if r == nil {
		return nil
	}
	return r.bases
}

func (r *Reader) CensusTextures() (*census.TexCensus, error) {
	if r == nil {
		return nil, fmt.Errorf("nil reader")
	}
	return census.CensusTextures(r)
}
