package user

import (
	"log/slog"
	"net/http"

	utils "github.com/elias-gill/poliplanner2/internal/http"
	"github.com/elias-gill/poliplanner2/internal/http/cookie"
	render "github.com/elias-gill/poliplanner2/internal/render/html"
	"github.com/elias-gill/poliplanner2/internal/service/auth"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	tmpl *render.HTMLRenderer
	auth *auth.SessionService
}

func NewHandler(
	authManager *auth.SessionService,
) *Handler {
	tmpl := render.New()
	tmpl.MustRegister("index", render.Options{Files: []string{"pages/user/index.html"}})

	return &Handler{
		tmpl: tmpl,
		auth: authManager,
	}
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.index)

	r.Post("/logout", h.logout)

	return r
}

// ======================================
// =         Handlers HTTP              =
// ======================================

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "", nil); err != nil {
		slog.Error("Cannot render user_index template", "error", err)
	}
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	// NOTE: user session is garanted by the session middleware to exist for
	// protected endpoints.
	session := utils.MustExtractUserSession(r)
	h.auth.Logout(r.Context(), session.ID)

	// Clear the session cookie to invalidate the session client side anyways
	cookie.ClearSessionCookie(w)

	render.Redirect(w, r, "/login")
}
