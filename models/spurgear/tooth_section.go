package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns the solved sketch and six-curve profile of one
// ordinary tooth on plane. The signed angle in radians rotates the tooth
// from the plane's +X axis. The function requires a nonnil ctx, world and plane.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := validateProfileArguments(ctx, world, plane, p); err != nil {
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
		return nil, nil, fmt.Errorf("create tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := dimensionFlanks(s, left, right, false)
	leftRoot, rightRoot := dimensionRoots(s, rootContact(left[0], d), rootContact(right[0], d))
	if err := addOrdinaryTooth(s, leftPoints, rightPoints, leftRoot, rightRoot); err != nil {
		return nil, nil, fmt.Errorf("tooth 0: %w", err)
	}
	// A right-to-left arc is the short root span. The profile walks it in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	profile, err := solveSingleProfile(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	return s, profile, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints, rightPoints := dimensionFlanks(s, left, right, true)
	if _, _, err := addFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	profile, err := solveSingleProfile(ctx, s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	return s, profile, nil
}

func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	halfAngle := func(radius float64) float64 {
		q := mirroredInvolute(d.base, radius)
		left := rotate(q.x, q.y, beta)
		return math.Atan2(left.y, left.x)
	}
	halfPitch := math.Pi / teeth
	if halfAngle(d.base) < halfPitch {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= halfPitch {
		return 0, fmt.Errorf("root circle radius %v gives flank half-angle %v, which must be below %v",
			d.root, angle, halfPitch)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > halfPitch {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

func dimensionFlanks(s *sketch.Sketch, left, right []point, closeWithArc bool) ([]*sketch.Point, []*sketch.Point) {
	leftPoints, rightPoints := make([]*sketch.Point, len(left)), make([]*sketch.Point, len(right))
	for i, q := range left {
		if i == len(left)-1 || (i == 0 && closeWithArc) {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
		} else {
			leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
	}
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return leftPoints, rightPoints
}

func dimensionRoots(s *sketch.Sketch, left, right point) (*sketch.Point, *sketch.Point) {
	leftRoot := sketchcheck.DimensionArcEnd(s, left.x, left.y)
	rightRoot := sketchcheck.DimensionPoint(s, right.x, right.y)
	return leftRoot, rightRoot
}

func addFlanks(s *sketch.Sketch, left, right []*sketch.Point) (*sketch.FitSpline, *sketch.FitSpline, error) {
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

func addOrdinaryTooth(s *sketch.Sketch, left, right []*sketch.Point, leftRoot, rightRoot *sketch.Point) error {
	s.CreateLine(rightRoot, right[0])
	if _, _, err := addFlanks(s, left, right); err != nil {
		return err
	}
	s.CreateLine(left[0], leftRoot)
	return nil
}
