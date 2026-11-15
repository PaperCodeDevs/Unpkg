package pkg

import "github.com/PaperCodeDevs/Unpkg/pkg/plain"

type (
	PlainKind = plain.PlainKind
	PlainOpt  = plain.PlainOpt
	PlainInfo = plain.PlainInfo
)

const (
	PlainEmpty      = plain.PlainEmpty
	PlainZip        = plain.PlainZip
	PlainJSON       = plain.PlainJSON
	PlainXML        = plain.PlainXML
	PlainCSV        = plain.PlainCSV
	PlainText       = plain.PlainText
	PlainLua        = plain.PlainLua
	PlainLuaJIT     = plain.PlainLuaJIT
	PlainBinJSON    = plain.PlainBinJSON
	PlainProto      = plain.PlainProto
	PlainVisual     = plain.PlainVisual
	PlainRegion     = plain.PlainRegion
	PlainFlatBuf    = plain.PlainFlatBuf
	PlainRainbow    = plain.PlainRainbow
	PlainTimeline   = plain.PlainTimeline
	PlainServerList = plain.PlainServerList
	PlainOgg        = plain.PlainOgg
	PlainMidi       = plain.PlainMidi
	PlainDLS        = plain.PlainDLS
	PlainGIF        = plain.PlainGIF
	PlainTTF        = plain.PlainTTF
	PlainUnknown    = plain.PlainUnknown
)

var (
	PBDescriptorMessages = plain.PBDescriptorMessages
	JSONLenient          = plain.JSONLenient
	ClassifyPlain        = plain.ClassifyPlain
	VerifyPlain          = plain.VerifyPlain
	IsLuaText            = plain.IsLuaText
)
