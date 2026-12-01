package cubepuzzle

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// lineAt returns the predicates of a straight edge that has an endpoint at point and runs along dir.
func lineAt(point, dir r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.ParallelTo(dir)}
}

// arcAt returns the predicates of an arc that has an endpoint at point.
func arcAt(point r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.Circular()}
}

// edgeSet joins the predicate lists into one query that selects the union of their edges.
func edgeSet(sets ...[]decad.EdgePredicate) *decad.EdgeQuery {
	q := decad.Edges(sets[0]...)
	for _, s := range sets[1:] {
		q = q.Or(s...)
	}
	return q
}

// edgeSets concatenates edge predicate lists.
func edgeSets(sets ...[][]decad.EdgePredicate) [][]decad.EdgePredicate {
	var out [][]decad.EdgePredicate
	for _, s := range sets {
		out = append(out, s...)
	}
	return out
}

var (
	dirX = r3.Vec{X: 1}
	dirY = r3.Vec{Y: 1}
	dirZ = r3.Vec{Z: 1}
)

// placeBlock moves a block built in a local frame to the cube's frame by the translation t.
func placeBlock(ctx context.Context, b *decad.Body, t r3.Vec) (*decad.Body, error) {
	move, err := r3.Translation(t)
	if err != nil {
		return nil, fmt.Errorf("translation: %w", err)
	}
	out, err := decad.Transform(b, move).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("translate block: %w", err)
	}
	return out, nil
}

// cornerBlock builds the raw corner block: the local box [0,18.5]^3 with the plan round ri at (18.5, 18.5), the
// round ri over the top chain, the round rf over the three visible-face loops, moved by (-28.5, -28.5, -28.5).
func cornerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const s = 18.5
	ri, rf := p.InnerRound, p.FaceRound
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("corner block frame", err)
	}
	b0, sk, err := prismFrom(ctx, doc, f, 0, 0, s, s, [4]float64{0, 0, ri, 0}, s)
	if err != nil {
		return nil, nil, wrap("corner block prism", err)
	}
	O := r3.Vec{}
	chain := edgeSet(
		lineAt(r3.Vec{X: s, Z: s}, dirY),
		arcAt(r3.Vec{X: s, Y: s - ri, Z: s}),
		lineAt(r3.Vec{Y: s, Z: s}, dirX),
	)
	b1, err := decad.Fillet(b0, chain, mm(ri)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner block inner round", err)
	}
	loops := edgeSet(edgeSets(
		// face y = 0
		[][]decad.EdgePredicate{
			lineAt(O, dirX), lineAt(r3.Vec{X: s}, dirZ), arcAt(r3.Vec{X: s, Z: s - ri}),
			lineAt(r3.Vec{Z: s}, dirX), lineAt(O, dirZ),
		},
		// face z = 0
		[][]decad.EdgePredicate{
			lineAt(r3.Vec{X: s}, dirY), arcAt(r3.Vec{X: s, Y: s - ri}), lineAt(r3.Vec{Y: s}, dirX), lineAt(O, dirY),
		},
		// face x = 0
		[][]decad.EdgePredicate{
			lineAt(r3.Vec{Y: s}, dirZ), arcAt(r3.Vec{Y: s, Z: s - ri}), lineAt(r3.Vec{Z: s}, dirY),
		},
	)...)
	b2, err := decad.Fillet(b1, loops, mm(rf)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner block face round", err)
	}
	b3, err := placeBlock(ctx, b2, r3.Vec{X: -HalfSize, Y: -HalfSize, Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("corner block placement", err)
	}
	return b3, []*sketch.Sketch{sk}, nil
}

// edgeBlock builds the raw edge block: x +-9.25, y and z in [0, 18.75], plan rounds ri at (+-9.25, 18.75), the round
// ri over the top chain, the round rf over the two visible-face loops, moved by (0, -28.5, -28.5).
func edgeBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const e, h = EdgeHalfLength, 18.75
	ri, rf := p.InnerRound, p.FaceRound
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("edge block frame", err)
	}
	b0, sk, err := prismFrom(ctx, doc, f, -e, 0, e, h, [4]float64{0, 0, ri, ri}, h)
	if err != nil {
		return nil, nil, wrap("edge block prism", err)
	}
	chain := edgeSet(
		lineAt(r3.Vec{X: e, Z: h}, dirY),
		arcAt(r3.Vec{X: e, Y: h - ri, Z: h}),
		lineAt(r3.Vec{X: -e + ri, Y: h, Z: h}, dirX),
		arcAt(r3.Vec{X: -e, Y: h - ri, Z: h}),
		lineAt(r3.Vec{X: -e, Z: h}, dirY),
	)
	b1, err := decad.Fillet(b0, chain, mm(ri)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge block inner round", err)
	}
	loops := edgeSet(edgeSets(
		// face y = 0
		[][]decad.EdgePredicate{
			lineAt(r3.Vec{X: -e}, dirX), lineAt(r3.Vec{X: e}, dirZ), arcAt(r3.Vec{X: e, Z: h - ri}),
			lineAt(r3.Vec{X: -e + ri, Z: h}, dirX), arcAt(r3.Vec{X: -e, Z: h - ri}), lineAt(r3.Vec{X: -e}, dirZ),
		},
		// face z = 0
		[][]decad.EdgePredicate{
			lineAt(r3.Vec{X: e}, dirY), arcAt(r3.Vec{X: e, Y: h - ri}), lineAt(r3.Vec{X: -e + ri, Y: h}, dirX),
			arcAt(r3.Vec{X: -e, Y: h - ri}), lineAt(r3.Vec{X: -e}, dirY),
		},
	)...)
	b2, err := decad.Fillet(b1, loops, mm(rf)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge block face round", err)
	}
	b3, err := placeBlock(ctx, b2, r3.Vec{Y: -HalfSize, Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("edge block placement", err)
	}
	return b3, []*sketch.Sketch{sk}, nil
}

// centerBlock builds the raw center block: x and y +-9.25, z in [0, 18.75], all four plan corners rounded rc, the
// round rf over the outer loop of the start cap, moved by (0, 0, -28.5).
func centerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const e, h = EdgeHalfLength, 18.75
	rc, rf := p.CenterInnerRound, p.FaceRound
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("center block frame", err)
	}
	b0, sk, err := prismFrom(ctx, doc, f, -e, -e, e, e, [4]float64{rc, rc, rc, rc}, h)
	if err != nil {
		return nil, nil, wrap("center block prism", err)
	}
	b1, err := decad.Fillet(b0, decad.Edges(decad.OuterLoopOf(decad.CapStart(b0))), mm(rf)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("center block face round", err)
	}
	b2, err := placeBlock(ctx, b1, r3.Vec{Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("center block placement", err)
	}
	return b2, []*sketch.Sketch{sk}, nil
}
