package service

import (
	"github.com/elias-gill/poliplanner2/internal/repository"
	"github.com/elias-gill/poliplanner2/internal/repository/academic"
	agendaRepository "github.com/elias-gill/poliplanner2/internal/repository/agenda"
	"github.com/elias-gill/poliplanner2/internal/repository/auth"
	"github.com/elias-gill/poliplanner2/internal/repository/excel"
	"github.com/elias-gill/poliplanner2/internal/repository/schedule"
	"github.com/elias-gill/poliplanner2/internal/repository/user"

	academicSrv "github.com/elias-gill/poliplanner2/internal/service/academic"
	agendaSrv "github.com/elias-gill/poliplanner2/internal/service/agenda"
	authSrv "github.com/elias-gill/poliplanner2/internal/service/auth"
	"github.com/elias-gill/poliplanner2/internal/service/email"
	excelSrv "github.com/elias-gill/poliplanner2/internal/service/excel"
	scheduleSrv "github.com/elias-gill/poliplanner2/internal/service/schedule"
	userSrv "github.com/elias-gill/poliplanner2/internal/service/user"
)

// AppServices centralizes all instantiated application services.
type AppServices struct {
	// Academic
	PeriodService     *academicSrv.PeriodService
	CourseService     *academicSrv.CourseService
	CurriculumService *academicSrv.CurriculumService
	CareerService     *academicSrv.CareerService
	TeacherService    *academicSrv.TeacherService
	LaboratoryService *academicSrv.LaboratoryService

	ExcelService    *excelSrv.ExcelService
	SyncService     *excelSrv.SyncService
	UserService     *userSrv.UserService
	SessionService  *authSrv.SessionService
	EmailService    *email.EmailSender
	ScheduleService *scheduleSrv.ScheduleService
	AgendaService   *agendaSrv.AgendaService
}

// RepositoriesInput groups the required interfaces to build the services.
type RepositoriesInput struct {
	// Academic repos
	CourseRepo     academic.CourseRepository
	TeacherRepo    academic.TeacherRepository
	CurriculumRepo academic.CurriculumRepository
	PeriodRepo     academic.PeriodRepository
	SubjectRepo    academic.SubjectRepository
	CareerRepo     academic.CareerRepository
	LaboratoryRepo academic.LaboratoryRepository

	// Parsing repos
	ExcelRepo excel.ExcelRepository
	SyncRepo  excel.SyncRepository

	// Schedules
	ScheduleRepo schedule.ScheduleRepository
	AgendaRepo   agendaRepository.AgendaRepository

	// Authorization and authentication
	AuthRepo auth.AuthRepository
	UserRepo user.UserRepository

	TxManager repository.TxManager
}

// AppConfig carries the configuration values the services need. They are
// provided by the composition root instead of being read from a global.
type AppConfig struct {
	GoogleAPIKey string
	EmailAPIKey  string
	LayoutsDir   string
	MetadataDir  string
}

// NewAppServices builds and wires all services together, managing inter-service dependencies.
func NewAppServices(repos RepositoriesInput, cfg AppConfig) *AppServices {
	// Services that don't depend on other services
	periodService := academicSrv.NewPeriodService(repos.PeriodRepo)
	userService := userSrv.NewUserService(repos.UserRepo)
	authService := authSrv.NewSessionService(repos.UserRepo, repos.AuthRepo)
	emailService := email.New(cfg.EmailAPIKey)

	// Services that depend on previously created services
	excelService := excelSrv.NewExcelService(
		repos.ExcelRepo,
		repos.CourseRepo,
		repos.TeacherRepo,
		repos.CurriculumRepo,
		repos.PeriodRepo,
		repos.SubjectRepo,
		repos.CareerRepo,
		repos.LaboratoryRepo,
		repos.TxManager,
		periodService,
		cfg.LayoutsDir,
		cfg.MetadataDir,
	)

	syncService := excelSrv.NewSyncService(
		excelSrv.NewDiscoveryService(cfg.GoogleAPIKey),
		excelService,
		repos.SyncRepo,
	)

	laboratoryService := academicSrv.NewLaboratoryService(repos.LaboratoryRepo, repos.CourseRepo)

	courseService := academicSrv.NewCourseService(repos.CourseRepo, periodService, laboratoryService)

	curriculumService := academicSrv.NewCurriculumService(repos.CurriculumRepo, repos.CareerRepo)

	careerService := academicSrv.NewCareerService(repos.CareerRepo)

	teacherService := academicSrv.NewTeacherService(
		repos.TeacherRepo,
		repos.CourseRepo,
		periodService,
		courseService,
	)

	scheduleService := scheduleSrv.New(repos.ScheduleRepo, courseService, repos.TxManager)

	agendaService := agendaSrv.New(repos.AgendaRepo, repos.ScheduleRepo)

	return &AppServices{
		// Academic
		PeriodService:     periodService,
		CourseService:     courseService,
		CurriculumService: curriculumService,
		CareerService:     careerService,
		TeacherService:    teacherService,
		LaboratoryService: laboratoryService,

		// Parsing
		ExcelService: excelService,
		SyncService:  syncService,

		// User
		SessionService:  authService,
		UserService:     userService,
		ScheduleService: scheduleService,
		AgendaService:   agendaService,

		// Misc
		EmailService: emailService,
	}
}
