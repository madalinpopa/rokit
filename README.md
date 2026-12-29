# rokit

Zero-dependency Go toolkit for Romanian business identifiers, geographic data, text/time formatting, and ANAF public company lookups.

Requires Go 1.27+.

## Packages

- `anaf` — Hardened HTTP client for the ANAF PlatitorTVA v9 API with request spacing, in-flight coalescing, in-memory TTL cache, response size limit, redirect rejection, diacritic normalization, and structured address/county resolution.
- `cui` — Romanian CUI parser and checksum validator (`Parse`, `ParseOptional`, `WithPrefix`, `Int64`, text/JSON marshaling).
- `cnp` — Romanian CNP parser and validator with sex, birth date, county, foreign resident detection, masking, and redacted `slog.LogValuer` (`Parse`, `ParseOptional`, text/JSON marshaling).
- `regcom` — Romanian Trade Registry (ONRC) number parser for both classic (`J12/1234/2005`) and 2024 unified 14-char (`J2024001234005`) formats (`Parse`, `ParseOptional`, `EUID`, `County`, text/JSON marshaling).
- `roiban` — Romanian IBAN parser and ISO 7064 Mod-97-10 validator (`Parse`, `ParseOptional`, `Formatted`, `BankCode`, `Account`, `IsTreasury`, text/JSON marshaling).
- `caen` — 4-digit CAEN code parser and validator (`Parse`, `ParseOptional`, text/JSON marshaling).
- `county` — Romania's 41 counties plus București with auto and numeric codes (`All`, `Parse`, `ParseOptional`, `ParseCode`, `ParseNumericCode`, `Lookup`, `Match`, text/JSON marshaling).
- `rotime` — `Europe/Bucharest` location helper and Romanian short, heading, and relative date formatters.
- `rotext` — Romanian diacritic normalization (`Ş/Ţ` → `Ș/Ț`), diacritic stripping, whitespace normalization, and numeral agreement (`Count`).

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/madalinpopa/rokit/anaf"
	"github.com/madalinpopa/rokit/cui"
)

func main() {
	id, err := cui.Parse("RO 18547290")
	if err != nil {
		log.Fatal(err)
	}

	client, err := anaf.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	company, err := client.Lookup(context.Background(), id)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (%s, %s)\n", company.Name, company.County, company.Address)
}
```

## Testing

```sh
task check
```

Or directly with Go:

```sh
go test -race ./...
go vet ./...
```
