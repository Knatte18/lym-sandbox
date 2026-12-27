// screen.go starts the KWin behind a hidden screen and ends it without a trace.

package hiddenscreen

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	startTimeout = 30 * time.Second
	endTimeout   = 10 * time.Second
	pollInterval = 50 * time.Millisecond

	// logTailBytes is how much of KWin's log an error shows.
	logTailBytes = 2000
)

// busConfig is a D-Bus session without service directories, so that nothing can be started through it.
const busConfig = `<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:path=%s</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`

// sessionScript runs inside KWin's session: it hands the session's variables out and lasts until it reads a line from
// the pipe, or until nothing holds the pipe open for writing.
const sessionScript = `#!/bin/sh
dir=$(dirname "$0")
printf '%s\n' "$DISPLAY" "$WAYLAND_DISPLAY" "$XAUTHORITY" "$DBUS_SESSION_BUS_ADDRESS" >"$dir/ready.part"
mv "$dir/ready.part" "$dir/ready"
read -r _ <"$dir/end"
exit 0
`

// screen is one running hidden screen.
type screen struct {
	// dir is the temporary directory that holds every file of the screen.
	dir        string
	runtimeDir string
	// variables are what a process needs in its environment to run on this screen.
	variables map[string]string
	kwin      *exec.Cmd
	// ended is closed once KWin has ended.
	ended chan struct{}
	// end is the only writer of the pipe the session script reads; no child inherits it.
	end *os.File
	// killAfter is how long a process told to end may run before it is killed.
	killAfter time.Duration
	// found holds the command's processes seen so far, each pid with the time the process started.
	found map[int]uint64
}

// open starts a hidden screen and returns once a command can run on it.
func open(ctx context.Context, killAfter time.Duration) (*screen, error) {
	dir, err := os.MkdirTemp("", "snake-hidden-")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotStarted, err)
	}
	s := &screen{
		dir:        dir,
		runtimeDir: filepath.Join(dir, "runtime"),
		ended:      make(chan struct{}),
		killAfter:  killAfter,
		found:      map[int]uint64{},
	}
	if err := s.writeFiles(); err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w", ErrNotStarted, err), os.RemoveAll(dir))
	}
	// Opened for reading too, so that the open does not wait for the script.
	s.end, err = os.OpenFile(filepath.Join(dir, "end"), os.O_RDWR, 0)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w", ErrNotStarted, err), os.RemoveAll(dir))
	}
	if err := s.startKWin(); err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w", ErrNotStarted, err), s.end.Close(), os.RemoveAll(dir))
	}
	if err := s.waitUntilReady(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w\n%s", ErrNotStarted, err, s.log()), s.close())
	}
	return s, nil
}

// writeFiles fills the screen's directory with the directories, files and pipe that KWin's session needs.
func (s *screen) writeFiles() error {
	for _, name := range []string{"runtime", "config", "cache", "data", "state"} {
		if err := os.Mkdir(filepath.Join(s.dir, name), 0o700); err != nil {
			return err
		}
	}
	bus := fmt.Sprintf(busConfig, filepath.Join(s.runtimeDir, "bus"))
	return errors.Join(
		os.WriteFile(filepath.Join(s.dir, "bus.conf"), []byte(bus), 0o600),
		os.WriteFile(filepath.Join(s.dir, "session"), []byte(sessionScript), 0o700),
		syscall.Mkfifo(filepath.Join(s.dir, "end"), 0o600),
	)
}

// startKWin starts KWin in a D-Bus session of its own, and closes ended once it has ended.
func (s *screen) startKWin() error {
	log, err := os.Create(filepath.Join(s.dir, "log"))
	if err != nil {
		return err
	}
	defer log.Close()
	s.kwin = exec.Command("dbus-run-session", "--config-file="+filepath.Join(s.dir, "bus.conf"), "--",
		"kwin_wayland", "--virtual", "--width", "1920", "--height", "1080", "--xwayland",
		"--no-lockscreen", "--no-global-shortcuts", "--socket", "wayland-snake",
		"--exit-with-session", filepath.Join(s.dir, "session"))
	s.kwin.Env = replaceVariables(os.Environ(), map[string]string{
		"DISPLAY":         "",
		"WAYLAND_DISPLAY": "",
		"WAYLAND_SOCKET":  "",
		"XAUTHORITY":      "",
		"SNAKE_START":     "",
		"XDG_RUNTIME_DIR": s.runtimeDir,
		"XDG_CONFIG_HOME": filepath.Join(s.dir, "config"),
		"XDG_CACHE_HOME":  filepath.Join(s.dir, "cache"),
		"XDG_DATA_HOME":   filepath.Join(s.dir, "data"),
		"XDG_STATE_HOME":  filepath.Join(s.dir, "state"),
		"KDE_DEBUG":       "1",
	})
	s.kwin.Stdout, s.kwin.Stderr = log, log
	// In a group of its own, KWin outlives a Ctrl-C in the terminal until the command has been stopped.
	s.kwin.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := s.kwin.Start(); err != nil {
		return err
	}
	go func() {
		// The exit code says nothing the log does not, and a KWin told to end may give any.
		_ = s.kwin.Wait()
		close(s.ended)
	}()
	return nil
}

// waitUntilReady waits for the session script's variables and keeps them for the command.
func (s *screen) waitUntilReady(ctx context.Context) error {
	ctx, cancel := context.WithTimeoutCause(ctx, startTimeout, fmt.Errorf("KWin was not ready within %v", startTimeout))
	defer cancel()
	for {
		content, err := os.ReadFile(filepath.Join(s.dir, "ready"))
		if err == nil {
			lines := strings.Split(string(content), "\n")
			s.variables = map[string]string{
				"DISPLAY":                  lines[0],
				"WAYLAND_DISPLAY":          lines[1],
				"XAUTHORITY":               lines[2],
				"DBUS_SESSION_BUS_ADDRESS": lines[3],
				"XDG_RUNTIME_DIR":          s.runtimeDir,
				"SNAKE_START":              "1",
			}
			if lines[0] == "" {
				return errors.New("KWin has no X11 display")
			}
			return nil
		}
		select {
		case <-s.ended:
			return errors.New("KWin ended at once")
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(pollInterval):
		}
	}
}

// waitForLeftovers waits until every process the command started has ended.
func (s *screen) waitForLeftovers(ctx context.Context) error {
	for len(s.commandProcesses()) > 0 {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-s.ended:
			return fmt.Errorf("%w\n%s", ErrScreenLost, s.log())
		case <-time.After(pollInterval):
		}
	}
	return nil
}

// close ends every process of the screen and removes its files.
func (s *screen) close() error {
	errs := []error{stopProcesses(s.commandProcesses, s.killAfter)}
	// The line stays in the pipe, so a session script that is still to read it ends at once, and KWin with it.
	_, err := s.end.WriteString("\n")
	errs = append(errs, err)
	// The group is waited for, since KWin may outlast the session that started it,
	// and its file capability keeps its environment from being read.
	if !s.waitForGroup(endTimeout) {
		s.signalGroup(syscall.SIGTERM)
		s.waitForGroup(s.killAfter)
	}
	s.signalGroup(syscall.SIGKILL)
	<-s.ended
	errs = append(errs, stopProcesses(s.allProcesses, s.killAfter), s.end.Close(), s.removeStaleDisplay(),
		os.RemoveAll(s.dir))
	return errors.Join(errs...)
}

// waitForGroup waits up to timeout for KWin and its helpers to end, and reports whether they did.
func (s *screen) waitForGroup(timeout time.Duration) bool {
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(pollInterval) {
		if errors.Is(syscall.Kill(-s.kwin.Process.Pid, 0), syscall.ESRCH) {
			return true
		}
	}
	return false
}

// signalGroup signals KWin and its helpers; a group that has ended is no error.
func (s *screen) signalGroup(signal syscall.Signal) {
	_ = syscall.Kill(-s.kwin.Process.Pid, signal)
}

// removeStaleDisplay removes the display's socket and lock file when a KWin that did not end by itself left them.
func (s *screen) removeStaleDisplay() error {
	number, err := strconv.Atoi(strings.TrimPrefix(s.variables["DISPLAY"], ":"))
	if err != nil {
		return nil
	}
	lock := fmt.Sprintf("/tmp/.X%d-lock", number)
	content, err := os.ReadFile(lock)
	if err != nil {
		return nil
	}
	owner, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil || !errors.Is(syscall.Kill(owner, 0), syscall.ESRCH) {
		return nil
	}
	return errors.Join(os.RemoveAll(fmt.Sprintf("/tmp/.X11-unix/X%d", number)), os.Remove(lock))
}

// log returns the end of what KWin has printed.
func (s *screen) log() string {
	content, err := os.ReadFile(filepath.Join(s.dir, "log"))
	if err != nil {
		return err.Error()
	}
	return strings.TrimSpace(string(content[max(0, len(content)-logTailBytes):]))
}
