package agenda

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/elias-gill/poliplanner2/internal/config/timezone"
	agendaModel "github.com/elias-gill/poliplanner2/internal/model/agenda"
	scheduleModel "github.com/elias-gill/poliplanner2/internal/model/schedule"
	"github.com/elias-gill/poliplanner2/internal/model/user"
	agendaRepository "github.com/elias-gill/poliplanner2/internal/repository/agenda"
	scheduleRepository "github.com/elias-gill/poliplanner2/internal/repository/schedule"
)

var (
	ErrNotFound         = errors.New("agenda event not found")
	ErrPermissionDenied = errors.New("schedule does not belong to user")
)

type AgendaService struct {
	repository   agendaRepository.AgendaRepository
	scheduleRepo scheduleRepository.ScheduleRepository
}

func New(repository agendaRepository.AgendaRepository, scheduleRepo scheduleRepository.ScheduleRepository) *AgendaService {
	return &AgendaService{
		repository:   repository,
		scheduleRepo: scheduleRepo,
	}
}

func (s *AgendaService) List(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID) (agendaModel.PanelView, error) {
	if err := s.ensureOwner(ctx, userID, scheduleID); err != nil {
		return agendaModel.PanelView{}, err
	}

	events, err := s.repository.ListByScheduleID(ctx, scheduleID)
	if err != nil {
		return agendaModel.PanelView{}, err
	}

	return buildPanel(scheduleID, events), nil
}

func (s *AgendaService) Create(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID, title, description, date string) error {
	if err := s.ensureOwner(ctx, userID, scheduleID); err != nil {
		return err
	}

	title, description, date, err := agendaModel.NormalizeInput(title, description, date)
	if err != nil {
		return err
	}

	event := &agendaModel.Event{
		ScheduleID:  scheduleID,
		Title:       title,
		Description: description,
		Date:        date,
	}

	return s.repository.Insert(ctx, event)
}

func (s *AgendaService) Update(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID, eventID agendaModel.EventID, title, description, date string) error {
	event, err := s.loadOwnedEvent(ctx, userID, scheduleID, eventID)
	if err != nil {
		return err
	}

	title, description, date, err = agendaModel.NormalizeInput(title, description, date)
	if err != nil {
		return err
	}

	event.Title = title
	event.Description = description
	event.Date = date

	return s.repository.Update(ctx, event)
}

func (s *AgendaService) SetCompleted(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID, eventID agendaModel.EventID, completed bool) error {
	event, err := s.loadOwnedEvent(ctx, userID, scheduleID, eventID)
	if err != nil {
		return err
	}

	event.Completed = completed
	return s.repository.Update(ctx, event)
}

func (s *AgendaService) Delete(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID, eventID agendaModel.EventID) error {
	if _, err := s.loadOwnedEvent(ctx, userID, scheduleID, eventID); err != nil {
		return err
	}

	return s.repository.Delete(ctx, eventID)
}

func (s *AgendaService) ensureOwner(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID) error {
	schedule, err := s.scheduleRepo.GetByID(ctx, scheduleID)
	if err != nil || schedule == nil {
		return ErrNotFound
	}

	if schedule.Owner != userID {
		return ErrPermissionDenied
	}

	return nil
}

func (s *AgendaService) loadOwnedEvent(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID, eventID agendaModel.EventID) (*agendaModel.Event, error) {
	if err := s.ensureOwner(ctx, userID, scheduleID); err != nil {
		return nil, err
	}

	event, err := s.repository.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil || event.ScheduleID != scheduleID {
		return nil, ErrNotFound
	}

	return event, nil
}

func buildPanel(scheduleID scheduleModel.ScheduleID, events []agendaModel.Event) agendaModel.PanelView {
	panel := agendaModel.PanelView{
		ScheduleID: scheduleID,
		Pending:    make([]agendaModel.EventView, 0, len(events)),
		Completed:  make([]agendaModel.EventView, 0, len(events)),
		Calendar:   make([]agendaModel.CalendarEvent, 0, len(events)),
	}

	today := timezone.Now().Format(agendaModel.DateLayout)

	for _, event := range events {
		view := buildEventView(event, today)
		if event.Completed {
			panel.Completed = append(panel.Completed, view)
			continue
		}

		panel.Pending = append(panel.Pending, view)
		panel.Calendar = append(panel.Calendar, buildCalendarEvent(event))
	}

	return panel
}

func buildEventView(event agendaModel.Event, today string) agendaModel.EventView {
	display := event.Date
	if parsed, err := time.ParseInLocation(agendaModel.DateLayout, event.Date, timezone.ParaguayTZ); err == nil {
		display = parsed.Format("02/01/2006")
	}

	return agendaModel.EventView{
		ID:          event.ID,
		Title:       event.Title,
		Description: event.Description,
		DateISO:     event.Date,
		DateDisplay: display,
		Completed:   event.Completed,
		Overdue:     !event.Completed && event.Date < today,
		Urgency:     urgencyFor(event.Date, today, event.Completed),
	}
}

func urgencyFor(date, today string, completed bool) string {
	if completed {
		return "muted"
	}

	parsedDate, err := time.ParseInLocation(agendaModel.DateLayout, date, timezone.ParaguayTZ)
	if err != nil {
		return "muted"
	}
	parsedToday, err := time.ParseInLocation(agendaModel.DateLayout, today, timezone.ParaguayTZ)
	if err != nil {
		return "muted"
	}

	days := int(parsedDate.Sub(parsedToday).Hours() / 24)
	switch {
	case days <= 1:
		return "red"
	case days <= 3:
		return "amber"
	default:
		return "muted"
	}
}

func buildCalendarEvent(event agendaModel.Event) agendaModel.CalendarEvent {
	color := "#059669"
	if event.Completed {
		color = "#71717a"
	}

	return agendaModel.CalendarEvent{
		ID:     "agenda-" + strconv.FormatInt(int64(event.ID), 10),
		Title:  event.Title,
		Start:  event.Date,
		AllDay: true,
		Color:  color,
		ExtendedProps: map[string]any{
			"agendaEventId": event.ID,
			"completed":     event.Completed,
		},
	}
}
