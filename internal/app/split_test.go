package app

import (
	"math"
	"testing"

	"github.com/johnny0x38e/gosthy/internal/config"
)

func TestSplitUsesDefaultDirection(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  string
		down bool
	}{
		{"default", "", false},
		{"right", config.SplitRight, false},
		{"down", config.SplitDown, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newTestApp(t)
			config.Prefs.SplitDirection = tc.dir
			cmdSplit.Run(a)
			root := a.tab().Root
			if root.A == nil || root.B == nil || root.Pane != nil {
				t.Fatalf("no split: %+v", root)
			}
			if root.Vertical != tc.down || root.Ratio != 0.5 {
				t.Fatalf("direction %q: vertical=%v ratio=%v", tc.dir, root.Vertical, root.Ratio)
			}
		})
	}
}

func TestSplitEqualize(t *testing.T) {
	a, _ := newTestApp(t)
	config.Prefs.SplitEqualize = true
	a.split(false)
	root := a.tab().Root
	root.Ratio = 0.3
	a.split(true)
	if root.B == nil || root.B.Pane != nil {
		t.Fatalf("right pane was not split: %+v", root.B)
	}
	// Equalize balances the grid: one column on each side, so 0.5,
	// not the 0.3 the tree had before the split.
	if math.Abs(float64(root.Ratio-0.5)) > 0.001 {
		t.Errorf("root ratio %v, want 0.5 after equalizing", root.Ratio)
	}
	if math.Abs(float64(root.B.Ratio-0.5)) > 0.001 {
		t.Errorf("nested ratio %v, want 0.5", root.B.Ratio)
	}
}

func TestWindowDefaults(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	a := &App{}
	for _, tc := range []struct {
		name      string
		start     bool
		collapsed bool
	}{
		{"collapsed", true, false},
		{"open", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config.Prefs.SidebarDefaultCollapsed = tc.start
			config.Prefs.SidebarCollapsed = tc.collapsed
			a.applyWindowDefaults()
			if config.Prefs.SidebarCollapsed != tc.start {
				t.Fatalf("sidebar collapsed=%v, want %v", config.Prefs.SidebarCollapsed, tc.start)
			}
		})
	}
}
