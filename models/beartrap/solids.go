package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// newSketch starts a sketch on the plane through origin spanned by u and v; its normal is u × v.
func newSketch(origin, u, v r3.Vec) *sketch.Sketch {
	w := sketch.NewWorld()
	return mustPair(w.CreateSketch(mustPair(w.CreatePlaneFromFrame(mustPair(r3.NewFrame(origin, u, v))))))
}

// extrudeSketch solves s, requires it fully constrained, and extrudes its one valid profile with holes holes depth
// along the sketch normal. It panics when any step fails: every call builds fixed model geometry.
func extrudeSketch(ctx context.Context, doc *decad.Document, s *sketch.Sketch, holes int, depth float64, name string) *decad.Body {
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve %s: %w", name, err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify %s: %w", name, err))
	}
	var profile *sketch.Profile
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == holes {
			if profile != nil {
				panic(fmt.Errorf("%s: more than one valid profile with %d holes", name, holes))
			}
			profile = p
		}
	}
	if profile == nil {
		panic(fmt.Errorf("%s: no valid profile with %d holes", name, holes))
	}
	return mustPair(decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(depth), Dir: decad.Along}).Do(ctx))
}

// box builds the axis-aligned block from lo to hi.
func box(ctx context.Context, doc *decad.Document, lo, hi r3.Vec, name string) *decad.Body {
	s := newSketch(lo, r3.Vec{X: 1}, r3.Vec{Y: 1})
	d := hi.Sub(lo)
	r := s.CreateRectangle(0, 0, d.X, d.Y)
	s.AddConstraint(sketch.NewCoincident(r.A, s.Origin()), sketch.NewHorizontalDistance(r.A, r.B, d.X),
		sketch.NewVerticalDistance(r.B, r.C, d.Y))
	return extrudeSketch(ctx, doc, s, 0, d.Z, name)
}

// rod builds a round bar of radius r from start, length long, along axis (a unit X, Y or Z vector).
func rod(ctx context.Context, doc *decad.Document, start, axis r3.Vec, length, r float64, name string) *decad.Body {
	u, v := r3.Vec{Y: 1}, r3.Vec{Z: 1}
	switch {
	case axis.Y != 0:
		u, v = r3.Vec{Z: 1}, r3.Vec{X: 1}
	case axis.Z != 0:
		u, v = r3.Vec{X: 1}, r3.Vec{Y: 1}
	}
	s := newSketch(start, u, v)
	c := s.CreateCircle(s.Origin(), r)
	s.AddConstraint(sketch.NewRadius(c, r))
	return extrudeSketch(ctx, doc, s, 0, length, name)
}

// tube builds a round tube from start, length long, along axis, between radii inner and outer.
func tube(ctx context.Context, doc *decad.Document, start, axis r3.Vec, length, inner, outer float64, name string) *decad.Body {
	u, v := r3.Vec{Y: 1}, r3.Vec{Z: 1}
	if axis.Y != 0 {
		u, v = r3.Vec{Z: 1}, r3.Vec{X: 1}
	}
	s := newSketch(start, u, v)
	a, b := s.CreateCircle(s.Origin(), outer), s.CreateCircle(s.Origin(), inner)
	s.AddConstraint(sketch.NewRadius(a, outer), sketch.NewRadius(b, inner))
	return extrudeSketch(ctx, doc, s, 1, length, name)
}

// verified tessellates b at 0.05 mm with every check, and panics when Decad rejects it.
func verified(ctx context.Context, b *decad.Body, name string) *decad.Body {
	if _, err := b.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify %s: %w", name, err))
	}
	return b
}

// legRod builds a round bar of radius r from start, length long, along the unit vector dir.
func legRod(ctx context.Context, doc *decad.Document, start, dir r3.Vec, length, r float64, name string) *decad.Body {
	u, _ := dir.Cross(r3.Vec{X: 1}).Normalize()
	s := newSketch(start, u, dir.Cross(u))
	c := s.CreateCircle(s.Origin(), r)
	s.AddConstraint(sketch.NewRadius(c, r))
	return extrudeSketch(ctx, doc, s, 0, length, name)
}

// roundedOutline draws, on the plane through origin spanned by u and v, the closed polygon pts (in the sketch's own
// coordinates), walked counterclockwise. Corner i takes a round of radius radii[i], tangent to both of its edges, or
// stays sharp when radii[i] is 0. An edge along u or v is constrained horizontal or vertical and placed by one
// distance from the sketch origin. A slanted edge takes its angle to the edge before it and its distance from the
// origin. So the sketch is fully constrained without fixing any point. At least one edge must run along u or v.
func roundedOutline(origin, u, v r3.Vec, pts [][2]float64, radii []float64) *sketch.Sketch {
	s := newSketch(origin, u, v)
	o := s.Origin()
	n := len(pts)
	// in[i] and out[i] are corner i's ends on its incoming and outgoing edges; they are one point at a sharp corner.
	in, out := make([]*sketch.Point, n), make([]*sketch.Point, n)
	arcs := make([]*sketch.Arc, n)
	dir := func(a, b [2]float64) [2]float64 {
		d := [2]float64{b[0] - a[0], b[1] - a[1]}
		l := math.Hypot(d[0], d[1])
		return [2]float64{d[0] / l, d[1] / l}
	}
	for i, p := range pts {
		prev, next := pts[(i+n-1)%n], pts[(i+1)%n]
		di, do := dir(prev, p), dir(p, next)
		r := radii[i]
		if r == 0 {
			in[i] = s.CreatePoint(p[0], p[1])
			out[i] = in[i]
			continue
		}
		// The round's ends lie r·tan(turn/2) back along each edge from the corner.
		cross, dot := di[0]*do[1]-di[1]*do[0], di[0]*do[0]+di[1]*do[1]
		t := r * math.Tan(math.Abs(math.Atan2(cross, dot))/2)
		ix, iy := p[0]-di[0]*t, p[1]-di[1]*t
		in[i] = s.CreatePoint(ix, iy)
		out[i] = s.CreatePoint(p[0]+do[0]*t, p[1]+do[1]*t)
		// The center lies r along the incoming edge's normal toward the turn: left for a left turn.
		nx, ny := -di[1], di[0]
		if cross < 0 {
			nx, ny = -nx, -ny
		}
		c := s.CreatePoint(ix+nx*r, iy+ny*r)
		if cross > 0 {
			arcs[i] = s.CreateArc(c, in[i], out[i])
		} else {
			arcs[i] = s.CreateArc(c, out[i], in[i])
		}
		s.AddConstraint(sketch.NewRadius(arcs[i], r))
	}
	lines := make([]*sketch.Line, n)
	for i := range n {
		lines[i] = s.CreateLine(out[i], in[(i+1)%n])
	}
	for i := range n {
		j := (i + 1) % n
		l := lines[i]
		for _, k := range []int{i, j} {
			if arcs[k] != nil {
				s.AddConstraint(sketch.NewTangent(l, arcs[k]))
			}
		}
		switch {
		case pts[i][1] == pts[j][1]:
			s.AddConstraint(sketch.NewHorizontal(l), sketch.NewVerticalDistance(o, out[i], pts[i][1]))
		case pts[i][0] == pts[j][0]:
			s.AddConstraint(sketch.NewVertical(l), sketch.NewHorizontalDistance(o, out[i], pts[i][0]))
		default:
			h := (i + n - 1) % n
			dp, dl := dir(pts[h], pts[i]), dir(pts[i], pts[j])
			turn := math.Atan2(dp[0]*dl[1]-dp[1]*dl[0], dp[0]*dl[0]+dp[1]*dl[1]) * 180 / math.Pi
			// The distance from the origin to the edge's line, through corners i and j.
			d := math.Abs(dl[0]*(-pts[i][1]) - dl[1]*(-pts[i][0]))
			s.AddConstraint(sketch.NewAngle(lines[h], l, turn), sketch.NewDistancePointLine(o, l, d))
		}
	}
	return s
}
