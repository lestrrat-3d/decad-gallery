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
// six-curve profile. A gear whose base circle lies inside its root circle has no
// standalone tooth and is rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("tooth section: nil context")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("tooth section: nil world")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("tooth section: nil plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks are not supported (base radius %v < root radius %v)",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary tooth of already validated parameters.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth, err := drawOrdinaryTooth(s, d, left, right)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The short root arc runs from the right root to the left root; the region
	// walks it in reverse.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: %d outer curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}

// toothRoots holds the two root points of one drawn ordinary tooth.
type toothRoots struct {
	rightRoot, leftRoot *sketch.Point
	rightAt, leftAt     point
}

// drawOrdinaryTooth draws the radial lines, flank splines and tip arc of one
// tooth. The caller closes or joins the root side.
func drawOrdinaryTooth(s *sketch.Sketch, d dimensions, left, right []point) (toothRoots, error) {
	last := len(right) - 1
	rightPoints := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}

	roots := toothRoots{
		rightAt: rootContact(right[0], d),
		leftAt:  rootContact(left[0], d),
	}
	roots.leftRoot = sketchcheck.DimensionArcEnd(s, roots.leftAt.x, roots.leftAt.y)
	roots.rightRoot = sketchcheck.DimensionPoint(s, roots.rightAt.x, roots.rightAt.y)

	s.CreateLine(roots.rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return toothRoots{}, fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	// The left spline keeps its base-to-tip direction; the profile walks it in
	// reverse.
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return toothRoots{}, fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], roots.leftRoot)
	return roots, nil
}

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

// singleProfile returns the only region of s, which must be valid.
func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%d profiles, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("profile is not valid")
	}
	return profiles[0], nil
}
