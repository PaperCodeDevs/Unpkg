package index

import (
	"crypto/md5"
	"fmt"
	"strings"
)

func ParseEngine(idx []byte, data []byte) (*Launcher, error) {
	mapStart, nmap, good := findNoPadMap(idx)
	if good < engineMapMinGood {
		return nil, fmt.Errorf("engine map not found")
	}
	mapOff := mapStart - 4
	byName, names, end, err := parseNoPadMapEnd(idx, mapStart, nmap)
	if err != nil {
		return nil, err
	}
	if end != len(idx) {
		return nil, fmt.Errorf("engine map tail")
	}
	start, shader, err := findEngine28(idx, data, mapOff)
	if err != nil {
		return nil, err
	}
	pre := readEnginePre(idx, data, 4, start)
	lx := &Launcher{
		ByName:   byName,
		allNames: names,
		fileBase: start,
		nopad:    true,
		engine:   true,
		shader:   shader,
		pre:      pre,
	}
	return lx, nil
}

func findEngine28(idx, data []byte, mapOff int) (int, []AssetRec, error) {
	n := 0
	for {
		b := mapOff - (n+1)*28
		if b < 4 {
			break
		}
		if !engineRecMD5(idx, data, b, 28) {
			break
		}
		off := u32le(idx, b+16)
		sz := u32le(idx, b+20)
		if !engineDXBC(data, off, sz) {
			break
		}
		n++
	}
	if n < 1000 {
		return 0, nil, fmt.Errorf("engine 28B table")
	}
	start := mapOff - n*28
	files, hit := readEngine28(idx, data, start, n)
	if hit < n*9/10 {
		return 0, nil, fmt.Errorf("engine 28B md5")
	}
	return start, files, nil
}

func engineDXBC(data []byte, off, sz uint32) bool {
	if off < UncompOrigin || sz < 14 {
		return false
	}
	s := int(off - UncompOrigin)
	if s+14 > len(data) {
		return false
	}
	return string(data[s+10:s+14]) == "DXBC"
}

func engineRecMD5(idx, data []byte, b, rec int) bool {
	if b < 0 || b+rec > len(idx) {
		return false
	}
	var h [16]byte
	copy(h[:], idx[b:b+16])
	off := u32le(idx, b+16)
	sz := u32le(idx, b+20)
	if off < UncompOrigin || sz == 0 || sz > 16<<20 {
		return false
	}
	s := int(off - UncompOrigin)
	if s+int(sz) > len(data) {
		return false
	}
	return md5.Sum(data[s:s+int(sz)]) == h
}

func readEngine28(idx, data []byte, start, n int) ([]AssetRec, int) {
	files := make([]AssetRec, n)
	hit := 0
	for i := 0; i < n; i++ {
		b := start + i*28
		off := u32le(idx, b+16)
		sz := u32le(idx, b+20)
		if off >= UncompOrigin && sz > 0 && int(off-UncompOrigin)+int(sz) <= len(data) {
			files[i] = AssetRec{Off: off - UncompOrigin, Size: sz, Flags: u32le(idx, b+24)}
			var h [16]byte
			copy(h[:], idx[b:b+16])
			if md5.Sum(data[files[i].Off:files[i].Off+files[i].Size]) == h {
				hit++
			}
		}
	}
	return files, hit
}

func readEnginePre(idx, data []byte, from, shaderStart int) []AssetRec {
	bestN44, bestHit := 0, -1
	for n44 := 0; from+n44*assetRecBytes <= shaderStart; n44++ {
		mid := from + n44*assetRecBytes
		if (shaderStart-mid)%28 != 0 {
			continue
		}
		n28 := (shaderStart - mid) / 28
		hit := 0
		for i := 0; i < n44; i++ {
			if engineRecMD5(idx, data, from+i*assetRecBytes, assetRecBytes) {
				hit++
			}
		}
		_, h28 := readEngine28(idx, data, mid, n28)
		hit += h28
		if hit > bestHit {
			bestHit, bestN44 = hit, n44
		}
	}
	mid := from + bestN44*assetRecBytes
	n28 := (shaderStart - mid) / 28
	out := make([]AssetRec, bestN44+n28)
	copy(out, readEngine44(idx, data, from, mid))
	if n28 > 0 {
		part, _ := readEngine28(idx, data, mid, n28)
		copy(out[bestN44:], part)
	}
	return out
}

func readEngine44(idx, data []byte, start, end int) []AssetRec {
	n := (end - start) / assetRecBytes
	if n <= 0 {
		return nil
	}
	files := make([]AssetRec, n)
	for i := 0; i < n; i++ {
		b := start + i*assetRecBytes
		off := u32le(idx, b+16)
		sz := u32le(idx, b+20)
		if off < UncompOrigin || sz == 0 || sz > 16<<20 {
			continue
		}
		s := int(off - UncompOrigin)
		if s+int(sz) > len(data) {
			continue
		}
		var h [16]byte
		copy(h[:], idx[b:b+16])
		if md5.Sum(data[s:s+int(sz)]) != h {
			continue
		}
		files[i] = AssetRec{Off: uint32(s), Size: sz, Flags: u32le(idx, b+40)}
	}
	return files
}

func (lx *Launcher) lookupEngine(data []byte, name string, flag uint32) ([]byte, error) {
	if lx == nil || !lx.engine {
		return nil, fmt.Errorf("no engine")
	}
	if IsDXHashName(name) {
		return sliceFlag(data, lx.shader, flag)
	}
	i := int(flag)
	if i >= 0 && i < len(lx.pre) && lx.pre[i].Size > 0 {
		rec := lx.pre[i]
		if int(rec.Off)+int(rec.Size) <= len(data) {
			return append([]byte(nil), data[rec.Off:rec.Off+rec.Size]...), nil
		}
	}
	return nil, fmt.Errorf("engine miss")
}

func sliceFlag(data []byte, files []AssetRec, flag uint32) ([]byte, error) {
	if len(files) == 0 {
		return nil, fmt.Errorf("empty table")
	}
	i := int(flag)
	if i >= len(files) {
		i -= len(files)
	}
	if i < 0 || i >= len(files) {
		return nil, fmt.Errorf("flag")
	}
	rec := files[i]
	if rec.Size == 0 || int(rec.Off)+int(rec.Size) > len(data) {
		return nil, fmt.Errorf("range")
	}
	return append([]byte(nil), data[rec.Off:rec.Off+rec.Size]...), nil
}

func (lx *Launcher) RecordOffset(name string, flag uint32) int {
	if lx == nil {
		return -1
	}
	if lx.engine {
		if IsDXHashName(name) {
			i := int(flag)
			if i >= len(lx.shader) {
				i -= len(lx.shader)
			}
			if i >= 0 && i < len(lx.shader) {
				return int(lx.shader[i].Off)
			}
			return -1
		}
		if i := int(flag); i >= 0 && i < len(lx.pre) {
			return int(lx.pre[i].Off)
		}
		return -1
	}
	if i := int(flag); i >= 0 && i < len(lx.files) {
		return int(lx.files[i].Off)
	}
	return -1
}

func IsDXHashName(n string) bool {
	n = strings.ToLower(strings.ReplaceAll(n, "\\", "/"))
	if !strings.HasPrefix(n, "d3d11/") {
		return false
	}
	base := n[6:]
	if len(base) != 40 {
		return false
	}
	for i := 0; i < 40; i++ {
		c := base[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
