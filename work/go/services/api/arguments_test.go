// arguments_test.go tests the program from its command line to its output and exit code.

package main

import (
	"strings"
	"testing"
)

func TestRunPrintsWhatTheArgumentsAskForOrRefusesThem(t *testing.T) {
	t.Parallel()
	const everyStyle = "greeting, farewell, welcome, thanks, cheer, night"
	tests := []struct {
		description string
		args        []string
		wantCode    int
		wantStdout  string
		// wantStderr holds the parts standard error must contain; none means it must be empty.
		wantStderr []string
	}{
		{description: "no arguments", args: nil, wantStdout: "Hello, world!\nGoodbye, world!\nWelcome back, world!\n"},
		{description: "default style, in the order given", args: []string{"Zoë", "Ada"}, wantStdout: "Hello, Zoë!\nHello, Ada!\n"},
		{description: "names with spaces and blank names", args: []string{" Ada Lovelace ", "", " \t"}, wantStdout: "Hello,  Ada Lovelace !\nHello, world!\nHello, world!\n"},
		{description: "greeting", args: []string{"-style", "greeting", "Ada"}, wantStdout: "Hello, Ada!\n"},
		{description: "farewell", args: []string{"-style", "farewell", "Ada", "Bo"}, wantStdout: "Goodbye, Ada!\nGoodbye, Bo!\n"},
		{description: "welcome", args: []string{"-style", "welcome", "Ada"}, wantStdout: "Welcome back, Ada!\n"},
		{description: "thanks", args: []string{"-style", "thanks", "Ada"}, wantStdout: "Thank you, Ada!\n"},
		{description: "cheer", args: []string{"-style", "cheer", "Ada"}, wantStdout: "Go, Ada!\n"},
		{description: "night", args: []string{"-style", "night", "Ada"}, wantStdout: "Good night, Ada!\n"},
		{description: "together", args: []string{"-together", "Ada", "", "Zoë"}, wantStdout: "Hello, Ada, world and Zoë!\n"},
		{description: "together with the style greeting", args: []string{"-together", "-style", "greeting", "Ada", "Bo"}, wantStdout: "Hello, Ada and Bo!\n"},
		{description: "together with another style", args: []string{"-together", "-style", "night", "Ada"}, wantCode: 2, wantStderr: []string{"-together", "not night", everyStyle}},
		{description: "unknown style", args: []string{"-style", "shout", "Ada"}, wantCode: 2, wantStderr: []string{`"shout"`, everyStyle}},
		{description: "style without names", args: []string{"-style", "greeting"}, wantCode: 2, wantStderr: []string{"at least one name", everyStyle}},
		{description: "together without names", args: []string{"-together"}, wantCode: 2, wantStderr: []string{"at least one name", everyStyle}},
		{description: "unknown flag", args: []string{"-loud", "Ada"}, wantCode: 2, wantStderr: []string{"-loud", everyStyle}},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr strings.Builder
			if code := run(test.args, &stdout, &stderr); code != test.wantCode {
				t.Errorf("run(%q) = %d, want %d", test.args, code, test.wantCode)
			}
			if got := stdout.String(); got != test.wantStdout {
				t.Errorf("run(%q) printed %q, want %q", test.args, got, test.wantStdout)
			}
			if len(test.wantStderr) == 0 && stderr.String() != "" {
				t.Errorf("run(%q) printed %q to standard error, want nothing", test.args, stderr.String())
			}
			for _, part := range test.wantStderr {
				if !strings.Contains(stderr.String(), part) {
					t.Errorf("run(%q) printed %q to standard error, want it to contain %q", test.args, stderr.String(), part)
				}
			}
		})
	}
}
