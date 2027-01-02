// wrap.go breaks a text into lines of a given width, counted in letters.

package main

import (
	"strings"
	"unicode/utf8"
)

// WrapText returns text as lines of at most width letters, each holding as many words as fit.
// Whitespace between two words on a line becomes one space, and whitespace at either end of a line is dropped.
// A word longer than width starts a line of its own and is cut into pieces of width letters;
// the words after it may follow its last piece.
// Each "\n" in text starts a new line, and a line without words is kept as an empty string.
// An empty text gives no lines, and a width below 1 gives the lines of text unchanged.
func WrapText(text string, width int) []string {
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if width < 1 {
		return lines
	}
	var wrapped []string
	for _, line := range lines {
		wrapped = append(wrapped, wrapLine(line, width)...)
	}
	return wrapped
}

// wrapLine returns the words of line as one or more lines of at most width letters.
// A line without words gives one empty string. The width is a whole number above zero.
func wrapLine(line string, width int) []string {
	var wrapped, current []string
	currentLength := 0
	for _, word := range strings.Fields(line) {
		wordLength := utf8.RuneCountInString(word)
		if len(current) > 0 && currentLength+1+wordLength <= width {
			current = append(current, word)
			currentLength += 1 + wordLength
			continue
		}
		if len(current) > 0 {
			wrapped = append(wrapped, strings.Join(current, " "))
		}
		pieces := cutWord(word, width)
		last := len(pieces) - 1
		wrapped = append(wrapped, pieces[:last]...)
		current = []string{pieces[last]}
		currentLength = utf8.RuneCountInString(pieces[last])
	}
	return append(wrapped, strings.Join(current, " "))
}

// cutWord returns word in pieces of width letters, the last of which may be shorter.
// The width is a whole number above zero.
func cutWord(word string, width int) []string {
	var pieces []string
	start, length := 0, 0
	for i := range word {
		if length == width {
			pieces = append(pieces, word[start:i])
			start, length = i, 0
		}
		length++
	}
	return append(pieces, word[start:])
}
