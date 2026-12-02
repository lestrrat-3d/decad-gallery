// Package cubepuzzle builds a 3x3 twisty cube puzzle from exact Decad bodies: 8 corner, 12 edge and 6 center
// pieces that turn on a concentric spherical shell, a printed sphere or spider core, six center stacks and 54 tiles.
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

// NewDocument returns a Decad document with the model's chain tolerance. Options follow the tolerance option.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	all := append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(ChainTolerance))}, opts...)
	return decad.New(all...)
}

// wrap names the step that failed and keeps the cause.
func wrap(step string, err error) error {
	return fmt.Errorf("cubepuzzle: %s: %w", step, err)
}

// mm returns v millimeters.
func mm(v float64) units.Value {
	return units.Millimeters(v)
}

// checkCtx returns a wrapped context error before a major step.
func checkCtx(ctx context.Context, step string) error {
	if err := ctx.Err(); err != nil {
		return wrap(step, err)
	}
	return nil
}

// newSketch makes a world, a plane from the frame and a sketch on the plane. Its error is not prefixed.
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

// solveVerified solves the sketch and requires it fully constrained. Its error is not prefixed.
func solveVerified(ctx context.Context, sk *sketch.Sketch) error {
	if _, err := sk.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// soleProfile returns the one valid profile without holes. Its error is not prefixed.
func soleProfile(sk *sketch.Sketch) (*sketch.Profile, error) {
	var chosen *sketch.Profile
	count := 0
	for _, p := range sk.Profiles() {
		if !p.Valid || len(p.Holes) != 0 {
			continue
		}
		count++
		chosen = p
	}
	if count != 1 {
		return nil, fmt.Errorf("select profile: want exactly one valid profile without holes, got %d", count)
	}
	return chosen, nil
}

// finishSketch solves and verifies the sketch and returns its sole profile. Its error is not prefixed.
func finishSketch(ctx context.Context, sk *sketch.Sketch) (*sketch.Profile, error) {
	if err := solveVerified(ctx, sk); err != nil {
		return nil, err
	}
	return soleProfile(sk)
}

// lineAtDistance holds a line at the given distance from the sketch origin; zero puts the origin on the line.
func lineAtDistance(sk *sketch.Sketch, l *sketch.Line, d float64) sketch.Constraint {
	if d == 0 {
		return sketch.NewPointOnLine(sk.Origin(), l)
	}
	return sketch.NewDistancePointLine(sk.Origin(), l, math.Abs(d))
}

// xyFrame is the frame at origin with U = +X and V = +Y.
func xyFrame(origin r3.Vec) (r3.Frame, error) {
	return r3.NewFrame(origin, r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

// drawBall draws the semicircle of Ball(r) and its diameter on the X axis. The arc runs counter-clockwise from
// (-r, 0) to (r, 0), below the axis.
func drawBall(sk *sketch.Sketch, r float64) {
	origin := sk.Origin()
	a := sk.CreatePoint(-r, 0)
	b := sk.CreatePoint(r, 0)
	arc := sk.CreateArc(origin, a, b)
	axis := sk.CreateLine(a, b)
	sk.AddConstraint(sketch.NewRadius(arc, r), sketch.NewVerticalDistance(origin, a, 0), sketch.NewHorizontal(axis))
}

// ball builds Ball(r) at the origin: a full revolve of a semicircle about the X axis.
func ball(ctx context.Context, doc *decad.Document, r float64) (*decad.Body, *sketch.Sketch, error) {
	if err := checkCtx(ctx, "ball"); err != nil {
		return nil, nil, err
	}
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("ball frame", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("ball sketch", err)
	}
	drawBall(sk, r)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, wrap("ball sketch", err)
	}
	body, err := decad.Revolve(doc, sk, profile,
		decad.ConstructionAxis{Origin: r3.Vec{}, Dir: r3.NewVec(1, 0, 0)}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, wrap("ball revolve", err)
	}
	return body, sk, nil
}

// revolveAbout makes a sketch on f, lets build add the closed profile, finishes the sketch and revolves the profile
// fully about the construction axis. The axis lies in the sketch plane.
func revolveAbout(ctx context.Context, doc *decad.Document, f r3.Frame, axisOrigin, axisDir r3.Vec,
	build func(sk *sketch.Sketch) error) (*decad.Body, *sketch.Sketch, error) {
	if err := checkCtx(ctx, "revolve"); err != nil {
		return nil, nil, err
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("revolve sketch", err)
	}
	if err := build(sk); err != nil {
		return nil, nil, wrap("revolve profile", err)
	}
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, wrap("revolve sketch", err)
	}
	body, err := decad.Revolve(doc, sk, profile,
		decad.ConstructionAxis{Origin: axisOrigin, Dir: axisDir}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, wrap("revolve", err)
	}
	return body, sk, nil
}

// axisFrame returns the frame at origin whose V is axis and whose U is the first of +X, +Y, +Z that is not parallel
// to axis, orthogonalized against it.
func axisFrame(origin, axis r3.Vec) (r3.Frame, error) {
	v, ok := axis.Normalize()
	if !ok {
		return r3.Frame{}, fmt.Errorf("axis frame: axis must not be zero")
	}
	for _, e := range []r3.Vec{r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0), r3.NewVec(0, 0, 1)} {
		if e.Cross(v).Len() < 1e-9 {
			continue
		}
		u, ok := e.Sub(v.Scale(e.Dot(v))).Normalize()
		if !ok {
			continue
		}
		return r3.NewFrame(origin, u, v)
	}
	return r3.Frame{}, fmt.Errorf("axis frame: no frame for axis")
}

// revolveRho revolves a profile drawn in (rho, a) about the line through origin along axis.
func revolveRho(ctx context.Context, doc *decad.Document, origin, axis r3.Vec,
	build func(sk *sketch.Sketch) error) (*decad.Body, *sketch.Sketch, error) {
	f, err := axisFrame(origin, axis)
	if err != nil {
		return nil, nil, wrap("revolve frame", err)
	}
	return revolveAbout(ctx, doc, f, origin, axis, build)
}

// unionBodies unions a and b.
func unionBodies(ctx context.Context, step string, a, b *decad.Body) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Union(a, b).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// cutBody cuts tool from target.
func cutBody(ctx context.Context, step string, target, tool *decad.Body) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Cut(target, tool).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// intersectBodies intersects a and b.
func intersectBodies(ctx context.Context, step string, a, b *decad.Body) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Intersect(a, b).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// filletBody rounds the selected edges.
func filletBody(ctx context.Context, step string, b *decad.Body, sel decad.EdgeSelector, r float64) (*decad.Body,
	error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Fillet(b, sel, mm(r)).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// chamferBody chamfers the selected edges with an equal setback.
func chamferBody(ctx context.Context, step string, b *decad.Body, sel decad.EdgeSelector, d float64) (*decad.Body,
	error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Chamfer(b, sel, mm(d)).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// transformBody moves a body by t.
func transformBody(ctx context.Context, step string, b *decad.Body, t r3.Transform) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Transform(b, t).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// translateBody moves a body by the pure translation v.
func translateBody(ctx context.Context, step string, b *decad.Body, v r3.Vec) (*decad.Body, error) {
	t, err := r3.Translation(v)
	if err != nil {
		return nil, wrap(step, err)
	}
	return transformBody(ctx, step, b, t)
}

// extrudeAlong extrudes the profile along the sketch normal by length.
func extrudeAlong(ctx context.Context, step string, doc *decad.Document, sk *sketch.Sketch, profile *sketch.Profile,
	length float64) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	out, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(length), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// loopsOfBothCaps selects the outer loops of both caps of an extrude.
func loopsOfBothCaps(b *decad.Body) *decad.EdgeQuery {
	return decad.Edges(decad.OuterLoopOf(decad.CapStart(b))).Or(decad.OuterLoopOf(decad.CapEnd(b)))
}

// requireSolid returns an error naming the part when it is not solid.
func requireSolid(b *decad.Body, part string) error {
	if !b.IsSolid() {
		return fmt.Errorf("cubepuzzle: %s is not solid", part)
	}
	return nil
}
