package main

import "strings"

// IsBlank reports whether name is empty or holds only whitespace.
func IsBlank(name string) bool {
	return strings.TrimSpace(name) == ""
}

// IsEmptyName reports whether name is empty or holds only spaces; a tab or newline makes it non-empty.
func IsEmptyName(name string) bool {
	return strings.Trim(name, " ") == ""
}

// defaultName returns "world" when name is empty or whitespace, and name otherwise.
func defaultName(name string) string {
	if IsBlank(name) {
		return "world"
	}
	return name
}

// ComposeGreeting returns a greeting for name, using "world" when name is empty or whitespace.
func ComposeGreeting(name string) string {
	return "Hello, " + defaultName(name) + "!"
}

// ComposeGreetingAll returns one greeting per name, in order and separated by newlines, or "" when names is empty.
// A name that is empty or whitespace is greeted as "world".
func ComposeGreetingAll(names []string) string {
	greetings := make([]string, len(names))
	for i, name := range names {
		greetings[i] = ComposeGreeting(name)
	}
	return strings.Join(greetings, "\n")
}

// ComposeGroupGreeting returns one sentence that greets all names in order, such as "Hello, Ada, Zoë and Bo!".
// A name that is empty or whitespace is greeted as "world", and so is an empty names.
func ComposeGroupGreeting(names []string) string {
	switch len(names) {
	case 0:
		return ComposeGreeting("")
	case 1:
		return ComposeGreeting(names[0])
	}
	greeted := make([]string, len(names))
	for i, name := range names {
		greeted[i] = defaultName(name)
	}
	last := len(greeted) - 1
	return "Hello, " + strings.Join(greeted[:last], ", ") + " and " + greeted[last] + "!"
}

// ComposeFarewell returns a farewell for name, using "world" when name is empty or whitespace.
func ComposeFarewell(name string) string {
	return "Goodbye, " + defaultName(name) + "!"
}

// Farewell returns a farewell for name, using "world" when name is empty or whitespace.
func Farewell(name string) string {
	return ComposeFarewell(name)
}

// ComposeWelcome returns a welcome for a returning user called name, using "world" when name is empty or whitespace.
func ComposeWelcome(name string) string {
	return "Welcome back, " + defaultName(name) + "!"
}

// ComposeThanks returns a thank-you for name, using "world" when name is empty or whitespace.
func ComposeThanks(name string) string {
	return "Thank you, " + defaultName(name) + "!"
}

// ComposeApology returns an apology to name, using "world" when name is empty or whitespace.
func ComposeApology(name string) string {
	return "Sorry, " + defaultName(name) + "."
}

// ComposeCheer returns a cheer for name, using "world" when name is empty or whitespace.
func ComposeCheer(name string) string {
	return "Go, " + defaultName(name) + "!"
}

// ComposeTitle returns a letter salutation for title and name, using "world" when name is empty or whitespace.
// A title that is empty or whitespace is left out.
func ComposeTitle(title, name string) string {
	if IsBlank(title) {
		return "Dear " + defaultName(name) + ","
	}
	return "Dear " + title + " " + defaultName(name) + ","
}

// ComposeGoodNight returns a good-night wish for name, using "world" when name is empty or whitespace.
func ComposeGoodNight(name string) string {
	return "Good night, " + defaultName(name) + "!"
}

// Praise returns praise addressed to name, used as given.
func Praise(name string) string {
	return "Great job, " + name + "!"
}

// ShoutGreeting returns the greeting for name upper-cased, using "world" when name is empty or whitespace.
func ShoutGreeting(name string) string {
	return strings.ToUpper(ComposeGreeting(name))
}
