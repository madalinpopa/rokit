package roiban_test

import (
	"fmt"

	"github.com/madalinpopa/rokit/roiban"
)

func ExampleParse() {
	iban, err := roiban.Parse("RO59 TREZ 7002 0A47 0100 XXXX")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(iban.String())
	fmt.Println(iban.Formatted())
	fmt.Println(iban.BankCode(), iban.IsTreasury())
	// Output:
	// RO59TREZ70020A470100XXXX
	// RO59 TREZ 7002 0A47 0100 XXXX
	// TREZ true
}
