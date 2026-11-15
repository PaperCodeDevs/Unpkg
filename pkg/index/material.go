package index

import (
	"crypto/md5"
	"fmt"
)

const materialRecBytes = 28

func ParseMaterial(idx []byte, data []byte) (*Launcher, error) {
	files, byName, names, err := parseMaterial28(idx, data)
	if err != nil {
		return nil, err
	}
	return &Launcher{
		files:       files,
		ByName:      byName,
		allNames:    names,
		fileBase:    4,
		nopad:       true,
		material:    true,
		resolveMode: 0,
	}, nil
}

func parseMaterial28(idx []byte, data []byte) ([]AssetRec, map[string]uint32, []string, error) {
	if len(idx) < 8 {
		return nil, nil, nil, fmt.Errorf("material short")
	}
	nfile := int(u32le(idx, 0))
	if nfile < 1000 || nfile > 50000 {
		return nil, nil, nil, fmt.Errorf("material nfile %d", nfile)
	}
	mapOff := 4 + nfile*materialRecBytes
	if mapOff+4 > len(idx) {
		return nil, nil, nil, fmt.Errorf("material mapOff")
	}
	nmap := int(u32le(idx, mapOff))
	if nmap != nfile {
		return nil, nil, nil, fmt.Errorf("material nmap %d nfile %d", nmap, nfile)
	}
	files, err := readMaterialFiles(idx, data, nfile)
	if err != nil {
		return nil, nil, nil, err
	}
	byName, names, end, err := parseNoPadMapEnd(idx, mapOff+4, nmap)
	if err != nil {
		return nil, nil, nil, err
	}
	if end != len(idx) {
		return nil, nil, nil, fmt.Errorf("material map tail %d", len(idx)-end)
	}
	for _, flag := range byName {
		if int(flag) < 0 || int(flag) >= nfile {
			return nil, nil, nil, fmt.Errorf("material flag %d", flag)
		}
	}
	if err := verifyMaterialMD5(idx, data, nfile); err != nil {
		return nil, nil, nil, err
	}
	return files, byName, names, nil
}

func parseNoPadMapEnd(idx []byte, start, nmap int) (map[string]uint32, []string, int, error) {
	byName := make(map[string]uint32, nmap)
	names := make([]string, 0, nmap)
	pos := start
	for i := 0; i < nmap; i++ {
		if pos+8 > len(idx) {
			return nil, nil, 0, fmt.Errorf("map short %d", i)
		}
		nl := int(u32le(idx, pos))
		pos += 4
		if nl < 1 || nl > 400 || pos+nl+4 > len(idx) {
			return nil, nil, 0, fmt.Errorf("map nl %d at %d", nl, i)
		}
		name := string(idx[pos : pos+nl])
		pos += nl
		flag := u32le(idx, pos)
		pos += 4
		byName[name] = flag
		names = append(names, name)
	}
	return byName, names, pos, nil
}

func readMaterialFiles(idx []byte, data []byte, nfile int) ([]AssetRec, error) {
	files := make([]AssetRec, nfile)
	for i := 0; i < nfile; i++ {
		b := 4 + i*materialRecBytes
		off := u32le(idx, b+16)
		size := u32le(idx, b+20)
		extra := u32le(idx, b+24)
		if off < UncompOrigin {
			return nil, fmt.Errorf("material off %d", off)
		}
		rel := int(off - UncompOrigin) // 偏移含 16B pkg 头
		if size == 0 || rel+int(size) > len(data) {
			return nil, fmt.Errorf("material range %d", i)
		}
		files[i] = AssetRec{Off: uint32(rel), Size: size, Flags: extra}
	}
	return files, nil
}

func verifyMaterialMD5(idx []byte, data []byte, nfile int) error {
	if nfile <= 0 {
		return fmt.Errorf("material empty")
	}
	checks := []int{0, nfile / 2, nfile - 1}
	for _, i := range checks {
		if i < 0 || i >= nfile {
			continue
		}
		b := 4 + i*materialRecBytes
		var hash [16]byte
		copy(hash[:], idx[b:b+16])
		off := int(u32le(idx, b+16) - UncompOrigin)
		size := int(u32le(idx, b+20))
		if off < 0 || off+size > len(data) {
			return fmt.Errorf("material md5 range %d", i)
		}
		sum := md5.Sum(data[off : off+size])
		if sum != hash {
			return fmt.Errorf("material md5 %d", i)
		}
	}
	return nil
}
