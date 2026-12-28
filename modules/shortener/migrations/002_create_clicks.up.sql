CREATE TABLE clicks (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    link_code  TEXT NOT NULL REFERENCES links (code),
    referrer   TEXT NOT NULL DEFAULT '' CHECK (length(referrer) <= 200),
    clicked_at INTEGER NOT NULL
);

CREATE INDEX clicks_link_code ON clicks (link_code);
