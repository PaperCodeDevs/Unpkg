package fetch

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

func sign(params map[string]string, key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("缺少 %s", keyEnv)
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "token" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + key))
	return hex.EncodeToString(sum[:]), nil
}
