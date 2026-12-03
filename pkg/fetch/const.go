package fetch

const (
	DefaultAPIBase = "https://mwu-api-pre.mini1.cn"
	CheckPath      = "/patch/app_update/v2/check"

	AppVer      = "81152"
	Channel     = "110"
	CheckType   = "1"
	Env         = "0"
	OSType      = "1"
	TokenKey    = "8aa7c844f44dca9a0af98edc49759b01"
	UserAgent   = "Rainbow/1.0"
	TimeoutSecs = 60
)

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
