// frame_count.go counts the frames the window draws in each whole second.

package main

import "time"

// frameCount counts the frames of the present second. The zero value starts its first second on the first update.
type frameCount struct {
	secondStart time.Time
	drawn       int
	// lastSecond is the number of frames in the last whole second, and 0 before the first has passed.
	lastSecond int
}

// frameDrawn counts one frame.
func (f *frameCount) frameDrawn() {
	f.drawn++
}

// update reports whether a second has passed at now, and then starts the next one.
func (f *frameCount) update(now time.Time) bool {
	if f.secondStart.IsZero() {
		f.secondStart = now
	}
	if now.Sub(f.secondStart) < time.Second {
		return false
	}
	f.secondStart = f.secondStart.Add(now.Sub(f.secondStart).Truncate(time.Second))
	f.lastSecond, f.drawn = f.drawn, 0
	return true
}
