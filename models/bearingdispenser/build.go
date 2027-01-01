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

// site is the left pivot screw: head flush in the floor's underside, nut in the body's slot.
func site(d Dimensions) m2fastener.Site {
	return m2fastener.Site{Head: r3.Vec{X: PivotX, Y: d.PivotY, Z: -floorThickness}, Dir: r3.Vec{Z: 1},
		Corner: r3.Vec{Y: 1}, Length: boltLength, Cavity: floorThickness + 6}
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
	plan, err := b.plan(d)
	if err != nil {
		return nil, fmt.Errorf("bearingdispenser: housing plan: %w", err)
	}
	if m.Body, err = b.body(d, plan, top); err != nil {
		return nil, fmt.Errorf("bearingdispenser: body: %w", err)
	}
	if m.Floor, err = b.floor(d, plan, p.Bearing); err != nil {
		return nil, fmt.Errorf("bearingdispenser: floor: %w", err)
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
	if m.Levers[1], err = b.mirrored(m.Levers[0]); err != nil {
		return nil, fmt.Errorf("bearingdispenser: right lever: %w", err)
	}
	if adapter {
		if m.Adapter, m.Knobs, err = b.adapter(d); err != nil {
			return nil, fmt.Errorf("bearingdispenser: %w", err)
		}
	}
	if err := b.fasteners(d, m); err != nil {
		return nil, fmt.Errorf("bearingdispenser: %w", err)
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

// fasteners places the left bolt and nut and copies both to the right pivot.
func (b *builder) fasteners(d Dimensions, m *Model) error {
	left := site(d)
	bolt, err := m2fastener.PlaceBolt(b.ctx, b.doc, left)
	if err != nil {
		return fmt.Errorf("bolt: %w", err)
	}
	nut, err := m2fastener.PlaceNut(b.ctx, b.doc, left)
	if err != nil {
		return fmt.Errorf("nut: %w", err)
	}
	across, err := r3.Translation(r3.Vec{X: pivots()[1] - pivots()[0]})
	if err != nil {
		return err
	}
	otherBolt, otherNut := *bolt, *nut
	if otherBolt.Body, err = decad.Copy(bolt.Body).Place(decad.CopyTransform{Transform: across}).Do(b.ctx); err != nil {
		return fmt.Errorf("right bolt: %w", err)
	}
	if otherNut.Body, err = decad.Copy(nut.Body).Place(decad.CopyTransform{Transform: across}).Do(b.ctx); err != nil {
		return fmt.Errorf("right nut: %w", err)
	}
	m.Bolts = [2]*fastener.Bolt{bolt, &otherBolt}
	m.Nuts = [2]*fastener.Nut{nut, &otherNut}
	return nil
}
