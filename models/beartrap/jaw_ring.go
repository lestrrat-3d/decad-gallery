package beartrap

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// referenceJawRing builds the reference jaw's semicircular body before its ends and teeth.
func referenceJawRing(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	w := sketch.NewWorld()
	frame, err := r3.NewFrame(r3.Vec{Z: 5}, r3.Vec{X: 1}, r3.Vec{Y: 1})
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
	or, ol := s.CreatePoint(68, 0), s.CreatePoint(-68, 0)
	ir, il := s.CreatePoint(60, 0), s.CreatePoint(-60, 0)
	outer, inner := s.CreateArc(o, or, ol), s.CreateArc(o, ir, il)
	s.CreateLine(ol, il)
	s.CreateLine(or, ir)
	s.AddConstraint(sketch.NewHorizontalPoints(o, or), sketch.NewHorizontalPoints(o, ol),
		sketch.NewHorizontalPoints(o, ir), sketch.NewHorizontalPoints(o, il),
		sketch.NewRadius(outer, 68), sketch.NewRadius(inner, 60))
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve reference jaw ring: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify reference jaw ring: %w", err)
	}
	if len(s.Profiles()) != 1 || !s.Profiles()[0].Valid {
		return nil, fmt.Errorf("reference jaw ring: expected one valid profile")
	}
	return decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(10), Dir: decad.Along}).Do(ctx)
}
