// Package main is the Snake game in a window of its own.
//
//	snake [--error-window] [--config <path>] [--scores <path>] [--control <socket path>]
//
// With --error-window, a window shows every error that stops the start, and a failed save of the high scores on quitting.
// The exception is an error that the game's own window ends with, or fails to open with:
// it goes to standard error only, with a nonzero exit code.
// With --control, a program can read and steer the game over a Unix socket, and --scores must name a file of its own.
// SNAKE_START must be set, or no window opens.
// When SNAKE_FRAME names a file, the window saves its last frame there as a PNG picture after 5 seconds and ends.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Knatte18/lym-test/snake/game/config"
	"github.com/Knatte18/lym-test/snake/game/control"
	"github.com/Knatte18/lym-test/snake/game/pace"
	"github.com/Knatte18/lym-test/snake/game/rules"
	"github.com/Knatte18/lym-test/snake/game/scores"
)

// options are what the command line gives. A path is empty when its flag is not given.
type options struct {
	config, scores, control string
	errorWindow             bool
}

// main runs the game, and exits with 2 on wrong usage and with 1 on any other failure.
func main() {
	// Ebitengine v2.10.7 ends the game when a signal interrupts its opening of an input device.
	// The Go runtime sends itself this one at any time, and does without it when it is ignored.
	signal.Ignore(syscall.SIGURG)
	given, usageErr := parseArguments(os.Args[1:])
	if errors.Is(usageErr, flag.ErrHelp) {
		return
	}
	err := run(given, usageErr)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "snake:", err)
	if usageErr != nil {
		os.Exit(2)
	}
	os.Exit(1)
}

// parseArguments returns the options in arguments, and prints the usage when they are wrong or ask for it.
// With an error, the options hold the flags before the wrong one, and errorWindow wherever its flag stands on its own.
func parseArguments(arguments []string) (options, error) {
	var given options
	flags := flag.NewFlagSet("snake", flag.ContinueOnError)
	flags.BoolVar(&given.errorWindow, "error-window", false,
		"show an error that stops the start, or a failed save on quitting, in a window too")
	pathFlag(flags, &given.config, "config", "read the config from the file at `path` alone")
	pathFlag(flags, &given.scores, "scores", "keep the high scores in the file at `path`")
	pathFlag(flags, &given.control, "control",
		"let a program read and steer the game over a socket at `path`; needs --scores")
	// The flag set would print the error as well.
	flags.SetOutput(io.Discard)
	err := flags.Parse(arguments)
	if err == nil && flags.NArg() > 0 {
		err = fmt.Errorf("unknown argument %q", flags.Arg(0))
	}
	if err != nil {
		// Parsing stops at the wrong argument, and the error is to show in a window also when the flag stands after it.
		given.errorWindow = given.errorWindow ||
			slices.Contains(arguments, "--error-window") || slices.Contains(arguments, "-error-window")
		fmt.Fprintln(os.Stderr, "usage of snake:")
		flags.SetOutput(os.Stderr)
		flags.PrintDefaults()
	}
	return given, err
}

// pathFlag defines a flag that sets path and refuses an empty value.
func pathFlag(flags *flag.FlagSet, path *string, name, usage string) {
	flags.Func(name, usage, func(value string) error {
		if value == "" {
			return errors.New("the path is empty")
		}
		*path = value
		return nil
	})
}

// run opens the game's window and returns once it has closed and the high scores are saved.
// An error in the command line, given as usageErr, stops the start like any other.
func run(given options, usageErr error) error {
	if os.Getenv("SNAKE_START") == "" {
		return errors.Join(usageErr, errors.New("SNAKE_START is not set, so no window opens; "+
			"in snake/, start the game with `make run`, or on a hidden screen with `make hidden RUN=\"make run\"`"))
	}
	frame, err := lastFrameFromEnvironment()
	err = errors.Join(usageErr, err)
	var window *gameWindow
	if err == nil {
		window, err = newGameWindow(given, frame)
	}
	if err != nil {
		if given.errorWindow {
			err = errors.Join(err, showStartError(err, frame))
		}
		return err
	}
	if window.control != nil {
		defer window.control.Close()
	}

	screenWidth, screenHeight := screenSize()
	width, height := windowSize(window.settings, screenWidth, screenHeight)
	window.startNewGame()
	windowErr := openWindow(window, width, height)
	var pictureErr error
	if windowErr == nil {
		pictureErr = frame.checkSaved()
	}
	saveErr := window.quitFailure
	if saveErr == nil {
		saveErr = window.scores.SaveNew()
	}
	return errors.Join(windowErr, pictureErr, saveErr)
}

// newGameWindow returns the window of a game with its config and high scores read, and its socket open if it has one.
func newGameWindow(given options, frame *lastFrame) (*gameWindow, error) {
	program, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find the config and the high scores: %w", err)
	}
	directory := filepath.Dir(filepath.Dir(program))
	settings, err := loadSettings(given.config, directory)
	if err != nil {
		return nil, err
	}
	painter, err := newPainter()
	if err != nil {
		return nil, err
	}
	scoreFile, server, notice, err := openFiles(given, filepath.Join(directory, "scores.json"))
	if err != nil {
		return nil, err
	}
	// A window that fails to open shows nothing, and the next start finds no unreadable file to tell of.
	if notice != "" {
		fmt.Fprintln(os.Stderr, "snake:", notice)
	}
	return &gameWindow{
		settings:         settings,
		random:           rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		painter:          painter,
		lastFrame:        frame,
		scores:           scoreFile,
		signals:          endingSignals(),
		control:          server,
		openingNotice:    notice,
		showsQuitFailure: given.errorWindow,
	}, nil
}

// openFiles opens the score file and, for a game with a connection, the socket, whose server is nil otherwise.
// The notice tells the player what happened to an unreadable score file, and is empty when there is nothing to tell.
func openFiles(given options, standardScores string) (*scores.File, *control.Server, string, error) {
	if given.control == "" {
		file, notice, err := scores.Open(given.scores, standardScores)
		return file, nil, notice, err
	}
	file, err := scores.OpenApart(given.scores, standardScores)
	if err != nil {
		return nil, nil, "", fmt.Errorf("open the --scores file of a game with --control: %w", err)
	}
	server, err := control.Listen(given.control)
	return file, server, "", err
}

// screenSize returns the width and height of the screen a new window opens on, in device-independent pixels.
// Both are 0 when there is no screen.
func screenSize() (width, height int) {
	screen := ebiten.Monitor()
	if screen == nil {
		return 0, 0
	}
	return screen.Size()
}

// openWindow shows a window that game runs, and returns once it has closed.
// The game ends itself when the player closes the window. A process can open only one window.
func openWindow(game ebiten.Game, width, height int) error {
	ebiten.SetWindowTitle("Snake")
	ebiten.SetWindowIcon(windowIcons())
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowSizeLimits(minWindowWidth, minWindowHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetTPS(pace.UpdatesPerSecond)
	return ebiten.RunGameWithOptions(game, &ebiten.RunGameOptions{X11ClassName: "snake", X11InstanceName: "snake"})
}

// endingSignals returns a channel that gets the signals that end a window.
func endingSignals() <-chan os.Signal {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	return signals
}

// isToldToClose reports whether the player has closed the window or a signal has come since the last update.
func isToldToClose(signals <-chan os.Signal) bool {
	select {
	case <-signals:
		return true
	default:
		return ebiten.IsWindowBeingClosed()
	}
}

// loadSettings returns the settings of the file at path, or of the config files in directory when path is empty.
func loadSettings(path, directory string) (rules.Settings, error) {
	if path != "" {
		return config.LoadFile(path)
	}
	return config.LoadDirectory(directory)
}
