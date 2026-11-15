package tex

import (
	"encoding/binary"
	"fmt"
)

const (
	texType0 = 0x07720004
	texType1 = 0x0002d90c
)

type TexHeader struct {
	Version  uint32
	Magic    uint32
	Type0    uint32
	Type1    uint32
	Width    int
	Height   int
	DataSize uint32
	Format   uint32
	MipCount uint32
	CRNOff   int
}

func ParseTexHeader(b []byte) (TexHeader, error) {
	h := TexHeader{CRNOff: -1}
	if len(b) < 36 {
		return h, fmt.Errorf("short %d", len(b))
	}
	h.Version = binary.LittleEndian.Uint32(b[0:4])
	h.Magic = binary.LittleEndian.Uint32(b[4:8])
	if h.Version != 2 || h.Magic != TexMagic {
		return h, fmt.Errorf("magic")
	}
	if len(b) >= 16 {
		h.Type0 = binary.LittleEndian.Uint32(b[8:12])
		h.Type1 = binary.LittleEndian.Uint32(b[12:16])
	}
	if h.Type0 != texType0 || h.Type1 != texType1 {
		return h, fmt.Errorf("not tex type %08x %08x", h.Type0, h.Type1)
	}
	h.Width = int(binary.LittleEndian.Uint32(b[20:24]))
	h.Height = int(binary.LittleEndian.Uint32(b[24:28]))
	h.DataSize = binary.LittleEndian.Uint32(b[28:32])
	h.Format = binary.LittleEndian.Uint32(b[32:36])
	if len(b) >= 40 {
		h.MipCount = binary.LittleEndian.Uint32(b[36:40])
	}
	if h.Width <= 0 || h.Height <= 0 || h.Width > 16384 || h.Height > 16384 {
		return h, fmt.Errorf("size %dx%d", h.Width, h.Height)
	}
	if h.Format > 80 {
		return h, fmt.Errorf("fmt %d", h.Format)
	}
	lim := 128
	if lim > len(b) {
		lim = len(b)
	}
	for i := 100; i+2 < lim; i++ {
		if b[i] == 0x48 && b[i+1] == 0x78 {
			h.CRNOff = i
			break
		}
	}
	return h, nil
}
