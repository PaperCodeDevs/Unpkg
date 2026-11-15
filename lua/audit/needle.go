package audit

import "github.com/PaperCodeDevs/Unpkg/parse"

func tabNeedles(t *parse.Tab) []string {
	if t == nil {
		return nil
	}
	var out []string
	add := func(s string) {
		if s == "" || len(s) > 80 {
			return
		}
		for i := 0; i < len(s); i++ {
			if s[i] < 32 {
				return
			}
		}
		out = append(out, s)
	}
	for _, v := range t.Array {
		if v.Kind == parse.TabStr {
			add(v.Str)
		}
	}
	for _, kv := range t.Hash {
		if kv[0].Kind == parse.TabStr {
			add(kv[0].Str)
		}
		if kv[1].Kind == parse.TabStr {
			add(kv[1].Str)
		}
	}
	return out
}
