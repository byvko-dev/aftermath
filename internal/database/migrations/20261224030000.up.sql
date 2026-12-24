-- custom backgrounds are now a theme, select it for everyone who has one unless they picked another theme
INSERT INTO "user_content" ("id", "created_at", "updated_at", "type", "reference_id", "value", "metadata", "user_id")
SELECT gen_random_uuid()::text, now_text, now_text, 'theme-preference', c."user_id", 'background', '{}', c."user_id"
FROM "user_content" c, to_char(now() AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') now_text
WHERE c."type" = 'personal-background-image'
ON CONFLICT ("type", "user_id") DO UPDATE
SET "value" = EXCLUDED."value", "updated_at" = EXCLUDED."updated_at"
WHERE "user_content"."value" = 'default';
