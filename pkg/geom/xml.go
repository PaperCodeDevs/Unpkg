package geom

import (
	"bytes"
	"encoding/xml"
	"strconv"
	"strings"
)

type Part struct {
	Name  string
	File  string
	Model string
	Index int
	Quads [][4][5]float32
}

type Tpl struct {
	Name      string
	Model     string
	BlockMesh bool
	Normal    int
	Parts     []Part
}

type xnode struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Nodes   []xnode    `xml:",any"`
}

func (n xnode) attr(k string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name.Local == k {
			return strings.TrimSpace(a.Value), true
		}
	}
	return "", false
}

func (n xnode) attrInt(k string, def int) int {
	s, ok := n.attr(k)
	if !ok {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

// BlockMaterialMgr::loadGeomFile / BlockGeomTemplate::loadFromXML
func ParseXML(raw []byte) map[string]*Tpl {
	raw = bytes.ReplaceAll(raw, []byte("blockmesh = \""), []byte("blockmesh=\""))
	var root xnode
	if err := xml.Unmarshal(raw, &root); err != nil {
		return nil
	}
	out := map[string]*Tpl{}
	for _, n := range root.Nodes {
		t := &Tpl{Name: n.XMLName.Local, Normal: n.attrInt("normalmode", -1)}
		t.Model, _ = n.attr("modelfile")
		t.BlockMesh = n.attrInt("blockmesh", 0) != 0
		for _, c := range n.Nodes {
			if file, ok := c.attr("modelfile"); ok && t.Model == "" && !t.BlockMesh {
				for _, g := range c.Nodes {
					t.Parts = append(t.Parts, Part{Name: g.XMLName.Local, Model: file, Index: g.attrInt("index", 0)})
				}
				continue
			}
			p := Part{Name: c.XMLName.Local, Index: c.attrInt("index", 0)}
			p.File, _ = c.attr("file")
			p.Quads = quads(c)
			t.Parts = append(t.Parts, p)
		}
		if _, dup := out[t.Name]; !dup {
			out[t.Name] = t
		}
	}
	return out
}

func quads(c xnode) [][4][5]float32 {
	var out [][4][5]float32
	for _, q := range c.Nodes {
		if q.XMLName.Local != "quad" {
			continue
		}
		var quad [4][5]float32
		k := 0
		for _, v := range q.Nodes {
			if v.XMLName.Local != "vert" || k >= 4 {
				continue
			}
			for i, a := range []string{"x", "y", "z", "u", "v"} {
				s, _ := v.attr(a)
				quad[k][i] = num(s)
			}
			k++
		}
		if k == 4 {
			out = append(out, quad)
		}
	}
	return out
}

func num(s string) float32 {
	f, _ := strconv.ParseFloat(s, 32)
	return float32(f)
}
