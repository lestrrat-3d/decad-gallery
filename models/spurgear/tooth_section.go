package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// toothPoints holds the sketch points and curves of one ordinary tooth.
type toothPoints struct {
	leftRoot, rightRoot *sketch.Point
}

// drawFlank creates the dimensioned points of one flank. A point for which single returns true
// receives one dimension; a nil single dimensions every point twice.
func drawFlank(s *sketch.Sketch, flank []point, single func(int) bool) []*sketch.Point {
	out := make([]*sketch.Point, len(flank))
	for i, q := range flank {
		if single != nil && single(i) {
			out[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		out[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return out
}

// drawTooth draws the five curves of one ordinary tooth, from right root to left root.
func drawTooth(s *sketch.Sketch, p Params, d dimensions, angle float64, k int) (toothPoints, [2]point, error) {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	last := p.Samples - 1
	rightPoints := drawFlank(s, right, nil)
	leftPoints := drawFlank(s, left, func(i int) bool { return i == last })
	leftContact := rootContact(left[0], d)
	rightContact := rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return toothPoints{}, [2]point{}, fmt.Errorf("tooth %d right flank spline: %w", k, err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return toothPoints{}, [2]point{}, fmt.Errorf("tooth %d left flank spline: %w", k, err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	return toothPoints{leftRoot: leftRoot, rightRoot: rightRoot}, [2]point{rightContact, leftContact}, nil
}

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// singleProfile returns the only profile of s, requiring it to be valid.
func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("got %d profiles, want 1 valid profile", len(profiles))
	}
	return profiles[0], nil
}

// buildToothSection draws one ordinary tooth at angle radians on plane.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	tooth, _, err := drawTooth(s, p, d, angle, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The counter-clockwise arc from right to left is the short root arc.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section profile: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section has %d curves, want 6", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildToothSection returns the solved sketch and profile of one ordinary tooth on plane, turned
// by angle radians about the sketch origin. Lengths in p are in millimeters. Embedded flanks
// (base radius below root radius) are rejected.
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
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) are not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
