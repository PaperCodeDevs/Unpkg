package core

import (
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/dx"
	"github.com/PaperCodeDevs/Unpkg/pkg/engine"
	"github.com/PaperCodeDevs/Unpkg/pkg/index"
	"github.com/PaperCodeDevs/Unpkg/pkg/lz4"
)

func (r *Reader) EngineObjects() []engine.EngineObject {
	if r == nil {
		return nil
	}
	var out []engine.EngineObject
	for _, n := range r.Names("") {
		if index.IsDXHashName(n) {
			continue
		}
		b, err := r.Lookup(n)
		if err != nil || len(b) == dx.HashLen {
			continue
		}
		plain, ok := lz4.DecodeWrapped(b)
		if !ok {
			plain = b
		}
		obj, ok := engine.ParseEngineAsset(n, plain)
		if !ok {
			continue
		}
		obj.Offset = r.entryOffset(n)
		out = append(out, obj)
	}
	return out
}

func (r *Reader) entryOffset(name string) int {
	if r.launcher == nil {
		return -1
	}
	if alt, ok := r.lower[strings.ToLower(name)]; ok {
		name = alt
	}
	flag, ok := r.launcher.ByName[name]
	if !ok {
		return -1
	}
	return r.launcher.RecordOffset(name, flag)
}

func (r *Reader) StatMaterialHdrs() dx.MaterialHdrStat {
	if r == nil {
		return dx.MaterialHdrStat{Kinds: map[uint8]int{}}
	}
	names := r.Names("")
	blobs := make([][]byte, 0, len(names))
	okNames := make([]string, 0, len(names))
	for _, n := range names {
		b, err := r.Lookup(n)
		if err != nil {
			continue
		}
		okNames = append(okNames, n)
		blobs = append(blobs, b)
	}
	return dx.StatMaterialHdrs(okNames, blobs)
}
