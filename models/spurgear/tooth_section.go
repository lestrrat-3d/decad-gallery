package spurgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// buildToothSection draws one ordinary six-curve tooth turned by angle radians.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := flankPoints(s, left, right)
	leftAt := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftAt.x, leftAt.y)
	rightAt := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rightAt.x, rightAt.y)

	last := p.Samples - 1
	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth right spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth left spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	// The region walks this short arc in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)

	profile, err := solveOne(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// BuildToothSection draws one ordinary tooth on plane, turned by angle radians about the sketch
// origin, and returns the solved sketch and its profile. Lengths are in millimeters. It rejects
// parameters whose flanks cross the root circle (embedded gears).
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("tooth section: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) are not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
