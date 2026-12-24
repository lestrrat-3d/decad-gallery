package spurgear

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane and returns its solved,
// fully constrained sketch and its closed profile. The signed angle, in
// radians, turns the tooth counterclockwise about the sketch origin from the
// sketch's +X axis; no tooth-index rotation is added.
//
// The profile has six curves: two radial lines, two flank splines, the tip arc
// and the short root arc. Lengths are in millimeters. A gear whose base circle
// lies inside its root circle has embedded flanks and is rejected.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if !finite(angle) {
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

// buildToothSection draws the six-curve ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	tooth := newOrdinaryTooth(s, p, d, angle)
	if err := tooth.draw(s); err != nil {
		return nil, nil, fmt.Errorf("tooth 0: %w", err)
	}
	// This is the short root arc. The profile walks it in reverse.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	profile, err := singleProfile(s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	return s, profile, nil
}

// ordinaryTooth holds the constrained sketch points of one ordinary tooth. The
// flank arrays run from base to tip.
type ordinaryTooth struct {
	left, right         []*sketch.Point
	leftRoot, rightRoot *sketch.Point
	// leftContact and rightContact are the computed root coordinates.
	leftContact, rightContact point
}

// newOrdinaryTooth creates the dimensioned points of one tooth turned by angle.
func newOrdinaryTooth(s *sketch.Sketch, p Params, d dimensions, angle float64) *ordinaryTooth {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := createFlankPoints(s, left, right, false)
	tooth := &ordinaryTooth{
		left:         leftPoints,
		right:        rightPoints,
		leftContact:  rootContact(left[0], d),
		rightContact: rootContact(right[0], d),
	}
	// The joining root arc supplies the left root's remaining radius relation.
	tooth.leftRoot = sketchcheck.DimensionArcEnd(s, tooth.leftContact.x, tooth.leftContact.y)
	tooth.rightRoot = sketchcheck.DimensionPoint(s, tooth.rightContact.x, tooth.rightContact.y)
	return tooth
}

// draw creates the tooth's curves from the right root to the left root.
func (t *ordinaryTooth) draw(s *sketch.Sketch) error {
	s.CreateLine(t.rightRoot, t.right[0])
	if _, _, err := drawFlanks(s, t.left, t.right); err != nil {
		return err
	}
	s.CreateLine(t.left[0], t.leftRoot)
	return nil
}

// createFlankPoints creates the dimensioned flank points, returned left then
// right. The left tip leaves one coordinate to the tip arc. With leftStartOnArc
// the first left point also leaves one coordinate to a closing arc.
func createFlankPoints(s *sketch.Sketch, left, right []point, leftStartOnArc bool) ([]*sketch.Point, []*sketch.Point) {
	rightPoints := make([]*sketch.Point, len(right))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range left {
		if i == len(left)-1 || (i == 0 && leftStartOnArc) {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	return leftPoints, rightPoints
}

// drawFlanks creates the right spline, the tip arc and the left spline, and
// returns the splines left then right. Both splines run from base to tip, so a
// profile traverses the left one in reverse.
func drawFlanks(s *sketch.Sketch, left, right []*sketch.Point) (*sketch.FitSpline, *sketch.FitSpline, error) {
	rightSpline, err := s.CreateFitSpline(right...)
	if err != nil {
		return nil, nil, fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), right[len(right)-1], left[len(left)-1])
	leftSpline, err := s.CreateFitSpline(left...)
	if err != nil {
		return nil, nil, fmt.Errorf("left flank spline: %w", err)
	}
	return leftSpline, rightSpline, nil
}

// checkProfileArguments rejects nil arguments of the profile APIs.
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
		return fmt.Errorf("verify constraints: %w", err)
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
