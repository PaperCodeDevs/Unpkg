package index

import (
	"encoding/binary"
	"fmt"

	"github.com/PaperCodeDevs/Unpkg/pkg/lz4"
)

const (
	assetRecBytes  = 44
	streamRecBytes = 12
	storRecBytes   = 8
	UncompOrigin   = 16
	FlagPacked     = 1
	FlagRemote     = 2
)

type AssetRec struct {
	Off   uint32
	Size  uint32
	Flags uint32
	Hash  [16]byte
	GUID  [16]byte
}

// Asset::IsPkgRemoteAsset：flag bit1 表示内容在云端，Hash 即下载 key
func (r AssetRec) Remote() bool {
	return r.Flags&FlagRemote != 0
}

func (r AssetRec) Packed() bool {
	return r.Flags&FlagPacked != 0
}

func (r AssetRec) BlockIndex() uint32 {
	return r.Flags >> 6
}

type StorRec struct {
	Uncomp uint32
	Comp   uint32
}

type StreamRec struct {
	Off   uint32
	Size  uint32
	Flags uint32
}

type Table struct {
	Files    []AssetRec
	Streams  []StreamRec
	ByName   map[string]uint32
	Stor     []StorRec
	UncompAt []uint64
	CompAt   []uint64
}

func u32le(b []byte, o int) uint32 {
	return binary.LittleEndian.Uint32(b[o:])
}

func Decode(raw []byte) ([]byte, error) {
	if len(raw) < 8 {
		return nil, fmt.Errorf("index too short")
	}
	want := int(u32le(raw, 0))
	if want < 4 || want > 64<<20 {
		return nil, fmt.Errorf("index want %d", want)
	}
	return lz4.Decompress(raw[4:], want+64)
}

func Parse(idx []byte) (*Table, error) {
	if len(idx) < 8 {
		return nil, fmt.Errorf("plain index too short")
	}
	nfile := int(u32le(idx, 0))
	if nfile < 0 || nfile > 500000 {
		return nil, fmt.Errorf("nfile %d", nfile)
	}
	endFiles := 4 + nfile*assetRecBytes
	if endFiles+4 > len(idx) {
		return nil, fmt.Errorf("files overrun")
	}
	files := make([]AssetRec, nfile)
	for i := 0; i < nfile; i++ {
		b := 4 + i*assetRecBytes
		files[i] = AssetRec{
			Off:   u32le(idx, b+16),
			Size:  u32le(idx, b+20),
			Flags: u32le(idx, b+40),
		}
		copy(files[i].Hash[:], idx[b:b+16])
		copy(files[i].GUID[:], idx[b+24:b+40])
	}
	off := endFiles
	nstream := int(u32le(idx, off))
	off += 4
	if nstream < 0 || nstream > 500000 {
		return nil, fmt.Errorf("nstream %d", nstream)
	}
	if off+nstream*streamRecBytes+4 > len(idx) {
		return nil, fmt.Errorf("stream overrun")
	}
	streams := make([]StreamRec, nstream)
	for i := 0; i < nstream; i++ {
		b := off + i*streamRecBytes
		streams[i] = StreamRec{
			Off:   u32le(idx, b),
			Size:  u32le(idx, b+4),
			Flags: u32le(idx, b+8),
		}
	}
	off += nstream * streamRecBytes
	nmap := int(u32le(idx, off))
	off += 4
	if nmap <= 0 || nmap > 500000 {
		return nil, fmt.Errorf("nmap %d", nmap)
	}
	byName := make(map[string]uint32, nmap)
	for i := 0; i < nmap; i++ {
		if off+8 > len(idx) {
			return nil, fmt.Errorf("name hdr %d", i)
		}
		nl := int(u32le(idx, off))
		off += 4
		if nl < 1 || nl > 400 || off+nl+4 > len(idx) {
			return nil, fmt.Errorf("name len %d at %d", nl, i)
		}
		raw := idx[off : off+nl]
		off += nl
		for off%4 != 0 {
			if off >= len(idx) {
				return nil, fmt.Errorf("name pad %d", i)
			}
			off++
		}
		if off+4 > len(idx) {
			return nil, fmt.Errorf("name pad %d", i)
		}
		flag := u32le(idx, off)
		off += 4
		if raw[nl-1] == 0 {
			raw = raw[:nl-1]
		}
		byName[string(raw)] = flag
	}
	if off+4 > len(idx) {
		return nil, fmt.Errorf("stor missing")
	}
	nstor := int(u32le(idx, off))
	off += 4
	if nstor <= 0 || nstor > 20000 {
		return nil, fmt.Errorf("nstor %d", nstor)
	}
	need := off + nstor*storRecBytes
	if need > len(idx) {
		return nil, fmt.Errorf("stor overrun")
	}
	stor := make([]StorRec, nstor)
	uncompAt := make([]uint64, nstor+1)
	compAt := make([]uint64, nstor+1)
	uncompAt[0] = UncompOrigin
	for i := 0; i < nstor; i++ {
		b := off + i*storRecBytes
		stor[i] = StorRec{Uncomp: u32le(idx, b), Comp: u32le(idx, b+4)}
		uncompAt[i+1] = uncompAt[i] + uint64(stor[i].Uncomp)
		compAt[i+1] = compAt[i] + uint64(stor[i].Comp)
	}
	return &Table{Files: files, Streams: streams, ByName: byName, Stor: stor, UncompAt: uncompAt, CompAt: compAt}, nil
}

func FileCount(raw []byte) (int, bool) {
	plain, err := Decode(raw)
	if err != nil {
		return 0, false
	}
	n := int(u32le(plain, 0))
	if n > 0 {
		return n, true
	}
	if len(plain) >= 8 {
		n = int(u32le(plain, 4))
		if n > 0 {
			return n, true
		}
	}
	return 0, false
}
