package replay

import (
	"image"

	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
)

type Background func(bounds image.Rectangle, replay fetch.Replay) image.Image

func CardsToImage(replay fetch.Replay, cards replay.Cards, background Background, printer func(string) string) (image.Image, error) {
	segments, err := generateCards(replay, cards, printer)
	if err != nil {
		return nil, err
	}
	bounds, err := segments.ContentBounds()
	if err != nil {
		return nil, err
	}
	return segments.Render(background(bounds, replay))
}
