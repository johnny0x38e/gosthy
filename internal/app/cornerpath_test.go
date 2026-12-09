package app

import (
	"math"
	"testing"
)

func TestContinuousCornerPoints(t *testing.T) {
	const r = 12.0
	e := continuousExtent * r
	pts := continuousCornerPoints(r)
	if pts[0] != [2]float64{e, 0} || pts[cornerSteps] != [2]float64{0, e} {
		t.Fatalf("corner ends %v and %v, want (%v, 0) and (0, %v)", pts[0], pts[cornerSteps], e, e)
	}
	for i, p := range pts {
		if i > 0 && (p[0] > pts[i-1][0]+1e-9 || p[1] < pts[i-1][1]) {
			t.Errorf("point %d %v does not run from the top edge to the side", i, p)
		}
		if d := continuousDist(r, p[0], p[1]); math.Abs(d) > 0.02 {
			t.Errorf("point %d %v is %v DIP from the continuous curve", i, p, d)
		}
		// The curve lies between the quarter circles of radius r and e.
		near := r - math.Sqrt(math.Max(p[1]*(2*r-p[1]), 0))
		if p[1] >= r {
			near = 0
		}
		far := e - math.Sqrt(p[1]*(2*e-p[1]))
		if p[0] < near-0.02 || p[0] > far+0.02 {
			t.Errorf("point %d %v lies outside the circles of radius %v and %v (%v..%v)", i, p, r, e, near, far)
		}
	}
}

// The rim is drawn inset from the card's edge with a smaller radius, so its
// corner must stay the same distance inside the card's: a path drawn with
// another curve drifts from the edge on the corner and shows as a kink.
func TestGlassRimCornersAreConcentric(t *testing.T) {
	const radius, inset = 12.0, 0.75
	card := continuousCornerPoints(radius)
	rim := continuousCornerPoints(radius - inset)
	for i, p := range rim {
		x, y := p[0]+inset, p[1]+inset
		best := math.MaxFloat64
		for j := 1; j < len(card); j++ {
			best = math.Min(best, segmentDistance(x, y, card[j-1], card[j]))
		}
		// The card's own curve, plus its straight edges, are inside the rim path.
		best = math.Min(best, math.Min(y, x))
		if i > 0 && i < cornerSteps && math.Abs(best-inset) > 0.1 {
			t.Errorf("rim point %d is %.3f DIP inside the card's edge, want %v", i, best, inset)
		}
	}
}

func segmentDistance(x, y float64, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := math.Max(0, math.Min(1, ((x-a[0])*dx+(y-a[1])*dy)/(dx*dx+dy*dy)))
	return math.Hypot(x-(a[0]+t*dx), y-(a[1]+t*dy))
}
