package realtime

import (
	"fmt"
	"net/http"
	"time"

	"github.com/cufee/aftermath/cmd/frontend/handler"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/gorilla/websocket"
)

var widgetWsMaxMessageSize int64 = 512
var widgetWsPongWait = time.Second * 60
var widgetWsPingPeriod = (widgetWsPongWait * 9) / 10

var WidgetSettings handler.WebSocket = func(ctx *handler.Context) (*websocket.Upgrader, func(conn *websocket.Conn) error, error) {
	widgetId := ctx.Path("widgetId")
	if widgetId == "" {
		ctx.SetStatus(http.StatusBadRequest)
		return nil, nil, nil
	}

	settings, err := ctx.Database().GetWidgetSettings(ctx.Context, widgetId)
	if err != nil {
		ctx.SetStatus(http.StatusNotFound)
		return nil, nil, nil
	}

	topicID := fmt.Sprintf("widget-settings-%s", settings.ID)

	return defaultUpgrader, func(conn *websocket.Conn) error {
		listenCh, closeListener := ctx.PubSub().Listen(topicID)
		// Check for saves between rendering the page and subscribing to notifications.
		latest, err := ctx.Database().GetWidgetSettings(ctx.Context, settings.ID)
		if err != nil {
			closeListener()
			return conn.Close()
		}
		data := map[string]any{"widgetId": settings.ID, "version": models.TimeToString(latest.UpdatedAt)}
		err = conn.WriteJSON(data)
		if err != nil {
			closeListener()
			defer conn.Close()
			return conn.WriteMessage(websocket.TextMessage, []byte("failed to write message: "+err.Error()))
		}

		// listen to messages
		go func(conn *websocket.Conn) {
			defer conn.Close()
			defer closeListener()

			conn.SetReadLimit(widgetWsMaxMessageSize)
			conn.SetReadDeadline(time.Now().Add(widgetWsPongWait))
			conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(widgetWsPongWait)); return nil })

			for {
				var data map[string]any
				if err := conn.ReadJSON(&data); err != nil {
					return
				}

				// we have nothing to do here rn
			}
		}(conn)

		// send messages
		go func(conn *websocket.Conn) {
			ticker := time.NewTicker(widgetWsPingPeriod)

			defer func() {
				ticker.Stop()
				closeListener()
				_ = conn.WriteMessage(websocket.TextMessage, []byte("topic listener closed"))
				_ = conn.Close()
			}()

			for {
				select {
				case <-ticker.C:
					conn.SetWriteDeadline(time.Now().Add(time.Second * 5))
					if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
						return
					}

				case _, ok := <-listenCh:
					if !ok {
						conn.WriteMessage(websocket.CloseMessage, []byte{})
						return
					}

					conn.SetWriteDeadline(time.Now().Add(time.Second * 5))
					if err := conn.WriteJSON(map[string]string{"command": "reload"}); err != nil {
						return
					}
				}
			}
		}(conn)

		return nil
	}, nil
}
