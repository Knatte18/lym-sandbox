// Package pace spreads the steps of a game over the updates of its window.
package pace

// UpdatesPerSecond is how often the window updates.
const UpdatesPerSecond = 60

// Pace is the time since a game's last step.
// The zero value is the moment a game starts, one step's time before its first step.
type Pace struct {
	updates float64
}

// Advance adds one update and reports whether a step is due.
// The time left over counts towards the next step, so the average speed is speed, at most 30 steps per second.
func (p *Pace) Advance(speed float64) bool {
	p.updates++
	perStep := UpdatesPerSecond / speed
	if p.updates < perStep {
		return false
	}
	p.updates -= perStep
	return true
}

// Progress returns how much of the time to the next step has passed, from 0 up to 1.
func (p *Pace) Progress(speed float64) float64 {
	return p.updates * speed / UpdatesPerSecond
}
