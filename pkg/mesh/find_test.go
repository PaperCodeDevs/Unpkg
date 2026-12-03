package mesh

import (
	"errors"
	"strings"
	"testing"

	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
)

type memSrc map[string]string

func (m memSrc) Names(prefix string) []string {
	var out []string
	for k := range m {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	return out
}

func (m memSrc) Lookup(name string) ([]byte, error) {
	if v, ok := m[name]; ok {
		return []byte(v), nil
	}
	return nil, errors.New("not found")
}

func tri(h string) string {
	return "v 0 0 0\nv 100 0 0\nv 0 " + h + " 0\nf 1 2 3\n"
}

func src(files map[string]string) memSrc {
	out := memSrc{}
	for k, v := range files {
		out[cube.MinigameBlocks+k] = v
	}
	return out
}

func TestFinderOrder(t *testing.T) {
	f := NewFinder(src(map[string]string{
		"sapling_banana.obj":     tri("100"),
		"sapling_fruittree.obj":  tri("50"),
		"torch_base.blockmesh":   "bad",
		"crystal_torch_off.obj":  tri("100"),
		"agave_seed.obj":         tri("100"),
		"agave_middle.obj":       tri("100"),
		"door_wood_upper.obj":    tri("100"),
		"wood_trapdoor_open.obj": tri("100"),
	}))
	if f.Count() != 8 {
		t.Fatalf("count=%d", f.Count())
	}
	cases := []struct{ stem, typ, want string }{
		{"sapling_fruittree", "sapling", "sapling_fruittree.obj"},
		{"crystal_torch_off", "torch", "crystal_torch_off.obj"},
		{"agave", "flowergrow", "agave_middle.obj"},
		{"door_wood", "door", "door_wood_upper.obj"},
		{"wood", "trapdoor", ""},
		{"none", "grass", ""},
	}
	for _, c := range cases {
		_, got := f.Block(c.stem, c.typ)
		if got != c.want {
			t.Errorf("%s/%s got %q want %q", c.stem, c.typ, got, c.want)
		}
	}
}

func TestFinderPlantSkipsStructural(t *testing.T) {
	f := NewFinder(src(map[string]string{
		"rose_base_fence.obj": tri("100"),
		"rose_seed.obj":       tri("100"),
	}))
	if _, got := f.Block("rose", "colorflower"); got != "rose_seed.obj" {
		t.Fatalf("got %q", got)
	}
}

func TestFinderRedirectAndClone(t *testing.T) {
	f := NewFinder(src(map[string]string{
		"alias.obj": `{"file":"blocks/real.obj"}`,
		"real.obj":  tri("100"),
		"loop.obj":  `{"file":"blocks/loop2.obj"}`,
		"loop2.obj": `{"file":"blocks/loop.obj"}`,
	}))
	a := f.Load("alias.obj")
	if a == nil || len(a.Idx) != 3 {
		t.Fatalf("redirect %+v", a)
	}
	a.Pos[0] = 9
	if b := f.Load("real.obj"); b.Pos[0] == 9 {
		t.Fatal("cache shared with caller")
	}
	if f.Load("loop.obj") != nil {
		t.Fatal("loop must fail")
	}
}

func TestFinderDoorScale(t *testing.T) {
	f := NewFinder(src(map[string]string{
		"short_door.obj": tri("50"),
		"tiny_door.obj":  tri("10"),
	}))
	m, _ := f.Block("short_door", "door")
	if m == nil || MeshHeight(m) < 1.99 || MeshHeight(m) > 2.01 {
		t.Fatalf("door height %v", MeshHeight(m))
	}
	if m, _ := f.Block("tiny_door", "door"); m != nil {
		t.Fatal("tiny door kept")
	}
}

func TestFinderPatchFirst(t *testing.T) {
	patch := src(map[string]string{"fern_seed.obj": tri("100")})
	base := src(map[string]string{"fern_seed.obj": tri("50"), "fern.obj": tri("50")})
	f := NewFinder(patch, base)
	m := f.Load("fern_seed.obj")
	if m == nil || MeshHeight(m) < 0.99 {
		t.Fatalf("patch not preferred %v", MeshHeight(m))
	}
}
