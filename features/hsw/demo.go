package hsw

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Container names of the demo's bodies.
const (
	PlateContainerName = "Knob Plates"
	WallContainerName  = "Wall Patches"
)

// DefaultThickness is the demo plate's thickness in mm, and MinThickness the least one.
const (
	DefaultThickness = 3.0
	MinThickness     = 2.0
)

// MinPlateMargin is the least distance from a plate's knobs to its outline: the width of the chamfer that finishes the
// plate's edges.
const MinPlateMargin = 0.5

// Demo is a flat plate the shape of the outline with knobs on its top face, the z = 0 plane, and the patch of wall
// the knobs are snapped into.
type Demo struct {
	Plate, Wall *decad.Body
	// Centres are the knobs' positions.
	Centres []Point
	// Sketches holds every sketch the demo made.
	Sketches []*sketch.Sketch
}

// BuildDemo builds a plate of the given thickness, cut to p.Outline and p.Holes, with the knobs on it. It keeps the
// knobs at least as far from the outline as the plate's edge chamfer is wide, whatever p.Margin says. The plate
// prints with the face opposite the knobs on the bed. The wall patch is for display and fit checks; it is not a part to print.
func BuildDemo(ctx context.Context, doc *decad.Document, p Params, thickness float64) (*Demo, error) {
	if ctx == nil {
		return nil, fmt.Errorf("hsw demo: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("hsw demo: document must not be nil")
	}
	if !(thickness >= MinThickness) {
		return nil, fmt.Errorf("hsw demo: thickness must be at least %g mm, got %g", MinThickness, thickness)
	}
	p.Margin = max(p.Margin, MinPlateMargin)
	if err := p.Validate(); err != nil {
		return nil, err
	}
	b := &builder{doc: doc, world: sketch.NewWorld()}
	plate, err := b.prism(ctx, b.world.XY(), -thickness, thickness, p.Outline, "plate")
	if err != nil {
		return nil, err
	}
	for i, hole := range p.Holes {
		tool, err := b.prism(ctx, b.world.XY(), -thickness-1, thickness+2, hole, fmt.Sprintf("hole %d", i))
		if err != nil {
			return nil, err
		}
		if plate, err = decad.Cut(plate, tool).Do(ctx); err != nil {
			return nil, fmt.Errorf("hsw demo: cut hole %d: %w", i, err)
		}
	}
	if plate, err = chamferFaces(ctx, plate, thickness); err != nil {
		return nil, err
	}
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, fmt.Errorf("hsw demo: frame: %w", err)
	}
	knobs, err := Apply(ctx, doc, p, f, plate)
	if err != nil {
		return nil, err
	}
	wall, err := b.wall(ctx, knobs.Centres, p.Orientation.turn())
	if err != nil {
		return nil, err
	}
	for name, body := range map[string]*decad.Body{PlateContainerName: knobs.Host, WallContainerName: wall} {
		box, err := doc.Root().ChildNamed(name)
		if err != nil {
			return nil, fmt.Errorf("hsw demo: container %s: %w", name, err)
		}
		if err := box.AddBody(body); err != nil {
			return nil, fmt.Errorf("hsw demo: add body to %s: %w", name, err)
		}
	}
	return &Demo{Plate: knobs.Host, Wall: wall, Centres: knobs.Centres,
		Sketches: append(b.sketches, knobs.Sketches...)}, nil
}

// chamferFaces chamfers every outline edge of the plate's two faces.
func chamferFaces(ctx context.Context, plate *decad.Body, thickness float64) (*decad.Body, error) {
	var query *decad.EdgeQuery
	n := 0
	for _, e := range plate.Edges() {
		a, b := e.Start().Position().Value, e.End().Position().Value
		if a.Z != b.Z || (a.Z != 0 && a.Z != -thickness) {
			continue
		}
		pred := []decad.EdgePredicate{decad.EndpointAt(a), decad.ParallelTo(b.Sub(a))}
		if query == nil {
			query = decad.Edges(pred...)
		} else {
			query = query.Or(pred...)
		}
		n++
	}
	out, err := decad.Chamfer(plate, query.Exactly(n), units.Millimeters(MinPlateMargin)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw demo: chamfer plate: %w", err)
	}
	return out, nil
}
