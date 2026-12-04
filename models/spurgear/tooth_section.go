package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth of the gear described by p on
// plane, turned by angle radians about the plane origin, and returns the
// solved, fully constrained sketch with its six-curve profile.
//
// The profile runs from the right root by a radial line to the right base,
// along the right involute spline to the tip, along the tip arc to the left
// tip, back down the left spline, by a radial line to the left root, and along
// the short root arc back to the right root. No solid features are applied;
// the caller extrudes or lofts the profile.
//
// ctx, world and plane must not be nil. p is validated as for Build. angle
// must be finite. Gears whose base circle lies inside the root circle
// (embedded flanks) have no standalone tooth section and return an error;
// use BuildProfile for the whole embedded outline.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkSketchArgs(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %g must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf(
			"tooth section: base radius %g lies inside root radius %g (embedded flanks); "+
				"a standalone tooth section requires base radius >= root radius",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection draws one ordinary tooth turned by angle, without
// re-validating p. It implements the standalone tooth section that both
// BuildToothSection and the gear build extrude.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
		p.Samples, angle)
	t := createOrdinaryToothPoints(s, left, right, d)
	if err := drawOrdinaryToothCurves(s, t); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The short root arc runs counterclockwise from the right root to the left
	// root; the bounded region walks it in reverse to close.
	s.CreateArc(center, t.rightRoot, t.leftRoot)

	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	profile, err := singleProfile(s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// ordinaryTooth holds the sketch points of one ordinary tooth and the sketch
// coordinates of its root contacts. Flank point slices run base to tip.
type ordinaryTooth struct {
	rightPts, leftPts   []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	rightContact        point
	leftContact         point
}

// createOrdinaryToothPoints creates one ordinary tooth's dimensioned points.
// left and right are the base-to-tip flank samples already turned to the
// tooth's angle. The left root is created before the right root.
//
// Every right point, the right root and every left point except the tip get
// both coordinate dimensions. The left tip and left root get one dimension;
// the tip arc and the root arc fix their radial coordinate.
func createOrdinaryToothPoints(s *sketch.Sketch, left, right []point, d dimensions) ordinaryTooth {
	last := len(right) - 1

	rightPts := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPts := make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == last {
			leftPts[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}

	// Root contacts scale the base samples onto the root circle, multiplying
	// before dividing so every builder produces bit-identical coordinates.
	leftContact := rootContact(left[0], d)
	rightContact := rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	return ordinaryTooth{
		rightPts:     rightPts,
		leftPts:      leftPts,
		rightRoot:    rightRoot,
		leftRoot:     leftRoot,
		rightContact: rightContact,
		leftContact:  leftContact,
	}
}

// drawOrdinaryToothCurves draws the right radial line, right spline, tip arc,
// left spline and left radial line of t, in that order, reusing t's points at
// every junction. It does not draw a root arc; the caller chooses which root
// arc joins the roots.
func drawOrdinaryToothCurves(s *sketch.Sketch, t ordinaryTooth) error {
	center := s.Origin()
	last := len(t.rightPts) - 1

	s.CreateLine(t.rightRoot, t.rightPts[0])
	if _, err := s.CreateFitSpline(t.rightPts...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(center, t.rightPts[last], t.leftPts[last])
	// The left spline keeps its base-to-tip parameterization; the profile
	// walks it in reverse.
	if _, err := s.CreateFitSpline(t.leftPts...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(t.leftPts[0], t.leftRoot)
	return nil
}
