package ident

import (
	"strings"
	"unicode"
)

func Is(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) {
			continue
		}
		if i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

func Valid(s string) bool {
	if !Is(s) {
		return false
	}
	switch s {
	case "and", "break", "do", "else", "elseif", "end", "false", "for", "function",
		"goto", "if", "in", "local", "nil", "not", "or", "repeat", "return",
		"then", "true", "until", "while":
		return false
	}
	return true
}

func Path(s string) bool {
	if s == "" {
		return false
	}
	for _, p := range strings.Split(s, ".") {
		if !Valid(p) || Slot(p) {
			return false
		}
	}
	return true
}

func Slot(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "_c") {
		rest := s[2:]
		if rest == "" {
			return false
		}
		for _, c := range rest {
			if c < '0' || c > '9' {
				return false
			}
		}
		return true
	}
	if s[0] != 's' && s[0] != 'a' {
		return false
	}
	rest := s[1:]
	if rest == "" {
		return false
	}
	for _, c := range rest {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
