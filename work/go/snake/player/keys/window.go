// window.go finds a process's window on the X11 display and sends key events to it with SendEvent.

package keys

import (
	"errors"
	"fmt"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

const searchInterval = 50 * time.Millisecond

// Window is the visible window of one process, on a display connection of its own.
type Window struct {
	conn     *xgb.Conn
	root     xproto.Window
	id       xproto.Window
	keycodes map[xproto.Keysym]xproto.Keycode
}

// FindWindow returns the window that process pid shows on the display DISPLAY names,
// and waits up to timeout for it to appear.
// The caller closes the window's connection with Close.
func FindWindow(pid int, timeout time.Duration) (*Window, error) {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("connect to the display: %w", err)
	}
	window := &Window{conn: conn, root: xproto.Setup(conn).DefaultScreen(conn).Root}
	if err := window.find(pid, timeout); err != nil {
		conn.Close()
		return nil, err
	}
	if err := window.loadKeycodes(); err != nil {
		conn.Close()
		return nil, err
	}
	return window, nil
}

// Close ends the connection to the display.
func (w *Window) Close() {
	w.conn.Close()
}

// Send sends the presses, timed from the moment of the call, and returns after the last event.
// A window that closes on a key press gets no event for the key coming up.
func (w *Window) Send(presses []Press) error {
	start := time.Now()
	for _, event := range Schedule(presses) {
		time.Sleep(time.Until(start.Add(event.At)))
		err := w.sendEvent(event)
		var gone xproto.WindowError
		if errors.As(err, &gone) && !event.Down {
			continue
		}
		if err != nil {
			return fmt.Errorf("send a key %v after the start: %w", event.At, err)
		}
	}
	return nil
}

// sendEvent sends the window one key going down or coming up, and returns the display's refusal of it.
func (w *Window) sendEvent(event Event) error {
	keycode, ok := w.keycodes[event.Keysym]
	if !ok {
		return fmt.Errorf("the display's keyboard has no key for keysym %#x", event.Keysym)
	}
	body := xproto.KeyPressEvent{
		Detail: keycode,
		// Ebitengine drops a key press that is no newer than the key's last one, also from an earlier sender.
		Time:       xproto.Timestamp(time.Now().UnixMilli()),
		Root:       w.root,
		Event:      w.id,
		SameScreen: true,
	}
	content, mask := body.Bytes(), uint32(xproto.EventMaskKeyPress)
	if !event.Down {
		content, mask = xproto.KeyReleaseEvent(body).Bytes(), xproto.EventMaskKeyRelease
	}
	return xproto.SendEventChecked(w.conn, false, w.id, mask, string(content)).Check()
}

// find sets the window to the visible one of process pid, and waits up to timeout for it to appear.
func (w *Window) find(pid int, timeout time.Duration) error {
	const name = "_NET_WM_PID"
	atom, err := xproto.InternAtom(w.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return fmt.Errorf("look up %s: %w", name, err)
	}
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(searchInterval) {
		if id, ok := w.findBelow(w.root, atom.Atom, uint32(pid)); ok {
			w.id = id
			return nil
		}
	}
	return fmt.Errorf("process %d showed no window within %v", pid, timeout)
}

// findBelow returns the visible window below parent whose property pidAtom holds pid.
// Windows that vanish during the search are passed over.
func (w *Window) findBelow(parent xproto.Window, pidAtom xproto.Atom, pid uint32) (xproto.Window, bool) {
	tree, err := xproto.QueryTree(w.conn, parent).Reply()
	if err != nil {
		return 0, false
	}
	for _, child := range tree.Children {
		property, err := xproto.GetProperty(w.conn, false, child, pidAtom, xproto.AtomCardinal, 0, 1).Reply()
		if err == nil && len(property.Value) == 4 && xgb.Get32(property.Value) == pid {
			attributes, err := xproto.GetWindowAttributes(w.conn, child).Reply()
			if err == nil && attributes.MapState == xproto.MapStateViewable {
				return child, true
			}
		}
		if id, ok := w.findBelow(child, pidAtom, pid); ok {
			return id, true
		}
	}
	return 0, false
}

// loadKeycodes reads which of the display keyboard's keys gives each keysym without Shift.
func (w *Window) loadKeycodes() error {
	setup := xproto.Setup(w.conn)
	count := byte(setup.MaxKeycode - setup.MinKeycode + 1)
	mapping, err := xproto.GetKeyboardMapping(w.conn, setup.MinKeycode, count).Reply()
	if err != nil {
		return fmt.Errorf("read the keyboard mapping: %w", err)
	}
	w.keycodes = map[xproto.Keysym]xproto.Keycode{}
	width := int(mapping.KeysymsPerKeycode)
	for i := range int(count) {
		unshifted := mapping.Keysyms[i*width]
		if _, known := w.keycodes[unshifted]; !known {
			w.keycodes[unshifted] = setup.MinKeycode + xproto.Keycode(i)
		}
	}
	return nil
}
