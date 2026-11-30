package agenda

import (
	"context"

	agendaModel "github.com/elias-gill/poliplanner2/internal/model/agenda"
	"github.com/elias-gill/poliplanner2/internal/model/schedule"
)

type AgendaRepository interface {
	ListByScheduleID(ctx context.Context, scheduleID schedule.ScheduleID) ([]agendaModel.Event, error)
	GetByID(ctx context.Context, eventID agendaModel.EventID) (*agendaModel.Event, error)
	Insert(ctx context.Context, event *agendaModel.Event) error
	Update(ctx context.Context, event *agendaModel.Event) error
	Delete(ctx context.Context, eventID agendaModel.EventID) error
}
