package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/elias-gill/poliplanner2/internal/config"
	"github.com/elias-gill/poliplanner2/internal/http/routes"
	"github.com/elias-gill/poliplanner2/internal/infrastructure/persistence"
	"github.com/elias-gill/poliplanner2/logger"

	services "github.com/elias-gill/poliplanner2/internal/service"

	"github.com/elias-gill/poliplanner2/internal/infrastructure/persistence/sqlite"
)

func main() {
	slog.Info("Loading env configurations")
	cfg, err := config.Init()
	if err != nil {
		slog.Error("Config load has errors", "err", err.Error())
		return
	}

	logger.Setup(logger.Options{
		Level:      cfg.Logging.Level,
		File:       cfg.Logging.File,
		MaxMB:      cfg.Logging.MaxMB,
		MaxAgeDays: cfg.Logging.MaxAgeDays,
		MaxBackups: cfg.Logging.MaxBackups,
	})
	slog.Info("Logger initialized",
		"level", cfg.Logging.Level,
		"log_file", cfg.Logging.File,
		"max_size_mb", cfg.Logging.MaxMB,
		"max_age_days", cfg.Logging.MaxAgeDays,
	)

	slog.Info("Initializing db")
	conn, err := persistence.ConnectDB(cfg.Database.URL)
	if err != nil {
		slog.Error("Cannot connect to database", "error", err)
		os.Exit(1)
	}
	defer conn.CloseDB()

	slog.Info("Running migrations")
	err = persistence.RunMigrations(cfg.Database.URL, cfg.Database.MigrationsDir)
	if err != nil {
		slog.Error("Error running migrations", "error", err)
		os.Exit(1)
	}

	// Instantiate repositories
	sqliteStore := sqlite.NewSQLiteStorage(conn.GetConnection())

	// Start services
	servs := services.NewAppServices(services.RepositoriesInput{
		ExcelRepo:      sqliteStore.ExcelRepo,
		SyncRepo:       sqliteStore.SyncRepo,
		CourseRepo:     sqliteStore.CourseRepo,
		TeacherRepo:    sqliteStore.TeacherRepo,
		CurriculumRepo: sqliteStore.CurriculumRepo,
		PeriodRepo:     sqliteStore.PeriodRepo,
		SubjectRepo:    sqliteStore.SubjectRepo,
		CareerRepo:     sqliteStore.CareerRepo,
		LaboratoryRepo: sqliteStore.LaboratoryRepo,
		AuthRepo:       sqliteStore.AuthRepo,
		UserRepo:       sqliteStore.UserRepo,
		ScheduleRepo:   sqliteStore.ScheduleRepo,
		AgendaRepo:     sqliteStore.AgendaRepo,
		TxManager:      sqliteStore.TxManager,
	}, services.AppConfig{
		GoogleAPIKey: cfg.Excel.GoogleAPIKey,
		EmailAPIKey:  cfg.Email.APIKey,
		LayoutsDir:   cfg.Paths.ExcelParsingLayoutsDir,
		MetadataDir:  cfg.Paths.MetadataDir,
	})

	// Setup http routers
	r, err := routes.InitRouters(servs, cfg)
	if err != nil {
		slog.Error("Cannot initialize chi router", "error", err)
		os.Exit(1)
	}

	// Auto import new excel versions on startup (concurrently)
	go func() {
		// 30 seconds has to be more than enough, even when google drive is slow
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Excel.ScraperTimeout)
		defer cancel()
		// The result of this operation is irrelevant
		servs.SyncService.AutoSync(ctx)
	}()

	// Start Server
	slog.Info("Server is running", "addr", cfg.Server.Addr)
	err = http.ListenAndServe(cfg.Server.Addr, r)
	if err != nil {
		slog.Error("Error running http server", "error", err)
		os.Exit(1)
	}
}
