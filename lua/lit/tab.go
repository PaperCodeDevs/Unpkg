package lit

import (
	"math"
	"strconv"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/lua/ident"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

func Tab(t *parse.Tab) string {
	if t == nil {
		return "{}"
	}
	parts := make([]string, 0, len(t.Array)+len(t.Hash))
	for i, v := range t.Array {
		if i == 0 {
			if v.Kind != parse.TabNil {
				parts = append(parts, "[0]="+tabVal(v))
			}
			continue
		}
		parts = append(parts, tabVal(v))
	}
	for _, kv := range t.Hash {
		parts = append(parts, tabKey(kv[0])+"="+tabVal(kv[1]))
	}
	if len(parts) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func tabKey(k parse.TabK) string {
	if k.Kind == parse.TabStr && ident.Is(k.Str) {
		return k.Str
	}
	if k.Kind == parse.TabStr {
		return "[" + Quote(k.Str) + "]"
	}
	if k.Kind == parse.TabInt {
		return "[" + strconv.Itoa(int(k.I)) + "]"
	}
	return "[" + tabVal(k) + "]"
}

func tabVal(k parse.TabK) string {
	switch k.Kind {
	case parse.TabNil:
		return "nil"
	case parse.TabFalse:
		return "false"
	case parse.TabTrue:
		return "true"
	case parse.TabInt:
		return strconv.Itoa(int(k.I))
	case parse.TabNum:
		u := uint64(k.Lo) | uint64(k.Hi)<<32
		return strconv.FormatFloat(math.Float64frombits(u), 'g', -1, 64)
	case parse.TabStr:
		return Quote(k.Str)
	default:
		return "nil"
	}
}
