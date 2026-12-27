// Package main checks the keys of the built game with key events sent to its window, and reports each check.
//
//	check-keys
//
// It starts the program snake beside itself, on the screen it is started on, and exits with 1 when a check fails.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/jezek/xgb"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
	"github.com/Knatte18/lym-test/snake/player/keys"
)

// windowWait is the longest wait for the game's window.
const windowWait = 30 * time.Second

// slowConfig leaves a third of a second between two steps, enough to send two keys and have them drawn on time.
const slowConfig = "width = 20\nheight = 20\nstart_speed = 3\ntop_speed = 3\nspeed_growth = 0\n"

// main runs every check and prints which passed.
func main() {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: check-keys")
		os.Exit(2)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "check-keys:", err)
		os.Exit(1)
	}
}

// run starts a game, runs every check in it and returns an error unless all passed.
func run() (err error) {
	own, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the game: %w", err)
	}
	directory, err := os.MkdirTemp("", "snake-keys-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(directory)) }()
	config := filepath.Join(directory, "config.toml")
	if err := os.WriteFile(config, []byte(slowConfig), 0o600); err != nil {
		return err
	}

	game, err := gameclient.Start(filepath.Join(filepath.Dir(own), "snake"), config, "")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, game.Close()) }()
	// A hidden screen's display has no authority file, and the library would log that on every start.
	xgb.Logger.SetOutput(io.Discard)
	window, err := keys.FindWindow(game.PID(), windowWait)
	if err != nil {
		return err
	}
	defer window.Close()

	checks := allChecks()
	failed := 0
	for _, check := range checks {
		if err := check.run(player{game: game, window: window}); err != nil {
			failed++
			fmt.Printf("FAILED  %s: %v\n", check.name, err)
			continue
		}
		fmt.Printf("passed  %s\n", check.name)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d key checks failed", failed, len(checks))
	}
	fmt.Printf("all %d key checks passed\n", len(checks))
	return nil
}
