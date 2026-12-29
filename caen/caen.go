package caen

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("invalid CAEN code")

type Code struct {
	code string
}

func Parse(raw string) (Code, error) {
	code := strings.TrimSpace(raw)
	if len(code) != 4 || !asciiDigits(code) {
		return Code{}, ErrInvalid
	}
	return Code{code: code}, nil
}

func ParseOptional(raw string) (Code, error) {
	if strings.TrimSpace(raw) == "" {
		return Code{}, nil
	}
	return Parse(raw)
}

func (c Code) String() string {
	return c.code
}

func (c Code) IsZero() bool {
	return c == Code{}
}

func (c Code) MarshalText() ([]byte, error) {
	return []byte(c.code), nil
}

func (c Code) AppendText(b []byte) ([]byte, error) {
	return append(b, c.code...), nil
}

func (c *Code) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
