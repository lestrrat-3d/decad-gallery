package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	if len(left) != p.Samples || len(right) != p.Samples {
		return nil, nil, fmt.Errorf("sample tooth flanks")
	}
	leftRoot := rootContact(left[0], d)
	rightRoot := rootContact(right[0], d)
	center := s.Origin()
	leftRootPoint := sketchcheck.DimensionArcEnd(s, leftRoot.x, leftRoot.y)
	rightRootPoint := sketchcheck.DimensionPoint(s, rightRoot.x, rightRoot.y)
	leftPoints := make([]*sketch.Point, len(left))
	rightPoints := make([]*sketch.Point, len(right))
	for i, p := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	for i, p := range left {
		if i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, p.x, p.y)
		} else {
			leftPoints[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
		}
	}
	s.CreateLine(rightRootPoint, rightPoints[0])
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("create right flank: %w", err)
	}
	s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("create left flank: %w", err)
	}
	s.CreateLine(leftPoints[0], leftRootPoint)
	s.CreateArc(center, rightRootPoint, leftRootPoint)
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve tooth sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify tooth sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, nil, fmt.Errorf("expected one valid tooth profile, got %d", len(profiles))
	}
	if len(profiles[0].Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d curves, expected 6", len(profiles[0].Outer))
	}
	return s, profiles[0], nil
}

func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("context, world, and plane must not be nil")
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle must be finite")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded gears do not have a standalone tooth section")
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
