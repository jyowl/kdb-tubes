-- Bootstrap database baru; perubahan tabel di masa depan memerlukan migrasi.
CREATE TABLE IF NOT EXISTS notes (
    id INTEGER PRIMARY KEY,
    author TEXT NOT NULL
        CHECK (length(author) BETWEEN 1 AND 40 AND length(trim(author)) > 0)
        CHECK (instr(author, char(0)) = 0),
    content TEXT NOT NULL
        CHECK (length(content) BETWEEN 1 AND 280 AND length(trim(content)) > 0)
        CHECK (instr(content, char(0)) = 0),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
) STRICT;

CREATE INDEX IF NOT EXISTS idx_notes_created_at
    ON notes (created_at DESC, id DESC);
