package logic

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/encoding"
)

func UserContentToImage(content models.UserContent) (image.Image, error) {
	if content.Value == nil {
		return nil, errors.New("value is empty")
	}
	if img, _, err := image.Decode(bytes.NewReader(content.Value)); err == nil {
		return img, nil // an image file as it was uploaded
	}
	var img image.NRGBA
	err := encoding.DecodeGob([]byte(content.Value), &img)
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func ImageToUserContentValue(img image.Image) ([]byte, error) {
	if img == nil {
		return nil, errors.New("image is nil")
	}
	encoded, err := encoding.EncodeGob(img)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}
