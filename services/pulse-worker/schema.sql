-- AFKed Pulse: D1 schema (Cloudflare Workers Free plan).
-- Feedback is untrusted text: it is stored and shown, never executed.

CREATE TABLE IF NOT EXISTS feedback (
  id           TEXT PRIMARY KEY,            -- client's random 128-bit id (idempotent retries)
  created_at   TEXT NOT NULL,               -- client time (UTC, RFC 3339)
  received_at  TEXT NOT NULL,               -- server time
  category     TEXT NOT NULL CHECK (category IN ('feature','broken','content','other')),
  text         TEXT NOT NULL,
  app_version  TEXT NOT NULL,
  install_id   TEXT,                        -- random, resettable; never hardware-derived
  diagnostics  TEXT,                        -- allowlisted JSON, only when the player opted in
  spam         INTEGER NOT NULL DEFAULT 0,  -- heuristics flagged it (kept for review, hidden by default)
  status       TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new','reviewed','planned','shipped','declined','duplicate')),
  cluster_id   TEXT                         -- set by the founder's review session
);
CREATE INDEX IF NOT EXISTS feedback_received ON feedback (received_at);
CREATE INDEX IF NOT EXISTS feedback_install ON feedback (install_id, received_at);
CREATE INDEX IF NOT EXISTS feedback_cluster ON feedback (cluster_id);

-- Themes found by clustering (written by the review session, read by the
-- private dashboard). Recommendations are suggestions: nothing here is
-- implemented automatically.
CREATE TABLE IF NOT EXISTS clusters (
  id           TEXT PRIMARY KEY,
  title        TEXT NOT NULL,
  summary      TEXT NOT NULL,
  category     TEXT NOT NULL,
  members      INTEGER NOT NULL DEFAULT 0,
  installs     INTEGER NOT NULL DEFAULT 0,  -- distinct install IDs (reach)
  priority     REAL NOT NULL DEFAULT 0,
  status       TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','planned','in_progress','shipped','declined')),
  updated_at   TEXT NOT NULL
);

-- Abuse limits: counts per hashed network address per hour. The hash uses
-- a daily-rotating key, so addresses can't be recovered or linked across days.
CREATE TABLE IF NOT EXISTS rate (
  bucket   TEXT NOT NULL,
  hour     INTEGER NOT NULL,
  n        INTEGER NOT NULL,
  PRIMARY KEY (bucket, hour)
);
