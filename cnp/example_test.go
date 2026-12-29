package cnp_test

import (
	"fmt"
	"time"

	"github.com/madalinpopa/rokit/cnp"
)

func ExampleParse() {
	id, err := cnp.Parse("1800101120017")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	birthDate, _ := id.BirthDate()
	c, _ := id.County()

	fmt.Println(id.Sex(), birthDate.Format(time.DateOnly), c)
	fmt.Println(id.Masked())
	// Output:
	// M 1980-01-01 Cluj
	// 1800101******
}
