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
// profile. Lengths in p are millimeters. It rejects parameters whose flanks
// cross the root circle (an embedded tooth).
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
		return nil, nil, fmt.Errorf("tooth section: embedded tooth (base radius %v below root radius %v) is not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightRoot, leftRoot, err := drawTooth(s, d, left, right)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// Counter-clockwise from right to left is the short arc; the profile walks it in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d outer curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}

// drawTooth draws the radial lines, flank splines and tip arc of one ordinary
// tooth and returns its right and left root points.
func drawTooth(s *sketch.Sketch, d dimensions, left, right []point) (*sketch.Point, *sketch.Point, error) {
	rightPoints := rightFlankPoints(s, right)
	leftPoints := leftFlankPoints(s, left)
	leftContact := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightContact := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("right flank spline: %w", err)
	}
	last := len(rightPoints) - 1
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	// The left spline keeps its base-to-tip direction; the profile walks it in reverse.
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	return rightRoot, leftRoot, nil
}

// rightFlankPoints dimensions both coordinates of every right flank point.
func rightFlankPoints(s *sketch.Sketch, flank []point) []*sketch.Point {
	out := make([]*sketch.Point, len(flank))
	for i, q := range flank {
		out[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return out
}

// leftFlankPoints leaves the tip one dimension, because the tip arc fixes its radius.
func leftFlankPoints(s *sketch.Sketch, flank []point) []*sketch.Point {
	out := make([]*sketch.Point, len(flank))
	for i, q := range flank {
		if i == len(flank)-1 {
			out[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		out[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return out
}

func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("got %d profiles, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("profile is not valid")
	}
	return profiles[0], nil
}
