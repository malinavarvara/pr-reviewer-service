CREATE TABLE "users" (
  "id" bigserial PRIMARY KEY,
  "external_id" varchar UNIQUE NOT NULL,
  "username" varchar NOT NULL,
  "is_active" bool DEFAULT true,
  "team_id" bigint NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "teams" (
  "id" bigserial PRIMARY KEY,
  "external_id" varchar UNIQUE NOT NULL,
  "description" text,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "pull_requests" (
  "id" bigserial PRIMARY KEY,
  "external_id" varchar UNIQUE NOT NULL,
  "title" varchar NOT NULL,
  "author_id" bigint NOT NULL,
  "status" varchar DEFAULT 'OPEN',
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "merged_at" timestamptz
);

CREATE TABLE "pull_request_reviewers" (
  "id" bigserial PRIMARY KEY,
  "pull_request_id" bigint NOT NULL,
  "reviewer_id" bigint NOT NULL,
  "assigned_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE UNIQUE INDEX ON "users" ("external_id");

CREATE INDEX ON "users" ("username");

CREATE INDEX ON "users" ("team_id");

CREATE INDEX ON "users" ("is_active");

CREATE UNIQUE INDEX ON "teams" ("external_id");

CREATE UNIQUE INDEX ON "pull_requests" ("external_id");

CREATE INDEX ON "pull_requests" ("author_id");

CREATE INDEX ON "pull_requests" ("status");

CREATE INDEX ON "pull_requests" ("created_at");

CREATE INDEX ON "pull_request_reviewers" ("pull_request_id");

CREATE INDEX ON "pull_request_reviewers" ("reviewer_id");

CREATE UNIQUE INDEX ON "pull_request_reviewers" ("pull_request_id", "reviewer_id");

ALTER TABLE "users" ADD FOREIGN KEY ("team_id") REFERENCES "teams" ("id");

ALTER TABLE "pull_requests" ADD FOREIGN KEY ("author_id") REFERENCES "users" ("id");

ALTER TABLE "pull_request_reviewers" ADD FOREIGN KEY ("pull_request_id") REFERENCES "pull_requests" ("id");

ALTER TABLE "pull_request_reviewers" ADD FOREIGN KEY ("reviewer_id") REFERENCES "users" ("id");
