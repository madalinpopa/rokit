package regcom_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/regcom"
)

func ExampleParse() {
	classic, _ := regcom.Parse("j12 / 1234 / 2005")
	c, _ := classic.County()
	fmt.Println(classic, classic.Format(), c, classic.EUID())

	unified, _ := regcom.Parse("J2024001234005")
	_, hasCounty := unified.County()
	fmt.Println(unified, unified.Format(), hasCounty, unified.EUID())
	// Output:
	// J12/1234/2005 classic Cluj ROONRC.J12/1234/2005
	// J2024001234005 unified false ROONRC.J2024001234005
}
