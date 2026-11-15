package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/dx"
	"github.com/PaperCodeDevs/Unpkg/pkg/shader"
)

const (
	ShaderStageVS = shader.ShaderStageVS
	ShaderStagePS = shader.ShaderStagePS
)

type (
	ShaderStage       = shader.ShaderStage
	ShaderPipeline    = shader.ShaderPipeline
	ShaderPipelineMap = shader.ShaderPipelineMap
	EngineShaderCode  = shader.EngineShaderCode
)

var (
	ParseShaderPipelineMap = shader.ParseShaderPipelineMap
	ParseShaderIDList      = shader.ParseShaderIDList
	EngineShaderCodeOf     = shader.EngineShaderCodeOf
	EngineShaderCodes      = shader.EngineShaderCodes
)

type (
	DXVar           = dx.DXVar
	DXTexture       = dx.DXTexture
	DXBuffer        = dx.DXBuffer
	DXCBuffer       = dx.DXCBuffer
	DXBinding       = dx.DXBinding
	MaterialCBUnit  = dx.MaterialCBUnit
	DXResStats      = dx.DXResStats
	DXKind          = dx.DXKind
	DXInfo          = dx.DXInfo
	DXWrap          = dx.DXWrap
	MaterialHdr     = dx.MaterialHdr
	MaterialShader  = dx.MaterialShader
	MaterialHdrStat = dx.MaterialHdrStat
)

const (
	DXKindDXBC      = dx.DXKindDXBC
	DXKindSHA1FP    = dx.DXKindSHA1FP
	DXKindTemplate  = dx.DXKindTemplate
	DXKindCompute   = dx.DXKindCompute
	DXKindIDList    = dx.DXKindIDList
	DXKindPipeline  = dx.DXKindPipeline
	DXKindUnknown   = dx.DXKindUnknown
	MaterialHdrSize = dx.MaterialHdrSize
)

var (
	ParseDXBinding       = dx.ParseDXBinding
	TextureKindName      = dx.TextureKindName
	ParseMaterialBinding = dx.ParseMaterialBinding
	EngineCBName         = dx.EngineCBName
	ExtractDXBC          = dx.ExtractDXBC
	ClassifyDXBlob       = dx.ClassifyDXBlob
	ParseDXWrap          = dx.ParseDXWrap
	DXProgramType        = dx.DXProgramType
	ExtractAllDXBC       = dx.ExtractAllDXBC
	ScanMaterialPaths    = dx.ScanMaterialPaths
	ScanIndexPaths       = dx.ScanIndexPaths
	ParseMaterialHdr     = dx.ParseMaterialHdr
	SplitMaterialShader  = dx.SplitMaterialShader
	ClassifyMaterialBlob = dx.ClassifyMaterialBlob
	StatMaterialHdrs     = dx.StatMaterialHdrs
	MaterialStageName    = dx.MaterialStageName
	MaterialVarClass     = dx.MaterialVarClass
	DXVarType            = dx.DXVarType
)

func ScanDXRes(rd *Reader) DXResStats {
	if rd == nil {
		return dx.ScanDXRes(nil)
	}
	return dx.ScanDXRes(rd)
}

func DumpDXResReader(rd *Reader, outDir string) (DXResStats, error) {
	if rd == nil {
		return dx.DumpDXResReader(nil, outDir)
	}
	return dx.DumpDXResReader(rd, outDir)
}
