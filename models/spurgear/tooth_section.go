package spurgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth on plane, turned counterclockwise
// by angle radians about the sketch origin. It returns a solved, verified sketch
// and its six-curve profile: two flank splines, two radial lines, the tip arc
// and the short root arc. Gears whose flanks cross the root circle (embedded
// gears) are rejected. p.Placement does not move the section; plane does.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("tooth section: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if !isFinite(angle) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v < root radius %v) "+
			"are not supported", d.base, d.root)
	}
	s, profile, err := buildToothSection(ctx, world, plane, p, d, angle)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

// toothPoints holds the sketch points of one tooth. Both flanks run from base
// to tip.
type toothPoints struct {
	right, left         []*sketch.Point
	rightRoot, leftRoot *sketch.Point
}

// createFlankPoints creates the dimensioned sample points of both flanks. The
// left tip takes one dimension because the tip arc supplies its radius.
func createFlankPoints(s *sketch.Sketch, left, right []point) ([]*sketch.Point, []*sketch.Point) {
	rightPoints := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return leftPoints, rightPoints
}

// createToothPoints creates the flank and root points of one ordinary tooth and
// returns them with the root contacts, right then left.
func createToothPoints(s *sketch.Sketch, left, right []point, d dimensions) (toothPoints, [2]point) {
	var pts toothPoints
	pts.left, pts.right = createFlankPoints(s, left, right)
	leftContact := rootContact(left[0], d)
	rightContact := rootContact(right[0], d)
	pts.leftRoot = sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	pts.rightRoot = sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)
	return pts, [2]point{rightContact, leftContact}
}

// createToothSides draws the five curves of a tooth above its root arc: right
// radial line, right spline, tip arc, left spline and left radial line. The left
// spline keeps its base-to-tip direction; the profile walks it in reverse.
func createToothSides(s *sketch.Sketch, pts toothPoints) error {
	s.CreateLine(pts.rightRoot, pts.right[0])
	if _, err := s.CreateFitSpline(pts.right...); err != nil {
		return fmt.Errorf("right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), pts.right[len(pts.right)-1], pts.left[len(pts.left)-1])
	if _, err := s.CreateFitSpline(pts.left...); err != nil {
		return fmt.Errorf("left flank spline: %w", err)
	}
	s.CreateLine(pts.left[0], pts.leftRoot)
	return nil
}

// buildToothSection draws one ordinary tooth without validating p.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	pts, _ := createToothPoints(s, left, right, d)
	if err := createToothSides(s, pts); err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	// The counterclockwise arc from right to left root is the short one.
	s.CreateArc(s.Origin(), pts.rightRoot, pts.leftRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("tooth sketch: %w", err)
	}
	profile, err := singleProfile(s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth profile: %w", err)
	}
	return s, profile, nil
}
