-- an account can only have one verified owner, keep the most recent one
-- a single block keeps the lock until the index is created
DO $$
BEGIN
  LOCK TABLE "user_connection" IN SHARE ROW EXCLUSIVE MODE;
  UPDATE "user_connection" SET "verified" = false WHERE "id" IN (
    SELECT "id" FROM (
      SELECT "id", row_number() OVER (PARTITION BY "reference_id", "type" ORDER BY "updated_at"::timestamptz DESC, "id") AS n
      FROM "user_connection" WHERE "verified"
    ) owners WHERE n > 1
  );
  CREATE UNIQUE INDEX "user_connection_verified_reference_id_type_idx" ON "user_connection" ("reference_id", "type") WHERE verified;
END
$$;
