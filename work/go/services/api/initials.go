// initials.go shortens a person's name to its initials.

package main

import (
	"strings"
	"unicode"
)

// Initials returns the upper-cased first letter of each word of name, each followed by a full stop, such as "A.L.".
// Words are parted by whitespace, and a hyphenated word gives one letter per part, such as "J.-L.".
// A word or part without a letter is left out together with its hyphen, so a name without letters gives "".
func Initials(name string) string {
	var initials strings.Builder
	for _, word := range strings.Fields(name) {
		initials.WriteString(wordInitials(word))
	}
	return initials.String()
}

// wordInitials returns the initials of the hyphen-separated parts of word, joined by hyphens, or "" when it has none.
func wordInitials(word string) string {
	var initials []string
	for _, part := range strings.Split(word, "-") {
		if letter := firstLetter(part); letter != "" {
			initials = append(initials, letter+".")
		}
	}
	return strings.Join(initials, "-")
}

// firstLetter returns the first letter of text upper-cased, with any combining marks on it, or "" when text has none.
func firstLetter(text string) string {
	start := strings.IndexFunc(text, unicode.IsLetter)
	if start < 0 {
		return ""
	}
	letters := []rune(text[start:])
	end := 1
	for end < len(letters) && unicode.IsMark(letters[end]) {
		end++
	}
	return string(unicode.ToUpper(letters[0])) + string(letters[1:end])
}
