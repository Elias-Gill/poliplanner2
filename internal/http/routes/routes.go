package routes

import (
	"fmt"
	"net/http"

	"github.com/elias-gill/poliplanner2/internal/config"
	services "github.com/elias-gill/poliplanner2/internal/service"

	"github.com/go-chi/chi/v5"

	render "github.com/elias-gill/poliplanner2/internal/render/html"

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

// initRouter builds, configs middlewares, and maps all the routes for the application.
func InitRouters(srvs *services.AppServices, cfg *config.Config) (chi.Router, error) {
	// Start template manager
	tmplManager, err := render.NewTemplateManager(cfg.Paths.TemplatesDir)
	if err != nil {
		return nil, fmt.Errorf("Error al cargar las plantillas: %w", err)
	}

	r := chi.NewRouter()

	// Register middlewares
	r.Use(middleware.HeadAsGet)
	r.Use(middleware.NewSessionMiddleware(srvs.SessionService))

	r.Mount("/", auth.NewHandler(tmplManager, srvs.UserService, srvs.SessionService, srvs.EmailService, cfg.Security.SecureHTTP).Routes())

	r.Mount("/dashboard", dashboard.NewHandler(tmplManager, srvs.ScheduleService, srvs.AgendaService, srvs.CourseService, srvs.ExcelService, cfg.Security.SecureHTTP).Routes())

	r.Mount("/schedule", schedules.NewHandler(
		tmplManager,
		srvs.ScheduleService,
		srvs.CareerService,
		srvs.CourseService,
		srvs.CurriculumService,
		cfg.Security.SecureHTTP,
	).Routes())

	r.Mount("/user", user.NewHandler(tmplManager, srvs.SessionService).Routes())

	// Misc routers
	r.Mount("/tools", tools.NewHandler(tmplManager, srvs.CareerService, srvs.CurriculumService, srvs.CourseService, srvs.TeacherService, srvs.ExcelService, srvs.SyncService).Routes())
	r.Mount("/guides", guides.NewHandler(tmplManager).Routes())

	r.Mount("/news", news.NewHandler(tmplManager).Routes())

	// Admin routers
	r.Mount("/excel", excel.NewHandler(tmplManager, srvs.ExcelService, srvs.SyncService, cfg.Security.UpdateKey, cfg.Excel.ScraperTimeout).Routes())

	// Static files and assets mapping
	staticDir := http.Dir(cfg.Paths.AssetsDir)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(staticDir)))
	r.Handle("/sitemap.xml", http.FileServer(staticDir))
	r.Handle("/robots.txt", http.FileServer(staticDir))
	r.Handle("/service_worker.js", http.FileServer(staticDir))
	r.Handle("/favicon.ico", http.FileServer(staticDir))
	r.Handle("/googleb33441bbb10c2850.html", http.FileServer(staticDir))

	// Fallback 404 handler
	r.NotFound(NotFound(tmplManager))

	return r, nil
}
