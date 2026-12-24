package render

import (
	"image"

	"github.com/fogleman/gg"
	"github.com/nao1215/imaging"
)

var DefaultBackgroundBlur float64 = 5
var GlassEffectBackgroundBlur float64 = DefaultBackgroundBlur * 5

func BlurWithMask(content image.Image, mask *image.Alpha, blur, maskBlur float64) (image.Image, error) {
	ctx := gg.NewContext(content.Bounds().Dx(), content.Bounds().Dy())
	err := ctx.SetMask(mask)
	if err != nil {
		return nil, err
	}
	ctx.DrawImage(imaging.Blur(content, maskBlur), 0, 0)

	content = imaging.Blur(content, blur)
	content = imaging.OverlayCenter(content, ctx.Image(), 1) // paste masked content on top of content
	return content, nil
}
