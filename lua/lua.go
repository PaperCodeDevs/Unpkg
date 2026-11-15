package lua

import (
	"github.com/PaperCodeDevs/Unpkg/lua/audit"
	"github.com/PaperCodeDevs/Unpkg/lua/decomp"
	"github.com/PaperCodeDevs/Unpkg/lua/disasm"
	"github.com/PaperCodeDevs/Unpkg/parse"
)

type Cover = audit.Cover

func Decompile(raw []byte) ([]byte, error) {
	return decomp.Decompile(raw)
}

func Source(d *parse.Dump) string {
	return decomp.Source(d)
}

func List(d *parse.Dump) string {
	return disasm.List(d)
}

func Audit(d *parse.Dump, src string) Cover {
	return audit.Audit(d, src)
}
