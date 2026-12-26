package remote

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/text/language"
	"google.golang.org/protobuf/proto"

	"github.com/cufee/aftermath/internal/stats/render"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	"github.com/cufee/aftermath/proto/aftermath/render/v1/renderv1connect"
)

const (
	renderTimeout   = 5 * time.Second
	fallbackReserve = 2 * time.Second
	maxImageBytes   = 10 << 20 // Discord's attachment limit
)

type Renderer struct {
	client  renderv1connect.RenderServiceClient
	options *renderv1.Options
}

func New(url string, options *renderv1.Options) *Renderer {
	client := renderv1connect.NewRenderServiceClient(HTTPClient(), url,
		connect.WithGRPC(), connect.WithReadMaxBytes(maxImageBytes))
	return &Renderer{client, options}
}

// HTTPClient speaks HTTP/2 without TLS, as gRPC inside the cluster does.
func HTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetHTTP2(true)
	transport.Protocols.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: transport}
}

// WithOptions uses the same connection.
func (r *Renderer) WithOptions(options *renderv1.Options) *Renderer {
	return &Renderer{r.client, options}
}

func (r *Renderer) Period(ctx context.Context, data render.Period) (render.Image, error) {
	request, err := careerRequest(data)
	if err != nil {
		return render.Image{}, err
	}
	request.Options = r.localized(data.Options.Locale)

	ctx, cancel := withTimeout(ctx)
	defer cancel()
	response, err := r.client.Career(ctx, request)
	if err != nil {
		return render.Image{}, err
	}
	return decodeImage(response.GetImage())
}

func (r *Renderer) Session(ctx context.Context, data render.Session) (render.Image, error) {
	request, err := sessionRequest(data)
	if err != nil {
		return render.Image{}, err
	}
	request.Options = r.localized(data.Options.Locale)

	ctx, cancel := withTimeout(ctx)
	defer cancel()
	response, err := r.client.Session(ctx, request)
	if err != nil {
		return render.Image{}, err
	}
	return decodeImage(response.GetImage())
}

func (r *Renderer) localized(locale language.Tag) *renderv1.Options {
	options := proto.CloneOf(r.options)
	options.Locale = locale.String()
	return options
}

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	limit := time.Now().Add(renderTimeout)
	if deadline, ok := ctx.Deadline(); ok && deadline.Add(-fallbackReserve).Before(limit) {
		limit = deadline.Add(-fallbackReserve)
	}
	return context.WithDeadline(ctx, limit)
}

func decodeImage(image *renderv1.Image) (render.Image, error) {
	ext, ok := strings.CutPrefix(image.GetMediaType(), "image/")
	if !ok || len(image.GetData()) == 0 {
		return render.Image{}, fmt.Errorf("unexpected remote render response: %d bytes of %q", len(image.GetData()), image.GetMediaType())
	}
	return render.Image{Data: image.GetData(), Ext: ext}, nil
}
