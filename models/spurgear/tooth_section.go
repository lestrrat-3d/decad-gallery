package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// ordinaryTooth is the dimensioned point set of one ordinary tooth.
type ordinaryTooth struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	rightRootXY         point
	leftRootXY          point
}

// dimensionOrdinaryTooth creates the dimensioned flank and root points of one
// ordinary tooth from base-to-tip left and right samples.
func dimensionOrdinaryTooth(s *sketch.Sketch, left, right []point, d dimensions) ordinaryTooth {
	var t ordinaryTooth
	last := len(left) - 1
	t.right = make([]*sketch.Point, len(right))
	for i, q := range right {
		t.right[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	t.left = make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == last {
			t.left[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		t.left[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	t.leftRootXY = rootContact(left[0], d)
	t.rightRootXY = rootContact(right[0], d)
	t.leftRoot = sketchcheck.DimensionArcEnd(s, t.leftRootXY.x, t.leftRootXY.y)
	t.rightRoot = sketchcheck.DimensionPoint(s, t.rightRootXY.x, t.rightRootXY.y)
	return t
}

// drawOrdinaryFlanks draws the right radial line, right spline, tip arc, left
// spline and left radial line of one dimensioned ordinary tooth.
func drawOrdinaryFlanks(s *sketch.Sketch, t ordinaryTooth) error {
	center := s.Origin()
	last := len(t.right) - 1
	s.CreateLine(t.rightRoot, t.right[0])
	if _, err := s.CreateFitSpline(t.right...); err != nil {
		return fmt.Errorf("right flank: %w", err)
	}
	s.CreateArc(center, t.right[last], t.left[last])
	if _, err := s.CreateFitSpline(t.left...); err != nil {
		return fmt.Errorf("left flank: %w", err)
	}
	s.CreateLine(t.left[0], t.leftRoot)
	return nil
}

// BuildToothSection draws one ordinary six-curve tooth section on plane,
// turned by angle about the sketch origin, and returns the solved, verified
// sketch and its profile.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, errors.New("tooth section: nil context")
	}
	if world == nil {
		return nil, nil, errors.New("tooth section: nil world")
	}
	if plane == nil {
		return nil, nil, errors.New("tooth section: nil plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v is not finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) have no standalone tooth section",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary tooth section without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	t := dimensionOrdinaryTooth(s, left, right, d)
	if err := drawOrdinaryFlanks(s, t); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	s.CreateArc(s.Origin(), t.rightRoot, t.leftRoot)
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("tooth section: solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: verify: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, nil, fmt.Errorf("tooth section: got %d profiles, want 1 valid profile", len(profiles))
	}
	profile := profiles[0]
	if got := len(profile.Outer); got != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d outer curves, want 6", got)
	}
	return s, profile, nil
}
