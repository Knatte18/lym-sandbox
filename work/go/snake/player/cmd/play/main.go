// Package main plays whole games of the built Snake in its real window, checks each against rules of its own and reports.
//
//	play [-games 20] [-config <path>] [-scores <path>] [-frame <moment>=<path>]...
//
// It starts the program snake beside itself, on the screen it is started on.
// It exits with 1 on a crash, a fault, a lost connection, a game that stops moving or a window that draws too few frames.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
)

// The moments at which a picture of the window can be saved.
const (
	atStart = "start"
	atStep  = "step"
	atPause = "pause"
	atDeath = "death"
)

var moments = []string{atStart, atStep, atPause, atDeath}

// options are what the command line gives.
type options struct {
	games int
	// config is the path of the only config file the game reads.
	config string
	// scores is the path of the score file, and is empty for a temporary one.
	scores string
	// pictures holds the path of the picture to save at each moment that has one.
	pictures map[string]string
}

// main plays the games and prints the report. It exits with 2 on wrong usage and with 1 on any other failure.
func main() {
	given, err := parseArguments(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if err := run(ctx, given); err != nil {
		fmt.Fprintln(os.Stderr, "play:", err)
		os.Exit(1)
	}
}

// parseArguments returns the options in arguments, and prints what is wrong with them on an error.
func parseArguments(arguments []string) (options, error) {
	given := options{pictures: map[string]string{}}
	flags := flag.NewFlagSet("play", flag.ContinueOnError)
	flags.IntVar(&given.games, "games", 20, "play this many games")
	flags.StringVar(&given.config, "config", "", "read the config from this file alone (default snake/config.toml)")
	flags.StringVar(&given.scores, "scores", "", "keep the high scores in this file (default a temporary one)")
	flags.Func("frame", "save a picture as `moment=path`, where the moment is start, step, pause or death; may be repeated",
		func(value string) error {
			moment, path, _ := strings.Cut(value, "=")
			if !slices.Contains(moments, moment) || path == "" {
				return fmt.Errorf("use <moment>=<path>, with one of the moments %s", strings.Join(moments, ", "))
			}
			if _, isGiven := given.pictures[moment]; isGiven {
				return errors.New("the moment is given twice")
			}
			if _, err := os.Lstat(path); err == nil {
				return errors.New("the file exists")
			}
			given.pictures[moment] = path
			return nil
		})
	if err := flags.Parse(arguments); err != nil {
		return options{}, err
	}
	if flags.NArg() > 0 || given.games < 1 {
		fmt.Fprintln(os.Stderr, "play: give flags only, and at least 1 game")
		flags.Usage()
		return options{}, errors.New("wrong usage")
	}
	return given, nil
}

// run plays the games given asks for, prints the report and returns an error unless all of it is as it should be.
func run(ctx context.Context, given options) (err error) {
	own, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the game: %w", err)
	}
	programs := filepath.Dir(own)
	if given.config == "" {
		given.config = filepath.Join(filepath.Dir(programs), "config.toml")
	}
	game, err := gameclient.Start(filepath.Join(programs, "snake"), given.config, given.scores)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, game.Close()) }()

	p := &player{ctx: ctx, game: game, pictures: given.pictures}
	playErr := p.playGames(given.games)
	p.report.print(given.games, p.timing)
	return errors.Join(playErr, p.report.check(p.timing))
}
