package cube

import (
	"fmt"
	"strconv"
	"strings"
)

func TintKey(stem string, color uint32) string {
	return fmt.Sprintf("%s_%x", strings.ToLower(strings.TrimSpace(stem)), color)
}

func ParseHexColor(s string) (uint32, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "#")
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return uint32(v), true
}
