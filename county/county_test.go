package county_test

import (
	"encoding/json/v2"
	"errors"
	"slices"
	"testing"

	"github.com/madalinpopa/rokit/county"
)

func TestParse_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		code string
	}{
		"county with diacritics":   {raw: "Argeș", code: "AG"},
		"county with a hyphen":     {raw: "Bistrița-Năsăud", code: "BN"},
		"county with a space":      {raw: "Satu Mare", code: "SM"},
		"the capital":              {raw: "București", code: "B"},
		"last county in the list":  {raw: "Vrancea", code: "VN"},
		"first county in the list": {raw: "Alba", code: "AB"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := county.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}

			if got.String() != tt.raw || got.Code() != tt.code || got.IsZero() {
				t.Errorf("Parse(%q) = (%q, %q), want (%q, %q)", tt.raw, got.String(), got.Code(), tt.raw, tt.code)
			}
		})
	}
}

func TestParse_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw string
	}{
		"empty":              {raw: ""},
		"unknown":            {raw: "Atlantida"},
		"without diacritics": {raw: "Arges"},
		"wrong casing":       {raw: "alba"},
		"padded":             {raw: " Alba "},
		"only whitespace":    {raw: " "},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := county.Parse(tt.raw)

			if !errors.Is(err, county.ErrUnknown) {
				t.Errorf("Parse(%q) error = %v, want %v", tt.raw, err, county.ErrUnknown)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero County", tt.raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	got, err := county.ParseOptional("")
	if err != nil {
		t.Fatalf("ParseOptional(\"\") error = %v", err)
	}
	if !got.IsZero() {
		t.Errorf("ParseOptional(\"\") = %q, want zero County", got)
	}

	got, err = county.ParseOptional("Cluj")
	if err != nil {
		t.Fatalf("ParseOptional(\"Cluj\") error = %v", err)
	}
	if got.String() != "Cluj" || got.Code() != "CJ" {
		t.Errorf("ParseOptional(\"Cluj\") = (%q, %q), want (Cluj, CJ)", got.String(), got.Code())
	}
}

func TestParseCode_success(t *testing.T) {
	t.Parallel()

	for _, c := range county.All() {
		t.Run(c.Code(), func(t *testing.T) {
			t.Parallel()

			got, err := county.ParseCode(" " + c.Code() + " ")
			if err != nil {
				t.Fatalf("ParseCode(%q) error = %v", c.Code(), err)
			}
			if got != c {
				t.Errorf("ParseCode(%q) = %+v, want %+v", c.Code(), got, c)
			}
		})
	}

	t.Run("accepts lowercase code", func(t *testing.T) {
		t.Parallel()

		got, err := county.ParseCode("cj")
		if err != nil {
			t.Fatalf("ParseCode(\"cj\") error = %v", err)
		}
		if got.String() != "Cluj" {
			t.Errorf("ParseCode(\"cj\") = %q, want Cluj", got)
		}
	})
}

func TestParseCode_failed(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "XX", "Cluj"} {
		if _, err := county.ParseCode(raw); !errors.Is(err, county.ErrUnknown) {
			t.Errorf("ParseCode(%q) error = %v, want %v", raw, err, county.ErrUnknown)
		}
	}
}

func TestParseNumericCode_success(t *testing.T) {
	t.Parallel()

	for _, c := range county.All() {
		t.Run(c.NumericCode(), func(t *testing.T) {
			t.Parallel()

			got, err := county.ParseNumericCode(" " + c.NumericCode() + " ")
			if err != nil {
				t.Fatalf("ParseNumericCode(%q) error = %v", c.NumericCode(), err)
			}
			if got != c {
				t.Errorf("ParseNumericCode(%q) = %+v, want %+v", c.NumericCode(), got, c)
			}
		})
	}

	t.Run("accepts single-digit code", func(t *testing.T) {
		t.Parallel()

		got, err := county.ParseNumericCode("4")
		if err != nil {
			t.Fatalf("ParseNumericCode(\"4\") error = %v", err)
		}
		if got.String() != "Bacău" || got.NumericCode() != "04" {
			t.Errorf("ParseNumericCode(\"4\") = (%q, %q), want (Bacău, 04)", got.String(), got.NumericCode())
		}
	})
}

func TestParseNumericCode_failed(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "0", "00", "41", "49", "50", "53", "70", "AB"} {
		if _, err := county.ParseNumericCode(raw); !errors.Is(err, county.ErrUnknown) {
			t.Errorf("ParseNumericCode(%q) error = %v, want %v", raw, err, county.ErrUnknown)
		}
	}
}

func TestMatch_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		code string
		name string
		want string
		ok   bool
	}{
		"prefers code over name":                {code: "AG", name: "CLUJ", want: "Argeș", ok: true},
		"JUD. prefix":                           {name: "JUD. CLUJ", want: "Cluj", ok: true},
		"JUDETUL without diacritics and hyphen": {name: "JUDETUL BISTRITA NASAUD", want: "Bistrița-Năsăud", ok: true},
		"MUNICIPIUL with cedilla":               {name: "MUNICIPIUL BUCUREŞTI", want: "București", ok: true},
		"cedilla with hyphen":                   {name: "Caraş-Severin", want: "Caraș-Severin", ok: true},
		"extra spaces":                          {name: "  SATU   MARE ", want: "Satu Mare", ok: true},
		"JUD. without space":                    {name: "JUD.VÂLCEA", want: "Vâlcea", ok: true},
		"unknown name":                          {name: "Sectorul 9 al Atlantidei", want: "", ok: false},
		"empty":                                 {want: "", ok: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, ok := county.Match(tt.code, tt.name)
			if ok != tt.ok || got.String() != tt.want {
				t.Errorf("Match(%q, %q) = (%q, %v), want (%q, %v)", tt.code, tt.name, got.String(), ok, tt.want, tt.ok)
			}
		})
	}
}

func TestAll_success(t *testing.T) {
	t.Parallel()

	t.Run("lists the 41 counties and București in order", func(t *testing.T) {
		t.Parallel()
		want := []string{
			"Alba", "Arad", "Argeș", "Bacău", "Bihor", "Bistrița-Năsăud", "Botoșani", "Brașov", "Brăila", "București", "Buzău",
			"Caraș-Severin", "Călărași", "Cluj", "Constanța", "Covasna", "Dâmbovița", "Dolj", "Galați", "Giurgiu", "Gorj", "Harghita",
			"Hunedoara", "Ialomița", "Iași", "Ilfov", "Maramureș", "Mehedinți", "Mureș", "Neamț", "Olt", "Prahova", "Satu Mare",
			"Sălaj", "Sibiu", "Suceava", "Teleorman", "Timiș", "Tulcea", "Vaslui", "Vâlcea", "Vrancea",
		}

		all := county.All()

		got := make([]string, 0, len(all))
		for _, c := range all {
			got = append(got, c.String())
		}
		if !slices.Equal(got, want) {
			t.Fatalf("All() = %v, want %v", got, want)
		}
		for i, name := range want {
			parsed, err := county.Parse(name)
			if err != nil {
				t.Errorf("Parse(%q) error = %v", name, err)
			}
			if parsed != all[i] {
				t.Errorf("Parse(%q) = %+v, want %+v", name, parsed, all[i])
			}
		}
	})

	t.Run("returns a copy the caller may change", func(t *testing.T) {
		t.Parallel()
		changed := county.All()
		changed[0] = county.County{}

		got := county.All()

		if got[0].String() != "Alba" {
			t.Errorf("All()[0] = %q after changing a previous result, want Alba", got[0])
		}
	})
}

func TestLookup_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
		ok   bool
	}{
		"uppercase code":       {raw: "CJ", want: "Cluj", ok: true},
		"lowercase code":       {raw: " b ", want: "București", ok: true},
		"canonical name":       {raw: "Argeș", want: "Argeș", ok: true},
		"messy prefixed name":  {raw: "JUD. BISTRITA NASAUD", want: "Bistrița-Năsăud", ok: true},
		"municipiul with code": {raw: "MUNICIPIUL BUCUREŞTI", want: "București", ok: true},
		"unknown":              {raw: "Atlantida", want: "", ok: false},
		"empty":                {raw: "", want: "", ok: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, ok := county.Lookup(tt.raw)
			if ok != tt.ok || got.String() != tt.want {
				t.Errorf("Lookup(%q) = (%q, %v), want (%q, %v)", tt.raw, got.String(), ok, tt.want, tt.ok)
			}
		})
	}
}

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		County county.County `json:"county,omitzero"`
	}

	cluj, err := county.Parse("Cluj")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := cluj.MarshalText()
	if err != nil || string(text) != "Cluj" {
		t.Fatalf("MarshalText() = (%q, %v), want (\"Cluj\", nil)", text, err)
	}
	appended, err := cluj.AppendText([]byte("county="))
	if err != nil || string(appended) != "county=Cluj" {
		t.Fatalf("AppendText() = (%q, %v), want (\"county=Cluj\", nil)", appended, err)
	}

	raw, err := json.Marshal(payload{County: cluj})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"county":"Cluj"}` {
		t.Fatalf("json.Marshal() = %s, want {\"county\":\"Cluj\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.County != cluj {
		t.Errorf("decoded County = %+v, want %+v", decoded.County, cluj)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"county":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.County.IsZero() {
		t.Errorf("decoded empty County = %q, want zero", empty.County)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var c county.County
	if err := c.UnmarshalText([]byte("Atlantida")); !errors.Is(err, county.ErrUnknown) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, county.ErrUnknown)
	}
}
