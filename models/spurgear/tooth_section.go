package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/sketch"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
)

// toothPoints holds the dimensioned sketch points of one ordinary tooth.
type toothPoints struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	rootR, rootL        point
}

// createToothPoints creates the dimensioned points of one ordinary tooth from
// its rotated flank samples, both arrays running base to tip. Every right
// point and the right root take both coordinate dimensions. Each left point
// does too, except the tip and the left root, which take one: the arcs that
// join them supply the radial relation. The left root is created before the
// right root, and both are the base samples scaled onto the root circle.
func createToothPoints(s *sketch.Sketch, left, right []point, d dimensions) toothPoints {
	var tp toothPoints
	n := len(left)
	tp.right = make([]*sketch.Point, n)
	tp.left = make([]*sketch.Point, n)
	for i, q := range right {
		tp.right[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	for i, q := range left {
		if i == n-1 {
			tp.left[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		tp.left[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	tp.rootL = rootContact(left[0], d)
	tp.rootR = rootContact(right[0], d)
	tp.leftRoot = sketchcheck.DimensionArcEnd(s, tp.rootL.x, tp.rootL.y)
	tp.rightRoot = sketchcheck.DimensionPoint(s, tp.rootR.x, tp.rootR.y)
	return tp
}

// createToothCurves draws a tooth from its right root around to its left
// root: radial line, right spline, tip arc, left spline and radial line. The
// left spline keeps its base-to-tip parameterization; the profile walks it
// in reverse.
func createToothCurves(s *sketch.Sketch, tp toothPoints) error {
	last := len(tp.right) - 1
	s.CreateLine(tp.rightRoot, tp.right[0])
	if _, err := s.CreateFitSpline(tp.right...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), tp.right[last], tp.left[last])
	if _, err := s.CreateFitSpline(tp.left...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(tp.left[0], tp.leftRoot)
	return nil
}

// BuildToothSection builds one ordinary tooth as a planar profile on plane,
// turned by angle radians about the plane's origin. Lengths are millimeters.
// The profile has six curves: right radial line, right flank spline, tip arc,
// left flank spline, left radial line, and the short root arc from the right
// root back to the left root. The flank splines run from the base circle to
// the tip. The sketch is solved and verified fully constrained. A gear whose
// base circle lies inside its root circle (an embedded flank) is rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane); err != nil {
		return nil, nil, err
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section does not support embedded flanks: base radius %v is below root radius %v",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary tooth at angle on plane without
// validating p. It requires d.base >= d.root.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tp := createToothPoints(s, left, right, d)
	if err := createToothCurves(s, tp); err != nil {
		return nil, nil, fmt.Errorf("tooth section at angle %v: %w", angle, err)
	}
	// The bounded region uses this short arc in reverse; the complementary
	// long root arc is not drawn.
	s.CreateArc(s.Origin(), tp.rightRoot, tp.leftRoot)
	profile, err := solveSingleProfile(ctx, s, "tooth section")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section has %d boundary curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}
