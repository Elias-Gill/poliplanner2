package render

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
)

//go:embed all:templates
var auxFsys embed.FS

var fsys fs.FS = func() fs.FS {
	sub, err := fs.Sub(auxFsys, "templates")
	if err != nil {
		panic(err)
	}
	return sub
}()

const defaultLayout = "layouts/base_layout.html"

var (
	ErrTemplateNotRegistered = errors.New("render: template not registered")
	ErrTemplateAlreadyExists = errors.New("render: template already registered")
	ErrTemplateNameRequired  = errors.New("render: template name is required")
	ErrEntryRequired         = errors.New("render: template entry is required")
	ErrTemplateFileRequired  = errors.New("render: at least one file is required")
)

type HTMLRenderer struct {
	templates map[string]pageTemplate
}

type pageTemplate struct {
	tmpl   *template.Template
	layout string
}

type Options struct {
	Files   []string
	Layout  string
	FuncMap template.FuncMap
}

func New() *HTMLRenderer {
	return &HTMLRenderer{
		templates: make(map[string]pageTemplate),
	}
}

// MustRegister parses and registers a page template.
//
// Every page receives:
//   - All shared components under components/.
//   - Its configured layout.
//   - All files specified in Options.Files.
//
// If Layout is empty, defaultLayout is used.
//
// Any configuration or parsing error causes a panic.
// This method should only be called during application initialization.
func (h *HTMLRenderer) MustRegister(key string, opts Options) {
	if key == "" {
		panic(ErrTemplateNameRequired)
	}

	if _, exists := h.templates[key]; exists {
		panic(fmt.Errorf("%w: %q", ErrTemplateAlreadyExists, key))
	}

	if len(opts.Files) == 0 {
		panic(fmt.Errorf("%w: template %q", ErrTemplateFileRequired, key))
	}

	layout := opts.Layout
	if layout == "" {
		layout = defaultLayout
	}

	tmpl := template.New(key).
		Option("missingkey=error").
		Funcs(standardFuncMap()).
		Funcs(opts.FuncMap)

	// Shared components.
	if err := parseComponents(tmpl); err != nil {
		panic(fmt.Errorf("render: parse components for %q: %w", key, err))
	}

	// Page layout.
	if err := parseFile(tmpl, layout); err != nil {
		panic(fmt.Errorf("render: parse layout %q for %q: %w", layout, key, err))
	}

	if tmpl.Lookup(layout) == nil {
		panic(fmt.Errorf("render: layout %q not found for %q", layout, key))
	}

	// Page-specific files.
	for _, file := range opts.Files {
		if err := parseFile(tmpl, file); err != nil {
			panic(fmt.Errorf("render: parse file %q for %q: %w", file, key, err))
		}
	}

	h.templates[key] = pageTemplate{
		tmpl:   tmpl,
		layout: layout,
	}
}

// parseComponents loads every HTML file inside components/,
// including files in nested directories.
func parseComponents(tmpl *template.Template) error {
	return fs.WalkDir(fsys, "layouts/components", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}

		return parseFile(tmpl, path)
	})
}

// parseFile reads and parses a file using its relative path
// as its template name.
func parseFile(tmpl *template.Template, name string) error {
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("read %q: %w", name, err)
	}

	if _, err := tmpl.New(name).Parse(string(content)); err != nil {
		return fmt.Errorf("parse %q: %w", name, err)
	}

	return nil
}

// ==========================================
// Public renderer API
// ==========================================

// Render executes a registered page.
//
// Normal HTTP requests execute the configured layout.
// HTMX requests execute only the specified fragment.
//
// The response is buffered before being written, so template
// execution errors never produce partially rendered HTML.
//
// An empty fragment on an HTMX request is a programming error
// and causes a panic.
func (h *HTMLRenderer) Render(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	key string,
	fragment string,
	data any,
) error {
	htmx := isHtmx(r)

	if htmx && fragment == "" {
		panic(ErrEntryRequired)
	}

	page, ok := h.templates[key]
	if !ok {
		err := fmt.Errorf("%w: %q", ErrTemplateNotRegistered, key)

		slog.Error("render template", "key", key, "error", err)

		writeHTML(w, http.StatusInternalServerError, "No se pudo renderizar la página")
		return err
	}

	var output bytes.Buffer
	var err error

	if htmx {
		err = page.tmpl.ExecuteTemplate(&output, fragment, data)
	} else {
		err = page.tmpl.ExecuteTemplate(&output, page.layout, data)
	}

	if err != nil {
		slog.Error(
			"render template",
			"template", key,
			"fragment", fragment,
			"error", err,
		)

		writeHTML(w, http.StatusInternalServerError, "No se pudo renderizar la página")

		return fmt.Errorf(
			"render: execute template %q, fragment %q: %w",
			key,
			fragment,
			err,
		)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if _, err := output.WriteTo(w); err != nil {
		slog.Error("write rendered template", "template", key, "error", err)
		return fmt.Errorf("render: write response: %w", err)
	}

	return nil
}

// ==========================================
// HTTP helpers
// ==========================================

type Problem struct {
	Message string
	Status  int
}

// Error writes an HTML-escaped error message.
func Error(w http.ResponseWriter, p Problem) {
	status := p.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}

	writeHTML(w, status, p.Message)
}

// Redirect handles both normal HTTP and HTMX redirects.
func Redirect(w http.ResponseWriter, r *http.Request, target string) {
	if isHtmx(r) {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, target, http.StatusSeeOther)
}

// ==========================================
// Utility functions
// ==========================================

func writeHTML(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	_, _ = fmt.Fprint(w, html.EscapeString(message))
}

func isHtmx(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// ==========================================
// Template functions
// ==========================================

func standardFuncMap() template.FuncMap {
	marshalJSON := func(v any) (template.JS, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}

		return template.JS(b), nil
	}

	return template.FuncMap{
		"TitleCase": func(s string) string {
			if s == "" {
				return s
			}

			r := []rune(s)
			return strings.ToUpper(string(r[0])) + string(r[1:])
		},

		"MarshallJson": marshalJSON,
		"MarshalJSON":  marshalJSON,

		"js": func(s string) template.JS {
			return template.JS(template.JSEscapeString(s))
		},

		"navTools":  NavTools,
		"navGuides": NavGuides,

		"dict": func(values ...any) (map[string]any, error) {
			if len(values)%2 != 0 {
				return nil, errors.New("dict: expected an even number of arguments")
			}

			result := make(map[string]any, len(values)/2)

			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: argument %d must be a string", i)
				}

				result[key] = values[i+1]
			}

			return result, nil
		},
	}
}
