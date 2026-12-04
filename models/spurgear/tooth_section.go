package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// ordinaryTooth holds the dimensioned sketch points of one ordinary tooth:
// both flanks base to tip, and the two root contacts on the root circle.
type ordinaryTooth struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	// rightRootXY and leftRootXY are the root contact coordinates the
	// points were created at, in sketch coordinates.
	rightRootXY, leftRootXY point
}

// createOrdinaryToothPoints samples one ordinary tooth at angle and creates
// its dimensioned points in s.
//
// Every right-flank point gets both coordinate dimensions. Every left-flank
// point gets both except the tip, which gets one; the tip arc's radius
// relation supplies the other. The right root gets both dimensions and the
// left root one, the joining root arc supplying the rest. The left root is
// created before the right root. Root contacts scale each flank's base point
// to the root circle through rootContact.
func createOrdinaryToothPoints(s *sketch.Sketch, p Params, d dimensions, angle float64) ordinaryTooth {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	last := p.Samples - 1
	t := ordinaryTooth{
		right: make([]*sketch.Point, p.Samples),
		left:  make([]*sketch.Point, p.Samples),
	}
	for i, pt := range right {
		t.right[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == last {
			t.left[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		t.left[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	t.leftRootXY = rootContact(left[0], d)
	t.rightRootXY = rootContact(right[0], d)
	t.leftRoot = sketchcheck.DimensionArcEnd(s, t.leftRootXY.x, t.leftRootXY.y)
	t.rightRoot = sketchcheck.DimensionPoint(s, t.rightRootXY.x, t.rightRootXY.y)
	return t
}

// BuildToothSection draws one ordinary tooth section on plane, turned by a
// signed angle in radians about the sketch origin (the gear axis), and returns
// the solved, fully constrained sketch with its one profile.
//
// The section has six curves: the right radial line from the root circle to
// the base circle, the right flank spline, the tip arc, the left flank spline,
// the left radial line, and the short root arc from the right root to the left
// root, which the profile traverses in reverse. Lengths are millimeters.
// Backlash thins the tooth as described on Params. No solid feature is
// applied; the caller extrudes or lofts the profile.
//
// ctx, world and plane must not be nil. p is validated as for Build. A gear
// whose base circle lies inside its root circle has embedded flanks and is
// rejected; use BuildProfile for such gears.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, errors.New("tooth section: nil context")
	}
	if world == nil {
		return nil, nil, errors.New("tooth section: nil sketch world")
	}
	if plane == nil {
		return nil, nil, errors.New("tooth section: nil sketch plane")
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base_radius %v below root_radius %v) are not supported; use BuildProfile", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

// buildToothSection builds the six-curve ordinary tooth section at angle on
// plane without re-validating p. The gear build uses it for tooth zero.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	center := s.Origin()
	last := p.Samples - 1
	t := createOrdinaryToothPoints(s, p, d, angle)

	s.CreateLine(t.rightRoot, t.right[0])
	if _, err := s.CreateFitSpline(t.right...); err != nil {
		return nil, nil, fmt.Errorf("tooth section right flank spline: %w", err)
	}
	s.CreateArc(center, t.right[last], t.left[last])
	if _, err := s.CreateFitSpline(t.left...); err != nil {
		return nil, nil, fmt.Errorf("tooth section left flank spline: %w", err)
	}
	s.CreateLine(t.left[0], t.leftRoot)
	// The short arc runs counter-clockwise from the right root to the left
	// root; the bounded region walks it in reverse. The long arc would
	// enclose the complement.
	s.CreateArc(center, t.rightRoot, t.leftRoot)

	if err := solveAndVerify(ctx, s, "tooth section"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "tooth section")
	if err != nil {
		return nil, nil, err
	}
	if got := len(profile.Outer); got != 6 {
		return nil, nil, fmt.Errorf("tooth section topology: got %d outer curves, want 6", got)
	}
	return s, profile, nil
}
