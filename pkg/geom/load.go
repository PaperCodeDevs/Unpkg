package geom

import (
	"fmt"

	"github.com/PaperCodeDevs/Unpkg/pkg/mesh"
)

const (
	Root     = "resources/minigame/"
	XMLName  = "blockgeom.xml"
	MaxParts = 64
	maxVert  = 50000
	maxFace  = 200000
	objUnit  = 0.01
	objBig   = 10
	bigMode  = 3
)

type Source interface {
	Lookup(name string) ([]byte, error)
}

type Loader struct {
	srcs []Source
	objs map[string]*objScene
	Tpls map[string]*Tpl
}

func NewLoader(srcs ...Source) (*Loader, error) {
	l := &Loader{srcs: srcs, objs: map[string]*objScene{}}
	raw, err := l.lookup(Root + XMLName)
	if err != nil {
		return nil, err
	}
	l.Tpls = ParseXML(raw)
	if len(l.Tpls) == 0 {
		return nil, fmt.Errorf("%s 解析失败", XMLName)
	}
	return l, nil
}

func (l *Loader) lookup(name string) ([]byte, error) {
	for _, s := range l.srcs {
		if b, err := s.Lookup(name); err == nil {
			return b, nil
		}
	}
	return nil, fmt.Errorf("not found: %s", name)
}

// BlockGeomTemplate::loadMeshSync：blockmesh / modelfile / quad 三种来源
func (l *Loader) Load(t *Tpl) []*mesh.BlockMesh {
	n := 0
	for _, p := range t.Parts {
		if p.Index+1 > n {
			n = p.Index + 1
		}
	}
	if n == 0 || n > MaxParts {
		return nil
	}
	out := make([]*mesh.BlockMesh, n)
	got := false
	for _, p := range t.Parts {
		if p.Index < 0 {
			continue
		}
		var m *mesh.BlockMesh
		switch {
		case t.BlockMesh && p.File != "":
			m = l.blockMesh(p.File)
		case p.Model != "":
			m = l.objMesh(p.Model, p.Name, t.Normal)
		case t.Model != "":
			m = l.objMesh(t.Model, p.Name, t.Normal)
		default:
			m = quadMesh(p.Quads)
		}
		if m != nil && len(m.Idx) > 0 {
			out[p.Index] = m
			got = true
		}
	}
	if !got {
		return nil
	}
	return out
}

func (l *Loader) blockMesh(file string) *mesh.BlockMesh {
	raw, err := l.lookup(Root + file)
	if err != nil {
		return nil
	}
	m, err := mesh.ParseBlockMesh(raw)
	if err != nil {
		return nil
	}
	return m
}

func (l *Loader) objMesh(file, group string, normal int) *mesh.BlockMesh {
	sc, ok := l.objs[file]
	if !ok {
		if raw, err := l.lookup(Root + file); err == nil {
			sc = parseObj(raw)
		}
		l.objs[file] = sc
	}
	if sc == nil {
		return nil
	}
	scale := float32(objUnit)
	if normal == bigMode {
		scale = objBig
	}
	return sc.mesh(group, scale)
}

func quadMesh(qs [][4][5]float32) *mesh.BlockMesh {
	if len(qs) == 0 {
		return nil
	}
	m := &mesh.BlockMesh{}
	for _, q := range qs {
		base := uint32(len(m.Pos) / 3)
		fn := mesh.TriNormal(vec(q[0]), vec(q[1]), vec(q[2]))
		if fn == [3]float32{} {
			fn = mesh.TriNormal(vec(q[0]), vec(q[2]), vec(q[3]))
		}
		for _, v := range q {
			m.Pos = append(m.Pos, v[0], v[1], v[2])
			m.Nrm = append(m.Nrm, fn[0], fn[1], fn[2])
			m.UV = append(m.UV, v[3], 1-v[4])
		}
		m.Idx = append(m.Idx, base, base+1, base+2, base, base+2, base+3)
	}
	return m
}

func vec(v [5]float32) [3]float32 { return [3]float32{v[0], v[1], v[2]} }
