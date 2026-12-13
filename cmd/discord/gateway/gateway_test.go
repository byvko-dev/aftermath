package gateway

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/database"
	"github.com/servusdei2018/shards/v2"
)

type leaseDB struct {
	database.Client
	start time.Time
}

func (db *leaseDB) HoldGateway(context.Context, string, string) (bool, error) {
	elapsed := time.Since(db.start)
	if elapsed < 12*time.Second {
		return false, context.DeadlineExceeded
	}
	return elapsed < 14*time.Second, nil
}

func (db *leaseDB) ReleaseGateway(context.Context, string, string) error { return nil }

func TestTransientLeaseFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := &leaseDB{start: time.Now()}
		c := gatewayClient{core: core.NewClient(nil, nil, db, nil), manager: &shards.Manager{}, renewed: time.Now()}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go c.Run(ctx, stop)
		time.Sleep(11 * time.Second)
		synctest.Wait()
		if ctx.Err() != nil || c.beginEvent() {
			t.Fatal("a database outage should block events without stopping HTTP")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if !c.beginEvent() {
			t.Fatal("renewal did not restore event handling")
		}
		c.core.Background().Done()
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if ctx.Err() == nil || c.beginEvent() {
			t.Fatal("confirmed lease loss should drain the process")
		}
	})
}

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
