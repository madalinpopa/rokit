package caen_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/caen"
)

func ExampleParse() {
	code, err := caen.Parse(" 6201 ")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(code)
	// Output:
	// 6201
}
