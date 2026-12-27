// control_test.go tests the connection from a client's side of a real socket, and which files the socket may replace.

package control_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knatte18/lym-test/snake/game/control"
	"github.com/Knatte18/lym-test/snake/game/rules"
)

// patience is how long a test waits for something that should come at once.
const patience = 20 * time.Second

// firstCell is a rules.Random that always picks the first empty cell.
type firstCell struct{}

// IntN implements rules.Random.
func (firstCell) IntN(int) int { return 0 }

// listen returns a server on a new socket, and the socket's path.
func listen(t *testing.T) (*control.Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s")
	server, err := control.Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	return server, path
}

// connect returns a new connection to the socket at path, whose reads and writes fail after patience.
func connect(t *testing.T, path string) (net.Conn, *bufio.Reader) {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(patience)); err != nil {
		t.Fatal(err)
	}
	return conn, bufio.NewReader(conn)
}

// send writes lines to conn, each with a line end.
func send(t *testing.T, conn net.Conn, lines ...string) {
	t.Helper()
	if _, err := conn.Write([]byte(strings.Join(lines, "\n") + "\n")); err != nil {
		t.Fatal(err)
	}
}

// receive waits for commands and checks that they are want, given as actions and directions.
func receive(t *testing.T, server *control.Server, want ...control.Command) {
	t.Helper()
	var got []control.Command
	for deadline := time.Now().Add(patience); len(got) < len(want); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("got %d commands; want %d", len(got), len(want))
		}
		got = append(got, server.Receive()...)
	}
	for i, command := range got {
		if i >= len(want) || command.Action != want[i].Action || command.Direction != want[i].Direction {
			t.Fatalf("command %d = action %v, direction %v; want %v", i, command.Action, command.Direction, want)
		}
	}
}

// expect reads one line and checks that it holds the same JSON as want.
func expect(t *testing.T, lines *bufio.Reader, want string) {
	t.Helper()
	line, err := lines.ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var gotValue, wantValue any
	if err := errors.Join(json.Unmarshal(line, &gotValue), json.Unmarshal([]byte(want), &wantValue)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("message = %s; want %s", line, want)
	}
}

// expectError reads one line and checks that it is the error reply to message, and that it names no Go type.
func expectError(t *testing.T, lines *bufio.Reader, message string) {
	t.Helper()
	var reply struct{ Type, Error string }
	line, err := lines.ReadBytes('\n')
	if err := errors.Join(err, json.Unmarshal(line, &reply)); err != nil {
		t.Fatal(err)
	}
	if reply.Type != "error" || reply.Error == "" || strings.Contains(reply.Error, "Go ") {
		t.Errorf("reply to %.40q = %s; want an error without a Go type", message, line)
	}
}

// expectFrame reads one line and checks that it holds want as a PNG picture.
func expectFrame(t *testing.T, lines *bufio.Reader, want *image.RGBA) {
	t.Helper()
	var reply struct {
		Type string
		PNG  []byte
	}
	line, err := lines.ReadBytes('\n')
	if err := errors.Join(err, json.Unmarshal(line, &reply)); err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(reply.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if reply.Type != "frame" || got.Bounds() != want.Bounds() {
		t.Fatalf("reply = type %q, bounds %v; want a frame with bounds %v", reply.Type, got.Bounds(), want.Bounds())
	}
	for i := range want.Pix {
		x, y := i/4%want.Rect.Dx(), i/4/want.Rect.Dx()
		if pixel := color.RGBAModel.Convert(got.At(x, y)); pixel != want.At(x, y) {
			t.Fatalf("pixel (%d,%d) = %v; want %v", x, y, pixel, want.At(x, y))
		}
	}
}

func TestClientReadsAndSteersTheGame(t *testing.T) {
	t.Parallel()
	server, path := listen(t)
	if info, err := os.Stat(path); err != nil || info.Mode() != fs.ModeSocket|0o600 {
		t.Errorf("mode of the socket file = %v, %v; want a socket with 0600", info.Mode(), err)
	}
	settings := rules.Settings{Width: 6, Height: 5, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.5}
	game := rules.NewGame(settings, firstCell{})
	server.Send(control.Snapshot{Game: game})

	conn, lines := connect(t, path)
	receive(t, server, control.Command{Action: control.Connected})
	server.Send(control.Snapshot{Game: game, HighScore: 9, FramesPerSecond: 60})
	expect(t, lines, `{"type": "state", "step": 0, "status": "waiting",
		"board": [["food", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "body", "body", "head", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"]],
		"snake": [{"x": 4, "y": 2}, {"x": 3, "y": 2}, {"x": 2, "y": 2}], "direction": "right", "turns": [],
		"config": {"width": 6, "height": 5, "start_speed": 8, "top_speed": 16, "speed_growth": 0.5},
		"speed": 8, "score": 0, "high_score": 9, "frames_per_second": 60}`)

	send(t, conn, `{"type": "turn", "direction": "up"}`, `{"type": "turn", "direction": "right"}`)
	receive(t, server, control.Command{Action: control.Turn, Direction: rules.Up},
		control.Command{Action: control.Turn, Direction: rules.Right})
	// The steps lead up and then twice to the right, where the last one hits the wall.
	game = game.Turn(rules.Up).Turn(rules.Right).Step(firstCell{})
	server.Send(control.Snapshot{Game: game, HighScore: 9, FramesPerSecond: 58})
	expect(t, lines, `{"type": "state", "step": 1, "status": "running",
		"board": [["food", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "head", "empty"],
			["empty", "empty", "empty", "body", "body", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"]],
		"snake": [{"x": 4, "y": 1}, {"x": 4, "y": 2}, {"x": 3, "y": 2}], "direction": "up", "turns": ["right"],
		"config": {"width": 6, "height": 5, "start_speed": 8, "top_speed": 16, "speed_growth": 0.5},
		"speed": 8, "score": 0, "high_score": 9, "frames_per_second": 58}`)
	server.Send(control.Snapshot{Game: game.Step(firstCell{}).Step(firstCell{}), HighScore: 9, FramesPerSecond: 58})
	expect(t, lines, `{"type": "state", "step": 3, "status": "over", "death": "wall",
		"board": [["food", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "body", "head"],
			["empty", "empty", "empty", "empty", "body", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"],
			["empty", "empty", "empty", "empty", "empty", "empty"]],
		"snake": [{"x": 5, "y": 1}, {"x": 4, "y": 1}, {"x": 4, "y": 2}], "direction": "right", "turns": [],
		"config": {"width": 6, "height": 5, "start_speed": 8, "top_speed": 16, "speed_growth": 0.5},
		"speed": 8, "score": 0, "high_score": 9, "frames_per_second": 58}`)

	unreadable := []string{"up", "", "[]", `{"type": 5}`, `{"type": "turn"}`, `{"type": "jump"}`, `{"type": "pause"} {}`,
		strings.Repeat("x", 100_000)}
	// The second batch gets far more replies than may wait in a queue, before any of them is read.
	for _, batch := range [][]string{unreadable, slices.Repeat([]string{"up"}, 500)} {
		send(t, conn, batch...)
		for _, message := range batch {
			expectError(t, lines, message)
		}
	}
	send(t, conn, `{"type": "pause"}`, `{"type": "resume"}`, `{"type": "new_game"}`, `{"type": "frame"}`, `{"type": "quit"}`)
	receive(t, server, control.Command{Action: control.Pause}, control.Command{Action: control.Resume},
		control.Command{Action: control.NewGame}, control.Command{Action: control.Frame}, control.Command{Action: control.Quit})
	frame := image.NewRGBA(image.Rect(0, 0, 3, 2))
	frame.SetRGBA(2, 1, color.RGBA{G: 0xff, A: 0xff})
	server.SendFrame(frame)
	expectFrame(t, lines, frame)

	conn.Close()
	// A server that closed at once would still get the reply out now and then, so several clients try.
	for range 10 {
		conn, lines = connect(t, path)
		receive(t, server, control.Command{Action: control.Connected})
		send(t, conn, "up")
		if err := conn.(*net.UnixConn).CloseWrite(); err != nil {
			t.Fatal(err)
		}
		expectError(t, lines, "up")
	}

	_, lines = connect(t, path)
	receive(t, server, control.Command{Action: control.Connected})
	server.Send(control.Snapshot{Game: game})
	if _, err := lines.ReadBytes('\n'); err != nil {
		t.Errorf("the next client got no state: %v", err)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the socket file after Close: %v", err)
	}
}

func TestSlowClientIsDropped(t *testing.T) {
	t.Parallel()
	server, path := listen(t)
	slow, _ := connect(t, path)
	receive(t, server, control.Command{Action: control.Connected})
	game := rules.NewGame(rules.Settings{Width: 100, Height: 100, StartSpeed: 8, TopSpeed: 16}, firstCell{})
	// More than the socket's own buffer and the queue hold. A Send that waited for the client would never return.
	for range 500 {
		server.Send(control.Snapshot{Game: game})
	}
	// The next client is served only once the slow one has been dropped, although that one keeps its end open.
	connect(t, path)
	receive(t, server, control.Command{Action: control.Connected})
	if _, err := slow.Write([]byte("{}\n")); err == nil {
		t.Error("the slow client can still write")
	}
}

func TestListenReplacesOnlyALeftoverSocket(t *testing.T) {
	t.Parallel()
	server, used := listen(t)
	if _, err := control.Listen(used); !errors.Is(err, control.ErrInUse) {
		t.Errorf("Listen on a socket in use = %v; want ErrInUse", err)
	}
	connect(t, used)
	// The first is Listen's own look at the socket.
	receive(t, server, control.Command{Action: control.Connected}, control.Command{Action: control.Connected})

	leftover := filepath.Join(t.TempDir(), "s")
	old, err := net.ListenUnix("unix", &net.UnixAddr{Name: leftover, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	old.SetUnlinkOnClose(false)
	old.Close()
	replaced, err := control.Listen(leftover)
	if err != nil {
		t.Fatalf("Listen on a leftover socket = %v", err)
	}
	defer replaced.Close()
	connect(t, leftover)
	receive(t, replaced, control.Command{Action: control.Connected})

	file := filepath.Join(t.TempDir(), "s")
	if err := os.WriteFile(file, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := control.Listen(file); err == nil {
		t.Error("Listen on an ordinary file gave no error")
	}
	if content, err := os.ReadFile(file); err != nil || string(content) != "mine" {
		t.Errorf("the ordinary file holds %q, %v", content, err)
	}
}
