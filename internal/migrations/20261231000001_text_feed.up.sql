CREATE TABLE IF NOT EXISTS text_feeds (
  id           VARCHAR(20) PRIMARY KEY,
  content      TEXT        NOT NULL,
  published_at TIMESTAMPTZ,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by   VARCHAR(20) NOT NULL,
  updated_by   VARCHAR(20)
);

CREATE INDEX IF NOT EXISTS idx_text_feeds_published_at ON text_feeds(published_at DESC);
