package rotext_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/rotext"
)

func ExampleNormalize() {
	fmt.Println(rotext.Normalize("  Str. Moţilor   nr. 10 "))
	fmt.Println(rotext.StripDiacritics("Bistrița-Năsăud"))
	fmt.Println(rotext.Count(1, "firmă", "firme"))
	fmt.Println(rotext.Count(12, "firmă", "firme"))
	fmt.Println(rotext.Count(25, "firmă", "firme"))
	// Output:
	// Str. Moților nr. 10
	// Bistrita-Nasaud
	// 1 firmă
	// 12 firme
	// 25 de firme
}
