package decomp

import (
	"strconv"

	"github.com/PaperCodeDevs/Unpkg/lua/lit"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

func (c *gen) dup(d uint16, cc byte) string {
	k, ok := c.p.GC(c.p.GCKey(d, cc))
	if !ok || k.Tab == nil {
		return "{}"
	}
	return lit.Tab(k.Tab)
}

func (c *gen) tsetm(in parse.Ins) {
	tab := c.get(int(in.A) - 1)
	start := 1
	if k, ok := c.p.Num(in.D); ok {
		if k.IsInt {
			start = int(k.I) + 1
		} else {
			start = int(k.Float64()) + 1
		}
	}
	for i := 0; i < 32; i++ {
		slot := int(in.A) + i
		if slot >= len(c.slot) {
			break
		}
		val := c.get(slot)
		if i > 0 && val == "s"+strconv.Itoa(slot) {
			break
		}
		c.line("%s[%d] = %s", tab, start+i, val)
	}
}
