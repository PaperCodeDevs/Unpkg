package census

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"

	"github.com/PaperCodeDevs/Unpkg/crn"
	"github.com/PaperCodeDevs/Unpkg/pkg/tex"
)

const (
	texCensusHead    = 48
	texCensusSamples = 40
)

type TexFmtStat struct {
	Format     uint32 `json:"format"`
	Count      int    `json:"count"`
	DecodeOK   int    `json:"decodeOk"`
	DecodeFail int    `json:"decodeFail"`
	HasCRN     int    `json:"hasCrn"`
}

type TexPrefixStat struct {
	Prefix     string `json:"prefix"`
	Names      int    `json:"names"`
	PNG        int    `json:"png"`
	TexMagic   int    `json:"texMagic"`
	DecodeOK   int    `json:"decodeOk"`
	DecodeFail int    `json:"decodeFail"`
}

type TexFailSample struct {
	Name     string `json:"name"`
	Class    string `json:"class"`
	Format   uint32 `json:"format,omitempty"`
	W        int    `json:"w,omitempty"`
	H        int    `json:"h,omitempty"`
	Size     int    `json:"size"`
	Mip      uint32 `json:"mip,omitempty"`
	CRNOff   int    `json:"crnOff,omitempty"`
	CRNFaces int    `json:"crnFaces,omitempty"`
	CRNFmt   uint32 `json:"crnFmt,omitempty"`
	Err      string `json:"err"`
	Head     string `json:"head"`
}

type TexCensus struct {
	Names       int             `json:"names"`
	LookupOK    int             `json:"lookupOk"`
	LookupFail  int             `json:"lookupFail"`
	LookupEmpty int             `json:"lookupEmpty"`
	BlocksPNG   int             `json:"blocksPng"`
	OtherPNG    int             `json:"otherPng"`
	NonTex      int             `json:"nonTex"`
	PNGData     int             `json:"pngData"`
	TexMagic    int             `json:"texMagic"`
	RealPNG     int             `json:"realPng"`
	DecodeOK    int             `json:"decodeOk"`
	DecodeFail  int             `json:"decodeFail"`
	Exts        []kvCount       `json:"exts"`
	Prefixes    []TexPrefixStat `json:"prefixes"`
	Formats     []TexFmtStat    `json:"formats"`
	FailSample  []TexFailSample `json:"failSamples"`
}

type kvCount struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

type Source interface {
	Lookup(name string) ([]byte, error)
	Names(prefix string) []string
}

func CensusTextures(r Source) (*TexCensus, error) {
	if r == nil {
		return nil, fmt.Errorf("nil reader")
	}
	names := r.Names("")
	sort.Strings(names)
	c := &TexCensus{}
	c.Names = len(names)
	exts := map[string]int{}
	pref := map[string]*TexPrefixStat{}
	fmts := map[uint32]*TexFmtStat{}
	fmtSeen := map[uint32]int{}
	for _, name := range names {
		censusOne(r, c, name, exts, pref, fmts, fmtSeen)
	}
	c.Exts = sortKV(exts)
	c.Prefixes = sortPrefix(pref)
	c.Formats = sortFmt(fmts)
	return c, nil
}

func censusOne(r Source, c *TexCensus, name string, exts map[string]int, pref map[string]*TexPrefixStat, fmts map[uint32]*TexFmtStat, fmtSeen map[uint32]int) {
	exts[censusExt(name)]++
	ps := censusPrefixStat(pref, name)
	ps.Names++
	cls := censusClass(name)
	isPNG := cls != "non_tex"
	switch cls {
	case "blocks":
		c.BlocksPNG++
		ps.PNG++
	case "other_png":
		c.OtherPNG++
		ps.PNG++
	default:
		c.NonTex++
	}
	raw, err := r.Lookup(name)
	if err != nil {
		c.LookupFail++
		if err.Error() == "empty" {
			c.LookupEmpty++
		}
		return
	}
	c.LookupOK++
	if bytes.HasPrefix(raw, tex.PNGSignature) {
		c.RealPNG++
	}
	if !isPNG {
		return
	}
	c.PNGData++
	hdr, herr := tex.ParseTexHeader(raw)
	if herr != nil {
		c.DecodeFail++
		ps.DecodeFail++
		censusSample(c, TexFailSample{
			Name: name, Class: cls, Size: len(raw),
			Err: "not container: " + herr.Error(), Head: censusHead(raw),
		}, fmtSeen)
		return
	}
	c.TexMagic++
	ps.TexMagic++
	st := fmts[hdr.Format]
	if st == nil {
		st = &TexFmtStat{Format: hdr.Format}
		fmts[hdr.Format] = st
	}
	st.Count++
	if hdr.CRNOff >= 0 {
		st.HasCRN++
	}
	_, derr := tex.DecodeTextureImage(raw)
	if derr == nil {
		c.DecodeOK++
		ps.DecodeOK++
		st.DecodeOK++
		return
	}
	c.DecodeFail++
	ps.DecodeFail++
	st.DecodeFail++
	smp := TexFailSample{
		Name: name, Class: cls, Format: hdr.Format,
		W: hdr.Width, H: hdr.Height, Size: len(raw),
		Mip: hdr.MipCount, CRNOff: hdr.CRNOff,
		Err: derr.Error(), Head: censusHead(raw),
	}
	if hdr.CRNOff >= 0 && hdr.CRNOff < len(raw) {
		if info, err := crn.Probe(raw[hdr.CRNOff:]); err == nil {
			smp.CRNFaces = info.Faces
			smp.CRNFmt = info.Format
		}
	}
	censusSample(c, smp, fmtSeen)
}

func censusHead(b []byte) string {
	n := texCensusHead
	if n > len(b) {
		n = len(b)
	}
	return hex.EncodeToString(b[:n])
}
