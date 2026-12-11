package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	tileW     = 18
	tileH     = 16
	tileStep  = 5 // how far each tile behind peeks out
	tileGlyph = 11
	// tileStepV is the vertical peek: a stack of three tiles has to fit the
	// tab strip's 28 DIP row.
	tileStepV = 3
	// activityTileW and activityTileH are the tiles of the Activity cards.
	activityTileW = 16
	activityTileH = 14
)

// tiles draws the tiles of a tab's programs: the focused pane's in front,
// the others peeking out behind it. The sidebar always uses the 18×16
// tiles; the horizontal tab strip follows htabMetrics.
func (a *App) tiles(c *ui.Context, k *theme.Colors, t *Tab) {
	a.programTiles(c, k, t, tileW, tileH, tileStep, tileGlyph)
}

func (a *App) tabTiles(c *ui.Context, k *theme.Colors, t *Tab) {
	m := htabMetrics()
	a.programTiles(c, k, t, m.tileW, m.tileH, m.peek, m.glyph)
}

func (a *App) programTiles(c *ui.Context, k *theme.Colors, t *Tab, tw, th, step, glyph float32) {
	panes := t.panes()
	front := t.Focus
	var back []*Pane
	for _, p := range panes {
		if p != front {
			back = append(back, p)
		}
	}
	if len(back) > 2 {
		back = back[:2]
	}
	// A tab split top to bottom stacks its tiles downward, so the tiles say
	// how the split runs without a rows or columns glyph beside them.
	stepX, stepY := step, float32(0)
	if t.Root != nil && t.Root.Vertical {
		stepX, stepY = 0, tileStepV
	}
	box := ui.Box(c).
		Size(tw+2+stepX*float32(len(back)), th+4+stepY*float32(len(back))).
		Shrink(0)
	// Beside the tiles: the controls over the sidebar's first rows would
	// cover a tip that opens above them.
	chromeTip(c, box, paneStackTip(t), tipBesideChrome)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		x0, y0 := r.X+1, r.Y+2
		for i := len(back) - 1; i >= 0; i-- {
			x, y := x0+stepX*float32(i+1), y0+stepY*float32(i+1)
			inset := float32(i+1) * 0.8
			tile := ui.Rect{X: x, Y: y + inset, W: tw, H: th - 2*inset}
			if stepY > 0 {
				tile = ui.Rect{X: x + inset, Y: y, W: tw - 2*inset, H: th}
			}
			drawTile(p, k, tile, paneProgram(back[i]), 0)
		}
		if front != nil {
			drawTile(p, k, ui.Rect{X: x0, Y: y0, W: tw, H: th}, paneProgram(front), glyph)
		}
	})
}

// paneStackTip names each of a tab's panes for its tiles: the focused one
// first, then the order they were split in.
func paneStackTip(t *Tab) string {
	panes := t.panes()
	if len(panes) < 2 {
		return ""
	}
	lines := make([]string, 0, len(panes))
	if t.Focus != nil {
		lines = append(lines, paneMenuLabel(t.Focus))
	}
	for _, p := range panes {
		if p != t.Focus {
			lines = append(lines, paneMenuLabel(p))
		}
	}
	return strings.Join(lines, "\n")
}

func paneProgram(p *Pane) programs.Program {
	if p.info.Idle || p.info.Program == "" {
		return programs.Of(p.info.Shell)
	}
	return programs.Of(p.info.Program)
}

// drawTile draws a program's tile: a rounded card of its color with a
// light rim, and its glyph when it is in front.
func drawTile(p *ui.Painter, k *theme.Colors, r ui.Rect, prog programs.Program, glyph float32) {
	const rad = 4.5
	p.Shadow(r, rad, 0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.18))
	rim := ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
	p.Fill(rim, k.TileRim, rad+1)
	p.Fill(r, prog.TileBg, rad)
	if prog.TileBorder {
		p.Stroke(r, ui.RGBA(0, 0, 0, 0.12), rad, 0.5)
	}
	// A sheen along the top, as on the app icons of macOS.
	p.FillGradient(
		r,
		ui.LinearGradient{From: ui.RGBA(255, 255, 255, 0.18), To: ui.RGBA(255, 255, 255, 0), Angle: 180, End: 0.6},
		rad,
	)
	if glyph <= 0 {
		return
	}
	g := prog.TileGlyph
	if g == "" {
		g = prog.Glyph
	}
	s := glyph
	iconRect := ui.Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}
	if prog.TileFg.A == 0 {
		p.Image(programs.Icon(g), iconRect, ui.Contain)
		return
	}
	p.Icon(programs.Icon(g), iconRect, prog.TileFg)
}
