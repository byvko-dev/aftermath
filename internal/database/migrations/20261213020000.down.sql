-- reverse: drop index "vehicle_snapshot_vehicle_id_type_reference_id_created_at_idx" from table: "vehicle_snapshot"
CREATE INDEX IF NOT EXISTS "vehicle_snapshot_vehicle_id_type_reference_id_created_at_idx" ON "vehicle_snapshot" ("vehicle_id", "type", "reference_id", "created_at");
-- reverse: drop index "vehicle_snapshot_vehicle_id_reference_id_created_at_idx" from table: "vehicle_snapshot"
CREATE INDEX IF NOT EXISTS "vehicle_snapshot_vehicle_id_reference_id_created_at_idx" ON "vehicle_snapshot" ("vehicle_id", "reference_id", "created_at");
-- reverse: drop index "vehicle_snapshot_type_idx" from table: "vehicle_snapshot"
CREATE INDEX IF NOT EXISTS "vehicle_snapshot_type_idx" ON "vehicle_snapshot" ("type");
-- reverse: drop index "vehicle_snapshot_type_account_id_created_at_idx" from table: "vehicle_snapshot"
CREATE INDEX IF NOT EXISTS "vehicle_snapshot_type_account_id_created_at_idx" ON "vehicle_snapshot" ("type", "account_id", "created_at");
-- reverse: drop index "vehicle_snapshot_id_idx" from table: "vehicle_snapshot"
CREATE INDEX IF NOT EXISTS "vehicle_snapshot_id_idx" ON "vehicle_snapshot" ("id");
-- reverse: drop index "discord_interaction_user_id_type_created_at_idx" from table: "discord_interaction"
CREATE INDEX IF NOT EXISTS "discord_interaction_user_id_type_created_at_idx" ON "discord_interaction" ("user_id", "type", "created_at");
-- reverse: drop index "discord_interaction_id_idx" from table: "discord_interaction"
CREATE INDEX IF NOT EXISTS "discord_interaction_id_idx" ON "discord_interaction" ("id");
-- reverse: drop index "account_snapshot_type_idx" from table: "account_snapshot"
CREATE INDEX IF NOT EXISTS "account_snapshot_type_idx" ON "account_snapshot" ("type");
-- reverse: drop index "account_snapshot_id_idx" from table: "account_snapshot"
CREATE INDEX IF NOT EXISTS "account_snapshot_id_idx" ON "account_snapshot" ("id");
-- reverse: drop index "account_snapshot_account_id_type_reference_id_created_at_idx" from table: "account_snapshot"
CREATE INDEX IF NOT EXISTS "account_snapshot_account_id_type_reference_id_created_at_idx" ON "account_snapshot" ("account_id", "type", "reference_id", "created_at");
-- reverse: drop index "account_realm_last_battle_time_idx" from table: "account"
CREATE INDEX IF NOT EXISTS "account_realm_last_battle_time_idx" ON "account" ("realm", "last_battle_time");
-- reverse: drop index "account_id_last_battle_time_idx" from table: "account"
CREATE INDEX IF NOT EXISTS "account_id_last_battle_time_idx" ON "account" ("id", "last_battle_time");
-- reverse: drop index "account_id_idx" from table: "account"
CREATE INDEX IF NOT EXISTS "account_id_idx" ON "account" ("id");
-- reverse: drop index "account_clan_id_idx" from table: "account"
CREATE INDEX IF NOT EXISTS "account_clan_id_idx" ON "account" ("clan_id");
