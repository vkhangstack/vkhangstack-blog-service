CREATE TABLE IF NOT EXISTS ai_chats (
  id         VARCHAR(20)  PRIMARY KEY,
  user_id    VARCHAR(20)  NOT NULL,
  title      VARCHAR(255) NOT NULL,
  mode       VARCHAR(20)  NOT NULL,
  level      VARCHAR(20)  NOT NULL,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ai_chat_messages (
  id         VARCHAR(20) PRIMARY KEY,
  chat_id    VARCHAR(20) NOT NULL REFERENCES ai_chats(id) ON DELETE CASCADE,
  role       VARCHAR(10) NOT NULL,
  content    TEXT        NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_chats_user_id ON ai_chats(user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_chat_messages_chat_id ON ai_chat_messages(chat_id, created_at);
