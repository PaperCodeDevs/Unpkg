package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/lua"
	"github.com/PaperCodeDevs/Unpkg/pkg/script"
)

type (
	ScriptResult        = script.ScriptResult
	LuaDecrypt          = script.LuaDecrypt
	GameScriptLuaResult = lua.GameScriptLuaResult
)

var (
	DumpScripts           = script.DumpScripts
	DumpDiskLuaScripts    = script.DumpDiskLuaScripts
	SanitizeScriptOutPath = script.SanitizeScriptOutPath
	PathInDir             = script.PathInDir
)

var (
	DumpGameScriptLua  = lua.DumpGameScriptLua
	DumpDecompilePkg   = lua.DumpDecompilePkg
	SummarizeDump      = lua.SummarizeDump
	LooksLikeLuaSource = lua.LooksLikeLuaSource
)
