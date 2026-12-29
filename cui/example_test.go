package cui_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/cui"
)

func ExampleParse() {
	id, err := cui.Parse("RO 1854 7290")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(id.String())
	fmt.Println(id.WithPrefix())
	fmt.Println(id.Int64())
	// Output:
	// 18547290
	// RO18547290
	// 18547290
}
