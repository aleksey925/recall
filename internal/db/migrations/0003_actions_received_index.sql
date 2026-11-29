DROP INDEX IF EXISTS actions_user;
CREATE INDEX IF NOT EXISTS actions_received ON actions(received_at);
