package spurgear

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws the closed section of one ordinary tooth on plane.
//
// The tooth is centered at angle, in radians, measured counterclockwise from
// the sketch X axis; negative angles are accepted. Lengths are in millimeters.
// The section has six boundary curves: two radial lines, two involute splines,
// the tip arc and the short root arc. It has no root fillets.
//
// It returns the solved and verified sketch with its only profile. It rejects
// parameters whose base circle lies inside the root circle, because such an
// embedded flank has no radial line to the root.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if !isFinite(angle) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf(
			"tooth section: embedded flanks are not supported: base radius %v must be at least root radius %v",
			d.base, d.root)
	}
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// buildToothSection draws one ordinary tooth without validating its inputs.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth := newOrdinaryTooth(s, left, right, d)
	if err := tooth.draw(s); err != nil {
		return nil, nil, err
	}
	// The arc runs counterclockwise from the right root to the left root, which
	// is the short way round. The profile walks it in reverse.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	profile, err := singleProfile(s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth profile: %w", err)
	}
	return s, profile, nil
}

// ordinaryTooth holds the sketch points of a tooth whose flanks start on the
// base circle and reach the root circle by radial lines.
type ordinaryTooth struct {
	right, left         []*sketch.Point // base to tip
	rightRoot, leftRoot *sketch.Point
	rightContact        point // coordinates of rightRoot
	leftContact         point // coordinates of leftRoot
}

// newOrdinaryTooth creates the dimensioned points of one tooth from its flank
// samples, which run from base to tip.
func newOrdinaryTooth(s *sketch.Sketch, left, right []point, d dimensions) ordinaryTooth {
	tooth := ordinaryTooth{
		rightContact: rootContact(right[0], d),
		leftContact:  rootContact(left[0], d),
	}
	tooth.right = dimensionRightFlank(s, right)
	tooth.left = dimensionLeftFlank(s, left, false)
	// The root arc that ends on the left root supplies its radius, so that
	// point takes one dimension only.
	tooth.leftRoot = sketchcheck.DimensionArcEnd(s, tooth.leftContact.x, tooth.leftContact.y)
	tooth.rightRoot = sketchcheck.DimensionPoint(s, tooth.rightContact.x, tooth.rightContact.y)
	return tooth
}

// draw adds the right line, right spline, tip arc, left spline and left line.
// The caller adds the root arcs.
func (t ordinaryTooth) draw(s *sketch.Sketch) error {
	last := len(t.right) - 1
	s.CreateLine(t.rightRoot, t.right[0])
	if _, err := s.CreateFitSpline(t.right...); err != nil {
		return fmt.Errorf("create right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), t.right[last], t.left[last])
	// The left spline keeps its base-to-tip direction. The profile walks it in
	// reverse.
	if _, err := s.CreateFitSpline(t.left...); err != nil {
		return fmt.Errorf("create left flank spline: %w", err)
	}
	s.CreateLine(t.left[0], t.leftRoot)
	return nil
}

// dimensionRightFlank creates the right flank's points with both coordinates
// dimensioned.
func dimensionRightFlank(s *sketch.Sketch, flank []point) []*sketch.Point {
	points := make([]*sketch.Point, len(flank))
	for i, pt := range flank {
		points[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	return points
}

// dimensionLeftFlank creates the left flank's points. The tip arc fixes the
// radius of the last point, so that point takes one dimension. The first point
// does too when startOnArc says that an arc ends there.
func dimensionLeftFlank(s *sketch.Sketch, flank []point, startOnArc bool) []*sketch.Point {
	points := make([]*sketch.Point, len(flank))
	for i, pt := range flank {
		if i == len(flank)-1 || (i == 0 && startOnArc) {
			points[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		points[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	return points
}

// checkProfileArguments rejects nil arguments of the exported profile builders.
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

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

// singleProfile returns the only profile of a solved sketch. It requires the
// profile to be valid and to have the given number of outer curves.
func singleProfile(s *sketch.Sketch, curves int) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("got %d profiles, expected 1", len(profiles))
	}
	profile := profiles[0]
	if !profile.Valid {
		return nil, errors.New("profile is not valid")
	}
	if len(profile.Outer) != curves {
		return nil, fmt.Errorf("got %d outer curves, expected %d", len(profile.Outer), curves)
	}
	return profile, nil
}
