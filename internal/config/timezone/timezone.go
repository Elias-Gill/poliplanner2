package timezone

import (
	"fmt"
	"strings"
	"time"
	// Embed the IANA timezone database so ParaguayTZ never panics on minimal
	// container images that lack system tzdata.
	_ "time/tzdata"
)

const (
	DBTimeLayout = "2006-01-02 15:04:05"
	DateLayout   = "2006-01-02"
)

var ParaguayTZ = func() *time.Location {
	loc, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		panic(err)
	}
	return loc
}()

// Now returns the current time in Paraguay.
func Now() time.Time {
	return time.Now().In(ParaguayTZ)
}

// FormatDB formats a timestamp as local Paraguay time for database storage.
func FormatDB(t time.Time) string {
	return t.In(ParaguayTZ).Format(DBTimeLayout)
}

// FromDB normalizes a timestamp returned by the SQLite driver.
// go-sqlite3 parses naive DATETIME/TIMESTAMP values as UTC, so wall-clock
// components are reinterpreted as Paraguay local time. Values that already
// carry an explicit offset are converted to Paraguay.
func FromDB(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}

	if t.Location() == time.UTC {
		year, month, day := t.Date()
		hour, minute, second := t.Clock()
		return time.Date(year, month, day, hour, minute, second, t.Nanosecond(), ParaguayTZ)
	}

	return t.In(ParaguayTZ)
}

// ParseDB parses a stored timestamp as local Paraguay time.
// It also accepts legacy RFC3339 and offset values and converts them to Paraguay.
func ParseDB(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)

	layouts := []string{
		DBTimeLayout,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02T15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02T15:04:05-07:00",
		time.RFC3339Nano,
		time.RFC3339,
	}

	for _, layout := range layouts {
		if layout == DBTimeLayout {
			parsed, err := time.ParseInLocation(layout, raw, ParaguayTZ)
			if err == nil {
				return parsed, nil
			}
			continue
		}

		parsed, err := time.Parse(layout, raw)
		if err == nil {
			return parsed.In(ParaguayTZ), nil
		}
	}

	if parsed, err := time.ParseInLocation(DateLayout, raw, ParaguayTZ); err == nil {
		return parsed, nil
	}

	return time.Time{}, fmt.Errorf("parse time %q: unsupported format", raw)
}
