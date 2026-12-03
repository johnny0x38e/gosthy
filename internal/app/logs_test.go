package app

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestAppLog(t *testing.T) {
	t.Setenv("GOSTHY_LOG_DIR", t.TempDir())
	output, prefix, flags := log.Writer(), log.Prefix(), log.Flags()
	t.Cleanup(func() {
		log.SetOutput(output)
		log.SetPrefix(prefix)
		log.SetFlags(flags)
	})
	stop := startAppLog()
	log.Print("app log test")
	stop()
	data, err := os.ReadFile(session.AppLogPath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "app log test") {
		t.Fatalf("app log = %q", data)
	}
}
