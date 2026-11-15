package scan

import "github.com/PaperCodeDevs/Unpkg/op"

func IsLoop(code byte) bool {
	return code == op.OpLOOP
}

func IsIterL(code byte) bool {
	return code == op.OpITERL || code == op.OpIITERL || code == op.OpJITERL
}

func IsIter(code byte) bool {
	return code == op.OpITERC || code == op.OpITERN
}
