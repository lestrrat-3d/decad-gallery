package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns one solved, verified ordinary tooth section on plane.
// Angle rotates the tooth in sketch coordinates and is in radians.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth section requires base radius %v to be at least root radius %v", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	lp, rp := dimensionFlanks(s, left, right, false)
	lr, rr := dimensionRoots(s, rootContact(left[0], d), rootContact(right[0], d))
	s.CreateLine(rr, rp[0])
	if _, _, err := createFlanks(s, lp, rp, 0); err != nil {
		return nil, nil, err
	}
	s.CreateLine(lp[0], lr)
	// The profile traverses the short closing arc in reverse.
	s.CreateArc(s.Origin(), rr, lr)
	profile, err := singleProfile(ctx, s, "tooth section", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

func dimensionFlanks(s *sketch.Sketch, left, right []point, freeLeftBase bool) ([]*sketch.Point, []*sketch.Point) {
	lp, rp := make([]*sketch.Point, len(left)), make([]*sketch.Point, len(right))
	for i, p := range right {
		rp[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	for i, p := range left {
		if i == len(left)-1 || (freeLeftBase && i == 0) {
			lp[i] = sketchcheck.DimensionArcEnd(s, p.x, p.y)
			continue
		}
		lp[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	return lp, rp
}

func dimensionRoots(s *sketch.Sketch, left, right point) (*sketch.Point, *sketch.Point) {
	lp := sketchcheck.DimensionArcEnd(s, left.x, left.y)
	rp := sketchcheck.DimensionPoint(s, right.x, right.y)
	return lp, rp
}

func createFlanks(s *sketch.Sketch, left, right []*sketch.Point, k int) (*sketch.FitSpline, *sketch.FitSpline, error) {
	rightSpline, err := s.CreateFitSpline(right...)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth %d right flank spline: %w", k, err)
	}
	s.CreateArc(s.Origin(), right[len(right)-1], left[len(left)-1])
	leftSpline, err := s.CreateFitSpline(left...)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth %d left flank spline: %w", k, err)
	}
	return leftSpline, rightSpline, nil
}

func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		sample := mirroredInvolute(d.base, radius)
		flank := rotate(sample.x, sample.y, beta)
		return math.Atan2(flank.y, flank.x)
	}
	limit := math.Pi / float64(p.Teeth)
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if rootAngle := halfAngle(d.root); rootAngle >= limit {
		return 0, fmt.Errorf("root circle radius %v has flank half-angle %v, which must be below %v", d.root, rootAngle, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
			continue
		}
		hi = mid
	}
	return (hi + d.root) / 2, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("find embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	lp, rp := dimensionFlanks(s, left, right, true)
	if _, _, err := createFlanks(s, lp, rp, 0); err != nil {
		return nil, nil, fmt.Errorf("draw embedded tooth: %w", err)
	}
	s.CreateArc(s.Origin(), rp[0], lp[0])
	profile, err := singleProfile(ctx, s, "embedded tooth", 4)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}
