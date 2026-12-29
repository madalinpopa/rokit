package rotext

import (
	"strconv"
	"strings"
)

var commaBelow = strings.NewReplacer(
	"Ş", "Ș",
	"ş", "ș",
	"Ţ", "Ț",
	"ţ", "ț",
)

var plainLetters = strings.NewReplacer(
	"ă", "a", "Ă", "A",
	"â", "a", "Â", "A",
	"î", "i", "Î", "I",
	"ș", "s", "Ș", "S",
	"ş", "s", "Ş", "S",
	"ț", "t", "Ț", "T",
	"ţ", "t", "Ţ", "T",
)

func NormalizeDiacritics(s string) string {
	return commaBelow.Replace(s)
}

func Normalize(s string) string {
	return commaBelow.Replace(strings.Join(strings.Fields(s), " "))
}

func StripDiacritics(s string) string {
	return plainLetters.Replace(s)
}

func Count(n int, singular, plural string) string {
	rem := n % 100
	if rem < 0 {
		rem = -rem
	}
	switch {
	case n == 1 || n == -1:
		return strconv.Itoa(n) + " " + singular
	case n == 0 || (rem >= 1 && rem < 20):
		return strconv.Itoa(n) + " " + plural
	default:
		return strconv.Itoa(n) + " de " + plural
	}
}
