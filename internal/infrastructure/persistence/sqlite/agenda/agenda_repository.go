package agenda

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/elias-gill/poliplanner2/internal/config/timezone"
	txManager "github.com/elias-gill/poliplanner2/internal/infrastructure/persistence/sqlite/tx_manager"
	agendaModel "github.com/elias-gill/poliplanner2/internal/model/agenda"
	"github.com/elias-gill/poliplanner2/internal/model/schedule"
)

type SqliteAgendaRepository struct {
	db *sql.DB
}

func NewAgendaRepository(db *sql.DB) *SqliteAgendaRepository {
	return &SqliteAgendaRepository{db: db}
}

func (r *SqliteAgendaRepository) ListByScheduleID(ctx context.Context, scheduleID schedule.ScheduleID) ([]agendaModel.Event, error) {
	exec := txManager.GetExecutor(ctx, r.db)

	rows, err := exec.QueryContext(ctx, `
		SELECT id, schedule_id, title, COALESCE(description, ''), event_date, completed
		FROM horarios_eventos
		WHERE schedule_id = ?
		ORDER BY event_date ASC, id ASC`,
		scheduleID,
	)
	if err != nil {
		return nil, fmt.Errorf("list agenda events: %w", err)
	}
	defer rows.Close()

	var events []agendaModel.Event
	for rows.Next() {
		var event agendaModel.Event
		if err := rows.Scan(
			&event.ID,
			&event.ScheduleID,
			&event.Title,
			&event.Description,
			&event.Date,
			&event.Completed,
		); err != nil {
			return nil, fmt.Errorf("scan agenda event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agenda events: %w", err)
	}

	return events, nil
}

func (r *SqliteAgendaRepository) GetByID(ctx context.Context, eventID agendaModel.EventID) (*agendaModel.Event, error) {
	exec := txManager.GetExecutor(ctx, r.db)

	var event agendaModel.Event
	err := exec.QueryRowContext(ctx, `
		SELECT id, schedule_id, title, COALESCE(description, ''), event_date, completed
		FROM horarios_eventos
		WHERE id = ?`,
		eventID,
	).Scan(
		&event.ID,
		&event.ScheduleID,
		&event.Title,
		&event.Description,
		&event.Date,
		&event.Completed,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get agenda event: %w", err)
	}

	return &event, nil
}

func (r *SqliteAgendaRepository) Insert(ctx context.Context, event *agendaModel.Event) error {
	exec := txManager.GetExecutor(ctx, r.db)

	now := timezone.FormatDB(timezone.Now())
	res, err := exec.ExecContext(ctx, `
		INSERT INTO horarios_eventos (
			schedule_id,
			title,
			description,
			event_date,
			completed,
			created_at,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.ScheduleID,
		event.Title,
		event.Description,
		event.Date,
		event.Completed,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("insert agenda event: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read agenda event id: %w", err)
	}

	event.ID = agendaModel.EventID(id)
	return nil
}

func (r *SqliteAgendaRepository) Update(ctx context.Context, event *agendaModel.Event) error {
	exec := txManager.GetExecutor(ctx, r.db)

	res, err := exec.ExecContext(ctx, `
		UPDATE horarios_eventos
		SET title = ?,
		    description = ?,
		    event_date = ?,
		    completed = ?,
		    updated_at = ?
		WHERE id = ?`,
		event.Title,
		event.Description,
		event.Date,
		event.Completed,
		timezone.FormatDB(timezone.Now()),
		event.ID,
	)
	if err != nil {
		return fmt.Errorf("update agenda event: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update agenda event rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("agenda event not found")
	}

	return nil
}

func (r *SqliteAgendaRepository) Delete(ctx context.Context, eventID agendaModel.EventID) error {
	exec := txManager.GetExecutor(ctx, r.db)

	res, err := exec.ExecContext(ctx, `
		DELETE FROM horarios_eventos
		WHERE id = ?`,
		eventID,
	)
	if err != nil {
		return fmt.Errorf("delete agenda event: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete agenda event rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("agenda event not found")
	}

	return nil
}
