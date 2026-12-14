package guides

import (
	"log/slog"
	"net/http"

	render "github.com/elias-gill/poliplanner2/internal/render/html"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	renderer *render.HTMLRenderer
}

func NewHandler() *Handler {
	r := render.New()
	r.MustRegister("index", render.Options{Files: []string{"pages/guides/index.html"}})
	r.MustRegister("calculo_notas", render.Options{Files: []string{"pages/guides/calculo_notas.html"}})
	r.MustRegister("tramites_academicos", render.Options{Files: []string{"pages/guides/tramites_academicos.html"}})
	r.MustRegister("about", render.Options{Files: []string{"pages/guides/about.html"}})
	r.MustRegister("manual_del_bicho", render.Options{Files: []string{"pages/guides/manual_del_bicho.html"}})
	r.MustRegister("actualizaciones", render.Options{Files: []string{"pages/guides/actualizaciones.html"}})

	return &Handler{
		renderer: r,
	}
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/calculo_notas", h.calculoNotas)
	r.Get("/tramites_academicos", h.tramites)
	r.Get("/about", h.about)
	r.Get("/manual_del_bicho", h.manualDelBicho)
	r.Get("/actualizaciones", h.news)
	r.Get("/", h.index)

	return r
}

// ======================================
// =         Handlers HTTP              =
// ======================================

func (h *Handler) calculoNotas(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "calculo_notas", "", nil); err != nil {
		slog.Error("Cannot render calculo_notas template", "error", err)
	}
}

func (h *Handler) tramites(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "tramites_academicos", "", nil); err != nil {
		slog.Error("Cannot render tramites_academicos template", "error", err)
	}
}

func (h *Handler) about(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "about", "", nil); err != nil {
		slog.Error("Cannot render about template", "error", err)
	}
}

func (h *Handler) manualDelBicho(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "manual_del_bicho", "", nil); err != nil {
		slog.Error("Cannot render manual_del_bicho template", "error", err)
	}
}

func (h *Handler) news(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "actualizaciones", "", nil); err != nil {
		slog.Error("Cannot render news template", "error", err)
	}
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, r, http.StatusOK, "index", "", nil); err != nil {
		slog.Error("Cannot render guides index template", "error", err)
	}
}
