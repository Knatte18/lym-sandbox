// Package main runs one command on a hidden screen of its own and ends with the command's exit code.
//
//	hidden-screen [-limit 40m] <command> [<argument>...]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/Knatte18/lym-test/snake/player/hiddenscreen"
)

// killAfter is how long a process told to end may run before it is killed.
const killAfter = 5 * time.Second

// main runs the command the command line names on a hidden screen, and exits with the command's exit code,
// with 2 on wrong usage and with 1 on any other failure.
func main() {
	limit := flag.Duration("limit", 40*time.Minute, "longest time the hidden screen may last")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: hidden-screen [-limit <duration>] <command> [<argument>...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 || *limit <= 0 {
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	command := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := hiddenscreen.Run(ctx, command, *limit, killAfter)
	stop()

	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "hidden-screen:", err)
	var failed *exec.ExitError
	if errors.As(err, &failed) && failed.Exited() {
		os.Exit(failed.ExitCode())
	}
	os.Exit(1)
}
