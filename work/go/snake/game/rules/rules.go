// Package rules holds the rules of Snake: the state of a game, and what a turn, a step, a pause and a resume make of it.
//
// It draws nothing, reads no clock and does no I/O, and it takes its randomness from the caller.
package rules

import "slices"

const (
	startLength = 3
	// maxTurns is how many turns wait at most for the steps that take them.
	maxTurns = 2
)

// Direction is one of the four ways a snake moves.
type Direction int

// The directions. Up is towards row 0 and Left towards column 0.
const (
	Up Direction = iota
	Down
	Left
	Right
)

// opposite returns the direction straight back from d.
func (d Direction) opposite() Direction {
	return [...]Direction{Up: Down, Down: Up, Left: Right, Right: Left}[d]
}

// Status is what a game is doing.
type Status int

const (
	// Waiting means the game starts on the first turn.
	Waiting Status = iota
	Running
	Paused
	// Over means the snake hit a wall or itself.
	Over
	// Won means the snake fills the board.
	Won
)

// Death is what ended a lost game.
type Death int

// The causes of death. NoDeath stands for a game that is not lost.
const (
	NoDeath Death = iota
	HitWall
	HitBody
)

// Cell is one cell of the board, counted from 0 at the top left.
type Cell struct {
	X, Y int
}

// next returns the cell beside c in direction d.
func (c Cell) next(d Direction) Cell {
	switch d {
	case Up:
		c.Y--
	case Down:
		c.Y++
	case Left:
		c.X--
	case Right:
		c.X++
	}
	return c
}

// Settings are the board size in cells and the speeds in steps per second.
type Settings struct {
	Width, Height        int
	StartSpeed, TopSpeed float64
	// SpeedGrowth is added to the speed for each piece of food, up to TopSpeed.
	SpeedGrowth float64
}

// speedAfter returns the speed once score pieces of food are eaten.
func (s Settings) speedAfter(score int) float64 {
	return min(s.TopSpeed, s.StartSpeed+s.SpeedGrowth*float64(score))
}

// Random gives random numbers.
type Random interface {
	// IntN returns a random number from 0 up to, but not including, n.
	IntN(n int) int
}

// State is one moment of a game. No method changes the state it is called on.
type State struct {
	Settings Settings
	Status   Status
	Death    Death
	// Steps counts the steps taken, the one that ended the game included.
	Steps int
	// Snake holds the snake's cells from the head to the tail.
	Snake     []Cell
	Direction Direction
	// Turns are the turns made but not yet taken, the next one first.
	Turns []Direction
	// Food is the cell of the food, and means nothing once the game is won.
	Food  Cell
	Score int
	// Speed is the speed of the next step, in steps per second.
	Speed float64
}

// NewGame returns a game that waits for its first turn, on a board of at least 5 by 5 cells.
func NewGame(settings Settings, random Random) State {
	state := State{Settings: settings, Direction: Right, Speed: settings.speedAfter(0)}
	head := Cell{X: settings.Width/2 + 1, Y: settings.Height / 2}
	for i := range startLength {
		state.Snake = append(state.Snake, Cell{X: head.X - i, Y: head.Y})
	}
	state.Food = state.randomEmptyCell(random)
	return state
}

// Turn returns the state with a turn to d added, which also starts a waiting game.
// The turn is ignored when it leads straight back, when a running game already goes that way or has no room for it,
// and when the game is paused or has ended.
func (s State) Turn(d Direction) State {
	last := s.Direction
	if len(s.Turns) > 0 {
		last = s.Turns[len(s.Turns)-1]
	}
	if d == last.opposite() {
		return s
	}
	switch s.Status {
	case Waiting:
		s.Status = Running
	case Running:
	default:
		return s
	}
	if d != last && len(s.Turns) < maxTurns {
		s.Turns = append(slices.Clone(s.Turns), d)
	}
	return s
}

// Pause returns a running game paused, and any other state as it is.
func (s State) Pause() State {
	if s.Status == Running {
		s.Status = Paused
	}
	return s
}

// Resume returns a paused game running, and any other state as it is.
func (s State) Resume() State {
	if s.Status == Paused {
		s.Status = Running
	}
	return s
}

// Step returns a running game with its snake moved one cell, and any other state as it is.
// A snake that hits something stays where it was.
func (s State) Step(random Random) State {
	if s.Status != Running {
		return s
	}
	s.Steps++
	if len(s.Turns) > 0 {
		s.Direction, s.Turns = s.Turns[0], s.Turns[1:]
	}
	head := s.Snake[0].next(s.Direction)
	withoutTail := s.Snake[:len(s.Snake)-1]
	if !s.onBoard(head) {
		s.Death = HitWall
	} else if slices.Contains(withoutTail, head) {
		s.Death = HitBody
	}
	if s.Death != NoDeath {
		s.Status = Over
		s.Turns = nil
		return s
	}
	if head != s.Food {
		s.Snake = append([]Cell{head}, withoutTail...)
		return s
	}
	s.Snake = append([]Cell{head}, s.Snake...)
	s.Score++
	s.Speed = s.Settings.speedAfter(s.Score)
	if len(s.Snake) == s.Settings.Width*s.Settings.Height {
		s.Status = Won
		s.Turns = nil
		return s
	}
	s.Food = s.randomEmptyCell(random)
	return s
}

// onBoard reports whether c is a cell of the board.
func (s State) onBoard(c Cell) bool {
	return c.X >= 0 && c.X < s.Settings.Width && c.Y >= 0 && c.Y < s.Settings.Height
}

// randomEmptyCell returns a cell the snake does not cover, on a board that has one.
func (s State) randomEmptyCell(random Random) Cell {
	covered := make([]bool, s.Settings.Width*s.Settings.Height)
	for _, c := range s.Snake {
		covered[c.Y*s.Settings.Width+c.X] = true
	}
	var empty []Cell
	for i, isCovered := range covered {
		if !isCovered {
			empty = append(empty, Cell{X: i % s.Settings.Width, Y: i / s.Settings.Width})
		}
	}
	return empty[random.IntN(len(empty))]
}
