package app

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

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

func TestZoomClearsWhenOnePaneRemains(t *testing.T) {
	a, tt := newTestApp(t)
	tt.Frame()
	a.split(false)
	tt.Frame()
	a.toggleZoom()
	tab := a.tab()
	if tab.Zoom == nil {
		t.Fatal("the focused pane did not zoom")
	}
	other := tab.Root.A.Pane
	if other == tab.Focus {
		other = tab.Root.B.Pane
	}
	a.closePane(other)
	tt.Frame()
	if tab.Zoom != nil {
		t.Error("zoom survived with one pane left")
	}
	if _, ok := tt.Find("Unzoom"); ok {
		t.Error("a single pane still shows Unzoom")
	}
}

func TestComfortablePaneGaps(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	a.split(false)
	a.split(true)
	tt.Frame()
	tt.Frame()
	root := a.tab().Root
	left, top, bottom := root.A.Pane, root.B.A.Pane, root.B.B.Pane
	if left == nil || top == nil || bottom == nil {
		t.Fatalf("unexpected tree: %+v", root)
	}
	if got := top.bounds.X - (left.bounds.X + left.bounds.W); abs(got-columnGap) > 0.5 {
		t.Errorf("side-by-side gap is %v, want %v", got, columnGap)
	}
	if got := bottom.bounds.Y - (top.bounds.Y + top.bounds.H); abs(got-gap) > 0.5 {
		t.Errorf("stacked gap is %v, want %v", got, gap)
	}
}

func TestCompactDividerGrabArea(t *testing.T) {
	for _, stacked := range []bool{false, true} {
		name := "side by side"
		if stacked {
			name = "stacked"
		}
		t.Run(name, func(t *testing.T) {
			a, tt := newTestApp(t)
			config.Prefs.TabBarPosition = config.TabBarLeft
			config.Prefs.PaneStyle = config.PaneCompact
			tt.Frame()
			a.split(stacked)
			tt.Frame()
			tt.Frame()
			split, ok := tt.AccessByRole(ui.RoleSplitter, "Divider")
			if !ok {
				t.Fatal("no divider")
			}
			if stacked && split.Bounds.H < 7 {
				t.Fatalf("stacked divider grabs %v DIPs tall: %+v", split.Bounds.H, split.Bounds)
			}
			if !stacked && split.Bounds.W < 9 {
				t.Fatalf("side-by-side divider grabs %v DIPs wide: %+v", split.Bounds.W, split.Bounds)
			}
			x, y := split.Bounds.X+split.Bounds.W-2, split.Bounds.Y+split.Bounds.H/2
			cursor := ui.CursorResizeColumn
			if stacked {
				x, y, cursor = split.Bounds.X+split.Bounds.W/2, split.Bounds.Y+split.Bounds.H-2, ui.CursorResizeRow
			}
			tt.Move(x, y)
			if got := tt.Cursor(); got != cursor {
				t.Fatalf("cursor at the grab area is %v, want %v", got, cursor)
			}
			if !stacked {
				tt.Move(split.Bounds.X+1, split.Bounds.Y+10)
				if got := tt.Cursor(); got != ui.CursorResizeColumn {
					t.Errorf("header beside the divider is %v, want a column resize", got)
				}
				tt.Move(split.Bounds.X+1, split.Bounds.Y+split.Bounds.H-20)
				if tt.Cursor() == ui.CursorResizeColumn {
					t.Error("divider takes the left pane's scrollbar edge")
				}
			}
			ratio := a.tab().Root.Ratio
			tt.Press(x, y)
			if stacked {
				tt.Move(x, y+40)
				tt.Frame()
				tt.Release(x, y+40)
			} else {
				tt.Move(x+40, y)
				tt.Frame()
				tt.Release(x+40, y)
			}
			tt.Frame()
			if a.tab().Root.Ratio <= ratio {
				t.Errorf("drag from the padding left ratio at %v", a.tab().Root.Ratio)
			}
		})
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
