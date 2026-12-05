package repository

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

// configuredTimezone allows a repository to use an immutable location without
// changing process-wide time.Local or the application's startup timezone.
// A nil location preserves the configured server timezone.
type configuredTimezone struct {
	location *time.Location
}

func (z configuredTimezone) timezoneLocation() *time.Location {
	if z.location != nil {
		return z.location
	}
	return timezone.Location()
}

func (z configuredTimezone) groupUsageDate(at time.Time) string {
	return at.In(z.timezoneLocation()).Format("2006-01-02")
}
