-- +goose Up
-- Baseline schema matching the original Supabase-hosted database.
-- user_id is TEXT until self-hosted auth replaces it in a later migration.
CREATE TABLE tracked_items (
  id                 TEXT PRIMARY KEY,
  user_id            TEXT NOT NULL,
  price_text         TEXT NOT NULL,
  product_name       TEXT NOT NULL,
  image_url          TEXT NOT NULL,
  css_selector       TEXT NOT NULL,
  xpath              TEXT NOT NULL,
  page_url           TEXT NOT NULL,
  outer_html_snippet TEXT NOT NULL,
  captured_at        TIMESTAMPTZ NOT NULL,
  saved_at           TIMESTAMPTZ NOT NULL,
  last_scrape_status TEXT,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_tracked_items_user_created ON tracked_items (user_id, created_at DESC);

CREATE TABLE notifications (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    TEXT NOT NULL,
  title      TEXT NOT NULL,
  message    TEXT NOT NULL,
  type       TEXT NOT NULL,
  product_id TEXT REFERENCES tracked_items (id) ON DELETE CASCADE,
  old_price  TEXT,
  new_price  TEXT,
  is_read    BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  read_at    TIMESTAMPTZ
);
CREATE INDEX idx_notifications_user_unread ON notifications (user_id, created_at DESC) WHERE NOT is_read;

-- +goose Down
DROP TABLE notifications;
DROP TABLE tracked_items;
