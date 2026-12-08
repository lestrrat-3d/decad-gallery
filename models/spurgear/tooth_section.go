package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth of p on plane, turned
// counter-clockwise by angle radians about the sketch origin, and returns the
// solved, verified sketch and its six-curve profile for the caller to extrude
// or loft. The section runs from the right root along the right radial line,
// right flank, tip arc, left flank and left radial line, and closes with the
// short root arc between the two roots. Lengths are in millimeters.
//
// ctx, world and plane must not be nil. It validates p, rejects a nonfinite
// angle, and rejects parameters whose base circle lies inside the root circle
// (an embedded tooth), which has no standalone section; use BuildProfile for
// the whole embedded outline.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, errors.New("spurgear: nil context")
	}
	if world == nil {
		return nil, nil, errors.New("spurgear: nil sketch world")
	}
	if plane == nil {
		return nil, nil, errors.New("spurgear: nil sketch plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("base radius %v is inside root radius %v: embedded flanks have no standalone tooth section",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws the ordinary six-curve tooth section at angle
// without validating p. Both roots are the flank base points scaled onto the
// root circle; the right root takes both coordinate dimensions and the left
// root one, the closing root arc supplying its radius.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rightPts := flankPoints(s, right, false)
	leftPts := flankPoints(s, left, true)
	leftRootXY := rootContact(left[0], d)
	rightRootXY := rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftRootXY.x, leftRootXY.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightRootXY.x, rightRootXY.y)
	last := len(rightPts) - 1

	s.CreateLine(rightRoot, rightPts[0])
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, nil, fmt.Errorf("tooth section right flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[last], leftPts[last])
	// The left spline keeps its base-to-tip order; the profile walks it in reverse.
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, nil, fmt.Errorf("tooth section left flank spline: %w", err)
	}
	s.CreateLine(leftPts[0], leftRoot)
	// The short root arc runs right to left; the region walks it in reverse.
	s.CreateArc(center, rightRoot, leftRoot)

	if err := solveVerified(ctx, s, "tooth section"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "tooth section", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// flankPoints creates dimensioned sketch points for one flank. Every point
// takes both coordinate dimensions, except the tip of a left flank, which
// takes one: the tip arc from the fully dimensioned right tip fixes its radius.
func flankPoints(s *sketch.Sketch, flank []point, left bool) []*sketch.Point {
	pts := make([]*sketch.Point, len(flank))
	last := len(flank) - 1
	for i, q := range flank {
		if left && i == last {
			pts[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		pts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return pts
}
