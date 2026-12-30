package hsw

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// builder collects every sketch the construction makes.
type builder struct {
	doc      *decad.Document
	world    *sketch.World
	sketches []*sketch.Sketch
}

func (b *builder) sketchOn(base *sketch.Plane, offset float64) (*sketch.Sketch, error) {
	plane := base
	if offset != 0 {
		var err error
		if plane, err = b.world.CreateOffsetPlane(base, offset); err != nil {
			return nil, fmt.Errorf("hsw: create plane: %w", err)
		}
	}
	s, err := b.world.CreateSketch(plane)
	if err != nil {
		return nil, fmt.Errorf("hsw: create sketch: %w", err)
	}
	return s, nil
}

// finish solves and verifies s and returns its only valid profile.
func (b *builder) finish(ctx context.Context, s *sketch.Sketch, what string) (*sketch.Profile, error) {
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("hsw: solve %s sketch: %w", what, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("hsw: verify %s sketch: %w", what, err)
	}
	var chosen *sketch.Profile
	for _, c := range s.Profiles() {
		if !c.Valid {
			continue
		}
		if chosen != nil {
			return nil, fmt.Errorf("hsw: %s sketch: several valid profiles", what)
		}
		chosen = c
	}
	if chosen == nil {
		return nil, fmt.Errorf("hsw: %s sketch: no valid profile", what)
	}
	b.sketches = append(b.sketches, s)
	return chosen, nil
}

func (b *builder) extrude(ctx context.Context, s *sketch.Sketch, height float64, what string) (*decad.Body, error) {
	profile, err := b.finish(ctx, s, what)
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(b.doc, s, profile, decad.Distance{D: units.Millimeters(height), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: extrude %s: %w", what, err)
	}
	return body, nil
}

// polygon draws the closed outline through the corners, each dimensioned from the origin.
func polygon(s *sketch.Sketch, corners []Point) {
	points := make([]*sketch.Point, len(corners))
	for i, c := range corners {
		points[i] = sketchcheck.DimensionPoint(s, c.U, c.V)
	}
	for i := range points {
		s.CreateLine(points[i], points[(i+1)%len(points)])
	}
}

// prism extrudes the polygon on base, shifted offset along the base's normal, by height along it.
func (b *builder) prism(ctx context.Context, base *sketch.Plane, offset, height float64, corners []Point,
	what string) (*decad.Body, error) {
	s, err := b.sketchOn(base, offset)
	if err != nil {
		return nil, err
	}
	polygon(s, corners)
	return b.extrude(ctx, s, height, what)
}

// hexagon draws a regular hexagon on the origin with a face normal turn radians from U.
func (b *builder) hexagon(ctx context.Context, z, apothem, turn float64, what string) (
	*sketch.Sketch, *sketch.Profile, error) {
	s, err := b.sketchOn(b.world.XY(), z)
	if err != nil {
		return nil, nil, err
	}
	radius := apothem * 2 / math.Sqrt(3)
	corners := make([]Point, 6)
	for k := range corners {
		a := turn - math.Pi/6 + float64(k)*math.Pi/3
		corners[k] = Point{radius * math.Cos(a), radius * math.Sin(a)}
	}
	polygon(s, corners)
	profile, err := b.finish(ctx, s, what)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// arcEnd places an end of an arc whose radius is set: it dimensions the one coordinate the radius leaves free.
func arcEnd(s *sketch.Sketch, x, y float64, dimensionX bool) *sketch.Point {
	p := s.CreatePoint(x, y)
	if dimensionX {
		s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), p, x))
	} else {
		s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), p, y))
	}
	return p
}
