-- Collectors' exchange - database schema (PostgreSQL)
--
-- Rebuilt from the original SE-project schema. Main differences:
--   * users have contact details, revealed only when a trade is accepted
--   * real sessions (the old version used the password hash as a cookie)
--   * saved/liked items
--   * trades are a first-class table with a status, instead of flags on items
--
-- Applied on every startup, so it has to stay idempotent.

-- ---------------------------------------------------------------- users

CREATE TABLE IF NOT EXISTS "user" (
  userid    BIGSERIAL PRIMARY KEY,
  name      TEXT NOT NULL,
  password  TEXT NOT NULL,              -- bcrypt hash, never leaves the server
  email     TEXT NOT NULL,              -- shared only after a trade is accepted
  phone     TEXT NOT NULL DEFAULT '',   -- optional, same rule
  bio       TEXT NOT NULL DEFAULT '',
  createdat TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- usernames are unique case-insensitively ("Mara" and "mara" are one person)
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_name_lower ON "user" (lower(name));

-- Opaque session tokens. The cookie holds the token, nothing else.
CREATE TABLE IF NOT EXISTS session (
  token     TEXT PRIMARY KEY,
  userid    BIGINT NOT NULL REFERENCES "user" (userid) ON DELETE CASCADE,
  expiresat TIMESTAMPTZ NOT NULL,
  createdat TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_session_user ON session (userid);

-- ---------------------------------------------------------------- catalog

-- Collectible categories: Books, Trading cards, Vinyl, Toys, Electronics...
CREATE TABLE IF NOT EXISTS category (
  categoryid BIGSERIAL PRIMARY KEY,
  name       TEXT NOT NULL UNIQUE,
  emoji      TEXT NOT NULL DEFAULT ''
);

-- What a user puts up. Items belong to exactly one owner.
CREATE TABLE IF NOT EXISTS item (
  itemid      BIGSERIAL PRIMARY KEY,
  ownerid     BIGINT NOT NULL REFERENCES "user" (userid) ON DELETE CASCADE,
  categoryid  BIGINT NOT NULL REFERENCES category (categoryid),
  title       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  condition   TEXT NOT NULL DEFAULT 'good',  -- mint | good | fair | worn
  -- 'offer'  = I have this and want to trade it away
  -- 'wanted' = I am looking for this
  shelf       TEXT NOT NULL DEFAULT 'offer',
  traded      BOOLEAN NOT NULL DEFAULT false,
  createdat   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_item_owner    ON item (ownerid);
CREATE INDEX IF NOT EXISTS idx_item_category ON item (categoryid);
CREATE INDEX IF NOT EXISTS idx_item_shelf    ON item (shelf);

-- Free-form tags on an item ("first edition", "holographic", ...)
CREATE TABLE IF NOT EXISTS tag (
  tagid BIGSERIAL PRIMARY KEY,
  name  TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tag_name_lower ON tag (lower(name));

CREATE TABLE IF NOT EXISTS itemtag (
  itemid BIGINT NOT NULL REFERENCES item (itemid) ON DELETE CASCADE,
  tagid  BIGINT NOT NULL REFERENCES tag (tagid) ON DELETE CASCADE,
  PRIMARY KEY (itemid, tagid)
);

-- ---------------------------------------------------------------- saved items

CREATE TABLE IF NOT EXISTS saveditem (
  userid  BIGINT NOT NULL REFERENCES "user" (userid) ON DELETE CASCADE,
  itemid  BIGINT NOT NULL REFERENCES item (itemid) ON DELETE CASCADE,
  savedat TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (userid, itemid)
);

-- ---------------------------------------------------------------- trades

-- One proposal: "my item for your item".
-- Status: pending -> accepted | declined | cancelled
CREATE TABLE IF NOT EXISTS trade (
  tradeid       BIGSERIAL PRIMARY KEY,
  proposerid    BIGINT NOT NULL REFERENCES "user" (userid) ON DELETE CASCADE,
  receiverid    BIGINT NOT NULL REFERENCES "user" (userid) ON DELETE CASCADE,
  -- the proposer offers this item of theirs...
  offereditemid BIGINT NOT NULL REFERENCES item (itemid) ON DELETE CASCADE,
  -- ...for this item of the receiver's
  wanteditemid  BIGINT NOT NULL REFERENCES item (itemid) ON DELETE CASCADE,
  message       TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'pending',
  createdat     TIMESTAMPTZ NOT NULL DEFAULT now(),
  respondedat   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_trade_proposer ON trade (proposerid);
CREATE INDEX IF NOT EXISTS idx_trade_receiver ON trade (receiverid);
CREATE INDEX IF NOT EXISTS idx_trade_status   ON trade (status);

-- ---------------------------------------------------------------- categories

INSERT INTO category (name, emoji) VALUES
  ('Books', '📚'),
  ('Trading cards', '🃏'),
  ('Vinyl records', '🎵'),
  ('Toys & figures', '🧸'),
  ('Electronics', '🎮'),
  ('Comics', '💥'),
  ('Stamps & coins', '🪙'),
  ('Other', '📦')
ON CONFLICT (name) DO NOTHING;
