package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// jawTooth clips the sampled trapezoid approximation to the ring's cylindrical walls.
func jawTooth(ctx context.Context, doc *decad.Document, azimuth, middle, sense float64) (*decad.Body, error) {
	w := sketch.NewWorld()
	frame, err := r3.NewFrame(r3.Vec{Z: middle - 5}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	plane, err := w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	inner, outer := s.CreateCircle(s.Origin(), 60), s.CreateCircle(s.Origin(), 68)
	s.AddConstraint(sketch.NewRadius(inner, 60), sketch.NewRadius(outer, 68))
	if _, err = s.Solve(ctx); err != nil {
		return nil, err
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, err
	}
	var profile *sketch.Profile
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == 1 {
			if profile != nil {
				return nil, fmt.Errorf("tooth clip: multiple annular profiles")
			}
			profile = p
		}
	}
	if profile == nil {
		return nil, fmt.Errorf("tooth clip: missing annular profile")
	}
	clip, err := decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(10), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, err
	}

	w = sketch.NewWorld()
	angle := azimuth * math.Pi / 180
	radial := r3.Vec{X: math.Cos(angle), Y: math.Sin(angle)}
	tangent := r3.Vec{X: -math.Sin(angle), Y: math.Cos(angle)}
	frame, err = r3.NewFrame(radial.Scale(59.7).Add(r3.Vec{Z: middle}), tangent.Scale(sense), r3.Vec{Z: sense})
	if err != nil {
		return nil, err
	}
	plane, err = w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err = w.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	p0, p1 := sketchcheck.DimensionPoint(s, -5.037, 5), sketchcheck.DimensionPoint(s, 5.037, 5)
	p2, p3 := sketchcheck.DimensionPoint(s, 2, -5), sketchcheck.DimensionPoint(s, -2, -5)
	l0, l1 := s.CreateLine(p0, p1), s.CreateLine(p1, p2)
	l2, l3 := s.CreateLine(p2, p3), s.CreateLine(p3, p0)
	if _, err = sketch.CreateFillet(s, l1, l2, p2, 1); err != nil {
		return nil, err
	}
	if _, err = sketch.CreateFillet(s, l2, l3, p3, 1); err != nil {
		return nil, err
	}
	slope := math.Atan2(10, 3.037) * 180 / math.Pi
	s.AddConstraint(sketch.NewHorizontal(l2), sketch.NewDistancePointLine(s.Origin(), l2, 5),
		sketch.NewAngle(l0, l1, -180+slope), sketch.NewAngle(l0, l3, 180-slope))
	if _, err = s.Solve(ctx); err != nil {
		return nil, err
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, err
	}
	if len(s.Profiles()) != 1 || !s.Profiles()[0].Valid {
		return nil, fmt.Errorf("tooth stock: missing unique profile")
	}
	stock, err := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(8.6), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, err
	}
	return decad.Intersect(stock, clip).Do(ctx)
}
