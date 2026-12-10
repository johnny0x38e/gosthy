package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestWindowEdge checks the hairline Linux keeps around the window: it runs
// along all four edges, inside the corners MyGo cuts, and leaves the rest of
// the window alone.
func TestWindowEdge(t *testing.T) {
	view := ui.NewTester(func(c *ui.Context) {
		paintWindowEdge(c, ui.Hex("#ffffff").Alpha(0.8))
		ui.Box(c).Fill().Background(ui.Hex("#303030"))
	}, 60, 60)
	view.Frame()
	img := view.Image()
	red := func(x, y int) uint8 { return img.Pix[img.PixOffset(x, y)] }
	for _, edge := range []struct{ x, y, inX, inY int }{
		{0, 30, 1, 30}, {30, 0, 30, 1}, {59, 30, 58, 30}, {30, 59, 30, 58},
	} {
		if got, inside := red(edge.x, edge.y), red(edge.inX, edge.inY); got <= inside+40 {
			t.Errorf("edge pixel (%d,%d) = %d, inside %d: no hairline along the window",
				edge.x, edge.y, got, inside)
		}
	}
	if got := red(30, 30); got != 0x30 {
		t.Errorf("window center = %#x, want the content behind the edge", got)
	}
}
