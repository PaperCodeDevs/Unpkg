package decomp

import (
	"github.com/PaperCodeDevs/Unpkg/lua/ident"
	"github.com/PaperCodeDevs/Unpkg/lua/noise"
	"github.com/PaperCodeDevs/Unpkg/op"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

func (c *gen) body(from, to int) {
	if c.skip == nil {
		c.skip = map[int]bool{}
	}
	nins := len(c.p.Ins)
	if from < 0 {
		from = 0
	}
	if to > nins {
		to = nins
	}
	for pc := from; pc < to; pc++ {
		if c.skip[pc] {
			continue
		}
		if pc >= nins {
			return
		}
		if noise.Skip(c.d, c.p, c.p.Ins[pc], pc) {
			continue
		}
		if n := c.tryWhile(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryLoop(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryForIn(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryAndOr(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryIf(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryForNum(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryNamedFn(pc, to); n >= 0 {
			pc = n
			continue
		}
		if n := c.tryUclo(pc); n >= 0 {
			pc = n
			continue
		}
		in := c.p.Ins[pc]
		c.stmt(in, c.code(in), pc)
	}
}

func (c *gen) opAt(pc int) byte {
	if pc < 0 || pc >= len(c.p.Ins) {
		return 255
	}
	return c.code(c.p.Ins[pc])
}

func (c *gen) dest(pc int) int {
	if pc < 0 || pc >= len(c.p.Ins) {
		return pc
	}
	return pc + 1 + c.p.Ins[pc].J()
}

func (c *gen) mark(from, to int) {
	if to > len(c.p.Ins) {
		to = len(c.p.Ins)
	}
	for i := from; i < to; i++ {
		c.skip[i] = true
	}
}

func (c *gen) tryNamedFn(pc, to int) int {
	if c.opAt(pc) != op.OpFNEW {
		return -1
	}
	in := c.p.Ins[pc]
	ch := c.p.FNew(in.D, in.C)
	if ch == nil {
		return -1
	}
	a := int(in.A)
	nxt := pc + 1
	for nxt < to && c.opAt(nxt) == op.OpUCLO {
		nxt++
	}
	if nxt >= to || c.skip[nxt] || noise.Skip(c.d, c.p, c.p.Ins[nxt], nxt) {
		return -1
	}
	n := c.p.Ins[nxt]
	title := ""
	switch c.code(n) {
	case op.OpGSET:
		if int(n.A) != a {
			return -1
		}
		s := c.p.Str(c.p.GCKey(n.D, n.C))
		if !ident.Valid(s) {
			return -1
		}
		title = s
	case op.OpTSETS:
		if int(n.A) != a {
			return -1
		}
		field, ok := c.p.StrOK(uint16(n.C))
		if !ok || !ident.Valid(field) {
			return -1
		}
		obj := c.get(int(n.B))
		if !ident.Path(obj) {
			return -1
		}
		title = obj + "." + field
	default:
		return -1
	}
	if c.used == nil {
		c.used = map[*parse.Proto]bool{}
	}
	c.used[ch] = true
	emitFn(c.out, c.d, ch, c.indent, false, title, false)
	c.set(a, title)
	c.skip[pc] = true
	c.skip[nxt] = true
	return nxt
}

func (c *gen) skipNoise(pc, lim int) int {
	for pc < lim && pc < len(c.p.Ins) {
		if c.opAt(pc) == op.OpUCLO {
			pc++
			continue
		}
		return pc
	}
	return pc
}
