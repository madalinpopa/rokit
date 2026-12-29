package cui_test

import (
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
