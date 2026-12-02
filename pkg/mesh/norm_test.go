package mesh

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/PaperCodeDevs/Unpkg/pkg/core"
	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
)

func checkNormalsValid(t *testing.T, name string, m *BlockMesh, requireNrm bool) {
	t.Helper()
	if m.Nrm == nil {
		if requireNrm {
			t.Fatalf("%s expected Nrm", name)
		}
		return
	}
	if len(m.Nrm) != len(m.Pos) {
		t.Fatalf("%s nrm=%d pos=%d", name, len(m.Nrm), len(m.Pos))
	}
	nonZero := 0
	for i := 0; i < len(m.Nrm); i += 3 {
		nx, ny, nz := float64(m.Nrm[i]), float64(m.Nrm[i+1]), float64(m.Nrm[i+2])
		l := math.Sqrt(nx*nx + ny*ny + nz*nz)
		if math.IsNaN(l) || math.IsInf(l, 0) {
			t.Fatalf("%s nrm[%d] invalid", name, i/3)
		}
		if l > 1e-6 {
			nonZero++
			if math.Abs(l-1) > 1e-3 {
				t.Fatalf("%s nrm[%d] len=%g", name, i/3, l)
			}
		}
	}
	if requireNrm && nonZero == 0 {
		t.Fatalf("%s all zero normals", name)
	}
}

func TestParseMeshNormalsAssets(t *testing.T) {
	dir := testPkgDir(t)
	base := filepath.Join(dir, "common_res.pkg")
	patch := filepath.Join(dir, "patch_common_res.pkg")
	if _, err := os.Stat(base); err != nil {
		t.Skip("no common_res")
	}
	if _, err := os.Stat(patch); err != nil {
		patch = ""
	}
	rd, err := core.OpenOverlayFiles(base, patch)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("blockmesh", func(t *testing.T) {
		names := []string{
			"countryflowerpot_2_base.blockmesh",
			"guomugs_base.blockmesh",
			"stone_core_base1.blockmesh",
			"countryflowerpot_1_base.blockmesh",
		}
		for _, name := range names {
			raw, err := rd.Lookup(cube.MinigameBlocks + name)
			if err != nil {
				t.Fatal(err)
			}
			m, err := ParseBlockMesh(raw)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			checkNormalsValid(t, name, m, true)
		}
	})

	t.Run("obj", func(t *testing.T) {
		names := rd.Names(cube.MinigameBlocks)
		sort.Strings(names)
		checked := 0
		for _, n := range names {
			if !strings.HasSuffix(strings.ToLower(n), ".obj") {
				continue
			}
			raw, err := rd.Lookup(n)
			if err != nil {
				t.Fatal(err)
			}
			m, err := ParseObjMesh(raw)
			if err != nil {
				t.Fatalf("%s: %v", n, err)
			}
			checkNormalsValid(t, n, m, false)
			checked++
		}
		if checked == 0 {
			t.Fatal("no obj assets checked")
		}
	})
}

func TestParseBlockMeshNormalsSynthetic(t *testing.T) {
	build := func(withNrm bool, strideOverride int) []byte {
		const nvert, nidx = 3, 3
		stride := 20
		if withNrm {
			stride = 48
		}
		if strideOverride > 0 {
			stride = strideOverride
		}
		ibBytes := nidx * 2
		ibPad := (ibBytes + 3) &^ 3
		buf := make([]byte, meshDescBase+meshDesc+ibPad+meshDecl+4+nvert*stride)
		binary.LittleEndian.PutUint32(buf[0:4], math.Float32bits(1.0))
		binary.LittleEndian.PutUint32(buf[0x1C:0x20], 1)
		binary.LittleEndian.PutUint32(buf[meshDescBase:], nidx)
		binary.LittleEndian.PutUint32(buf[meshDescBase+16:], nvert)
		binary.LittleEndian.PutUint32(buf[meshDescBase+44:], uint32(ibBytes))
		ibStart := meshDescBase + meshDesc
		binary.LittleEndian.PutUint16(buf[ibStart:], 0)
		binary.LittleEndian.PutUint16(buf[ibStart+2:], 1)
		binary.LittleEndian.PutUint16(buf[ibStart+4:], 2)
		declStart := ibStart + ibPad
		binary.LittleEndian.PutUint32(buf[declStart:], nvert)
		binary.LittleEndian.PutUint32(buf[declStart+4:], meshSlots)
		slot := func(idx, typ, off int) {
			v := uint32(typ)<<24 | uint32(off)<<8 | 1
			binary.LittleEndian.PutUint32(buf[declStart+8+idx*4:], v)
		}
		slot(0, meshTypePos, 0)
		if withNrm {
			slot(1, meshTypePos, 12)
			slot(2, 4, 24)
			slot(3, meshTypeUV, 40)
		} else {
			slot(1, meshTypeUV, 12)
		}
		declEnd := declStart + meshDecl
		binary.LittleEndian.PutUint32(buf[declEnd:], uint32(nvert*stride))
		vb := declEnd + 4
		putF := func(off int, v float32) {
			binary.LittleEndian.PutUint32(buf[off:], math.Float32bits(v))
		}
		for i := 0; i < nvert; i++ {
			o := vb + i*stride
			putF(o, float32(i*100))
			putF(o+4, 0)
			putF(o+8, 0)
			if withNrm && stride >= 48 {
				putF(o+12, 0)
				putF(o+16, 2)
				putF(o+20, 0)
				putF(o+40, 0.25)
				putF(o+44, 0.75)
			} else if !withNrm {
				putF(o+12, 0.5)
				putF(o+16, 0.5)
			}
		}
		return buf
	}

	m, err := ParseBlockMesh(build(true, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Nrm) != 9 {
		t.Fatalf("nrm len %d", len(m.Nrm))
	}
	for i := 0; i < 3; i++ {
		if m.Nrm[i*3] != 0 || math.Abs(float64(m.Nrm[i*3+1]-1)) > 1e-6 || m.Nrm[i*3+2] != 0 {
			t.Fatalf("nrm[%d]=%v", i, m.Nrm[i*3:i*3+3])
		}
	}

	mNoNrm, err := ParseBlockMesh(build(false, 0))
	if err != nil {
		t.Fatal(err)
	}
	if mNoNrm.Nrm != nil {
		t.Fatalf("expected nil Nrm, got len %d", len(mNoNrm.Nrm))
	}

	if _, err := ParseBlockMesh(build(true, 16)); err == nil {
		t.Fatalf("expected stride error when nrmOff+12 > stride")
	}
}

func TestParseObjMeshNormals(t *testing.T) {
	m0, err := ParseObjMesh([]byte("v 0 0 0\nv 100 0 0\nv 0 100 0\nvt 0 0\nvt 1 0\nvt 0 1\nf 1/1 2/2 3/3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if m0.Nrm != nil {
		t.Fatalf("expected nil Nrm, got %v", m0.Nrm)
	}

	m1, err := ParseObjMesh([]byte("v 0 0 0\nv 100 0 0\nv 0 100 0\nvt 0.1 0.2\nvn 0 2 0\nvn 0 0 1\nf 1/1/1 2//2 3//-1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m1.Nrm) != len(m1.Pos) || len(m1.Nrm) != 9 {
		t.Fatalf("nrm=%d pos=%d", len(m1.Nrm), len(m1.Pos))
	}
	wantN := []float32{0, 1, 0, 0, 0, 1, 0, 0, 1}
	for i := range wantN {
		if math.Abs(float64(m1.Nrm[i]-wantN[i])) > 1e-6 {
			t.Fatalf("nrm[%d]=%g want %g", i, m1.Nrm[i], wantN[i])
		}
	}
	if m1.UV[0] != 0.1 || m1.UV[1] != 0.2 || m1.UV[2] != 0 || m1.UV[3] != 0 {
		t.Fatalf("uv=%v", m1.UV)
	}

	m2, err := ParseObjMesh([]byte("v 0 0 0\nv 100 0 0\nv 0 100 0\nvn 0 1 0\nf 1 2 3\nf 1//1 2//1 3//1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m2.Nrm) != len(m2.Pos) || len(m2.Nrm) != 18 {
		t.Fatalf("mixed nrm=%d pos=%d", len(m2.Nrm), len(m2.Pos))
	}
	for i := 0; i < 3; i++ {
		if m2.Nrm[i*3] != 0 || m2.Nrm[i*3+1] != 0 || math.Abs(float64(m2.Nrm[i*3+2]-1)) > 1e-6 {
			t.Fatalf("face fallback nrm[%d]=%v", i, m2.Nrm[i*3:i*3+3])
		}
	}
	for i := 3; i < 6; i++ {
		if m2.Nrm[i*3] != 0 || math.Abs(float64(m2.Nrm[i*3+1]-1)) > 1e-6 || m2.Nrm[i*3+2] != 0 {
			t.Fatalf("vn nrm[%d]=%v", i, m2.Nrm[i*3:i*3+3])
		}
	}
}

func TestFixPlantYNormals(t *testing.T) {
	cases := []struct {
		name string
		pos  []float32
		nrm  []float32
		want []float32
	}{
		{"neg_flip", []float32{0, 0, 0, 0, -0.8, 0}, []float32{0, -1, 0, 0.6, -0.8, 0}, []float32{0, 1, 0, 0.6, 0.8, 0}},
		{"high_flip", []float32{0, 0.4, 0, 0, 1.0, 0}, []float32{0, -1, 0, 0.6, -0.8, 0}, []float32{0, 1, 0, 0.6, 0.8, 0}},
		{"upright", []float32{0, 0, 0, 0, 0.8, 0}, []float32{0, 1, 0, 0.6, 0.8, 0}, []float32{0, 1, 0, 0.6, 0.8, 0}},
	}
	for _, tc := range cases {
		m := &BlockMesh{Pos: tc.pos, Nrm: tc.nrm}
		FixPlantY(m)
		for i := range tc.want {
			if math.Abs(float64(m.Nrm[i]-tc.want[i])) > 1e-6 {
				t.Fatalf("%s nrm=%v want %v", tc.name, m.Nrm, tc.want)
			}
		}
	}
	FixPlantY(&BlockMesh{Pos: []float32{0, -0.5, 0, 0, 0, 0}, Nrm: []float32{0, -1, 0}})
}
