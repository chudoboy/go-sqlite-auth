CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL
);

INSERT OR IGNORE INTO users (email, password) VALUES ('alice@example.com', 'alice123');
INSERT OR IGNORE INTO users (email, password) VALUES ('bob@example.com', 'bob456');
INSERT OR IGNORE INTO users (email, password) VALUES ('carol@example.com', 'carol789');
