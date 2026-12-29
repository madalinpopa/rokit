package rotime_test

import (
	"testing"
	"time"

	"github.com/madalinpopa/rokit/rotime"
)

func bucharest(t *testing.T) *time.Location {
	t.Helper()

	loc, err := rotime.Bucharest()
	if err != nil {
		t.Fatalf("Bucharest() error = %v", err)
	}
	if loc == nil {
		t.Fatal("Bucharest() = nil, want non-nil location")
	}
	return loc
}

func TestBucharest_success(t *testing.T) {
	t.Parallel()

	t.Run("returns the Europe/Bucharest location", func(t *testing.T) {
		t.Parallel()

		loc, err := rotime.Bucharest()
		if err != nil {
			t.Fatalf("Bucharest() error = %v", err)
		}
		if loc == nil {
			t.Fatal("Bucharest() = nil, want non-nil location")
		}
		if loc.String() != "Europe/Bucharest" {
			t.Errorf("Bucharest().String() = %q, want %q", loc.String(), "Europe/Bucharest")
		}
	})

	t.Run("reuses the same location across calls", func(t *testing.T) {
		t.Parallel()

		first, err := rotime.Bucharest()
		if err != nil {
			t.Fatalf("first Bucharest() error = %v", err)
		}
		second, err := rotime.Bucharest()
		if err != nil {
			t.Fatalf("second Bucharest() error = %v", err)
		}
		if first != second {
			t.Errorf("Bucharest() returned %p then %p, want identical pointer", first, second)
		}
	})
}

func TestShortDateWithYear_success(t *testing.T) {
	t.Parallel()

	loc := bucharest(t)
	tests := map[string]struct {
		t    time.Time
		want string
	}{
		"zero time": {
			want: "",
		},
		"January": {
			t:    time.Date(2026, time.January, 5, 10, 0, 0, 0, loc),
			want: "5 ian. 2026",
		},
		"February": {
			t:    time.Date(2026, time.February, 14, 10, 0, 0, 0, loc),
			want: "14 feb. 2026",
		},
		"March": {
			t:    time.Date(2026, time.March, 3, 10, 0, 0, 0, loc),
			want: "3 mar. 2026",
		},
		"April": {
			t:    time.Date(2026, time.April, 21, 10, 0, 0, 0, loc),
			want: "21 apr. 2026",
		},
		"May without period": {
			t:    time.Date(2026, time.May, 1, 10, 0, 0, 0, loc),
			want: "1 mai 2026",
		},
		"June": {
			t:    time.Date(2026, time.June, 15, 10, 0, 0, 0, loc),
			want: "15 iun. 2026",
		},
		"July": {
			t:    time.Date(2026, time.July, 9, 10, 0, 0, 0, loc),
			want: "9 iul. 2026",
		},
		"August": {
			t:    time.Date(2026, time.August, 31, 10, 0, 0, 0, loc),
			want: "31 aug. 2026",
		},
		"September uses sept.": {
			t:    time.Date(2026, time.September, 12, 10, 0, 0, 0, loc),
			want: "12 sept. 2026",
		},
		"October": {
			t:    time.Date(2026, time.October, 7, 10, 0, 0, 0, loc),
			want: "7 oct. 2026",
		},
		"November": {
			t:    time.Date(2026, time.November, 30, 10, 0, 0, 0, loc),
			want: "30 nov. 2026",
		},
		"December": {
			t:    time.Date(2026, time.December, 25, 10, 0, 0, 0, loc),
			want: "25 dec. 2026",
		},
		"late UTC evening converts to the next Bucharest day and year": {
			t:    time.Date(2026, time.December, 31, 22, 30, 0, 0, time.UTC),
			want: "1 ian. 2027",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotime.ShortDateWithYear(tt.t, loc); got != tt.want {
				t.Errorf("ShortDateWithYear(%v) = %q, want %q", tt.t, got, tt.want)
			}
		})
	}
}

func TestShortDate_success(t *testing.T) {
	t.Parallel()

	loc := bucharest(t)
	tests := map[string]struct {
		t    time.Time
		now  time.Time
		want string
	}{
		"zero time": {
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "",
		},
		"same year in Bucharest omits year": {
			t:    time.Date(2026, time.December, 14, 10, 0, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "14 dec.",
		},
		"different year in Bucharest includes year": {
			t:    time.Date(2025, time.March, 3, 10, 0, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "3 mar. 2025",
		},
		"late UTC evening after local midnight includes next year when now is earlier": {
			t:    time.Date(2026, time.December, 31, 22, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 31, 21, 0, 0, 0, time.UTC),
			want: "1 ian. 2027",
		},
		"late UTC evening omits year when both are in 2027 in Bucharest": {
			t:    time.Date(2026, time.December, 31, 22, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 31, 23, 0, 0, 0, time.UTC),
			want: "1 ian.",
		},
		"late UTC evening before local midnight includes 2026 when now is in 2027": {
			t:    time.Date(2026, time.December, 31, 21, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 31, 22, 30, 0, 0, time.UTC),
			want: "31 dec. 2026",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotime.ShortDate(tt.t, tt.now, loc); got != tt.want {
				t.Errorf("ShortDate(%v, %v) = %q, want %q", tt.t, tt.now, got, tt.want)
			}
		})
	}
}

func TestShortDateOrToday_success(t *testing.T) {
	t.Parallel()

	loc := bucharest(t)
	tests := map[string]struct {
		t    time.Time
		now  time.Time
		want string
	}{
		"zero time": {
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "",
		},
		"same local day shows the local time": {
			t:    time.Date(2026, time.December, 15, 7, 5, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC),
			want: "Azi, 09:05",
		},
		"previous UTC day is today after local midnight": {
			t:    time.Date(2026, time.December, 14, 22, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC),
			want: "Azi, 00:30",
		},
		"same UTC day is not today before local midnight": {
			t:    time.Date(2026, time.December, 15, 21, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 15, 22, 30, 0, 0, time.UTC),
			want: "15 dec.",
		},
		"other day of the same year": {
			t:    time.Date(2026, time.November, 15, 10, 0, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "15 nov.",
		},
		"same day of another year": {
			t:    time.Date(2025, time.December, 15, 10, 0, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "15 dec. 2025",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotime.ShortDateOrToday(tt.t, tt.now, loc); got != tt.want {
				t.Errorf("ShortDateOrToday(%v, %v) = %q, want %q", tt.t, tt.now, got, tt.want)
			}
		})
	}
}

func TestDayHeading_success(t *testing.T) {
	t.Parallel()

	loc := bucharest(t)
	tests := map[string]struct {
		t    time.Time
		now  time.Time
		want string
	}{
		"zero time": {
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "",
		},
		"today": {
			t:    time.Date(2026, time.December, 15, 7, 5, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "Azi, 15 decembrie 2026",
		},
		"yesterday across a year boundary": {
			t:    time.Date(2026, time.December, 31, 10, 0, 0, 0, loc),
			now:  time.Date(2027, time.January, 1, 10, 0, 0, 0, loc),
			want: "Ieri, 31 decembrie 2026",
		},
		"older day shows the weekday": {
			t:    time.Date(2026, time.December, 13, 10, 0, 0, 0, loc),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, loc),
			want: "Duminică, 13 decembrie 2026",
		},
		"previous UTC day is today after Bucharest midnight": {
			t:    time.Date(2026, time.December, 14, 22, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC),
			want: "Azi, 15 decembrie 2026",
		},
		"same UTC day is yesterday before Bucharest midnight": {
			t:    time.Date(2026, time.December, 15, 21, 30, 0, 0, time.UTC),
			now:  time.Date(2026, time.December, 15, 22, 30, 0, 0, time.UTC),
			want: "Ieri, 15 decembrie 2026",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotime.DayHeading(tt.t, tt.now, loc); got != tt.want {
				t.Errorf("DayHeading(%v, %v) = %q, want %q", tt.t, tt.now, got, tt.want)
			}
		})
	}
}

func TestNilLocation_success(t *testing.T) {
	t.Parallel()

	loc := bucharest(t)
	now := time.Date(2026, time.December, 15, 10, 0, 0, 0, loc)
	today := time.Date(2026, time.December, 15, 9, 5, 0, 0, loc)
	older := time.Date(2025, time.March, 3, 10, 0, 0, 0, loc)

	if got := rotime.ShortDateWithYear(older, nil); got != "3 mar. 2025" {
		t.Errorf("ShortDateWithYear(nil) = %q, want 3 mar. 2025", got)
	}
	if got := rotime.ShortDate(today, now, nil); got != "15 dec." {
		t.Errorf("ShortDate(nil) = %q, want 15 dec.", got)
	}
	if got := rotime.ShortDateOrToday(today, now, nil); got != "Azi, 09:05" {
		t.Errorf("ShortDateOrToday(nil) = %q, want Azi, 09:05", got)
	}
	if got := rotime.DayHeading(today, now, nil); got != "Azi, 15 decembrie 2026" {
		t.Errorf("DayHeading(nil) = %q, want Azi, 15 decembrie 2026", got)
	}
	if got := rotime.Relative(older, now, nil); got != "3 mar. 2025" {
		t.Errorf("Relative(nil) = %q, want 3 mar. 2025", got)
	}
}
