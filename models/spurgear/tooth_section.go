package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned by angle
// radians counter-clockwise about the plane origin, and returns the solved,
// fully verified sketch and its single bounded profile. The six outer curves
// run from the right root along the right radial line, the right flank
// spline, the tip arc, the left flank spline and the left radial line, then
// close with the short root arc from the right root to the left root. The
// section is not extruded and no solid feature is applied. Angle is signed and
// unrelated to the tooth index; no further tooth rotation is applied. It
// rejects nil arguments, invalid parameters, a nonfinite angle and gears whose
// base circle lies inside the root circle (embedded flanks).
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
		return nil, nil, fmt.Errorf("tooth section: validate: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf(
			"tooth section: embedded flanks (base radius %v < root radius %v) are not supported", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection builds the six-curve ordinary tooth section at angle
// without validating p. The root arc is drawn from the right root to the left
// root: the bounded region traverses this short arc in reverse.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	center := s.Origin()
	rightPoints, leftPoints := addFlankPoints(s, right, left)
	rightRoot, leftRoot := addRootPoints(s, right[0], left[0], d)
	if err := drawTooth(s, center, 0, rightRoot, rightPoints, leftPoints, leftRoot); err != nil {
		return nil, nil, err
	}
	s.CreateArc(center, rightRoot, leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: profile has %d outer curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}

// addFlankPoints creates the dimensioned flank sample points. Every right
// point gets both coordinate dimensions. Every left point does too, except
// the tip, which gets one and leaves its radius to the tip arc.
func addFlankPoints(s *sketch.Sketch, right, left []point) ([]*sketch.Point, []*sketch.Point) {
	rightPoints := make([]*sketch.Point, len(right))
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	return rightPoints, leftPoints
}

// addRootPoints creates both root points of one tooth by scaling the base
// samples out to the root circle. The left root is created before the right
// root. The right root gets both coordinate dimensions and the left root one;
// the root arc supplies the remaining radius relation.
func addRootPoints(s *sketch.Sketch, rightBase, leftBase point, d dimensions) (*sketch.Point, *sketch.Point) {
	leftXY := rootContact(leftBase, d)
	rightXY := rootContact(rightBase, d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftXY.x, leftXY.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightXY.x, rightXY.y)
	return rightRoot, leftRoot
}

// drawTooth draws the five curves of one tooth between its roots: the right
// radial line, the right spline, the tip arc, the left spline and the left
// radial line. Adjoining curves share endpoint objects. The left spline keeps
// its base-to-tip parameterisation; the profile walks it in reverse.
func drawTooth(s *sketch.Sketch, center *sketch.Point, tooth int, rightRoot *sketch.Point,
	rightPoints, leftPoints []*sketch.Point, leftRoot *sketch.Point) error {
	last := len(rightPoints) - 1
	s.CreateLine(rightRoot, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return fmt.Errorf("tooth %d: right flank spline: %w", tooth, err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return fmt.Errorf("tooth %d: left flank spline: %w", tooth, err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	return nil
}
