package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary (unfilleted) tooth on plane, turned by
// angle radians about the sketch origin. The six-curve profile is two radial
// lines, two flank splines, a tip arc and a root arc. It returns the solved,
// fully constrained sketch and its profile. Gears whose flanks cross the root
// circle (embedded flanks) are rejected. ctx, world and plane must not be nil.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := requireSketchArguments(ctx, world, plane); err != nil {
		return nil, nil, err
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section does not support embedded flanks: base radius %v must be at least root radius %v",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightRoot, leftRoot, err := drawOrdinaryTooth(s, d, left, right, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// Counter-clockwise from right to left is the short arc; the profile
	// walks it in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	if err := solveSketch(ctx, s, "tooth"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "tooth")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d boundary curves, expected %d", len(profile.Outer), 6)
	}
	return s, profile, nil
}

// drawOrdinaryTooth adds one tooth's dimensioned points, radial lines, flank
// splines and tip arc to s, returning its right and left root points. When
// previousLeftRoot is not nil, the root arc from it to this tooth is added too.
func drawOrdinaryTooth(s *sketch.Sketch, d dimensions, left, right []point,
	previousLeftRoot *sketch.Point) (*sketch.Point, *sketch.Point, error) {
	last := len(left) - 1
	leftPoints := make([]*sketch.Point, len(left))
	rightPoints := make([]*sketch.Point, len(right))
	for i := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
	}
	for i := range left {
		if i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
	}
	leftContact := rootContact(left[0], d)
	rightContact := rootContact(right[0], d)
	// The left root keeps one freedom for the root arc's radius to settle.
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	center := s.Origin()
	if previousLeftRoot != nil {
		s.CreateArc(center, previousLeftRoot, rightRoot)
	}
	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("create right flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("create left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	return rightRoot, leftRoot, nil
}
