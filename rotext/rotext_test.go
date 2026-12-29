package rotext_test

import (
	"testing"

	"github.com/madalinpopa/rokit/rotext"
)

func TestNormalizeDiacritics_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
	}{
		"replaces cedilla letters with comma below":    {raw: "ŞşŢţ", want: "ȘșȚț"},
		"keeps existing comma below and other letters": {raw: "Iași, Constanța, ăâî", want: "Iași, Constanța, ăâî"},
		"preserves whitespace":                         {raw: "  Str. Moţilor  ", want: "  Str. Moților  "},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotext.NormalizeDiacritics(tt.raw); got != tt.want {
				t.Errorf("NormalizeDiacritics(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestNormalize_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
	}{
		"collapses whitespace and normalizes diacritics": {raw: " ASOCIAŢIA   CRESCĂTORILOR\t", want: "ASOCIAȚIA CRESCĂTORILOR"},
		"only whitespace becomes empty":                  {raw: "  \t\n ", want: ""},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotext.Normalize(tt.raw); got != tt.want {
				t.Errorf("Normalize(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestStripDiacritics_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		raw  string
		want string
	}{
		"strips all Romanian diacritics": {raw: "ăĂâÂîÎșȘşŞțȚţŢ", want: "aAaAiIsSsStTtT"},
		"keeps ASCII unchanged":          {raw: "Bistrița-Năsăud", want: "Bistrita-Nasaud"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotext.StripDiacritics(tt.raw); got != tt.want {
				t.Errorf("StripDiacritics(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestCount_success(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		n    int
		want string
	}{
		"zero uses plural without preposition":         {n: 0, want: "0 organizații"},
		"one uses singular":                            {n: 1, want: "1 organizație"},
		"two uses plural without preposition":          {n: 2, want: "2 organizații"},
		"nineteen uses plural without preposition":     {n: 19, want: "19 organizații"},
		"twenty uses preposition":                      {n: 20, want: "20 de organizații"},
		"one hundred uses preposition":                 {n: 100, want: "100 de organizații"},
		"one hundred one omits preposition":            {n: 101, want: "101 organizații"},
		"one hundred twenty uses preposition":          {n: 120, want: "120 de organizații"},
		"negative one uses singular":                   {n: -1, want: "-1 organizație"},
		"negative two omits preposition":               {n: -2, want: "-2 organizații"},
		"negative nineteen omits preposition":          {n: -19, want: "-19 organizații"},
		"negative twenty uses preposition":             {n: -20, want: "-20 de organizații"},
		"negative one hundred uses preposition":        {n: -100, want: "-100 de organizații"},
		"negative one hundred one omits preposition":   {n: -101, want: "-101 organizații"},
		"negative one hundred twenty uses preposition": {n: -120, want: "-120 de organizații"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := rotext.Count(tt.n, "organizație", "organizații"); got != tt.want {
				t.Errorf("Count(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}
