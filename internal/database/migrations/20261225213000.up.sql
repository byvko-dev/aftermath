-- review requests now name the theme setting an image is for
UPDATE "moderation_request" SET "reference_id" = 'personal-background-image' WHERE "reference_id" = 'background-upload';
