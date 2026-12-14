package user

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/elias-gill/poliplanner2/internal/config/timezone"
	txManager "github.com/elias-gill/poliplanner2/internal/infrastructure/persistence/sqlite/tx_manager"
	"github.com/elias-gill/poliplanner2/internal/model/user"
)

type SqliteUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *SqliteUserRepository {
	return &SqliteUserRepository{
		db: db,
	}
}

func (s SqliteUserRepository) Insert(ctx context.Context, u *user.User) error {
	exec := txManager.GetExecutor(ctx, s.db)

	query := `
		INSERT INTO users (username, password, email)
		VALUES (?, ?, ?)
	`
	res, err := exec.ExecContext(ctx, query, u.Username, u.Password, u.Email)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = user.UserID(id)
	return nil
}

func (s *SqliteUserRepository) Save(ctx context.Context, u *user.User) error {
	exec := txManager.GetExecutor(ctx, s.db)

	const query = `
		INSERT INTO users (
			user_id,
			username,
			password,
			email,
			recovery_token_hash,
			recovery_token_expiration,
			recovery_token_used
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			username = excluded.username,
			password = excluded.password,
			email = excluded.email,
			recovery_token_hash = excluded.recovery_token_hash,
			recovery_token_expiration = excluded.recovery_token_expiration,
			recovery_token_used = excluded.recovery_token_used
	`

	_, err := exec.ExecContext(
		ctx,
		query,
		u.ID,
		u.Username,
		u.Password,
		u.Email,
		u.RecoveryTokenHash,
		formatNullableTime(u.RecoveryTokenExpiration),
		u.RecoveryTokenUsed,
	)

	if err != nil {
		return fmt.Errorf("upsert user error: %w", err)
	}

	return nil
}

func (s SqliteUserRepository) Delete(ctx context.Context, userID user.UserID) error {
	exec := txManager.GetExecutor(ctx, s.db)

	_, err := exec.ExecContext(ctx, `DELETE FROM users WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("delete exec error: %w", err)
	}

	return nil
}

func (s SqliteUserRepository) GetByID(ctx context.Context, userID user.UserID) (*user.User, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	u := &user.User{}
	var recoveryExpiration sql.NullTime
	err := exec.QueryRowContext(ctx, `
		SELECT user_id, username, password, email,
		       recovery_token_hash, recovery_token_expiration, recovery_token_used
		FROM users WHERE user_id = ?`, userID).
		Scan(&u.ID, &u.Username, &u.Password, &u.Email,
			&u.RecoveryTokenHash, &recoveryExpiration, &u.RecoveryTokenUsed)

	if err == sql.ErrNoRows {
		slog.Debug("UserID not found", "id", userID)
		return nil, user.ErrUserNotFound
	}
	if err != nil {
		slog.Warn("Database error searching userID", "userID", userID, "error", err)
		return nil, err
	}
	if recoveryExpiration.Valid {
		expiration := timezone.FromDB(recoveryExpiration.Time)
		u.RecoveryTokenExpiration = &expiration
	}
	return u, nil
}

func (s SqliteUserRepository) GetByUsername(ctx context.Context, username string) (*user.User, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	u := &user.User{}
	var recoveryExpiration sql.NullTime
	err := exec.QueryRowContext(ctx, `
		SELECT u.user_id, u.username, u.password, u.email,
		       u.recovery_token_hash, u.recovery_token_expiration, u.recovery_token_used
		FROM users u WHERE u.username = ?`, username).
		Scan(&u.ID, &u.Username, &u.Password, &u.Email,
			&u.RecoveryTokenHash, &recoveryExpiration, &u.RecoveryTokenUsed)

	if err == sql.ErrNoRows {
		slog.Debug("User not found", "username", username)
		return nil, user.ErrUserNotFound
	}
	if err != nil {
		slog.Warn("Database error searching user", "username", username, "error", err)
		return nil, err
	}
	if recoveryExpiration.Valid {
		expiration := timezone.FromDB(recoveryExpiration.Time)
		u.RecoveryTokenExpiration = &expiration
	}
	return u, nil
}

func (s SqliteUserRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	u := &user.User{}
	var recoveryExpiration sql.NullTime
	err := exec.QueryRowContext(ctx, `
		SELECT user_id, username, password, email,
		       recovery_token_hash, recovery_token_expiration, recovery_token_used
		FROM users WHERE email = ?`, email).
		Scan(&u.ID, &u.Username, &u.Password, &u.Email,
			&u.RecoveryTokenHash, &recoveryExpiration, &u.RecoveryTokenUsed)

	if err == sql.ErrNoRows {
		slog.Debug("Email not found", "email", email)
		return nil, user.ErrUserNotFound
	}
	if err != nil {
		slog.Warn("Database error searching email", "email", email, "error", err)
		return nil, err
	}
	if recoveryExpiration.Valid {
		expiration := timezone.FromDB(recoveryExpiration.Time)
		u.RecoveryTokenExpiration = &expiration
	}
	return u, nil
}

func (s SqliteUserRepository) GetByRecoveryToken(ctx context.Context, token string) (*user.User, error) {
	exec := txManager.GetExecutor(ctx, s.db)

	u := &user.User{}
	var recoveryExpiration sql.NullTime
	err := exec.QueryRowContext(ctx, `
		SELECT user_id, username, password, email,
		recovery_token_hash, recovery_token_expiration, recovery_token_used
		FROM users WHERE recovery_token_hash = ?`, token).
		Scan(&u.ID, &u.Username, &u.Password, &u.Email,
			&u.RecoveryTokenHash, &recoveryExpiration, &u.RecoveryTokenUsed)

	if err == sql.ErrNoRows {
		slog.Debug("Token not found", "token", token)
		return nil, user.ErrInvalidToken
	}
	if err != nil {
		slog.Warn("Database error searching token", "token", token, "error", err)
		return nil, err
	}
	if recoveryExpiration.Valid {
		expiration := timezone.FromDB(recoveryExpiration.Time)
		u.RecoveryTokenExpiration = &expiration
	}
	return u, nil
}

func formatNullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}

	return timezone.FormatDB(*t)
}
