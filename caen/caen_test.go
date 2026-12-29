package caen_test

import (
	"encoding/json/v2"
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

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		CAEN caen.Code `json:"caen,omitzero"`
	}

	code, err := caen.Parse("0111")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := code.MarshalText()
	if err != nil || string(text) != "0111" {
		t.Fatalf("MarshalText() = (%q, %v), want (\"0111\", nil)", text, err)
	}
	appended, err := code.AppendText([]byte("code="))
	if err != nil || string(appended) != "code=0111" {
		t.Fatalf("AppendText() = (%q, %v), want (\"code=0111\", nil)", appended, err)
	}

	raw, err := json.Marshal(payload{CAEN: code})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"caen":"0111"}` {
		t.Fatalf("json.Marshal() = %s, want {\"caen\":\"0111\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.CAEN != code {
		t.Errorf("decoded CAEN = %q, want %q", decoded.CAEN, code)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"caen":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.CAEN.IsZero() {
		t.Errorf("decoded empty CAEN = %q, want zero", empty.CAEN)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var code caen.Code
	if err := code.UnmarshalText([]byte("111")); !errors.Is(err, caen.ErrInvalid) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, caen.ErrInvalid)
	}
}
