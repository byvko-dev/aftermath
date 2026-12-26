-- create "user_entitlement" table
CREATE TABLE "user_entitlement" (
  "id" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "product_id" text NOT NULL,
  "source" text NOT NULL,
  "external_id" text NOT NULL,
  "expires_at" timestamptz NULL,
  "revoked_at" timestamptz NULL,
  "metadata" bytea NOT NULL DEFAULT '\x',
  "user_id" text NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "user_entitlement_user_id_fk" FOREIGN KEY ("user_id") REFERENCES "user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- create index "user_entitlement_source_external_id_idx" to table: "user_entitlement"
CREATE UNIQUE INDEX "user_entitlement_source_external_id_idx" ON "user_entitlement" ("source", "external_id");
-- create index "user_entitlement_user_id_idx" to table: "user_entitlement"
CREATE INDEX "user_entitlement_user_id_idx" ON "user_entitlement" ("user_id");
