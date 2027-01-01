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

// finish solves and verifies s and returns its profiles, which must be count regions without holes.
func (b *builder) finish(ctx context.Context, s *sketch.Sketch, count int, what string) (
	[]*sketch.Profile, error) {
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("hsw: solve %s sketch: %w", what, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("hsw: verify %s sketch: %w", what, err)
	}
	profiles := s.Profiles()
	if len(profiles) != count {
		return nil, fmt.Errorf("hsw: %s sketch: %d profiles, want %d", what, len(profiles), count)
	}
	for _, p := range profiles {
		if !p.Valid || len(p.Holes) != 0 {
			return nil, fmt.Errorf("hsw: %s sketch: a profile is not a plain region", what)
		}
	}
	b.sketches = append(b.sketches, s)
	return profiles, nil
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

// prism extrudes the polygon on base by height, from start along the base's normal.
func (b *builder) prism(ctx context.Context, base *sketch.Plane, start, height float64, corners []Point, what string) (
	*decad.Body, error) {
	s, err := b.sketchOn(base, 0)
	if err != nil {
		return nil, err
	}
	polygon(s, corners)
	profiles, err := b.finish(ctx, s, 1, what)
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(b.doc, s, profiles[0], up(height)).StartOffset(units.Millimeters(start)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: extrude %s: %w", what, err)
	}
	return body, nil
}

// up is the extent that runs distance along the sketch's normal.
func up(distance float64) decad.Extent {
	return decad.Distance{D: units.Millimeters(distance), Dir: decad.Along}
}

// hexagon draws a regular hexagon on the origin with a face normal turn radians from U.
func (b *builder) hexagon(ctx context.Context, z, apothem, turn float64, what string) (
	*sketch.Sketch, *sketch.Profile, error) {
	s, err := b.sketchOn(b.world.XY(), z)
	if err != nil {
		return nil, nil, err
	}
	radius := apothem * 2 / math.Sqrt(3)
	corners := make([]Point, faces)
	for k := range corners {
		a := turn - math.Pi/6 + float64(k)*math.Pi/3
		corners[k] = Point{radius * math.Cos(a), radius * math.Sin(a)}
	}
	polygon(s, corners)
	profiles, err := b.finish(ctx, s, 1, what)
	if err != nil {
		return nil, nil, err
	}
	return s, profiles[0], nil
}

// edge starts at a point and runs to the next edge's point, as a line or as a counterclockwise arc about centre.
type edge struct {
	at     Point
	arc    bool
	centre Point
}

// outline draws the closed outline turned k faces about the origin. A point that starts after a line is dimensioned
// both ways. An arc's end keeps one coordinate free for the arc's equal-radius relation.
func outline(s *sketch.Sketch, edges []edge, k int) {
	sin, cos := math.Sincos(float64(k) * math.Pi / 3)
	turned := func(p Point) Point { return Point{p.U*cos - p.V*sin, p.U*sin + p.V*cos} }
	n := len(edges)
	points := make([]*sketch.Point, n)
	for i, e := range edges {
		at, before := turned(e.at), edges[(i+n-1)%n]
		if !before.arc {
			points[i] = sketchcheck.DimensionPoint(s, at.U, at.V)
			continue
		}
		centre := turned(before.centre)
		points[i] = s.CreatePoint(at.U, at.V)
		if math.Abs(at.U-centre.U) >= math.Abs(at.V-centre.V) {
			s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), points[i], at.V))
		} else {
			s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), points[i], at.U))
		}
	}
	for i, e := range edges {
		next := points[(i+1)%n]
		if !e.arc {
			s.CreateLine(points[i], next)
			continue
		}
		centre := turned(e.centre)
		s.CreateArc(sketchcheck.DimensionPoint(s, centre.U, centre.V), points[i], next)
	}
}
