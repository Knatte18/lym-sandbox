// hiddenscreen_test.go tests how a command runs and ends on a hidden screen, with a stand-in for KWin that needs no
// graphics.

package hiddenscreen_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Knatte18/lym-test/snake/player/hiddenscreen"
)

const standInKWin = `#!/bin/sh
while [ "$1" != --exit-with-session ]; do shift; done
DISPLAY=:4242 WAYLAND_DISPLAY=stand-in XAUTHORITY=stand-in "$2"
`

// Not parallel: the subtests set PATH and TMPDIR for the whole process.
func TestRun(t *testing.T) {
	exitCode := func(want int) func(error) bool {
		return func(err error) bool {
			var failed *exec.ExitError
			return errors.As(err, &failed) && failed.ExitCode() == want
		}
	}
	is := func(want error) func(error) bool {
		return func(err error) bool { return errors.Is(err, want) }
	}
	tests := []struct {
		name       string
		kwin       string
		command    string
		limit      time.Duration
		wantErr    func(error) bool
		wantOutput string
		// startsBareProcess says that command writes to $BARE the pid of a process with a cleared environment.
		startsBareProcess bool
	}{
		{
			"HandsTheEnvironmentOn", standInKWin,
			`echo "$DISPLAY $SNAKE_START $XDG_DATA_HOME $SNAKE_FRAME" >"$OUTPUT"`,
			time.Minute, is(nil), ":4242 1 /my/data /my/frame.png\n", false,
		},
		{"GivesTheCommandsFailureOn", standInKWin, "exit 3", time.Minute, exitCode(3), "", false},
		{
			"WaitsForAProcessLeftBehind", standInKWin,
			`setsid sh -c 'sleep 0.5; echo late >"$OUTPUT"' &`,
			time.Minute, is(nil), "late\n", false,
		},
		{
			// The bare process ignores SIGTERM, and its parent does not, so it loses its parent before the kill.
			"EndsAtTheLimit", standInKWin,
			`sh -c 'trap "" TERM; env -i sleep 60 & echo $! >"$BARE"; trap - TERM; wait' &
			trap "" TERM; echo started >"$OUTPUT"; setsid sleep 60 & sleep 60; sleep 60`,
			4 * time.Second, is(hiddenscreen.ErrLimit), "started\n", true,
		},
		{
			"NeverRunsTheCommandWithoutAScreen", "#!/bin/sh\nexit 1\n",
			`echo ran >"$OUTPUT"`,
			time.Minute, is(hiddenscreen.ErrNotStarted), "", false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			programs := t.TempDir()
			// D-Bus refuses a socket whose path is too long, and t.TempDir puts the test's name in the path.
			temporary, err := os.MkdirTemp("", "")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.RemoveAll(temporary); err != nil {
					t.Error(err)
				}
			})
			if err := os.WriteFile(filepath.Join(programs, "kwin_wayland"), []byte(tt.kwin), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", programs+":"+os.Getenv("PATH"))
			t.Setenv("TMPDIR", temporary)
			output := filepath.Join(t.TempDir(), "output")
			bare := filepath.Join(t.TempDir(), "bare")
			command := exec.Command("sh", "-c", tt.command)
			command.Env = append(os.Environ(), "OUTPUT="+output, "BARE="+bare, "DISPLAY=:0", "XDG_DATA_HOME=/my/data",
				"SNAKE_FRAME=/my/frame.png")

			err = hiddenscreen.Run(context.Background(), command, tt.limit, 300*time.Millisecond)

			if !tt.wantErr(err) {
				t.Errorf("Run = %v", err)
			}
			if got, _ := os.ReadFile(output); string(got) != tt.wantOutput {
				t.Errorf("the command wrote %q; want %q", got, tt.wantOutput)
			}
			if left, err := os.ReadDir(temporary); err != nil || len(left) > 0 {
				t.Errorf("temporary files left: %v, %v", left, err)
			}
			if left := processesNaming(temporary); len(left) > 0 {
				t.Errorf("processes left: %v", left)
			}
			if tt.startsBareProcess {
				pid, err := os.ReadFile(bare)
				if err != nil {
					t.Fatal(err)
				}
				// A process that has ended has no command line.
				if line, _ := os.ReadFile("/proc/" + strings.TrimSpace(string(pid)) + "/cmdline"); len(line) > 0 {
					t.Errorf("the process with a cleared environment is left: %q", line)
				}
			}
		})
	}
}

// processesNaming returns the /proc entries of the processes that were started with text in their environment.
func processesNaming(text string) []string {
	paths, _ := filepath.Glob("/proc/[0-9]*/environ")
	var found []string
	for _, path := range paths {
		if content, err := os.ReadFile(path); err == nil && strings.Contains(string(content), text) {
			found = append(found, path)
		}
	}
	return found
}
