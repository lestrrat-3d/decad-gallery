package bearingdispenser

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Container names of the assembly's bodies.
const (
	HousingContainer = "Housing"
	LeverContainer   = "Levers"
	AdapterContainer = "Wall Adapters"
	BoltContainer    = "Bolts"
	NutContainer     = "Nuts"
)

const boltLength = 10.0

// Model is an assembled dispenser, every part in its place.
type Model struct {
	Body, Floor *decad.Body
	Levers      [2]*decad.Body
	// Adapter is the wall plate, and nil in a test section.
	Adapter *decad.Body
	// Knobs are the wall plate's knob centres in its wall face's frame: U runs along -X from Mid, V along +Z from half
	// its height.
	Knobs []hsw.Point
	Bolts [2]*fastener.Bolt
	Nuts  [2]*fastener.Nut
	// Sketches holds every sketch the construction made, each already verified fully constrained.
	Sketches []*sketch.Sketch
}

// NewDocument returns a document to build in.
func NewDocument() *decad.Document { return decad.New() }

// sites are the two pivot screws: head flush in the floor's underside, nut in the body's slot.
func sites(d Dimensions) [2]m2fastener.Site {
	var out [2]m2fastener.Site
	for i, x := range pivots() {
		out[i] = m2fastener.Site{Head: r3.Vec{X: x, Y: d.PivotY, Z: -floorThickness}, Dir: r3.Vec{Z: 1},
			Corner: r3.Vec{Y: 1}, Length: boltLength, Cavity: floorThickness + 6}
	}
	return out
}

// Build builds the whole dispenser with its wall adapter.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	return build(ctx, doc, p, BodyTop, true)
}

// BuildTestSection builds the bottom of the dispenser for a test print: a short body, the floor and both levers.
func BuildTestSection(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	return build(ctx, doc, p, SectionTop, false)
}

func build(ctx context.Context, doc *decad.Document, p Params, top float64, adapter bool) (*Model, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("bearingdispenser: context and document must not be nil")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	d := p.Dimensions()
	b := &builder{ctx: ctx, doc: doc}
	m := &Model{}
	var err error
	if m.Body, err = b.body(d, top); err != nil {
		return nil, fmt.Errorf("bearingdispenser: body: %w", err)
	}
	if m.Floor, err = b.floor(d, p.Bearing); err != nil {
		return nil, fmt.Errorf("bearingdispenser: floor: %w", err)
	}
	for _, s := range sites(d) {
		hole, sk, err := m2fastener.HoleTool(ctx, doc, s)
		if err != nil {
			return nil, fmt.Errorf("bearingdispenser: screw hole: %w", err)
		}
		b.sketches = append(b.sketches, sk)
		if m.Body, err = decad.Cut(m.Body, hole).Do(ctx); err != nil {
			return nil, fmt.Errorf("bearingdispenser: cut body screw hole: %w", err)
		}
		hole, sk, err = m2fastener.HoleTool(ctx, doc, s)
		if err != nil {
			return nil, fmt.Errorf("bearingdispenser: screw hole: %w", err)
		}
		b.sketches = append(b.sketches, sk)
		if m.Floor, err = decad.Cut(m.Floor, hole).Do(ctx); err != nil {
			return nil, fmt.Errorf("bearingdispenser: cut floor screw hole: %w", err)
		}
		pocket, sk, err := m2fastener.PocketTool(ctx, doc, s)
		if err != nil {
			return nil, fmt.Errorf("bearingdispenser: head pocket: %w", err)
		}
		b.sketches = append(b.sketches, sk)
		if m.Floor, err = decad.Cut(m.Floor, pocket).Do(ctx); err != nil {
			return nil, fmt.Errorf("bearingdispenser: cut head pocket: %w", err)
		}
		// Layered bridges over the pocket's floor print it without support.
		x, y := s.Head.X, s.Head.Y
		if m.Floor, err = b.cutPrisms(m.Floor,
			tool{"head bridge", -2.1, -1.6, bridge(x, y, 2.5, bridgeSlot)},
			tool{"head bridge square", -1.7, -1.2, bridge(x, y, bridgeSquare, bridgeSquare)}); err != nil {
			return nil, fmt.Errorf("bearingdispenser: %w", err)
		}
	}
	// Surface edge finishing: the long rims of the body's top and back and of the floor's underside.
	for _, face := range []struct {
		body   **decad.Body
		normal r3.Vec
		offset float64
		what   string
	}{
		{&m.Body, r3.Vec{Z: 1}, top, "body top"},
		{&m.Body, r3.Vec{Y: 1}, d.Back, "body back"},
		{&m.Floor, r3.Vec{Z: -1}, floorThickness, "floor underside"},
	} {
		chamfered, _, err := edgefinish.Chamfer(ctx, *face.body, face.normal, []float64{face.offset},
			edgefinish.Long(edgefinish.All), edgefinish.MinChamfer)
		// The test section's short faces may have no rim long enough to chamfer.
		if errors.Is(err, edgefinish.ErrNoEdge) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("bearingdispenser: chamfer %s: %w", face.what, err)
		}
		*face.body = chamfered
	}
	if m.Levers[0], err = b.lever(d); err != nil {
		return nil, fmt.Errorf("bearingdispenser: lever: %w", err)
	}
	middle, err := r3.NewFrame(r3.Vec{X: Mid}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	if m.Levers[1], err = decad.MirroredCopy(m.Levers[0], decad.MirrorFrame{Frame: middle}).Do(ctx); err != nil {
		return nil, fmt.Errorf("bearingdispenser: right lever: %w", err)
	}
	if adapter {
		if m.Adapter, m.Knobs, err = b.adapter(d); err != nil {
			return nil, fmt.Errorf("bearingdispenser: %w", err)
		}
	}
	for i, s := range sites(d) {
		if m.Bolts[i], err = m2fastener.PlaceBolt(ctx, doc, s); err != nil {
			return nil, fmt.Errorf("bearingdispenser: bolt: %w", err)
		}
		if m.Nuts[i], err = m2fastener.PlaceNut(ctx, doc, s); err != nil {
			return nil, fmt.Errorf("bearingdispenser: nut: %w", err)
		}
	}
	m.Sketches = b.sketches
	for _, part := range Bodies(m) {
		c, err := doc.Root().ChildNamed(part.Group[0])
		if err != nil {
			return nil, fmt.Errorf("bearingdispenser: container %s: %w", part.Group[0], err)
		}
		if err := c.AddBody(part.Body); err != nil {
			return nil, fmt.Errorf("bearingdispenser: add %s: %w", part.Name, err)
		}
	}
	return m, nil
}
