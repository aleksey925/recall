CREATE TABLE meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);
INSERT INTO meta (key, value) VALUES ('rev', 0), ('min_rev', 0);

CREATE TABLE user_settings (
  user_name          TEXT PRIMARY KEY,
  native_lang        TEXT NOT NULL DEFAULT 'ru',
  new_side_first     TEXT NOT NULL DEFAULT 'target',
  review_both_ways   INTEGER NOT NULL DEFAULT 1,
  daily_goal         INTEGER NOT NULL DEFAULT 10,
  mastered_days      INTEGER NOT NULL DEFAULT 60,
  show_transcription INTEGER NOT NULL DEFAULT 1,
  auto_pronounce     INTEGER NOT NULL DEFAULT 0,
  speech_rate        REAL    NOT NULL DEFAULT 1.0,
  rev                INTEGER NOT NULL
);

CREATE TABLE categories (
  id          INTEGER PRIMARY KEY,
  owner       TEXT,
  name        TEXT NOT NULL,
  name_norm   TEXT NOT NULL,
  lang        TEXT NOT NULL,
  icon        TEXT,
  shared      INTEGER NOT NULL DEFAULT 0,
  library_key TEXT UNIQUE,
  template_id INTEGER REFERENCES categories(id),
  created_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL,
  deleted_at  INTEGER,
  rev         INTEGER NOT NULL
);
CREATE UNIQUE INDEX categories_name ON categories(owner, lang, name_norm)
  WHERE deleted_at IS NULL AND owner IS NOT NULL;
CREATE INDEX categories_rev ON categories(rev);
CREATE INDEX categories_template ON categories(owner, template_id);

CREATE TABLE images (
  id         INTEGER PRIMARY KEY,
  owner      TEXT NOT NULL,
  mime       TEXT NOT NULL,
  data       BLOB NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE words (
  id            INTEGER PRIMARY KEY,
  owner         TEXT,
  lang          TEXT NOT NULL,
  term          TEXT NOT NULL,
  term_norm     TEXT NOT NULL,
  transcription TEXT NOT NULL DEFAULT '',
  translation   TEXT NOT NULL,
  trans_norm    TEXT NOT NULL,
  image_id      INTEGER REFERENCES images(id),
  examples      TEXT NOT NULL DEFAULT '[]',
  template_id   INTEGER REFERENCES words(id),
  edited        INTEGER NOT NULL DEFAULT 0,
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER NOT NULL,
  deleted_at    INTEGER,
  rev           INTEGER NOT NULL
);
CREATE INDEX words_owner_term ON words(owner, lang, term_norm);
CREATE INDEX words_rev ON words(rev);
CREATE INDEX words_image ON words(image_id);
CREATE INDEX words_template ON words(template_id);

CREATE TABLE word_categories (
  word_id     INTEGER NOT NULL REFERENCES words(id),
  category_id INTEGER NOT NULL REFERENCES categories(id),
  added_at    INTEGER NOT NULL,
  deleted_at  INTEGER,
  rev         INTEGER NOT NULL,
  PRIMARY KEY (word_id, category_id)
);
CREATE INDEX word_categories_category ON word_categories(category_id);
CREATE INDEX word_categories_rev ON word_categories(rev);

CREATE TABLE study_set (
  user_name   TEXT NOT NULL,
  category_id INTEGER NOT NULL REFERENCES categories(id),
  added_at    INTEGER NOT NULL,
  removed     INTEGER NOT NULL DEFAULT 0,
  rev         INTEGER NOT NULL,
  PRIMARY KEY (user_name, category_id)
);
CREATE INDEX study_set_category ON study_set(category_id);

CREATE TABLE cards (
  user_name   TEXT NOT NULL,
  word_id     INTEGER NOT NULL REFERENCES words(id),
  direction   TEXT NOT NULL,
  state       TEXT NOT NULL,
  priority    INTEGER NOT NULL DEFAULT 0,
  due_at      INTEGER,
  ease        REAL NOT NULL DEFAULT 2.5,
  reps        INTEGER NOT NULL DEFAULT 0,
  lapses      INTEGER NOT NULL DEFAULT 0,
  last_review INTEGER,
  learned_at  INTEGER,
  updated_at  INTEGER NOT NULL,
  deleted_at  INTEGER,
  rev         INTEGER NOT NULL,
  PRIMARY KEY (user_name, word_id, direction)
);
CREATE INDEX cards_rev ON cards(user_name, rev);
CREATE INDEX cards_word ON cards(word_id);

CREATE TABLE actions (
  id          TEXT PRIMARY KEY,
  user_name   TEXT NOT NULL,
  action      TEXT NOT NULL,
  word_id     INTEGER,
  direction   TEXT,
  category_id INTEGER,
  ref_id      TEXT,
  prev_json   TEXT,
  result      TEXT NOT NULL,
  at          INTEGER NOT NULL,
  received_at INTEGER NOT NULL
);
CREATE INDEX actions_user ON actions(user_name, at);

CREATE TABLE undo_log (
  id         TEXT PRIMARY KEY,
  user_name  TEXT NOT NULL,
  kind       TEXT NOT NULL,
  payload    TEXT NOT NULL,
  expires_at INTEGER NOT NULL
);

CREATE TABLE library_given (
  user_name   TEXT NOT NULL,
  kind        TEXT NOT NULL,
  template_id INTEGER NOT NULL,
  PRIMARY KEY (user_name, kind, template_id)
);
