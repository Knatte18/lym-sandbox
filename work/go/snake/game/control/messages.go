// messages.go holds the JSON messages: the commands a client sends, and the states and errors it gets.

package control

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

// Action is what a command asks of the game.
type Action int

// The actions. Connected comes from no message: it is the first of each client, which waits for the state.
const (
	Connected Action = iota
	Turn
	Pause
	Resume
	NewGame
	Quit
	// Frame asks for the last drawn frame as a picture.
	Frame
)

// Command is one thing for the game to do.
type Command struct {
	Action Action
	// Direction is where a Turn goes, and means nothing for other actions.
	Direction rules.Direction
	// client is the one a Connected is about.
	client *client
}

// Snapshot is a game at one moment, as a client gets to see it.
type Snapshot struct {
	Game      rules.State
	HighScore int
	// FramesPerSecond is the number of frames drawn in the last whole second.
	FramesPerSecond int
}

var directionNames = map[rules.Direction]string{
	rules.Up: "up", rules.Down: "down", rules.Left: "left", rules.Right: "right",
}

var statusNames = map[rules.Status]string{
	rules.Waiting: "waiting", rules.Running: "running", rules.Paused: "paused", rules.Over: "over", rules.Won: "won",
}

var deathNames = map[rules.Death]string{rules.HitWall: "wall", rules.HitBody: "body"}

// errorMessage answers a message that cannot be read, or a frame request whose picture could not be made.
type errorMessage struct {
	Type  string `json:"type"`
	Error string `json:"error"`
}

// frameMessage holds a drawn frame as a PNG picture, which JSON gives in base64.
type frameMessage struct {
	Type string `json:"type"`
	PNG  []byte `json:"png"`
}

// stateMessage is a Snapshot as it is sent.
type stateMessage struct {
	Type   string `json:"type"`
	Step   int    `json:"step"`
	Status string `json:"status"`
	// Death is left out unless the game is over.
	Death string `json:"death,omitempty"`
	// Board holds the rows from the top, each with its cells from the left.
	Board           [][]string    `json:"board"`
	Snake           []cellMessage `json:"snake"`
	Direction       string        `json:"direction"`
	Turns           []string      `json:"turns"`
	Config          configMessage `json:"config"`
	Speed           float64       `json:"speed"`
	Score           int           `json:"score"`
	HighScore       int           `json:"high_score"`
	FramesPerSecond int           `json:"frames_per_second"`
}

// cellMessage is a cell of the board, counted from 0 at the top left.
type cellMessage struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// configMessage is the config values in use.
type configMessage struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	StartSpeed  float64 `json:"start_speed"`
	TopSpeed    float64 `json:"top_speed"`
	SpeedGrowth float64 `json:"speed_growth"`
}

// newStateMessage returns snapshot as the message to send.
func newStateMessage(snapshot Snapshot) stateMessage {
	game := snapshot.Game
	message := stateMessage{
		Type:      "state",
		Step:      game.Steps,
		Status:    statusNames[game.Status],
		Death:     deathNames[game.Death],
		Board:     boardOf(game),
		Direction: directionNames[game.Direction],
		Turns:     []string{},
		Config: configMessage{
			Width: game.Settings.Width, Height: game.Settings.Height,
			StartSpeed: game.Settings.StartSpeed, TopSpeed: game.Settings.TopSpeed, SpeedGrowth: game.Settings.SpeedGrowth,
		},
		Speed:           game.Speed,
		Score:           game.Score,
		HighScore:       snapshot.HighScore,
		FramesPerSecond: snapshot.FramesPerSecond,
	}
	for _, cell := range game.Snake {
		message.Snake = append(message.Snake, cellMessage{X: cell.X, Y: cell.Y})
	}
	for _, turn := range game.Turns {
		message.Turns = append(message.Turns, directionNames[turn])
	}
	return message
}

// boardOf returns what each cell of the board holds, row by row from the top.
func boardOf(game rules.State) [][]string {
	board := make([][]string, game.Settings.Height)
	for y := range board {
		board[y] = make([]string, game.Settings.Width)
		for x := range board[y] {
			board[y][x] = "empty"
		}
	}
	// The food comes first, since a won game's food lies under the snake.
	board[game.Food.Y][game.Food.X] = "food"
	for _, cell := range game.Snake {
		board[cell.Y][cell.X] = "body"
	}
	board[game.Snake[0].Y][game.Snake[0].X] = "head"
	return board
}

// parseCommand returns the command in one message of a client.
func parseCommand(line []byte) (Command, error) {
	var message struct {
		Type      string `json:"type"`
		Direction string `json:"direction"`
	}
	err := json.Unmarshal(line, &message)
	var shapeErr *json.UnmarshalTypeError
	if errors.As(err, &shapeErr) {
		// The text of this error names a Go type, which tells the client nothing.
		return Command{}, errors.New("the message is not a JSON object of a known form")
	}
	if err != nil {
		return Command{}, fmt.Errorf("the message is not a JSON object of a known form: %w", err)
	}
	switch message.Type {
	case "turn":
		for direction, name := range directionNames {
			if name == message.Direction {
				return Command{Action: Turn, Direction: direction}, nil
			}
		}
		return Command{}, fmt.Errorf("unknown direction %q; use up, down, left or right", message.Direction)
	case "pause":
		return Command{Action: Pause}, nil
	case "resume":
		return Command{Action: Resume}, nil
	case "new_game":
		return Command{Action: NewGame}, nil
	case "quit":
		return Command{Action: Quit}, nil
	case "frame":
		return Command{Action: Frame}, nil
	default:
		return Command{}, fmt.Errorf("unknown type %q; use turn, pause, resume, new_game, frame or quit", message.Type)
	}
}
