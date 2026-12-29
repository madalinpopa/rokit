package regcom

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/madalinpopa/rokit/county"
)

const (
	minYear = 1990
	maxYear = 2099
)

var ErrInvalid = errors.New("invalid trade registry number")

type RegistryType string

const (
	TypeCompany     RegistryType = "J"
	TypeIndividual  RegistryType = "F"
	TypeCooperative RegistryType = "C"
)

type Format string

const (
	FormatClassic Format = "classic"
	FormatUnified Format = "unified"
)

type Number struct {
	raw          string
	registryType RegistryType
	format       Format
	year         int
	sequence     int
	county       county.County
	hasCounty    bool
}

func Parse(raw string) (Number, error) {
	compact := strings.ToUpper(strings.Join(strings.FieldsFunc(raw, unicode.IsSpace), ""))
	if compact == "" {
		return Number{}, ErrInvalid
	}
	if strings.ContainsRune(compact, '/') {
		return parseClassic(compact)
	}
	return parseUnified(compact)
}

func ParseOptional(raw string) (Number, error) {
	if strings.TrimSpace(raw) == "" {
		return Number{}, nil
	}
	return Parse(raw)
}

func (n Number) String() string {
	return n.raw
}

func (n Number) EUID() string {
	if n.raw == "" {
		return ""
	}
	return "ROONRC." + n.raw
}

func (n Number) IsZero() bool {
	return n == Number{}
}

func (n Number) Type() RegistryType {
	return n.registryType
}

func (n Number) Format() Format {
	return n.format
}

func (n Number) Year() int {
	return n.year
}

func (n Number) Sequence() int {
	return n.sequence
}

func (n Number) County() (county.County, bool) {
	return n.county, n.hasCounty
}

func (n Number) MarshalText() ([]byte, error) {
	return []byte(n.raw), nil
}

func (n Number) AppendText(b []byte) ([]byte, error) {
	return append(b, n.raw...), nil
}

func (n *Number) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*n = parsed
	return nil
}

func parseClassic(compact string) (Number, error) {
	parts := strings.Split(compact, "/")
	if len(parts) != 3 {
		return Number{}, ErrInvalid
	}
	prefix, seqPart, yearPart := parts[0], parts[1], parts[2]
	if len(prefix) < 2 || len(prefix) > 3 {
		return Number{}, ErrInvalid
	}
	regType, ok := parseRegistryType(prefix[0])
	if !ok {
		return Number{}, ErrInvalid
	}
	countyPart := prefix[1:]
	if !asciiDigits(countyPart) {
		return Number{}, ErrInvalid
	}
	parsedCounty, err := county.ParseNumericCode(countyPart)
	if err != nil {
		return Number{}, ErrInvalid
	}
	if len(seqPart) < 1 || len(seqPart) > 6 || !asciiDigits(seqPart) {
		return Number{}, ErrInvalid
	}
	seq, err := strconv.Atoi(seqPart)
	if err != nil || seq < 1 {
		return Number{}, ErrInvalid
	}
	year, ok := parseYear(yearPart)
	if !ok {
		return Number{}, ErrInvalid
	}
	canonical := fmt.Sprintf("%s%s/%d/%04d", regType, parsedCounty.NumericCode(), seq, year)
	return Number{
		raw:          canonical,
		registryType: regType,
		format:       FormatClassic,
		year:         year,
		sequence:     seq,
		county:       parsedCounty,
		hasCounty:    true,
	}, nil
}

func parseUnified(compact string) (Number, error) {
	if len(compact) != 14 {
		return Number{}, ErrInvalid
	}
	regType, ok := parseRegistryType(compact[0])
	if !ok || !asciiDigits(compact[1:]) {
		return Number{}, ErrInvalid
	}
	year, ok := parseYear(compact[1:5])
	if !ok {
		return Number{}, ErrInvalid
	}
	seq, err := strconv.Atoi(compact[5:11])
	if err != nil || seq < 1 {
		return Number{}, ErrInvalid
	}
	var parsedCounty county.County
	hasCounty := false
	if countyCode := compact[11:13]; countyCode != "00" {
		c, err := county.ParseNumericCode(countyCode)
		if err != nil {
			return Number{}, ErrInvalid
		}
		parsedCounty = c
		hasCounty = true
	}
	return Number{
		raw:          compact,
		registryType: regType,
		format:       FormatUnified,
		year:         year,
		sequence:     seq,
		county:       parsedCounty,
		hasCounty:    hasCounty,
	}, nil
}

func parseRegistryType(b byte) (RegistryType, bool) {
	switch RegistryType(b) {
	case TypeCompany, TypeIndividual, TypeCooperative:
		return RegistryType(b), true
	default:
		return "", false
	}
}

func parseYear(raw string) (int, bool) {
	if len(raw) != 4 || !asciiDigits(raw) {
		return 0, false
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year < minYear || year > maxYear {
		return 0, false
	}
	return year, true
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
