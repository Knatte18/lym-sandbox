// initials_test.go tests how a name is shortened to its initials.

package main

import "testing"

func TestInitials(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "two words", name: "Ada Lovelace", want: "A.L."},
		{description: "lower-case words", name: "ada lovelace", want: "A.L."},
		{description: "hyphenated word", name: "Jean-Luc Picard", want: "J.-L.P."},
		{description: "word without a letter", name: "Ada 42 Lovelace", want: "A.L."},
		{description: "lone hyphen between words", name: "Ada - Lovelace", want: "A.L."},
		{description: "hyphenated parts without a letter", name: "-Jean-7--Luc- Picard", want: "J.-L.P."},
		{description: "no letter in any word", name: "42 - 7-7 (!)", want: ""},
		{description: "marks around a word", name: "(Zoë)", want: "Z."},
		{description: "marks and digits before letters of hyphenated parts", name: "\"3jean-(luc) 'picard", want: "J.-L.P."},
		{description: "letters outside ASCII", name: "Øystein Ås", want: "Ø.Å."},
		{description: "lower-case letters outside ASCII in hyphenated parts", name: "(øystein)-åge 1élan", want: "Ø.-Å.É."},
		{description: "letter written with a combining mark", name: "a\u030Ase Lie", want: "A\u030A.L."},
		{description: "runs of mixed whitespace", name: " \tAda \n\u00A0 Lovelace\r\n", want: "A.L."},
		{description: "empty", name: "", want: ""},
		{description: "whitespace-only", name: " \t\n", want: ""},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := Initials(test.name); got != test.want {
				t.Errorf("Initials(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}
