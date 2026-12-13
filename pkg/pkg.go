package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/discover"
)

const (
	HeaderSize   = core.HeaderSize
	SubtypeBase  = core.SubtypeBase
	SubtypePatch = core.SubtypePatch
)

type Pkg = core.Pkg

type Reader = core.Reader

type ZipFallbackStat = core.ZipFallbackStat

var (
	Parse               = core.Parse
	ParseFile           = core.ParseFile
	DumpFile            = core.DumpFile
	OpenReader          = core.OpenReader
	OpenOverlay         = core.OpenOverlay
	OpenOverlayFiles    = core.OpenOverlayFiles
	OpenLazy            = core.OpenLazy
	OpenOverlayLazy     = core.OpenOverlayLazy
	CsvDefPath          = core.CsvDefPath
	StatZipFallback     = core.StatZipFallback
	StatZipFallbackFile = core.StatZipFallbackFile
)

var (
	DiscoverPkgPaths       = discover.DiscoverPkgPaths
	DefaultLauncherRoot    = discover.DefaultLauncherRoot
	IsHotfixPkgName        = discover.IsHotfixPkgName
	DiscoverHotfixPkgPaths = discover.DiscoverHotfixPkgPaths
	DefaultGameScriptPkgs  = discover.DefaultGameScriptPkgs
	DefaultAppDataRoot     = discover.DefaultAppDataRoot
	DefaultCommonResPkgs   = discover.DefaultCommonResPkgs
	DefaultCoreResPkgs     = discover.DefaultCoreResPkgs
	DefaultAssetPkgDir     = discover.DefaultAssetPkgDir
	ListAssetPkgs          = discover.ListAssetPkgs
	ResolvePkgPath         = discover.ResolvePath
	ResolvePkgPair         = discover.Resolve
	PkgCacheRoot           = discover.CacheRoot
)
