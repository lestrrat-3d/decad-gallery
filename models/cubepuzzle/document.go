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

// NewDocument returns a Decad document that carries the cube puzzle's chain tolerance. The chain tolerance option
// comes first, so a caller's options may override it.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	tolerance := decad.WithChainTolerance(units.Millimeters(ChainTolerance))
	return decad.New(append([]decad.DocumentOption{tolerance}, opts...)...)
}

// wrap names the step that failed.
func wrap(step string, err error) error {
	return fmt.Errorf("cubepuzzle: %s: %w", step, err)
}

// mm is a length in millimeters.
func mm(v float64) units.Value {
	return units.Millimeters(v)
}

// checkCtx wraps a cancelled context with the step that was about to run.
func checkCtx(ctx context.Context, step string) error {
	if err := ctx.Err(); err != nil {
		return wrap(step, err)
	}
	return nil
}

// newSketch makes a world, a plane from the frame and a sketch on it.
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

// solveVerified solves the sketch and requires it fully constrained, with no redundancy and no conflict.
func solveVerified(ctx context.Context, sk *sketch.Sketch) error {
	if _, err := sk.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// soleProfile returns the one valid profile of the sketch that has no holes.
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

// finishSketch solves and verifies the sketch, then returns its one profile.
func finishSketch(ctx context.Context, sk *sketch.Sketch) (*sketch.Profile, error) {
	if err := solveVerified(ctx, sk); err != nil {
		return nil, err
	}
	return soleProfile(sk)
}

// standardFrame is the frame at the origin with U = +X and V = +Y.
func standardFrame(origin r3.Vec) (r3.Frame, error) {
	f, err := r3.NewFrame(origin, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return r3.Frame{}, fmt.Errorf("create frame: %w", err)
	}
	return f, nil
}

// axisLine adds a horizontal or vertical line from a to b, held at coord from the sketch origin: y for a horizontal
// line, x for a vertical one.
func axisLine(sk *sketch.Sketch, a, b *sketch.Point, horizontal bool, coord float64) *sketch.Line {
	l := sk.CreateLine(a, b)
	axisLineConstraints(sk, l, horizontal, coord)
	return l
}

// axisLineConstraints holds an existing line horizontal or vertical, at coord from the sketch origin.
func axisLineConstraints(sk *sketch.Sketch, l *sketch.Line, horizontal bool, coord float64) {
	if horizontal {
		sk.AddConstraint(sketch.NewHorizontal(l))
	} else {
		sk.AddConstraint(sketch.NewVertical(l))
	}
	if coord == 0 {
		sk.AddConstraint(sketch.NewPointOnLine(sk.Origin(), l))
		return
	}
	sk.AddConstraint(sketch.NewDistancePointLine(sk.Origin(), l, math.Abs(coord)))
}

// ball builds Ball(r) at the origin: a full revolve of a semicircle about the X axis. The arc starts on the axis, so
// Decad records the sphere's radius exactly.
func ball(ctx context.Context, doc *decad.Document, r float64) (*decad.Body, *sketch.Sketch, error) {
	f, err := standardFrame(r3.Vec{})
	if err != nil {
		return nil, nil, err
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
// fully about the construction axis. The axis lies in the sketch plane and the profile lies on one side of it.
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

// axisFrame returns the frame at origin whose V is axis and whose U is the first of +X, +Y, +Z that is not parallel
// to axis, made orthogonal to axis. Revolve profiles for a center, a bore or a sleeve are drawn in (rho, a) with
// U = rho and V = the axis.
func axisFrame(origin, axis r3.Vec) (r3.Frame, error) {
	v, ok := axis.Normalize()
	if !ok {
		return r3.Frame{}, fmt.Errorf("axis frame: zero axis")
	}
	candidates := []r3.Vec{{X: 1}, {Y: 1}, {Z: 1}}
	for _, c := range candidates {
		u := c.Sub(v.Scale(c.Dot(v)))
		if u.Len() < 1e-6 {
			continue
		}
		u, _ = u.Normalize()
		f, err := r3.NewFrame(origin, u, v)
		if err != nil {
			return r3.Frame{}, fmt.Errorf("axis frame: %w", err)
		}
		return f, nil
	}
	return r3.Frame{}, fmt.Errorf("axis frame: no direction across the axis")
}

// revolveRho is revolveAbout on axisFrame(origin, axis) with the axis through origin.
func revolveRho(ctx context.Context, doc *decad.Document, origin, axis r3.Vec,
	build func(sk *sketch.Sketch) error) (*decad.Body, *sketch.Sketch, error) {
	f, err := axisFrame(origin, axis)
	if err != nil {
		return nil, nil, err
	}
	return revolveAbout(ctx, doc, f, origin, axis, build)
}

// polygonWith creates the points of a closed polygon and the lines between consecutive points, the last line closing
// the loop.
func polygonWith(sk *sketch.Sketch, pts [][2]float64) ([]*sketch.Point, []*sketch.Line) {
	ps := make([]*sketch.Point, len(pts))
	for i, p := range pts {
		ps[i] = sk.CreatePoint(p[0], p[1])
	}
	ls := make([]*sketch.Line, len(pts))
	for i := range ps {
		ls[i] = sk.CreateLine(ps[i], ps[(i+1)%len(ps)])
	}
	return ps, ls
}
