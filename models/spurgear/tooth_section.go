package spurgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// toothPoints holds the sketch points of one ordinary tooth. The flanks run from
// base to tip.
type toothPoints struct {
	left, right         []*sketch.Point
	leftRoot, rightRoot *sketch.Point
}

// createToothPoints places the dimensioned flank and root points of one ordinary
// tooth. Points that an arc also holds receive only one dimension.
func createToothPoints(s *sketch.Sketch, d dimensions, left, right []point) toothPoints {
	pts := toothPoints{
		left:  make([]*sketch.Point, len(left)),
		right: make([]*sketch.Point, len(right)),
	}
	for i, pt := range right {
		pts.right[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == len(left)-1 {
			pts.left[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		pts.left[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	leftRoot := rootContact(left[0], d)
	pts.leftRoot = sketchcheck.DimensionArcEnd(s, leftRoot.x, leftRoot.y)
	rightRoot := rootContact(right[0], d)
	pts.rightRoot = sketchcheck.DimensionPoint(s, rightRoot.x, rightRoot.y)
	return pts
}

// drawToothCurves draws one tooth from its right root to its left root: radial
// line, right spline, tip arc, left spline and radial line.
func drawToothCurves(s *sketch.Sketch, pts toothPoints) error {
	last := len(pts.right) - 1
	s.CreateLine(pts.rightRoot, pts.right[0])
	if _, err := s.CreateFitSpline(pts.right...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), pts.right[last], pts.left[last])
	// The left spline keeps its base-to-tip direction; the profile walks it
	// backwards.
	if _, err := s.CreateFitSpline(pts.left...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(pts.left[0], pts.leftRoot)
	return nil
}

// buildToothSection draws one ordinary tooth turned by angle radians. It does
// not validate p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	pts := createToothPoints(s, d, left, right)
	if err := drawToothCurves(s, pts); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The short root arc; the profile walks it in reverse.
	s.CreateArc(s.Origin(), pts.rightRoot, pts.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d outer curves, want 6", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildToothSection draws one ordinary tooth of the gear p on plane, turned by
// angle radians counter-clockwise about the sketch origin, and returns the
// solved and verified sketch with its six-curve profile. It applies no solid
// features. A gear whose base circle lies inside its root circle (an embedded
// gear) has no standalone tooth and is rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("build tooth section: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("build tooth section: %w", err)
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("build tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("build tooth section: embedded flanks are unsupported: base radius %v is inside root radius %v",
			d.base, d.root)
	}
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("build tooth section: %w", err)
	}
	return s, profile, nil
}
