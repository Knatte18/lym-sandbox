// Package hiddenscreen runs a command on a screen that nobody sees.
//
// The screen is a KWin of its own with an X11 display, a D-Bus session and temporary directories of its own,
// so it shows nothing on the caller's screen and leaves no file of its own behind.
package hiddenscreen

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
)

var (
	// ErrNotStarted means the hidden screen did not start, and the command was never run.
	ErrNotStarted = errors.New("the hidden screen did not start")
	// ErrLimit means the time limit ended the command.
	ErrLimit = errors.New("the time limit ended the hidden screen")
	// ErrScreenLost means the hidden screen ended while the command still ran.
	ErrScreenLost = errors.New("the hidden screen ended before the command did")
)

// Run runs command on a new hidden screen and returns command's own error.
// It returns once every process the command left behind has ended too, or limit has passed or ctx is done.
// No process and no temporary file of the screen or the command's processes is then left,
// except that a process is not found when it has a cleared environment and its parent ended before it was looked for.
// Such a process keeps Run from returning while it holds a stream of command that is no *os.File.
// A process told to end is killed when it still runs after killAfter.
//
// The command gets the environment in command.Env, or the caller's when that is nil,
// with the hidden screen's display, runtime directory and D-Bus session, and with SNAKE_START set.
func Run(ctx context.Context, command *exec.Cmd, limit, killAfter time.Duration) (err error) {
	ctx, cancel := context.WithTimeoutCause(ctx, limit, fmt.Errorf("%w after %v", ErrLimit, limit))
	defer cancel()

	screen, err := open(ctx, killAfter)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, screen.close()) }()

	command.Env = replaceVariables(command.Environ(), screen.variables)
	if err := command.Start(); err != nil {
		return err
	}
	screen.follow(command.Process.Pid)
	ended := make(chan error, 1)
	go func() { ended <- command.Wait() }()

	select {
	case err := <-ended:
		return errors.Join(err, screen.waitForLeftovers(ctx))
	case <-ctx.Done():
		err = context.Cause(ctx)
	case <-screen.ended:
		err = fmt.Errorf("%w\n%s", ErrScreenLost, screen.log())
	}
	stopErr := stopProcesses(screen.commandProcesses, screen.killAfter)
	if stopErr != nil {
		// Killed, so that the wait below ends; a command that has ended already is no error.
		_ = command.Process.Kill()
	}
	<-ended
	return errors.Join(err, stopErr)
}

// replaceVariables returns environment with each of variables set, or removed when its value is empty.
func replaceVariables(environment []string, variables map[string]string) []string {
	replaced := slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		_, found := variables[name]
		return found
	})
	for name, value := range variables {
		if value != "" {
			replaced = append(replaced, name+"="+value)
		}
	}
	return replaced
}
