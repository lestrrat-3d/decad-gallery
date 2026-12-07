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

// referenceJawBarrel uses the measured middle profile; its complete 3D transition is not established.
func referenceJawBarrel(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	w := sketch.NewWorld()
	frame, err := r3.NewFrame(r3.Vec{X: -60}, r3.Vec{Z: 1}, r3.Vec{Y: 1})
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
	o := s.Origin()
	center, a, b := s.CreatePoint(0, -8), s.CreatePoint(0, 0), s.CreatePoint(0, -16)
	x := 15 - 5*math.Sqrt2
	d, roundCenter := s.CreatePoint(x, -16), s.CreatePoint(x, -11)
	e := s.CreatePoint(15-2.5*math.Sqrt2, -11-2.5*math.Sqrt2)
	f, g := s.CreatePoint(15, -11), s.CreatePoint(15, 0)
	arc := s.CreateArc(center, a, b)
	low := s.CreateLine(b, d)
	round := s.CreateArc(roundCenter, d, e)
	diag, wall, top := s.CreateLine(e, f), s.CreateLine(f, g), s.CreateLine(g, a)
	bore := s.CreateCircle(center, 5)
	s.AddConstraint(sketch.NewVerticalPoints(o, center), sketch.NewVerticalDistance(o, center, -8),
		sketch.NewVerticalPoints(center, a), sketch.NewVerticalPoints(center, b), sketch.NewRadius(arc, 8),
		sketch.NewHorizontal(low), sketch.NewRadius(round, 5), sketch.NewTangent(low, round),
		sketch.NewTangent(diag, round), sketch.NewAngle(low, diag, 45), sketch.NewVertical(wall),
		sketch.NewHorizontal(top), sketch.NewHorizontalDistance(o, g, 15),
		sketch.NewVerticalDistance(o, f, -11), sketch.NewRadius(bore, 5))
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve barrel profile: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify barrel profile: %w", err)
	}
	var profile *sketch.Profile
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == 1 {
			if profile != nil {
				return nil, fmt.Errorf("barrel: multiple valid profiles")
			}
			profile = p
		}
	}
	if profile == nil {
		return nil, fmt.Errorf("barrel: no valid profile with a bore")
	}
	body, err := decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(8), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude barrel: %w", err)
	}
	edges := decad.Edges(decad.OuterLoopOf(decad.CapStart(body))).Or(decad.OuterLoopOf(decad.CapEnd(body))).
		Or(decad.EndpointAt(r3.Vec{X: -60, Y: -8, Z: 5}), decad.Circular()).
		Or(decad.EndpointAt(r3.Vec{X: -68, Y: -8, Z: 5}), decad.Circular())
	return decad.Chamfer(body, edges.Exactly(14), units.Millimeters(1)).Do(ctx)
}
