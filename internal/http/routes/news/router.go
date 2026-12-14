package news

import (
	"log/slog"
	"net/http"

	render "github.com/elias-gill/poliplanner2/internal/render/html"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	tmpl *render.HTMLRenderer
}

func NewHandler() *Handler {
	tmpl := render.New()
	tmpl.MustRegister("limpieza_secciones_fantasma", render.Options{
		Files: []string{"pages/news/limpieza_secciones_fantasma.html"},
	})
	tmpl.MustRegister("encuesta_conformidad", render.Options{
		Files: []string{"pages/news/encuesta_conformidad.html"},
	})

	return &Handler{
		tmpl: tmpl,
	}
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		render.Redirect(w, r, "/")
	})

	r.Get("/limpieza_secciones_fantasma", h.limpieza)
	r.Get("/encuesta_conformidad", h.encuestaConformidad)

	return r
}

func (h *Handler) limpieza(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "limpieza_secciones_fantasma", "", nil); err != nil {
		slog.Error("Cannot render news template", "error", err)
	}
}

func (h *Handler) encuestaConformidad(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "encuesta_conformidad", "", nil); err != nil {
		slog.Error("Cannot render survey news template", "error", err)
	}
}
