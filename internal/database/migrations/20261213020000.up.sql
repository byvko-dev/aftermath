-- Drop secondary indexes that duplicate a primary key, are a leading prefix of a
-- kept index, or had no executed scans on production and no query that needs them.
-- IF EXISTS keeps this safe on databases rebuilt without these indexes.
-- Apply while no long statement holds these tables (avoid 00:00 and 05:00-05:45 UTC);
-- each DROP waits for an ACCESS EXCLUSIVE lock. Atlas ignores the .down.sql in
-- golang-migrate dirs; to roll back, CREATE INDEX CONCURRENTLY each index by hand.
-- drop index "account_clan_id_idx" from table: "account"
DROP INDEX IF EXISTS "account_clan_id_idx";
-- drop index "account_id_idx" from table: "account"
DROP INDEX IF EXISTS "account_id_idx";
-- drop index "account_id_last_battle_time_idx" from table: "account"
DROP INDEX IF EXISTS "account_id_last_battle_time_idx";
-- drop index "account_realm_last_battle_time_idx" from table: "account"
DROP INDEX IF EXISTS "account_realm_last_battle_time_idx";
-- drop index "account_snapshot_account_id_type_reference_id_created_at_idx" from table: "account_snapshot"
DROP INDEX IF EXISTS "account_snapshot_account_id_type_reference_id_created_at_idx";
-- drop index "account_snapshot_id_idx" from table: "account_snapshot"
DROP INDEX IF EXISTS "account_snapshot_id_idx";
-- drop index "account_snapshot_type_idx" from table: "account_snapshot"
DROP INDEX IF EXISTS "account_snapshot_type_idx";
-- drop index "discord_interaction_id_idx" from table: "discord_interaction"
DROP INDEX IF EXISTS "discord_interaction_id_idx";
-- drop index "discord_interaction_user_id_type_created_at_idx" from table: "discord_interaction"
DROP INDEX IF EXISTS "discord_interaction_user_id_type_created_at_idx";
-- drop index "vehicle_snapshot_id_idx" from table: "vehicle_snapshot"
DROP INDEX IF EXISTS "vehicle_snapshot_id_idx";
-- drop index "vehicle_snapshot_type_account_id_created_at_idx" from table: "vehicle_snapshot"
DROP INDEX IF EXISTS "vehicle_snapshot_type_account_id_created_at_idx";
-- drop index "vehicle_snapshot_type_idx" from table: "vehicle_snapshot"
DROP INDEX IF EXISTS "vehicle_snapshot_type_idx";
-- drop index "vehicle_snapshot_vehicle_id_reference_id_created_at_idx" from table: "vehicle_snapshot"
DROP INDEX IF EXISTS "vehicle_snapshot_vehicle_id_reference_id_created_at_idx";
-- drop index "vehicle_snapshot_vehicle_id_type_reference_id_created_at_idx" from table: "vehicle_snapshot"
DROP INDEX IF EXISTS "vehicle_snapshot_vehicle_id_type_reference_id_created_at_idx";
