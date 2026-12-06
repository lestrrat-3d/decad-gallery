package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// BuildToothSection draws one ordinary tooth at the signed angle in radians
// about the supplied plane's origin. It returns a solved, verified sketch
// and its closed profile. Embedded teeth require the whole-gear profile API.
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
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

func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions, angle float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create tooth section sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	lp, rp := dimensionFlankPoints(s, left, right, false)
	leftRoot, rightRoot := rootContact(left[0], d), rootContact(right[0], d)
	lr := sketchcheck.DimensionArcEnd(s, leftRoot.x, leftRoot.y)
	rr := sketchcheck.DimensionPoint(s, rightRoot.x, rightRoot.y)
	if err := drawOrdinaryTooth(s, lp, rp, lr, rr); err != nil {
		return nil, nil, fmt.Errorf("tooth 0: %w", err)
	}
	// The closed boundary traverses this short arc from left to right.
	s.CreateArc(s.Origin(), rr, lr)
	profile, err := oneProfile(ctx, s, 6)
	if err != nil {
		return nil, nil, fmt.Errorf("ordinary tooth section: %w", err)
	}
	return s, profile, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	lp, rp := dimensionFlankPoints(s, left, right, true)
	if _, _, err := drawFlanks(s, lp, rp); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), rp[0], lp[0])
	profile, err := oneProfile(ctx, s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth section: %w", err)
	}
	return s, profile, nil
}

func closingRadius(p Params, d dimensions) (float64, error) {
	limit := math.Pi / float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	halfAngle := func(radius float64) float64 {
		mirrored := mirroredInvolute(d.base, radius)
		flank := rotate(mirrored.x, mirrored.y, beta)
		return math.Atan2(flank.y, flank.x)
	}

	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= limit {
		return 0, fmt.Errorf("root circle radius %v gives flank half-angle %v, must be below %v", d.root, angle, limit)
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

func dimensionFlankPoints(s *sketch.Sketch, left, right []point, closeAtBase bool) ([]*sketch.Point, []*sketch.Point) {
	lp, rp := make([]*sketch.Point, len(left)), make([]*sketch.Point, len(right))
	for i, p := range right {
		rp[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	for i, p := range left {
		if i == len(left)-1 || (i == 0 && closeAtBase) {
			lp[i] = sketchcheck.DimensionArcEnd(s, p.x, p.y)
			continue
		}
		lp[i] = sketchcheck.DimensionPoint(s, p.x, p.y)
	}
	return lp, rp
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

func drawOrdinaryTooth(s *sketch.Sketch, left, right []*sketch.Point, leftRoot, rightRoot *sketch.Point) error {
	s.CreateLine(rightRoot, right[0])
	if _, _, err := drawFlanks(s, left, right); err != nil {
		return err
	}
	s.CreateLine(left[0], leftRoot)
	return nil
}
