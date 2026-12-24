package common

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFormatPeriod(t *testing.T) {
	end := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	require.Equal(t, "Jan 2, 2026", FormatPeriod(time.Time{}, end))
	require.Equal(t, "Jan 2, 2026", FormatPeriod(end.Add(-time.Hour), end))
	require.Equal(t, "Jan 1 - Jan 2, 2026", FormatPeriod(end.AddDate(0, 0, -1), end))
	require.Equal(t, "Dec 31, 2025 - Jan 2, 2026", FormatPeriod(end.AddDate(0, 0, -2), end))
}
