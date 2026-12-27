// report.go keeps what the games gave and prints it.

package main

import (
	"errors"
	"fmt"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
	"github.com/Knatte18/lym-test/snake/player/judge"
)

const (
	// steadyFrames is the frame figure below which a second counts as uneven.
	steadyFrames = 55
	// tooFewFrames is the frame figure below which a second counts as low.
	tooFewFrames = 30
	// maxFaultsPrinted keeps a game that is wrong at every step from filling the terminal.
	maxFaultsPrinted = 20
)

// report is what the games gave so far.
type report struct {
	config              gameclient.Config
	highScoreAtStart    int
	highScore           int
	finished, won       int
	mostEaten           int
	crashes, ruleFaults int
	// hasFirstSecond is set once the figure of the first second after the window opened has come, or was missed.
	hasFirstSecond bool
	// seconds, frames and uneven count the whole seconds after the first one, their frames and those below steadyFrames.
	seconds, frames, uneven int
	// lowInARow is how many of the last figures in a row are below tooFewFrames.
	lowInARow int
}

// start takes the first state the game sends.
func (r *report) start(state gameclient.State) {
	r.config, r.highScoreAtStart, r.highScore = state.Config, state.HighScore, state.HighScore
	r.hasFirstSecond = state.FramesPerSecond > 0
}

// addFigure takes the number of frames in one more second.
func (r *report) addFigure(frames int) {
	if frames < tooFewFrames {
		r.lowInARow++
	} else {
		r.lowInARow = 0
	}
	if !r.hasFirstSecond {
		r.hasFirstSecond = true
		return
	}
	r.seconds++
	r.frames += frames
	if frames < steadyFrames {
		r.uneven++
	}
}

// addFaults counts faults that state showed and prints the first ones.
func (r *report) addFaults(state gameclient.State, faults []string) {
	for _, fault := range faults {
		r.ruleFaults++
		if r.ruleFaults <= maxFaultsPrinted {
			fmt.Printf("FAULT in game %d at step %d: %s\n", r.finished+1, state.Step, fault)
		}
	}
}

// addGame takes the last state of a game and prints how it went.
func (r *report) addGame(last gameclient.State) {
	r.finished++
	r.highScore = last.HighScore
	r.mostEaten = max(r.mostEaten, last.Score)
	ending := "won"
	if last.Status == "won" {
		r.won++
	} else {
		ending = "ended by the " + last.Death
	}
	fmt.Printf("game %d: %d pieces of food in %d steps, %s\n", r.finished, last.Score, last.Step, ending)
}

// print prints the report on a run of wanted games.
func (r *report) print(wanted int, timing judge.Timing) {
	average, unevenShare := 0.0, 0.0
	if r.seconds > 0 {
		average = float64(r.frames) / float64(r.seconds)
		unevenShare = 100 * float64(r.uneven) / float64(r.seconds)
	}
	c := r.config
	fmt.Printf(`
board: %d cells wide, %d high; from %v up to %v steps per second, %v more for each piece of food
finished games in a row: %d of %d, %d of them won
crashes: %d
rule faults: %d
most food eaten in one game: %d
high score: %d at the start, %d at the end
stretches of 20 steps timed: %d, and %d not judged because of low frame figures
frames per second: %.1f on average over %d whole seconds, %d of them (%.1f %%) below %d; the first second is left out
`,
		c.Width, c.Height, c.StartSpeed, c.TopSpeed, c.SpeedGrowth,
		r.finished, wanted, r.won, r.crashes, r.ruleFaults, r.mostEaten, r.highScoreAtStart, r.highScore,
		timing.Judged, timing.Skipped, average, r.seconds, r.uneven, unevenShare, steadyFrames)
}

// check returns an error when a rule was broken, or when no stretch of steps could be timed because of the frame figures.
func (r *report) check(timing judge.Timing) error {
	var errs []error
	if r.ruleFaults > 0 {
		errs = append(errs, fmt.Errorf("the game broke the rules %d times", r.ruleFaults))
	}
	if timing.Judged == 0 && timing.Skipped > 0 {
		errs = append(errs, fmt.Errorf("the speed was never judged, since the frame rate fell below %d frames per second "+
			"in every stretch of 20 steps; %s", steadyFrames, likelyCause))
	}
	return errors.Join(errs...)
}
