-- Nullable for historical usage and internal jobs without a request price snapshot.
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS group_price JSONB;
