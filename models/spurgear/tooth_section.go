package spurgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth, turned by angle radians about the
// sketch origin, on plane. It returns the solved, verified sketch and its
// six-curve profile. Lengths are in millimeters. Gears whose base circle lies
// inside the root circle (embedded flanks) are rejected.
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
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) are not supported", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the six-curve tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightPoints := dimensionRight(s, right)
	leftPoints := dimensionLeft(s, left, false)
	leftContact := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightContact := rootContact(right[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth right spline: %w", err)
	}
	s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("tooth left spline: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	// Counter-clockwise from right to left is the short root arc.
	s.CreateArc(center, rightRoot, leftRoot)

	profile, err := solveSingle(ctx, s, "tooth")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}

// dimensionRight places every right-flank point with both coordinates.
func dimensionRight(s *sketch.Sketch, samples []point) []*sketch.Point {
	out := make([]*sketch.Point, len(samples))
	for i, v := range samples {
		out[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
	}
	return out
}

// dimensionLeft places the left-flank points. The tip, and the first point when
// firstOnArc is set, take one coordinate; their arc supplies the other.
func dimensionLeft(s *sketch.Sketch, samples []point, firstOnArc bool) []*sketch.Point {
	out := make([]*sketch.Point, len(samples))
	for i, v := range samples {
		if i == len(samples)-1 || (firstOnArc && i == 0) {
			out[i] = sketchcheck.DimensionArcEnd(s, v.x, v.y)
			continue
		}
		out[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
	}
	return out
}

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("%s solve: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("%s verification: %w", stage, err)
	}
	return nil
}

// solveSingle solves and verifies s and returns its one valid profile.
func solveSingle(ctx context.Context, s *sketch.Sketch, stage string) (*sketch.Profile, error) {
	if err := solveAndVerify(ctx, s, stage); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("%s profile: got %d profiles, expected 1 valid profile", stage, len(profiles))
	}
	return profiles[0], nil
}
