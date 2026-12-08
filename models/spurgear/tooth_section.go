package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/sketch"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
)

// drawnTooth reports the root points of one ordinary tooth drawn into a sketch.
type drawnTooth struct {
	rightRoot, leftRoot *sketch.Point
	// rightXY and leftXY are the root coordinates in millimeters.
	rightXY, leftXY point
}

// drawOrdinaryTooth draws the five open curves of one ordinary tooth into s
// and returns its root points: the right radial line, the right spline, the
// right-to-left tip arc, the left spline and the left radial line. left and
// right are the base-to-tip flank samples of tooth index k. The caller closes
// the section with a root arc, so the same drawing serves the whole outline and
// the standalone section.
func drawOrdinaryTooth(s *sketch.Sketch, d dimensions, k int, left, right []point) (drawnTooth, error) {
	n := len(right)
	// Every right point and every left point except the tip receive both
	// coordinate dimensions. The left tip receives one; the tip arc supplies the
	// radius relation that fixes the other.
	rightPts := make([]*sketch.Point, n)
	leftPts := make([]*sketch.Point, n)
	for i, pt := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == n-1 {
			leftPts[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
		} else {
			leftPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
	}
	// Scale the base samples radially onto the root circle. The left root is
	// created before the right root; the arc that joins it supplies the radius.
	rightXY := rootContact(right[0], d)
	leftXY := rootContact(left[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftXY.x, leftXY.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightXY.x, rightXY.y)

	center := s.Origin()
	s.CreateLine(rightRoot, rightPts[0])
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return drawnTooth{}, fmt.Errorf("tooth %d: right flank spline: %w", k, err)
	}
	s.CreateArc(center, rightPts[n-1], leftPts[n-1])
	// The left spline keeps its base-to-tip parameterization; the profile walks
	// it in reverse.
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return drawnTooth{}, fmt.Errorf("tooth %d: left flank spline: %w", k, err)
	}
	s.CreateLine(leftPts[0], leftRoot)
	return drawnTooth{rightRoot: rightRoot, leftRoot: leftRoot, rightXY: rightXY, leftXY: leftXY}, nil
}

// buildToothSection draws one ordinary tooth on plane, rotated by angle
// radians, closes it with the short root arc, and returns the solved and
// verified sketch with its single profile. It does not validate p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth, err := drawOrdinaryTooth(s, d, 0, left, right)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The short arc runs counter-clockwise from the right root to the left root;
	// the bounded region walks it in reverse.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("tooth section: solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth section: verify: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, nil, fmt.Errorf("tooth section: got %d profiles, want exactly 1 valid profile", len(profiles))
	}
	profile := profiles[0]
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d boundary curves, want 6", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildToothSection draws one ordinary tooth on plane, rotated by angle
// radians about the sketch origin, and returns its solved, fully constrained
// sketch and its single six-curve profile. The profile is two splines, two
// radial lines, one tip arc and the short root arc. Lengths are millimeters.
// It does not extrude the section and applies no solid feature. It rejects a
// nil context, world or plane, invalid parameters, a nonfinite angle, and a
// gear whose flanks are embedded (the base circle lies inside the root circle).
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
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks are not supported (base radius %v is below root radius %v)",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
