CREATE TABLE IF NOT EXISTS transactions (
    id TEXT PRIMARY KEY,
    masked_pan TEXT NOT NULL,
    amount INTEGER NOT NULL,
    currency TEXT NOT NULL,
    auth_result TEXT NOT NULL,
    auth_code TEXT NOT NULL DEFAULT '',
    error_detail TEXT NOT NULL DEFAULT '',
    timestamp DATETIME NOT NULL
);
