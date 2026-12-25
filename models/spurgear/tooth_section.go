package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned by angle radians
// about the sketch origin. It returns the solved, verified sketch and its
// six-curve profile. Gears whose base circle lies inside the root circle
// (embedded flanks) are rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) "+
			"are not supported", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the six-curve ordinary tooth without checking p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	last := p.Samples - 1

	rightPoints := make([]*sketch.Point, len(right))
	for i, at := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, at.x, at.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, at := range left {
		// The tip arc supplies the radius of the last left point.
		if i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, at.x, at.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, at.x, at.y)
	}
	leftAt := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftAt.x, leftAt.y)
	rightAt := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rightAt.x, rightAt.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth section right spline: %w", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth section left spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	s.CreateArc(center, rightRoot, leftRoot)

	profile, err := solveSingleProfile(ctx, s, "tooth section")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d boundary curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}
