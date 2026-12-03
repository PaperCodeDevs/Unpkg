package geom

import (
	"strconv"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/mesh"
)

type objGroup struct {
	name  string
	faces [][3][3]int
}

type objScene struct {
	vs     [][3]float32
	vts    [][2]float32
	vns    [][3]float32
	groups []*objGroup
}

// MINIW::parse_obj_scene 解析 obj，按 g 分组
func parseObj(raw []byte) *objScene {
	sc := &objScene{}
	var cur *objGroup
	for _, ln := range strings.Split(string(raw), "\n") {
		ln = strings.TrimSpace(strings.TrimRight(ln, "\r"))
		if ln == "" || ln[0] == '#' {
			continue
		}
		fs := strings.Fields(ln)
		if len(fs) < 2 {
			continue
		}
		switch fs[0] {
		case "v":
			if len(fs) >= 4 && len(sc.vs) < maxVert {
				sc.vs = append(sc.vs, [3]float32{num(fs[1]), num(fs[2]), num(fs[3])})
			}
		case "vt":
			v := float32(0)
			if len(fs) > 2 {
				v = num(fs[2])
			}
			if len(sc.vts) < maxVert {
				sc.vts = append(sc.vts, [2]float32{num(fs[1]), v})
			}
		case "vn":
			if len(fs) >= 4 && len(sc.vns) < maxVert {
				nx, ny, nz := mesh.NormVec3(num(fs[1]), num(fs[2]), num(fs[3]))
				sc.vns = append(sc.vns, [3]float32{nx, ny, nz})
			}
		case "g":
			cur = &objGroup{name: fs[1]}
			sc.groups = append(sc.groups, cur)
		case "f":
			if cur == nil || len(fs) < 4 || len(cur.faces) >= maxFace {
				continue
			}
			var f [3][3]int
			for i := 0; i < 3; i++ {
				f[i] = corner(fs[1+i], len(sc.vs), len(sc.vts), len(sc.vns))
			}
			cur.faces = append(cur.faces, f)
		}
	}
	return sc
}

func (sc *objScene) mesh(group string, scale float32) *mesh.BlockMesh {
	for _, g := range sc.groups {
		if !strings.EqualFold(g.name, group) {
			continue
		}
		return sc.build(g, scale)
	}
	return nil
}

// LoadBlockMeshFromGroup 逐面取顶点；z 取反并交换绕序 0,2,1
func (sc *objScene) build(g *objGroup, scale float32) *mesh.BlockMesh {
	m := &mesh.BlockMesh{}
	hasNrm := false
	order := [3]int{0, 2, 1}
	for _, f := range g.faces {
		if !sc.valid(f) {
			continue
		}
		var tp [3][3]float32
		for ti, k := range order {
			p := sc.vs[f[k][0]]
			tp[ti] = [3]float32{p[0] * scale, p[1] * scale, -p[2] * scale}
		}
		fn := mesh.TriNormal(tp[0], tp[1], tp[2])
		for ti, k := range order {
			m.Pos = append(m.Pos, tp[ti][0], tp[ti][1], tp[ti][2])
			n := fn
			if ni := f[k][2]; ni >= 0 && ni < len(sc.vns) {
				v := sc.vns[ni]
				if nx, ny, nz := mesh.NormVec3(v[0], v[1], -v[2]); nx != 0 || ny != 0 || nz != 0 {
					n = [3]float32{nx, ny, nz}
					hasNrm = true
				}
			}
			m.Nrm = append(m.Nrm, n[0], n[1], n[2])
			uv := [2]float32{}
			if t := f[k][1]; t >= 0 && t < len(sc.vts) {
				uv = sc.vts[t]
			}
			m.UV = append(m.UV, uv[0], uv[1])
			m.Idx = append(m.Idx, uint32(len(m.Idx)))
		}
	}
	if !hasNrm {
		m.Nrm = nil
	}
	return m
}

func (sc *objScene) valid(f [3][3]int) bool {
	for _, c := range f {
		if c[0] < 0 || c[0] >= len(sc.vs) {
			return false
		}
	}
	return true
}

func corner(tok string, nv, nt, nn int) [3]int {
	parts := strings.Split(tok, "/")
	out := [3]int{-1, -1, -1}
	out[0] = objIndex(parts[0], nv)
	if len(parts) > 1 {
		out[1] = objIndex(parts[1], nt)
	}
	if len(parts) > 2 {
		out[2] = objIndex(parts[2], nn)
	}
	return out
}

func objIndex(s string, n int) int {
	i, err := strconv.Atoi(s)
	if err != nil || i == 0 {
		return -1
	}
	if i < 0 {
		return n + i
	}
	return i - 1
}
