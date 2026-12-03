package fetch

import (
	"os"
	"strings"
)

const (
	DefaultAPIBase = "https://mwu-api-pre.mini1.cn"
	CheckPath      = "/patch/app_update/v2/check"

	AppVer      = "81152"
	Channel     = "110"
	CheckType   = "1"
	Env         = "0"
	OSType      = "1"
	UserAgent   = "Rainbow/1.0"
	TimeoutSecs = 60

	MaxPkgSize  = 2 << 30
	MaxRedirect = 3
)

const keyEnv = "MW_PKG_TOKEN_KEY"

type Kind struct {
	Type  string
	Patch bool
}

var Kinds = []Kind{
	{"common_res", true},
	{"core_res", true},
	{"dx_res", false},
	{"game_script", true},
}

func tokenKey() string {
	return strings.TrimSpace(os.Getenv(keyEnv))
}
