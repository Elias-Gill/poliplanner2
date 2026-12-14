package routes

import (
	"log/slog"
	"net/http"

	render "github.com/elias-gill/poliplanner2/internal/render/html"
)

func NotFound() func(w http.ResponseWriter, r *http.Request) {
	tmpl := render.New()
	tmpl.MustRegister("404", render.Options{Files: []string{"pages/404.html"}})

	return func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Path
		if err := tmpl.Render(w, r, http.StatusNotFound, "404", "", page); err != nil {
			slog.Error("Cannot render 404 template", "error", err)
		}
	}
}
