// arguments.go turns the program's command line into the text it prints, or into a refusal.

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

// Exit codes of the program.
const (
	exitOK          = 0
	exitWriteFailed = 1
	exitRefused     = 2
)

// defaultStyleName names the style used when the command line gives none, the only one that can greet a group.
const defaultStyleName = "greeting"

// style is a way to address one person, chosen by its name on the command line.
type style struct {
	name    string
	compose func(name string) string
}

// styles holds every style the command line takes, in the order they are listed to the user.
var styles = []style{
	{name: defaultStyleName, compose: ComposeGreeting},
	{name: "farewell", compose: ComposeFarewell},
	{name: "welcome", compose: ComposeWelcome},
	{name: "thanks", compose: ComposeThanks},
	{name: "cheer", compose: ComposeCheer},
	{name: "night", compose: ComposeGoodNight},
}

// request is what a valid command line asks for.
// Without names, style and together are at their defaults.
type request struct {
	names []string
	style style
	// together asks for one line that greets all names, and is set only with the default style.
	together bool
}

// run prints the text args ask for to stdout, or what is wrong with them to stderr, and returns the exit code.
// The args exclude the program's name.
func run(args []string, stdout, stderr io.Writer) int {
	asked, err := parseRequest(args)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n%s\n", err, usage())
		return exitRefused
	}
	if _, err := fmt.Fprintln(stdout, composeText(asked)); err != nil {
		fmt.Fprintf(stderr, "print the text: %v\n", err)
		return exitWriteFailed
	}
	return exitOK
}

// parseRequest returns the request args make, with the flags before the names.
func parseRequest(args []string) (request, error) {
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	styleName := flags.String("style", defaultStyleName, "")
	together := flags.Bool("together", false, "")
	if err := flags.Parse(args); err != nil {
		return request{}, err
	}

	chosen, err := findStyle(*styleName)
	if err != nil {
		return request{}, err
	}
	if flags.NArg() == 0 && flags.NFlag() > 0 {
		return request{}, errors.New("-style and -together need at least one name")
	}
	if *together && chosen.name != defaultStyleName {
		return request{}, fmt.Errorf("-together takes only the style %s, not %s", defaultStyleName, chosen.name)
	}
	return request{names: flags.Args(), style: chosen, together: *together}, nil
}

// findStyle returns the style called name.
func findStyle(name string) (style, error) {
	for _, candidate := range styles {
		if candidate.name == name {
			return candidate, nil
		}
	}
	return style{}, fmt.Errorf("unknown style %q", name)
}

// usage returns the arguments the program takes, every style included.
func usage() string {
	names := make([]string, len(styles))
	for i, known := range styles {
		names[i] = known.name
	}
	return "usage: api [-style STYLE] [-together] [--] [NAME ...]\n" +
		"STYLE is one of: " + strings.Join(names, ", ") + " (default " + defaultStyleName + ")\n" +
		"-together greets all names in one line, in the style " + defaultStyleName + " only"
}

// composeText returns the lines that answer asked, separated by newlines.
// Without names they are a greeting, a farewell and a welcome to the world.
func composeText(asked request) string {
	if len(asked.names) == 0 {
		return strings.Join([]string{ComposeGreeting(""), ComposeFarewell(""), ComposeWelcome("")}, "\n")
	}
	if asked.together {
		return ComposeGroupGreeting(asked.names)
	}
	lines := make([]string, len(asked.names))
	for i, name := range asked.names {
		lines[i] = asked.style.compose(name)
	}
	return strings.Join(lines, "\n")
}
