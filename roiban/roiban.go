package roiban

import (
	"errors"
	"strings"
	"unicode"
)

const (
	ibanLength   = 24
	countryCode  = "RO"
	treasuryCode = "TREZ"
)

var ErrInvalid = errors.New("invalid Romanian IBAN")

type IBAN struct {
	raw string
}

func Parse(raw string) (IBAN, error) {
	compact := strings.ToUpper(strings.Join(strings.FieldsFunc(raw, unicode.IsSpace), ""))
	if len(compact) != ibanLength {
		return IBAN{}, ErrInvalid
	}
	if compact[:2] != countryCode {
		return IBAN{}, ErrInvalid
	}
	if !asciiDigits(compact[2:4]) || compact[2:4] < "02" || compact[2:4] > "98" || !asciiUpperLetters(compact[4:8]) || !asciiUpperAlnum(compact[8:]) {
		return IBAN{}, ErrInvalid
	}
	if mod97(compact) != 1 {
		return IBAN{}, ErrInvalid
	}
	return IBAN{raw: compact}, nil
}

func ParseOptional(raw string) (IBAN, error) {
	if strings.TrimSpace(raw) == "" {
		return IBAN{}, nil
	}
	return Parse(raw)
}

func (i IBAN) String() string {
	return i.raw
}

func (i IBAN) Formatted() string {
	if i.raw == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(ibanLength + 5)
	for pos := 0; pos < len(i.raw); pos += 4 {
		if pos > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(i.raw[pos : pos+4])
	}
	return b.String()
}

func (i IBAN) BankCode() string {
	if i.raw == "" {
		return ""
	}
	return i.raw[4:8]
}

func (i IBAN) Account() string {
	if i.raw == "" {
		return ""
	}
	return i.raw[8:]
}

func (i IBAN) IsTreasury() bool {
	return i.BankCode() == treasuryCode
}

func (i IBAN) IsZero() bool {
	return i == IBAN{}
}

func (i IBAN) MarshalText() ([]byte, error) {
	return []byte(i.raw), nil
}

func (i IBAN) AppendText(b []byte) ([]byte, error) {
	return append(b, i.raw...), nil
}

func (i *IBAN) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*i = parsed
	return nil
}

func mod97(iban string) int {
	rem := 0
	for _, part := range []string{iban[4:], iban[:4]} {
		for i := range len(part) {
			ch := part[i]
			if ch >= '0' && ch <= '9' {
				rem = (rem*10 + int(ch-'0')) % 97
			} else {
				rem = (rem*100 + int(ch-'A') + 10) % 97
			}
		}
	}
	return rem
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func asciiUpperLetters(s string) bool {
	for i := range len(s) {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func asciiUpperAlnum(s string) bool {
	for i := range len(s) {
		ch := s[i]
		isDigit := ch >= '0' && ch <= '9'
		isLetter := ch >= 'A' && ch <= 'Z'
		if !isDigit && !isLetter {
			return false
		}
	}
	return true
}
