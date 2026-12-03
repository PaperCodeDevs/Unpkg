package geom

import (
	_ "embed"
	"strconv"
	"strings"
)

//go:embed rules.txt
var rulesRaw string

var rules = parseRules(rulesRaw)

func RulesText() string { return rulesRaw }

type Def struct {
	ID   int
	Type string
	Tex1 string
	Tex2 string
}

func parseRules(s string) map[string]string {
	out := map[string]string{}
	for _, ln := range strings.Split(s, "\n") {
		fs := strings.Fields(ln)
		if len(fs) == 2 {
			out[strings.ToLower(fs[0])] = fs[1]
		}
	}
	return out
}

// SolidBlockMaterial::initGeomName 等各材质类覆写
func Name(d Def, tpls map[string]*Tpl) string {
	typ := strings.ToLower(strings.TrimSpace(d.Type))
	rule, ok := rules[typ+"#"+strconv.Itoa(d.ID)]
	if !ok {
		rule, ok = rules[typ]
	}
	if !ok {
		rule = "@2"
	}
	return eval(rule, d, tpls)
}

func eval(rule string, d Def, tpls map[string]*Tpl) string {
	head, rest, alt := strings.Cut(rule, "|")
	pick := func(n string) string {
		n = strings.TrimSpace(n)
		if n != "" && n != "-" && tpls[n] != nil {
			return n
		}
		return ""
	}
	var got string
	switch head {
	case "-":
		return ""
	case "@1":
		got = pick(d.Tex1)
	case "@2":
		got = pick(d.Tex2)
	default:
		return head
	}
	if got == "" && alt {
		return eval(rest, d, tpls)
	}
	return got
}
