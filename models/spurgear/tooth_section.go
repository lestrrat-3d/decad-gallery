package spurgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// toothPoints holds the sketch points of one ordinary tooth. The flank slices
// run from the base circle to the tip circle.
type toothPoints struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	rightAt, leftAt     point
}

// BuildToothSection draws one ordinary tooth on plane, turned counterclockwise
// by angle radians about the sketch origin, and returns the solved, verified
// sketch with its six-curve profile. Lengths in p are in millimeters. Embedded
// gears, whose base radius is inside the root circle, are rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) are not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws one ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth := createToothPoints(s, d, left, right)
	if err := drawToothSides(s, tooth); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The arc sweeps counterclockwise, so this is the short root arc.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	profile, err := singleProfile(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// createToothPoints creates the dimensioned flank and root points of one tooth.
func createToothPoints(s *sketch.Sketch, d dimensions, left, right []point) toothPoints {
	var t toothPoints
	for _, pt := range right {
		t.right = append(t.right, sketchcheck.DimensionPoint(s, pt.x, pt.y))
	}
	for i, pt := range left {
		// The tip arc supplies the other coordinate of the left tip.
		if i == len(left)-1 {
			t.left = append(t.left, sketchcheck.DimensionArcEnd(s, pt.x, pt.y))
			continue
		}
		t.left = append(t.left, sketchcheck.DimensionPoint(s, pt.x, pt.y))
	}
	t.leftAt = rootContact(left[0], d)
	t.rightAt = rootContact(right[0], d)
	t.leftRoot = sketchcheck.DimensionArcEnd(s, t.leftAt.x, t.leftAt.y)
	t.rightRoot = sketchcheck.DimensionPoint(s, t.rightAt.x, t.rightAt.y)
	return t
}

// drawToothSides draws the radial lines, flank splines and tip arc of a tooth.
func drawToothSides(s *sketch.Sketch, t toothPoints) error {
	s.CreateLine(t.rightRoot, t.right[0])
	if _, err := s.CreateFitSpline(t.right...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), t.right[len(t.right)-1], t.left[len(t.left)-1])
	if _, err := s.CreateFitSpline(t.left...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(t.left[0], t.leftRoot)
	return nil
}
