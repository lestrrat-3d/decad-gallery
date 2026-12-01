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
	rightRootXY         point
	leftRootXY          point
}

// addToothPoints creates the dimensioned flank and root points of one ordinary
// tooth. The left root is created before the right root.
func addToothPoints(s *sketch.Sketch, d dimensions, left, right []point) toothPoints {
	tp := toothPoints{
		right: make([]*sketch.Point, len(right)),
		left:  make([]*sketch.Point, len(left)),
	}
	for i, c := range right {
		tp.right[i] = sketchcheck.DimensionPoint(s, c.x, c.y)
	}
	last := len(left) - 1
	for i, c := range left {
		if i == last {
			tp.left[i] = sketchcheck.DimensionArcEnd(s, c.x, c.y)
		} else {
			tp.left[i] = sketchcheck.DimensionPoint(s, c.x, c.y)
		}
	}
	tp.leftRootXY = rootContact(left[0], d)
	tp.rightRootXY = rootContact(right[0], d)
	tp.leftRoot = sketchcheck.DimensionArcEnd(s, tp.leftRootXY.x, tp.leftRootXY.y)
	tp.rightRoot = sketchcheck.DimensionPoint(s, tp.rightRootXY.x, tp.rightRootXY.y)
	return tp
}

// addToothCurves draws, in order, the right radial line, the right spline, the
// tip arc, the left spline and the left radial line.
func addToothCurves(s *sketch.Sketch, tp toothPoints, k int) error {
	last := len(tp.right) - 1
	s.CreateLine(tp.rightRoot, tp.right[0])
	if _, err := s.CreateFitSpline(tp.right...); err != nil {
		return fmt.Errorf("tooth %d right flank: %w", k, err)
	}
	s.CreateArc(s.Origin(), tp.right[last], tp.left[last])
	if _, err := s.CreateFitSpline(tp.left...); err != nil {
		return fmt.Errorf("tooth %d left flank: %w", k, err)
	}
	s.CreateLine(tp.left[0], tp.leftRoot)
	return nil
}

// BuildToothSection builds one ordinary tooth section turned by angle on the
// plane. It rejects embedded flanks.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("tooth section: nil context")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("tooth section: nil sketch world")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("tooth section: nil plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %g is not finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %g below root radius %g) are not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection builds the six-curve section of one ordinary tooth.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tp := addToothPoints(s, d, left, right)
	if err := addToothCurves(s, tp, 0); err != nil {
		return nil, nil, err
	}
	s.CreateArc(s.Origin(), tp.rightRoot, tp.leftRoot)
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("tooth section solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section verify: %w", err)
	}
	profile, err := singleProfile(s, "tooth section")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d outer curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}
