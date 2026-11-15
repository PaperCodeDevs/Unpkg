package decomp

import (
	"strings"

	"github.com/PaperCodeDevs/Unpkg/lua/noise"
	"github.com/PaperCodeDevs/Unpkg/lua/scan"
	"github.com/PaperCodeDevs/Unpkg/op"
)

func (c *gen) tryAndOr(pc, to int) int {
	code := c.opAt(pc)
	if code != op.OpISTC && code != op.OpISFC {
		return -1
	}
	if !noise.CmpOK(c.p, c.p.Ins[pc], code) {
		return -1
	}
	nins := len(c.p.Ins)
	if pc+1 >= nins || c.opAt(pc+1) != op.OpJMP {
		return -1
	}
	tgt := c.dest(pc + 1)
	if tgt <= pc+2 || tgt > nins {
		return -1
	}
	slot := int(c.p.Ins[pc].A)
	if !scan.WritesSlot(c.d.Version, c.p, pc+2, tgt, slot) {
		return -1
	}
	left := c.get(int(c.p.Ins[pc].D))
	c.set(slot, left)
	c.bodyAssign(pc+2, tgt)
	rhs := c.get(slot)
	join := " or "
	if code == op.OpISFC {
		join = " and "
	}
	expr := left + join + rhs
	c.store(slot, pc, expr)
	c.mark(pc, tgt)
	return tgt - 1
}

func (c *gen) bodyAssign(from, to int) {
	if c.skip == nil {
		c.skip = map[int]bool{}
	}
	nins := len(c.p.Ins)
	if to > nins {
		to = nins
	}
	for pc := from; pc < to; pc++ {
		if c.skip[pc] || pc >= nins {
			continue
		}
		if noise.Skip(c.d, c.p, c.p.Ins[pc], pc) {
			continue
		}
		if n := c.tryAndOr(pc, to); n >= 0 {
			pc = n
			continue
		}
		in := c.p.Ins[pc]
		c.stmt(in, c.code(in), pc)
	}
}

func (c *gen) tryUclo(pc int) int {
	if c.opAt(pc) != op.OpUCLO {
		return -1
	}
	dest := c.dest(pc)
	n := len(c.p.Ins)
	if dest <= pc+1 || dest >= n {
		return -1
	}
	in := c.p.Ins[dest]
	code := c.code(in)
	if code == op.OpISNES && op.MagicRet(in.A, in.D) {
		c.line("return")
		return pc
	}
	switch code {
	case op.OpRET, op.OpRETM, op.OpRET0, op.OpRET1:
		c.ret(in, code)
		return pc
	}
	return -1
}

func (c *gen) capture(from, to int) string {
	var b strings.Builder
	old := c.out
	c.out = &b
	c.body(from, to)
	c.out = old
	return b.String()
}
