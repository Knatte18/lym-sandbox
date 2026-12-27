// judge_test.go tests that a fault is found for each rule a pair of states or a stretch of steps can break.

package judge_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
	"github.com/Knatte18/lym-test/snake/player/judge"
)

type (
	state = gameclient.State
	sent  = judge.Sent
)

// cells returns the cells that text names as pairs of digits, x before y.
func cells(text string) []gameclient.Cell {
	var found []gameclient.Cell
	for _, pair := range strings.Fields(text) {
		found = append(found, gameclient.Cell{X: int(pair[0] - '0'), Y: int(pair[1] - '0')})
	}
	return found
}

// draw returns a board of 5 by 5 cells with a snake and food, which is left out when it is empty.
func draw(snake, food string) [][]string {
	board := make([][]string, 5)
	for y := range board {
		board[y] = slices.Repeat([]string{"empty"}, 5)
	}
	for i, cell := range cells(snake) {
		board[cell.Y][cell.X] = "body"
		if i == 0 {
			board[cell.Y][cell.X] = "head"
		}
	}
	for _, cell := range cells(food) {
		board[cell.Y][cell.X] = "food"
	}
	return board
}

// place puts a snake and food on the board of s.
func place(s *state, snake, food string) {
	s.Snake, s.Board = cells(snake), draw(snake, food)
}

// running returns a state at step 7 with a snake of three cells that goes right along the middle row.
func running() state {
	s := state{
		Step: 7, Status: "running", Direction: "right", Speed: 8, HighScore: 4, FramesPerSecond: 60,
		Config: gameclient.Config{Width: 5, Height: 5, StartSpeed: 8, TopSpeed: 9, SpeedGrowth: 0.75},
	}
	place(&s, "22 12 02", "00")
	return s
}

// moved returns the state one step after running.
func moved() state {
	s := running()
	s.Step = 8
	place(&s, "32 22 12", "00")
	return s
}

// full returns a snake that covers the whole board but the top left cell, with its head beside it.
func full() string {
	return "10 20 30 40 41 31 21 11 01 02 12 22 32 42 43 33 23 13 03 04 14 24 34 44"
}

func TestPairFindsAFaultForEachBrokenRule(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// change makes the pair of running and moved the one to judge, and sets what the player has sent if anything.
		change func(before, after *state, sent *sent)
		// want is part of the only fault, and is empty for a pair without one.
		want string
	}{
		{"Move", func(_, _ *state, _ *sent) {}, ""},
		{"WaitingTurnIsMade", func(b, a *state, _ *sent) {
			b.Turns, a.Turns, a.Direction = []string{"up", "left"}, []string{"left"}, "up"
			place(a, "21 22 12", "00")
		}, ""},
		{"Meal", func(b, a *state, _ *sent) {
			place(b, "22 12 02", "32")
			place(a, "32 22 12 02", "44")
			a.Score, a.Speed = 1, 8.75
		}, ""},
		{"NewHighScoreAtTopSpeed", func(b, a *state, _ *sent) {
			place(b, "22 12 02 01 11 21 31", "32")
			place(a, "32 22 12 02 01 11 21 31", "44")
			b.Score, b.Speed, a.Score, a.Speed, a.HighScore = 4, 9, 5, 9, 5
		}, ""},
		{"StepIntoTheCellTheTailLeaves", func(b, a *state, _ *sent) {
			place(b, "22 21 31 32", "00")
			place(a, "32 22 21 31", "00")
			b.Score, b.Speed, a.Score, a.Speed = 1, 8.75, 1, 8.75
		}, ""},
		{"Win", func(b, a *state, _ *sent) {
			place(b, full(), "00")
			place(a, "00 "+full(), "")
			b.Direction, a.Direction, a.Status = "left", "left", "won"
			b.Score, b.Speed, b.HighScore, a.Score, a.Speed, a.HighScore = 21, 9, 21, 22, 9, 22
		}, ""},
		{"DeathByWall", func(b, a *state, _ *sent) {
			place(b, "42 32 22", "00")
			place(a, "42 32 22", "00")
			a.Status, a.Death = "over", "wall"
		}, ""},
		{"DeathByBody", func(b, a *state, _ *sent) {
			place(b, "22 21 31 32 33", "00")
			place(a, "22 21 31 32 33", "00")
			b.Score, b.Speed, a.Score, a.Speed = 2, 9, 2, 9
			a.Status, a.Death = "over", "body"
		}, ""},
		{"Pause", func(b, a *state, s *sent) { *a = *b; a.Status, s.Pause = "paused", true }, ""},
		{"NewGame", func(b, a *state, _ *sent) {
			b.Status, b.Death = "over", "wall"
			a.Status, a.Step = "waiting", 0
		}, ""},

		{"WrongCell", func(_, a *state, _ *sent) { place(a, "21 22 12", "00") }, "took the snake from"},
		{"NoGrowth", func(b, _ *state, _ *sent) { place(b, "22 12 02", "32") }, "took the snake from"},
		{"GrowthWithoutFood", func(_, a *state, _ *sent) {
			place(a, "32 22 12 02", "00")
			a.Score, a.Speed = 1, 8.75
		}, "took the snake from"},
		{"FoodMoves", func(_, a *state, _ *sent) { place(a, "32 22 12", "44") }, "without being eaten"},
		{"FoodIsMissing", func(_, a *state, _ *sent) { place(a, "32 22 12", "") }, "0 pieces of food"},
		{"TwoPiecesOfFood", func(_, a *state, _ *sent) { place(a, "32 22 12", "00 44") }, "2 pieces of food"},
		{"BoardDisagreesWithTheSnake", func(_, a *state, _ *sent) { a.Board[3][3] = "body" }, "the board has \"body\""},
		{"BoardOfAnotherSize", func(_, a *state, _ *sent) { a.Board = a.Board[1:] }, "5 cells wide"},
		{"BrokenSnake", func(_, a *state, _ *sent) { place(a, "32 22 11", "00") }, "is broken"},
		{"ScoreDisagreesWithTheLength", func(b, a *state, _ *sent) {
			b.Config.SpeedGrowth, a.Config.SpeedGrowth = 0, 0
			a.Score = 1
		}, "the score is 1"},
		{"SpeedDoesNotGrow", func(b, a *state, _ *sent) {
			place(b, "22 12 02", "32")
			place(a, "32 22 12 02", "44")
			a.Score = 1
		}, "the speed is 8 at score 1"},
		{"SpeedAboveTheTop", func(b, a *state, _ *sent) {
			place(b, "22 21 31 32 33", "00")
			place(a, "12 22 21 31 32", "00")
			b.Direction, a.Direction = "left", "left"
			b.Score, b.Speed, a.Score, a.Speed = 2, 9, 2, 9.5
		}, "the speed is 9.5"},
		{"HighScoreIsRaisedTooFar", func(b, a *state, _ *sent) {
			place(b, "22 12 02", "32")
			place(a, "32 22 12 02", "44")
			b.HighScore, a.HighScore, a.Score, a.Speed = 0, 2, 1, 8.75
		}, "the high score is 2; want 1"},
		{"DeathOnAFreeCell", func(b, a *state, _ *sent) {
			*a = *b
			a.Step, a.Status, a.Death = 8, "over", "wall"
		}, "cause of death \"wall\"; want \"\""},
		{"WrongCauseOfDeath", func(b, a *state, _ *sent) {
			place(b, "42 32 22", "00")
			place(a, "42 32 22", "00")
			a.Status, a.Death = "over", "body"
		}, "cause of death \"body\"; want \"wall\""},
		{"DeadSnakeMoves", func(b, a *state, _ *sent) {
			place(b, "42 32 22", "00")
			place(a, "41 42 32", "00")
			a.Status, a.Death = "over", "wall"
		}, "the dead snake lies at"},
		{"WaitingTurnIsNotMade", func(b, _ *state, _ *sent) { b.Turns = []string{"up"} }, "want the waiting turn up"},
		{"WaitingTurnIsLost", func(b, a *state, _ *sent) {
			b.Turns, a.Direction = []string{"up", "left"}, "up"
			place(a, "21 22 12", "00")
		}, "want [left] first"},
		{"TurnStraightBackWaits", func(_, a *state, _ *sent) { a.Turns = []string{"left"} }, "the turn \"left\" waits"},
		{"StepWhilePaused", func(b, _ *state, _ *sent) { b.Status = "paused" }, "a game that was paused"},
		{"MoveWithoutAStep", func(_, a *state, _ *sent) { a.Step = 7 }, "without a step"},
		{"SkippedStep", func(_, a *state, _ *sent) { a.Step = 9 }, "from 7 to 9"},
		{"ConfigChanges", func(_, a *state, _ *sent) { a.Config.TopSpeed = 10 }, "the config changed"},
		{"NewGameLosesTheHighScore", func(b, a *state, _ *sent) {
			b.Status, b.Death = "over", "wall"
			a.Status, a.Step, a.HighScore = "waiting", 0, 0
		}, "with a new game"},
		{"NewGameKeepsTheSteps", func(b, a *state, _ *sent) {
			b.Status, b.Death = "over", "wall"
			a.Status = "waiting"
		}, "a new game is at step 8"},
		{"TurnStraightBack", func(_, a *state, _ *sent) {
			place(a, "22 12 02", "00")
			a.Direction, a.Status, a.Death = "left", "over", "body"
		}, "straight back from right"},
		{"StatusChangesWithoutAStep", func(b, a *state, _ *sent) {
			b.Status = "waiting"
			*a = *b
			a.Status = "paused"
		}, "from waiting to paused without a step"},
		{"PauseThatWasNotSent", func(b, a *state, _ *sent) { *a = *b; a.Status = "paused" }, "without being asked"},
		{"HighScoreChangesWithoutAStep", func(b, a *state, _ *sent) { *a = *b; a.HighScore = 5 },
			"the high score went from 4 to 5 without a step"},
		{"HighScoreBelowTheScore", func(b, a *state, _ *sent) {
			place(b, "22 12 02 01", "00")
			b.Score, b.Speed, b.HighScore = 1, 8.75, 0
			*a = *b
		}, "the high score is 0 at score 1"},
		{"ThreeTurnsWait", func(_, a *state, _ *sent) { a.Turns = []string{"up", "left", "down"} }, "at most 2 may"},
		{"CauseOfDeathWhileRunning", func(b, a *state, _ *sent) { b.Death = "wall"; *a = *b }, "with the cause of death"},
		{"WonWithRoomLeft", func(b, a *state, _ *sent) { b.Status = "won"; *a = *b },
			"the game is won with a snake of 3 cells"},
		{"SnakeCoversACellTwice", func(_, a *state, _ *sent) { a.Snake = cells("32 22 32") }, "twice"},
		{"SnakeOffTheBoard", func(_, a *state, _ *sent) { a.Snake[0].X = 5 }, "off the board"},
		{"NewGameIsNotStraight", func(b, a *state, _ *sent) {
			b.Status, b.Death = "over", "wall"
			a.Status, a.Step = "waiting", 0
			place(a, "32 22 21", "00")
		}, "straight to the right"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before, after := running(), moved()
			var asked sent
			tt.change(&before, &after, &asked)
			faults := judge.Pair(before, after, asked)
			if tt.want == "" && len(faults) > 0 {
				t.Errorf("faults = %q; want none", faults)
			}
			if tt.want != "" && (len(faults) != 1 || !strings.Contains(faults[0], tt.want)) {
				t.Errorf("faults = %q; want one with %q", faults, tt.want)
			}
		})
	}
}

func TestTimingJudgesStretchesWithEnoughFrames(t *testing.T) {
	t.Parallel()
	// At 10 steps per second, 20 steps take 2 seconds, and 90 ms more or less is allowed.
	tests := []struct {
		name string
		// stepTime is the time between two steps.
		stepTime time.Duration
		// frames are the figures of the seconds.
		frames []int
		// pauseAt is the step after which the game is paused for a moment, and 0 for none.
		pauseAt int
		// want holds the counts of faults, judged and skipped stretches.
		want [3]int
	}{
		{"OnTime", 100 * time.Millisecond, []int{60, 60, 60}, 0, [3]int{0, 1, 0}},
		{"WithinTheTolerance", 104 * time.Millisecond, []int{60, 60, 60}, 0, [3]int{0, 1, 0}},
		{"TooSlow", 106 * time.Millisecond, []int{60, 60, 60}, 0, [3]int{1, 1, 0}},
		{"TooFast", 94 * time.Millisecond, []int{60, 60, 60}, 0, [3]int{1, 1, 0}},
		{"TooSlowWithFewFrames", 106 * time.Millisecond, []int{60, 54, 60}, 0, [3]int{0, 0, 1}},
		{"BeforeItsLastFigure", 106 * time.Millisecond, []int{60, 60}, 0, [3]int{0, 0, 0}},
		{"BrokenByAPause", 106 * time.Millisecond, []int{60, 60, 60}, 10, [3]int{0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var timing judge.Timing
			faults := 0
			start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			now := state{Status: "running", Speed: 10, Step: 1}
			observe := func(next state, at time.Duration) {
				faults += len(timing.Observe(now, next, start.Add(at)))
				now = next
			}
			figures := 0
			// The first of these steps opens a stretch, and the 21st makes it whole.
			for i := range 24 {
				at := 50*time.Millisecond + time.Duration(i)*tt.stepTime
				for ; figures < len(tt.frames) && time.Duration(figures+1)*time.Second <= at; figures++ {
					next := now
					next.FramesPerSecond = tt.frames[figures]
					observe(next, time.Duration(figures+1)*time.Second)
				}
				next := now
				next.Step++
				observe(next, at)
				if next.Step == tt.pauseAt {
					next.Status = "paused"
					observe(next, at)
					next.Status = "running"
					observe(next, at)
				}
			}
			for ; figures < len(tt.frames); figures++ {
				next := now
				next.FramesPerSecond = tt.frames[figures]
				observe(next, time.Duration(figures+1)*time.Second)
			}
			if got := [3]int{faults, timing.Judged, timing.Skipped}; got != tt.want {
				t.Errorf("faults, judged, skipped = %v; want %v", got, tt.want)
			}
		})
	}
}
