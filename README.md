# rokit

Zero-dependency Go toolkit for Romanian business identifiers, geographic data, text/time formatting, and ANAF public company lookups.

Requires Go 1.27+.

## Packages

- `anaf` — Hardened HTTP client for the ANAF PlatitorTVA v9 API with request spacing, in-flight coalescing, in-memory TTL cache, response size limit, redirect rejection, diacritic normalization, and structured address/county resolution.
- `cui` — Romanian CUI parser and checksum validator (`Parse`, `ParseOptional`, `WithPrefix`, `Int64`, text/JSON marshaling).
- `caen` — 4-digit CAEN code parser and validator (`Parse`, `ParseOptional`, text/JSON marshaling).
- `county` — Romania's 41 counties plus București with auto codes (`All`, `Parse`, `ParseOptional`, `ParseCode`, `Lookup`, `Match`, text/JSON marshaling).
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
go test -race ./...
go vet ./...
```
