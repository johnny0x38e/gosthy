package app

import (
	"testing"
	"time"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestHostMemoryText(t *testing.T) {
	const gib = uint64(1) << 30
	for _, tc := range []struct {
		bytes uint64
		want  string
	}{
		{16 * gib, "16 GB"},
		{16039488 << 10, "16 GB"},
		{8*gib - 256<<20, "8 GB"},
		{24 * gib, "24 GB"},
	} {
		if got := hostMemoryText(tc.bytes); got != tc.want {
			t.Errorf("%d bytes reads %q, want %q", tc.bytes, got, tc.want)
		}
	}
}

func TestHostPopoverShowsFullTruncatedValue(t *testing.T) {
	a, tt := newTestApp(t)
	const fullOS = "Fedora Linux 45 (Workstation Edition)"
	a.hello.Host = session.HostInfo{
		Name:  "testhost",
		Model: "Linux",
		Chip:  "Intel Core i5",
		OS:    fullOS,
		User:  "johnny",
	}
	a.hello.PID = 42
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	if err := tt.Click("Host testhost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	value, ok := tt.Find(fullOS)
	if !ok {
		t.Fatalf("host popover lacks %q; texts %q", fullOS, tt.Texts())
	}
	tt.Move(value.X+10, midY(value))
	tt.Advance(time.Second)
	if _, ok := tooltipRect(tt); !ok {
		t.Fatalf("hovering the truncated OS shows no tooltip; texts %q", tt.Texts())
	}
	shown := 0
	for _, text := range tt.Texts() {
		if text == fullOS {
			shown++
		}
	}
	if shown < 2 {
		t.Errorf("tooltip does not show the full OS: shown %d times in %q", shown, tt.Texts())
	}
}
