package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/elias-gill/poliplanner2/internal/http/cookie"
	authModel "github.com/elias-gill/poliplanner2/internal/model/auth"
	userModel "github.com/elias-gill/poliplanner2/internal/model/user"
	"github.com/elias-gill/poliplanner2/internal/render/html"
	"github.com/elias-gill/poliplanner2/internal/service/auth"
	"github.com/elias-gill/poliplanner2/internal/service/email"
	userService "github.com/elias-gill/poliplanner2/internal/service/user"
	"github.com/go-chi/chi/v5"
	"log/slog"
)

type Handler struct {
	tmpl         *render.HTMLRenderer
	userService  *userService.UserService
	authService  *auth.SessionService
	emailService *email.EmailSender
	secureHTTP   bool
}

func NewHandler(
	userService *userService.UserService,
	authService *auth.SessionService,
	emailService *email.EmailSender,
	secureHTTP bool,
) *Handler {
	tmpl := render.New()

	tmpl.MustRegister("500", render.Options{Files: []string{"pages/500.html"}})
	tmpl.MustRegister("bad_form", render.Options{Files: []string{"pages/bad_form.html"}})
	tmpl.MustRegister("permission_denied", render.Options{Files: []string{"pages/permission_denied.html"}})
	tmpl.MustRegister("landing", render.Options{
		Layout: "layouts/landing_layout.html",
		Files:  []string{"pages/landing.html"},
	})

	authFiles := []string{
		"pages/auth/fragments/alert.html",
		"pages/auth/fragments/auth_heading.html",
		"pages/auth/fragments/auth_ornaments.html",
	}
	tmpl.MustRegister("login", render.Options{Files: append([]string{"pages/auth/login.html"}, authFiles...)})
	tmpl.MustRegister("signup", render.Options{Files: append([]string{"pages/auth/signup.html"}, authFiles...)})
	tmpl.MustRegister("password_recovery", render.Options{Files: append([]string{"pages/auth/password-recovery.html"}, authFiles...)})
	tmpl.MustRegister("password_recovery_commit", render.Options{Files: append([]string{"pages/auth/password-recovery-commit.html"}, authFiles...)})

	return &Handler{
		tmpl:         tmpl,
		userService:  userService,
		authService:  authService,
		emailService: emailService,
		secureHTTP:   secureHTTP,
	}
}

type loginPageData struct {
	Redirect string
	Error    string
	Success  string
	Username string
}

type signupPageData struct {
	Username string
	Email    string
	Error    string
	Success  string
}

type passwordRecoveryPageData struct {
	Error   string
	Success string
	Email   string
}

type passwordRecoveryCommitPageData struct {
	Token   string
	Error   string
	Success string
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.homePage)

	r.Get("/500", func(w http.ResponseWriter, r *http.Request) {
		if err := h.tmpl.Render(w, r, http.StatusOK, "500", "", nil); err != nil {
			slog.Error("Cannot render 500 template", "error", err)
		}
	})

	r.Get("/bad_form", func(w http.ResponseWriter, r *http.Request) {
		if err := h.tmpl.Render(w, r, http.StatusOK, "bad_form", "", nil); err != nil {
			slog.Error("Cannot render bad_form template", "error", err)
		}
	})

	r.Get("/permission_denied", func(w http.ResponseWriter, r *http.Request) {
		if err := h.tmpl.Render(w, r, http.StatusOK, "permission_denied", "", nil); err != nil {
			slog.Error("Cannot render permission_denied template", "error", err)
		}
	})

	r.Get("/login", h.loginPage)
	r.Post("/login", h.login)

	// REFACTOR: plantearme si no deberian de estar en user por ejemplo
	r.Get("/signup", h.signupPage)
	r.Post("/signup", h.signup)

	r.Get("/password-recovery", h.passwordRecoveryPage)
	r.Post("/password-recovery", h.passwordRecovery)

	r.Get("/password-recovery/{token}", h.passwordRecoveryCommitPage)
	r.Post("/password-recovery/{token}", h.passwordRecoveryCommit)

	return r
}

// ======================================
// =         Handlers HTTP              =
// ======================================

// homePage renders the public landing page. Logged in users are redirected
// straight to the dashboard.
func (h *Handler) homePage(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookie.SessionIDCookie); err == nil {
		if _, err := h.authService.ValidateSession(r.Context(), authModel.SessionID(c.Value)); err == nil {
			render.Redirect(w, r, "/dashboard")
			return
		}
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "landing", "", nil); err != nil {
		slog.Error("Cannot render landing template", "error", err)
	}
}

func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	data := loginPageData{
		Redirect: r.URL.Query().Get("redirect"),
		Error:    "",
		Username: "",
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "login", "", data); err != nil {
		slog.Error("Cannot render login template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	redirect := r.URL.Query().Get("redirect")
	if redirect == "" {
		redirect = "/dashboard"
	}

	session, err := h.authService.Login(r.Context(), username, password)
	if err != nil {
		data := loginPageData{
			Redirect: redirect,
			Username: username,
			Error:    "Usuario o contraseña incorrectos",
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "login", "", data); err != nil {
			slog.Error("Cannot render login template", "error", err)
		}
		return
	}

	// Successful login
	cookie.SetSessionCookie(w, session.ID, h.secureHTTP)
	render.Redirect(w, r, redirect)
}

func (h *Handler) signupPage(w http.ResponseWriter, r *http.Request) {
	data := signupPageData{
		Username: "",
		Email:    "",
		Error:    "",
		Success:  "",
	}
	if err := h.tmpl.Render(w, r, http.StatusOK, "signup", "", data); err != nil {
		slog.Error("Cannot render signup template", "error", err)
	}
}

func (h *Handler) signup(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		data := signupPageData{
			Error: "Error al procesar el formulario",
		}

		err := h.tmpl.Render(w, r, http.StatusOK, "signup", "", data)
		if err != nil {
			slog.Error("Cannot render signup template", "error", err)
		}

		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))

	// Validate that passwords are equal
	password := strings.TrimSpace(r.Form.Get("password"))
	confirm := strings.TrimSpace(r.Form.Get("confirm_password"))

	if password != confirm {
		data := signupPageData{
			Username: username,
			Email:    email,
			Error:    "Las contraseñas no coinciden",
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "signup", "", data); err != nil {
			slog.Error("Cannot render signup template", "error", err)
		}
		return
	}

	err := h.userService.CreateUser(r.Context(), username, email, password)
	if err != nil {
		var msg string
		if errors.Is(err, userModel.ErrUsernameTaken) {
			msg = "Este nombre de usuario ya está en uso"
		} else if errors.Is(err, userModel.ErrEmailTaken) {
			msg = "Este correo electrónico ya está registrado"
		} else {
			msg = "Ocurrió un error inesperado"
		}

		data := signupPageData{
			Username: username,
			Email:    email,
			Error:    msg,
		}

		err := h.tmpl.Render(w, r, http.StatusOK, "signup", "", data)
		if err != nil {
			slog.Error("Cannot render signup template", "error", err)
		}

		return
	}

	data := signupPageData{
		Success: "¡Cuenta creada correctamente! Ya puedes iniciar sesión.",
	}
	if err := h.tmpl.Render(w, r, http.StatusOK, "signup", "", data); err != nil {
		slog.Error("Cannot render signup template", "error", err)
	}
}

func (h *Handler) passwordRecoveryPage(w http.ResponseWriter, r *http.Request) {
	data := passwordRecoveryPageData{
		Error:   "",
		Success: "",
		Email:   "",
	}
	err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data)
	if err != nil {
		slog.Error("Cannot load recovery template", "error", err)
		render.Redirect(w, r, "/500")
	}
}

func (h *Handler) passwordRecovery(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		data := passwordRecoveryPageData{
			Error: "Error al procesar el formulario",
			Email: r.Form.Get("email"),
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data); err != nil {
			slog.Error("Cannot render recovery template", "error", err)
		}
		return
	}

	email := strings.TrimSpace(r.Form.Get("email"))
	token, err := h.userService.StartPasswordRecovery(r.Context(), email)
	if err != nil {
		var msg string
		if ve, ok := err.(userModel.ValidationError); ok && ve.Field == "email" {
			msg = ve.Message
		} else {
			msg = "Ocurrió un error al procesar tu solicitud. Inténtalo nuevamente."
		}

		data := passwordRecoveryPageData{
			Error: msg,
			Email: email,
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data); err != nil {
			slog.Error("Cannot render recovery template", "error", err)
		}
		return
	}

	if token == "" {
		data := passwordRecoveryPageData{
			Success: "Si el correo existe, te hemos enviado un enlace de recuperación.",
			Email:   email,
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data); err != nil {
			slog.Error("Cannot render recovery template", "error", err)
		}
		return
	}

	if err := h.emailService.SendRecoveryEmail(email, token); err != nil {
		slog.Error("Failed to send recovery email", "error", err)
		data := passwordRecoveryPageData{
			Error: "Hubo un problema al enviar el correo. Por favor intenta nuevamente más tarde.",
			Email: email,
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data); err != nil {
			slog.Error("Cannot render recovery template", "error", err)
		}
		return
	}

	data := passwordRecoveryPageData{
		Success: "Si el correo existe, te hemos enviado un enlace de recuperación.",
		Email:   email,
	}
	if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery", "", data); err != nil {
		slog.Error("Cannot render recovery template", "error", err)
	}
}

func (h *Handler) passwordRecoveryCommitPage(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		render.Redirect(w, r, "/500")
		return
	}

	data := passwordRecoveryCommitPageData{
		Token:   token,
		Error:   "",
		Success: "",
	}
	if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
		slog.Error("Cannot render password recovery commit template", "error", err)
	}
}

func (h *Handler) passwordRecoveryCommit(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		data := passwordRecoveryCommitPageData{
			Token: token,
			Error: "Token inválido",
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
			slog.Error("Cannot render password recovery commit template", "error", err)
		}
		return
	}

	if err := r.ParseForm(); err != nil {
		data := passwordRecoveryCommitPageData{
			Token: token,
			Error: "Error al procesar el formulario",
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
			slog.Error("Cannot render password recovery commit template", "error", err)
		}
		return
	}

	// Validate that passwords are equal
	password := strings.TrimSpace(r.Form.Get("password"))
	confirm := strings.TrimSpace(r.Form.Get("confirm_password"))

	if password != confirm {
		data := passwordRecoveryCommitPageData{
			Token: token,
			Error: "Las contraseñas no coinciden",
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
			slog.Error("Cannot render password recovery commit template", "error", err)
		}
		return
	}

	// Commit password change
	err := h.userService.CommitPasswordRecovery(r.Context(), token, password)
	if err != nil {
		var msg string
		if ve, ok := err.(userModel.ValidationError); ok {
			msg = ve.Message
		} else if errors.Is(err, userModel.ErrInvalidToken) {
			msg = "El enlace es inválido o ha expirado"
		} else {
			msg = "No se pudo actualizar la contraseña"
		}

		data := passwordRecoveryCommitPageData{
			Token: token,
			Error: msg,
		}
		if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
			slog.Error("Cannot render password recovery commit template", "error", err)
		}
		return
	}

	data := passwordRecoveryCommitPageData{
		Token:   token,
		Success: "¡Contraseña actualizada correctamente! Ya puedes iniciar sesión.",
	}
	if err := h.tmpl.Render(w, r, http.StatusOK, "password_recovery_commit", "", data); err != nil {
		slog.Error("Cannot render password recovery commit template", "error", err)
	}
}
