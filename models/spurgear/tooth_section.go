package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/sketch"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
)

// orderedTooth holds the sketch points and curves of one ordinary tooth
// section that the callers join to their neighbours.
type orderedTooth struct {
	// rightRoot and leftRoot are the points on the root circle that the
	// radial lines end on.
	rightRoot, leftRoot *sketch.Point
	// rightRootXY and leftRootXY are their coordinates in the gear frame.
	rightRootXY, leftRootXY point
	// rightSpline and leftSpline are the flank fit splines, base to tip.
	rightSpline, leftSpline *sketch.FitSpline
}

// drawOrdinaryTooth draws one ordinary tooth into s: the right radial line,
// the right spline, the tip arc, the left spline and the left radial line.
// left and right are the flank samples, base to tip. Each root is the base
// sample scaled to the root circle. The caller closes the root arc. Every
// right-flank point gets both coordinate dimensions; each left-flank point
// does too, except the tip and the left root, which get one and leave the
// radial coordinate to their arc. index names the tooth in errors.
func drawOrdinaryTooth(s *sketch.Sketch, left, right []point, d dimensions,
	index int) (orderedTooth, error) {
	center := s.Origin()
	last := len(right) - 1

	lr := rootContact(left[0], d)
	rr := rootContact(right[0], d)
	// The left root is created before the right root.
	leftRoot := sketchcheck.DimensionArcEnd(s, lr.x, lr.y)
	rightRoot := sketchcheck.DimensionPoint(s, rr.x, rr.y)

	rightPoints := make([]*sketch.Point, len(right))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range left {
		if i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
		} else {
			leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
	}

	s.CreateLine(rightRoot, rightPoints[0])
	rightSpline, err := s.CreateFitSpline(rightPoints...)
	if err != nil {
		return orderedTooth{}, fmt.Errorf("tooth %d right flank spline: %w", index, err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	// The left spline keeps its base-to-tip parameterization; the profile
	// walks it in reverse.
	leftSpline, err := s.CreateFitSpline(leftPoints...)
	if err != nil {
		return orderedTooth{}, fmt.Errorf("tooth %d left flank spline: %w", index, err)
	}
	s.CreateLine(leftPoints[0], leftRoot)

	return orderedTooth{
		rightRoot: rightRoot, leftRoot: leftRoot,
		rightRootXY: rr, leftRootXY: lr,
		rightSpline: rightSpline, leftSpline: leftSpline,
	}, nil
}

// buildToothSection draws one ordinary tooth at angle (radians) on plane and
// returns the solved, verified sketch and its single six-curve profile. It
// does not validate p. The root arc runs from the right root to the left root
// and is the short arc; the bounded region traverses it in reverse.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	// The angle is the tooth's own rotation; no tooth-index rotation is added.
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth, err := drawOrdinaryTooth(s, left, right, d, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if got := len(profile.Outer); got != 6 {
		return nil, nil, fmt.Errorf("tooth section: boundary has %d curves, expected 6", got)
	}
	return s, profile, nil
}

// solveSingleProfile solves s, requires it to be fully constrained and
// verified, and returns its one valid profile.
func solveSingleProfile(ctx context.Context, s *sketch.Sketch) (*sketch.Profile, error) {
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("sketch has %d profiles, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("sketch profile is not valid")
	}
	return profiles[0], nil
}

// solveAndVerify solves s and requires it to be fully constrained with no
// redundant constraints or conflicts.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// BuildToothSection draws one ordinary tooth of the gear described by p on
// plane, rotated by angle radians (signed, counter-clockwise about the sketch
// origin) from tooth zero. The caller extrudes or lofts the result; no solid
// feature is applied. It returns the solved, fully constrained sketch and its
// single valid profile of six curves: right radial line, right flank spline,
// tip arc, left flank spline, left radial line and the short root arc. The
// flank splines run base to tip. A gear whose base circle is below its root
// circle has embedded flanks and is rejected; use BuildProfile for it.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("tooth section: context must not be nil")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("tooth section: sketch world must not be nil")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("tooth section: sketch plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) "+
			"are not supported; use BuildProfile", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
