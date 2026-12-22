package spurgear

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// ordinaryTooth holds the sketch points of one tooth whose flanks start on or
// outside the root circle.
type ordinaryTooth struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
	// rightContact and leftContact are the computed root-circle coordinates.
	rightContact, leftContact point
}

// flankPoints creates the dimensioned sample points of one right and left flank.
func flankPoints(s *sketch.Sketch, right, left []point) ([]*sketch.Point, []*sketch.Point) {
	rightPoints := make([]*sketch.Point, len(right))
	for i, p := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, p := range left {
		if i == len(left)-1 {
			// The tip arc supplies the other coordinate of the left tip.
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, p.x, p.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	return rightPoints, leftPoints
}

// ordinaryToothPoints creates the flank and root points of one ordinary tooth.
func ordinaryToothPoints(s *sketch.Sketch, right, left []point, d dimensions) ordinaryTooth {
	var tooth ordinaryTooth
	tooth.right, tooth.left = flankPoints(s, right, left)
	tooth.rightContact = rootContact(right[0], d)
	tooth.leftContact = rootContact(left[0], d)
	tooth.leftRoot = sketchcheck.DimensionArcEnd(s, tooth.leftContact.x, tooth.leftContact.y)
	tooth.rightRoot = sketchcheck.DimensionPoint(s, tooth.rightContact.x, tooth.rightContact.y)
	return tooth
}

// drawOrdinaryTooth draws the five curves of a tooth from its right root to its left root.
func drawOrdinaryTooth(s *sketch.Sketch, tooth ordinaryTooth) error {
	last := len(tooth.right) - 1
	s.CreateLine(tooth.rightRoot, tooth.right[0])
	if _, err := s.CreateFitSpline(tooth.right...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), tooth.right[last], tooth.left[last])
	// The left spline keeps its base-to-tip parameterization; the profile walks it in reverse.
	if _, err := s.CreateFitSpline(tooth.left...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(tooth.left[0], tooth.leftRoot)
	return nil
}

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// singleProfile requires s to hold exactly one profile, which must be valid.
func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("sketch has %d profiles, want 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, errors.New("sketch profile is not valid")
	}
	return profiles[0], nil
}

// BuildToothSection draws one ordinary tooth on plane and returns the solved,
// verified sketch with its six-curve profile.
//
// angle is the signed angle in radians of the tooth axis from the sketch +X
// axis. p supplies lengths in millimeters. The profile is closed by the short
// root-circle arc. Parameters whose flanks cross the root circle (an embedded
// tooth) are rejected; BuildProfile serves those.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := requireSketchArguments(ctx, world, plane); err != nil {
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
			"tooth section: embedded flanks are not supported: base_radius %v is below root_radius %v",
			d.base, d.root)
	}
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// buildToothSection draws one ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	tooth := ordinaryToothPoints(s, right, left, d)
	if err := drawOrdinaryTooth(s, tooth); err != nil {
		return nil, nil, fmt.Errorf("draw tooth: %w", err)
	}
	// Counter-clockwise from right to left is the short root arc.
	s.CreateArc(s.Origin(), tooth.rightRoot, tooth.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth profile: %w", err)
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d outer curves, want 6", len(profile.Outer))
	}
	return s, profile, nil
}
