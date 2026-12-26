package router

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/tests"
	"github.com/stretchr/testify/require"
)

type fallbackCore struct{ core.Client }

func (fallbackCore) Database() database.Client { return tests.StaticTestingDatabase() }

type roundTripper func(*http.Request) (*http.Response, error)

func (fn roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestFallbackMessageHidesPrivateReplies(t *testing.T) {
	var posted string
	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	http.DefaultTransport = roundTripper(func(r *http.Request) (*http.Response, error) {
		status, body := http.StatusOK, `{"id":"1"}`
		if strings.Contains(r.URL.Path, "/webhooks/") {
			status, body = http.StatusNotFound, `{"code":10015}`
		}
		if strings.HasSuffix(r.URL.Path, "/channels/channel/messages") {
			data, _ := io.ReadAll(r.Body)
			posted = string(data)
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	client, err := rest.NewClient("token")
	require.NoError(t, err)

	for _, private := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			ctx := &routeContext{Context: context.Background(), core: fallbackCore{}, rest: client, ephemeral: private, localize: func(s string) string { return s },
				interaction: discordgo.Interaction{Type: discordgo.InteractionApplicationCommand, ChannelID: "channel"}}
			require.NoError(t, ctx.Reply().File([]byte("image-bytes"), "image.png").Send("reply text"))
		})
		require.Contains(t, posted, "discord_error_invalid_interaction_fmt")
		require.Equal(t, !private, strings.Contains(posted, "reply text"))
		require.Equal(t, !private, strings.Contains(posted, "image-bytes"))
	}
}
