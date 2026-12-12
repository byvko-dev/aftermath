CREATE TABLE "gateway_lease" (
    "bot" text PRIMARY KEY,
    "owner" text NOT NULL,
    "expires_at" timestamptz NOT NULL
);
