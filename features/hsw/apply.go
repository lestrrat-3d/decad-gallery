package hsw

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Knobs is the result of Place or Apply.
type Knobs struct {
	// Centres are the knobs' positions in the frame, from the top row down.
	Centres []Point
	// Bodies holds one body per knob when Place made them, and is nil after Apply, which joins them to the host.
	Bodies []*decad.Body
	// Host is the finished host after Apply, and nil after Place.
	Host *decad.Body
	// Sketches holds every sketch the construction made, each already verified fully constrained.
	Sketches []*sketch.Sketch
}

// Place adds the knobs to doc as separate bodies. The frame f places them: its origin and its U and V axes give the
// plane the outline is drawn in, V points up the wall, and the knobs stand along U x V.
func Place(ctx context.Context, doc *decad.Document, p Params, f r3.Frame) (*Knobs, error) {
	if ctx == nil {
		return nil, fmt.Errorf("hsw: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("hsw: document must not be nil")
	}
	if !f.IsValid() {
		return nil, fmt.Errorf("hsw: frame must be valid")
	}
	centres, err := Layout(p)
	if err != nil {
		return nil, err
	}
	world, err := r3.FromFrame(f)
	if err != nil {
		return nil, fmt.Errorf("hsw: frame: %w", err)
	}
	b := &builder{doc: doc, world: sketch.NewWorld()}
	// A knob is built with a face toward +Y, as a wall with flat tops takes it.
	turn, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(math.Round(p.Orientation.turn()*180/math.Pi)-90))
	if err != nil {
		return nil, fmt.Errorf("hsw: turn knob: %w", err)
	}
	knob, err := b.knob(ctx)
	if err != nil {
		return nil, err
	}
	out := &Knobs{Centres: centres}
	for i, c := range centres {
		move, err := r3.Translation(r3.Vec{X: c.U, Y: c.V})
		if err != nil {
			return nil, fmt.Errorf("hsw: place knob: %w", err)
		}
		if move, err = turn.Then(move); err != nil {
			return nil, fmt.Errorf("hsw: place knob: %w", err)
		}
		if move, err = move.Then(world); err != nil {
			return nil, fmt.Errorf("hsw: place knob: %w", err)
		}
		var placed *decad.Body
		if i == len(centres)-1 {
			placed, err = decad.Transform(knob, move).Do(ctx)
		} else {
			placed, err = decad.Copy(knob).Place(decad.CopyTransform{Transform: move}).Do(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("hsw: place knob: %w", err)
		}
		out.Bodies = append(out.Bodies, placed)
	}
	out.Sketches = b.sketches
	return out, nil
}

// Apply joins the knobs to a face of host. The frame lies on that face, with U x V pointing out of the part; see Place.
// The outline must lie on the face. Apply retires host, as decad.Union does, and returns the finished body in Host.
func Apply(ctx context.Context, doc *decad.Document, p Params, f r3.Frame, host *decad.Body) (*Knobs, error) {
	if host == nil {
		return nil, fmt.Errorf("hsw: host must not be nil")
	}
	out, err := Place(ctx, doc, p, f)
	if err != nil {
		return nil, err
	}
	joined, err := decad.Union(append([]*decad.Body{host}, out.Bodies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: join knobs to host: %w", err)
	}
	out.Host, out.Bodies = joined, nil
	return out, nil
}
