package images

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"slices"

	"github.com/pkg/errors"
)

var ErrInvalidImage = errors.New("invalid image")
var ErrUnsupportedImageFormat = errors.New("unsupported image format")

// Check returns ErrUnsupportedImageFormat or ErrInvalidImage for anything but a JPEG or PNG image of a reasonable size.
func Check(file []byte) error {
	const maxPixels = 50_000_000 // a small file can still take gigabytes of memory to decode

	config, format, err := image.DecodeConfig(bytes.NewReader(file))
	if errors.Is(err, image.ErrFormat) {
		return ErrUnsupportedImageFormat
	}
	if err != nil {
		return errors.Wrap(ErrInvalidImage, err.Error())
	}
	if !slices.Contains([]string{"jpeg", "png"}, format) {
		return ErrUnsupportedImageFormat
	}
	if config.Width*config.Height > maxPixels {
		return errors.Wrap(ErrInvalidImage, "too many pixels")
	}
	return nil
}
