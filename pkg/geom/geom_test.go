package geom

import (
	"errors"
	"testing"
)

type memSrc map[string]string

func (m memSrc) Lookup(name string) ([]byte, error) {
	if v, ok := m[name]; ok {
		return []byte(v), nil
	}
	return nil, errors.New("not found")
}

const xmlDoc = `<root>
<cross normalmode="0"><cross index="0"><quad>
<vert x="0" y="0" z="0" u="0" v="1"/><vert x="0" y="1" z="0" u="0" v="0"/>
<vert x="1" y="1" z="1" u="1" v="0"/><vert x="1" y="0" z="1" u="1" v="1"/>
</quad></cross></cross>
<lamp modelfile="blocks/lamp.obj"><base index="0"/><top index="1"/></lamp>
<flowergrow><cross index="0"/></flowergrow>
<sapling><cross index="0"/></sapling>
</root>`

const lampObj = "v 0 0 0\nv 100 0 0\nv 0 100 0\ng base\nf 1 2 3\ng top\nf 1 3 2\n"

func TestLoaderBuildsParts(t *testing.T) {
	l, err := NewLoader(memSrc{Root + XMLName: xmlDoc, Root + "blocks/lamp.obj": lampObj})
	if err != nil {
		t.Fatal(err)
	}
	ms := l.Load(l.Tpls["cross"])
	if len(ms) != 1 || ms[0] == nil || len(ms[0].Idx) != 6 || len(ms[0].Nrm) != 12 {
		t.Fatalf("cross %+v", ms)
	}
	if ms[0].UV[1] != 0 {
		t.Fatalf("quad v 未翻转 %v", ms[0].UV)
	}
	lamp := l.Load(l.Tpls["lamp"])
	if len(lamp) != 2 || lamp[0] == nil || lamp[1] == nil {
		t.Fatalf("lamp %+v", lamp)
	}
	if lamp[0].Pos[4] != 1 || lamp[0].Pos[6] != 1 || lamp[0].Pos[5] != 0 {
		t.Fatalf("obj 缩放或 z 翻转错 %v", lamp[0].Pos)
	}
}

func TestLoaderMissingXML(t *testing.T) {
	if _, err := NewLoader(memSrc{}); err == nil {
		t.Fatal("缺 xml 应报错")
	}
}

func TestNameRules(t *testing.T) {
	tpls := map[string]*Tpl{"flowergrow": {}, "sapling": {}, "lamp": {}}
	cases := []struct {
		d    Def
		want string
	}{
		{Def{ID: 1, Type: "lamp", Tex2: "lamp"}, "lamp"},
		{Def{ID: 1, Type: "lamp", Tex2: "nope"}, ""},
		{Def{ID: 1, Type: "sapling", Tex2: ""}, "sapling"},
		{Def{ID: 1, Type: "air"}, ""},
	}
	for _, c := range cases {
		if got := Name(c.d, tpls); got != c.want {
			t.Errorf("%+v got %q want %q", c.d, got, c.want)
		}
	}
}

func TestNameByID(t *testing.T) {
	tpls := map[string]*Tpl{"wheat": {}, "rice": {}, "flowergrow": {}, "torch": {}, "crystal_torch": {}}
	cases := []struct {
		d    Def
		want string
	}{
		{Def{ID: 1494, Type: "homelandplant", Tex1: "agave"}, "flowergrow"},
		{Def{ID: 1464, Type: "homelandplant"}, "rice"},
		{Def{ID: 1400, Type: "homelandplant"}, "wheat"},
		{Def{ID: 182, Type: "torch", Tex2: "crystal_torch"}, "crystal_torch"},
		{Def{ID: 50, Type: "torch", Tex2: "crystal_torch"}, "torch"},
	}
	for _, c := range cases {
		if got := Name(c.d, tpls); got != c.want {
			t.Errorf("%+v got %q want %q", c.d, got, c.want)
		}
	}
}

func TestEvalChain(t *testing.T) {
	tpls := map[string]*Tpl{"a": {}, "b": {}}
	if got := eval("@1|@2", Def{Tex1: "x", Tex2: "b"}, tpls); got != "b" {
		t.Fatalf("got %q", got)
	}
	if got := eval("@1|@2", Def{Tex1: "a", Tex2: "b"}, tpls); got != "a" {
		t.Fatalf("got %q", got)
	}
	if got := eval("@2|lit", Def{}, tpls); got != "lit" {
		t.Fatalf("got %q", got)
	}
	if r := parseRules("Foo#12 bar\nbad line here\n"); r["foo#12"] != "bar" || len(r) != 1 {
		t.Fatalf("%v", r)
	}
}
