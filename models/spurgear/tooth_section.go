package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned by angle radians
// about the sketch origin, and returns the verified sketch and its six-curve
// profile. Lengths are in millimeters. It rejects parameters whose base circle
// lies inside the root circle (the embedded branch).
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section does not support embedded flanks: base radius %v is below root radius %v",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func checkProfileArguments(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if world == nil {
		return errors.New("world must not be nil")
	}
	if plane == nil {
		return errors.New("plane must not be nil")
	}
	return nil
}

// toothCurves names the pieces of one ordinary tooth that later curves join to.
type toothCurves struct {
	rightRoot, leftRoot         point
	rightRootPoint, leftRootEnd *sketch.Point
}

// drawTooth adds the radial lines, flank splines and tip arc of one ordinary tooth.
func drawTooth(s *sketch.Sketch, p Params, d dimensions, angle float64) (toothCurves, error) {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightPoints := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	last := len(left) - 1
	leftPoints := make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	out := toothCurves{rightRoot: rootContact(right[0], d), leftRoot: rootContact(left[0], d)}
	out.leftRootEnd = sketchcheck.DimensionArcEnd(s, out.leftRoot.x, out.leftRoot.y)
	out.rightRootPoint = sketchcheck.DimensionPoint(s, out.rightRoot.x, out.rightRoot.y)

	s.CreateLine(out.rightRootPoint, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return toothCurves{}, fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	// The left spline keeps its base-to-tip direction; the profile walks it in reverse.
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return toothCurves{}, fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(leftPoints[0], out.leftRootEnd)
	return out, nil
}

// buildToothSection is BuildToothSection without its argument checks.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	tooth, err := drawTooth(s, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The region uses this short root arc in reverse.
	s.CreateArc(s.Origin(), tooth.rightRootPoint, tooth.leftRootEnd)
	profile, err := singleProfile(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// solveSketch solves s and requires it to be fully constrained.
func solveSketch(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

// singleProfile solves and verifies s and returns its one valid profile. A positive
// curves value is the required number of outer boundary curves.
func singleProfile(ctx context.Context, s *sketch.Sketch, curves int) (*sketch.Profile, error) {
	if err := solveSketch(ctx, s); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("got %d profiles, want 1", len(profiles))
	}
	profile := profiles[0]
	if !profile.Valid {
		return nil, errors.New("profile is not valid")
	}
	if curves > 0 && len(profile.Outer) != curves {
		return nil, fmt.Errorf("got %d boundary curves, want %d", len(profile.Outer), curves)
	}
	return profile, nil
}
