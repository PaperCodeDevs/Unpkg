package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/census"
	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
	"github.com/PaperCodeDevs/Unpkg/pkg/tex"
)

type (
	TexHeader        = tex.TexHeader
	RainbowTexHeader = tex.RainbowTexHeader
	RainbowKeys      = tex.RainbowKeys
	TexFmtStat       = census.TexFmtStat
	TexPrefixStat    = census.TexPrefixStat
	TexFailSample    = census.TexFailSample
	TexCensus        = census.TexCensus
)

var (
	ParseTexHeader        = tex.ParseTexHeader
	TextureCRN            = tex.TextureCRN
	DecodeTextureImage    = tex.DecodeTextureImage
	DecodeTexturePNG      = tex.DecodeTexturePNG
	DecodeTextureDXT      = tex.DecodeTextureDXT
	IsHDRFormat           = tex.IsHDRFormat
	DecodeTextureHDRImage = tex.DecodeTextureHDRImage
	IsRainbowTex          = tex.IsRainbowTex
	ParseRainbowTex       = tex.ParseRainbowTex
	DecodeRainbowTex      = tex.DecodeRainbowTex
	DecodeRainbow         = tex.DecodeRainbow
)

var (
	TexStemName   = cube.TexStemName
	PkgStem       = cube.PkgStem
	CubeAssigned  = cube.CubeAssigned
	TintKey       = cube.TintKey
	ParseHexColor = cube.ParseHexColor
)
