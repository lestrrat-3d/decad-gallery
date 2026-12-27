package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned by angle radians
// about the sketch origin, and returns the verified sketch and its six-curve
// profile. Lengths in p are millimeters. Embedded gears, whose base radius is
// below the root radius, are rejected.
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
		return nil, nil, fmt.Errorf("tooth section: embedded flanks are not supported: base radius %v is below root radius %v", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightPoints := dimensionRight(s, right)
	leftPoints := dimensionLeft(s, left)
	l := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, l.x, l.y)
	r := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, r.x, r.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth section right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth section left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	s.CreateArc(s.Origin(), rightRoot, leftRoot)

	profile, err := singleProfile(ctx, s, "tooth section", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// dimensionRight fully dimensions every right-flank point.
func dimensionRight(s *sketch.Sketch, flank []point) []*sketch.Point {
	points := make([]*sketch.Point, len(flank))
	for i, q := range flank {
		points[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return points
}

// dimensionLeft dimensions a left flank, leaving the tip's radius to its arc.
func dimensionLeft(s *sketch.Sketch, flank []point) []*sketch.Point {
	points := make([]*sketch.Point, len(flank))
	for i, q := range flank {
		if i == len(flank)-1 {
			points[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		points[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return points
}
