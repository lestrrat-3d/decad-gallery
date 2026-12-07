package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns a solved, fully constrained six-curve section
// for one tooth on plane. Angle is a finite signed rotation in radians
// about the sketch origin. The function requires nonnil ctx, world and plane
// and rejects gears whose base circle is inside the root circle.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth section: base_radius %v is below root_radius %v", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := flankPoints(s, left, right, false)
	leftContact, rightContact := rootContact(left[0], d), rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)

	s.CreateLine(rightRoot, rightPoints[0])
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("tooth 0 section: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	// The profile traverses the short closing arc from left to right in reverse.
	s.CreateArc(s.Origin(), rightRoot, leftRoot)

	profile, err := solveSingleProfile(ctx, s, "tooth section", 6)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

func flankPoints(s *sketch.Sketch, left, right []point, embeddedTooth bool) ([]*sketch.Point, []*sketch.Point) {
	leftPoints := make([]*sketch.Point, len(left))
	rightPoints := make([]*sketch.Point, len(right))
	for i := range left {
		rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == len(left)-1 || (embeddedTooth && i == 0) {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
		} else {
			leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
	}
	return leftPoints, rightPoints
}

func drawFlanks(s *sketch.Sketch, left, right []*sketch.Point) (*sketch.FitSpline, *sketch.FitSpline, error) {
	rightFlank, err := s.CreateFitSpline(right...)
	if err != nil {
		return nil, nil, fmt.Errorf("create right fit spline: %w", err)
	}
	s.CreateArc(s.Origin(), right[len(right)-1], left[len(left)-1])
	leftFlank, err := s.CreateFitSpline(left...)
	if err != nil {
		return nil, nil, fmt.Errorf("create left fit spline: %w", err)
	}
	return leftFlank, rightFlank, nil
}

func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		involute := mirroredInvolute(d.base, radius)
		flank := rotate(involute.x, involute.y, beta)
		return math.Atan2(flank.y, flank.x)
	}
	limit := math.Pi / float64(p.Teeth)
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= limit {
		return 0, fmt.Errorf("root circle radius %v has tooth half-angle %v, which must be below %v", d.root, angle, limit)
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

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	closingRadius, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("choose embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closingRadius, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints, rightPoints := flankPoints(s, left, right, true)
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
