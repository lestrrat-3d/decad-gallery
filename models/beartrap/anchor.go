package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// anchorBolt is the anchor's M2 x 10 bolt in the jaw's own frame. It stands on the ring's middle radius, midway between
// the teeth at 143.1 and 157.5 degrees. Its head sinks into the anchor bar's top face at Z = 18, and its nut sits in a
// hex pocket open to the ring's lower face at Z = 5, between those teeth.
func anchorBolt() m2fastener.Site {
	azimuth := 150.3 * math.Pi / 180
	radial := r3.Vec{X: math.Cos(azimuth), Y: math.Sin(azimuth)}
	return m2fastener.Site{Head: radial.Scale(64).Add(r3.Vec{Z: 18}), Dir: r3.Vec{Z: -1}, Corner: radial, Length: 10,
		Cavity: 18 - 5 - m2fastener.NutCavityHeight}
}

// cutJawFastener cuts the anchor bolt's clearance hole and open nut pocket into the jaw.
func cutJawFastener(ctx context.Context, doc *decad.Document, jaw *decad.Body) *decad.Body {
	site := anchorBolt()
	jaw = cutTool(ctx, jaw, func() (*decad.Body, *sketch.Sketch, error) { return m2fastener.HoleTool(ctx, doc, site) })
	return cutTool(ctx, jaw, func() (*decad.Body, *sketch.Sketch, error) {
		return m2fastener.HexPocketTool(ctx, doc, site, m2fastener.NutCavityHeight+m2fastener.Stock)
	})
}

// cutTool builds a cutter, verifies its sketch and cuts it from body.
func cutTool(ctx context.Context, body *decad.Body, build func() (*decad.Body, *sketch.Sketch, error)) *decad.Body {
	tool, s, err := build()
	if err != nil {
		panic(err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(err)
	}
	return mustPair(decad.Cut(body, tool).Do(ctx))
}

// buildAnchor builds the removable spring anchor in the jaw's own frame: a 32 x 7 x 3 bar on the ring's upper face
// and a 6 x 19 x 21 stem beyond the barrel end, joined with R1.5 roots. leg is the upper spring leg in the same frame;
// its bore runs through the stem, so no blind end leaves corners in a layer.
func buildAnchor(ctx context.Context, doc *decad.Document, leg springLeg) *decad.Body {
	bar := fixtureBox(ctx, doc, 32, 7, 3, r3.Vec{X: -84, Y: 28.5, Z: 15})
	stem := fixtureBox(ctx, doc, 6, 19, 21, r3.Vec{X: -86, Y: 19, Z: -3})
	anchor := mustPair(decad.Union(bar, stem).Do(ctx))
	anchor = mustPair(decad.Fillet(anchor, decad.Edges(decad.Concave()).Exactly(3), units.Millimeters(1.5)).TangentChain().Do(ctx))
	anchor = mustPair(decad.Cut(anchor, legBore(ctx, doc, leg, jawLegRadius, 20)).Do(ctx))
	site := anchorBolt()
	anchor = cutTool(ctx, anchor, func() (*decad.Body, *sketch.Sketch, error) { return m2fastener.HoleTool(ctx, doc, site) })
	anchor = cutTool(ctx, anchor, func() (*decad.Body, *sketch.Sketch, error) { return m2fastener.PocketTool(ctx, doc, site) })
	if _, err := anchor.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify spring anchor: %w", err))
	}
	return anchor
}

// posedSite moves a fastener site by xf.
func posedSite(s m2fastener.Site, xf r3.Transform) m2fastener.Site {
	s.Head, s.Dir, s.Corner = xf.Apply(s.Head), xf.ApplyDir(s.Dir), xf.ApplyDir(s.Corner)
	return s
}
