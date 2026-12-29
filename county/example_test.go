package county_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/county"
)

func ExampleLookup() {
	for _, input := range []string{"CJ", "JUD. BISTRITA NASAUD", "MUNICIPIUL BUCUREŞTI"} {
		c, ok := county.Lookup(input)
		fmt.Printf("%s -> %s (%s, %s, ok=%v)\n", input, c, c.Code(), c.NumericCode(), ok)
	}
	// Output:
	// CJ -> Cluj (CJ, 12, ok=true)
	// JUD. BISTRITA NASAUD -> Bistrița-Năsăud (BN, 06, ok=true)
	// MUNICIPIUL BUCUREŞTI -> București (B, 40, ok=true)
}
