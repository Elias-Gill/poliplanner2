package agenda

import (
	"errors"
	"strings"
	"time"

	"github.com/elias-gill/poliplanner2/internal/model/schedule"
)

const DateLayout = "2006-01-02"

var (
	ErrInvalidTitle = errors.New("event title is required")
	ErrInvalidDate  = errors.New("event date is invalid")
)

type EventID int64

type Event struct {
	ID          EventID
	ScheduleID  schedule.ScheduleID
	Title       string
	Description string
	Date        string
	Completed   bool
}

type EventView struct {
	ID          EventID
	Title       string
	Description string
	DateISO     string
	DateDisplay string
	Completed   bool
	Overdue     bool
	Urgency     string
}

type CalendarEvent struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Start         string         `json:"start"`
	AllDay        bool           `json:"allDay"`
	Color         string         `json:"color"`
	ExtendedProps map[string]any `json:"extendedProps,omitempty"`
}

type PanelView struct {
	ScheduleID schedule.ScheduleID
	Pending    []EventView
	Completed  []EventView
	Calendar   []CalendarEvent
	Error      string
}

// NormalizeInput trims user input and validates the required fields.
func NormalizeInput(title, description, date string) (string, string, string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "", "", ErrInvalidTitle
	}

	date = strings.TrimSpace(date)
	if _, err := time.Parse(DateLayout, date); err != nil {
		return "", "", "", ErrInvalidDate
	}

	return title, strings.TrimSpace(description), date, nil
}
