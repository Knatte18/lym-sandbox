// last_frame.go ends a window after a fixed time and saves its last frame as a picture.

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Knatte18/lym-test/snake/game/picture"
)

// pictureDelay is how long a window that is to end by itself stays open.
const pictureDelay = 5 * time.Second

// lastFrame says whether a window ends by itself, and which picture of its last frame is saved then.
// With the zero value the window stays open and saves none.
type lastFrame struct {
	endsWindow bool
	// path is where the picture goes, and is empty when none is to be saved.
	path     string
	openedAt time.Time
	// due is set once the next frame drawn is the one to save.
	due   bool
	saved bool
	err   error
}

// lastFrameFromEnvironment returns what the variable SNAKE_FRAME asks for.
// With an error, the window still ends by itself but saves no picture.
func lastFrameFromEnvironment() (*lastFrame, error) {
	path := os.Getenv("SNAKE_FRAME")
	if path == "" {
		return &lastFrame{}, nil
	}
	if err := picture.CheckUnused(path); err != nil {
		return &lastFrame{endsWindow: true}, fmt.Errorf("SNAKE_FRAME: %w", err)
	}
	return &lastFrame{endsWindow: true, path: path}, nil
}

// update reports whether the window is to end, or returns the error of the save.
func (f *lastFrame) update() (ends bool, err error) {
	if f.err != nil {
		return false, f.err
	}
	if f.saved {
		return true, nil
	}
	f.due = f.endsWindow && !f.openedAt.IsZero() && time.Since(f.openedAt) >= pictureDelay
	return f.due && f.path == "", nil
}

// frameDrawn takes a frame of the window, drawn in full, and saves it when it is the last.
func (f *lastFrame) frameDrawn(screen *ebiten.Image) {
	if f.openedAt.IsZero() {
		f.openedAt = time.Now()
	}
	if f.due && f.path != "" && !f.saved && f.err == nil {
		f.err = picture.Save(f.path, screen)
		f.saved = f.err == nil
	}
}

// restart gives the window its whole time again, for new content whose last frame is saved unless one already is.
func (f *lastFrame) restart() {
	next := lastFrame{endsWindow: f.endsWindow, path: f.path}
	if f.saved {
		next.path = ""
	}
	*f = next
}

// checkSaved returns an error when the window has closed without the picture it was to save.
func (f *lastFrame) checkSaved() error {
	if f.path == "" || f.saved {
		return nil
	}
	return fmt.Errorf("the window closed before its picture %s was saved", f.path)
}
