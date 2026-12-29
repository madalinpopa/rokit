package rotime_test

import (
	"testing"
	"time"

	"github.com/madalinpopa/rokit/rotime"
)

func TestRelative_success(t *testing.T) {
	t.Parallel()

	const day = 24 * time.Hour
	loc := bucharest(t)
	now := time.Date(2026, time.December, 14, 10, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		elapsed time.Duration
		want    string
	}{
		"future":           {elapsed: -time.Hour, want: "acum"},
		"no elapsed time":  {elapsed: 0, want: "acum"},
		"59 seconds":       {elapsed: 59 * time.Second, want: "acum"},
		"60 seconds":       {elapsed: 60 * time.Second, want: "acum un minut"},
		"119 seconds":      {elapsed: 119 * time.Second, want: "acum un minut"},
		"2 minutes":        {elapsed: 2 * time.Minute, want: "acum 2 minute"},
		"19 minutes":       {elapsed: 19 * time.Minute, want: "acum 19 minute"},
		"20 minutes":       {elapsed: 20 * time.Minute, want: "acum 20 de minute"},
		"59 minutes":       {elapsed: time.Hour - time.Nanosecond, want: "acum 59 de minute"},
		"60 minutes":       {elapsed: time.Hour, want: "acum o oră"},
		"119 minutes":      {elapsed: 119 * time.Minute, want: "acum o oră"},
		"2 hours":          {elapsed: 2 * time.Hour, want: "acum 2 ore"},
		"19 hours":         {elapsed: 19 * time.Hour, want: "acum 19 ore"},
		"20 hours":         {elapsed: 20 * time.Hour, want: "acum 20 de ore"},
		"23 hours":         {elapsed: day - time.Nanosecond, want: "acum 23 de ore"},
		"24 hours":         {elapsed: day, want: "acum o zi"},
		"47 hours":         {elapsed: 47 * time.Hour, want: "acum o zi"},
		"2 days":           {elapsed: 2 * day, want: "acum 2 zile"},
		"19 days":          {elapsed: 19 * day, want: "acum 19 zile"},
		"20 days":          {elapsed: 20 * day, want: "acum 20 de zile"},
		"29 days":          {elapsed: 30*day - time.Nanosecond, want: "acum 29 de zile"},
		"30 days":          {elapsed: 30 * day, want: "14 nov."},
		"the year before":  {elapsed: 365 * day, want: "14 dec. 2025"},
		"395 days earlier": {elapsed: 395 * day, want: "14 nov. 2025"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotime.Relative(now.Add(-tt.elapsed), now, loc); got != tt.want {
				t.Errorf("Relative() after %v = %q, want %q", tt.elapsed, got, tt.want)
			}
		})
	}

	t.Run("zero time", func(t *testing.T) {
		t.Parallel()

		if got := rotime.Relative(time.Time{}, now, loc); got != "" {
			t.Errorf("Relative() = %q, want an empty string", got)
		}
	})
}
