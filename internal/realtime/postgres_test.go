package realtime

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cufee/aftermath/tests/env"
	"github.com/matryer/is"
)

func TestWidgetReloadAcrossReplicas(t *testing.T) {
	env.LoadTestEnv(t)
	is := is.New(t)
	dsn := fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable", os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"), os.Getenv("DATABASE_HOST"), os.Getenv("DATABASE_NAME"))
	db, err := sql.Open("postgres", dsn)
	is.NoErr(err)
	defer db.Close()
	a, closeA, err := NewPostgresClient(db, dsn)
	is.NoErr(err)
	defer closeA()
	name := fmt.Sprintf("widget_test_%d", time.Now().UnixNano())
	b, closeB, err := NewPostgresClient(db, dsn+"&application_name="+name)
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
	is.NoErr(a.Send(t.Context(), Message{Topic: topic, Data: "reload"}))
	check()
	// Restoring a lost LISTEN connection must invalidate stale widgets.
	var terminated bool
	is.NoErr(db.QueryRow(`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE application_name = $1`, name).Scan(&terminated))
	is.True(terminated)
	check()
	is.NoErr(a.Send(t.Context(), Message{Topic: topic, Data: "reload"}))
	check()
}
