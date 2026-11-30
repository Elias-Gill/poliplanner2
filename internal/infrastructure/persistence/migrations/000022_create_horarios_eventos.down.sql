-- +migrate Down

DROP INDEX IF EXISTS idx_horarios_eventos_schedule_date;
DROP TABLE IF EXISTS horarios_eventos;
