package session

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

var errServerDisconnected = errors.New("session: connection to the server lost")

// Client is a control connection to the server.
type Client struct {
	conn net.Conn

	wmu     sync.Mutex
	mu      sync.Mutex
	nextID  int64
	pending map[int64]chan Response
	err     error
	closed  chan struct{}
}

// Connect connects to the server, starting one in the background when
// none runs.
func Connect() (*Client, error) {
	conn, err := connectOrSpawn()
	if err != nil {
		return nil, err
	}
	return newClient(conn), nil
}

// ConnectExisting connects to an already running session server without
// spawning one. Hook callbacks use this so running an agent outside Gosthy
// exits immediately.
func ConnectExisting() (*Client, error) {
	conn, err := net.DialTimeout("unix", SocketPath(), 200*time.Millisecond)
	if err != nil {
		return nil, err
	}
	return newClient(conn), nil
}

func newClient(conn net.Conn) *Client {
	c := &Client{conn: conn, pending: map[int64]chan Response{}, closed: make(chan struct{})}
	go c.read()
	return c
}

// Executable returns the path of the running executable and when it was
// modified last.
func Executable() (string, time.Time) {
	exe, err := os.Executable()
	if err != nil {
		return "", time.Time{}
	}
	if p, linkErr := filepath.EvalSymlinks(exe); linkErr == nil {
		exe = p
	}
	st, err := os.Stat(exe)
	if err != nil {
		return exe, time.Time{}
	}
	return exe, st.ModTime()
}

// ExecutableDigest returns the SHA-256 digest of an executable, or an empty
// string if the file cannot be read.
func ExecutableDigest(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, f); err != nil {
		return ""
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// Restart shuts the server down, ending its sessions, waits for it to
// exit, and connects to a new one.
func (c *Client) Restart(pid int) (*Client, error) {
	defer c.Close()
	if err := c.Shutdown(); err != nil {
		return nil, fmt.Errorf("session: requesting shutdown: %w", err)
	}
	select {
	case <-c.Closed():
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("session: server process %d did not close its connection after shutdown", pid)
	}
	return Connect()
}

// Closed is closed once the connection to the server is lost.
func (c *Client) Closed() <-chan struct{} { return c.closed }

func (c *Client) read() {
	r := bufio.NewReaderSize(c.conn, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			c.mu.Lock()
			c.err = err
			for id, ch := range c.pending {
				ch <- Response{ID: id, Error: "connection to the server lost"}
				delete(c.pending, id)
			}
			c.mu.Unlock()
			close(c.closed)
			return
		}
		var res Response
		if json.Unmarshal(line, &res) != nil {
			continue
		}
		c.mu.Lock()
		ch := c.pending[res.ID]
		delete(c.pending, res.ID)
		c.mu.Unlock()
		if ch != nil {
			ch <- res
		}
	}
}

// call sends a request and decodes the response's data into out.
func (c *Client) call(req Request, out any) error {
	ch := make(chan Response, 1)
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return errServerDisconnected
	}
	c.nextID++
	req.ID = c.nextID
	c.pending[req.ID] = ch
	c.mu.Unlock()
	b, _ := json.Marshal(req)
	c.wmu.Lock()
	c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := c.conn.Write(append(b, '\n'))
	c.wmu.Unlock()
	if err != nil {
		c.conn.Close()
		return err
	}
	var res Response
	select {
	case res = <-ch:
	case <-time.After(15 * time.Second):
		c.mu.Lock()
		delete(c.pending, req.ID)
		c.mu.Unlock()
		return fmt.Errorf("session: %s timed out", req.Op)
	}
	if res.Error != "" {
		return errors.New(res.Error)
	}
	if out != nil && len(res.Data) > 0 {
		return json.Unmarshal(res.Data, out)
	}
	return nil
}

func (c *Client) Hello() (h Hello, err error) {
	err = c.call(Request{Op: "hello"}, &h)
	return
}

func (c *Client) List() (s []SessionInfo, err error) {
	err = c.call(Request{Op: "list"}, &s)
	return
}

func (c *Client) Create(o CreateOptions) (s SessionInfo, err error) {
	err = c.call(Request{Op: "create", Create: &o}, &s)
	return
}

func (c *Client) Kill(sid string) error { return c.call(Request{Op: "kill", SID: sid}, nil) }

func (c *Client) Resize(sid string, cols, rows int) error {
	return c.call(Request{Op: "resize", SID: sid, Cols: cols, Rows: rows}, nil)
}

func (c *Client) ReportAgentEvent(sid string, ev AgentEvent) error {
	return c.call(Request{Op: "agentEvent", SID: sid, Agent: &ev}, nil)
}

func (c *Client) Layout() (json.RawMessage, error) {
	var l json.RawMessage
	err := c.call(Request{Op: "getLayout"}, &l)
	return l, err
}

func (c *Client) SetLayout(l json.RawMessage) error {
	return c.call(Request{Op: "setLayout", Layout: l}, nil)
}

func (c *Client) Shutdown() error { return c.call(Request{Op: "shutdown"}, nil) }

func (c *Client) Close() error { return c.conn.Close() }

// Stream is a session attached to, for a terminal's Conn: it attaches
// once it knows the size of the screen, from the first Resize, or after
// a moment at the size it had last.
type Stream struct {
	c           *Client
	sid         string
	attachMu    sync.Mutex // serializes attaches and resize requests
	writeMu     sync.Mutex
	mu          sync.Mutex
	cond        *sync.Cond
	conn        net.Conn
	err         error
	done        chan struct{}
	cursorShape atomic.Int32
	// cols and rows are the terminal's size; sentCols and sentRows the
	// size the server was told last.
	cols, rows         int
	sentCols, sentRows int

	// OnData, when set, is called with the size of what the session
	// prints, from the reading goroutine.
	OnData func(n int)
}

// Stream returns a stream of the session sid, which attaches lazily.
func (c *Client) Stream(sid string, cols, rows int) *Stream {
	return c.StreamWithCursor(sid, cols, rows, 0)
}

func (c *Client) StreamWithCursor(sid string, cols, rows, cursorShape int) *Stream {
	s := &Stream{c: c, sid: sid, cols: cols, rows: rows, done: make(chan struct{})}
	s.SetCursorShape(cursorShape)
	s.cond = sync.NewCond(&s.mu)
	time.AfterFunc(400*time.Millisecond, func() { s.attach() })
	return s
}

// SetCursorShape sets the DECSCUSR parameter, 1 to 6, that sets the cursor's
// shape and blinking after the next attach.
func (s *Stream) SetCursorShape(shape int) { s.cursorShape.Store(int32(shape)) }

// attach connects at the terminal's current size, or updates an existing attach.
func (s *Stream) attach() error {
	s.attachMu.Lock()
	defer s.attachMu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		conn, err := s.conn, s.err
		cols, rows := s.cols, s.rows
		sameSize := cols == s.sentCols && rows == s.sentRows
		s.mu.Unlock()
		select {
		case <-s.done:
			return io.EOF
		default:
		}
		if err != nil {
			return err
		}
		if conn != nil {
			if sameSize {
				return nil
			}
			if resizeErr := s.c.Resize(s.sid, cols, rows); resizeErr != nil {
				return resizeErr
			}
			s.mu.Lock()
			s.sentCols, s.sentRows = cols, rows
			s.mu.Unlock()
			return nil
		}

		select {
		case <-s.c.Closed():
			return s.setConnection(nil, cols, rows, errServerDisconnected)
		default:
		}
		conn, err = s.dial(cols, rows, time.Now().Add(min(2*time.Second, time.Until(deadline))))
		if err == nil || errors.Is(err, ErrSessionEnded) || time.Now().After(deadline) {
			return s.setConnection(conn, cols, rows, err)
		}
		select {
		case <-s.done:
			return io.EOF
		case <-s.c.Closed():
			return s.setConnection(nil, cols, rows, errServerDisconnected)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (s *Stream) dial(cols, rows int, deadline time.Time) (net.Conn, error) {
	d := net.Dialer{Deadline: deadline}
	conn, err := d.Dial("unix", s.c.conn.RemoteAddr().String())
	if err != nil {
		return nil, err
	}
	conn.SetDeadline(deadline)
	b, _ := json.Marshal(Attach{
		Op: "attach", SID: s.sid, Cols: cols, Rows: rows,
		CursorShape: int(s.cursorShape.Load()),
	})
	if _, err = conn.Write(append(b, '\n')); err == nil {
		err = readOK(conn)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})
	return conn, nil
}

func (s *Stream) setConnection(conn net.Conn, cols, rows int, err error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.done:
		if conn != nil {
			conn.Close()
		}
		return io.EOF
	default:
	}
	s.conn, s.sentCols, s.sentRows, s.err = conn, cols, rows, err
	s.cond.Broadcast()
	return err
}

// readOK reads the server's answer to an attach, a byte at a time so as
// to read nothing past it.
func readOK(conn net.Conn) error {
	var line []byte
	b := make([]byte, 1)
	for {
		if _, err := conn.Read(b); err != nil {
			return err
		}
		if b[0] == '\n' {
			break
		}
		line = append(line, b[0])
		if len(line) > 4096 {
			return errors.New("session: bad answer")
		}
	}
	var res struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(line, &res); err != nil {
		return err
	}
	if !res.OK {
		if res.Error == sessionEndedMessage {
			return ErrSessionEnded
		}
		return errors.New(res.Error)
	}
	return nil
}

func (s *Stream) wait() (net.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		select {
		case <-s.done:
			return nil, io.EOF
		default:
		}
		if s.conn != nil || s.err != nil {
			return s.conn, s.err
		}
		s.cond.Wait()
	}
}

func (s *Stream) Read(p []byte) (int, error) {
	for {
		conn, err := s.wait()
		if err != nil {
			return 0, err
		}
		n, err := conn.Read(p)
		if n > 0 && s.OnData != nil {
			s.OnData(n)
		}
		if err == nil {
			return n, nil
		}
		s.detach(conn)
		if n > 0 {
			go s.attach()
			return n, nil
		}
		s.attach()
	}
}

// Err returns the reason an attach stopped permanently, if any.
func (s *Stream) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *Stream) Write(p []byte) (int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	written := 0
	for written < len(p) {
		conn, err := s.wait()
		if err != nil {
			return written, err
		}
		n, err := conn.Write(p[written:])
		written += n
		if err != nil {
			s.detach(conn)
			s.attach()
		}
	}
	return written, nil
}

func (s *Stream) detach(conn net.Conn) {
	s.mu.Lock()
	if s.conn == conn {
		s.conn = nil
	}
	s.mu.Unlock()
	conn.Close()
}

// Resize tells the session the size of the screen, attaching first.
func (s *Stream) Resize(cols, rows int) error {
	s.mu.Lock()
	s.cols, s.rows = cols, rows
	s.mu.Unlock()
	return s.attach()
}

// Close detaches; the session goes on.
func (s *Stream) Close() error {
	s.mu.Lock()
	select {
	case <-s.done:
		s.mu.Unlock()
		return nil
	default:
		close(s.done)
	}
	conn := s.conn
	s.cond.Broadcast()
	s.mu.Unlock()
	if conn != nil {
		return conn.Close()
	}
	return nil
}

// Size returns the size the session was last given.
func (s *Stream) Size() (cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cols, s.rows
}
