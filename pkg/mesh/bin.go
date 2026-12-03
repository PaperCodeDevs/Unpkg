package mesh

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	meshUnit    = 100
	meshDecl    = 64
	meshSlots   = 14
	meshTypePos = 3
	meshTypeUV  = 2
)

type BlockMesh struct {
	Pos []float32
	Nrm []float32
	UV  []float32
	Idx []uint32
}

func ParseBlockMesh(b []byte) (*BlockMesh, error) {
	if len(b) < meshDescBase+meshDesc+2 {
		return nil, fmt.Errorf("blockmesh short")
	}
	ver := math.Float32frombits(binary.LittleEndian.Uint32(b[0:4]))
	if ver < 0.5 || ver > 2 {
		return nil, fmt.Errorf("blockmesh ver %v", ver)
	}
	ss, err := readMeshStreams(b)
	if err != nil {
		return nil, err
	}
	nidx, nvert := meshStreamTotals(ss)
	ibStart := meshDescBase + len(ss)*meshDesc
	idxEnd := ibStart + nidx*2
	if idxEnd%4 != 0 {
		idxEnd = (idxEnd + 3) &^ 3
	}
	declEnd := idxEnd + meshDecl
	if declEnd+4 > len(b) {
		return nil, fmt.Errorf("blockmesh decl")
	}
	dn := int(binary.LittleEndian.Uint32(b[idxEnd : idxEnd+4]))
	nslot := int(binary.LittleEndian.Uint32(b[idxEnd+4 : idxEnd+8]))
	if dn != nvert || nslot != meshSlots {
		return nil, fmt.Errorf("blockmesh decl %d/%d", dn, nslot)
	}
	posOff, nrmOff, uvOff := meshSlotOffsets(b[idxEnd+8 : idxEnd+8+meshSlots*4])
	if posOff < 0 {
		return nil, fmt.Errorf("blockmesh no pos")
	}
	vbBytes := int(binary.LittleEndian.Uint32(b[declEnd : declEnd+4]))
	vb := declEnd + 4
	if vb+vbBytes != len(b) || vbBytes%nvert != 0 {
		return nil, fmt.Errorf("blockmesh vb %d", vbBytes)
	}
	stride := vbBytes / nvert
	if posOff+12 > stride || (nrmOff >= 0 && nrmOff+12 > stride) || (uvOff >= 0 && uvOff+8 > stride) {
		return nil, fmt.Errorf("blockmesh stride %d", stride)
	}
	idx, err := readMeshIndex(b[ibStart:idxEnd], ss, nidx)
	if err != nil {
		return nil, err
	}
	pos := make([]float32, nvert*3)
	var nrm []float32
	if nrmOff >= 0 {
		nrm = make([]float32, nvert*3)
	}
	uv := make([]float32, nvert*2)
	for i := 0; i < nvert; i++ {
		o := vb + i*stride
		pos[i*3] = f32le(b, o+posOff) / meshUnit
		pos[i*3+1] = f32le(b, o+posOff+4) / meshUnit
		pos[i*3+2] = f32le(b, o+posOff+8) / meshUnit
		if nrmOff >= 0 {
			nx, ny, nz := NormVec3(f32le(b, o+nrmOff), f32le(b, o+nrmOff+4), f32le(b, o+nrmOff+8))
			nrm[i*3] = nx
			nrm[i*3+1] = ny
			nrm[i*3+2] = nz
		}
		if uvOff >= 0 {
			uv[i*2] = f32le(b, o+uvOff)
			uv[i*2+1] = f32le(b, o+uvOff+4)
		}
	}
	return &BlockMesh{Pos: pos, Nrm: nrm, UV: uv, Idx: idx}, nil
}

func meshSlotOffsets(decl []byte) (posOff, nrmOff, uvOff int) {
	posOff, nrmOff, uvOff = -1, -1, -1
	for i := 0; i < meshSlots; i++ {
		e := binary.LittleEndian.Uint32(decl[i*4:])
		if e == 0 {
			continue
		}
		typ := int(e >> 24)
		off := int((e >> 8) & 0xFFFF)
		if typ == meshTypePos {
			if posOff < 0 {
				posOff = off
			} else if nrmOff < 0 {
				nrmOff = off
			}
		}
		if typ == meshTypeUV && uvOff < 0 {
			uvOff = off
		}
	}
	return posOff, nrmOff, uvOff
}

func f32le(b []byte, o int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(b[o:]))
}

func NormVec3(x, y, z float32) (float32, float32, float32) {
	l := math.Sqrt(float64(x)*float64(x) + float64(y)*float64(y) + float64(z)*float64(z))
	if math.IsNaN(l) || math.IsInf(l, 0) || l <= 1e-12 {
		return 0, 0, 0
	}
	if math.Abs(l-1) <= 1e-6 {
		return x, y, z
	}
	inv := float32(1 / l)
	return x * inv, y * inv, z * inv
}
