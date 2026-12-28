-- Times are Unix milliseconds in UTC.
CREATE TABLE links (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    code       TEXT NOT NULL UNIQUE CHECK (length(code) BETWEEN 4 AND 32),
    url        TEXT NOT NULL,
    created_at INTEGER NOT NULL
);
