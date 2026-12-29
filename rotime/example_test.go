package rotime_test

import (
	"fmt"
	"time"

	"github.com/madalinpopa/rokit/rotime"
)

func ExampleShortDate() {
	loc, _ := rotime.Bucharest()
	now := time.Date(2026, time.December, 15, 10, 0, 0, 0, loc)

	fmt.Println(rotime.ShortDateOrToday(now.Add(-45*time.Minute), now, loc))
	fmt.Println(rotime.DayHeading(now.AddDate(0, 0, -1), now, loc))
	fmt.Println(rotime.ShortDateWithYear(time.Date(2025, time.March, 3, 10, 0, 0, 0, loc), loc))
	fmt.Println(rotime.Relative(now.Add(-20*time.Minute), now, loc))
	// Output:
	// Azi, 09:15
	// Ieri, 14 decembrie 2026
	// 3 mar. 2025
	// acum 20 de minute
}
