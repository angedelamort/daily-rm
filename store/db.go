package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
  username      TEXT PRIMARY KEY COLLATE NOCASE,
  password_hash TEXT NOT NULL,
  created_at    INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  username   TEXT NOT NULL,
  expires_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
  id      INTEGER PRIMARY KEY AUTOINCREMENT,
  name    TEXT NOT NULL UNIQUE,
  slug    TEXT NOT NULL UNIQUE,
  sort    INTEGER NOT NULL DEFAULT 0,
  builtin INTEGER NOT NULL DEFAULT 0,
  icon    TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS feeds (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  category_id   INTEGER NOT NULL REFERENCES categories(id),
  title         TEXT NOT NULL DEFAULT '',
  url           TEXT NOT NULL UNIQUE,
  enabled       INTEGER NOT NULL DEFAULT 1,
  etag          TEXT NOT NULL DEFAULT '',
  last_modified TEXT NOT NULL DEFAULT '',
  importance INTEGER NOT NULL DEFAULT 5 CHECK(importance BETWEEN 1 AND 10),
  last_success INTEGER NOT NULL DEFAULT 0,
  last_poll     INTEGER NOT NULL DEFAULT 0,
  last_error    TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS articles (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  feed_id        INTEGER NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
  guid           TEXT NOT NULL,
  url            TEXT NOT NULL,
  title          TEXT NOT NULL,
  author         TEXT NOT NULL DEFAULT '',
  published_at   INTEGER NOT NULL DEFAULT 0,
  summary        TEXT NOT NULL DEFAULT '',
  synopsis       TEXT NOT NULL DEFAULT '',
  content_html   TEXT NOT NULL DEFAULT '',
  content_text   TEXT NOT NULL DEFAULT '',
  image_path     TEXT NOT NULL DEFAULT '',
  image_url      TEXT NOT NULL DEFAULT '',
  extract_status TEXT NOT NULL DEFAULT 'pending',
  word_count     INTEGER NOT NULL DEFAULT 0,
  homepage_hide  INTEGER NOT NULL DEFAULT 0,
  UNIQUE (feed_id, guid)
);

CREATE TABLE IF NOT EXISTS article_state (
  article_id INTEGER PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
  unread     INTEGER NOT NULL DEFAULT 1,
  starred    INTEGER NOT NULL DEFAULT 0,
  last_page  INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS teams (
  id      INTEGER PRIMARY KEY AUTOINCREMENT,
  league  TEXT NOT NULL,
  espn_id TEXT NOT NULL,
  name    TEXT NOT NULL,
  abbrev  TEXT NOT NULL,
  sort    INTEGER NOT NULL DEFAULT 0,
  UNIQUE (league, espn_id)
);

CREATE TABLE IF NOT EXISTS games (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  team_id    INTEGER NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  opponent   TEXT NOT NULL,
  start_at   INTEGER NOT NULL DEFAULT 0,
  status     TEXT NOT NULL DEFAULT '',
  team_score TEXT NOT NULL DEFAULT '',
  opp_score  TEXT NOT NULL DEFAULT '',
  fetched_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS devices (
  id              TEXT PRIMARY KEY,
  name            TEXT NOT NULL,
  model           TEXT NOT NULL DEFAULT '',
  firmware        TEXT NOT NULL DEFAULT '',
  agent_version   TEXT NOT NULL DEFAULT '',
  token_hash      TEXT NOT NULL DEFAULT '',
  paired_at       INTEGER NOT NULL DEFAULT 0,
  last_seen_at    INTEGER NOT NULL DEFAULT 0,
  last_success_at INTEGER NOT NULL DEFAULT 0,
  last_failure_at INTEGER NOT NULL DEFAULT 0,
  last_battery    INTEGER,
  last_wifi       TEXT NOT NULL DEFAULT '',
  last_image_hash TEXT NOT NULL DEFAULT '',
  revoked_at      INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pair_codes (
  code_hash  TEXT PRIMARY KEY,
  device_id  TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  expires_at INTEGER NOT NULL,
  used_at    INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS device_log (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  device_id   TEXT NOT NULL DEFAULT '',
  at          INTEGER NOT NULL,
  received_at INTEGER NOT NULL,
  slot        TEXT NOT NULL DEFAULT '',
  result      TEXT NOT NULL DEFAULT '',
  stage       TEXT NOT NULL DEFAULT '',
  error       TEXT NOT NULL DEFAULT '',
  image_hash  TEXT NOT NULL DEFAULT '',
  battery     INTEGER,
  wifi        TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0,
  detail      TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_articles_published ON articles(published_at DESC);
CREATE INDEX IF NOT EXISTS idx_device_log_at ON device_log(at DESC);
`

// Open creates the SQLite database under dataPath.
func Open(dataPath string) (*sql.DB, error) {
	if err := os.MkdirAll(dataPath, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dataPath, "news-reader.db")
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	var n int
	for _, column := range []string{"importance", "last_success"} {
		if err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('feeds') WHERE name=?", column).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			definition := "importance INTEGER NOT NULL DEFAULT 5 CHECK(importance BETWEEN 1 AND 10)"
			if column == "last_success" {
				definition = "last_success INTEGER NOT NULL DEFAULT 0"
			}
			if _, err := db.Exec("ALTER TABLE feeds ADD COLUMN " + definition); err != nil {
				return err
			}
			if column == "last_success" {
				if _, err := db.Exec("UPDATE feeds SET last_success=last_poll WHERE last_error=''"); err != nil {
					return err
				}
			}
		}
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('categories') WHERE name = 'builtin'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(`ALTER TABLE categories ADD COLUMN builtin INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('categories') WHERE name = 'icon'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(`ALTER TABLE categories ADD COLUMN icon TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	_, err := db.Exec(`UPDATE categories SET builtin = 1 WHERE slug IN ('world','technology','science','gaming','sports','business','environment')`)
	return err
}
