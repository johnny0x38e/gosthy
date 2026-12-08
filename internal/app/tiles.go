package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	tileW        = 18
	tileH        = 16
	tileStep     = 5 // how far each tile behind peeks out
	tileGlyph    = 11
	paneTileW    = 16
	paneTileH    = 14
	tabTileStep  = 4 // peek of stacked tiles in the horizontal tab strip
	tabTileGlyph = 10
)

// tiles draws the tiles of a tab's programs: the focused pane's in front,
// the others peeking out behind it. The sidebar keeps the 18×16 tiles;
// the horizontal tab strip uses the smaller pane tiles.
func (a *App) tiles(c *ui.Context, k *theme.Colors, t *Tab) {
	a.programTiles(c, k, t, tileW, tileH, tileStep, tileGlyph)
}

func (a *App) tabTiles(c *ui.Context, k *theme.Colors, t *Tab) {
	a.programTiles(c, k, t, paneTileW, paneTileH, tabTileStep, tabTileGlyph)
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
	w := tw + step*float32(len(back)) + 2
	ui.Box(c).Size(w, th+4).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		y := r.Y + 2
		for i := len(back) - 1; i >= 0; i-- {
			x := r.X + 1 + step*float32(i+1)
			inset := float32(i+1) * 0.8
			drawTile(p, k, ui.Rect{X: x, Y: y + inset, W: tw, H: th - 2*inset}, paneProgram(back[i]), 0)
		}
		if front != nil {
			drawTile(p, k, ui.Rect{X: r.X + 1, Y: y, W: tw, H: th}, paneProgram(front), glyph)
		}
	})
}

// paneTile draws one pane's process-aware tile, for a nested sidebar row.
func paneTile(c *ui.Context, k *theme.Colors, p *Pane) {
	if p == nil {
		return
	}
	ui.Box(c).Size(paneTileW+2, paneTileH+2).Shrink(0).Draw(func(painter *ui.Painter, r ui.Rect) {
		drawTile(painter, k, ui.Rect{X: r.X + 1, Y: r.Y + 1, W: paneTileW, H: paneTileH}, paneProgram(p), tileGlyph)
	})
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
