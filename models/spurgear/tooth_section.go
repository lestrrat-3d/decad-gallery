package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

func buildToothSection(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	lp, rp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
	for i := range left {
		if i == p.Samples-1 {
			lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
		rp[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
	}
	lr, rr := rootContact(left[0], d), rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, lr.x, lr.y)
	rightRoot := sketchcheck.DimensionPoint(s, rr.x, rr.y)
	center := s.Origin()
	s.CreateLine(rightRoot, rp[0])
	if _, err = s.CreateFitSpline(rp...); err != nil {
		return nil, nil, fmt.Errorf("create right tooth spline: %w", err)
	}
	s.CreateArc(center, rp[p.Samples-1], lp[p.Samples-1])
	if _, err = s.CreateFitSpline(lp...); err != nil {
		return nil, nil, fmt.Errorf("create left tooth spline: %w", err)
	}
	s.CreateLine(lp[0], leftRoot)
	s.CreateArc(center, rightRoot, leftRoot)
	if _, err = s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve tooth sketch: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify tooth sketch: %w", err)
	}
	pr, err := oneProfile(s)
	if err != nil {
		return nil, nil, err
	}
	if len(pr.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth boundary count %d, expected 6", len(pr.Outer))
	}
	return s, pr, nil
}

// BuildToothSection returns one unextruded tooth profile at angle in radians.
func BuildToothSection(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || w == nil || plane == nil {
		return nil, nil, fmt.Errorf("context, world, and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("embedded tooth section is not supported")
	}
	return buildToothSection(ctx, w, plane, p, d, angle)
}

func embeddedCloseRadius(p Params, d dimensions) (float64, error) {
	halfAngle := func(r float64) float64 {
		x, y := involute(d.base, r)
		y = -y
		delta := d.backlash / (2 * d.pitch)
		px, py := involute(d.base, d.pitch)
		py = -py
		beta := math.Pi/(2*float64(p.Teeth)) - delta - math.Atan2(py, px)
		q := rotate(x, y, beta)
		return math.Atan2(q.y, q.x)
	}
	target := math.Pi / float64(p.Teeth)
	if halfAngle(d.base) < target {
		return d.base, nil
	}
	if halfAngle(d.root) >= target {
		return 0, fmt.Errorf("root circle has no clear closing radius")
	}
	lo, hi := d.base, d.root
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if halfAngle(mid) > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

func buildEmbeddedTooth(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := embeddedCloseRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	lp, rp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
	for i := range right {
		rp[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == 0 || i == len(left)-1 {
			lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
	}
	center := s.Origin()
	if _, err = s.CreateFitSpline(rp...); err != nil {
		return nil, nil, fmt.Errorf("create embedded right spline: %w", err)
	}
	s.CreateArc(center, rp[p.Samples-1], lp[p.Samples-1])
	if _, err = s.CreateFitSpline(lp...); err != nil {
		return nil, nil, fmt.Errorf("create embedded left spline: %w", err)
	}
	s.CreateArc(center, rp[0], lp[0])
	if _, err = s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve embedded tooth: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify embedded tooth: %w", err)
	}
	pr, err := oneProfile(s)
	if err != nil {
		return nil, nil, err
	}
	if len(pr.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth boundary count %d, expected 4", len(pr.Outer))
	}
	return s, pr, nil
}
