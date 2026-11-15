package scan

import (
	"github.com/PaperCodeDevs/Unpkg/lua/compare"
	"github.com/PaperCodeDevs/Unpkg/lua/noise"
	"github.com/PaperCodeDevs/Unpkg/op"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

func WritesSlot(ver byte, p *parse.Proto, from, to, slot int) bool {
	wrote := false
	n := len(p.Ins)
	if to > n {
		to = n
	}
	for pc := from; pc < to; pc++ {
		code := op.Norm(ver, p.Ins[pc].Op)
		if compare.Is(code) && pc+1 < to && op.Norm(ver, p.Ins[pc+1].Op) == op.OpJMP {
			if code != op.OpISTC && code != op.OpISFC {
				return false
			}
			tgt := pc + 2 + p.Ins[pc+1].J()
			if tgt <= pc+2 || tgt > to {
				return false
			}
			if int(p.Ins[pc].A) == slot {
				wrote = true
			}
			if WritesSlot(ver, p, pc+2, tgt, slot) {
				wrote = true
			}
			pc = tgt - 1
			continue
		}
		if IsLoop(code) || IsIter(code) || IsIterL(code) || code == op.OpJMP {
			return false
		}
		if slotWrite(p.Ins[pc], code, slot) {
			wrote = true
		}
	}
	return wrote
}

func slotWrite(in parse.Ins, code byte, slot int) bool {
	a := int(in.A)
	switch code {
	case op.OpMOV, op.OpNOT, op.OpUNM, op.OpLEN, op.OpBNOT,
		op.OpKSTR, op.OpKSHORT, op.OpKNUM, op.OpKPRI, op.OpUGET, op.OpGGET,
		op.OpTGETV, op.OpTGETS, op.OpTGETB, op.OpTGETR,
		op.OpFNEW, op.OpTNEW, op.OpTDUP, op.OpCAT, op.OpVARG,
		op.OpADDVV, op.OpSUBVV, op.OpMULVV, op.OpDIVVV, op.OpMODVV, op.OpPOW,
		op.OpADDVN, op.OpSUBVN, op.OpMULVN, op.OpDIVVN, op.OpMODVN,
		op.OpADDNV, op.OpSUBNV, op.OpMULNV, op.OpDIVNV, op.OpMODNV,
		op.OpBAND, op.OpBOR, op.OpBXOR, op.OpBSHL, op.OpBSHR, op.OpBSAR,
		op.OpISTC, op.OpISFC:
		return a == slot
	case op.OpKNIL:
		return slot >= a && slot <= int(in.D)
	case op.OpCALL, op.OpCALLM:
		return a == slot && int(in.B) != 1
	}
	return false
}

func LogicJump(d *parse.Dump, p *parse.Proto, pc int) bool {
	n := len(p.Ins)
	if d == nil || p == nil || pc+1 >= n {
		return false
	}
	if noise.Skip(d, p, p.Ins[pc], pc) {
		return false
	}
	code := op.Norm(d.Version, p.Ins[pc].Op)
	if code != op.OpISTC && code != op.OpISFC {
		return false
	}
	if op.Norm(d.Version, p.Ins[pc+1].Op) != op.OpJMP {
		return false
	}
	tgt := pc + 2 + p.Ins[pc+1].J()
	if tgt <= pc+2 || tgt > n {
		return false
	}
	return WritesSlot(d.Version, p, pc+2, tgt, int(p.Ins[pc].A))
}
