package mesh

import (
	"sort"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
	"github.com/PaperCodeDevs/Unpkg/pkg/shape"
)

type Source interface {
	Names(prefix string) []string
	Lookup(name string) ([]byte, error)
}

type Finder struct {
	srcs  []Source
	names []string
	cache map[string]*BlockMesh
}

func NewFinder(srcs ...Source) *Finder {
	f := &Finder{srcs: srcs, cache: map[string]*BlockMesh{}}
	seen := map[string]struct{}{}
	for _, s := range srcs {
		for _, n := range s.Names(cube.MinigameBlocks) {
			base := strings.ToLower(strings.TrimPrefix(n, cube.MinigameBlocks))
			if isMeshFile(base) {
				seen[base] = struct{}{}
			}
		}
	}
	f.names = make([]string, 0, len(seen))
	for n := range seen {
		f.names = append(f.names, n)
	}
	sort.Strings(f.names)
	return f
}

func (f *Finder) Count() int { return len(f.names) }

func (f *Finder) Block(stem, typ string) (*BlockMesh, string) {
	typ = shape.NormalizeType(typ)
	if shape.IsPlantType(typ) {
		m, name := f.plant(stem, typ)
		if m != nil {
			FixPlantY(m)
		}
		return m, name
	}
	if strings.HasSuffix(strings.ToLower(stem), "bed") {
		typ = "bed"
	}
	if !shape.MeshAllowed(typ) {
		return nil, ""
	}
	m, name := f.model(stem, typ)
	if m != nil && shape.IsDoorType(typ) {
		h := MeshHeight(m)
		if h < doorMin {
			return nil, ""
		}
		if h < doorFull {
			ScaleMeshY(m, 2/h)
		}
	}
	return m, name
}

func (f *Finder) plant(stem, typ string) (*BlockMesh, string) {
	for _, name := range f.cand(stem, typ) {
		if plantForbidden(name) {
			continue
		}
		if m := f.Load(name); m != nil {
			return m, name
		}
	}
	return nil, ""
}

func (f *Finder) model(stem, typ string) (*BlockMesh, string) {
	for _, name := range f.cand(stem, typ) {
		if !shape.MeshFamilyOK(typ, name) {
			continue
		}
		if m := f.Load(name); m != nil {
			return m, name
		}
	}
	return nil, ""
}

func (f *Finder) Load(name string) *BlockMesh {
	m := f.load(strings.ToLower(strings.TrimSpace(name)), 0)
	if m == nil {
		return nil
	}
	return m.clone()
}

func (f *Finder) load(name string, depth int) *BlockMesh {
	if name == "" || depth > maxRedirect {
		return nil
	}
	if m, ok := f.cache[name]; ok {
		return m
	}
	f.cache[name] = nil
	raw := f.lookup(name)
	if raw == nil {
		return nil
	}
	if inner := redirectFile(raw); inner != "" && inner != name {
		m := f.load(inner, depth+1)
		f.cache[name] = m
		return m
	}
	m, err := ParseMeshFile(name, raw)
	if err != nil {
		return nil
	}
	f.cache[name] = m
	return m
}

func (f *Finder) lookup(name string) []byte {
	for _, s := range f.srcs {
		if b, err := s.Lookup(cube.MinigameBlocks + name); err == nil {
			return b
		}
	}
	return nil
}

func (f *Finder) cand(stem, typ string) []string {
	var out []string
	seen := map[string]struct{}{}
	add := func(n string) {
		if _, ok := seen[n]; ok {
			return
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	for _, key := range modelKeys(stem, typ) {
		add(key + ".obj")
		add(key + ".blockmesh")
		add(key + "_base.blockmesh")
		i := sort.SearchStrings(f.names, key)
		for ; i < len(f.names) && strings.HasPrefix(f.names[i], key); i++ {
			if variant(strings.TrimPrefix(f.names[i], key)) {
				add(f.names[i])
			}
		}
	}
	return out
}

func modelKeys(stem, typ string) []string {
	stem = strings.ToLower(strings.TrimSpace(stem))
	var keys []string
	add := func(k string) {
		if k == "" || k == "-" {
			return
		}
		for _, x := range keys {
			if x == k {
				return
			}
		}
		keys = append(keys, k)
	}
	add(stem)
	add(stripAffix(stem))
	add(typ)
	if stem != "" && (strings.Contains(typ, "lamp") || strings.Contains(typ, "torch")) {
		if i := strings.IndexByte(stem, '_'); i > 0 {
			add(stem[:i])
		}
	}
	return keys
}

func stripAffix(s string) string {
	for _, suf := range affixes {
		if strings.HasSuffix(s, suf) {
			return strings.TrimSuffix(s, suf)
		}
	}
	return s
}

func variant(rest string) bool {
	if rest == ".obj" || rest == ".blockmesh" {
		return true
	}
	for _, s := range variants {
		if strings.HasPrefix(rest, s) {
			return true
		}
	}
	return rest != "" && rest[0] >= '0' && rest[0] <= '9' && isMeshFile(rest)
}

func plantForbidden(name string) bool {
	for _, s := range plantBanned {
		if strings.Contains(name, s) {
			return true
		}
	}
	return false
}

func isMeshFile(n string) bool {
	return strings.HasSuffix(n, ".obj") || strings.HasSuffix(n, ".blockmesh")
}

func (m *BlockMesh) clone() *BlockMesh {
	cp := &BlockMesh{
		Pos: append([]float32(nil), m.Pos...),
		UV:  append([]float32(nil), m.UV...),
		Idx: append([]uint32(nil), m.Idx...),
	}
	if len(m.Nrm) > 0 {
		cp.Nrm = append([]float32(nil), m.Nrm...)
	}
	return cp
}

const (
	doorMin     = 0.4
	doorFull    = 1.15
	maxRedirect = 4
)

var (
	affixes     = []string{"_on", "_off", "_upper", "_lower", "_top", "_side"}
	variants    = []string{"_base", "_close", "_open", "_side", "_top", "_bottom", "_upper", "_lower", "_middle", "_seed", "_bar", "_pillow"}
	plantBanned = []string{"door", "trap", "stair", "fence", "gate"}
)
