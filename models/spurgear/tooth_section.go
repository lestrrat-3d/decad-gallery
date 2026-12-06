package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns a solved and verified ordinary tooth section on
// plane, rotated about the sketch origin by angle in radians.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth section with base radius %v below root radius %v", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions,
	angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create ordinary tooth sketch: %w", err)
	}
	tooth := dimensionOrdinaryTooth(s, p, d, angle)
	if err := tooth.draw(s); err != nil {
		return nil, nil, fmt.Errorf("draw tooth 0: %w", err)
	}
	// The outline traverses the short closing arc in reverse.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	profile, err := singleProfile(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("ordinary tooth profile: %w", err)
	}
	return s, profile, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	closing, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closing, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	l, r := dimensionFlanks(s, left, right, true)
	if _, _, err := drawFlanks(s, l, r); err != nil {
		return nil, nil, fmt.Errorf("draw embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), r[0], l[0])
	profile, err := singleProfile(ctx, s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth profile: %w", err)
	}
	return s, profile, nil
}

func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	limit := math.Pi / float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		flank := mirroredInvolute(d.base, radius)
		left := rotate(flank.x, flank.y, beta)
		return math.Atan2(left.y, left.x)
	}
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if halfAngle(d.root) >= limit {
		return 0, fmt.Errorf("root circle radius %v does not separate adjacent teeth", d.root)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

type ordinaryTooth struct {
	left, right               []*sketch.Point
	leftRoot, rightRoot       *sketch.Point
	leftContact, rightContact point
}

func dimensionOrdinaryTooth(s *sketch.Sketch, p Params, d dimensions, angle float64) ordinaryTooth {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	l, r := dimensionFlanks(s, left, right, false)
	lc, rc := rootContact(left[0], d), rootContact(right[0], d)
	lr := sketchcheck.DimensionArcEnd(s, lc.x, lc.y)
	rr := sketchcheck.DimensionPoint(s, rc.x, rc.y)
	return ordinaryTooth{left: l, right: r, leftRoot: lr, rightRoot: rr, leftContact: lc, rightContact: rc}
}

func (t ordinaryTooth) draw(s *sketch.Sketch) error {
	s.CreateLine(t.rightRoot, t.right[0])
	if _, _, err := drawFlanks(s, t.left, t.right); err != nil {
		return err
	}
	s.CreateLine(t.left[0], t.leftRoot)
	return nil
}

func dimensionFlanks(s *sketch.Sketch, left, right []point, closingArc bool) ([]*sketch.Point, []*sketch.Point) {
	l := make([]*sketch.Point, len(left))
	r := make([]*sketch.Point, len(right))
	for i, p := range right {
		r[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	for i, p := range left {
		if i == len(left)-1 || (closingArc && i == 0) {
			l[i] = sketchcheck.DimensionArcEnd(s, p.x, p.y)
			continue
		}
		l[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	return l, r
}

func drawFlanks(s *sketch.Sketch, left, right []*sketch.Point) (*sketch.FitSpline, *sketch.FitSpline, error) {
	r, err := s.CreateFitSpline(right...)
	if err != nil {
		return nil, nil, fmt.Errorf("create right fit spline: %w", err)
	}
	s.CreateArc(s.Origin(), right[len(right)-1], left[len(left)-1])
	l, err := s.CreateFitSpline(left...)
	if err != nil {
		return nil, nil, fmt.Errorf("create left fit spline: %w", err)
	}
	return l, r, nil
}
