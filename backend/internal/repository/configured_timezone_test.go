package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

func TestConfiguredTimezonePreservesIndependentCalendarDates(t *testing.T) {
	instant := time.Date(2026, 12, 5, 0, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		zone string
		date string
	}{
		{"Asia/Shanghai", "2026-12-05"},
		{"America/Los_Angeles", "2026-12-04"},
		{"UTC", "2026-12-05"},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			t.Parallel()
			location, err := time.LoadLocation(tc.zone)
			require.NoError(t, err)
			configured := configuredTimezone{location: location}
			require.Same(t, location, configured.timezoneLocation())
			require.Equal(t, tc.date, configured.groupUsageDate(instant))
		})
	}
}

func TestConfiguredTimezoneDefaultUsesApplicationLocation(t *testing.T) {
	instant := time.Date(2026, 12, 5, 0, 30, 0, 0, time.UTC)
	configured := configuredTimezone{}
	require.Equal(t, instant.In(timezone.Location()).Format("2006-01-02"), configured.groupUsageDate(instant))
}
