// player.go plays the games: it reads each state, has it judged and steers the snake.

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
	"github.com/Knatte18/lym-test/snake/player/judge"
	"github.com/Knatte18/lym-test/snake/player/steering"
)

const (
	// enoughFood is how many pieces of food the player eats before it ends a game.
	enoughFood = 30
	// pictureFood is how many pieces of food are eaten before a picture during a game.
	pictureFood = 3
	// pictureSteps is how many steps after a meal its animation no longer hides the snake.
	pictureSteps = 5
	// stallLimit leaves time for three low frame figures in a row to come before a slow game counts as stopped.
	stallLimit = 12 * time.Second
	endWait    = 10 * time.Second
	// drawDelay is about how long the game takes to draw a picture it is asked for.
	drawDelay = 10 * time.Millisecond
	// ignoredAfter and ignoredSteps are what must both have passed before a turn that was not made counts as ignored.
	// In a game that has ended no later step can make the turn, so the time between the ignoredSteps steps takes the place
	// of ignoredAfter: states that a slow player still had to read, from before the game got the turn, come faster.
	ignoredAfter = time.Second
	ignoredSteps = 3
	maxLowFrames = 3
)

// errUnplayable ends a run whose game sent a board and a snake that no next step can be chosen on.
var errUnplayable = errors.New("the game sent a state that cannot be played on")

const likelyCause = "the likely cause is a busy machine, or with SHOW=1 also a window that is hidden or covered, " +
	"or a screen that is off"

// player plays one running game after the other in the same window.
type player struct {
	ctx  context.Context
	game *gameclient.Game
	// pictures holds the path of each picture still to be saved, by its moment.
	pictures map[string]string

	now gameclient.State
	// receivedAt is when now came, and progressAt when the game last did anything but give a frame figure.
	receivedAt, progressAt time.Time
	// sentTurn is a turn that no step has made yet, and is empty when there is none.
	sentTurn string
	sentAt   time.Time
	// stepsSinceTurn counts the steps since sentTurn was sent.
	stepsSinceTurn int
	// newGameAsked is set from the request of a new game until that game is there.
	newGameAsked bool
	// pauseAsked is set from the request of a pause until the game is paused or replaced.
	pauseAsked bool

	timing judge.Timing
	report report
}

// playGames plays count games in a row and has the game quit.
func (p *player) playGames(count int) error {
	first, err := p.game.Next(stallLimit)
	if err != nil {
		return p.explainLoss(err)
	}
	p.now, p.receivedAt, p.progressAt = first, time.Now(), time.Now()
	p.report.start(first)
	p.report.addFaults(first, judge.First(first))
	if !judge.CanBePlayedOn(first) {
		return errUnplayable
	}
	if _, isWanted := p.pictures[atStart]; isWanted {
		if err := p.waitForFigures(1); err != nil {
			return err
		}
		if err := p.savePicture(atStart); err != nil {
			return err
		}
	}
	for i := range count {
		if i > 0 {
			if err := p.startNewGame(); err != nil {
				return err
			}
		}
		if err := p.playGame(); err != nil {
			return err
		}
	}
	for p.timing.IsWaiting() {
		if err := p.next(); err != nil {
			return err
		}
	}
	for moment := range p.pictures {
		err = errors.Join(err, fmt.Errorf("no picture was saved for the moment %q, which never came", moment))
	}
	return errors.Join(err, p.quit())
}

// playGame plays the game that waits for its first turn to its end.
func (p *player) playGame() error {
	steeredStep, mealStep, eaten := -1, 0, 0
	isPausing := false
	for p.now.Status != "over" && p.now.Status != "won" {
		if p.now.Score > eaten {
			eaten, mealStep = p.now.Score, p.now.Step
		}
		canSteer := p.now.Status == "waiting" || p.now.Status == "running"
		if canSteer && !isPausing && steeredStep != p.now.Step && p.sentTurn == "" {
			steeredStep = p.now.Step
			isHungry := p.now.Step-mealStep >= 2*p.now.Config.Width*p.now.Config.Height
			if err := p.steer(eaten >= enoughFood || isHungry); err != nil {
				return err
			}
			var err error
			steppedFrom := p.now.Step
			if eaten >= pictureFood && p.now.Step-mealStep >= pictureSteps {
				isPausing, err = p.takePictureOrPause()
			}
			if err != nil {
				return err
			}
			// A step that came while the picture was awaited is steered for before the next state is read.
			if !isPausing && p.now.Step != steppedFrom {
				continue
			}
		}
		if p.now.Status == "paused" && isPausing {
			isPausing = false
			if err := p.savePicture(atPause); err != nil {
				return err
			}
			if err := p.game.Resume(); err != nil {
				return p.explainLoss(err)
			}
		}
		if err := p.next(); err != nil {
			return err
		}
	}
	p.report.addGame(p.now)
	if _, isWanted := p.pictures[atDeath]; isWanted && p.now.Status == "over" {
		// By the second figure the animation of the death has ended.
		if err := p.waitForFigures(2); err != nil {
			return err
		}
		return p.savePicture(atDeath)
	}
	return nil
}

// steer sends the turn for the next step, if it needs one: to the food, or into a wall when the game is to end.
func (p *player) steer(toWall bool) error {
	direction := steering.ToFood(p.now)
	if toWall {
		direction = steering.ToWall(p.now)
	}
	if direction == p.now.Direction && p.now.Status != "waiting" {
		return nil
	}
	if direction != p.now.Direction {
		p.sentTurn, p.sentAt, p.stepsSinceTurn = direction, time.Now(), 0
	}
	if err := p.game.Turn(direction); err != nil {
		return p.explainLoss(err)
	}
	return nil
}

// takePictureOrPause saves the picture between two steps or, once that is done, asks for a pause to save the one of it.
// It reports whether it has asked for a pause. The game must be running, with now its latest step.
func (p *player) takePictureOrPause() (isPausing bool, err error) {
	if _, isWanted := p.pictures[atStep]; isWanted {
		halfStep := time.Duration(float64(time.Second) / p.now.Speed / 2)
		time.Sleep(time.Until(p.receivedAt.Add(halfStep - drawDelay)))
		return false, p.savePicture(atStep)
	}
	if _, isWanted := p.pictures[atPause]; isWanted {
		p.pauseAsked = true
		if err := p.game.Pause(); err != nil {
			return false, p.explainLoss(err)
		}
		return true, nil
	}
	return false, nil
}

// startNewGame replaces an ended game and returns once the new one waits.
func (p *player) startNewGame() error {
	p.newGameAsked, p.pauseAsked, p.sentTurn = true, false, ""
	if err := p.game.NewGame(); err != nil {
		return p.explainLoss(err)
	}
	for p.now.Status != "waiting" {
		if err := p.next(); err != nil {
			return err
		}
	}
	return nil
}

// quit has the game quit and checks that it ends without an error.
func (p *player) quit() error {
	if err := p.game.Quit(); err != nil {
		return p.explainLoss(err)
	}
	err := p.game.WaitForEnd(endWait)
	p.countCrash(err)
	return err
}

// next waits for the next state and has it judged.
// It returns an error when the run cannot go on; a broken rule goes to the report instead.
func (p *player) next() error {
	if p.ctx.Err() != nil {
		return errors.New("the run was interrupted")
	}
	before := p.now
	state, err := p.game.Next(stallLimit)
	if err != nil {
		return p.explainLoss(err)
	}
	p.now, p.receivedAt = state, time.Now()
	faults := judge.Pair(before, state, judge.Sent{Pause: p.pauseAsked})
	if state.Status == "paused" || state.Status == "waiting" {
		p.pauseAsked = false
	}
	faults = append(faults, p.timing.Observe(before, state, p.receivedAt)...)
	p.report.addFaults(state, append(faults, p.checkObedience(before)...))
	if !judge.CanBePlayedOn(state) {
		return errUnplayable
	}

	if !judge.IsFrameFigure(before, state) {
		p.progressAt = p.receivedAt
		return nil
	}
	p.report.addFigure(state.FramesPerSecond)
	if p.report.lowInARow >= maxLowFrames {
		return fmt.Errorf("the window drew fewer than %d frames in each of %d seconds in a row; %s",
			tooFewFrames, maxLowFrames, likelyCause)
	}
	if p.receivedAt.Sub(p.progressAt) > stallLimit {
		return fmt.Errorf("the game stopped moving: it has been %s at step %d for more than %v",
			state.Status, state.Step, stallLimit)
	}
	return nil
}

// checkObedience returns a fault when the present state shows a turn or a new game that nobody asked for,
// or when it ignores a turn.
func (p *player) checkObedience(before gameclient.State) []string {
	if p.now.Status == "waiting" {
		wasAsked := p.newGameAsked
		p.newGameAsked = false
		if before.Status != "waiting" && !wasAsked {
			p.sentTurn = ""
			return []string{"a new game started that was not asked for"}
		}
		return nil
	}
	if p.now.Step == before.Step {
		return nil
	}
	if p.now.Direction != before.Direction {
		sent := p.sentTurn
		p.sentTurn = ""
		if p.now.Direction != sent {
			return []string{fmt.Sprintf("the snake turned %s; the turn sent was %q", p.now.Direction, sent)}
		}
		return nil
	}
	p.stepsSinceTurn++
	wait := ignoredAfter
	if p.now.Status == "over" || p.now.Status == "won" {
		wait = time.Duration((ignoredSteps - 1) * float64(time.Second) / p.now.Speed)
	}
	if p.sentTurn != "" && p.stepsSinceTurn >= ignoredSteps && time.Since(p.sentAt) > wait {
		ignored := p.sentTurn
		p.sentTurn = ""
		return []string{fmt.Sprintf("the turn %s was not made in %d steps", ignored, p.stepsSinceTurn)}
	}
	return nil
}

// waitForFigures returns once the game has sent count new frame figures.
func (p *player) waitForFigures(count int) error {
	for count > 0 {
		before := p.now
		if err := p.next(); err != nil {
			return err
		}
		if judge.IsFrameFigure(before, p.now) {
			count--
		}
	}
	return nil
}

// savePicture saves the last drawn frame as the picture of moment, which must still be wanted.
// The states that come before the picture are judged as always.
func (p *player) savePicture(moment string) error {
	path, isSaved := p.pictures[moment], false
	err := p.game.RequestFrame(func(png []byte) error {
		isSaved = true
		return writeNewFile(path, png)
	})
	if err != nil {
		return p.explainLoss(err)
	}
	for !isSaved {
		if err := p.next(); err != nil {
			return err
		}
	}
	delete(p.pictures, moment)
	fmt.Printf("saved the picture %s at the moment %q\n", path, moment)
	return nil
}

// explainLoss returns what err, an error of the connection, means for the run, and counts a crash.
func (p *player) explainLoss(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return fmt.Errorf("the game stopped moving: it sent nothing for %v", stallLimit)
	}
	var fileErr *os.PathError
	if errors.As(err, &fileErr) {
		return fmt.Errorf("save a picture: %w", err)
	}
	// The connection holds, so there is no end of the game to wait for.
	if errors.Is(err, gameclient.ErrBadMessage) {
		return err
	}
	endErr := p.game.WaitForEnd(endWait)
	p.countCrash(endErr)
	if endErr == nil {
		return errors.New("the game ended by itself")
	}
	return errors.Join(fmt.Errorf("the connection to the game was lost: %w", err), endErr)
}

// countCrash counts a crash when err says that the game ended with one.
func (p *player) countCrash(err error) {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		p.report.crashes++
	}
}

// writeNewFile writes content to a new file at path, and leaves a file that already has that name as it is.
func writeNewFile(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}
