package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns a solved, fully constrained ordinary tooth section on plane.
// Angle rotates the tooth from the plane's U axis in radians. Context, world, and plane must be nonnil.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth section: base radius %v is below root radius %v", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create ordinary tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := dimensionFlanks(s, left, right, false)
	leftRoot, rightRoot, _, _ := dimensionRoots(s, left[0], right[0], d)
	s.CreateLine(rightRoot, rightPoints[0])
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("ordinary tooth 0: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	// The bounded profile traverses this short arc from left root back to right root.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	profile, err := solveSingleProfile(ctx, s, "ordinary tooth", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints, rightPoints := dimensionFlanks(s, left, right, true)
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	profile, err := solveSingleProfile(ctx, s, "embedded tooth", 4)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

func closingRadius(p Params, d dimensions) (float64, error) {
	limit := math.Pi / float64(p.Teeth)
	beta := flankOffset(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		q := mirroredInvolute(d.base, radius)
		q = rotate(q.x, q.y, beta)
		return math.Atan2(q.y, q.x)
	}
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= limit {
		return 0, fmt.Errorf("tooth half-angle %v at root circle radius %v must be below %v", angle, d.root, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

func dimensionFlanks(s *sketch.Sketch, left, right []point, closeAtBase bool) ([]*sketch.Point, []*sketch.Point) {
	leftPoints, rightPoints := make([]*sketch.Point, len(left)), make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	for i, q := range left {
		if i == len(left)-1 || (i == 0 && closeAtBase) {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return leftPoints, rightPoints
}

func dimensionRoots(s *sketch.Sketch, leftBase, rightBase point, d dimensions) (*sketch.Point, *sketch.Point, point, point) {
	left, right := rootContact(leftBase, d), rootContact(rightBase, d)
	leftRoot := sketchcheck.DimensionArcEnd(s, left.x, left.y)
	rightRoot := sketchcheck.DimensionPoint(s, right.x, right.y)
	return leftRoot, rightRoot, left, right
}

func drawFlanks(s *sketch.Sketch, left, right []*sketch.Point) (*sketch.FitSpline, *sketch.FitSpline, error) {
	rightSpline, err := s.CreateFitSpline(right...)
	if err != nil {
		return nil, nil, fmt.Errorf("create right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), right[len(right)-1], left[len(left)-1])
	leftSpline, err := s.CreateFitSpline(left...)
	if err != nil {
		return nil, nil, fmt.Errorf("create left flank spline: %w", err)
	}
	return leftSpline, rightSpline, nil
}
