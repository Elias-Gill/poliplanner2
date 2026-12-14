package routes

import (
	"net/http"

	"github.com/elias-gill/poliplanner2/internal/config"
	services "github.com/elias-gill/poliplanner2/internal/service"

	"github.com/go-chi/chi/v5"

	"github.com/elias-gill/poliplanner2/internal/http/middleware"
	"github.com/elias-gill/poliplanner2/internal/http/routes/auth"
	"github.com/elias-gill/poliplanner2/internal/http/routes/dashboard"
	"github.com/elias-gill/poliplanner2/internal/http/routes/excel"
	"github.com/elias-gill/poliplanner2/internal/http/routes/guides"
	"github.com/elias-gill/poliplanner2/internal/http/routes/news"
	"github.com/elias-gill/poliplanner2/internal/http/routes/schedules"
	"github.com/elias-gill/poliplanner2/internal/http/routes/tools"
	"github.com/elias-gill/poliplanner2/internal/http/routes/user"
)

// Init builds, configs middlewares, and maps all the routes for the application.
func Init(srvs *services.AppServices, cfg *config.Config) (chi.Router, error) {
	r := chi.NewRouter()
	r.Use(middleware.HeadAsGet)

	r.Mount("/", auth.NewHandler(
		srvs.UserService,
		srvs.SessionService,
		srvs.EmailService,
		cfg.Security.SecureHTTP,
	).Route())

	// Misc routes
	r.Mount("/tools", tools.NewHandler(
		srvs.CareerService,
		srvs.CurriculumService,
		srvs.CourseService,
		srvs.TeacherService,
		srvs.ExcelService,
		srvs.SyncService,
	).Route())
	r.Mount("/excel", excel.NewHandler(
		srvs.ExcelService,
		srvs.SyncService,
		cfg.Security.UpdateKey,
		cfg.Excel.ScraperTimeout,
	).Route())
	r.Mount("/guides", guides.NewHandler().Route())
	r.Mount("/news", news.NewHandler().Route())

	// Static files and assets mapping
	staticDir := http.Dir(cfg.Paths.AssetsDir)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(staticDir)))
	r.Handle("/sitemap.xml", http.FileServer(staticDir))
	r.Handle("/robots.txt", http.FileServer(staticDir))
	r.Handle("/service_worker.js", http.FileServer(staticDir))
	r.Handle("/favicon.ico", http.FileServer(staticDir))
	r.Handle("/googleb33441bbb10c2850.html", http.FileServer(staticDir))

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.NewSessionMiddleware(srvs.SessionService))

		r.Mount("/schedule", schedules.NewHandler(
			srvs.ScheduleService,
			srvs.CareerService,
			srvs.CourseService,
			srvs.CurriculumService,
			cfg.Security.SecureHTTP,
		).Route())

		r.Mount("/user", user.NewHandler(srvs.SessionService).Route())

		r.Mount("/dashboard", dashboard.NewHandler(
			srvs.ScheduleService,
			srvs.AgendaService,
			srvs.CourseService,
			srvs.ExcelService,
			cfg.Security.SecureHTTP,
		).Route())
	})

	// Fallback 404 handler
	r.NotFound(NotFound())

	return r, nil
}
