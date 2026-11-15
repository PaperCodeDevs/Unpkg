package engine

import (
	"encoding/binary"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	engineObjMark   = "\x01\x00\x01\x00\x04\x0c\x00"
	engineMinStrLen = 4
	engineMaxStrLen = 260
)

func ScanRainbowStrings(data []byte) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		if !utf8.ValidString(s) {
			return
		}
		if !rainbowStringInteresting(s) {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for i := 0; i+4 <= len(data); i++ {
		n := int(binary.LittleEndian.Uint32(data[i:]))
		if n < engineMinStrLen || n > engineMaxStrLen || i+4+n > len(data) {
			continue
		}
		raw := data[i+4 : i+4+n]
		if !asciiPathLike(raw) {
			continue
		}
		add(string(raw))
	}
	for i := 0; i < len(data); i++ {
		if data[i] < 32 || data[i] > 126 {
			continue
		}
		j := i
		for j < len(data) && data[j] >= 32 && data[j] <= 126 {
			j++
		}
		if j-i >= 8 {
			add(string(data[i:j]))
		}
		i = j
	}
	sort.Strings(out)
	return out
}

func rainbowStringInteresting(s string) bool {
	if strings.Contains(s, "Materials/") || strings.Contains(s, "Material/") {
		return true
	}
	if strings.HasPrefix(s, "d3d11/") || strings.Contains(s, "/d3d11/") {
		return true
	}
	if strings.Contains(s, "#include") || strings.Contains(s, "DECLARE_") {
		return true
	}
	if strings.Contains(s, "VS") || strings.Contains(s, "PS") {
		if strings.Contains(s, "Postprocess") || strings.Contains(s, "Forward") || strings.Contains(s, "Bloom") {
			return true
		}
	}
	if strings.HasPrefix(s, "UI/") {
		return true
	}
	if strings.Contains(s, ".templatemat") || strings.Contains(s, ".hlsli") {
		return true
	}
	return false
}

func asciiPathLike(b []byte) bool {
	if len(b) < engineMinStrLen {
		return false
	}
	slash := false
	for _, c := range b {
		if c == '/' || c == '\\' {
			slash = true
		}
		if c != '/' && c != '\\' && c != '_' && c != '.' && c != '-' {
			if c < 32 || c > 126 {
				return false
			}
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				return false
			}
		}
	}
	return slash || strings.HasSuffix(string(b), ".templatemat")
}

func CountEngineObjectMarks(data []byte) int {
	return strings.Count(string(data), engineObjMark)
}
