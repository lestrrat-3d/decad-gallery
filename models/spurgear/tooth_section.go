package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	rl, rr := rootContact(left[0], d), rootContact(right[0], d)
	rp := make([]*sketch.Point, len(right))
	lp := make([]*sketch.Point, len(left))
	for i, v := range right {
		rp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
	}
	for i, v := range left {
		if i == len(left)-1 {
			// The tip arc fixes this point's radius, so only one signed coordinate is needed.
			lp[i] = sketchcheck.DimensionArcEnd(s, v.x, v.y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
		}
	}
	rroot := sketchcheck.DimensionPoint(s, rr.x, rr.y)
	lroot := sketchcheck.DimensionArcEnd(s, rl.x, rl.y)
	s.CreateLine(rroot, rp[0])
	if _, err = s.CreateFitSpline(rp...); err != nil {
		return nil, nil, fmt.Errorf("create right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
	if _, err = s.CreateFitSpline(lp...); err != nil {
		return nil, nil, fmt.Errorf("create left flank spline: %w", err)
	}
	s.CreateLine(lp[0], lroot)
	// This right-to-left root arc is the short arc; the closed profile traverses it in reverse.
	s.CreateArc(s.Origin(), rroot, lroot)
	if _, err = s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve tooth sketch: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify tooth sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, nil, fmt.Errorf("tooth profile count %d, expected 1 valid profile", len(profiles))
	}
	if len(profiles[0].Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth profile has %d curves, expected 6", len(profiles[0].Outer))
	}
	return s, profiles[0], nil
}

// BuildToothSection builds one ordinary, six-curve tooth at a signed angle in radians.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("context must not be nil")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("world must not be nil")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth sections are unavailable")
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
