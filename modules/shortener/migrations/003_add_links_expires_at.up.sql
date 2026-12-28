-- NULL means the link never expires.
ALTER TABLE links ADD COLUMN expires_at INTEGER;
