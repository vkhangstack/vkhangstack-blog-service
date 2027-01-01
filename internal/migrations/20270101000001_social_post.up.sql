CREATE TABLE IF NOT EXISTS social_posts (
  id               VARCHAR(20)  PRIMARY KEY,
  title            VARCHAR(200) NOT NULL,
  slug             VARCHAR(200) NOT NULL UNIQUE,
  facebook_content TEXT         NOT NULL DEFAULT '',
  linkedin_content TEXT         NOT NULL DEFAULT '',
  public_version   VARCHAR(20)  NOT NULL DEFAULT 'facebook',
  published_at     TIMESTAMPTZ,
  created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  created_by       VARCHAR(20)  NOT NULL,
  updated_by       VARCHAR(20)
);

CREATE INDEX IF NOT EXISTS idx_social_posts_published_at ON social_posts(published_at DESC);
