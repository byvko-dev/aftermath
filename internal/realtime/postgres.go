package realtime

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/lib/pq"
)

type widgetClient struct {
	*PubSubClient
	db *sql.DB
}

func NewPostgresClient(db *sql.DB, dsn string) (Client, func() error, error) {
	l := pq.NewListener(dsn, time.Second, 10*time.Second, nil)
	if err := l.Listen("widget_reload"); err != nil {
		l.Close()
		return nil, nil, err
	}
	c := &widgetClient{NewClient(), db}
	go func() {
		for n := range l.Notify {
			c.reload(n)
		}
	}()
	return c, l.Close, nil
}

func (c *widgetClient) Send(ctx context.Context, data Message) error {
	if data.Strategy != RouteToAll || data.Data != "reload" || !strings.HasPrefix(data.Topic, "widget-settings-") {
		return c.PubSubClient.Send(ctx, data)
	}
	// The publishing replica also receives the notification.
	_, err := c.db.ExecContext(ctx, `SELECT pg_notify('widget_reload', $1)`, data.Topic)
	return err
}

func (c *widgetClient) reload(n *pq.Notification) {
	c.listenersMx.Lock()
	defer c.listenersMx.Unlock()
	// pq sends nil on reconnect. Refresh all local widgets to catch missed saves.
	for topic, listeners := range c.listeners {
		if n != nil && n.Extra != topic || !strings.HasPrefix(topic, "widget-settings-") {
			continue
		}
		for _, listener := range listeners {
			select {
			case listener.ch <- Message{Topic: topic, Data: "reload"}:
			default: // A pending reload already reads the latest settings.
			}
		}
	}
}
