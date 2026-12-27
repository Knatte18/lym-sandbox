// Package control lets one program at a time read a running game and steer it over a Unix socket.
//
// Each side sends one JSON message per line.
// The game takes the commands and sends its state without ever waiting for the other program.
package control

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"net"
	"os"
	"syscall"
	"time"
)

const (
	// queueLength is how many messages may wait in each direction.
	queueLength = 64
	// maxMessageBytes is the longest message a client may send, its line end included.
	maxMessageBytes = 4096
	acceptRetry     = 100 * time.Millisecond
)

// ErrInUse means another program answers on the socket.
var ErrInUse = errors.New("the socket is in use")

var errTooLong = fmt.Errorf("the message is longer than %d bytes", maxMessageBytes)

// Server is an open socket and the client it serves. Its methods are for one goroutine.
type Server struct {
	listener net.Listener
	// ctx is done once the server is closed.
	ctx      context.Context
	cancel   context.CancelFunc
	commands chan Command
	// client is the one that connected last, also after it has left, and nil before the first.
	client *client
}

// client is one connection and the messages that wait to be written to it.
type client struct {
	conn     net.Conn
	messages chan any
	// replies hands a message over to the writer without queueing it.
	replies chan any
	// stopped is closed once nothing more is written.
	stopped chan struct{}
}

// Listen opens a socket at path that only the user of this process can connect to.
// It replaces a socket there that nobody answers on, and leaves any other file as it is.
func Listen(path string) (*Server, error) {
	if err := removeLeftover(path); err != nil {
		return nil, fmt.Errorf("open the socket %s: %w", path, err)
	}
	config := net.ListenConfig{Control: func(_, _ string, conn syscall.RawConn) error {
		var modeErr error
		// Linux gives the socket file the mode of the unbound socket, so there is no moment with a wider one.
		err := conn.Control(func(descriptor uintptr) { modeErr = syscall.Fchmod(int(descriptor), 0o600) })
		return errors.Join(err, modeErr)
	}}
	listener, err := config.Listen(context.Background(), "unix", path)
	if err != nil {
		return nil, fmt.Errorf("open the socket: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{listener: listener, ctx: ctx, cancel: cancel, commands: make(chan Command, queueLength)}
	go s.serveClients()
	return s, nil
}

// Close ends the connection and removes the socket file.
func (s *Server) Close() error {
	s.cancel()
	return s.listener.Close()
}

// Receive returns the commands that have come since the last call, the oldest first.
func (s *Server) Receive() []Command {
	var commands []Command
	for range queueLength {
		select {
		case command := <-s.commands:
			if command.Action == Connected {
				s.client = command.client
			}
			commands = append(commands, command)
		default:
			return commands
		}
	}
	return commands
}

// Send gives the client the state of the game, and ends the connection of a client that reads too slowly.
func (s *Server) Send(snapshot Snapshot) {
	if s.client != nil {
		s.client.send(newStateMessage(snapshot))
	}
}

// SendFrame gives the client img as a PNG picture and returns without waiting for it to be encoded.
// The caller leaves img unchanged from then on.
func (s *Server) SendFrame(img image.Image) {
	if s.client != nil {
		s.client.send(picture{img})
	}
}

// picture is a queued image that still has to be encoded before it is written.
type picture struct{ img image.Image }

// message returns the picture as the message to write, which is an errorMessage when it cannot be encoded.
func (p picture) message() any {
	var content bytes.Buffer
	if err := png.Encode(&content, p.img); err != nil {
		return errorMessage{Type: "error", Error: err.Error()}
	}
	return frameMessage{Type: "frame", PNG: content.Bytes()}
}

// serveClients serves one client after the other until the server is closed.
func (s *Server) serveClients() {
	for {
		conn, err := s.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(acceptRetry)
			continue
		}
		s.serve(conn)
	}
}

// serve passes the commands of one client on until its connection ends.
func (s *Server) serve(conn net.Conn) {
	defer conn.Close()
	defer context.AfterFunc(s.ctx, func() { conn.Close() })()
	c := &client{conn: conn, messages: make(chan any, queueLength), replies: make(chan any), stopped: make(chan struct{})}
	left := make(chan struct{})
	go c.write(left)
	// A client that has only stopped sending is still owed its replies, so the connection stays open for the writer.
	defer func() {
		close(left)
		<-c.stopped
	}()

	command := Command{Action: Connected, client: c}
	lines := bufio.NewReaderSize(conn, maxMessageBytes)
	for {
		select {
		case s.commands <- command:
		case <-s.ctx.Done():
			return
		}
		var err error
		if command, err = c.nextCommand(lines); err != nil {
			return
		}
	}
}

// nextCommand returns the next command in lines, and answers each message before it that cannot be read.
func (c *client) nextCommand(lines *bufio.Reader) (Command, error) {
	for {
		line, err := readLine(lines)
		if err != nil && !errors.Is(err, errTooLong) {
			return Command{}, err
		}
		var command Command
		if err == nil {
			command, err = parseCommand(line)
		}
		if err == nil {
			return command, nil
		}
		// Waiting here holds back the client's next line, where queueing would drop a client that reads in time.
		select {
		case c.replies <- errorMessage{Type: "error", Error: err.Error()}:
		case <-c.stopped:
			return Command{}, net.ErrClosed
		}
	}
}

// send queues message, and ends the connection when the queue is full.
func (c *client) send(message any) {
	select {
	case c.messages <- message:
	default:
		c.conn.Close()
	}
}

// write writes the replies and the queued messages until the client takes no more.
// Once left is closed, it writes the messages that are already queued and returns.
func (c *client) write(left <-chan struct{}) {
	defer close(c.stopped)
	encoder := json.NewEncoder(c.conn)
	encode := func(message any) bool {
		// A picture is encoded here, so that the queue bounds the ones asked for and keeps their order.
		if queued, isPicture := message.(picture); isPicture {
			message = queued.message()
		}
		err := encoder.Encode(message)
		if err != nil {
			c.conn.Close()
		}
		return err == nil
	}
	for {
		select {
		case message := <-c.messages:
			if !encode(message) {
				return
			}
		case message := <-c.replies:
			if !encode(message) {
				return
			}
		case <-left:
			for range len(c.messages) {
				if !encode(<-c.messages) {
					return
				}
			}
			return
		}
	}
}

// readLine returns the next whole line, which stays valid until the next read.
// For a line longer than a message may be, it reads past that line and returns none.
func readLine(lines *bufio.Reader) ([]byte, error) {
	line, err := lines.ReadSlice('\n')
	if !errors.Is(err, bufio.ErrBufferFull) {
		return line, err
	}
	for errors.Is(err, bufio.ErrBufferFull) {
		_, err = lines.ReadSlice('\n')
	}
	if err != nil {
		return nil, err
	}
	return nil, errTooLong
}

// removeLeftover removes a socket at path that nobody answers on, and leaves any other file as it is.
func removeLeftover(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode().Type() != fs.ModeSocket {
		return errors.New("a file that is not a socket has that name")
	}
	conn, err := net.Dial("unix", path)
	if err == nil {
		conn.Close()
		return ErrInUse
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	return os.Remove(path)
}
