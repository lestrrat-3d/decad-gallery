package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection returns a solved, fully constrained ordinary tooth profile.
// Angle rotates the tooth about the sketch origin in radians.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	if !finite(angle) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded flank: base radius %v must be at least root radius %v for a standalone tooth", d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	leftPoints, rightPoints := flankPoints(s, left, right, false)
	leftRoot, rightRoot := rootPoints(s, rootContact(left[0], d), rootContact(right[0], d))
	s.CreateLine(rightRoot, rightPoints[0])
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("tooth 0: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRoot)
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	return finishProfile(ctx, s, 6, "tooth")
}

func flankPoints(s *sketch.Sketch, left, right []point, freeLeftStart bool) ([]*sketch.Point, []*sketch.Point) {
	leftPoints, rightPoints := make([]*sketch.Point, len(left)), make([]*sketch.Point, len(right))
	for i := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == len(left)-1 || (i == 0 && freeLeftStart) {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
	}
	return leftPoints, rightPoints
}

func rootPoints(s *sketch.Sketch, left, right point) (*sketch.Point, *sketch.Point) {
	leftRoot := sketchcheck.DimensionArcEnd(s, left.x, left.y)
	rightRoot := sketchcheck.DimensionPoint(s, right.x, right.y)
	return leftRoot, rightRoot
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

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	closing, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closing, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints, rightPoints := flankPoints(s, left, right, true)
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	return finishProfile(ctx, s, 4, "embedded tooth")
}

func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		involute := mirroredInvolute(d.base, radius)
		left := rotate(involute.x, involute.y, beta)
		return math.Atan2(left.y, left.x)
	}
	limit := math.Pi / float64(p.Teeth)
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= limit {
		return 0, fmt.Errorf("root circle radius %v has flank angle %v, which must be below %v", d.root, angle, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
			continue
		}
		hi = mid
	}
	return (hi + d.root) / 2, nil
}
