package pkg

import "github.com/PaperCodeDevs/Unpkg/pkg/dump"

type PkgKind = dump.PkgKind

const (
	PkgIndexed  = dump.PkgIndexed
	PkgLZ4Plain = dump.PkgLZ4Plain
	PkgEngine   = dump.PkgEngine
	PkgMaterial = dump.PkgMaterial
	PkgUnknown  = dump.PkgUnknown
)

type ProbeResult = dump.ProbeResult

type DumpAllResult = dump.DumpAllResult

var (
	ProbePkg          = dump.ProbePkg
	DumpAll           = dump.DumpAll
	ScanDXResFile     = dump.ScanDXResFile
	DumpDXRes         = dump.DumpDXRes
	FindDXResPath     = dump.FindDXResPath
	DumpEngineCatalog = dump.DumpEngineCatalog
	CensusCommonRes   = dump.CensusCommonRes
)
