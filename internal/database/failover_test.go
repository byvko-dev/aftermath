package database

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/cufee/aftermath/tests/env"
)

func TestPingAfterPrimaryLoss(t *testing.T) {
	env.LoadTestEnv(t)
	// Existing TCP connections still point at the lost primary. Only new
	// connections through the same service address reach the replacement.
	proxy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	first := make(chan net.Conn, 1)
	go func() {
		for i := 0; ; i++ {
			client, err := proxy.Accept()
			if err != nil {
				return
			}
			upstream, err := net.Dial("tcp", os.Getenv("DATABASE_HOST"))
			if err != nil {
				client.Close()
				return
			}
			if i == 0 {
				first <- upstream
			}
			go io.Copy(client, upstream)
			go func() {
				defer upstream.Close()
				defer client.Close()
				io.Copy(upstream, client)
			}()
		}
	}()
	dsn := fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable", os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"), proxy.Addr(), os.Getenv("DATABASE_NAME"))
	c, err := NewPostgresClient(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Disconnect()
	// Stop forwarding responses without closing the client socket.
	if err := (<-first).SetReadDeadline(time.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- c.Unsafe().PingContext(ctx) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("ping succeeded on a silent connection")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ping blocked past the readiness probe timeout")
	}
	retry, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	if err := c.Unsafe().PingContext(retry); err != nil {
		t.Fatalf("ping did not reconnect: %v", err)
	}
}
