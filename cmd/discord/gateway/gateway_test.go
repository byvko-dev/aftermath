package gateway

import (
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

func TestOwnsOnlyCurrentUnfencedSession(t *testing.T) {
	session := &discordgo.Session{ShardID: 1}
	sh := &shard{id: 1, session: session, renewedAt: time.Now()}
	c := &gatewayClient{shards: map[int]*shard{1: sh}}

	if !c.owns(session) {
		t.Fatal("a freshly renewed shard should answer")
	}
	if c.owns(&discordgo.Session{ShardID: 1}) {
		t.Fatal("an old session for the same shard must not answer")
	}
	if c.owns(&discordgo.Session{ShardID: 0}) {
		t.Fatal("a shard this replica does not hold must not answer")
	}
	sh.renewedAt = time.Now().Add(-leaseFence - time.Millisecond)
	if c.owns(session) {
		t.Fatal("a shard not renewed within the fence must not answer")
	}
}
