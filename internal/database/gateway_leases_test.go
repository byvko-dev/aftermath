package database

import (
	"context"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestShardLeases(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	client := MustTestClient(t)
	client.db.Exec(`DELETE FROM gateway_shard_lease`)
	defer client.db.Exec(`DELETE FROM gateway_shard_lease`)

	epoch, ok, err := client.ClaimShardLease(ctx, 0, 2, "a", time.Minute)
	is.NoErr(err)
	is.True(ok)

	// a live lease cannot be claimed by another replica
	_, ok, err = client.ClaimShardLease(ctx, 0, 2, "b", time.Minute)
	is.NoErr(err)
	is.True(!ok)

	// nor can any shard while a live lease uses another shard count
	_, ok, err = client.ClaimShardLease(ctx, 1, 4, "b", time.Minute)
	is.NoErr(err)
	is.True(!ok)

	renewed, err := client.RenewShardLease(ctx, 0, 2, "a", epoch, time.Minute)
	is.NoErr(err)
	is.True(renewed)

	// once a lease expires, its owner cannot renew it, and another replica takes it with a new epoch
	_, err = client.db.Exec(`UPDATE gateway_shard_lease SET expires_at = now() - interval '1 second' WHERE shard_id = 0`)
	is.NoErr(err)
	renewed, err = client.RenewShardLease(ctx, 0, 2, "a", epoch, time.Minute)
	is.NoErr(err)
	is.True(!renewed)
	newEpoch, ok, err := client.ClaimShardLease(ctx, 0, 2, "b", time.Minute)
	is.NoErr(err)
	is.True(ok)
	is.True(newEpoch > epoch)
	renewed, err = client.RenewShardLease(ctx, 0, 2, "a", epoch, time.Minute)
	is.NoErr(err)
	is.True(!renewed)

	// a replica still on another shard count cannot keep its lease while a count-2 lease is live
	_, err = client.db.Exec(`INSERT INTO gateway_shard_lease VALUES (5, 3, 'c', 1, now() + interval '1 minute')`)
	is.NoErr(err)
	renewed, err = client.RenewShardLease(ctx, 5, 3, "c", 1, time.Minute)
	is.NoErr(err)
	is.True(!renewed)
	_, err = client.db.Exec(`DELETE FROM gateway_shard_lease WHERE shard_id = 5`)
	is.NoErr(err)

	// a released lease is claimable right away
	is.NoErr(client.ReleaseShardLeases(ctx, "b"))
	_, ok, err = client.ClaimShardLease(ctx, 0, 2, "a", time.Minute)
	is.NoErr(err)
	is.True(ok)
}

func TestIdentifySlots(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	client := MustTestClient(t)
	client.db.Exec(`DELETE FROM gateway_identify`)
	defer client.db.Exec(`DELETE FROM gateway_identify`)

	claimed, err := client.ClaimIdentifySlot(ctx, 5*time.Second)
	is.NoErr(err)
	is.True(claimed)
	// a second replica must wait out the spacing
	claimed, err = client.ClaimIdentifySlot(ctx, 5*time.Second)
	is.NoErr(err)
	is.True(!claimed)

	_, err = client.db.Exec(`UPDATE gateway_identify SET last_at = now() - interval '6 seconds'`)
	is.NoErr(err)
	claimed, err = client.ClaimIdentifySlot(ctx, 5*time.Second)
	is.NoErr(err)
	is.True(claimed)
}
