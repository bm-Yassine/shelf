-- Collectors' exchange - database schema (SQLite)
--
-- Rebuilt from the original SE-project schema. Main differences:
--   * users have contact details, revealed only when a trade is accepted
--   * real sessions (the old version used the password hash as a cookie)
--   * saved/liked items
--   * trades are a first-class table with a status, instead of flags on items

PRAGMA foreign_keys = ON;

-- ---------------------------------------------------------------- users

CREATE TABLE IF NOT EXISTS User (
  UserId    INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
  Name      TEXT NOT NULL UNIQUE COLLATE NOCASE,
  Password  TEXT NOT NULL,               -- bcrypt hash, never leaves the server
  Email     TEXT NOT NULL,               -- shared only after a trade is accepted
  Phone     TEXT NOT NULL DEFAULT '',    -- optional, same rule
  Bio       TEXT NOT NULL DEFAULT '',
  CreatedAt TEXT NOT NULL DEFAULT (datetime('now'))
) STRICT;

-- Opaque session tokens. The cookie holds the token, nothing else.
CREATE TABLE IF NOT EXISTS Session (
  Token     TEXT PRIMARY KEY NOT NULL,
  UserId    INTEGER NOT NULL REFERENCES User (UserId) ON DELETE CASCADE,
  ExpiresAt TEXT NOT NULL,
  CreatedAt TEXT NOT NULL DEFAULT (datetime('now'))
) STRICT;

CREATE INDEX IF NOT EXISTS IdxSessionUser ON Session (UserId);

-- ---------------------------------------------------------------- catalog

-- Collectible categories: Books, Trading cards, Vinyl, Toys, Electronics...
CREATE TABLE IF NOT EXISTS Category (
  CategoryId INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
  Name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
  Emoji      TEXT NOT NULL DEFAULT ''
) STRICT;

-- What a user puts up. Items belong to exactly one owner.
CREATE TABLE IF NOT EXISTS Item (
  ItemId      INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
  OwnerId     INTEGER NOT NULL REFERENCES User (UserId) ON DELETE CASCADE,
  CategoryId  INTEGER NOT NULL REFERENCES Category (CategoryId),
  Title       TEXT NOT NULL,
  Description TEXT NOT NULL DEFAULT '',
  Condition   TEXT NOT NULL DEFAULT 'good',  -- mint | good | fair | worn
  -- 'offer'  = I have this and want to trade it away
  -- 'wanted' = I am looking for this
  Shelf       TEXT NOT NULL DEFAULT 'offer',
  Traded      INTEGER NOT NULL DEFAULT 0,    -- 1 once it went through a trade
  CreatedAt   TEXT NOT NULL DEFAULT (datetime('now'))
) STRICT;

CREATE INDEX IF NOT EXISTS IdxItemOwner    ON Item (OwnerId);
CREATE INDEX IF NOT EXISTS IdxItemCategory ON Item (CategoryId);
CREATE INDEX IF NOT EXISTS IdxItemShelf    ON Item (Shelf);

-- Free-form tags on an item ("first edition", "holographic", ...)
CREATE TABLE IF NOT EXISTS Tag (
  TagId INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
  Name  TEXT NOT NULL UNIQUE COLLATE NOCASE
) STRICT;

CREATE TABLE IF NOT EXISTS ItemTag (
  ItemId INTEGER NOT NULL REFERENCES Item (ItemId) ON DELETE CASCADE,
  TagId  INTEGER NOT NULL REFERENCES Tag (TagId) ON DELETE CASCADE,
  PRIMARY KEY (ItemId, TagId)
) STRICT;

-- ---------------------------------------------------------------- saved items

CREATE TABLE IF NOT EXISTS SavedItem (
  UserId  INTEGER NOT NULL REFERENCES User (UserId) ON DELETE CASCADE,
  ItemId  INTEGER NOT NULL REFERENCES Item (ItemId) ON DELETE CASCADE,
  SavedAt TEXT NOT NULL DEFAULT (datetime('now')),
  PRIMARY KEY (UserId, ItemId)
) STRICT;

-- ---------------------------------------------------------------- trades

-- One proposal: "my item for your item".
-- Status: pending -> accepted | declined | cancelled
CREATE TABLE IF NOT EXISTS Trade (
  TradeId       INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
  ProposerId    INTEGER NOT NULL REFERENCES User (UserId) ON DELETE CASCADE,
  ReceiverId    INTEGER NOT NULL REFERENCES User (UserId) ON DELETE CASCADE,
  -- the proposer offers this item of theirs...
  OfferedItemId INTEGER NOT NULL REFERENCES Item (ItemId) ON DELETE CASCADE,
  -- ...for this item of the receiver's
  WantedItemId  INTEGER NOT NULL REFERENCES Item (ItemId) ON DELETE CASCADE,
  Message       TEXT NOT NULL DEFAULT '',
  Status        TEXT NOT NULL DEFAULT 'pending',
  CreatedAt     TEXT NOT NULL DEFAULT (datetime('now')),
  RespondedAt   TEXT
) STRICT;

CREATE INDEX IF NOT EXISTS IdxTradeProposer ON Trade (ProposerId);
CREATE INDEX IF NOT EXISTS IdxTradeReceiver ON Trade (ReceiverId);
CREATE INDEX IF NOT EXISTS IdxTradeStatus   ON Trade (Status);

-- ---------------------------------------------------------------- categories

INSERT OR IGNORE INTO Category (Name, Emoji) VALUES
  ('Books', '📚'),
  ('Trading cards', '🃏'),
  ('Vinyl records', '🎵'),
  ('Toys & figures', '🧸'),
  ('Electronics', '🎮'),
  ('Comics', '💥'),
  ('Stamps & coins', '🪙'),
  ('Other', '📦');
