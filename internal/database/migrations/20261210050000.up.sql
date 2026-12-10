-- One row per Discord gateway shard: the replica holding an unexpired lease answers its events.
CREATE TABLE IF NOT EXISTS "gateway_shard_lease" (
    "shard_id" integer NOT NULL,
    "shard_count" integer NOT NULL,
    "owner" text NOT NULL,
    "epoch" bigint NOT NULL,
    "expires_at" timestamptz NOT NULL,
    PRIMARY KEY ("shard_id")
);

-- Discord allows one identify per 5 seconds per bucket: every replica takes its turn through this row.
CREATE TABLE IF NOT EXISTS "gateway_identify" (
    "bucket" integer NOT NULL,
    "last_at" timestamptz NOT NULL,
    PRIMARY KEY ("bucket")
);
