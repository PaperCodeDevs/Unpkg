package pkg

import "github.com/PaperCodeDevs/Unpkg/pkg/csv"

const (
	CsvBlockDefHeader = csv.CsvBlockDefHeader
	CsvItemDefHeader  = csv.CsvItemDefHeader
)

type CsvDefTable = csv.CsvDefTable

var (
	SliceCsvByHeader    = csv.SliceCsvByHeader
	ParseBlockDefIDs    = csv.ParseBlockDefIDs
	ParseItemDefIDs     = csv.ParseItemDefIDs
	MergeIDMaps         = csv.MergeIDMaps
	WriteIDMapCSV       = csv.WriteIDMapCSV
	ExtractDefIDs       = csv.ExtractDefIDs
	DumpDefIDs          = csv.DumpDefIDs
	LoadCsvDef          = csv.LoadCsvDef
	ExtractBlockItemIDs = csv.ExtractBlockItemIDs
	DumpCsvDefIDs       = csv.DumpCsvDefIDs
	ParseCsvDef         = csv.ParseCsvDef
)
