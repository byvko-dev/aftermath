package themes

import (
	"image"
	"image/color"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBrandedOverlay(t *testing.T) {
	palette := slices.Clone(defaultLogoColors)
	background := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	want := brandedOverlay(background, nil, "7", 0.5)

	var group sync.WaitGroup
	for i := range 8 {
		group.Go(func() {
			brandedOverlay(background, []color.Color{color.NRGBA{uint8(i), 1, 2, 255}}, "7", 1)
			assert.Equal(t, want, brandedOverlay(background, nil, "7", 0.5))
		})
	}
	group.Wait()
	require.Equal(t, palette, defaultLogoColors)
}
