package rotime

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

var bucharestLocation = sync.OnceValues(func() (*time.Location, error) {
	loc, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		return nil, fmt.Errorf("load Bucharest time zone: %v", err)
	}
	return loc, nil
})

var shortMonths = [...]string{"ian.", "feb.", "mar.", "apr.", "mai", "iun.", "iul.", "aug.", "sept.", "oct.", "nov.", "dec."}

var longMonths = [...]string{
	"ianuarie", "februarie", "martie", "aprilie", "mai", "iunie",
	"iulie", "august", "septembrie", "octombrie", "noiembrie", "decembrie",
}

var weekdays = [...]string{"Duminică", "Luni", "Marți", "Miercuri", "Joi", "Vineri", "Sâmbătă"}

func Bucharest() (*time.Location, error) {
	return bucharestLocation()
}

func ShortDateWithYear(t time.Time, loc *time.Location) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(loc)
	return formatDayMonth(local) + " " + strconv.Itoa(local.Year())
}

func ShortDate(t, now time.Time, loc *time.Location) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(loc)
	nowLocal := now.In(loc)
	date := formatDayMonth(local)
	if local.Year() == nowLocal.Year() {
		return date
	}
	return date + " " + strconv.Itoa(local.Year())
}

func ShortDateOrToday(t, now time.Time, loc *time.Location) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(loc)
	nowLocal := now.In(loc)
	if local.Year() == nowLocal.Year() && local.YearDay() == nowLocal.YearDay() {
		return "Azi, " + local.Format("15:04")
	}
	return ShortDate(t, now, loc)
}

func DayHeading(t, now time.Time, loc *time.Location) string {
	local := t.In(loc)
	y, m, d := local.Date()
	ny, nm, nd := now.In(loc).Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	today := time.Date(ny, nm, nd, 0, 0, 0, 0, time.UTC)

	date := strconv.Itoa(d) + " " + longMonths[m-1] + " " + strconv.Itoa(y)
	switch {
	case day.Equal(today):
		return "Azi, " + date
	case day.Equal(today.AddDate(0, 0, -1)):
		return "Ieri, " + date
	default:
		return weekdays[local.Weekday()] + ", " + date
	}
}

func formatDayMonth(local time.Time) string {
	return strconv.Itoa(local.Day()) + " " + shortMonths[local.Month()-1]
}
