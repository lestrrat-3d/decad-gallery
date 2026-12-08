package beartrap

import (
	"context"
	"fmt"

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
