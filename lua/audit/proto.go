package audit

import (
	"github.com/PaperCodeDevs/Unpkg/lua/noise"
	"github.com/PaperCodeDevs/Unpkg/lua/scan"
	"github.com/PaperCodeDevs/Unpkg/op"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

func protoHasLoop(d *parse.Dump, p *parse.Proto) bool {
	n := len(p.Ins)
	for pc, in := range p.Ins {
		if noise.Skip(d, p, in, pc) {
			continue
		}
		if !scan.IsLoop(op.Norm(d.Version, in.Op)) {
			continue
		}
		after := pc + 1 + in.J()
		if after <= pc+2 || after > n {
			continue
		}
		if loopBack(p, d.Version, pc, after) {
			return true
		}
		lim := pc
		if lim > 64 {
			lim = pc - 64
		} else {
			lim = 0
		}
		for h := lim; h <= pc; h++ {
			if loopBack(p, d.Version, h, after) && loopBackTo(p, d.Version, pc, after, h) {
				return true
			}
		}
	}
	return false
}

func loopBack(p *parse.Proto, ver byte, header, after int) bool {
	return loopBackTo(p, ver, header, after, header)
}

func loopBackTo(p *parse.Proto, ver byte, l, after, header int) bool {
	if l+1 >= after || after > len(p.Ins) {
		return false
	}
	for i := after - 1; i > l; i-- {
		if op.Norm(ver, p.Ins[i].Op) != op.OpJMP {
			continue
		}
		d := i + 1 + p.Ins[i].J()
		if d >= header && d <= l {
			return true
		}
	}
	return false
}

func protoHasLogic(d *parse.Dump, p *parse.Proto) bool {
	n := len(p.Ins)
	for pc := 0; pc+1 < n; pc++ {
		if scan.LogicJump(d, p, pc) {
			return true
		}
	}
	return false
}
