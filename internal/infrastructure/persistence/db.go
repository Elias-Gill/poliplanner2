package persistence

import (
	"database/sql"
	"fmt"

	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

type DbConnection struct {
	db *sql.DB
}

func ConnectDB(dbURL string) (*DbConnection, error) {
	slog.Info("Initializing database connection", "url", dbURL)

	// Open database file connection
	db, err := sql.Open("sqlite3", dbURL)
	if err != nil {
		return nil, fmt.Errorf("error opening db: %w", err)
	}
	slog.Debug("Database connection established successfully")

	slog.Debug("Configuring WAL mode for SQLite")
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, fmt.Errorf("enable WAL: %v", err)
	}
	slog.Debug("WAL mode enabled successfully")

	slog.Debug("Enabling foreign keys support for SQLite")
	if _, err := db.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		return nil, fmt.Errorf("enable foreign keys: %v", err)
	}
	slog.Debug("Foreign keys enabled successfully")

	return &DbConnection{db: db}, err
}

func RunMigrations(dbURL, migrationsDir string) error {
	databaseURL := "sqlite3://file:" + dbURL + "?cache=shared&mode=rwc"
	slog.Debug("Running database migrations", "migrations_dir", migrationsDir)

	slog.Debug("Creating migration instance", "source", "file://"+migrationsDir)

	m, err := migrate.New("file://"+migrationsDir, databaseURL)
	if err != nil {
		return fmt.Errorf("error creating 'migrate' instance: %v", err)
	}
	defer m.Close()

	// Get current version (before applying)
	prevVersion, _, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("failed to get current migration version: %v", err)
	}

	// Apply all pending migrations
	upErr := m.Up()

	// Get version after Up() (even if Up() returned error)
	newVersion, _, verr := m.Version()
	if verr != nil && verr != migrate.ErrNilVersion {
		return fmt.Errorf("failed to get migration version after Up(): %v", verr)
	}

	// Log all applied migrations step by step
	if newVersion > prevVersion {
		for v := prevVersion + 1; v <= newVersion; v++ {
			slog.Info("Applied migration", "version", v)
		}
	} else {
		slog.Info("No migrations applied - database is up to date")
	}

	// If Up() returned error, report it now
	if upErr != nil && upErr != migrate.ErrNoChange {
		return fmt.Errorf("migration failed after applying version %d: %w", newVersion, upErr)
	}

	return nil
}

func (d *DbConnection) GetConnection() *sql.DB {
	return d.db
}

func (d *DbConnection) CloseDB() {
	if d.db != nil {
		if err := d.db.Close(); err != nil {
			slog.Error("Error closing database connection", "error", err)
		} else {
			slog.Debug("Database connection closed successfully")
		}
	} else {
		slog.Debug("Database connection was already closed or never initialized")
	}
}
