package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/block"
	"github.com/PaperCodeDevs/Unpkg/pkg/mesh"
	"github.com/PaperCodeDevs/Unpkg/pkg/shape"
)

const (
	DrawCube         = shape.DrawCube
	DrawCross        = shape.DrawCross
	DrawFlat         = shape.DrawFlat
	DrawPane         = shape.DrawPane
	DrawMesh         = shape.DrawMesh
	DrawFence        = shape.DrawFence
	TexDrawOpaque    = shape.TexDrawOpaque
	TexDrawAlphatest = shape.TexDrawAlphatest
)

type (
	BlockFace      = block.BlockFace
	BlockTexResult = block.BlockTexResult
	BlockTexOpt    = block.BlockTexOpt
	BlockMesh      = mesh.BlockMesh
)

var (
	LoadBlockShapes          = block.LoadBlockShapes
	LoadBlockTypes           = block.LoadBlockTypes
	ParseBlockDefFaces       = block.ParseBlockDefFaces
	ParseBlockDefNamedCSV    = block.ParseBlockDefNamedCSV
	LoadNamedBlockDef        = block.LoadNamedBlockDef
	BindBlockFaces           = block.BindBlockFaces
	LoadBlockFaces           = block.LoadBlockFaces
	ScanBlockDefPkgFaces     = block.ScanBlockDefPkgFaces
	LoadBlockFacesScan       = block.LoadBlockFacesScan
	DefaultDefDumpPaths      = block.DefaultDefDumpPaths
	LoadBlockDefDump         = block.LoadBlockDefDump
	ParseSpawnProTexComments = block.ParseSpawnProTexComments
	MergeBlockFaces          = block.MergeBlockFaces
	DumpMinigameBlockPNGs    = block.DumpMinigameBlockPNGs
	WriteBlockFaceTSV        = block.WriteBlockFaceTSV
	FaceCoverage             = block.FaceCoverage
	ExtractBlockTexture      = block.ExtractBlockTexture
	ExtractBlockTexturePkg   = block.ExtractBlockTexturePkg
	DumpBlockTextures        = block.DumpBlockTextures
	DumpBlockTexturesReport  = block.DumpBlockTexturesReport
)

var (
	BlockDrawOf    = shape.BlockDrawOf
	NormalizeType  = shape.NormalizeType
	DrawShape      = shape.DrawShape
	MeshAllowed    = shape.MeshAllowed
	IsPlantType    = shape.IsPlantType
	IsFenceType    = shape.IsFenceType
	IsFenceGate    = shape.IsFenceGate
	IsDoorType     = shape.IsDoorType
	IsTrapdoorType = shape.IsTrapdoorType
)

var (
	ParseBlockMesh   = mesh.ParseBlockMesh
	FixPlantY        = mesh.FixPlantY
	ScaleMeshY       = mesh.ScaleMeshY
	MeshHeight       = mesh.MeshHeight
	LoadMeshLogPaths = mesh.LoadMeshLogPaths
	ResolveMeshLog   = mesh.ResolveMeshLog
	PkgMeshName      = mesh.PkgMeshName
	ParseMeshFile    = mesh.ParseMeshFile
	ParseObjMesh     = mesh.ParseObjMesh
)
