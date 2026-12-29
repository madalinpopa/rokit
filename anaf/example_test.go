package anaf_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/madalinpopa/rokit/anaf"
	"github.com/madalinpopa/rokit/cui"
)

func ExampleClient_Lookup() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"cod":200,"message":"SUCCESS","found":[{"date_generale":{"cui":18547290,"denumire":"FERMA VERDE SRL","nrRegCom":"J12/1234/2005","cod_CAEN":"0111"},"inregistrare_scop_Tva":{"scpTVA":true},"stare_inactiv":{"statusInactivi":false},"adresa_sediu_social":{"sdenumire_Strada":"Str. Moților","snumar_Strada":"10","sdenumire_Localitate":"Mun. Cluj-Napoca","scod_JudetAuto":"CJ"}}],"notFound":[]}`)
	}))
	defer server.Close()

	id, _ := cui.Parse("RO 18547290")
	client, _ := anaf.NewClient(
		anaf.WithBaseURL(server.URL),
		anaf.WithHTTPClient(server.Client()),
	)

	company, err := client.Lookup(context.Background(), id)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(company.Name)
	fmt.Println(company.County, "-", company.Address)
	fmt.Println(company.VATPayer, company.FiscalStatus)
	// Output:
	// FERMA VERDE SRL
	// Cluj - Str. Moților nr. 10
	// yes active
}
