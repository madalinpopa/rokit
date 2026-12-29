package county

import (
	"errors"
	"slices"
	"strings"

	"github.com/madalinpopa/rokit/rotext"
)

var ErrUnknown = errors.New("unknown county")

type County struct {
	code        string
	numericCode string
	name        string
}

var counties = []County{
	{code: "AB", numericCode: "01", name: "Alba"},
	{code: "AR", numericCode: "02", name: "Arad"},
	{code: "AG", numericCode: "03", name: "Argeș"},
	{code: "BC", numericCode: "04", name: "Bacău"},
	{code: "BH", numericCode: "05", name: "Bihor"},
	{code: "BN", numericCode: "06", name: "Bistrița-Năsăud"},
	{code: "BT", numericCode: "07", name: "Botoșani"},
	{code: "BV", numericCode: "08", name: "Brașov"},
	{code: "BR", numericCode: "09", name: "Brăila"},
	{code: "B", numericCode: "40", name: "București"},
	{code: "BZ", numericCode: "10", name: "Buzău"},
	{code: "CS", numericCode: "11", name: "Caraș-Severin"},
	{code: "CL", numericCode: "51", name: "Călărași"},
	{code: "CJ", numericCode: "12", name: "Cluj"},
	{code: "CT", numericCode: "13", name: "Constanța"},
	{code: "CV", numericCode: "14", name: "Covasna"},
	{code: "DB", numericCode: "15", name: "Dâmbovița"},
	{code: "DJ", numericCode: "16", name: "Dolj"},
	{code: "GL", numericCode: "17", name: "Galați"},
	{code: "GR", numericCode: "52", name: "Giurgiu"},
	{code: "GJ", numericCode: "18", name: "Gorj"},
	{code: "HR", numericCode: "19", name: "Harghita"},
	{code: "HD", numericCode: "20", name: "Hunedoara"},
	{code: "IL", numericCode: "21", name: "Ialomița"},
	{code: "IS", numericCode: "22", name: "Iași"},
	{code: "IF", numericCode: "23", name: "Ilfov"},
	{code: "MM", numericCode: "24", name: "Maramureș"},
	{code: "MH", numericCode: "25", name: "Mehedinți"},
	{code: "MS", numericCode: "26", name: "Mureș"},
	{code: "NT", numericCode: "27", name: "Neamț"},
	{code: "OT", numericCode: "28", name: "Olt"},
	{code: "PH", numericCode: "29", name: "Prahova"},
	{code: "SM", numericCode: "30", name: "Satu Mare"},
	{code: "SJ", numericCode: "31", name: "Sălaj"},
	{code: "SB", numericCode: "32", name: "Sibiu"},
	{code: "SV", numericCode: "33", name: "Suceava"},
	{code: "TR", numericCode: "34", name: "Teleorman"},
	{code: "TM", numericCode: "35", name: "Timiș"},
	{code: "TL", numericCode: "36", name: "Tulcea"},
	{code: "VS", numericCode: "37", name: "Vaslui"},
	{code: "VL", numericCode: "38", name: "Vâlcea"},
	{code: "VN", numericCode: "39", name: "Vrancea"},
}

var (
	byName        map[string]County
	byCode        map[string]County
	byNumericCode map[string]County
	byKey         map[string]County
)

var countyPrefixes = []string{"JUDETUL", "JUD.", "MUNICIPIUL"}

func init() {
	byName = make(map[string]County, len(counties))
	byCode = make(map[string]County, len(counties))
	byNumericCode = make(map[string]County, len(counties))
	byKey = make(map[string]County, len(counties))
	for _, c := range counties {
		byName[c.name] = c
		byCode[c.code] = c
		byNumericCode[c.numericCode] = c
		byKey[normalizeKey(c.name)] = c
	}
}

func All() []County {
	return slices.Clone(counties)
}

func Parse(raw string) (County, error) {
	if c, ok := byName[raw]; ok {
		return c, nil
	}
	return County{}, ErrUnknown
}

func ParseOptional(raw string) (County, error) {
	if raw == "" {
		return County{}, nil
	}
	return Parse(raw)
}

func ParseCode(raw string) (County, error) {
	if c, ok := byCode[strings.ToUpper(rotext.Normalize(raw))]; ok {
		return c, nil
	}
	return County{}, ErrUnknown
}

func ParseNumericCode(raw string) (County, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 1 && trimmed[0] >= '1' && trimmed[0] <= '9' {
		trimmed = "0" + trimmed
	}
	if c, ok := byNumericCode[trimmed]; ok {
		return c, nil
	}
	return County{}, ErrUnknown
}

func Lookup(raw string) (County, bool) {
	return Match(raw, raw)
}

func Match(code, name string) (County, bool) {
	if c, err := ParseCode(code); err == nil {
		return c, true
	}
	key := normalizeKey(name)
	if key == "" {
		return County{}, false
	}
	c, ok := byKey[key]
	return c, ok
}

func (c County) Code() string {
	return c.code
}

func (c County) NumericCode() string {
	return c.numericCode
}

func (c County) String() string {
	return c.name
}

func (c County) IsZero() bool {
	return c == County{}
}

func (c County) MarshalText() ([]byte, error) {
	return []byte(c.name), nil
}

func (c County) AppendText(b []byte) ([]byte, error) {
	return append(b, c.name...), nil
}

func (c *County) UnmarshalText(text []byte) error {
	parsed, err := ParseOptional(string(text))
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}

func normalizeKey(name string) string {
	plain := rotext.StripDiacritics(rotext.Normalize(name))
	key := strings.ToUpper(strings.ReplaceAll(plain, "-", " "))
	for _, prefix := range countyPrefixes {
		if rest, ok := strings.CutPrefix(key, prefix); ok {
			key = rest
			break
		}
	}
	return strings.Join(strings.Fields(key), " ")
}
