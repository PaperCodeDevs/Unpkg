package core

import (
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/cube"
)

func (r *Reader) CubeFaces(tex1, tex2 string) [6]string {
	return r.CubeFacesTyped(tex1, tex2, "")
}

func (r *Reader) CubeFacesTyped(tex1, tex2, typ string) [6]string {
	var z [6]string
	if r == nil || r.bases == nil {
		return z
	}
	return cube.Faces(r.bases, tex1, tex2, typ)
}

func (r *Reader) HasBlockTex(stem string) bool {
	if r == nil || r.bases == nil {
		return false
	}
	_, ok := r.bases[strings.ToLower(strings.TrimSpace(stem))]
	return ok
}

func (r *Reader) TintFace(stem string, color uint32) string {
	if stem == "" {
		return stem
	}
	tinted := cube.TintKey(stem, color)
	if r.HasBlockTex(tinted) {
		return tinted
	}
	return stem
}

func (r *Reader) CubeFacesRuntime(tex1, tex2, typ string, grassColor uint32) [6]string {
	faces := r.CubeFacesTyped(tex1, tex2, typ)
	if grassColor == 0 {
		return faces
	}
	for i := range faces {
		faces[i] = r.TintFace(faces[i], grassColor)
	}
	return faces
}
