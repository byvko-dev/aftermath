package themes

import (
	"bytes"
	"image"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/nao1215/imaging"
)

// Background shows an image of the user, there is nothing to draw without one.
var Background = Theme{ID: models.BackgroundThemeID, Custom: background{}}

type background struct{}

func (background) Settings() []Setting { return []Setting{backgroundImage{}} }

func (background) Customize(values Values) (Theme, error) {
	value, ok := values[backgroundImage{}.Key()]
	if !ok {
		return Theme{}, ErrIncomplete
	}
	img, err := logic.UserContentToImage(models.UserContent{Value: value})
	if err != nil {
		return Theme{}, err
	}

	theme := Background
	theme.Renderer = render.Cards{
		Style: classicStyle,
		Blur:  5,
		Background: func(size image.Point, _ fetch.AccountStatsOverPeriod) []image.Image {
			return []image.Image{imaging.Fill(img, size.X, size.Y, imaging.Center, imaging.Lanczos)}
		},
	}
	theme.replay = func(image.Rectangle, fetch.Replay) image.Image { return img }
	return theme, nil
}

type backgroundImage struct{}

func (backgroundImage) Key() models.UserContentType { return models.UserContentTypePersonalBackground }

// Prepare keeps little of the image, it is only shown blurred.
func (backgroundImage) Prepare(file []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	return logic.ImageToUserContentValue(imaging.Fill(img, 300, 300, imaging.Center, imaging.Linear))
}
