// Package gameclient starts the built game in its real window, and reads and steers it over the game's connection.
package gameclient

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

const (
	startTimeout = 30 * time.Second
	dialInterval = 20 * time.Millisecond
	// quitTimeout is how long a game told to quit may run before it is killed.
	quitTimeout = 5 * time.Second
)

// ErrBadMessage means that a message of the game, or its answer to one, cannot be used, while the connection holds.
var ErrBadMessage = errors.New("bad message")

// Game is a running game and the connection to it.
type Game struct {
	process *exec.Cmd
	// ended is closed once the game has ended, and exitErr is set before that.
	ended   chan struct{}
	exitErr error
	conn    net.Conn
	lines   *bufio.Reader
	// frameSavers take the pictures that are still to come, in the order they were asked for.
	frameSavers []func(png []byte) error
	// directory holds the socket, and the score file when the caller names none.
	directory string
}

// State is one state the game has sent. The game's README says what each field means.
type State struct {
	Step            int        `json:"step"`
	Status          string     `json:"status"`
	Death           string     `json:"death"`
	Board           [][]string `json:"board"`
	Snake           []Cell     `json:"snake"`
	Direction       string     `json:"direction"`
	Turns           []string   `json:"turns"`
	Config          Config     `json:"config"`
	Speed           float64    `json:"speed"`
	Score           int        `json:"score"`
	HighScore       int        `json:"high_score"`
	FramesPerSecond int        `json:"frames_per_second"`
}

// Food returns the first cell of the board that holds food, and false when none does.
func (s State) Food() (Cell, bool) {
	for y, row := range s.Board {
		if x := slices.Index(row, "food"); x >= 0 {
			return Cell{X: x, Y: y}, true
		}
	}
	return Cell{}, false
}

// Cell is one cell of the board, counted from 0 at the top left.
type Cell struct {
	X, Y int
}

// Beside returns the cell next to c in direction, which is up, down, left or right.
func (c Cell) Beside(direction string) Cell {
	switch direction {
	case "up":
		c.Y--
	case "down":
		c.Y++
	case "left":
		c.X--
	case "right":
		c.X++
	}
	return c
}

// Config is the config values a game uses.
type Config struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	StartSpeed  float64 `json:"start_speed"`
	TopSpeed    float64 `json:"top_speed"`
	SpeedGrowth float64 `json:"speed_growth"`
}

// command is one message to the game.
type command struct {
	Type      string `json:"type"`
	Direction string `json:"direction,omitempty"`
}

// Start starts the game program with the config file at configPath and the score file at scorePath, and connects to it.
// With an empty scorePath the game gets a temporary score file.
// The caller ends the game and removes its temporary files with Close.
func Start(program, configPath, scorePath string) (*Game, error) {
	directory, err := os.MkdirTemp("", "snake-game-")
	if err != nil {
		return nil, fmt.Errorf("start the game: %w", err)
	}
	if scorePath == "" {
		scorePath = filepath.Join(directory, "scores.json")
	}
	socket := filepath.Join(directory, "socket")
	process := exec.Command(program, "--config", configPath, "--control", socket, "--scores", scorePath)
	// A game that saves its last frame would end by itself after some seconds.
	process.Env = append(os.Environ(), "SNAKE_FRAME=")
	process.Stdout, process.Stderr = os.Stdout, os.Stderr
	if err := process.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start the game: %w", err), os.RemoveAll(directory))
	}
	g := &Game{process: process, ended: make(chan struct{}), directory: directory}
	go func() {
		g.exitErr = process.Wait()
		close(g.ended)
	}()
	if err := g.connect(socket); err != nil {
		return nil, errors.Join(err, g.Close())
	}
	return g, nil
}

// connect waits for the game to open its socket and connects to it.
func (g *Game) connect(socket string) error {
	for deadline := time.Now().Add(startTimeout); ; {
		conn, err := net.Dial("unix", socket)
		if err == nil {
			g.conn, g.lines = conn, bufio.NewReader(conn)
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("connect to the game: %w", err)
		}
		select {
		case <-g.ended:
			return fmt.Errorf("the game ended at its start: %v", g.process.ProcessState)
		case <-time.After(dialInterval):
		}
	}
}

// PID returns the process id of the game.
func (g *Game) PID() int {
	return g.process.Process.Pid
}

// Next returns the next state the game sends, and waits at most timeout for it.
// A picture that comes before that state goes to the function that RequestFrame got for it.
// The caller reads often enough, since the game ends the connection of a slow reader.
func (g *Game) Next(timeout time.Duration) (State, error) {
	if err := g.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return State{}, fmt.Errorf("read the game's state: %w", err)
	}
	for {
		line, err := g.lines.ReadBytes('\n')
		if err != nil {
			return State{}, fmt.Errorf("read the game's state: %w", err)
		}
		var message struct {
			Type  string `json:"type"`
			Error string `json:"error"`
			PNG   []byte `json:"png"`
			State
		}
		if err := json.Unmarshal(line, &message); err != nil {
			return State{}, fmt.Errorf("read the game's state: %w: %w", ErrBadMessage, err)
		}
		switch message.Type {
		case "state":
			return message.State, nil
		case "frame":
			if len(g.frameSavers) == 0 {
				return State{}, fmt.Errorf("%w: the game sent a picture that was not asked for", ErrBadMessage)
			}
			save := g.frameSavers[0]
			g.frameSavers = g.frameSavers[1:]
			if err := save(message.PNG); err != nil {
				return State{}, err
			}
		case "error":
			return State{}, fmt.Errorf("%w: the game refused a message: %s", ErrBadMessage, message.Error)
		default:
			return State{}, fmt.Errorf("%w: the game sent a message of unknown type %q", ErrBadMessage, message.Type)
		}
	}
}

// RequestFrame asks for the last frame the game has drawn.
// A later call of Next hands it to save as a PNG picture, and returns the error of save.
func (g *Game) RequestFrame(save func(png []byte) error) error {
	g.frameSavers = append(g.frameSavers, save)
	return g.send(command{Type: "frame"})
}

// Turn turns the snake up, down, left or right.
func (g *Game) Turn(direction string) error {
	return g.send(command{Type: "turn", Direction: direction})
}

// Pause pauses a running game.
func (g *Game) Pause() error {
	return g.send(command{Type: "pause"})
}

// Resume lets a paused game go on.
func (g *Game) Resume() error {
	return g.send(command{Type: "resume"})
}

// NewGame starts a new game.
func (g *Game) NewGame() error {
	return g.send(command{Type: "new_game"})
}

// Quit tells the game to quit, without waiting for it to end.
func (g *Game) Quit() error {
	return g.send(command{Type: "quit"})
}

// WaitForEnd waits at most timeout for the game to end by itself, and returns nil when it ended with exit code 0.
func (g *Game) WaitForEnd(timeout time.Duration) error {
	select {
	case <-g.ended:
		if g.exitErr != nil {
			return fmt.Errorf("the game failed: %w", g.exitErr)
		}
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("the game still runs after %v", timeout)
	}
}

// Close ends the game when it still runs, by force when it does not quit, and removes its temporary files.
func (g *Game) Close() error {
	if g.conn != nil {
		if g.Quit() == nil {
			_ = g.WaitForEnd(quitTimeout)
		}
		g.conn.Close()
	}
	// A game that has ended already is no error.
	_ = g.process.Process.Kill()
	<-g.ended
	return os.RemoveAll(g.directory)
}

// send writes one message to the game.
func (g *Game) send(message command) error {
	if err := json.NewEncoder(g.conn).Encode(message); err != nil {
		return fmt.Errorf("send the game a %s message: %w", message.Type, err)
	}
	return nil
}
