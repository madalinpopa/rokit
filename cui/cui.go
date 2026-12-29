package cui

import (
	"errors"
	"strings"
	"unicode"
)

const weights = "753217532"

var ErrInvalid = errors.New("invalid CUI")

type CUI struct {
	digits string
}

func Parse(raw string) (CUI, error) {
	compact := strings.Join(strings.FieldsFunc(raw, unicode.IsSpace), "")
	if compact == "" {
		return CUI{}, ErrInvalid
	}
	if len(compact) >= 2 && strings.EqualFold(compact[:2], "RO") {
		compact = compact[2:]
	}
	if len(compact) < 2 || len(compact) > 10 || compact[0] == '0' || !asciiDigits(compact) {
		return CUI{}, ErrInvalid
	}
	if controlDigit(compact[:len(compact)-1]) != compact[len(compact)-1] {
		return CUI{}, ErrInvalid
	}
	return CUI{digits: compact}, nil
}

func ParseOptional(raw string) (CUI, error) {
	if strings.TrimSpace(raw) == "" {
		return CUI{}, nil
	}
	return Parse(raw)
}

func (c CUI) String() string {
	return c.digits
}

func (c CUI) WithPrefix() string {
	if c.digits == "" {
		return ""
	}
	return "RO" + c.digits
}

func (c CUI) Int64() int64 {
	var n int64
	for i := range len(c.digits) {
		n = n*10 + int64(c.digits[i]-'0')
	}
	return n
}

func (c CUI) IsZero() bool {
	return c == CUI{}
}

func (c CUI) MarshalText() ([]byte, error) {
	return []byte(c.digits), nil
}

func (c CUI) AppendText(b []byte) ([]byte, error) {
	return append(b, c.digits...), nil
}

func (c *CUI) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}

func controlDigit(body string) byte {
	padded := strings.Repeat("0", len(weights)-len(body)) + body
	sum := 0
	for i := range len(weights) {
		sum += int(padded[i]-'0') * int(weights[i]-'0')
	}
	remainder := sum * 10 % 11
	if remainder == 10 {
		remainder = 0
	}
	return byte('0' + remainder)
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
