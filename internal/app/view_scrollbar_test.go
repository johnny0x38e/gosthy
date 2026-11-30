package app

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTerminalScrollbarInset(t *testing.T) {
	var themed, window ui.ScrollbarStyle
	var painted int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(20, 80).Draw(func(p *ui.Painter, r ui.Rect) {
			window = ui.ScrollbarStyle{}.Resolve(p.Theme())
			painted++
		})
		ui.Themed(c, tightScrollbarTheme(c)).Size(20, 80).Background(ui.Transparent).Children(func() {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				// Same path terminal.View uses: ScrollbarStyle{}.Resolve(p.Theme()).
				themed = ui.ScrollbarStyle{}.Resolve(p.Theme())
				painted++
			})
		})
	}, 80, 80)
	tt.Frame()
	if painted < 2 {
		t.Fatalf("Draw ran %d times, want both the window and Themed paths", painted)
	}

	// mygo default: 6 DIP thumb in a 12 DIP track, 3 DIP from the edge.
	if window.ThumbWidth != 6 || window.TrackWidth != 12 {
		t.Fatalf("window theme thumb=%v track=%v, want 6 and 12", window.ThumbWidth, window.TrackWidth)
	}
	if inset := (window.TrackWidth - window.ThumbWidth) / 2; inset != 3 {
		t.Fatalf("window edge inset %v DIP, want 3", inset)
	}

	if themed.ThumbWidth != tightScrollbarThumbW || themed.TrackWidth != tightScrollbarTrackW {
		t.Fatalf("themed thumb=%v track=%v, want %v and %v (Resolve must not clamp/round)",
			themed.ThumbWidth, themed.TrackWidth, tightScrollbarThumbW, tightScrollbarTrackW)
	}
	inset := (themed.TrackWidth - themed.ThumbWidth) / 2
	if math.Abs(float64(inset-0.2)) > 1e-5 {
		t.Fatalf("themed edge inset %v DIP, want 0.2", inset)
	}
	// Drag-grow would pull the thumb 2 DIP toward the content; it must
	// stay off, or a drag would erase the 0.2 DIP inset.
	if themed.ThumbWidth+2 <= themed.TrackWidth {
		t.Fatalf("drag-grow is on (thumb+2=%v <= track %v), want it off", themed.ThumbWidth+2, themed.TrackWidth)
	}
}

func TestSidebarListScrollbarStyle(t *testing.T) {
	got := tightScrollbarStyle().Resolve(&ui.Theme{})
	if got.ThumbWidth != tightScrollbarThumbW || got.TrackWidth != tightScrollbarTrackW {
		t.Fatalf("sidebar list style thumb=%v track=%v, want %v and %v",
			got.ThumbWidth, got.TrackWidth, tightScrollbarThumbW, tightScrollbarTrackW)
	}
	if inset := (got.TrackWidth - got.ThumbWidth) / 2; math.Abs(float64(inset-0.2)) > 1e-5 {
		t.Fatalf("sidebar list edge inset %v DIP, want 0.2", inset)
	}
	if got.ThumbWidth+2 <= got.TrackWidth {
		t.Fatalf("drag-grow is on (thumb+2=%v <= track %v), want it off", got.ThumbWidth+2, got.TrackWidth)
	}
}

// snapInset is mygo's paint snap (round edges to whole device pixels)
// applied to a 0.2 DIP logical inset from a box whose right edge is right.
func snapInset(right, scale, inset float32) int {
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	edge := round(right * scale)
	thumb := round((right - inset) * scale)
	return int(edge - thumb)
}

func TestTightScrollbarDeviceSnap(t *testing.T) {
	const inset = float32(0.2)
	// Integer-aligned right edges (typical pane/sidebar boxes) snap the
	// 0.2 DIP gap to 0 device pixels at 1x and at 2x (0.2 / 0.4 px).
	for _, scale := range []float32{1, 2} {
		if got := snapInset(80, scale, inset); got != 0 {
			t.Errorf("scale %v, right 80: snapped inset %d px, want 0", scale, got)
		}
	}
	// A half-pixel (2x) or 0.6 DIP (1x) right edge can snap the same
	// gap to 1 device pixel.
	if got := snapInset(80.3, 2, inset); got != 1 { // 2R = 160.6
		t.Errorf("scale 2, right 80.3: snapped inset %d px, want 1", got)
	}
	if got := snapInset(80.6, 1, inset); got != 1 {
		t.Errorf("scale 1, right 80.6: snapped inset %d px, want 1", got)
	}

	// Render an integer-aligned box at 1x and 2x and count the gap.
	for _, scale := range []float32{1, 2} {
		style := tightScrollbarStyle()
		style.Thumb = ui.RGBA(255, 255, 255, 1)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#000000")).Draw(func(p *ui.Painter, r ui.Rect) {
				s := ui.Scrollbar{Box: r, View: 20, Content: 200, Offset: 0, Style: style}
				p.Scrollbar(s, ui.ScrollbarState{})
			})
		}, 80, 200)
		tt.SetScale(scale)
		tt.Frame()
		img := tt.Image()
		gap := -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := img.Bounds().Dx() - 1; x >= 0; x-- {
				r, g, b, a := img.At(x, y).RGBA()
				if a > 0 && (r > 0x4000 || g > 0x4000 || b > 0x4000) {
					gapy := img.Bounds().Dx() - 1 - x
					if gap < 0 || gapy < gap {
						gap = gapy
					}
					break
				}
			}
		}
		if gap != 0 {
			t.Errorf("scale %v rendered inset %d device px, want 0 on an integer-aligned box", scale, gap)
		}
	}
}
