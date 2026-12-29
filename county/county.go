package county

import (
	"errors"
	"slices"
	"strings"

	"github.com/madalinpopa/rokit/rotext"
)

var ErrUnknown = errors.New("unknown county")

type County struct {
	code string
	name string
}

var counties = []County{
	{code: "AB", name: "Alba"},
	{code: "AR", name: "Arad"},
	{code: "AG", name: "Argeș"},
	{code: "BC", name: "Bacău"},
	{code: "BH", name: "Bihor"},
	{code: "BN", name: "Bistrița-Năsăud"},
	{code: "BT", name: "Botoșani"},
	{code: "BV", name: "Brașov"},
	{code: "BR", name: "Brăila"},
	{code: "B", name: "București"},
	{code: "BZ", name: "Buzău"},
	{code: "CS", name: "Caraș-Severin"},
	{code: "CL", name: "Călărași"},
	{code: "CJ", name: "Cluj"},
	{code: "CT", name: "Constanța"},
	{code: "CV", name: "Covasna"},
	{code: "DB", name: "Dâmbovița"},
	{code: "DJ", name: "Dolj"},
	{code: "GL", name: "Galați"},
	{code: "GR", name: "Giurgiu"},
	{code: "GJ", name: "Gorj"},
	{code: "HR", name: "Harghita"},
	{code: "HD", name: "Hunedoara"},
	{code: "IL", name: "Ialomița"},
	{code: "IS", name: "Iași"},
	{code: "IF", name: "Ilfov"},
	{code: "MM", name: "Maramureș"},
	{code: "MH", name: "Mehedinți"},
	{code: "MS", name: "Mureș"},
	{code: "NT", name: "Neamț"},
	{code: "OT", name: "Olt"},
	{code: "PH", name: "Prahova"},
	{code: "SM", name: "Satu Mare"},
	{code: "SJ", name: "Sălaj"},
	{code: "SB", name: "Sibiu"},
	{code: "SV", name: "Suceava"},
	{code: "TR", name: "Teleorman"},
	{code: "TM", name: "Timiș"},
	{code: "TL", name: "Tulcea"},
	{code: "VS", name: "Vaslui"},
	{code: "VL", name: "Vâlcea"},
	{code: "VN", name: "Vrancea"},
}

var (
	byName map[string]County
	byCode map[string]County
	byKey  map[string]County
)

var countyPrefixes = []string{"JUDETUL", "JUD.", "MUNICIPIUL"}

func init() {
	byName = make(map[string]County, len(counties))
	byCode = make(map[string]County, len(counties))
	byKey = make(map[string]County, len(counties))
	for _, c := range counties {
		byName[c.name] = c
		byCode[c.code] = c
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
