package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one unfilleted ordinary tooth at angle radians on plane.
// The context, world, and plane must be nonnil. Its lengths are in millimeters.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("tooth section: context, world, and plane must be nonnil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks require the full gear profile")
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section sketch: %w", err)
	}
	rp, lp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
	for i := range rp {
		rp[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == p.Samples-1 {
			lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
	}
	rr, lr := rootContact(right[0], d), rootContact(left[0], d)
	rightRoot := sketchcheck.DimensionPoint(s, rr.x, rr.y)
	leftRoot := sketchcheck.DimensionArcEnd(s, lr.x, lr.y)
	s.CreateLine(rightRoot, rp[0])
	if _, err := s.CreateFitSpline(rp...); err != nil {
		return nil, nil, fmt.Errorf("tooth section right spline: %w", err)
	}
	s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
	if _, err := s.CreateFitSpline(lp...); err != nil {
		return nil, nil, fmt.Errorf("tooth section left spline: %w", err)
	}
	s.CreateLine(lp[0], leftRoot)
	s.CreateArc(s.Origin(), rightRoot, leftRoot)
	return finishSingleProfile(ctx, s, 6, "tooth section")
}

func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	beta := flankBeta(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		ip := involute(radius, d.base)
		left := rotate(ip.x, -ip.y, beta)
		return math.Atan2(left.y, left.x)
	}
	limit := math.Pi / float64(p.Teeth)
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if halfAngle(d.root) >= limit {
		return 0, fmt.Errorf("root circle radius %v cannot separate neighboring teeth", d.root)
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

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	closing, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closing, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	rp, lp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
	for i := range rp {
		rp[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == 0 || i == p.Samples-1 {
			lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
	}
	if _, err := s.CreateFitSpline(rp...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth right spline: %w", err)
	}
	s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
	if _, err := s.CreateFitSpline(lp...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth left spline: %w", err)
	}
	s.CreateArc(s.Origin(), rp[0], lp[0])
	return finishSingleProfile(ctx, s, 4, "embedded tooth")
}
