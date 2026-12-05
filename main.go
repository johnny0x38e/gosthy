// Gosthy is a local-only terminal of sessions and split panes, in MyGo's
// native UI. Its shells run in a session server of their own, so that they
// outlive the app: quit it, open it again, and every session and pane is
// back as it was, its programs still running.
//
//	go tool mygo dev    the app, rebuilt as the code changes
//	go run . -server    the session server alone, in the foreground
package main

import (
	"log"
	"os"

	"github.com/johnny0x38e/gosthy/internal/app"
	"github.com/johnny0x38e/gosthy/internal/integrations"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func main() {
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
