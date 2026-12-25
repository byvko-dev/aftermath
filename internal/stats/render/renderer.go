package render

import (
	"bytes"
	"context"
	"image"
	"image/png"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
)

// Renderer draws career and session images.
type Renderer interface {
	Period(ctx context.Context, data Period) (Image, error)
	Session(ctx context.Context, data Session) (Image, error)
}

type Period struct {
	Stats    fetch.AccountStatsOverPeriod
	Cards    period.Cards
	Glossary map[string]models.Vehicle
	Options  common.Options
}

type Session struct {
	Stats    fetch.AccountStatsOverPeriod
	Career   fetch.AccountStatsOverPeriod
	Cards    session.Cards
	Glossary map[string]models.Vehicle
	Options  common.Options
}

// Image is an encoded image, Ext is the file extension without a dot
type Image struct {
	Data []byte
	Ext  string
}

func EncodePNG(img image.Image) (Image, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return Image{}, err
	}
	return Image{Data: buf.Bytes(), Ext: "png"}, nil
}
