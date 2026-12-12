package gateway

import (
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/core"
)

func TestOwnsOnlyCurrentUnfencedSession(t *testing.T) {
	session := &discordgo.Session{ShardID: 1}
	sh := &shard{id: 1, session: session, renewedAt: time.Now()}
	c := &gatewayClient{core: core.NewClient(nil, nil, nil, nil), shards: map[int]*shard{1: sh}}

	if !c.beginEvent(session) {
		t.Fatal("a freshly renewed shard should answer")
	}
	c.core.Background().Done()
	if c.beginEvent(&discordgo.Session{ShardID: 1}) {
		t.Fatal("an old session for the same shard must not answer")
	}
	if c.beginEvent(&discordgo.Session{ShardID: 0}) {
		t.Fatal("a shard this replica does not hold must not answer")
	}
	sh.renewedAt = time.Now().Add(-leaseFence - time.Millisecond)
	if c.beginEvent(session) {
		t.Fatal("a shard not renewed within the fence must not answer")
	}
}
