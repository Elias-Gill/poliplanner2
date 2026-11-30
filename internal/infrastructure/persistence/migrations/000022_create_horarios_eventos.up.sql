-- +migrate Up

CREATE TABLE IF NOT EXISTS horarios_eventos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    schedule_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    event_date TEXT NOT NULL,
    completed INTEGER NOT NULL DEFAULT 0 CHECK (completed IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now')),

    FOREIGN KEY (schedule_id) REFERENCES horarios(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_horarios_eventos_schedule_date
ON horarios_eventos(schedule_id, event_date);
