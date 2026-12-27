// Package main sends key presses to the window of a running game.
//
//	send-keys -pid 1234 1s=Up 1.5s=Left 10s=Escape
//
// It waits for the window, and the times count from the moment it is found.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jezek/xgb"

	"github.com/Knatte18/lym-test/snake/player/keys"
)

// windowWait is the longest wait for the game's window.
const windowWait = 30 * time.Second

// main sends the key presses the command line names, and exits with 2 on wrong usage and 1 on a failure.
func main() {
	pid := flag.Int("pid", 0, "process id of the game")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: send-keys -pid <process id> <time>=<key>...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *pid <= 0 || flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := send(*pid, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "send-keys:", err)
		os.Exit(1)
	}
}

// send parses the presses in texts and sends them to the window of process pid.
func send(pid int, texts []string) error {
	var presses []keys.Press
	for _, text := range texts {
		press, err := keys.ParsePress(text)
		if err != nil {
			return err
		}
		presses = append(presses, press)
	}
	// A hidden screen's display has no authority file, and the library would log that on every start.
	xgb.Logger.SetOutput(io.Discard)
	window, err := keys.FindWindow(pid, windowWait)
	if err != nil {
		return err
	}
	defer window.Close()
	return window.Send(presses)
}
