package compare

import (
	"strings"

	"github.com/PaperCodeDevs/Unpkg/op"
)

func Is(code byte) bool {
	return code <= op.OpISNEP || code == op.OpIST || code == op.OpISF || code == op.OpISTC || code == op.OpISFC
}

func Invert(s string) string {
	if strings.HasPrefix(s, "not ") && !strings.Contains(s[4:], " ") {
		return s[4:]
	}
	pairs := [][2]string{
		{" >= ", " < "},
		{" <= ", " > "},
		{" ~= ", " == "},
		{" == ", " ~= "},
		{" > ", " <= "},
		{" < ", " >= "},
	}
	for _, p := range pairs {
		if strings.Count(s, p[0]) == 1 {
			return strings.Replace(s, p[0], p[1], 1)
		}
	}
	return "not (" + s + ")"
}

func Order(op, l, r string) string {
	if litNum(l) && !litNum(r) {
		switch op {
		case "<":
			op, l, r = ">", r, l
		case "<=":
			op, l, r = ">=", r, l
		case ">":
			op, l, r = "<", r, l
		case ">=":
			op, l, r = "<=", r, l
		}
	}
	return l + " " + op + " " + r
}

func litNum(s string) bool {
	i := 0
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		i = 1
	}
	if i >= len(s) {
		return false
	}
	dot := false
	for ; i < len(s); i++ {
		if s[i] == '.' {
			if dot {
				return false
			}
			dot = true
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
