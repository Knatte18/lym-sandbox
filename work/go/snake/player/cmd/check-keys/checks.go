// checks.go holds the checks: each sets a game up over the connection, sends keys to the window and reads what they did.

package main

import (
	"fmt"
	"time"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
	"github.com/Knatte18/lym-test/snake/player/keys"
)

const (
	// answerWait is the longest wait for the game to do what a check waits for, a run into the wall included.
	answerWait = 15 * time.Second
	quitWait   = 10 * time.Second
	// secondKeyDelay is the time between two quick keys, which is well within one step.
	secondKeyDelay = 60 * time.Millisecond
)

// check is one thing the keys must do.
type check struct {
	name string
	run  func(player) error
}

// player steers one game over its connection and by keys sent to its window.
type player struct {
	game   *gameclient.Game
	window *keys.Window
}

// allChecks returns every check in the order to run them. The last one ends the game.
func allChecks() []check {
	var checks []check
	for _, turn := range []struct{ key, direction, from string }{
		{"Up", "up", "right"}, {"Down", "down", "right"}, {"Left", "left", "up"}, {"Right", "right", "up"},
		{"W", "up", "right"}, {"S", "down", "right"}, {"A", "left", "up"}, {"D", "right", "up"},
	} {
		checks = append(checks, check{
			name: fmt.Sprintf("%s turns the snake %s on its next step", turn.key, turn.direction),
			run:  func(p player) error { return p.checkSteps(turn.from, []string{turn.key}, turn.direction) },
		})
	}
	checks = append(checks,
		check{"Two quick turns are made on the next two steps", func(p player) error {
			return p.checkSteps("right", []string{"Up", "Left"}, "up", "left")
		}},
		check{"A turn straight back is ignored", func(p player) error {
			return p.checkSteps("right", []string{"Left"}, "right", "right")
		}},
		check{"Space pauses a running game", player.checkSpacePauses},
		check{"Space resumes a paused game", player.checkSpaceResumes},
	)
	for _, status := range []string{"running", "paused", "over"} {
		checks = append(checks, check{
			name: fmt.Sprintf("Enter starts a new game from one that is %s", status),
			run:  func(p player) error { return p.checkEnter(status) },
		})
	}
	return append(checks, check{"Esc quits", player.checkEscape})
}

// checkSteps sends pressed to a game that goes in direction from, and checks that the steps after it go as want says.
func (p player) checkSteps(from string, pressed []string, want ...string) error {
	before, err := p.startGoing(from)
	if err != nil {
		return err
	}
	if err := p.press(pressed...); err != nil {
		return err
	}
	for i, direction := range want {
		after, err := p.nextStep(before)
		if err != nil {
			return err
		}
		if after.Direction != direction || after.Snake[0] != before.Snake[0].Beside(direction) {
			return fmt.Errorf("step %d after the key went %s, from %v to %v; want %s",
				i+1, after.Direction, before.Snake[0], after.Snake[0], direction)
		}
		before = after
	}
	return nil
}

// checkSpacePauses checks that Space stops the steps of a running game, which can then be resumed.
func (p player) checkSpacePauses() error {
	if _, err := p.startGoing("right"); err != nil {
		return err
	}
	if err := p.press("Space"); err != nil {
		return err
	}
	paused, err := p.waitForStatus("paused")
	if err != nil {
		return err
	}
	// Without steps the game sends a state once a second, so two of them span several steps' time.
	for range 2 {
		state, err := p.game.Next(answerWait)
		if err != nil {
			return err
		}
		if state.Status != "paused" || state.Step != paused.Step {
			return fmt.Errorf("the game is %s at step %d after a pause at step %d", state.Status, state.Step, paused.Step)
		}
	}
	if err := p.game.Resume(); err != nil {
		return err
	}
	_, err = p.nextStep(paused)
	return err
}

// checkSpaceResumes checks that Space lets a paused game take its next step.
func (p player) checkSpaceResumes() error {
	if _, err := p.startGoing("right"); err != nil {
		return err
	}
	if err := p.game.Pause(); err != nil {
		return err
	}
	paused, err := p.waitForStatus("paused")
	if err != nil {
		return err
	}
	if err := p.press("Space"); err != nil {
		return err
	}
	_, err = p.nextStep(paused)
	return err
}

// checkEnter checks that Enter starts a new game when the present one is running, paused or over.
func (p player) checkEnter(status string) error {
	if _, err := p.startGoing("right"); err != nil {
		return err
	}
	if status == "paused" {
		if err := p.game.Pause(); err != nil {
			return err
		}
	}
	if _, err := p.waitForStatus(status); err != nil {
		return err
	}
	if err := p.press("Enter"); err != nil {
		return err
	}
	state, err := p.waitForStatus("waiting")
	if err != nil {
		return err
	}
	if state.Step != 0 || state.Score != 0 {
		return fmt.Errorf("the new game is at step %d with score %d", state.Step, state.Score)
	}
	return nil
}

// checkEscape checks that Escape ends the game with exit code 0.
func (p player) checkEscape() error {
	if _, err := p.startGoing("right"); err != nil {
		return err
	}
	if err := p.press("Escape"); err != nil {
		return err
	}
	return p.game.WaitForEnd(quitWait)
}

// startGoing starts a new game in direction and returns its state right after the first step.
func (p player) startGoing(direction string) (gameclient.State, error) {
	if err := p.game.NewGame(); err != nil {
		return gameclient.State{}, err
	}
	fresh, err := p.waitForStatus("waiting")
	if err != nil {
		return gameclient.State{}, err
	}
	if err := p.game.Turn(direction); err != nil {
		return gameclient.State{}, err
	}
	return p.nextStep(fresh)
}

// press sends the keys named by names to the window, each shortly after the one before.
func (p player) press(names ...string) error {
	var presses []keys.Press
	for i, name := range names {
		press, err := keys.ParsePress(fmt.Sprintf("%v=%s", time.Duration(i)*secondKeyDelay, name))
		if err != nil {
			return err
		}
		presses = append(presses, press)
	}
	return p.window.Send(presses)
}

// nextStep returns the state after the step that follows before.
func (p player) nextStep(before gameclient.State) (gameclient.State, error) {
	return p.waitFor(fmt.Sprintf("step %d", before.Step+1), func(s gameclient.State) bool {
		return s.Step == before.Step+1
	})
}

// waitForStatus returns the next state with status.
func (p player) waitForStatus(status string) (gameclient.State, error) {
	return p.waitFor("the status "+status, func(s gameclient.State) bool { return s.Status == status })
}

// waitFor returns the next state that isWanted accepts, which want names in an error.
func (p player) waitFor(want string, isWanted func(gameclient.State) bool) (gameclient.State, error) {
	var state gameclient.State
	for deadline := time.Now().Add(answerWait); time.Now().Before(deadline); {
		var err error
		if state, err = p.game.Next(answerWait); err != nil {
			return gameclient.State{}, fmt.Errorf("wait for %s: %w", want, err)
		}
		if isWanted(state) {
			return state, nil
		}
	}
	return gameclient.State{}, fmt.Errorf("no %s within %v; the game is %s at step %d",
		want, answerWait, state.Status, state.Step)
}
