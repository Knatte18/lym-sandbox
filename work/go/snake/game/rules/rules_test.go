// rules_test.go tests the rules by playing short scripts of turns, steps and pauses from a given state.

package rules_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

// firstCell is a rules.Random that always picks the first empty cell, row by row from the top left.
type firstCell struct{}

// IntN implements rules.Random.
func (firstCell) IntN(int) int { return 0 }

// play returns the state after script, in which U, D, L and R are turns, "." is a step, P pauses and C resumes.
func play(state rules.State, script string) rules.State {
	turns := map[rune]rules.Direction{'U': rules.Up, 'D': rules.Down, 'L': rules.Left, 'R': rules.Right}
	for _, action := range script {
		switch action {
		case '.':
			state = state.Step(firstCell{})
		case 'P':
			state = state.Pause()
		case 'C':
			state = state.Resume()
		default:
			state = state.Turn(turns[action])
		}
	}
	return state
}

func TestTurnsAndStepsFollowTheClassicRules(t *testing.T) {
	t.Parallel()
	wide := rules.Settings{Width: 7, Height: 5, StartSpeed: 8, TopSpeed: 8.3, SpeedGrowth: 0.2}
	small := rules.Settings{Width: 5, Height: 5, StartSpeed: 8, TopSpeed: 8.3, SpeedGrowth: 0.2}
	// A new game on the wide board: the snake lies on (4,2), (3,2), (2,2) and the food on (0,0).
	fresh := rules.NewGame(wide, firstCell{})
	beforeFood := fresh
	beforeFood.Food = rules.Cell{X: 5, Y: 2}
	square := rules.State{
		Settings: small, Status: rules.Running, Direction: rules.Up, Speed: 8, Food: rules.Cell{X: 4, Y: 4},
		Snake: []rules.Cell{{X: 1, Y: 1}, {X: 1, Y: 2}, {X: 2, Y: 2}, {X: 2, Y: 1}},
	}
	longer := square
	longer.Snake = append(slices.Clone(square.Snake), rules.Cell{X: 3, Y: 1})
	almostFull := rules.State{
		Settings: small, Status: rules.Running, Direction: rules.Left, Score: 21, Speed: 8.3,
		Snake: everyCellButTheFirst(small),
	}

	tests := []struct {
		name   string
		from   rules.State
		script string
		status rules.Status
		death  rules.Death
		steps  int
		snake  []rules.Cell
		turns  []rules.Direction
		food   rules.Cell
		score  int
		speed  float64
	}{
		{name: "No step before the first key", from: fresh, script: "..",
			status: rules.Waiting, snake: []rules.Cell{{4, 2}, {3, 2}, {2, 2}}, speed: 8},
		{name: "Straight back does not start", from: fresh, script: "L.",
			status: rules.Waiting, snake: []rules.Cell{{4, 2}, {3, 2}, {2, 2}}, speed: 8},
		{name: "Own direction starts", from: fresh, script: "R.", steps: 1,
			status: rules.Running, snake: []rules.Cell{{5, 2}, {4, 2}, {3, 2}}, speed: 8},
		{name: "Two queued turns take a step each", from: fresh, script: "UL..", steps: 2,
			status: rules.Running, snake: []rules.Cell{{3, 1}, {4, 1}, {4, 2}}, speed: 8},
		{name: "Third, same and opposite turns are ignored", from: fresh, script: "UDURLU",
			status: rules.Running, snake: []rules.Cell{{4, 2}, {3, 2}, {2, 2}},
			turns: []rules.Direction{rules.Up, rules.Right}, speed: 8},
		{name: "Paused game takes no turn or step", from: fresh, script: "R.PU.", steps: 1,
			status: rules.Paused, snake: []rules.Cell{{5, 2}, {4, 2}, {3, 2}}, speed: 8},
		{name: "Resumed game goes on", from: fresh, script: "R.PUC.", steps: 2,
			status: rules.Running, snake: []rules.Cell{{6, 2}, {5, 2}, {4, 2}}, speed: 8},
		{name: "Waiting game cannot be paused", from: fresh, script: "PC",
			status: rules.Waiting, snake: []rules.Cell{{4, 2}, {3, 2}, {2, 2}}, speed: 8},
		{name: "Right wall", from: fresh, script: "R...UPC.", steps: 3, death: rules.HitWall,
			status: rules.Over, snake: []rules.Cell{{6, 2}, {5, 2}, {4, 2}}, speed: 8},
		{name: "Bottom wall of a board that is not square", from: fresh, script: "D...", steps: 3, death: rules.HitWall,
			status: rules.Over, snake: []rules.Cell{{4, 4}, {4, 3}, {4, 2}}, speed: 8},
		{name: "Food adds a cell and a point at once", from: beforeFood, script: "R.", steps: 1,
			status: rules.Running, snake: []rules.Cell{{5, 2}, {4, 2}, {3, 2}, {2, 2}}, score: 1, speed: 8.2},
		{name: "Cell the tail leaves is free", from: square, script: "R.", steps: 1,
			status: rules.Running, snake: []rules.Cell{{2, 1}, {1, 1}, {1, 2}, {2, 2}}, food: rules.Cell{X: 4, Y: 4}, speed: 8},
		{name: "Own body", from: longer, script: "R.", steps: 1, death: rules.HitBody,
			status: rules.Over, snake: longer.Snake, food: rules.Cell{X: 4, Y: 4}, speed: 8},
		{name: "Full board is won at the top speed", from: almostFull, script: ".", steps: 1,
			status: rules.Won, snake: append([]rules.Cell{{0, 0}}, almostFull.Snake...), score: 22, speed: 8.3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := play(tt.from, tt.script)
			if got.Status != tt.status || got.Score != tt.score || got.Speed != tt.speed || got.Food != tt.food {
				t.Errorf("status %v, score %d, speed %v, food %v; want %v, %d, %v, %v",
					got.Status, got.Score, got.Speed, got.Food, tt.status, tt.score, tt.speed, tt.food)
			}
			if got.Death != tt.death || got.Steps != tt.steps {
				t.Errorf("death %v after %d steps; want %v after %d", got.Death, got.Steps, tt.death, tt.steps)
			}
			if !slices.Equal(got.Snake, tt.snake) {
				t.Errorf("snake = %v; want %v", got.Snake, tt.snake)
			}
			if !slices.Equal(got.Turns, tt.turns) {
				t.Errorf("turns = %v; want %v", got.Turns, tt.turns)
			}
		})
	}
}

// everyCellButTheFirst returns a snake that covers the board row by row but for the cell (0,0), with its head on (1,0).
func everyCellButTheFirst(settings rules.Settings) []rules.Cell {
	var snake []rules.Cell
	for y := range settings.Height {
		for x := range settings.Width {
			if y%2 == 1 {
				x = settings.Width - 1 - x
			}
			snake = append(snake, rules.Cell{X: x, Y: y})
		}
	}
	return snake[1:]
}

func TestRandomGamesKeepFoodOnAnEmptyCell(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(1, 2))
	settings := rules.Settings{Width: 5, Height: 6, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}
	eaten := 0
	for range 500 {
		state := rules.NewGame(settings, random)
		for state.Status == rules.Waiting || state.Status == rules.Running {
			before := state
			snakeBefore := slices.Clone(state.Snake)
			state = state.Turn(rules.Direction(random.IntN(4))).Step(random)
			if slices.Contains(state.Snake, state.Food) || state.Food.X >= settings.Width || state.Food.Y >= settings.Height {
				t.Fatalf("food %v is not on an empty cell of the board; snake %v", state.Food, state.Snake)
			}
			if len(state.Snake) != 3+state.Score {
				t.Fatalf("snake of %d cells at score %d", len(state.Snake), state.Score)
			}
			if !reflect.DeepEqual(before.Snake, snakeBefore) {
				t.Fatalf("a step changed the state before it: %v; want %v", before.Snake, snakeBefore)
			}
		}
		eaten += state.Score
	}
	if eaten == 0 {
		t.Error("no game ate any food")
	}
}
