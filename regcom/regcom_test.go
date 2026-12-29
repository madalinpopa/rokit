package regcom_test

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/madalinpopa/rokit/county"
	"github.com/madalinpopa/rokit/regcom"
)

func TestParse_success(t *testing.T) {
	t.Parallel()

	cluj, _ := county.Parse("Cluj")
	bacau, _ := county.Parse("Bacău")
	bucuresti, _ := county.Parse("București")
	calarasi, _ := county.Parse("Călărași")

	tests := map[string]struct {
		raw       string
		want      string
		regType   regcom.RegistryType
		format    regcom.Format
		year      int
		sequence  int
		county    county.County
		hasCounty bool
	}{
		"classic company": {
			raw:       "J12/1234/2005",
			want:      "J12/1234/2005",
			regType:   regcom.TypeCompany,
			format:    regcom.FormatClassic,
			year:      2005,
			sequence:  1234,
			county:    cluj,
			hasCounty: true,
		},
		"classic lowercase with spaces and single-digit county": {
			raw:       " f 4 / 00042 / 2019 ",
			want:      "F04/42/2019",
			regType:   regcom.TypeIndividual,
			format:    regcom.FormatClassic,
			year:      2019,
			sequence:  42,
			county:    bacau,
			hasCounty: true,
		},
		"classic cooperative in Calarasi": {
			raw:       "C51/7/1995",
			want:      "C51/7/1995",
			regType:   regcom.TypeCooperative,
			format:    regcom.FormatClassic,
			year:      1995,
			sequence:  7,
			county:    calarasi,
			hasCounty: true,
		},
		"unified national format after July 2024": {
			raw:       "J2024001234005",
			want:      "J2024001234005",
			regType:   regcom.TypeCompany,
			format:    regcom.FormatUnified,
			year:      2024,
			sequence:  1234,
			hasCounty: false,
		},
		"unified migrated company with county code": {
			raw:       " j2022000123409 ",
			want:      "J2022000123409",
			regType:   regcom.TypeCompany,
			format:    regcom.FormatUnified,
			year:      2022,
			sequence:  123,
			county:    bucuresti,
			hasCounty: true,
		},
		"unified individual": {
			raw:       "F2025000001000",
			want:      "F2025000001000",
			regType:   regcom.TypeIndividual,
			format:    regcom.FormatUnified,
			year:      2025,
			sequence:  1,
			hasCounty: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := regcom.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}
			if got.String() != tt.want {
				t.Errorf("String() = %q, want %q", got.String(), tt.want)
			}
			if got.EUID() != "ROONRC."+tt.want {
				t.Errorf("EUID() = %q, want %q", got.EUID(), "ROONRC."+tt.want)
			}
			if got.IsZero() {
				t.Errorf("IsZero() = true, want false")
			}
			if got.Type() != tt.regType {
				t.Errorf("Type() = %q, want %q", got.Type(), tt.regType)
			}
			if got.Format() != tt.format {
				t.Errorf("Format() = %q, want %q", got.Format(), tt.format)
			}
			if got.Year() != tt.year {
				t.Errorf("Year() = %d, want %d", got.Year(), tt.year)
			}
			if got.Sequence() != tt.sequence {
				t.Errorf("Sequence() = %d, want %d", got.Sequence(), tt.sequence)
			}
			gotCounty, hasCounty := got.County()
			if hasCounty != tt.hasCounty || gotCounty != tt.county {
				t.Errorf("County() = (%+v, %v), want (%+v, %v)", gotCounty, hasCounty, tt.county, tt.hasCounty)
			}
		})
	}
}

func TestParse_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"empty":                     "",
		"whitespace":                "  \t",
		"classic unknown prefix":    "X12/123/2005",
		"classic missing slash":     "J12/123",
		"classic extra slash":       "J12/123/2005/1",
		"classic invalid county":    "J41/123/2005",
		"classic county 00":         "J00/123/2005",
		"classic prefix too long":   "J123/123/2005",
		"classic zero sequence":     "J12/0/2005",
		"classic sequence 7 digits": "J12/1234567/2005",
		"classic year too early":    "J12/123/1989",
		"classic year 2 digits":     "J12/123/05",
		"unified too short":         "J202400123400",
		"unified too long":          "J20240012340050",
		"unified unknown prefix":    "A2024001234005",
		"unified non-digits":        "J202400123A005",
		"unified year too early":    "J1989001234005",
		"unified zero sequence":     "J2024000000005",
		"unified invalid county":    "J2024001234415",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := regcom.Parse(raw)
			if !errors.Is(err, regcom.ErrInvalid) {
				t.Errorf("Parse(%q) error = %v, want %v", raw, err, regcom.ErrInvalid)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero Number", raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	zero, err := regcom.ParseOptional("  ")
	if err != nil {
		t.Fatalf("ParseOptional() error = %v", err)
	}
	if !zero.IsZero() || zero.EUID() != "" {
		t.Errorf("zero Number = (%q, %q), want empty", zero.String(), zero.EUID())
	}

	got, err := regcom.ParseOptional("J12/1234/2005")
	if err != nil || got.String() != "J12/1234/2005" {
		t.Errorf("ParseOptional(valid) = (%q, %v), want (J12/1234/2005, nil)", got, err)
	}
}

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		RegCom regcom.Number `json:"reg_com,omitzero"`
	}

	num, err := regcom.Parse("J12/1234/2005")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := num.MarshalText()
	if err != nil || string(text) != "J12/1234/2005" {
		t.Fatalf("MarshalText() = (%q, %v), want (J12/1234/2005, nil)", text, err)
	}
	appended, err := num.AppendText([]byte("nr="))
	if err != nil || string(appended) != "nr=J12/1234/2005" {
		t.Fatalf("AppendText() = (%q, %v), want (nr=J12/1234/2005, nil)", appended, err)
	}

	raw, err := json.Marshal(payload{RegCom: num})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"reg_com":"J12/1234/2005"}` {
		t.Fatalf("json.Marshal() = %s, want {\"reg_com\":\"J12/1234/2005\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.RegCom != num {
		t.Errorf("decoded RegCom = %+v, want %+v", decoded.RegCom, num)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"reg_com":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.RegCom.IsZero() {
		t.Errorf("decoded empty RegCom = %q, want zero", empty.RegCom)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var num regcom.Number
	if err := num.UnmarshalText([]byte("INVALID")); !errors.Is(err, regcom.ErrInvalid) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, regcom.ErrInvalid)
	}
}
