package core

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/index"
	"github.com/PaperCodeDevs/Unpkg/pkg/tex"
	"github.com/PaperCodeDevs/Unpkg/pkg/zip"
)

type ZipFallbackStat struct {
	Path            string
	Names           int
	TexContainer    int
	NonTex          int
	Empty           int
	LookupFail      int
	ZipFiles        int
	ZipEntries      int
	ZipExtractOK    int
	ZipExtractFail  int
	RainbowFiles    int
	RainbowOK       int
	RainbowPNG      int
	DataZipEntries  int
	DataExtractOK   int
	DataExtractFail int
	DataRainbowOK   int
	DataRainbowPNG  int
}

func StatZipFallbackFile(path string, keys zip.ZipKeys, rk tex.RainbowKeys) (ZipFallbackStat, error) {
	p, err := ParseFile(path)
	if err != nil {
		return ZipFallbackStat{Path: path}, err
	}
	st, err := StatZipFallback(p, keys, rk)
	st.Path = path
	return st, err
}

func StatZipFallback(p *Pkg, keys zip.ZipKeys, rk tex.RainbowKeys) (ZipFallbackStat, error) {
	var st ZipFallbackStat
	if p == nil {
		return st, nil
	}
	src := OpenZipSource(p)
	statDataZip(&st, src, keys, rk)
	r := src.rd
	if r == nil {
		var err error
		if r, err = OpenReader(p); err != nil {
			return st, err
		}
	}
	statLookupZip(&st, r, keys, rk)
	return st, nil
}

func statDataZip(st *ZipFallbackStat, src ZipSource, keys zip.ZipKeys, rk tex.RainbowKeys) {
	ents, err := src.Entries()
	if err != nil {
		return
	}
	st.DataZipEntries = len(ents)
	for _, e := range ents {
		plain, err := src.Extract(e, keys)
		if err != nil {
			st.DataExtractFail++
			continue
		}
		st.DataExtractOK++
		if png := tex.DecodeRainbow(plain, rk); png != nil {
			st.DataRainbowOK++
			if bytes.HasPrefix(png, tex.PNGSignature) {
				st.DataRainbowPNG++
			}
		}
	}
}

func statLookupZip(st *ZipFallbackStat, r *Reader, keys zip.ZipKeys, rk tex.RainbowKeys) {
	if r != nil && r.idx != nil {
		pool, err := r.ConcatPlain()
		if err == nil {
			st.Names = len(r.idx.ByName)
			for _, flag := range r.idx.ByName {
				body, err := sliceIdx(r, pool, flag)
				classifyBlob(st, body, err, keys, rk)
			}
			return
		}
	}
	names := r.Names("")
	st.Names = len(names)
	for _, n := range names {
		body, err := r.Lookup(n)
		classifyBlob(st, body, err, keys, rk)
	}
}

func sliceIdx(r *Reader, pool []byte, flag uint32) ([]byte, error) {
	var off, size uint32
	if flag&0x80000000 != 0 {
		i := int(flag & 0x7fffffff)
		if i < 0 || i >= len(r.idx.Streams) {
			return nil, fmt.Errorf("bad stream %d", i)
		}
		off, size = r.idx.Streams[i].Off, r.idx.Streams[i].Size
	} else {
		i := int(flag)
		if i < 0 || i >= len(r.idx.Files) {
			return nil, fmt.Errorf("bad index %d", i)
		}
		off, size = r.idx.Files[i].Off, r.idx.Files[i].Size
	}
	if size == 0 {
		return nil, fmt.Errorf("empty")
	}
	start := int(off) - index.UncompOrigin
	end := start + int(size)
	if start < 0 || end > len(pool) {
		return nil, fmt.Errorf("slice")
	}
	return pool[start:end], nil
}

func classifyBlob(st *ZipFallbackStat, body []byte, err error, keys zip.ZipKeys, rk tex.RainbowKeys) {
	if err != nil {
		if strings.Contains(err.Error(), "empty") {
			st.Empty++
		} else {
			st.LookupFail++
		}
		return
	}
	if texContainer(body) {
		st.TexContainer++
		return
	}
	st.NonTex++
	scanBlobZip(st, body, keys, rk)
}

func scanBlobZip(st *ZipFallbackStat, body []byte, keys zip.ZipKeys, rk tex.RainbowKeys) {
	if rainbowWrap(body, rk) {
		st.RainbowFiles++
		if png := tex.DecodeRainbow(body, rk); png != nil {
			st.RainbowOK++
			if bytes.HasPrefix(png, tex.PNGSignature) {
				st.RainbowPNG++
			}
		}
	}
	ents := zip.ScanZipEntries(body)
	if len(ents) == 0 {
		return
	}
	st.ZipFiles++
	st.ZipEntries += len(ents)
	for _, e := range ents {
		plain, err := zip.ExtractZipEntry(body, e, keys)
		if err != nil {
			st.ZipExtractFail++
			continue
		}
		st.ZipExtractOK++
		if png := tex.DecodeRainbow(plain, rk); png != nil {
			st.RainbowOK++
			if bytes.HasPrefix(png, tex.PNGSignature) {
				st.RainbowPNG++
			}
		}
	}
}

func texContainer(b []byte) bool {
	if len(b) < 8 {
		return false
	}
	return binary.LittleEndian.Uint32(b[0:4]) == 2 && binary.LittleEndian.Uint32(b[4:8]) == tex.TexMagic
}

func rainbowWrap(b []byte, rk tex.RainbowKeys) bool {
	if rk.Magic == "" {
		return false
	}
	return bytes.HasPrefix(b, []byte(rk.Magic))
}
