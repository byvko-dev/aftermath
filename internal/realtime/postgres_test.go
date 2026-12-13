package realtime

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/tests/env"
	"github.com/lib/pq"
	"github.com/matryer/is"
)

func TestWidgetSubscriptions(t *testing.T) {
	c := NewClient()
	first, cancel := c.Listen("a")
	second, closeSecond := c.Listen("a")
	defer closeSecond()
	other, closeOther := c.Listen("b")
	defer closeOther()
	for range 2 {
		c.reload(&pq.Notification{Extra: "a"})
	}
	if len(first) != 1 || len(second) != 1 || len(other) != 0 {
		t.Fatal("expected one pending reload per subscriber of a")
	}
	<-first
	cancel()
	cancel()
	c.reload(nil)
	if _, ok := <-first; ok || len(other) != 1 {
		t.Fatal("reconnect must notify only active subscribers")
	}
}

func TestWidgetReloadAcrossReplicas(t *testing.T) {
	env.LoadTestEnv(t)
	is := is.New(t)
	dsn := fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable", os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"), os.Getenv("DATABASE_HOST"), os.Getenv("DATABASE_NAME"))
	ctx := t.Context()
	db, err := database.NewPostgresClient(ctx, dsn)
	is.NoErr(err)
	defer db.Disconnect()
	name := fmt.Sprintf("widget_test_%d", time.Now().UnixNano())
	_, err = db.GetOrCreateUserByID(ctx, name)
	is.NoErr(err)
	defer db.Unsafe().Exec(`DELETE FROM "user" WHERE id = $1`, name)
	w, err := db.CreateWidgetSettings(ctx, name, models.WidgetOptions{ID: name})
	is.NoErr(err)
	b := NewClient()
	closeB, err := b.ListenForWidgetReloads(dsn+"&application_name="+name)
	is.NoErr(err)
	defer closeB()
	topic := "widget-settings-" + name
	ch, cancel := b.Listen(topic)
	defer cancel()
	check := func() {
		select {
		case _, ok := <-ch:
			is.True(ok)
		case <-time.After(5 * time.Second):
			t.Fatal("missed widget reload")
		}
	}
	_, err = db.UpdateWidgetSettings(ctx, name, w)
	is.NoErr(err)
	check()
	// Restoring a lost LISTEN connection must invalidate stale widgets.
	var terminated bool
	is.NoErr(db.Unsafe().QueryRow(`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE application_name = $1`, name).Scan(&terminated))
	is.True(terminated)
	check()
	_, err = db.UpdateWidgetSettings(ctx, name, w)
	is.NoErr(err)
	check()
}
