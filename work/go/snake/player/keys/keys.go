// Package keys sends key presses at given times to the window of one process on an X11 display.
package keys

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jezek/xgb/xproto"
)

// holdTime is how long a key stays down: a few updates of a game that updates 60 times a second.
const holdTime = 50 * time.Millisecond

var namedKeysyms = map[string]xproto.Keysym{
	"Left":   0xff51,
	"Up":     0xff52,
	"Right":  0xff53,
	"Down":   0xff54,
	"Enter":  0xff0d,
	"Escape": 0xff1b,
	"Space":  0x0020,
}

// Press is one press of a key, At after the sending starts.
type Press struct {
	At     time.Duration
	Keysym xproto.Keysym
}

// Event is one half of a press: the key going down, or coming up again.
type Event struct {
	At     time.Duration
	Keysym xproto.Keysym
	Down   bool
}

// ParsePress returns the press that text names as "<time>=<key>", such as "1.5s=Up".
// A key is a letter, a digit, Up, Down, Left, Right, Space, Enter or Escape.
func ParsePress(text string) (Press, error) {
	timeText, key, found := strings.Cut(text, "=")
	if !found {
		return Press{}, fmt.Errorf("%q is not <time>=<key>, such as 1.5s=Up", text)
	}
	at, err := time.ParseDuration(timeText)
	if err != nil {
		return Press{}, fmt.Errorf("%q: %w", text, err)
	}
	if at < 0 {
		return Press{}, fmt.Errorf("%q: the time is below zero", text)
	}
	if keysym, ok := namedKeysyms[key]; ok {
		return Press{At: at, Keysym: keysym}, nil
	}
	lower := strings.ToLower(key)
	if len(lower) == 1 && (lower[0] >= 'a' && lower[0] <= 'z' || lower[0] >= '0' && lower[0] <= '9') {
		return Press{At: at, Keysym: xproto.Keysym(lower[0])}, nil
	}
	return Press{}, fmt.Errorf("%q: unknown key %q; use a letter, a digit, "+
		"Up, Down, Left, Right, Space, Enter or Escape", text, key)
}

// Schedule returns the events of presses in the order they are due.
func Schedule(presses []Press) []Event {
	var events []Event
	for _, press := range presses {
		events = append(events,
			Event{At: press.At, Keysym: press.Keysym, Down: true},
			Event{At: press.At + holdTime, Keysym: press.Keysym})
	}
	slices.SortStableFunc(events, func(a, b Event) int { return cmp.Compare(a.At, b.At) })
	return events
}
