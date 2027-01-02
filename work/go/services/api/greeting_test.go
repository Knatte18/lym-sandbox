package main

import (
	"slices"
	"strings"
	"testing"
)

func TestComposeGreetingNames(t *testing.T) {
	longName := strings.Repeat("Bartholomew", 100)
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "surrounding spaces kept", name: "  Ada  ", want: "Hello,   Ada  !"},
		{description: "non-ASCII letter", name: "Zoë", want: "Hello, Zoë!"},
		{description: "very long name", name: longName, want: "Hello, " + longName + "!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeGreeting(test.name); got != test.want {
				t.Errorf("ComposeGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestIsBlank(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        bool
	}{
		{description: "empty", name: "", want: true},
		{description: "spaces only", name: "   ", want: true},
		{description: "mixed whitespace only", name: " \t\n", want: true},
		{description: "named", name: "Ada", want: false},
		{description: "named with surrounding spaces", name: "  Ada  ", want: false},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := IsBlank(test.name); got != test.want {
				t.Errorf("IsBlank(%q) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func TestIsEmptyName(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        bool
	}{
		{description: "empty", name: "", want: true},
		{description: "spaces only", name: "   ", want: true},
		{description: "tab and newline among spaces", name: " \t\n", want: false},
		{description: "named with surrounding spaces", name: "  Ada  ", want: false},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := IsEmptyName(test.name); got != test.want {
				t.Errorf("IsEmptyName(%q) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func TestComposeGreeting(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Hello, Ada!"},
		{description: "empty", name: "", want: "Hello, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Hello, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeGreeting(test.name); got != test.want {
				t.Errorf("ComposeGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeGreetingAll(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		names       []string
		want        string
	}{
		{description: "no names", names: nil, want: ""},
		{description: "one name", names: []string{"Ada"}, want: "Hello, Ada!"},
		{description: "several names with a blank one", names: []string{"Zoë", "", "Ada"}, want: "Hello, Zoë!\nHello, world!\nHello, Ada!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeGreetingAll(test.names); got != test.want {
				t.Errorf("ComposeGreetingAll(%q) = %q, want %q", test.names, got, test.want)
			}
		})
	}
}

func TestComposeGroupGreeting(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		names       []string
		want        string
	}{
		{description: "no names", names: nil, want: "Hello, world!"},
		{description: "one name", names: []string{"Ada"}, want: "Hello, Ada!"},
		{description: "one blank name", names: []string{" \t\n"}, want: "Hello, world!"},
		{description: "two names", names: []string{"Ada", "Zoë"}, want: "Hello, Ada and Zoë!"},
		{description: "three names", names: []string{"Ada", "Zoë", "Bo"}, want: "Hello, Ada, Zoë and Bo!"},
		{description: "several names with blank ones", names: []string{"", "Ada", "Zoë", " \t\n"}, want: "Hello, world, Ada, Zoë and world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			names := slices.Clone(test.names)
			if got := ComposeGroupGreeting(names); got != test.want {
				t.Errorf("ComposeGroupGreeting(%q) = %q, want %q", test.names, got, test.want)
			}
			if !slices.Equal(names, test.names) {
				t.Errorf("ComposeGroupGreeting changed its argument to %q, want %q", names, test.names)
			}
		})
	}
}

func TestComposeFarewell(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Goodbye, Ada!"},
		{description: "empty", name: "", want: "Goodbye, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Goodbye, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeFarewell(test.name); got != test.want {
				t.Errorf("ComposeFarewell(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestFarewellAddressesName(t *testing.T) {
	if got := Farewell("Ada"); got != "Goodbye, Ada!" {
		t.Errorf("Farewell(%q) = %q, want %q", "Ada", got, "Goodbye, Ada!")
	}
}

func TestComposeWelcome(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Welcome back, Ada!"},
		{description: "empty", name: "", want: "Welcome back, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Welcome back, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeWelcome(test.name); got != test.want {
				t.Errorf("ComposeWelcome(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeThanks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Thank you, Ada!"},
		{description: "empty", name: "", want: "Thank you, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Thank you, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeThanks(test.name); got != test.want {
				t.Errorf("ComposeThanks(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeApology(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Sorry, Ada."},
		{description: "empty", name: "", want: "Sorry, world."},
		{description: "whitespace-only", name: " \t\n", want: "Sorry, world."},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeApology(test.name); got != test.want {
				t.Errorf("ComposeApology(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeCheer(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Go, Ada!"},
		{description: "empty", name: "", want: "Go, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Go, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeCheer(test.name); got != test.want {
				t.Errorf("ComposeCheer(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeTitle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		title       string
		name        string
		want        string
	}{
		{description: "title and name", title: "Dr.", name: "Ada", want: "Dear Dr. Ada,"},
		{description: "empty name", title: "Dr.", name: "", want: "Dear Dr. world,"},
		{description: "empty title", title: "", name: "Ada", want: "Dear Ada,"},
		{description: "whitespace-only title and name", title: " \t\n", name: " \t\n", want: "Dear world,"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeTitle(test.title, test.name); got != test.want {
				t.Errorf("ComposeTitle(%q, %q) = %q, want %q", test.title, test.name, got, test.want)
			}
		})
	}
}

func TestComposeGoodNight(t *testing.T) {
	t.Parallel()
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Good night, Ada!"},
		{description: "empty", name: "", want: "Good night, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Good night, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			if got := ComposeGoodNight(test.name); got != test.want {
				t.Errorf("ComposeGoodNight(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestPraiseAddressesName(t *testing.T) {
	if got := Praise("Ada"); got != "Great job, Ada!" {
		t.Errorf("Praise(%q) = %q, want %q", "Ada", got, "Great job, Ada!")
	}
}

func TestShoutGreeting(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "HELLO, ADA!"},
		{description: "empty", name: "", want: "HELLO, WORLD!"},
		{description: "whitespace-only", name: " \t\n", want: "HELLO, WORLD!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ShoutGreeting(test.name); got != test.want {
				t.Errorf("ShoutGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}
