package cnp_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/madalinpopa/rokit/cnp"
	"github.com/madalinpopa/rokit/county"
)

type cnpCase struct {
	raw             string
	want            string
	sex             cnp.Sex
	foreignResident bool
	birthDate       time.Time
	hasBirthDate    bool
	county          county.County
	hasCounty       bool
}

func assertCNP(t *testing.T, got cnp.CNP, want cnpCase) {
	t.Helper()

	if got.String() != want.want || got.IsZero() {
		t.Errorf("String() = %q (zero=%v), want %q", got.String(), got.IsZero(), want.want)
	}
	if got.Sex() != want.sex || got.ForeignResident() != want.foreignResident {
		t.Errorf("Sex/ForeignResident = (%q, %v), want (%q, %v)", got.Sex(), got.ForeignResident(), want.sex, want.foreignResident)
	}
	birthDate, hasBirthDate := got.BirthDate()
	if hasBirthDate != want.hasBirthDate || !birthDate.Equal(want.birthDate) {
		t.Errorf("BirthDate() = (%v, %v), want (%v, %v)", birthDate, hasBirthDate, want.birthDate, want.hasBirthDate)
	}
	gotCounty, hasCounty := got.County()
	if hasCounty != want.hasCounty || gotCounty != want.county {
		t.Errorf("County() = (%+v, %v), want (%+v, %v)", gotCounty, hasCounty, want.county, want.hasCounty)
	}
	if wantMasked := want.want[:7] + "******"; got.Masked() != wantMasked {
		t.Errorf("Masked() = %q, want %q", got.Masked(), wantMasked)
	}
}

func TestParse_success(t *testing.T) {
	t.Parallel()

	cluj, _ := county.Parse("Cluj")
	bucuresti, _ := county.Parse("București")
	calarasi, _ := county.Parse("Călărași")

	tests := map[string]cnpCase{
		"1900s male in Cluj": {
			raw:          "1800101120017",
			want:         "1800101120017",
			sex:          cnp.SexMale,
			birthDate:    time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       cluj,
			hasCounty:    true,
		},
		"surrounding whitespace": {
			raw:          "  1800101120017\t",
			want:         "1800101120017",
			sex:          cnp.SexMale,
			birthDate:    time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       cluj,
			hasCounty:    true,
		},
		"remainder ten maps to control digit one": {
			raw:          "1800102120011",
			want:         "1800102120011",
			sex:          cnp.SexMale,
			birthDate:    time.Date(1980, time.January, 2, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       cluj,
			hasCounty:    true,
		},
		"1900s female in Sector 6 Bucharest": {
			raw:          "2990219469000",
			want:         "2990219469000",
			sex:          cnp.SexFemale,
			birthDate:    time.Date(1999, time.February, 19, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       bucuresti,
			hasCounty:    true,
		},
		"2000s female with May 2024 national code 70": {
			raw:          "6240515700014",
			want:         "6240515700014",
			sex:          cnp.SexFemale,
			birthDate:    time.Date(2024, time.May, 15, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			hasCounty:    false,
		},
		"foreign resident male in Calarasi": {
			raw:             "7900715510013",
			want:            "7900715510013",
			sex:             cnp.SexMale,
			foreignResident: true,
			hasBirthDate:    false,
			county:          calarasi,
			hasCounty:       true,
		},
		"1800s male": {
			raw:          "3991231400010",
			want:         "3991231400010",
			sex:          cnp.SexMale,
			birthDate:    time.Date(1899, time.December, 31, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       bucuresti,
			hasCounty:    true,
		},
		"leap day in 2000": {
			raw:          "5000229400019",
			want:         "5000229400019",
			sex:          cnp.SexMale,
			birthDate:    time.Date(2000, time.February, 29, 0, 0, 0, 0, time.UTC),
			hasBirthDate: true,
			county:       bucuresti,
			hasCounty:    true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := cnp.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}
			assertCNP(t, got, tt)
		})
	}
}

func TestParse_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"empty":                   "",
		"whitespace":              "   ",
		"too short":               "180010112001",
		"too long":                "18001011200170",
		"non-digits":              "180010112001a",
		"inner whitespace":        "1800101 120017",
		"invalid sex digit 0":     "0800101120015",
		"invalid sex digit 9":     "9800101120011",
		"invalid month 00":        "1800001120016",
		"invalid month 13":        "1801301120019",
		"invalid day 32":          "1800132120014",
		"feb 29 in non-leap 1900": "1000229400016",
		"feb 29 in non-leap 2001": "5010229400010",
		"invalid county 00":       "1800101000015",
		"invalid county 49":       "1800101490012",
		"invalid county 50":       "1800101500013",
		"invalid county 99":       "1800101990010",
		"sequence 000":            "1800101120008",
		"wrong control digit":     "1800101120018",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := cnp.Parse(raw)
			if !errors.Is(err, cnp.ErrInvalid) {
				t.Errorf("Parse(%q) error = %v, want %v", raw, err, cnp.ErrInvalid)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero CNP", raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	zero, err := cnp.ParseOptional("  ")
	if err != nil {
		t.Fatalf("ParseOptional() error = %v", err)
	}
	if !zero.IsZero() || zero.Sex() != "" || zero.Masked() != "" || zero.ForeignResident() {
		t.Errorf("zero CNP methods returned non-zero values")
	}
	if _, ok := zero.BirthDate(); ok {
		t.Errorf("zero BirthDate() ok = true, want false")
	}
	if _, ok := zero.County(); ok {
		t.Errorf("zero County() ok = true, want false")
	}

	got, err := cnp.ParseOptional("1800101120017")
	if err != nil || got.String() != "1800101120017" {
		t.Errorf("ParseOptional(valid) = (%q, %v), want (1800101120017, nil)", got, err)
	}
}

func TestLogValue_success(t *testing.T) {
	t.Parallel()

	id, err := cnp.Parse("1800101120017")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	logger.Info("check", "cnp", id, "empty", cnp.CNP{})

	output := buf.String()
	if strings.Contains(output, "1800101120017") {
		t.Errorf("log output leaked raw CNP: %s", output)
	}
	if !strings.Contains(output, "cnp=[redacted]") {
		t.Errorf("log output = %q, want cnp=[redacted]", output)
	}
}

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		CNP cnp.CNP `json:"cnp,omitzero"`
	}

	id, err := cnp.Parse("1800101120017")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := id.MarshalText()
	if err != nil || string(text) != "1800101120017" {
		t.Fatalf("MarshalText() = (%q, %v), want (1800101120017, nil)", text, err)
	}
	appended, err := id.AppendText([]byte("cnp="))
	if err != nil || string(appended) != "cnp=1800101120017" {
		t.Fatalf("AppendText() = (%q, %v), want (cnp=1800101120017, nil)", appended, err)
	}

	raw, err := json.Marshal(payload{CNP: id})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"cnp":"1800101120017"}` {
		t.Fatalf("json.Marshal() = %s, want {\"cnp\":\"1800101120017\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.CNP != id {
		t.Errorf("decoded CNP = %q, want %q", decoded.CNP, id)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"cnp":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.CNP.IsZero() {
		t.Errorf("decoded empty CNP = %q, want zero", empty.CNP)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var id cnp.CNP
	if err := id.UnmarshalText([]byte("1800101120018")); !errors.Is(err, cnp.ErrInvalid) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, cnp.ErrInvalid)
	}
}
