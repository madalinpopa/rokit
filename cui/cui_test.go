package cui_test

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/madalinpopa/rokit/cui"
)

func TestParse_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
	}{
		"eight digits":                           {raw: "18547290", want: "18547290"},
		"another eight digits":                   {raw: "14399840", want: "14399840"},
		"seven digits":                           {raw: "1590082", want: "1590082"},
		"two digits":                             {raw: "27", want: "27"},
		"ten digits":                             {raw: "1234567897", want: "1234567897"},
		"control digit from a remainder of ten":  {raw: "230", want: "230"},
		"RO prefix with a space":                 {raw: "RO 18547290", want: "18547290"},
		"lowercase ro prefix":                    {raw: "ro18547290", want: "18547290"},
		"surrounding and inner whitespace":       {raw: " 1854 7290\t", want: "18547290"},
		"mixed case prefix and inner whitespace": {raw: "Ro 13 548 146", want: "13548146"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := cui.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}

			if got.String() != tt.want {
				t.Errorf("Parse(%q).String() = %q, want %q", tt.raw, got.String(), tt.want)
			}
			if got.WithPrefix() != "RO"+tt.want {
				t.Errorf("Parse(%q).WithPrefix() = %q, want %q", tt.raw, got.WithPrefix(), "RO"+tt.want)
			}
			if got.IsZero() {
				t.Errorf("Parse(%q).IsZero() = true, want false", tt.raw)
			}
		})
	}
}

func TestParse_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw string
	}{
		"empty":                   {raw: ""},
		"whitespace only":         {raw: "  \t"},
		"wrong control digit":     {raw: "18547291"},
		"one digit":               {raw: "1"},
		"eleven digits":           {raw: "12345678901"},
		"letters":                 {raw: "12a45"},
		"leading zero":            {raw: "019"},
		"only the RO prefix":      {raw: "RO"},
		"prefix used twice":       {raw: "RORO18547290"},
		"non-ASCII digits":        {raw: "١٨٥٤٧٢٩٠"},
		"sign":                    {raw: "-18547290"},
		"prefix after the digits": {raw: "18547290RO"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := cui.Parse(tt.raw)

			if !errors.Is(err, cui.ErrInvalid) {
				t.Errorf("Parse(%q) error = %v, want %v", tt.raw, err, cui.ErrInvalid)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero CUI", tt.raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	t.Run("reports blank input as zero CUI", func(t *testing.T) {
		t.Parallel()

		for _, raw := range []string{"", "  \t"} {
			got, err := cui.ParseOptional(raw)
			if err != nil {
				t.Fatalf("ParseOptional(%q) error = %v", raw, err)
			}
			if !got.IsZero() || got.WithPrefix() != "" {
				t.Errorf("ParseOptional(%q) = %q, want zero CUI", raw, got)
			}
		}
	})

	t.Run("parses valid non-empty input", func(t *testing.T) {
		t.Parallel()

		got, err := cui.ParseOptional("RO 18547290")
		if err != nil {
			t.Fatalf("ParseOptional() error = %v", err)
		}
		if got.String() != "18547290" {
			t.Errorf("ParseOptional() = %q, want 18547290", got)
		}
	})
}

func TestParseOptional_failed(t *testing.T) {
	t.Parallel()

	if _, err := cui.ParseOptional("18547291"); !errors.Is(err, cui.ErrInvalid) {
		t.Errorf("ParseOptional() error = %v, want %v", err, cui.ErrInvalid)
	}
}

func TestInt64_success(t *testing.T) {
	t.Parallel()

	id, err := cui.Parse("RO 18547290")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := id.Int64(); got != 18547290 {
		t.Errorf("Int64() = %d, want 18547290", got)
	}
	if got := (cui.CUI{}).Int64(); got != 0 {
		t.Errorf("zero Int64() = %d, want 0", got)
	}
}

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		CUI cui.CUI `json:"cui,omitzero"`
	}

	id, err := cui.Parse("18547290")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := id.MarshalText()
	if err != nil || string(text) != "18547290" {
		t.Fatalf("MarshalText() = (%q, %v), want (\"18547290\", nil)", text, err)
	}
	appended, err := id.AppendText([]byte("id="))
	if err != nil || string(appended) != "id=18547290" {
		t.Fatalf("AppendText() = (%q, %v), want (\"id=18547290\", nil)", appended, err)
	}

	raw, err := json.Marshal(payload{CUI: id})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"cui":"18547290"}` {
		t.Fatalf("json.Marshal() = %s, want {\"cui\":\"18547290\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal([]byte(`{"cui":"RO 18547290"}`), &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.CUI != id {
		t.Errorf("decoded CUI = %q, want %q", decoded.CUI, id)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"cui":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.CUI.IsZero() {
		t.Errorf("decoded empty CUI = %q, want zero", empty.CUI)
	}

	omitted, err := json.Marshal(payload{})
	if err != nil {
		t.Fatalf("json.Marshal(zero) error = %v", err)
	}
	if string(omitted) != `{}` {
		t.Errorf("json.Marshal(zero) = %s, want {}", omitted)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var id cui.CUI
	if err := id.UnmarshalText([]byte("18547291")); !errors.Is(err, cui.ErrInvalid) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, cui.ErrInvalid)
	}
}
