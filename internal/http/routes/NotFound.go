package routes

import (
	"log/slog"
	"net/http"

	render "github.com/elias-gill/poliplanner2/internal/render/html"
)

func NotFound(tmplMan *render.TemplateManager) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Path
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		if err := tmplMan.RenderPage(w, "404.html", page); err != nil {
			slog.Error("Cannot render 404 template", "error", err)
		}
	}
}
