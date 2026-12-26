package render

import (
	"image/color"

	"github.com/pkg/errors"

	"github.com/cufee/aftermath/internal/render/assets"
)

var DiscordBackgroundColor = color.NRGBA{49, 51, 56, 255}

var (
	TextPrimary   = color.NRGBA{255, 255, 255, 255}
	TextSecondary = color.NRGBA{204, 204, 204, 255}
	TextAlt       = color.NRGBA{150, 150, 150, 255}

	DefaultCardColor        = color.NRGBA{10, 10, 10, 150}
	DefaultCardColorNoAlpha = color.NRGBA{10, 10, 10, 255}
	ClanTagBackgroundColor  = color.NRGBA{10, 10, 10, 100}

	ColorAftermathRed    = color.NRGBA{255, 0, 120, 255}
	ColorAftermathBlue   = color.NRGBA{72, 167, 250, 255}
	ColorAftermathYellow = color.NRGBA{255, 223, 0, 255}

	BorderRadiusXL = 30.0
	BorderRadiusLG = 25.0
	BorderRadiusMD = 20.0
	BorderRadiusSM = 15.0
	BorderRadiusXS = 10.0
)

var defaultFont []byte
var fonts = make(map[float64]*Font)

func Font2XL() *Font {
	return getFont(36)
}
func FontXL() *Font {
	return getFont(32)
}
func FontLarge() *Font {
	return getFont(24)
}
func FontMedium() *Font {
	return getFont(18)
}
func FontSmall() *Font {
	return getFont(14)
}

func getFont(size float64) *Font {
	if fonts[size] == nil {
		fonts[size] = NewFont(defaultFont, size)
	}
	return fonts[size]
}

func InitLoadedAssets() error {
	fontData, ok := assets.GetLoadedFontFace("default")
	if !ok {
		return errors.New("default font not found")
	}
	defaultFont = fontData

	// cache all fonts
	Font2XL()
	FontXL()
	FontLarge()
	FontMedium()
	FontSmall()

	return nil
}
