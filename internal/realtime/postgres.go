package realtime

import (
	"strings"
	"time"

	"github.com/lib/pq"
)

func (c *PubSubClient) ListenForWidgetReloads(dsn string) (func() error, error) {
	l := pq.NewListener(dsn, time.Second, 10*time.Second, nil)
	if err := l.Listen("widget_reload"); err != nil {
		l.Close()
		return nil, err
	}
	go func() {
		for n := range l.Notify {
			c.reload(n)
		}
	}()
	return l.Close, nil
}

func (c *PubSubClient) reload(n *pq.Notification) {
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
