-- One row per scheduled job firing: the first replica to insert it runs the job.
CREATE TABLE IF NOT EXISTS "scheduled_job_run" (
    "job" text NOT NULL,
    "fire_at" timestamptz NOT NULL,
    "claimed_by" text NOT NULL,
    "claimed_at" timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY ("job", "fire_at")
);
