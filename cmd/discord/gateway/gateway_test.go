package gateway

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/cufee/aftermath/cmd/core"
)

func TestEventFence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := gatewayClient{core: core.NewClient(nil, nil, nil, nil)}
		if c.beginEvent() {
			t.Fatal("standby admitted an event")
		}
		c.renewed = time.Now()
		if !c.beginEvent() {
			t.Fatal("owner rejected an event")
		}
		c.core.Background().Done()
		time.Sleep(10 * time.Second)
		if c.beginEvent() {
			t.Fatal("owner admitted an event after losing database contact")
		}
	})
}
