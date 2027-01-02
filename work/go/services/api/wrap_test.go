// wrap_test.go tests how a text is broken into lines, with worked examples and with generated texts.

package main

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWrapText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		text        string
		width       int
		want        []string
	}{
		{description: "words that fit exactly", text: "one two three", width: 7, want: []string{"one two", "three"}},
		{description: "words one letter too long together", text: "one two three", width: 6, want: []string{"one", "two", "three"}},
		{description: "runs of mixed whitespace", text: "  one \t  two\r\n three ", width: 20, want: []string{"one two", "three"}},
		{description: "rest of a long word with no room for the next word", text: "abcdefgh ij kl", width: 5, want: []string{"abcde", "fgh", "ij kl"}},
		{description: "rest of a long word shares its line", text: "abcdefg ij kl", width: 5, want: []string{"abcde", "fg ij", "kl"}},
		{description: "long word after a short one", text: "a bcdefgh", width: 4, want: []string{"a", "bcde", "fgh"}},
		{description: "long word of an exact multiple", text: "abcdef g", width: 3, want: []string{"abc", "def", "g"}},
		{description: "width of one", text: "ab c", width: 1, want: []string{"a", "b", "c"}},
		{description: "letters counted, not bytes", text: "Ås øy", width: 5, want: []string{"Ås øy"}},
		{description: "long non-ASCII word", text: "blåbærøl på", width: 3, want: []string{"blå", "bær", "øl", "på"}},
		{description: "line breaks and empty lines", text: "\none two\n\n \t\nthree\n", width: 5, want: []string{"", "one", "two", "", "", "three", ""}},
		{description: "long word and line break", text: "abcde\nf", width: 4, want: []string{"abcd", "e", "f"}},
		{description: "empty text", text: "", width: 5, want: nil},
		{description: "empty text without width", text: "", width: 0, want: nil},
		{description: "zero width", text: " one  two \n\nthree", width: 0, want: []string{" one  two ", "", "three"}},
		{description: "negative width", text: "one\ttwo\n", width: -1, want: []string{"one\ttwo", ""}},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := WrapText(test.text, test.width); !slices.Equal(got, test.want) {
				t.Errorf("WrapText(%q, %d) = %q, want %q", test.text, test.width, got, test.want)
			}
		})
	}
}

func FuzzWrapTextKeepsWidthAndLetters(f *testing.F) {
	f.Add("one two  three\n\nfour", 5)
	f.Add("blåbærsyltetøy på brød", 4)
	f.Add("cut \xff\xc3\xe2\x82 bytes", 2)
	f.Add(" one\ttwo \n", 0)

	f.Fuzz(func(t *testing.T, text string, width int) {
		lines := WrapText(text, width)
		if width >= 1 {
			for _, line := range lines {
				if length := utf8.RuneCountInString(line); length > width {
					t.Errorf("WrapText(%q, %d) gave %q of %d letters", text, width, line, length)
				}
			}
		}
		got := withoutWhitespace(strings.Join(lines, "\n"))
		if want := withoutWhitespace(text); got != want {
			t.Errorf("WrapText(%q, %d) kept the letters %q, want %q", text, width, got, want)
		}
	})
}

// withoutWhitespace returns text with all its whitespace removed.
func withoutWhitespace(text string) string {
	return strings.Join(strings.Fields(text), "")
}
