package app

import (
	"math"
	"runtime"

	"github.com/egoist/mygo/ui"
)

// Rounded rectangles that MyGo fills, strokes and clips have circular
// corners on Windows and Linux and Core Animation's continuous corners on
// macOS (ui continuousCorners). Paths the app draws beside them, such as
// the glass rim and the holes in the window's tone, must follow the same
// curve, or a sliver of the layer below shows between the two where they
// meet on a corner.

// continuousExtent is how far from a corner, in radii, the continuous
// curve leaves the edges. It is MyGo's contExtent, which matches
// QuartzCore's supercircle.
const continuousExtent = 1.528665

// continuousCorners reports that the platform curves rounded corners as
// macOS does.
var continuousCorners = runtime.GOOS == "darwin"

// continuousDist is the value of a continuous corner of radius r at the
// point u inside its vertical edge and v inside its horizontal one: about
// the signed distance to its edge, positive outside. It is MyGo's
// (internal/raster/corner.go, MIT) for a side long enough for both corner
// curves, which are then not blended toward quarter circles.
func continuousDist(r, u, v float64) float64 {
	e := continuousExtent * r
	ax, ay := math.Max(0, 1-u/e), math.Max(0, 1-v/e)
	l := math.Hypot(ax, ay)
	hi, lo := math.Max(ax, ay), math.Min(ax, ay)
	rho := 0.0
	if hi > 0 {
		rho = math.Min(lo/hi, 1)
	}
	p := (((-0.926054*rho+3.15601)*rho-3.64122)*rho+1.26803)*rho + 0.268531
	f := l + 1 - 1/(1-rho*rho*math.Min(l, 1)*p)
	return math.Min(math.Max(e-u, e-v), 0) + e*(f-1)
}

// continuousInset returns how far inside its vertical edge the edge of a
// continuous corner of radius r is when v inside its horizontal one. The
// curve lies between the quarter circles of radius r and e, found by
// regula falsi (Illinois), as MyGo does.
func continuousInset(r, v float64) float64 {
	e := continuousExtent * r
	if v >= e || r <= 0 {
		return 0
	}
	circle := func(rad float64) float64 {
		if v >= rad {
			return 0
		}
		return rad - math.Sqrt(v*(2*rad-v))
	}
	lo, hi := circle(r), circle(e)
	dlo, dhi := continuousDist(r, lo, v), continuousDist(r, hi, v)
	if dlo <= 0 {
		return lo
	}
	if dhi >= 0 {
		return hi
	}
	side := 0
	for range 8 {
		m := (lo*dhi - hi*dlo) / (dhi - dlo)
		dm := continuousDist(r, m, v)
		if dm > 0 {
			lo, dlo = m, dm
			if side == 1 {
				dhi /= 2
			}
			side = 1
		} else {
			hi, dhi = m, dm
			if side == -1 {
				dlo /= 2
			}
			side = -1
		}
	}
	return (lo*dhi - hi*dlo) / (dhi - dlo)
}

// cornerSteps is how many segments a continuous corner is cut into.
const cornerSteps = 24

// continuousCornerPoints returns the points of a continuous corner of
// radius r as (u, v): inside its vertical and horizontal edges, from the
// top edge (v = 0, u = e) to the side (u = 0, v = e). They are spaced by
// angle, so that the steep ends of the curve are cut finely.
func continuousCornerPoints(r float64) [cornerSteps + 1][2]float64 {
	var pts [cornerSteps + 1][2]float64
	e := continuousExtent * r
	for i := range pts {
		v := e * (1 - math.Cos(math.Pi/2*float64(i)/cornerSteps))
		if i == cornerSteps {
			v = e
		}
		pts[i] = [2]float64{continuousInset(r, v), v}
	}
	pts[0][0] = e
	pts[cornerSteps][0] = 0
	return pts
}

// appendRoundRect adds the closed outline of r, rounded by radius, to
// path, clockwise from the top edge. Its corners are the circular arcs
// that Element.Radius clips to, or, when continuous, the curve macOS draws
// for them; a rectangle too small for the continuous curve falls back to
// circular corners, as MyGo's renderer blends toward them.
func appendRoundRect(path *ui.Path, r ui.Rect, radius float32, continuous bool) *ui.Path {
	rad := min(max(radius, 0), r.W/2, r.H/2)
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	if rad <= 0 {
		return path.MoveTo(x0, y0).LineTo(x1, y0).LineTo(x1, y1).LineTo(x0, y1).Close()
	}
	if continuous && r.W >= 2*continuousExtent*rad && r.H >= 2*continuousExtent*rad {
		pts := continuousCornerPoints(float64(rad))
		e := float32(continuousExtent * float64(rad))
		path.MoveTo(x0+e, y0).LineTo(x1-e, y0)
		for _, p := range pts {
			path.LineTo(x1-float32(p[0]), y0+float32(p[1]))
		}
		path.LineTo(x1, y1-e)
		for i := len(pts) - 1; i >= 0; i-- {
			path.LineTo(x1-float32(pts[i][0]), y1-float32(pts[i][1]))
		}
		path.LineTo(x0+e, y1)
		for _, p := range pts {
			path.LineTo(x0+float32(p[0]), y1-float32(p[1]))
		}
		path.LineTo(x0, y0+e)
		for i := len(pts) - 1; i >= 0; i-- {
			path.LineTo(x0+float32(pts[i][0]), y0+float32(pts[i][1]))
		}
		return path.Close()
	}
	k := rad * (1 - 0.5523)
	return path.MoveTo(x0+rad, y0).
		LineTo(x1-rad, y0).CubeTo(x1-k, y0, x1, y0+k, x1, y0+rad).
		LineTo(x1, y1-rad).CubeTo(x1, y1-k, x1-k, y1, x1-rad, y1).
		LineTo(x0+rad, y1).CubeTo(x0+k, y1, x0, y1-k, x0, y1-rad).
		LineTo(x0, y0+rad).CubeTo(x0, y0+k, x0+k, y0, x0+rad, y0).
		Close()
}
