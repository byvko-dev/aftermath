package common

import (
	"image"
	"image/color"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrandedOverlay(t *testing.T) {
	palette := slices.Clone(DefaultLogoColorOptions)
	background := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	want := AddDefaultBrandedOverlay(background, nil, 7, 0.5)

	var group sync.WaitGroup
	for i := range 8 {
		group.Go(func() {
			AddDefaultBrandedOverlay(background, []color.Color{color.NRGBA{uint8(i), 1, 2, 255}}, 7, 1)
			require.Equal(t, want, AddDefaultBrandedOverlay(background, nil, 7, 0.5))
		})
	}
	group.Wait()
	require.Equal(t, palette, DefaultLogoColorOptions)
}
