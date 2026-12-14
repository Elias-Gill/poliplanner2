package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/elias-gill/poliplanner2/internal/config/timezone"
	txManager "github.com/elias-gill/poliplanner2/internal/infrastructure/persistence/sqlite/tx_manager"
	"github.com/elias-gill/poliplanner2/internal/model/excel"
)

type SQLiteSyncRepository struct {
	db *sql.DB
}

func NewSyncRepository(db *sql.DB) *SQLiteSyncRepository {
	return &SQLiteSyncRepository{db: db}
}

func (s *SQLiteSyncRepository) GetSyncState(ctx context.Context, kind excel.SourceType) (*excel.SyncState, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	var lastSearch, lastSync sql.NullTime

	err := exec.QueryRowContext(
		ctx,
		`SELECT last_search_at, last_sync_at FROM excel_sync_state WHERE source_type = ?`,
		string(kind),
	).Scan(&lastSearch, &lastSync)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &excel.SyncState{SourceType: kind}, nil
		}

		return nil, fmt.Errorf("query sync state: %w", err)
	}

	state := &excel.SyncState{SourceType: kind}

	if lastSearch.Valid {
		t := timezone.FromDB(lastSearch.Time)
		state.LastSearchAt = &t
	}

	if lastSync.Valid {
		t := timezone.FromDB(lastSync.Time)
		state.LastSyncAt = &t
	}

	return state, nil
}

func (s *SQLiteSyncRepository) SetLastSearchAttempt(ctx context.Context, kind excel.SourceType, t time.Time) error {
	return s.setAttempt(ctx, kind, "last_search_at", t)
}

func (s *SQLiteSyncRepository) SetLastSyncAttempt(ctx context.Context, kind excel.SourceType, t time.Time) error {
	return s.setAttempt(ctx, kind, "last_sync_at", t)
}

func (s *SQLiteSyncRepository) setAttempt(ctx context.Context, kind excel.SourceType, column string, t time.Time) error {
	exec := txManager.GetExecutor(ctx, s.db)

	_, err := exec.ExecContext(
		ctx,
		fmt.Sprintf(`
		INSERT INTO excel_sync_state (source_type, %[1]s)
		VALUES (?, ?)
		ON CONFLICT(source_type) DO UPDATE SET %[1]s = excluded.%[1]s
		`, column),
		string(kind),
		timezone.FormatDB(t),
	)
	if err != nil {
		return fmt.Errorf("upsert %s: %w", column, err)
	}

	return nil
}
