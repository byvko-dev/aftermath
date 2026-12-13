package realtime

import (
	"sync"
	"time"

	"github.com/lib/pq"
)

type Client struct {
	mu        sync.Mutex
	listeners map[chan struct{}]string
}

func NewClient() *Client {
	return &Client{listeners: make(map[chan struct{}]string)}
}

func (c *Client) Listen(topic string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	c.mu.Lock()
	c.listeners[ch] = topic
	c.mu.Unlock()
	return ch, sync.OnceFunc(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.listeners, ch)
		close(ch)
	})
}

func (c *Client) ListenForWidgetReloads(dsn string) (func() error, error) {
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

func (c *Client) reload(n *pq.Notification) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// pq sends nil on reconnect. Refresh all local widgets to catch missed saves.
	for ch, topic := range c.listeners {
		if n != nil && n.Extra != topic {
			continue
		}
		select {
		case ch <- struct{}{}:
		default: // A pending reload already reads the latest settings.
		}
	}
}
