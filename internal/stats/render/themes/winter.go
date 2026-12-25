package themes

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"time"

	"connectrpc.com/connect"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/render/remote"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	winterv1 "github.com/cufee/aftermath/proto/aftermath/render/winter/v1"
	"github.com/cufee/aftermath/proto/aftermath/render/winter/v1/winterv1connect"
)

// Winter is drawn by the remote renderer, with the tank and the camo of the user.
func Winter(rendererURL string) Theme {
	return winter{
		renderer: remote.New(rendererURL, nil),
		client:   winterv1connect.NewWinterServiceClient(remote.HTTPClient(), rendererURL, connect.WithGRPC()),
	}.theme(&winterv1.Theme{})
}

type winter struct {
	renderer *remote.Renderer
	client   winterv1connect.WinterServiceClient
}

func (w winter) theme(options *winterv1.Theme) Theme {
	return Theme{
		ID:        "winter",
		ProductID: products.WinterTheme,
		Renderer:  w.renderer.WithOptions(&renderv1.Options{Theme: &renderv1.Options_Winter{Winter: options}}),
		Custom:    w,
	}
}

func (w winter) Settings() []Setting {
	return []Setting{winterTank{w.client}, winterCamo{}}
}

func (w winter) Customize(values Values) (Theme, error) {
	options := &winterv1.Theme{CamoImage: values[winterCamo{}.Key()]}
	if tank, ok := values[winterTank{}.Key()]; ok {
		options.TankId = new(string(tank))
	}
	return w.theme(options), nil
}

type winterTank struct {
	client winterv1connect.WinterServiceClient
}

func (winterTank) Key() models.UserContentType { return models.UserContentTypeWinterTank }

func (t winterTank) Choices(ctx context.Context) ([]Choice, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	response, err := t.client.ListTanks(ctx, &winterv1.ListTanksRequest{})
	if err != nil {
		return nil, err
	}
	var choices []Choice
	for _, tank := range response.GetTanks() {
		choices = append(choices, Choice{Value: tank.GetId(), Name: logic.IntToRoman(int(tank.GetTier())) + " " + tank.GetName()})
	}
	return choices, nil
}

type winterCamo struct{}

func (winterCamo) Key() models.UserContentType { return models.UserContentTypeWinterCamo }

// Prepare keeps the file as it is, the renderer reads it.
func (winterCamo) Prepare(file []byte) ([]byte, error) {
	const limit = 4096 // of the renderer
	config, _, err := image.DecodeConfig(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if config.Width > limit || config.Height > limit {
		return nil, fmt.Errorf("camo is %dx%d, larger than %d", config.Width, config.Height, limit)
	}
	_, _, err = image.Decode(bytes.NewReader(file))
	return file, err
}
