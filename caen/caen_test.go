package caen_test

import (
	"errors"
	"testing"

	"github.com/madalinpopa/rokit/caen"
)

func TestParse_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
	}{
		"four digits":           {raw: "0111", want: "0111"},
		"surrounding spaces":    {raw: " 6201\t", want: "6201"},
		"highest four digits":   {raw: "9999", want: "9999"},
		"all zeros are allowed": {raw: "0000", want: "0000"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := caen.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}

			if got.String() != tt.want {
				t.Errorf("Parse(%q).String() = %q, want %q", tt.raw, got.String(), tt.want)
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
		"empty":            {raw: ""},
		"only whitespace":  {raw: "  "},
		"three digits":     {raw: "111"},
		"five digits":      {raw: "01111"},
		"letters":          {raw: "01a1"},
		"inner space":      {raw: "01 11"},
		"dotted notation":  {raw: "01.1"},
		"non-ASCII digits": {raw: "٠١١١"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := caen.Parse(tt.raw)

			if !errors.Is(err, caen.ErrInvalid) {
				t.Errorf("Parse(%q) error = %v, want %v", tt.raw, err, caen.ErrInvalid)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero Code", tt.raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "  "} {
		got, err := caen.ParseOptional(raw)
		if err != nil {
			t.Fatalf("ParseOptional(%q) error = %v", raw, err)
		}
		if !got.IsZero() {
			t.Errorf("ParseOptional(%q) = %q, want zero Code", raw, got)
		}
	}

	got, err := caen.ParseOptional(" 6201 ")
	if err != nil {
		t.Fatalf("ParseOptional() error = %v", err)
	}
	if got.String() != "6201" {
		t.Errorf("ParseOptional() = %q, want 6201", got)
	}
}
