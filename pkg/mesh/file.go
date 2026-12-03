package mesh

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseMeshFile(name string, raw []byte) (*BlockMesh, error) {
	low := strings.ToLower(name)
	if strings.HasSuffix(low, ".obj") {
		return ParseObjMesh(raw)
	}
	if strings.HasSuffix(low, ".blockmesh") {
		return ParseBlockMesh(raw)
	}
	return nil, fmt.Errorf("mesh kind")
}

func redirectFile(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s[0] != '{' {
		return ""
	}
	var obj struct {
		File string `json:"file"`
	}
	if json.Unmarshal(raw, &obj) != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(obj.File)), "blocks/")
}
