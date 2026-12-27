// timing.go checks that the steps come at the stated speeds, where the window drew enough frames to tell.

package judge

import (
	"fmt"
	"time"

	"github.com/Knatte18/lym-test/snake/player/gameclient"
)

const (
	// stretchSteps is how many steps are timed together.
	stretchSteps = 20
	// minFrames is the lowest frame figure at which a correct game keeps its speed.
	// It holds per second too, since a figure that comes late counts the frames of more than one second.
	minFrames = 55
	// allowedOffset is three updates of the window, and allowedDrift is added to it for each second of a stretch.
	allowedOffset = 50 * time.Millisecond
	allowedDrift  = 20 * time.Millisecond
)

// Timing compares the time of each stretch of 20 steps in a row with what the speeds give.
// The zero value is ready for the first two states of a game.
type Timing struct {
	// Judged counts the stretches compared, and Skipped those the window drew too few frames for.
	Judged, Skipped int
	// current is the stretch that is not whole yet, and starts at the zero time when there is none.
	current stretch
	// whole holds the stretches that wait for the frame figures of their time.
	whole   []stretch
	figures []figure
}

// stretch is a row of steps in one game, without a pause.
type stretch struct {
	start, end time.Time
	steps      int
	// lastStep is the number of the last step in its game.
	lastStep int
	// want is the time the stated speeds give.
	want time.Duration
}

// figure is the number of frames drawn in the second from start to end.
type figure struct {
	start, end time.Time
	frames     int
}

// IsFrameFigure reports whether after was sent for its new frame figure, and not for a step or a new status.
func IsFrameFigure(before, after gameclient.State) bool {
	return after.Step == before.Step && after.Status == before.Status
}

// Observe takes two states in a row, the second of which came at the time at,
// and returns the faults of the stretches that can be judged from then on.
func (t *Timing) Observe(before, after gameclient.State, at time.Time) []string {
	if IsFrameFigure(before, after) {
		start := at.Add(-time.Second)
		if len(t.figures) > 0 {
			start = t.figures[len(t.figures)-1].end
		}
		t.figures = append(t.figures, figure{start: start, end: at, frames: after.FramesPerSecond})
		return t.judge()
	}
	if before.Status != "running" || after.Step != before.Step+1 {
		t.current = stretch{}
		return nil
	}
	if t.current.start.IsZero() {
		t.current.start = at
		return nil
	}
	t.current.steps++
	t.current.want += time.Duration(float64(time.Second) / before.Speed)
	if t.current.steps == stretchSteps {
		t.current.end, t.current.lastStep = at, after.Step
		t.whole = append(t.whole, t.current)
		t.current = stretch{start: at}
	}
	return nil
}

// IsWaiting reports whether a whole stretch still waits for a frame figure.
func (t *Timing) IsWaiting() bool {
	return len(t.whole) > 0
}

// judge returns the faults of the whole stretches that the frame figures cover, and drops these stretches.
func (t *Timing) judge() []string {
	var faults []string
	covered := t.figures[len(t.figures)-1].end
	for len(t.whole) > 0 && !t.whole[0].end.After(covered) {
		s := t.whole[0]
		t.whole = t.whole[1:]
		if !t.hadEnoughFrames(s) {
			t.Skipped++
			continue
		}
		t.Judged++
		took := s.end.Sub(s.start)
		allowed := allowedOffset + time.Duration(took.Seconds()*float64(allowedDrift))
		if difference := (took - s.want).Abs(); difference > allowed {
			faults = append(faults, fmt.Sprintf("the %d steps up to step %d took %v; the speeds give %v, with %v allowed",
				stretchSteps, s.lastStep, took.Round(time.Millisecond), s.want.Round(time.Millisecond),
				allowed.Round(time.Millisecond)))
		}
	}
	return faults
}

// hadEnoughFrames reports whether every second that s touches has a frame figure high enough.
func (t *Timing) hadEnoughFrames(s stretch) bool {
	if s.start.Before(t.figures[0].start) {
		return false
	}
	for _, f := range t.figures {
		if !f.start.Before(s.end) || !f.end.After(s.start) {
			continue
		}
		if f.frames < minFrames || float64(f.frames) < minFrames*f.end.Sub(f.start).Seconds() {
			return false
		}
	}
	return true
}
