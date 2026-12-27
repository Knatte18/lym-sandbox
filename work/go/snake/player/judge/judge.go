// Package judge checks what a running game reports against rules of Snake of its own.
//
// First and Pair check the states, and Timing checks the time the steps take.
// Each fault is one line of text that says what the game did and what the rules want.
package judge

import (
	"fmt"
	"math"
	"slices"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
)

const (
	startLength = 3
	maxTurns    = 2
)

// opposites holds each direction with the one straight back from it.
var opposites = map[string]string{"up": "down", "down": "up", "left": "right", "right": "left"}

// First returns the faults of the first state a game sends.
func First(state gameclient.State) []string {
	if faults := checkCells(state); len(faults) > 0 {
		return faults
	}
	faults := checkValues(state)
	if state.Status == "waiting" {
		faults = append(faults, checkFresh(state)...)
	}
	return faults
}

// Sent is what the player has sent and the game had not yet acted on before a state came.
type Sent struct {
	Pause bool
}

// Pair returns the faults of after, the state a game sends next after before, when the player has sent what sent holds.
func Pair(before, after gameclient.State, sent Sent) []string {
	if faults := checkCells(after); len(faults) > 0 {
		return faults
	}
	faults := checkValues(after)
	if before.Config != after.Config {
		faults = append(faults, fmt.Sprintf("the config changed from %v to %v", before.Config, after.Config))
	}
	// The faults of such a state were returned when it came, and nothing can be compared with it.
	if len(checkCells(before)) > 0 {
		return faults
	}
	switch {
	case after.Status == "waiting":
		faults = append(faults, checkFresh(after)...)
		if after.HighScore != before.HighScore {
			faults = append(faults, fmt.Sprintf("the high score went from %d to %d with a new game",
				before.HighScore, after.HighScore))
		}
	case after.Step == before.Step:
		faults = append(faults, checkSameStep(before, after, sent)...)
	case after.Step == before.Step+1:
		faults = append(faults, checkStep(before, after)...)
	default:
		faults = append(faults, fmt.Sprintf("the step number went from %d to %d", before.Step, after.Step))
	}
	return faults
}

// CanBePlayedOn reports whether a state has a snake that lies on its board, so that a next step can be chosen on it.
func CanBePlayedOn(state gameclient.State) bool {
	isOff := func(cell gameclient.Cell) bool { return !isOnBoard(state, cell) }
	return len(state.Snake) > 0 && !slices.ContainsFunc(state.Snake, isOff)
}

// checkCells returns the faults of the board's size, of what its cells hold and of where the snake lies.
func checkCells(state gameclient.State) []string {
	width, height := state.Config.Width, state.Config.Height
	if len(state.Board) != height || slices.ContainsFunc(state.Board, func(row []string) bool { return len(row) != width }) {
		return []string{fmt.Sprintf("the board is not %d cells wide and %d high", width, height)}
	}
	if len(state.Snake) < startLength {
		return []string{fmt.Sprintf("the snake has %d cells", len(state.Snake))}
	}
	want := map[gameclient.Cell]string{}
	for i, cell := range state.Snake {
		if !isOnBoard(state, cell) {
			return []string{fmt.Sprintf("the snake's cell %v is off the board", cell)}
		}
		if _, isTaken := want[cell]; isTaken {
			return []string{fmt.Sprintf("the snake covers %v twice", cell)}
		}
		if i > 0 && !isBeside(state.Snake[i-1], cell) {
			return []string{fmt.Sprintf("the snake is broken between %v and %v", state.Snake[i-1], cell)}
		}
		want[cell] = "body"
	}
	want[state.Snake[0]] = "head"

	var faults []string
	food := 0
	for y, row := range state.Board {
		for x, got := range row {
			cell := gameclient.Cell{X: x, Y: y}
			if got == "food" && want[cell] == "" {
				food++
				continue
			}
			if wanted := want[cell]; got != wanted && !(got == "empty" && wanted == "") {
				faults = append(faults, fmt.Sprintf("the board has %q at %v, and the snake's cells say otherwise", got, cell))
			}
		}
	}
	wantFood := 1
	if len(state.Snake) == width*height {
		wantFood = 0
	}
	if food != wantFood {
		faults = append(faults, fmt.Sprintf("the board has %d pieces of food; want %d", food, wantFood))
	}
	return faults
}

// checkValues returns the faults of the values that a state must have whatever came before it.
func checkValues(state gameclient.State) []string {
	var faults []string
	if want := len(state.Snake) - startLength; state.Score != want {
		faults = append(faults, fmt.Sprintf("the score is %d with a snake of %d cells; want %d",
			state.Score, len(state.Snake), want))
	}
	want := min(state.Config.TopSpeed, state.Config.StartSpeed+state.Config.SpeedGrowth*float64(state.Score))
	if math.Abs(state.Speed-want) > 1e-9*want {
		faults = append(faults, fmt.Sprintf("the speed is %v at score %d; want %v", state.Speed, state.Score, want))
	}
	if state.HighScore < state.Score {
		faults = append(faults, fmt.Sprintf("the high score is %d at score %d", state.HighScore, state.Score))
	}
	if isFull := len(state.Snake) == state.Config.Width*state.Config.Height; isFull != (state.Status == "won") {
		faults = append(faults, fmt.Sprintf("the game is %s with a snake of %d cells", state.Status, len(state.Snake)))
	}
	if isOver := state.Status == "over"; isOver != (state.Death != "") {
		faults = append(faults, fmt.Sprintf("the game is %s with the cause of death %q", state.Status, state.Death))
	}
	if !slices.Contains([]string{"waiting", "running", "paused", "over", "won"}, state.Status) {
		faults = append(faults, fmt.Sprintf("the status is %q", state.Status))
	}
	return append(faults, checkTurns(state)...)
}

// checkTurns returns the faults of the direction and of the turns that wait.
func checkTurns(state gameclient.State) []string {
	if _, isDirection := opposites[state.Direction]; !isDirection {
		return []string{fmt.Sprintf("the direction is %q", state.Direction)}
	}
	if len(state.Turns) > maxTurns {
		return []string{fmt.Sprintf("the turns %v wait; at most %d may", state.Turns, maxTurns)}
	}
	if len(state.Turns) > 0 && state.Status != "running" && state.Status != "paused" {
		return []string{fmt.Sprintf("the turns %v wait in a game that is %s", state.Turns, state.Status)}
	}
	last := state.Direction
	for _, turn := range state.Turns {
		if _, isDirection := opposites[turn]; !isDirection || turn == last || turn == opposites[last] {
			return []string{fmt.Sprintf("the turn %q waits after the direction %q", turn, last)}
		}
		last = turn
	}
	return nil
}

// checkFresh returns the faults of a game that waits for its first turn.
func checkFresh(state gameclient.State) []string {
	var faults []string
	if state.Step != 0 || state.Score != 0 {
		faults = append(faults, fmt.Sprintf("a new game is at step %d with score %d", state.Step, state.Score))
	}
	head := state.Snake[0]
	for i, cell := range state.Snake {
		if want := (gameclient.Cell{X: head.X - i, Y: head.Y}); cell != want || state.Direction != "right" {
			faults = append(faults, fmt.Sprintf("a new game's snake looks %s and lies at %v; want it straight to the right",
				state.Direction, state.Snake))
			break
		}
	}
	return faults
}

// checkSameStep returns the faults of after when the snake has not moved since before.
func checkSameStep(before, after gameclient.State, sent Sent) []string {
	var faults []string
	change := [2]string{before.Status, after.Status}
	allowed := [][2]string{{"waiting", "running"}, {"running", "paused"}, {"paused", "running"}}
	if before.Status != after.Status && !slices.Contains(allowed, change) {
		faults = append(faults, fmt.Sprintf("the game went from %s to %s without a step", before.Status, after.Status))
	} else if before.Status != "paused" && after.Status == "paused" && !sent.Pause {
		faults = append(faults, "the game paused without being asked to")
	}
	if !slices.Equal(before.Snake, after.Snake) || before.Direction != after.Direction || before.Death != after.Death {
		faults = append(faults, fmt.Sprintf("the snake went from %v to %v without a step", before.Snake, after.Snake))
	}
	if after.HighScore != before.HighScore {
		faults = append(faults, fmt.Sprintf("the high score went from %d to %d without a step",
			before.HighScore, after.HighScore))
	}
	return append(append(faults, checkFoodStays(before, after)...), checkQueue(before.Turns, after.Turns)...)
}

// checkStep returns the faults of after when the snake has taken one step since before.
func checkStep(before, after gameclient.State) []string {
	if before.Status != "running" {
		return []string{fmt.Sprintf("the snake took a step in a game that was %s", before.Status)}
	}
	var faults []string
	turns := before.Turns
	if len(turns) > 0 {
		if after.Direction != turns[0] {
			faults = append(faults, fmt.Sprintf("the step went %s; want the waiting turn %s", after.Direction, turns[0]))
		}
		turns = turns[1:]
	} else if after.Direction == opposites[before.Direction] {
		faults = append(faults, fmt.Sprintf("the snake turned straight back from %s", before.Direction))
	}
	if want := max(before.HighScore, after.Score); after.HighScore != want {
		faults = append(faults, fmt.Sprintf("the high score is %d; want %d", after.HighScore, want))
	}

	head := before.Snake[0].Beside(after.Direction)
	death := ""
	if !isOnBoard(before, head) {
		death = "wall"
	} else if slices.Contains(before.Snake[:len(before.Snake)-1], head) {
		// The last cell is free, since the tail leaves it in the same step.
		death = "body"
	}
	if after.Death != death {
		return append(faults, fmt.Sprintf("a step %s from %v gave the cause of death %q; want %q",
			after.Direction, before.Snake[0], after.Death, death))
	}
	if death != "" {
		if !slices.Equal(after.Snake, before.Snake) {
			faults = append(faults, fmt.Sprintf("the dead snake lies at %v; want %v", after.Snake, before.Snake))
		}
		return append(faults, checkFoodStays(before, after)...)
	}

	switch after.Status {
	case "running":
		faults = append(faults, checkQueue(turns, after.Turns)...)
	case "won":
	default:
		faults = append(faults, fmt.Sprintf("the game is %s right after a step", after.Status))
	}
	food, _ := before.Food()
	want := append([]gameclient.Cell{head}, before.Snake...)
	if head != food {
		want = want[:len(want)-1]
		faults = append(faults, checkFoodStays(before, after)...)
	}
	if !slices.Equal(after.Snake, want) {
		faults = append(faults, fmt.Sprintf("a step %s took the snake from %v to %v; want %v",
			after.Direction, before.Snake, after.Snake, want))
	}
	return faults
}

// checkFoodStays returns a fault when the food has moved between two states.
func checkFoodStays(before, after gameclient.State) []string {
	from, _ := before.Food()
	to, _ := after.Food()
	if from == to {
		return nil
	}
	return []string{fmt.Sprintf("the food went from %v to %v without being eaten", from, to)}
}

// checkQueue returns a fault unless the turns that waited still do, with new ones only after them.
func checkQueue(before, after []string) []string {
	if len(after) >= len(before) && slices.Equal(after[:len(before)], before) {
		return nil
	}
	return []string{fmt.Sprintf("the turns %v wait; want %v first", after, before)}
}

// isOnBoard reports whether cell is one of the board's.
func isOnBoard(state gameclient.State, cell gameclient.Cell) bool {
	return cell.X >= 0 && cell.X < state.Config.Width && cell.Y >= 0 && cell.Y < state.Config.Height
}

// isBeside reports whether two cells share a side.
func isBeside(a, b gameclient.Cell) bool {
	x, y := a.X-b.X, a.Y-b.Y
	return x*x+y*y == 1
}
