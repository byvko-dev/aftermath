package images

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"

	"github.com/cufee/aftermath/internal/log"
	"github.com/pkg/errors"
)

var ErrInvalidImage = errors.New("invalid image")
var ErrUnsupportedImageFormat = errors.New("unsupported image format")

var remoteImageClient = http.DefaultClient

// SafeLoadFromURL returns a JPEG or PNG file.
func SafeLoadFromURL(ctx context.Context, url *url.URL, maxSize int64) ([]byte, error) {
	req, err := http.NewRequest("GET", url.String(), nil)
	if err != nil {
		return nil, ErrInvalidImage
	}
	req = req.WithContext(ctx)

	res, err := remoteImageClient.Do(req)
	if err != nil {
		if os.IsTimeout(err) {
			return nil, errors.Wrap(ErrInvalidImage, "request failed")
		}
		return nil, err
	}
	defer res.Body.Close()

	contentLengthStr := res.Header.Get("Content-Length")
	if contentLengthStr == "" {
		log.Warn().Msg("Content-Length header is missing on remote file")
		return nil, errors.Wrap(ErrInvalidImage, "missing headers")
	}
	contentLength, err := strconv.ParseInt(contentLengthStr, 10, 64)
	if err != nil {
		return nil, err
	}
	if contentLength > maxSize {
		return nil, errors.Wrap(ErrInvalidImage, "image too large")
	}

	file, err := io.ReadAll(io.LimitReader(res.Body, maxSize))
	if err != nil {
		return nil, err
	}
	if err := Check(file); err != nil {
		return nil, err
	}
	return file, nil
}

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
