package roiban_test

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/madalinpopa/rokit/roiban"
)

func TestParse_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw       string
		want      string
		formatted string
		bankCode  string
		account   string
		treasury  bool
	}{
		"ISO standard example": {
			raw:       "RO49AAAA1B31007593840000",
			want:      "RO49AAAA1B31007593840000",
			formatted: "RO49 AAAA 1B31 0075 9384 0000",
			bankCode:  "AAAA",
			account:   "1B31007593840000",
		},
		"lowercase with spaces": {
			raw:       " ro49 aaaa 1b31 0075 9384 0000\t",
			want:      "RO49AAAA1B31007593840000",
			formatted: "RO49 AAAA 1B31 0075 9384 0000",
			bankCode:  "AAAA",
			account:   "1B31007593840000",
		},
		"State Treasury account": {
			raw:       "RO59 TREZ 7002 0A47 0100 XXXX",
			want:      "RO59TREZ70020A470100XXXX",
			formatted: "RO59 TREZ 7002 0A47 0100 XXXX",
			bankCode:  "TREZ",
			account:   "70020A470100XXXX",
			treasury:  true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := roiban.Parse(tt.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.raw, err)
			}
			if got.String() != tt.want {
				t.Errorf("String() = %q, want %q", got.String(), tt.want)
			}
			if got.Formatted() != tt.formatted {
				t.Errorf("Formatted() = %q, want %q", got.Formatted(), tt.formatted)
			}
			if got.BankCode() != tt.bankCode {
				t.Errorf("BankCode() = %q, want %q", got.BankCode(), tt.bankCode)
			}
			if got.Account() != tt.account {
				t.Errorf("Account() = %q, want %q", got.Account(), tt.account)
			}
			if got.IsTreasury() != tt.treasury {
				t.Errorf("IsTreasury() = %v, want %v", got.IsTreasury(), tt.treasury)
			}
			if got.IsZero() {
				t.Errorf("IsZero() = true, want false")
			}
		})
	}
}

func TestParse_failed(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"empty":                     "",
		"whitespace":                "   ",
		"wrong country":             "DE89370400440532013000",
		"too short":                 "RO49AAAA1B3100759384000",
		"too long":                  "RO49AAAA1B310075938400000",
		"non-digit check digits":    "RO4AAAAA1B31007593840000",
		"check digits 00":           "RO00AAAA1B31007593840000",
		"check digits 01":           "RO01AAAA0000000000000028",
		"check digits 99":           "RO99AAAA0000000000000026",
		"digit in bank code":        "RO49AAA11B31007593840000",
		"symbol in account":         "RO49AAAA1B31-07593840000",
		"wrong mod97 checksum":      "RO48AAAA1B31007593840000",
		"swapped digits in account": "RO49AAAA1B31007593840001",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := roiban.Parse(raw)
			if !errors.Is(err, roiban.ErrInvalid) {
				t.Errorf("Parse(%q) error = %v, want %v", raw, err, roiban.ErrInvalid)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) = %q, want zero IBAN", raw, got)
			}
		})
	}
}

func TestParseOptional_success(t *testing.T) {
	t.Parallel()

	zero, err := roiban.ParseOptional("  ")
	if err != nil {
		t.Fatalf("ParseOptional() error = %v", err)
	}
	if !zero.IsZero() || zero.Formatted() != "" || zero.BankCode() != "" || zero.Account() != "" || zero.IsTreasury() {
		t.Errorf("zero IBAN methods returned non-zero values")
	}

	got, err := roiban.ParseOptional("RO49 AAAA 1B31 0075 9384 0000")
	if err != nil || got.String() != "RO49AAAA1B31007593840000" {
		t.Errorf("ParseOptional(valid) = (%q, %v), want (RO49AAAA1B31007593840000, nil)", got, err)
	}
}

func TestTextEncoding_success(t *testing.T) {
	t.Parallel()

	type payload struct {
		IBAN roiban.IBAN `json:"iban,omitzero"`
	}

	iban, err := roiban.Parse("RO49AAAA1B31007593840000")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	text, err := iban.MarshalText()
	if err != nil || string(text) != "RO49AAAA1B31007593840000" {
		t.Fatalf("MarshalText() = (%q, %v), want (RO49AAAA1B31007593840000, nil)", text, err)
	}
	appended, err := iban.AppendText([]byte("iban="))
	if err != nil || string(appended) != "iban=RO49AAAA1B31007593840000" {
		t.Fatalf("AppendText() = (%q, %v), want (iban=RO49AAAA1B31007593840000, nil)", appended, err)
	}

	raw, err := json.Marshal(payload{IBAN: iban})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(raw) != `{"iban":"RO49AAAA1B31007593840000"}` {
		t.Fatalf("json.Marshal() = %s, want {\"iban\":\"RO49AAAA1B31007593840000\"}", raw)
	}

	var decoded payload
	if err := json.Unmarshal([]byte(`{"iban":"RO49 AAAA 1B31 0075 9384 0000"}`), &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.IBAN != iban {
		t.Errorf("decoded IBAN = %q, want %q", decoded.IBAN, iban)
	}

	var empty payload
	if err := json.Unmarshal([]byte(`{"iban":""}`), &empty); err != nil {
		t.Fatalf("json.Unmarshal(empty) error = %v", err)
	}
	if !empty.IBAN.IsZero() {
		t.Errorf("decoded empty IBAN = %q, want zero", empty.IBAN)
	}
}

func TestTextEncoding_failed(t *testing.T) {
	t.Parallel()

	var iban roiban.IBAN
	if err := iban.UnmarshalText([]byte("RO48AAAA1B31007593840000")); !errors.Is(err, roiban.ErrInvalid) {
		t.Errorf("UnmarshalText() error = %v, want %v", err, roiban.ErrInvalid)
	}
}
