// Gosthy is a local-only terminal of sessions and split panes, in MyGo's
// native UI. Its shells run in a session server of their own, so that they
// outlive the app: quit it, open it again, and every session and pane is
// back as it was, its programs still running.
//
//	go tool mygo dev    the app, rebuilt as the code changes
//	go run . -server    the session server alone, in the foreground
//
// A development build keeps its state in "Gosthy Dev" beside the installed
// app's "Gosthy" directory, and the server with it, so running from source
// never meets the release app's lock, socket, or sessions. GOSTHY_DIR names
// another directory still.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/app"
	"github.com/johnny0x38e/gosthy/internal/integrations"
	"github.com/johnny0x38e/gosthy/internal/session"
)

// appName is the released application's name, as mygo.json names it. The
// state directory is built from it and not from mygo.App.Name(), which
// outside `mygo build` is the name of the executable: `go run .` builds one
// called gosthy, whose directory is the installed app's on a case-insensitive
// file system.
const appName = "Gosthy"

func main() {
	hook := len(os.Args) > 1 && os.Args[1] == "-hook"
	if hook {
		useHookStateDir()
	}
	useStateDir(hook)
	// -server runs the session server; -hook handles AI agent hook callbacks;
	// other arguments are AppKit's, as -NSWindowResizeTime, which it reads itself.
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-server":
			log.SetPrefix("[server] ")
			if err := session.Serve(); err != nil {
				log.Fatal(err)
			}
			return
		case "-hook":
			integrations.RunHook(os.Args[2:], os.Stdin)
			return
		}
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// useStateDir points GOSTHY_DIR at the directory this build shares with its
// session server, unless the environment names one. The app, the server it
// starts, a server started by hand, and hook callbacks all read it, so they
// find the same socket and the same named server binary.
//
// A development build given the installed app's directory takes the development
// one instead, even when a shell or a session exported it: running from source
// there restarts the release's server and ends the release app's sessions, and
// a server it starts would then serve the release from a development binary.
// A hook callback keeps the directory its own session exported (hook).
func useStateDir(hook bool) {
	dir := os.Getenv("GOSTHY_DIR")
	if !hook && dir != "" && mygo.IsDev() {
		if base, err := os.UserConfigDir(); err == nil && sameDir(dir, filepath.Join(base, appName)) {
			dir = ""
		}
	}
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return
		}
		name := appName
		if mygo.IsDev() {
			name += " Dev"
		}
		dir = filepath.Join(base, name)
		if setErr := os.Setenv("GOSTHY_DIR", dir); setErr != nil {
			log.Printf("setting GOSTHY_DIR: %v", setErr)
		}
	}
	// MyGo keeps the language and the updater's state in PathUserData, which
	// outside a packaged build follows the executable's name, not the app's.
	// One directory for both keeps a development run out of the release's.
	mygo.App.SetPath(mygo.PathUserData, dir)
}

// sameDir reports whether two paths name one directory, following links when
// both exist.
func sameDir(a, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	if aErr == nil && bErr == nil {
		return os.SameFile(aInfo, bInfo)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// useHookStateDir points a hook callback at the instance whose session ran
// it: the state directory that session's shell exports. Sessions started
// before GOSTHY_STATE_DIR existed export GOSTHY_DIR instead, which wins when
// both are there.
func useHookStateDir() {
	if os.Getenv("GOSTHY_DIR") != "" {
		return
	}
	dir := os.Getenv("GOSTHY_STATE_DIR")
	if dir == "" {
		return
	}
	if err := os.Setenv("GOSTHY_DIR", dir); err != nil {
		log.Printf("setting GOSTHY_DIR: %v", err)
	}
}
