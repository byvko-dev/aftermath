package realtime

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/tests/env"
	"github.com/matryer/is"
)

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
	is.NoErr(b.NewTopic(topic))
	ch, cancel, err := b.Listen(topic)
	is.NoErr(err)
	defer cancel()
	check := func() {
		select {
		case m := <-ch:
			is.True(m.Topic == topic && m.Data == "reload")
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
