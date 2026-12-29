package anaf_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/madalinpopa/rokit/anaf"
	"github.com/madalinpopa/rokit/caen"
	"github.com/madalinpopa/rokit/county"
	"github.com/madalinpopa/rokit/cui"
)

const testCUI = "18547290"

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock {
	return &clock{now: time.Date(2026, time.March, 14, 23, 30, 0, 0, time.UTC)}
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func parseCUI(t *testing.T, raw string) cui.CUI {
	t.Helper()

	id, err := cui.Parse(raw)
	if err != nil {
		t.Fatalf("cui.Parse(%q) error = %v", raw, err)
	}
	return id
}

func parseCAEN(t *testing.T, raw string) caen.Code {
	t.Helper()

	code, err := caen.Parse(raw)
	if err != nil {
		t.Fatalf("caen.Parse(%q) error = %v", raw, err)
	}
	return code
}

func parseCounty(t *testing.T, raw string) county.County {
	t.Helper()

	c, err := county.Parse(raw)
	if err != nil {
		t.Fatalf("county.Parse(%q) error = %v", raw, err)
	}
	return c
}

func newClient(t *testing.T, opts ...anaf.Option) *anaf.Client {
	t.Helper()

	client, err := anaf.NewClient(opts...)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}

func serveJSON(t *testing.T, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()

	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func lookup(t *testing.T, body string) (anaf.Company, error) {
	t.Helper()

	server, _ := serveJSON(t, body)
	client := newClient(t,
		anaf.WithBaseURL(server.URL),
		anaf.WithHTTPClient(server.Client()),
		anaf.WithClock(newClock().Now),
	)
	return client.Lookup(t.Context(), parseCUI(t, testCUI))
}

func found(general, sections string) string {
	if sections != "" {
		sections = "," + sections
	}
	return fmt.Sprintf(`{"cod":200,"message":"SUCCESS","found":[{"date_generale":{"cui":%s,%s}%s}],"notFound":[]}`, testCUI, general, sections)
}

func officeSection(street, number, locality, countyName, countyCode, details string) string {
	return fmt.Sprintf(`"adresa_sediu_social":{"sdenumire_Strada":%q,"snumar_Strada":%q,"sdenumire_Localitate":%q,"scod_Localitate":"","sdenumire_Judet":%q,"scod_Judet":"","scod_JudetAuto":%q,"stara":"RO","sdetalii_Adresa":%q,"scod_Postal":""}`,
		street, number, locality, countyName, countyCode, details)
}

func fiscalSection(street, number, locality, countyName, countyCode, details string) string {
	return fmt.Sprintf(`"adresa_domiciliu_fiscal":{"ddenumire_Strada":%q,"dnumar_Strada":%q,"ddenumire_Localitate":%q,"dcod_Localitate":"","ddenumire_Judet":%q,"dcod_Judet":"","dcod_JudetAuto":%q,"dtara":"RO","ddetalii_Adresa":%q,"dcod_Postal":""}`,
		street, number, locality, countyName, countyCode, details)
}

func TestNewClient_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]anaf.Option{
		"empty base URL":           anaf.WithBaseURL(" "),
		"nil HTTP client":          anaf.WithHTTPClient(nil),
		"nil clock":                anaf.WithClock(nil),
		"nil logger":               anaf.WithLogger(nil),
		"non-positive timeout":     anaf.WithTimeout(0),
		"negative request spacing": anaf.WithRequestSpacing(-time.Second),
		"negative cache TTL":       anaf.WithCache(-time.Minute, 10),
		"negative cache capacity":  anaf.WithCache(time.Minute, -1),
		"non-positive body limit":  anaf.WithBodyLimit(0),
	}

	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := anaf.NewClient(opt); err == nil {
				t.Errorf("NewClient(%s) error = nil, want an error", name)
			}
		})
	}
}

func TestLookupRequest_success(t *testing.T) {
	t.Parallel()

	t.Run("posts the integer CUI and the date in Bucharest as JSON", func(t *testing.T) {
		t.Parallel()

		type sent struct {
			method, contentType string
			body                []byte
		}
		requests := make(chan sent, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			requests <- sent{method: r.Method, contentType: r.Header.Get("Content-Type"), body: body}
			_, _ = io.WriteString(w, found(`"denumire":"Ferma Verde SRL"`, ""))
		}))
		t.Cleanup(server.Close)
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(newClock().Now),
		)

		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		got := <-requests
		if got.method != http.MethodPost || got.contentType != "application/json" {
			t.Errorf("request = %s %q, want POST application/json", got.method, got.contentType)
		}
		var payload []struct {
			CUI  jsontext.Value `json:"cui"`
			Data string         `json:"data"`
		}
		if err := json.Unmarshal(got.body, &payload); err != nil {
			t.Fatalf("request body %s: %v", got.body, err)
		}
		if len(payload) != 1 || string(payload[0].CUI) != testCUI || payload[0].Data != "2026-03-15" {
			t.Errorf("request body = %s, want [{\"cui\":%s,\"data\":\"2026-03-15\"}]", got.body, testCUI)
		}
	})
}

func TestLookupMapping_success(t *testing.T) {
	t.Parallel()

	t.Run("maps a found company", func(t *testing.T) {
		t.Parallel()
		body := found(
			`"denumire":"FERMA VERDE SRL","adresa":"MUNICIPIUL CLUJ-NAPOCA, STR. MOŢILOR, NR.10","nrRegCom":"J12/1234/2005","telefon":"","codPostal":"","stare_inregistrare":"INREGISTRAT din data 01.03.2005","data_inregistrare":"2005-03-01","cod_CAEN":"0111","forma_juridica":"SOCIETATE COMERCIALĂ CU RĂSPUNDERE LIMITATĂ"`,
			`"inregistrare_scop_Tva":{"scpTVA":true,"perioade_TVA":[]},"stare_inactiv":{"dataInactivare":"","dataReactivare":"","dataPublicare":"","dataRadiere":"","statusInactivi":false},`+
				officeSection("Str. Moţilor", "10", "Mun. Cluj-Napoca", "CLUJ", "CJ", "Bl. A, Ap. 3")+","+
				fiscalSection("Str. Moţilor", "10", "Mun. Cluj-Napoca", "CLUJ", "CJ", "Bl. A, Ap. 3"),
		)

		got, err := lookup(t, body)
		if err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		want := anaf.Company{
			Name:               "FERMA VERDE SRL",
			CUI:                parseCUI(t, testCUI),
			RegistrationNumber: "J12/1234/2005",
			CAENCode:           parseCAEN(t, "0111"),
			LegalForm:          "SOCIETATE COMERCIALĂ CU RĂSPUNDERE LIMITATĂ",
			RegistrationDate:   time.Date(2005, time.March, 1, 0, 0, 0, 0, time.UTC),
			County:             parseCounty(t, "Cluj"),
			Locality:           "Mun. Cluj-Napoca",
			Address:            "Str. Moților nr. 10, Bl. A, Ap. 3",
			VATPayer:           anaf.VATPayerYes,
			FiscalStatus:       anaf.FiscalStatusActive,
		}
		if got != want {
			t.Errorf("Lookup() = %+v, want %+v", got, want)
		}
		if vat, set := got.VATPayer.Bool(); !vat || !set {
			t.Errorf("VATPayer.Bool() = (%v, %v), want (true, true)", vat, set)
		}
	})
}

func TestLookupStatusMapping_success(t *testing.T) {
	t.Parallel()

	t.Run("marks an inactive or deregistered company as inactive and a non-payer as no", func(t *testing.T) {
		t.Parallel()

		for name, status := range map[string]string{
			"inactive":     `"statusInactivi":true,"dataRadiere":""`,
			"deregistered": `"statusInactivi":false,"dataRadiere":"2020-05-04"`,
		} {
			body := found(`"denumire":"Ferma Verde SRL"`, `"inregistrare_scop_Tva":{"scpTVA":false},"stare_inactiv":{`+status+`}`)

			got, err := lookup(t, body)
			if err != nil {
				t.Fatalf("Lookup(%s) error = %v", name, err)
			}

			if got.FiscalStatus != anaf.FiscalStatusInactive || got.VATPayer != anaf.VATPayerNo {
				t.Errorf("Lookup(%s) = fiscal status %q, VAT payer %q, want %q, %q", name, got.FiscalStatus, got.VATPayer, anaf.FiscalStatusInactive, anaf.VATPayerNo)
			}
			if vat, set := got.VATPayer.Bool(); vat || !set {
				t.Errorf("VATPayer.Bool() = (%v, %v), want (false, true)", vat, set)
			}
		}
	})

	t.Run("keeps a company with empty sections, such as an association, partial", func(t *testing.T) {
		t.Parallel()
		body := found(
			`"denumire":"ASOCIAŢIA  CRESCĂTORILOR ","adresa":"","nrRegCom":"","cod_CAEN":"","forma_juridica":"","data_inregistrare":""`,
			`"inregistrare_scop_Tva":{},"stare_inactiv":{},"adresa_sediu_social":{},"adresa_domiciliu_fiscal":{}`,
		)

		got, err := lookup(t, body)
		if err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		want := anaf.Company{
			Name:         "ASOCIAȚIA CRESCĂTORILOR",
			CUI:          parseCUI(t, testCUI),
			FiscalStatus: anaf.FiscalStatusActive,
		}
		if got != want {
			t.Errorf("Lookup() = %+v, want %+v", got, want)
		}
		if vat, set := got.VATPayer.Bool(); vat || set {
			t.Errorf("VATPayer.Bool() = (%v, %v), want (false, false)", vat, set)
		}
	})
}

func TestLookupPartialInvalidFields_success(t *testing.T) {
	t.Parallel()

	got, err := lookup(t, found(`"denumire":"Ferma Verde SRL","cod_CAEN":"111","data_inregistrare":"01.03.2005"`, ""))
	if err != nil {
		t.Fatalf("Lookup() error = %v", err)
	}

	if !got.CAENCode.IsZero() || !got.RegistrationDate.IsZero() {
		t.Errorf("Lookup() = CAEN %q, date %v, want both empty", got.CAENCode, got.RegistrationDate)
	}
}

func TestLookupLocation_success(t *testing.T) {
	t.Parallel()

	t.Run("takes the whole location from the registered office when the fiscal domicile differs", func(t *testing.T) {
		t.Parallel()
		body := found(
			`"denumire":"Ferma Verde SRL","adresa":"JUD. TIMIŞ, MUN. TIMIŞOARA, STR. GHEORGHE LAZĂR, NR.2"`,
			officeSection("Str. Lalelelor", "5", "Sat Valea Lungă", "JUD. ARGEŞ", "AG", "")+","+
				fiscalSection("Str. Gheorghe Lazăr", "2", "Mun. Timişoara", "TIMIŞ", "TM", ""),
		)

		got, err := lookup(t, body)
		if err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		if got.Address != "Str. Lalelelor nr. 5" || got.Locality != "Sat Valea Lungă" || got.County != parseCounty(t, "Argeș") {
			t.Errorf("Lookup() location = %q, %q, %q, want the registered office in Argeș", got.Address, got.Locality, got.County)
		}
	})

	t.Run("falls back to the fiscal domicile when the registered office is empty", func(t *testing.T) {
		t.Parallel()
		body := found(
			`"denumire":"Ferma Verde SRL","adresa":"JUD. TIMIŞ, MUN. TIMIŞOARA, STR. GHEORGHE LAZĂR, NR.2"`,
			officeSection("", "", "", "", "", "")+","+fiscalSection("Str. Gheorghe Lazăr", "", "Mun. Timişoara", "TIMIŞ", "TM", "Et. 2"),
		)

		got, err := lookup(t, body)
		if err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		if got.Address != "Str. Gheorghe Lazăr, Et. 2" || got.Locality != "Mun. Timișoara" || got.County != parseCounty(t, "Timiș") {
			t.Errorf("Lookup() location = %q, %q, %q, want the fiscal domicile in Timiș", got.Address, got.Locality, got.County)
		}
	})

	t.Run("falls back to the general address alone when both address sections are empty", func(t *testing.T) {
		t.Parallel()
		body := found(`"denumire":"Ferma Verde SRL","adresa":" JUD. TIMIŞ,  MUN. TIMIŞOARA "`, "")

		got, err := lookup(t, body)
		if err != nil {
			t.Fatalf("Lookup() error = %v", err)
		}

		if got.Address != "JUD. TIMIȘ, MUN. TIMIȘOARA" || got.Locality != "" || !got.County.IsZero() {
			t.Errorf("Lookup() location = %q, %q, %q, want only the general address", got.Address, got.Locality, got.County)
		}
	})
}

func TestLookupCache_success(t *testing.T) {
	t.Parallel()

	t.Run("answers a repeated lookup from the cache", func(t *testing.T) {
		t.Parallel()
		server, calls := serveJSON(t, found(`"denumire":"Ferma Verde SRL"`, ""))
		now := newClock()
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(now.Now),
		)

		first, err := client.Lookup(t.Context(), parseCUI(t, testCUI))
		if err != nil {
			t.Fatalf("first Lookup() error = %v", err)
		}
		now.advance(9 * time.Minute)
		second, err := client.Lookup(t.Context(), parseCUI(t, testCUI))
		if err != nil {
			t.Fatalf("second Lookup() error = %v", err)
		}

		if first != second || calls.Load() != 1 {
			t.Errorf("lookups = %+v, %+v with %d server calls, want the same company from one call", first, second, calls.Load())
		}
	})

	t.Run("asks the registry again once the cached profile expires", func(t *testing.T) {
		t.Parallel()
		server, calls := serveJSON(t, found(`"denumire":"Ferma Verde SRL"`, ""))
		now := newClock()
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(now.Now),
		)

		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); err != nil {
			t.Fatalf("first Lookup() error = %v", err)
		}
		now.advance(10 * time.Minute)
		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); err != nil {
			t.Fatalf("second Lookup() error = %v", err)
		}

		if got := calls.Load(); got != 2 {
			t.Errorf("server calls = %d, want 2", got)
		}
	})
}

func TestLookupCacheBypass_success(t *testing.T) {
	t.Parallel()

	t.Run("allows disabling the cache", func(t *testing.T) {
		t.Parallel()
		server, calls := serveJSON(t, found(`"denumire":"Ferma Verde SRL"`, ""))
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithCache(0, 0),
			anaf.WithRequestSpacing(0),
		)

		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); err != nil {
			t.Fatalf("first Lookup() error = %v", err)
		}
		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); err != nil {
			t.Fatalf("second Lookup() error = %v", err)
		}

		if got := calls.Load(); got != 2 {
			t.Errorf("server calls = %d, want 2", got)
		}
	})

	t.Run("does not cache a failure", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = io.WriteString(w, found(`"denumire":"Ferma Verde SRL"`, ""))
		}))
		t.Cleanup(server.Close)
		now := newClock()
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(now.Now),
		)

		if _, err := client.Lookup(t.Context(), parseCUI(t, testCUI)); !errors.Is(err, anaf.ErrUnavailable) {
			t.Fatalf("first Lookup() error = %v, want %v", err, anaf.ErrUnavailable)
		}
		now.advance(time.Second)
		got, err := client.Lookup(t.Context(), parseCUI(t, testCUI))
		if err != nil {
			t.Fatalf("second Lookup() error = %v", err)
		}

		if got.Name != "Ferma Verde SRL" || calls.Load() != 2 {
			t.Errorf("second lookup = %+v after %d calls, want the company from a second call", got, calls.Load())
		}
	})
}

func TestLookupThrottle_success(t *testing.T) {
	t.Parallel()

	t.Run("spaces concurrent requests at least one second apart", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var mu sync.Mutex
			var sent []time.Time
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				mu.Lock()
				sent = append(sent, time.Now())
				mu.Unlock()
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(found(`"denumire":"Ferma Verde SRL"`, "")))}, nil
			})}
			client := newClient(t, anaf.WithHTTPClient(httpClient))

			var wg sync.WaitGroup
			for _, raw := range []string{testCUI, "14399840"} {
				wg.Go(func() {
					_, _ = client.Lookup(t.Context(), parseCUI(t, raw))
				})
			}
			wg.Wait()

			if len(sent) != 2 {
				t.Fatalf("requests = %d, want 2", len(sent))
			}
			if gap := sent[1].Sub(sent[0]).Abs(); gap < time.Second {
				t.Errorf("requests %v apart, want at least 1s", gap)
			}
		})
	})
}

func TestLookupQueue_success(t *testing.T) {
	t.Parallel()

	t.Run("rejects requests that cannot start before the lookup timeout without delaying later ones", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var burst atomic.Int32
			httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, _ := io.ReadAll(req.Body)
				if strings.Contains(string(body), "14399840") {
					response := strings.Replace(found(`"denumire":"Alta SRL"`, ""), `"cui":`+testCUI, `"cui":14399840`, 1)
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
				}
				burst.Add(1)
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"found":[],"notFound":[]}`))}, nil
			})}
			client := newClient(t, anaf.WithHTTPClient(httpClient))
			start := time.Now()

			distinctCUIs := []string{"19", "27", "35", "43", "51", "60", "78", "86", "94", "108"}
			var wg sync.WaitGroup
			for _, raw := range distinctCUIs {
				wg.Go(func() {
					_, _ = client.Lookup(t.Context(), parseCUI(t, raw))
				})
			}
			wg.Wait()
			if got := burst.Load(); got != 5 {
				t.Errorf("burst requests sent = %d, want 5 within the lookup timeout", got)
			}
			got, err := client.Lookup(t.Context(), parseCUI(t, "14399840"))
			if err != nil {
				t.Fatalf("Lookup() after the burst error = %v", err)
			}

			if got.Name != "Alta SRL" || time.Since(start) > 5*time.Second {
				t.Errorf("Lookup() after the burst = %q at %v, want Alta SRL within 5s", got.Name, time.Since(start))
			}
		})
	})
}

func TestLookupCoalescing_success(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var calls atomic.Int32
		httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				<-release
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(found(`"denumire":"Ferma Verde SRL"`, ""))),
			}, nil
		})}
		client := newClient(t, anaf.WithHTTPClient(httpClient))
		id := parseCUI(t, testCUI)

		const callers = 5
		results := make([]anaf.Company, callers)
		errs := make([]error, callers)
		var wg sync.WaitGroup
		for i := range callers {
			wg.Go(func() {
				results[i], errs[i] = client.Lookup(t.Context(), id)
			})
		}
		synctest.Wait()
		close(release)
		wg.Wait()

		if got := calls.Load(); got != 1 {
			t.Fatalf("upstream calls = %d, want 1", got)
		}
		for i := range callers {
			if errs[i] != nil {
				t.Errorf("caller %d error = %v", i, errs[i])
			}
			if results[i].Name != "Ferma Verde SRL" {
				t.Errorf("caller %d name = %q, want Ferma Verde SRL", i, results[i].Name)
			}
		}
	})
}

func TestLookupCoalescingCancellation_success(t *testing.T) {
	t.Parallel()

	t.Run("canceling one caller does not cancel the shared request for another", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				select {
				case <-release:
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(found(`"denumire":"Ferma Verde SRL"`, ""))),
					}, nil
				case <-req.Context().Done():
					return nil, req.Context().Err()
				}
			})}
			client := newClient(t, anaf.WithHTTPClient(httpClient))
			id := parseCUI(t, testCUI)

			ctx1, cancel1 := context.WithCancel(t.Context())
			defer cancel1()

			var err1, err2 error
			var got2 anaf.Company
			var wg sync.WaitGroup
			wg.Go(func() {
				_, err1 = client.Lookup(ctx1, id)
			})
			wg.Go(func() {
				got2, err2 = client.Lookup(t.Context(), id)
			})
			synctest.Wait()
			cancel1()
			synctest.Wait()
			close(release)
			wg.Wait()

			if !errors.Is(err1, context.Canceled) {
				t.Errorf("canceled caller error = %v, want %v", err1, context.Canceled)
			}
			if err2 != nil || got2.Name != "Ferma Verde SRL" {
				t.Errorf("remaining caller = (%q, %v), want (Ferma Verde SRL, nil)", got2.Name, err2)
			}
		})
	})

	t.Run("canceling all callers cancels the upstream request", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			canceled := make(chan struct{})
			httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				<-req.Context().Done()
				close(canceled)
				return nil, req.Context().Err()
			})}
			client := newClient(t, anaf.WithHTTPClient(httpClient))
			id := parseCUI(t, testCUI)

			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			go func() {
				_, err := client.Lookup(ctx, id)
				done <- err
			}()

			synctest.Wait()
			cancel()

			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Errorf("Lookup() error = %v, want %v", err, context.Canceled)
			}
			<-canceled
		})
	})
}

func TestLookupLogging_success(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	server, _ := serveJSON(t, found(`"denumire":"Ferma Verde SRL"`, ""))
	client := newClient(t,
		anaf.WithBaseURL(server.URL),
		anaf.WithHTTPClient(server.Client()),
		anaf.WithClock(newClock().Now),
		anaf.WithLogger(logger),
	)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := client.Lookup(ctx, parseCUI(t, testCUI))

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Lookup() error = %v, want %v", err, context.Canceled)
	}
	var record struct {
		Level    string `json:"level"`
		Message  string `json:"msg"`
		Outcome  string `json:"outcome"`
		Duration *int64 `json:"duration"`
		Err      string `json:"err"`
	}
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatalf("logs = %q, want one JSON record: %v", logs.String(), err)
	}
	if record.Level != "INFO" || record.Message != "company lookup" || record.Outcome != "canceled" || record.Err != context.Canceled.Error() {
		t.Errorf("record = %+v, want INFO company lookup with outcome canceled and err %q", record, context.Canceled)
	}
	if record.Duration == nil {
		t.Errorf("record = %s, want a duration", logs.String())
	}
}

func TestLookup_failed(t *testing.T) {
	t.Parallel()

	t.Run("returns ErrInvalidCUI for a zero CUI", func(t *testing.T) {
		t.Parallel()

		client := newClient(t)
		if _, err := client.Lookup(t.Context(), cui.CUI{}); !errors.Is(err, anaf.ErrInvalidCUI) {
			t.Errorf("Lookup(zero) error = %v, want %v", err, anaf.ErrInvalidCUI)
		}
	})

	t.Run("returns ErrNotFound for a CUI in notFound", func(t *testing.T) {
		t.Parallel()

		_, err := lookup(t, `{"cod":200,"message":"SUCCESS","found":[],"notFound":[`+testCUI+`]}`)

		if !errors.Is(err, anaf.ErrNotFound) {
			t.Errorf("Lookup() error = %v, want %v", err, anaf.ErrNotFound)
		}
	})

	bodies := map[string]string{
		"empty found and notFound": `{"cod":200,"message":"SUCCESS","found":[],"notFound":[]}`,
		"another CUI found":        strings.Replace(found(`"denumire":"Alta SRL"`, ""), `"cui":`+testCUI, `"cui":14399840`, 1),
		"malformed JSON":           `{"found":[{"date_generale":`,
		"an oversized body":        found(`"denumire":"Ferma Verde SRL","padding":"`+strings.Repeat("x", 1<<20)+`"`, ""),
	}
	for name, body := range bodies {
		t.Run("returns ErrUnavailable for "+name, func(t *testing.T) {
			t.Parallel()

			_, err := lookup(t, body)

			if !errors.Is(err, anaf.ErrUnavailable) {
				t.Errorf("Lookup() error = %v, want %v", err, anaf.ErrUnavailable)
			}
		})
	}
}

func TestLookupResponse_failed(t *testing.T) {
	t.Parallel()

	t.Run("returns ErrUnavailable for a redirect without following it", func(t *testing.T) {
		t.Parallel()
		var moved atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/moved" {
				moved.Add(1)
				_, _ = io.WriteString(w, found(`"denumire":"Ferma Verde SRL"`, ""))
				return
			}
			http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
		}))
		t.Cleanup(server.Close)
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(newClock().Now),
		)

		_, err := client.Lookup(t.Context(), parseCUI(t, testCUI))

		if !errors.Is(err, anaf.ErrUnavailable) || moved.Load() != 0 {
			t.Errorf("Lookup() error = %v after %d redirected calls, want %v and none", err, moved.Load(), anaf.ErrUnavailable)
		}
	})

	for _, status := range []int{http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("returns ErrUnavailable for status %d", status), func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, found(`"denumire":"Ferma Verde SRL"`, ""))
			}))
			t.Cleanup(server.Close)
			client := newClient(t,
				anaf.WithBaseURL(server.URL),
				anaf.WithHTTPClient(server.Client()),
				anaf.WithClock(newClock().Now),
			)

			_, err := client.Lookup(t.Context(), parseCUI(t, testCUI))

			if !errors.Is(err, anaf.ErrUnavailable) {
				t.Errorf("Lookup() error = %v, want %v", err, anaf.ErrUnavailable)
			}
		})
	}

	t.Run("returns ErrUnavailable when the registry is slower than the lookup timeout", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				<-req.Context().Done()
				return nil, req.Context().Err()
			})}
			client := newClient(t, anaf.WithHTTPClient(httpClient))
			start := time.Now()

			_, err := client.Lookup(t.Context(), parseCUI(t, testCUI))

			if !errors.Is(err, anaf.ErrUnavailable) || errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Lookup() error = %v, want %v without a matchable deadline", err, anaf.ErrUnavailable)
			}
			if elapsed := time.Since(start); elapsed != 5*time.Second {
				t.Errorf("Lookup() gave up after %v, want 5s", elapsed)
			}
		})
	})

	t.Run("returns the cancellation of the caller's context", func(t *testing.T) {
		t.Parallel()
		server, _ := serveJSON(t, found(`"denumire":"Ferma Verde SRL"`, ""))
		client := newClient(t,
			anaf.WithBaseURL(server.URL),
			anaf.WithHTTPClient(server.Client()),
			anaf.WithClock(newClock().Now),
		)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := client.Lookup(ctx, parseCUI(t, testCUI))

		if !errors.Is(err, context.Canceled) || errors.Is(err, anaf.ErrUnavailable) {
			t.Errorf("Lookup() error = %v, want %v", err, context.Canceled)
		}
	})
}
