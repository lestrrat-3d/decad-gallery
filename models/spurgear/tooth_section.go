package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// toothPoints holds the sketch points of one ordinary tooth.
type toothPoints struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	rightContact        point
	leftContact         point
}

// createToothPoints creates the dimensioned flank and root points of one ordinary tooth at angle radians.
func createToothPoints(s *sketch.Sketch, p Params, d dimensions, angle float64) toothPoints {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	var out toothPoints
	for _, xy := range right {
		out.right = append(out.right, sketchcheck.DimensionPoint(s, xy.x, xy.y))
	}
	for i, xy := range left {
		// The tip arc's radius relation supplies the left tip's other coordinate.
		if i == len(left)-1 {
			out.left = append(out.left, sketchcheck.DimensionArcEnd(s, xy.x, xy.y))
			continue
		}
		out.left = append(out.left, sketchcheck.DimensionPoint(s, xy.x, xy.y))
	}
	out.leftContact = rootContact(left[0], d)
	out.rightContact = rootContact(right[0], d)
	out.leftRoot = sketchcheck.DimensionArcEnd(s, out.leftContact.x, out.leftContact.y)
	out.rightRoot = sketchcheck.DimensionPoint(s, out.rightContact.x, out.rightContact.y)
	return out
}

// drawToothSides draws the right line and flank, the tip arc, and the left flank and line of one ordinary tooth.
func drawToothSides(s *sketch.Sketch, tp toothPoints, tooth int) error {
	last := len(tp.right) - 1
	s.CreateLine(tp.rightRoot, tp.right[0])
	if _, err := s.CreateFitSpline(tp.right...); err != nil {
		return fmt.Errorf("tooth %d right flank spline: %w", tooth, err)
	}
	s.CreateArc(s.Origin(), tp.right[last], tp.left[last])
	if _, err := s.CreateFitSpline(tp.left...); err != nil {
		return fmt.Errorf("tooth %d left flank spline: %w", tooth, err)
	}
	s.CreateLine(tp.left[0], tp.leftRoot)
	return nil
}

// solveSketch solves s and requires it to be fully constrained.
func solveSketch(ctx context.Context, s *sketch.Sketch, name string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve %s: %w", name, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify %s: %w", name, err)
	}
	return nil
}

// singleProfile returns the only region of s, requiring it to be valid with the given outer curve count.
func singleProfile(s *sketch.Sketch, name string, curves int) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s: got %d profiles, expected 1", name, len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("%s: got 0 valid profiles, expected 1", name)
	}
	if curves > 0 && len(profiles[0].Outer) != curves {
		return nil, fmt.Errorf("%s: got %d boundary curves, expected %d", name, len(profiles[0].Outer), curves)
	}
	return profiles[0], nil
}

// buildToothSection draws one ordinary tooth at angle radians without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	tp := createToothPoints(s, p, d, angle)
	if err := drawToothSides(s, tp, 0); err != nil {
		return nil, nil, err
	}
	// The region walks this short arc in reverse.
	s.CreateArc(s.Origin(), tp.rightRoot, tp.leftRoot)
	if err := solveSketch(ctx, s, "tooth sketch"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "tooth sketch", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// BuildToothSection returns the solved sketch and six-curve profile of one ordinary tooth on plane, centered at
// angle radians from the sketch X axis. Lengths in p are millimeters. Embedded gears (base radius below root
// radius) are rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("tooth section: context, world and plane must be non-nil")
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
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}
