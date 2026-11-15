package crn

import (
	"fmt"
	"image"

	"github.com/PaperCodeDevs/Unpkg/crn/bc7"
)

func DecodeBC7(blocks []byte, w, h int) (*image.NRGBA, error) {
	if !bcSideOK(w, h) {
		return nil, fmt.Errorf("bc7 size")
	}
	return bc7.Decode(blocks, w, h)
}
