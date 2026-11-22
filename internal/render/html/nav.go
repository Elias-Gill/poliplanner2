package render

import "html/template"

// NavEntry is a single tool or guide shown across the app navigation.
type NavEntry struct {
	Href        string
	Title       string
	Description string
	Icon        template.HTML
}

// NavTools returns the available tools in display order.
func NavTools() []NavEntry {
	return []NavEntry{
		{
			Href:        "/tools/calculator",
			Title:       "Calculadora de notas",
			Description: "Simulá promedios y calculá qué puntaje necesitás para habilitar finales.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M9 7h6m-6 4h.01M9 15h.01M13 11h2M13 15h2M6 3h12a1 1 0 011 1v16a1 1 0 01-1 1H6a1 1 0 01-1-1V4a1 1 0 011-1z" />`),
		},
		{
			Href:        "/tools/interactive_graph",
			Title:       "Malla curricular",
			Description: "Explorá materias, prerrequisitos y correlatividades en un gráfico navegable.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M4 6h4v4H4V6zm12 0h4v4h-4V6zM10 14h4v4h-4v-4zM8 8h8M6 10v2a2 2 0 002 2h1M18 10v2a2 2 0 01-2 2h-1" />`),
		},
		{
			Href:        "/tools/course-offering-history",
			Title:       "Historial de secciones",
			Description: "Seguí la evolución de secciones, docentes y exámenes por periodo.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />`),
		},
		{
			Href:        "/tools/teacher-history",
			Title:       "Historial de docentes",
			Description: "Buscá un docente y revisá qué materias y secciones dictó.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />`),
		},
		{
			Href:        "/tools/excel-list",
			Title:       "Planillas Excel",
			Description: "Consultá las planillas oficiales usadas como fuente de datos.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />`),
		},
	}
}

// NavGuides returns the available guides in display order.
func NavGuides() []NavEntry {
	return []NavEntry{
		{
			Href:        "/guides/manual_del_bicho",
			Title:       "Manual del Bicho",
			Description: "Lo básico para no perderte en tu primer año: materias, exámenes y extensión.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />`),
		},
		{
			Href:        "/guides/calculo_notas",
			Title:       "Cálculo de notas",
			Description: "Promedios de parciales, promedio ponderado y habilitación a finales.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />`),
		},
		{
			Href:        "/guides/tramites_academicos",
			Title:       "Trámites académicos",
			Description: "Inscripciones, certificados, homologaciones y solicitudes oficiales.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />`),
		},
		{
			Href:        "/guides/actualizaciones",
			Title:       "Actualizaciones",
			Description: "Cambios, mejoras y novedades de cada versión de PoliPlanner.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />`),
		},
		{
			Href:        "/guides/about",
			Title:       "Sobre PoliPlanner",
			Description: "Por qué se creó la herramienta, quiénes colaboraron y cómo sumarte.",
			Icon:        template.HTML(`<path stroke-linecap="round" stroke-linejoin="round" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />`),
		},
	}
}
