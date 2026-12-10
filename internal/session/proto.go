// Package session is Gosthy's session server and its client.
//
// The server owns the pseudo-terminals: shells keep running when the app
// quits, and the next launch attaches to them again, with what they printed
// replayed. The app talks to it over a Unix socket: a control connection of
// JSON lines (requests and their responses), and one connection per
// attached session that carries the terminal's bytes both ways.
package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ProtocolVersion changes whenever the wire protocol does.
const ProtocolVersion = 1

// Agent states reported by installed AI agent session hooks.
const (
	AgentStateIdle      = ""
	AgentStateWorking   = "working"
	AgentStateAttention = "attention"
	AgentStateDone      = "done"
)

// AgentEvent reports an AI coding agent's lifecycle state for a session.
type AgentEvent struct {
	Agent  string    `json:"agent"`
	State  string    `json:"state"`
	Detail string    `json:"detail,omitempty"`
	Title  string    `json:"title,omitempty"`
	At     time.Time `json:"at,omitzero"`
}

const sessionEndedMessage = "no such session"

// ErrSessionEnded means the server no longer has a live session for an attach.
var ErrSessionEnded = errors.New(sessionEndedMessage)

// ProcessName is the session server process name, as pgrep and Activity
// Monitor show it. MyGo names the GUI executable after mygo.json "name"
// ("Gosthy"), which keeps the macOS bundle Gosthy.app; Spawn runs a helper
// of this name so the daemon is "Gosthy Server". It is 13 bytes, which fits
// in macOS p_comm (15 visible characters; the 16th is the trailing NUL).
const ProcessName = "Gosthy Server"

// IsProcessName reports whether base is the session server's process name.
// On Unix that is exactly "Gosthy Server" (pgrep is case-sensitive; the GUI
// binary in Gosthy.app is "Gosthy"). On Windows the .exe suffix and letter
// case are ignored.
func IsProcessName(base string) bool {
	if runtime.GOOS == "windows" {
		if ext := filepath.Ext(base); strings.EqualFold(ext, ".exe") {
			base = strings.TrimSuffix(base, ext)
		}
		return strings.EqualFold(base, ProcessName)
	}
	return base == ProcessName
}

// Request is a line of the control connection, from the client.
type Request struct {
	ID     int64           `json:"id"`
	Op     string          `json:"op"`
	SID    string          `json:"sid,omitempty"`
	Cols   int             `json:"cols,omitempty"`
	Rows   int             `json:"rows,omitempty"`
	Create *CreateOptions  `json:"create,omitempty"`
	Layout json.RawMessage `json:"layout,omitempty"`
	Agent  *AgentEvent     `json:"agent,omitempty"`
}

// Response answers the Request with the same ID.
type Response struct {
	ID    int64           `json:"id"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// CreateOptions start a session.
type CreateOptions struct {
	// Command runs instead of the user's login shell.
	Command []string `json:"command,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Env     []string `json:"env,omitempty"`
	Cols    int      `json:"cols,omitempty"`
	Rows    int      `json:"rows,omitempty"`
	// Scrollback is how many bytes of output the session keeps above its
	// screen. Zero uses the server's default.
	Scrollback int `json:"scrollback,omitempty"`
}

// SessionInfo describes a session and what runs in it now.
type SessionInfo struct {
	ID      string    `json:"id"`
	PID     int       `json:"pid"`
	Shell   string    `json:"shell"`
	Created time.Time `json:"created"`
	// Program is the name of the program in the foreground, and Args its
	// arguments; Idle tells that it is the shell itself, at its prompt.
	Program string   `json:"program"`
	Args    []string `json:"args,omitempty"`
	Idle    bool     `json:"idle"`
	// Dir is the working directory of the program in the foreground.
	Dir string `json:"dir"`
	// Title is the last title a program set (OSC 0, OSC 2).
	Title        string    `json:"title,omitempty"`
	LastOutput   time.Time `json:"lastOutput"`
	LastInput    time.Time `json:"lastInput"`
	Output       uint64    `json:"output"`
	Bells        int       `json:"bells"`
	Exited       bool      `json:"exited"`
	ExitCode     int       `json:"exitCode"`
	Attached     int       `json:"attached"`
	Cols         int       `json:"cols"`
	Rows         int       `json:"rows"`
	Agent        string    `json:"agent,omitempty"`
	AgentState   string    `json:"agentState,omitempty"`
	AgentDetail  string    `json:"agentDetail,omitempty"`
	AgentTitle   string    `json:"agentTitle,omitempty"`
	AgentUpdated time.Time `json:"agentUpdated,omitzero"`
}

// Hello is the server's answer to "hello".
type Hello struct {
	Version int `json:"version"`
	// BuildVersion is the Gosthy version of the running server process.
	// Empty when an older server cannot report it.
	BuildVersion string `json:"buildVersion,omitempty"`
	// Dev marks a server built from source, as `mygo dev` and `go run` do.
	// Empty on a release build and on a server too old to report it.
	Dev     bool      `json:"dev,omitempty"`
	PID     int       `json:"pid"`
	Started time.Time `json:"started"`
	Host    HostInfo  `json:"host"`
	// Exe, ExeTime and ExeDigest describe the executable at server startup.
	Exe       string    `json:"exe,omitempty"`
	ExeTime   time.Time `json:"exeTime,omitzero"`
	ExeDigest string    `json:"exeDigest,omitempty"`
}

// HostInfo describes the machine the server runs on.
type HostInfo struct {
	Name   string `json:"name"`
	Model  string `json:"model"`
	Chip   string `json:"chip"`
	Memory uint64 `json:"memory"`
	OS     string `json:"os"`
	User   string `json:"user"`
	Home   string `json:"home"`
	// Portable tells a machine with a battery, as a laptop, where the
	// model does not.
	Portable bool `json:"portable,omitempty"`
}

// Attach is the first line of a connection attaching to a session.
type Attach struct {
	Op   string `json:"op"` // "attach"
	SID  string `json:"sid"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
	// CursorShape is the DECSCUSR parameter, 1 to 6, of the client's cursor.
	CursorShape int `json:"cursorShape,omitzero"`
}

// Dir returns the directory of the server's state and saved layout.
func Dir() string {
	if d := os.Getenv("GOSTHY_DIR"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "Gosthy")
}

// PrepareDirs creates the state, run, bin, and log directories, private to
// the user. Existing directories are tightened too: MyGo may create the
// state root with its broader default before the server first runs.
func PrepareDirs() error {
	for _, dir := range []string{Dir(), RunDir(), BinDir(), TmpDir(), LogDir()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		// Windows has no Unix mode bits; the call still clears read-only.
		_ = os.Chmod(dir, 0o700)
	}
	return nil
}

// RunDir holds the socket and the server's lock files.
func RunDir() string { return filepath.Join(Dir(), "run") }

// BinDir holds the named server executable.
func BinDir() string { return filepath.Join(Dir(), "bin") }

// TmpDir holds downloaded updates and other state that survives a
// relaunch until the app consumes it.
func TmpDir() string { return filepath.Join(Dir(), "tmp") }

// LogDir holds the server's log: the user's Logs directory on macOS, and a
// logs directory beside the state elsewhere. GOSTHY_LOG_DIR overrides it,
// as tests and portable installs need.
func LogDir() string {
	if dir := os.Getenv("GOSTHY_LOG_DIR"); dir != "" {
		return dir
	}
	if runtime.GOOS == "darwin" {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Logs", filepath.Base(Dir()))
		}
	}
	return filepath.Join(Dir(), "logs")
}

// AppLogPath returns the application's log file.
func AppLogPath() string { return filepath.Join(LogDir(), "app.log") }

// LogPath returns the server's log file.
func LogPath() string { return filepath.Join(LogDir(), "server.log") }

// SocketPath returns the path of the server's socket: in RunDir, unless that
// is too long a path for a socket, then in the temporary directory.
func SocketPath() string {
	p := filepath.Join(RunDir(), "server.sock")
	if len(p) < 100 {
		return p
	}
	h := fnv.New32a()
	h.Write([]byte(p))
	name := fmt.Sprintf("gosthy-%x.sock", h.Sum32())
	if uid := os.Getuid(); uid >= 0 { // Windows has none, and a temporary directory per user
		name = fmt.Sprintf("gosthy-%d-%x.sock", uid, h.Sum32())
	}
	return filepath.Join(os.TempDir(), name)
}
