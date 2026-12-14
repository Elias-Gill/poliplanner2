package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/elias-gill/poliplanner2/internal/config/timezone"
	txManager "github.com/elias-gill/poliplanner2/internal/infrastructure/persistence/sqlite/tx_manager"
	"github.com/elias-gill/poliplanner2/internal/model/auth"
)

type SqliteAuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *SqliteAuthRepository {
	return &SqliteAuthRepository{
		db: db,
	}
}

func (s SqliteAuthRepository) Get(ctx context.Context, token auth.SessionID) (*auth.Session, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	const query = `
		SELECT 
			session_token,
			user_id,
			created_at,
			expires_at,
			last_used_at
		FROM user_sessions
		WHERE session_token = ?
	`

	row := exec.QueryRowContext(ctx, query, token)

	var ses auth.Session
	var sessionToken string
	var createdAt, expiresAt, lastUsedAt sql.NullTime

	err := row.Scan(
		&sessionToken,
		&ses.User,
		&createdAt,
		&expiresAt,
		&lastUsedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// No token found, but no error too
			return nil, nil
		}
		return nil, err
	}

	ses.ID = auth.SessionID(sessionToken)

	if createdAt.Valid {
		ses.CreatedAt = timezone.FromDB(createdAt.Time)
	}
	if expiresAt.Valid {
		ses.Expiration = timezone.FromDB(expiresAt.Time)
	}
	if lastUsedAt.Valid {
		ses.LastUse = timezone.FromDB(lastUsedAt.Time)
	}

	return &ses, nil
}

func (s SqliteAuthRepository) Save(ctx context.Context, ses *auth.Session) error {
	exec := txManager.GetExecutor(ctx, s.db)

	const query = `
		INSERT INTO user_sessions (
			session_token,
			user_id,
			expires_at,
			created_at,
			last_used_at
		) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(session_token) DO UPDATE SET
			user_id = excluded.user_id,
			expires_at = excluded.expires_at,
			created_at = excluded.created_at,
			last_used_at = excluded.last_used_at
	`

	_, err := exec.ExecContext(
		ctx,
		query,
		ses.ID,
		ses.User,
		timezone.FormatDB(ses.Expiration),
		timezone.FormatDB(ses.CreatedAt),
		timezone.FormatDB(ses.LastUse),
	)

	return err
}

func (s SqliteAuthRepository) Delete(ctx context.Context, token auth.SessionID) error {
	exec := txManager.GetExecutor(ctx, s.db)

	const query = `
		DELETE FROM user_sessions
		WHERE session_token = ?
	`

	_, err := exec.ExecContext(ctx, query, token)
	return err
}
