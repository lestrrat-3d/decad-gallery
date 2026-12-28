package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned by angle radians
// about the sketch origin, and returns the solved sketch with its six-curve
// profile. Lengths in p are millimeters. The world, plane and context must not be
// nil. Parameters whose flanks cross the root circle (the embedded case) are
// rejected; BuildProfile serves them.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("tooth section: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf(
			"tooth section: embedded flanks are not supported (base_radius %v is below root_radius %v)",
			d.base, d.root)
	}
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// buildToothSection draws the ordinary tooth for parameters that the caller has
// already validated.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)

	rightPoints := make([]*sketch.Point, len(right))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	last := len(left) - 1
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range left[:last] {
		leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	// The tip arc supplies the radius of the left tip.
	leftPoints[last] = sketchcheck.DimensionArcEnd(s, left[last].x, left[last].y)

	leftContact := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightContact := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth 0 right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth 0 left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	// Arcs run counterclockwise, so this is the short root arc; the profile
	// walks it in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)

	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d boundary curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}
