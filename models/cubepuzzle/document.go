// Package cubepuzzle builds a 3x3 twisty cube puzzle from exact Decad bodies: 8 corner pieces, 12 edge pieces and 6
// center pieces that turn on a concentric spherical shell, one printed core inside, six center stacks (sleeve, bolt
// and nut) and 54 colored tiles. The construction follows models/cubepuzzle/instructions.md and steps.md.
package cubepuzzle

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

// NewDocument returns a Decad document with the cube puzzle's chain tolerance.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	all := append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(ChainTolerance))}, opts...)
	return decad.New(all...)
}

// wrap wraps err with the step that failed.
func wrap(step string, err error) error {
	return fmt.Errorf("cubepuzzle: %s: %w", step, err)
}

// mm returns v millimeters.
func mm(v float64) units.Value {
	return units.Millimeters(v)
}

// checkCtx returns a wrapped error when ctx is done.
func checkCtx(ctx context.Context, step string) error {
	if err := ctx.Err(); err != nil {
		return wrap(step, err)
	}
	return nil
}

// newSketch makes a world, a plane from f and a sketch on it.
func newSketch(f r3.Frame) (*sketch.Sketch, error) {
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(f)
	if err != nil {
		return nil, fmt.Errorf("create plane: %w", err)
	}
	sk, err := w.CreateSketch(plane)
	if err != nil {
		return nil, fmt.Errorf("create sketch: %w", err)
	}
	return sk, nil
}

// solveVerified solves sk and requires it fully constrained, without redundancy or conflict.
func solveVerified(ctx context.Context, sk *sketch.Sketch) error {
	if _, err := sk.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// soleProfile returns the one valid profile of sk that has no holes.
func soleProfile(sk *sketch.Sketch) (*sketch.Profile, error) {
	var chosen *sketch.Profile
	for _, p := range sk.Profiles() {
		if !p.Valid || len(p.Holes) != 0 {
			continue
		}
		if chosen != nil {
			return nil, fmt.Errorf("select profile: several valid profiles")
		}
		chosen = p
	}
	if chosen == nil {
		return nil, fmt.Errorf("select profile: no valid profile")
	}
	return chosen, nil
}

// finishSketch solves and verifies sk and returns its one valid profile.
func finishSketch(ctx context.Context, sk *sketch.Sketch) (*sketch.Profile, error) {
	if err := solveVerified(ctx, sk); err != nil {
		return nil, err
	}
	return soleProfile(sk)
}

// frameAt returns the frame at origin with U = +X and V = +Y.
func frameAt(origin r3.Vec) (r3.Frame, error) {
	return r3.NewFrame(origin, r3.Vec{X: 1}, r3.Vec{Y: 1})
}

// axisFrame returns the frame at origin whose V is axis and whose U is the first of +X, +Y and +Z that is not
// parallel to axis, made perpendicular to axis. Revolve profiles are drawn in (rho, a) with U = rho and V = axis.
func axisFrame(origin, axis r3.Vec) (r3.Frame, error) {
	dir, ok := axis.Normalize()
	if !ok {
		return r3.Frame{}, fmt.Errorf("axis frame: zero axis")
	}
	for _, e := range []r3.Vec{{X: 1}, {Y: 1}, {Z: 1}} {
		if e.Cross(dir).Len() < 1e-9 {
			continue
		}
		u, ok := e.Sub(dir.Scale(e.Dot(dir))).Normalize()
		if !ok {
			continue
		}
		f, err := r3.NewFrame(origin, u, dir)
		if err != nil {
			return r3.Frame{}, fmt.Errorf("axis frame: %w", err)
		}
		return f, nil
	}
	return r3.Frame{}, fmt.Errorf("axis frame: no perpendicular direction")
}

// ball builds Ball(r): a sphere of radius r at the origin, a full revolve of a semicircle whose arc starts on the
// axis, so that Decad records the radius exactly.
func ball(ctx context.Context, doc *decad.Document, r float64) (*decad.Body, *sketch.Sketch, error) {
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, fmt.Errorf("ball frame: %w", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	origin := sk.Origin()
	a := sk.CreatePoint(-r, 0)
	b := sk.CreatePoint(r, 0)
	arc := sk.CreateArc(origin, a, b)
	axis := sk.CreateLine(a, b)
	sk.AddConstraint(
		sketch.NewRadius(arc, r),
		sketch.NewVerticalDistance(origin, a, 0),
		sketch.NewHorizontal(axis),
	)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Revolve(doc, sk, profile, decad.ConstructionAxis{Dir: r3.Vec{X: 1}}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("revolve ball: %w", err)
	}
	return body, sk, nil
}

// revolveAbout makes a sketch on f, lets build add the closed profile, finishes the sketch and revolves the profile
// fully about the construction axis through axisOrigin along axisDir. The axis lies in the sketch plane and the
// profile lies on one side of it.
func revolveAbout(ctx context.Context, doc *decad.Document, f r3.Frame, axisOrigin, axisDir r3.Vec,
	build func(sk *sketch.Sketch) error) (*decad.Body, *sketch.Sketch, error) {
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	if err := build(sk); err != nil {
		return nil, nil, err
	}
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Revolve(doc, sk, profile, decad.ConstructionAxis{Origin: axisOrigin, Dir: axisDir},
		decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("revolve profile: %w", err)
	}
	return body, sk, nil
}

// revolveRho is revolveAbout on the frame axisFrame(origin, axis), revolved about the line through origin along axis.
func revolveRho(ctx context.Context, doc *decad.Document, origin, axis r3.Vec,
	build func(sk *sketch.Sketch) error) (*decad.Body, *sketch.Sketch, error) {
	f, err := axisFrame(origin, axis)
	if err != nil {
		return nil, nil, err
	}
	return revolveAbout(ctx, doc, f, origin, f.V(), build)
}

// pvert is one vertex of a polygon profile. A free vertex has no dimensions of its own: the caller positions it
// through the lines that meet there and rounds it with a sketch fillet.
type pvert struct {
	u, v  float64
	free  bool
	round float64
}

// polyLoop draws the closed polygon through vs. Every vertex that is not free is dimensioned from the origin. Line i
// runs from point i to point i+1, and the last line closes the loop.
func polyLoop(sk *sketch.Sketch, vs []pvert) ([]*sketch.Point, []*sketch.Line) {
	pts := make([]*sketch.Point, len(vs))
	for i, v := range vs {
		if v.free {
			pts[i] = sk.CreatePoint(v.u, v.v)
			continue
		}
		pts[i] = sketchcheck.DimensionPoint(sk, v.u, v.v)
	}
	lines := make([]*sketch.Line, len(vs))
	for i := range vs {
		lines[i] = sk.CreateLine(pts[i], pts[(i+1)%len(vs)])
	}
	return pts, lines
}

// roundCorners rounds every vertex of vs that has a positive round with a sketch fillet.
func roundCorners(sk *sketch.Sketch, vs []pvert, pts []*sketch.Point, lines []*sketch.Line) error {
	for i, v := range vs {
		if v.round <= 0 {
			continue
		}
		prev := lines[(i+len(vs)-1)%len(vs)]
		if _, err := sketch.CreateFillet(sk, prev, lines[i], pts[i], v.round); err != nil {
			return fmt.Errorf("round corner %d: %w", i, err)
		}
	}
	return nil
}

// lineDistance fixes a side line's position from the sketch origin: the origin lies on the line for coordinate 0,
// and is abs(coordinate) away from it otherwise.
func lineDistance(sk *sketch.Sketch, l *sketch.Line, coordinate float64) {
	if coordinate == 0 {
		sk.AddConstraint(sketch.NewPointOnLine(sk.Origin(), l))
		return
	}
	sk.AddConstraint(sketch.NewDistancePointLine(sk.Origin(), l, math.Abs(coordinate)))
}

// prismSketch draws the rectangle [u0,u1] x [v0,v1] in f's (U, V) with the corner radii corners (in the order
// (u0,v0), (u1,v0), (u1,v1), (u0,v1)) and returns it solved, verified and with its one profile. The side lines are
// fixed by their distances from the sketch origin, never the corner points, because a sketch fillet removes its
// corner point together with every constraint that names it.
func prismSketch(ctx context.Context, f r3.Frame, u0, v0, u1, v1 float64, corners [4]float64) (*sketch.Sketch,
	*sketch.Profile, error) {
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	ps := [4]*sketch.Point{
		sk.CreatePoint(u0, v0), sk.CreatePoint(u1, v0), sk.CreatePoint(u1, v1), sk.CreatePoint(u0, v1),
	}
	var ls [4]*sketch.Line
	for i := range ls {
		ls[i] = sk.CreateLine(ps[i], ps[(i+1)%4])
	}
	sk.AddConstraint(
		sketch.NewHorizontal(ls[0]),
		sketch.NewVertical(ls[1]),
		sketch.NewHorizontal(ls[2]),
		sketch.NewVertical(ls[3]),
	)
	lineDistance(sk, ls[0], v0)
	lineDistance(sk, ls[1], u1)
	lineDistance(sk, ls[2], v1)
	lineDistance(sk, ls[3], u0)
	for i, r := range corners {
		if r <= 0 {
			continue
		}
		if _, err := sketch.CreateFillet(sk, ls[(i+3)%4], ls[i], ps[i], r); err != nil {
			return nil, nil, fmt.Errorf("round plan corner %d: %w", i, err)
		}
	}
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	return sk, profile, nil
}

// prismFrom extrudes the rounded rectangle of prismSketch by height along f's normal.
func prismFrom(ctx context.Context, doc *decad.Document, f r3.Frame, u0, v0, u1, v1 float64, corners [4]float64,
	height float64) (*decad.Body, *sketch.Sketch, error) {
	sk, profile, err := prismSketch(ctx, f, u0, v0, u1, v1, corners)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(height), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude prism: %w", err)
	}
	return body, sk, nil
}

// box builds Box[x0,x1] x [y0,y1] x [z0,z1] as a rectangle on the plane z = z0 extruded along +z.
func box(ctx context.Context, doc *decad.Document, x0, x1, y0, y1, z0, z1 float64) (*decad.Body, *sketch.Sketch,
	error) {
	f, err := frameAt(r3.Vec{Z: z0})
	if err != nil {
		return nil, nil, fmt.Errorf("box frame: %w", err)
	}
	return prismFrom(ctx, doc, f, x0, y0, x1, y1, [4]float64{}, z1-z0)
}
