package cnp

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/madalinpopa/rokit/county"
)

const (
	weights  = "279146358279"
	redacted = "[redacted]"
)

var ErrInvalid = errors.New("invalid CNP")

type Sex string

const (
	SexMale   Sex = "M"
	SexFemale Sex = "F"
)

type CNP struct {
	digits string
}

func Parse(raw string) (CNP, error) {
	s := strings.TrimSpace(raw)
	if len(s) != 13 || !asciiDigits(s) {
		return CNP{}, ErrInvalid
	}
	sexDigit := s[0] - '0'
	if sexDigit < 1 || sexDigit > 8 {
		return CNP{}, ErrInvalid
	}
	if !validBirthDate(sexDigit, s[1:3], s[3:5], s[5:7]) {
		return CNP{}, ErrInvalid
	}
	if !validCountyCode(s[7:9]) {
		return CNP{}, ErrInvalid
	}
	if s[9:12] == "000" {
		return CNP{}, ErrInvalid
	}
	if controlDigit(s[:12]) != s[12] {
		return CNP{}, ErrInvalid
	}
	return CNP{digits: s}, nil
}

func ParseOptional(raw string) (CNP, error) {
	if strings.TrimSpace(raw) == "" {
		return CNP{}, nil
	}
	return Parse(raw)
}

func (c CNP) String() string {
	return c.digits
}

func (c CNP) Masked() string {
	if c.digits == "" {
		return ""
	}
	return c.digits[:7] + "******"
}

func (c CNP) LogValue() slog.Value {
	if c.digits == "" {
		return slog.StringValue("")
	}
	return slog.StringValue(redacted)
}

func (c CNP) IsZero() bool {
	return c == CNP{}
}

func (c CNP) Sex() Sex {
	if c.digits == "" {
		return ""
	}
	if (c.digits[0]-'0')%2 == 1 {
		return SexMale
	}
	return SexFemale
}

func (c CNP) ForeignResident() bool {
	return c.digits != "" && (c.digits[0] == '7' || c.digits[0] == '8')
}

func (c CNP) BirthDate() (time.Time, bool) {
	if c.digits == "" {
		return time.Time{}, false
	}
	century, ok := centuryFor(c.digits[0] - '0')
	if !ok {
		return time.Time{}, false
	}
	year := century + parseTwoDigits(c.digits[1:3])
	month := time.Month(parseTwoDigits(c.digits[3:5]))
	day := parseTwoDigits(c.digits[5:7])
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC), true
}

func (c CNP) County() (county.County, bool) {
	if c.digits == "" {
		return county.County{}, false
	}
	code := c.digits[7:9]
	if code == "70" {
		return county.County{}, false
	}
	if code >= "41" && code <= "48" {
		code = "40"
	}
	parsed, err := county.ParseNumericCode(code)
	if err != nil {
		return county.County{}, false
	}
	return parsed, true
}

func (c CNP) MarshalText() ([]byte, error) {
	return []byte(c.digits), nil
}

func (c CNP) AppendText(b []byte) ([]byte, error) {
	return append(b, c.digits...), nil
}

func (c *CNP) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}

func centuryFor(sexDigit byte) (int, bool) {
	switch sexDigit {
	case 1, 2:
		return 1900, true
	case 3, 4:
		return 1800, true
	case 5, 6:
		return 2000, true
	default:
		return 0, false
	}
}

func validBirthDate(sexDigit byte, yy, mm, dd string) bool {
	yearPart := parseTwoDigits(yy)
	month := parseTwoDigits(mm)
	day := parseTwoDigits(dd)
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	if century, ok := centuryFor(sexDigit); ok {
		year := century + yearPart
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		return date.Year() == year && int(date.Month()) == month && date.Day() == day
	}
	year := 2000 + yearPart
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return date.Year() == year && int(date.Month()) == month && date.Day() == day
}

func validCountyCode(code string) bool {
	if code == "70" || (code >= "41" && code <= "48") {
		return true
	}
	_, err := county.ParseNumericCode(code)
	return err == nil
}

func controlDigit(body string) byte {
	sum := 0
	for i := range len(weights) {
		sum += int(body[i]-'0') * int(weights[i]-'0')
	}
	remainder := sum % 11
	if remainder == 10 {
		return '1'
	}
	return byte('0' + remainder)
}

func parseTwoDigits(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
