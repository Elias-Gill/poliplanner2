package tools

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	academicModel "github.com/elias-gill/poliplanner2/internal/model/academic"
	excelModel "github.com/elias-gill/poliplanner2/internal/model/excel"
	render "github.com/elias-gill/poliplanner2/internal/render/html"
	academicSrv "github.com/elias-gill/poliplanner2/internal/service/academic"
	excelSrv "github.com/elias-gill/poliplanner2/internal/service/excel"
	"github.com/go-chi/chi/v5"
	"log/slog"
)

// excelVersionsLimit caps how many versions are listed per source type.
const excelVersionsLimit = 8

type excelListPageData struct {
	Versions []*excelModel.SheetVersion
	LastSync *time.Time
	IsLab    bool
}

type courseOfferingHistoryPageData struct {
	Careers  []*academicModel.Career
	Subjects []academicModel.CurriculumSubjectItem
}

type subjectsSelectData struct {
	Subjects []academicModel.CurriculumSubjectItem
}

type timelineData struct {
	History []academicModel.CourseHistoryEntry
}

type teacherHistoryPageData struct {
	Teachers []academicModel.Teacher
}

type teacherTimelineData struct {
	History []academicModel.TeacherHistoricEntry
}

type Handler struct {
	tmpl              *render.HTMLRenderer
	careerService     *academicSrv.CareerService
	curriculumService *academicSrv.CurriculumService
	courseService     *academicSrv.CourseService
	teacherService    *academicSrv.TeacherService
	excelService      *excelSrv.ExcelService
	syncService       *excelSrv.SyncService
}

func NewHandler(
	careerSrv *academicSrv.CareerService,
	currSrv *academicSrv.CurriculumService,
	courseSrv *academicSrv.CourseService,
	teacherSrv *academicSrv.TeacherService,
	excelService *excelSrv.ExcelService,
	syncService *excelSrv.SyncService,
) *Handler {
	r := render.New()
	r.MustRegister("index", render.Options{Files: []string{"pages/tools/index.html"}})
	r.MustRegister("calculator", render.Options{Files: []string{"pages/tools/calculator.html"}})
	r.MustRegister("interactive_graph", render.Options{Files: []string{"pages/tools/interactive_graph.html"}})
	r.MustRegister("excel_list", render.Options{Files: []string{"pages/tools/excel_list.html"}})
	r.MustRegister("excel_versions_info", render.Options{
		Files: []string{"pages/tools/fragments/excel_versions_info.html"},
	})
	r.MustRegister("course_offering_history", render.Options{
		Files: []string{
			"pages/tools/course_offering_history.html",
			"pages/tools/fragments/subjects_select.html",
			"pages/tools/fragments/timeline.html",
			"pages/tools/fragments/course_offering_card_fragment.html",
		},
	})
	r.MustRegister("teacher_history", render.Options{
		Files: []string{
			"pages/tools/teacher_history.html",
			"pages/tools/fragments/teachers_select.html",
			"pages/tools/fragments/teacher_timeline.html",
			"pages/tools/fragments/course_offering_card_fragment.html",
		},
	})

	return &Handler{
		tmpl:              r,
		careerService:     careerSrv,
		curriculumService: currSrv,
		courseService:     courseSrv,
		teacherService:    teacherSrv,
		excelService:      excelService,
		syncService:       syncService,
	}
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.index)
	r.Get("/calculator", h.calculator)
	r.Get("/interactive_graph", h.interactiveGraph)

	r.Get("/course-offering-history", h.courseOfferingHistory)
	r.Get("/course-offering-history/list-subjects", h.listSubjects)
	r.Get("/course-offering-history/timeline", h.getTimeline)

	r.Get("/teacher-history", h.teacherHistory)
	r.Get("/teacher-history/timeline", h.getTeacherTimeline)

	r.Get("/excel-list", h.excelList)
	r.Get("/excel-versions", h.excelVersionsInfo)

	return r
}

// ======================================
// =         Handlers HTTP              =
// ======================================

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "", nil); err != nil {
		slog.Error("Cannot render index tools template", "error", err)
	}
}

func (h *Handler) calculator(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "calculator", "", nil); err != nil {
		slog.Error("Cannot render calculator template", "error", err)
	}
}

func (h *Handler) interactiveGraph(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Render(w, r, http.StatusOK, "interactive_graph", "", nil); err != nil {
		slog.Error("Cannot render interactive_graph template", "error", err)
	}
}

func (h *Handler) excelList(w http.ResponseWriter, r *http.Request) {
	kind := parseExcelSourceType(r.URL.Query().Get("type"))

	versions, err := h.excelService.ListVersions(r.Context(), kind, excelVersionsLimit)
	if err != nil {
		slog.Error("Error listing excel versions", "error", err)
		http.Error(w, "No se pudieron obtener las versiones de Excel", http.StatusInternalServerError)
		return
	}

	state, err := h.syncService.GetSyncState(r.Context(), kind)
	if err != nil {
		slog.Error("Error getting excel sync state", "error", err)
		http.Error(w, "No se pudo obtener el ultimo auto sync de versiones excel", http.StatusInternalServerError)
		return
	}

	data := excelListPageData{
		Versions: versions,
		LastSync: state.LastSearchAt,
		IsLab:    kind == excelModel.SourceTypeLab,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "excel_list", "", data); err != nil {
		slog.Error("Cannot render excel_list template", "error", err)
	}
}

type excelVersionsInfoData struct {
	ScheduleVersion *excelModel.SheetVersion
	LabVersion      *excelModel.SheetVersion
}

func (h *Handler) excelVersionsInfo(w http.ResponseWriter, r *http.Request) {
	data := excelVersionsInfoData{}

	if scheduleVersion, err := h.excelService.LatestVersion(r.Context(), excelModel.SourceTypeSchedule); err != nil {
		slog.Error("Error fetching latest schedule excel version", "error", err)
	} else {
		data.ScheduleVersion = scheduleVersion
	}

	if labVersion, err := h.excelService.LatestVersion(r.Context(), excelModel.SourceTypeLab); err != nil {
		slog.Error("Error fetching latest lab excel version", "error", err)
	} else {
		data.LabVersion = labVersion
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "excel_versions_info", "fragments/excel_versions_info", data); err != nil {
		slog.Error("Cannot render excel versions info fragment", "error", err)
	}
}

func parseExcelSourceType(raw string) excelModel.SourceType {
	if strings.TrimSpace(strings.ToLower(raw)) == string(excelModel.SourceTypeLab) {
		return excelModel.SourceTypeLab
	}
	return excelModel.SourceTypeSchedule
}

func (h *Handler) courseOfferingHistory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	careers, err := h.careerService.ListCareers(ctx)
	if err != nil {
		slog.Error("cannot list careers for history page", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := courseOfferingHistoryPageData{
		Careers: careers,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "course_offering_history", "", data); err != nil {
		slog.Error("Cannot render course_offering_history template", "error", err)
	}
}

func (h *Handler) listSubjects(w http.ResponseWriter, r *http.Request) {
	careerIDStr := r.URL.Query().Get("career_id")
	careerID, err := strconv.Atoi(careerIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	curriculum, err := h.curriculumService.GetCurriculum(r.Context(), academicModel.CareerID(careerID))
	if err != nil {
		slog.Error("cannot retrieve curriculum subjects", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	data := subjectsSelectData{
		Subjects: curriculum.Subjects,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "course_offering_history", "fragments/subjects_select", data); err != nil {
		slog.Error("cannot render subjects select fragment", "error", err)
	}
}

func (h *Handler) getTimeline(w http.ResponseWriter, r *http.Request) {
	curriculumIDStr := r.URL.Query().Get("curriculum_id")
	curriculumID, err := strconv.Atoi(curriculumIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	history, err := h.courseService.GetHistoricOfferings(r.Context(), academicModel.CurriculumID(curriculumID))
	if err != nil {
		slog.Error("cannot retrieve subject history", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	data := timelineData{
		History: history,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "course_offering_history", "fragments/timeline", data); err != nil {
		slog.Error("cannot render timeline fragment", "error", err)
	}
}

func (h *Handler) teacherHistory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	teachers, err := h.teacherService.ListTeachers(ctx)
	if err != nil {
		slog.Error("cannot list teachers for history page", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := teacherHistoryPageData{
		Teachers: teachers,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "teacher_history", "", data); err != nil {
		slog.Error("Cannot render teacher_history template", "error", err)
	}
}

func (h *Handler) getTeacherTimeline(w http.ResponseWriter, r *http.Request) {
	teacherIDStr := r.URL.Query().Get("teacher_id")
	teacherID, err := strconv.Atoi(teacherIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	view, err := h.teacherService.GetTeacherHistory(r.Context(), academicModel.TeacherID(teacherID))
	if err != nil {
		slog.Error("cannot retrieve teacher history", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if view == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	data := teacherTimelineData{
		History: view,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "teacher_history", "fragments/teacher_timeline", data); err != nil {
		slog.Error("cannot render teacher timeline fragment", "error", err)
	}
}
