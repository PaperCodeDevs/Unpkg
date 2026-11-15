package shape

import "strings"

const (
	DrawCube  = 0
	DrawCross = 1
	DrawFlat  = 2
	DrawPane  = 3
	DrawMesh  = 4
	DrawFence = 5
)

const (
	TexDrawOpaque    = 0
	TexDrawAlphatest = 2
)

func BlockDrawOf(typ, tex string) uint8 {
	t := NormalizeType(typ)
	if strings.Contains(t, "leaf") {
		return TexDrawAlphatest
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(tex)), "leaves") {
		return TexDrawAlphatest
	}
	return TexDrawOpaque
}

func NormalizeType(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || r == '_' {
			b.WriteRune(r)
		} else {
			break
		}
	}
	return b.String()
}

func DrawShape(typ string) uint8 {
	t := NormalizeType(typ)
	if t == "" {
		return DrawCube
	}
	if _, ok := drawFlat[t]; ok {
		return DrawFlat
	}
	if _, ok := drawPane[t]; ok {
		return DrawPane
	}
	if prefixOf(t, panePref) {
		return DrawPane
	}
	if prefixOf(t, flatPref) {
		return DrawFlat
	}
	return DrawCube
}

func prefixOf(t string, ps []string) bool {
	for _, p := range ps {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

func isKeepType(t string) bool {
	if t == "" {
		return false
	}
	if _, ok := drawFlat[t]; ok {
		return true
	}
	if _, ok := drawPane[t]; ok {
		return true
	}
	return prefixOf(t, panePref) || prefixOf(t, flatPref)
}

func PickType(fs []string) string {
	try := func(i int) string {
		if i < 0 || i >= len(fs) {
			return ""
		}
		return NormalizeType(strings.TrimSpace(fs[i]))
	}
	if t := try(7); t != "" {
		return t
	}
	for _, i := range []int{6, 8, 4, 5} {
		if t := try(i); isKeepType(t) {
			return t
		}
	}
	return ""
}

var drawPane = map[string]struct{}{
	"door": {}, "simpledoor": {}, "windows": {}, "glasspane": {}, "screen": {},
	"inkscreen": {}, "highdoor": {}, "centerdoor": {},
}

var drawFlat = map[string]struct{}{
	"waterlily": {}, "lilypad": {}, "lilymodel": {},
}

var panePref = []string{"door", "window", "screen", "glasspane"}
var flatPref = []string{"lily"}
