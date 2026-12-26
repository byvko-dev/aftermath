package images

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	encode := func(width, height int, encode func(*bytes.Buffer, image.Image) error) []byte {
		var file bytes.Buffer
		require.NoError(t, encode(&file, image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.Black})))
		return file.Bytes()
	}
	asPNG := func(b *bytes.Buffer, img image.Image) error { return png.Encode(b, img) }
	asJPEG := func(b *bytes.Buffer, img image.Image) error { return jpeg.Encode(b, img, nil) }
	asGIF := func(b *bytes.Buffer, img image.Image) error { return gif.Encode(b, img, nil) }

	require.NoError(t, Check(encode(8, 8, asPNG)))
	require.NoError(t, Check(encode(8, 8, asJPEG)))
	require.ErrorIs(t, Check(encode(8, 8, asGIF)), ErrUnsupportedImageFormat)
	require.ErrorIs(t, Check([]byte("text")), ErrUnsupportedImageFormat)
	require.ErrorIs(t, Check(encode(8, 8, asPNG)[:20]), ErrInvalidImage)
	require.ErrorIs(t, Check(encode(10_000, 10_000, asPNG)), ErrInvalidImage)
}
