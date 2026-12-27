// game_window.go holds the window that plays the game: it takes the keys and a client's commands, steps the game in time
// and has it drawn.

package main

import (
	"errors"
	"fmt"
	"image"
	"os"
	"syscall"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/Knatte18/lym-test/snake/game/control"
	"github.com/Knatte18/lym-test/snake/game/pace"
	"github.com/Knatte18/lym-test/snake/game/rules"
	"github.com/Knatte18/lym-test/snake/game/scores"
)

// directionKeys holds the keys that steer the snake.
var directionKeys = []struct {
	key       ebiten.Key
	direction rules.Direction
}{
	{ebiten.KeyArrowUp, rules.Up},
	{ebiten.KeyArrowDown, rules.Down},
	{ebiten.KeyArrowLeft, rules.Left},
	{ebiten.KeyArrowRight, rules.Right},
	{ebiten.KeyW, rules.Up},
	{ebiten.KeyS, rules.Down},
	{ebiten.KeyA, rules.Left},
	{ebiten.KeyD, rules.Right},
}

// gameWindow is the window of the game, from its first frame until it closes.
type gameWindow struct {
	settings  rules.Settings
	random    rules.Random
	painter   *painter
	lastFrame *lastFrame
	scores    *scores.File
	// signals gets the signals that end the window.
	signals <-chan os.Signal
	// control is the connection to a client, and nil in a game without one.
	control *control.Server
	// framesWanted is how many times the client has asked for the next frame drawn.
	framesWanted int
	// showsQuitFailure says that the window shows why the save on quitting failed, instead of closing at once.
	showsQuitFailure bool
	// quitFailure is why that save failed, and errors what then fills the window. Both are nil until then.
	quitFailure error
	errors      *errorWindow
	// openingNotice tells what happened to the score file at the start, and saveFailure why the last save failed.
	// Each is empty when there is nothing to tell.
	openingNotice, saveFailure string

	state rules.State
	// setGoing is set in the update that starts or resumes the game, whose time does not count towards a step.
	setGoing bool
	// glideFrom is the state the snake glides from on its way to state.
	glideFrom rules.State
	pace      pace.Pace
	frames    frameCount
	// lastMeal is the cell of the piece of food eaten last, and means nothing at a score of 0.
	lastMeal rules.Cell
	// sinceFood and sinceEnd count updates since the food appeared and since the game ended.
	sinceFood, sinceEnd int
	// deviceScale is the number of pixels in one device-independent pixel.
	deviceScale float64
}

// Update implements ebiten.Game.
func (w *gameWindow) Update() error {
	if w.errors != nil {
		return w.errors.Update()
	}
	ends, err := w.lastFrame.update()
	if err != nil {
		return err
	}
	w.setGoing = false
	if ends || isToldToClose(w.signals) || w.takeCommands() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return w.quit()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		w.startNewGame()
	}
	w.takeKeys()
	if w.state.Status == rules.Running && !w.setGoing && w.pace.Advance(w.state.Speed) {
		w.step()
	}
	if w.frames.update(time.Now()) {
		w.sendState()
	}
	if w.state.Status != rules.Paused {
		w.sinceFood++
	}
	if w.state.Status == rules.Over || w.state.Status == rules.Won {
		w.sinceEnd++
	}
	return nil
}

// quit returns ebiten.Termination, or nil when the window stays open to show why the high scores were not saved.
func (w *gameWindow) quit() error {
	if !w.showsQuitFailure {
		return ebiten.Termination
	}
	w.quitFailure = w.scores.SaveNew()
	if w.quitFailure == nil {
		return ebiten.Termination
	}
	w.lastFrame.restart()
	w.errors = &errorWindow{
		title: "The high scores were not saved", message: w.quitFailure.Error(),
		painter: w.painter, lastFrame: w.lastFrame, signals: w.signals,
	}
	return nil
}

// Draw implements ebiten.Game.
func (w *gameWindow) Draw(screen *ebiten.Image) {
	if w.errors != nil {
		w.errors.deviceScale = w.deviceScale
		w.errors.Draw(screen)
		return
	}
	w.frames.frameDrawn()
	notice := w.saveFailure
	if notice == "" {
		notice = w.openingNotice
	}
	w.painter.draw(screen, w.deviceScale, scene{
		state:     w.state,
		glideFrom: w.glideFrom,
		progress:  w.glideProgress(),
		lastMeal:  w.lastMeal,
		sinceFood: w.sinceFood,
		sinceEnd:  w.sinceEnd,
		highScore: w.scores.Best(w.settings),
		notice:    notice,
	})
	w.lastFrame.frameDrawn(screen)
	w.sendFrame(screen)
}

// sendFrame gives the client the frame on screen, drawn in full, as often as it has asked for one.
func (w *gameWindow) sendFrame(screen *ebiten.Image) {
	if w.framesWanted == 0 {
		return
	}
	frame := image.NewRGBA(image.Rectangle{Max: screen.Bounds().Size()})
	screen.ReadPixels(frame.Pix)
	for ; w.framesWanted > 0; w.framesWanted-- {
		w.control.SendFrame(frame)
	}
}

// Layout implements ebiten.Game.
func (w *gameWindow) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// LayoutF implements ebiten.LayoutFer.
func (w *gameWindow) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	w.deviceScale = ebiten.Monitor().DeviceScaleFactor()
	return outsideWidth * w.deviceScale, outsideHeight * w.deviceScale
}

// takeCommands acts on what a client has sent since the last update, and reports whether the game is to quit.
func (w *gameWindow) takeCommands() (quit bool) {
	if w.control == nil {
		return false
	}
	for _, command := range w.control.Receive() {
		switch command.Action {
		case control.Connected:
			// What an earlier client asked for is not for this one.
			w.framesWanted = 0
			w.sendState()
		case control.Frame:
			w.framesWanted++
		case control.Turn:
			w.change(w.state.Turn(command.Direction))
		case control.Pause:
			w.change(w.state.Pause())
		case control.Resume:
			w.change(w.state.Resume())
		case control.NewGame:
			w.startNewGame()
		case control.Quit:
			return true
		}
	}
	return false
}

// takeKeys acts on Space and the direction keys pressed since the last update.
func (w *gameWindow) takeKeys() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if w.state.Status == rules.Paused {
			w.change(w.state.Resume())
		} else {
			w.change(w.state.Pause())
		}
	}
	// Ebitengine does not tell which of two keys pressed within one update came first.
	// The second round takes a turn that was straight back until the other key's turn was made.
	for range 2 {
		for _, k := range directionKeys {
			if inpututil.IsKeyJustPressed(k.key) {
				w.change(w.state.Turn(k.direction))
			}
		}
	}
}

// change makes state, which a turn, a pause or a resume gave, the present one, and sends it when its status is new.
func (w *gameWindow) change(state rules.State) {
	isNew := state.Status != w.state.Status
	w.state = state
	if isNew {
		w.setGoing = state.Status == rules.Running
		w.sendState()
	}
}

// sendState gives the client, when there is one, the present state.
func (w *gameWindow) sendState() {
	if w.control == nil {
		return
	}
	w.control.Send(control.Snapshot{
		Game:            w.state,
		HighScore:       w.scores.Best(w.settings),
		FramesPerSecond: w.frames.lastSecond,
	})
}

// startNewGame replaces the game with a new one that waits for its first turn, and saves a new high score of the old one.
func (w *gameWindow) startNewGame() {
	w.reportSave(w.scores.SaveNew())
	w.state = rules.NewGame(w.settings, w.random)
	w.glideFrom = w.state
	w.pace = pace.Pace{}
	w.sinceFood, w.sinceEnd = 0, 0
	w.sendState()
}

// reportSave shows in the window whether a save of the high scores failed with err, or no longer does.
func (w *gameWindow) reportSave(err error) {
	w.saveFailure = ""
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "snake:", err)
	reason := err.Error()
	var number syscall.Errno
	if errors.As(err, &number) {
		// The whole error holds paths, which would not fit in the window.
		reason = number.Error()
	}
	w.saveFailure = "The high scores were not saved: " + reason
}

// step moves the game one step on, keeps a new high score and saves when the game ends.
func (w *gameWindow) step() {
	before := w.state
	w.state = before.Step(w.random)
	w.glideFrom = before
	if w.state.Status == rules.Over {
		w.glideFrom = w.state
	}
	if w.state.Score > before.Score {
		w.lastMeal = before.Food
		w.sinceFood = 0
	}
	w.scores.Record(w.settings, w.state.Score)
	if w.state.Status == rules.Over || w.state.Status == rules.Won {
		w.reportSave(w.scores.Save())
	}
	w.sendState()
}

// glideProgress returns how far the snake has glided to its present cells, from 0 to 1.
func (w *gameWindow) glideProgress() float64 {
	if w.state.Status == rules.Won {
		return min(1, float64(w.sinceEnd)*w.state.Speed/pace.UpdatesPerSecond)
	}
	return w.pace.Progress(w.state.Speed)
}
