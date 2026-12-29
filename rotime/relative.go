package rotime

import (
	"strconv"
	"time"
)

func Relative(t, now time.Time, loc *time.Location) string {
	if t.IsZero() {
		return ""
	}
	const day = 24 * time.Hour
	elapsed := now.Sub(t)
	switch {
	case elapsed < time.Minute:
		return "acum"
	case elapsed < time.Hour:
		return relativeUnits(int(elapsed/time.Minute), "un minut", "minute")
	case elapsed < day:
		return relativeUnits(int(elapsed/time.Hour), "o oră", "ore")
	case elapsed < 30*day:
		return relativeUnits(int(elapsed/day), "o zi", "zile")
	default:
		return ShortDate(t, now, loc)
	}
}

func relativeUnits(n int, one, many string) string {
	switch {
	case n == 1:
		return "acum " + one
	case n < 20:
		return "acum " + strconv.Itoa(n) + " " + many
	default:
		return "acum " + strconv.Itoa(n) + " de " + many
	}
}
