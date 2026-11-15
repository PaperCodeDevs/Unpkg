package lz4

import "encoding/binary"

const wrapMax = 64 << 20

func DecodeWrapped(b []byte) ([]byte, bool) {
	if len(b) < 8 {
		return nil, false
	}
	size := int(binary.LittleEndian.Uint32(b[:4]))
	if size <= 0 || size > wrapMax || size < len(b)/MaxRatio {
		return nil, false
	}
	out, err := Decompress(b[4:], size)
	if err != nil || len(out) != size {
		return nil, false
	}
	return out, true
}

func IsWrapped(b []byte) bool {
	_, ok := DecodeWrapped(b)
	return ok
}
