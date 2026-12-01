package cubepuzzle

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Size symbols of the raw blocks.
const (
	blockSide   = 18.5  // corner block side s
	blockHalf   = 9.25  // edge and center half width e
	blockHeight = 18.75 // edge and center block height h
)

var (
	dirX = r3.Vec{X: 1}
	dirY = r3.Vec{Y: 1}
	dirZ = r3.Vec{Z: 1}
)

// lineAt returns the predicates of a straight edge that has an endpoint at point and runs along dir.
func lineAt(point, dir r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.ParallelTo(dir)}
}

// arcAt returns the predicates of an arc that has an endpoint at point.
func arcAt(point r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.Circular()}
}

// edgeSet joins predicate lists into one query: the union of the edges that each list selects.
func edgeSet(sets ...[]decad.EdgePredicate) *decad.EdgeQuery {
	q := decad.Edges(sets[0]...)
	for _, set := range sets[1:] {
		q = q.Or(set...)
	}
	return q
}

// prismFrom draws the rectangle [u0,u1] x [v0,v1] in the frame's (U, V), rounds the corners that corners names
// (corner i is ps[i] in the order (u0,v0), (u1,v0), (u1,v1), (u0,v1)), and extrudes it by height along the frame's
// normal. Each side line is held by its direction and its distance from the sketch origin, so the rounds leave the
// sketch fully constrained.
func prismFrom(ctx context.Context, doc *decad.Document, f r3.Frame, u0, v0, u1, v1 float64, corners [4]float64,
	height float64) (*decad.Body, *sketch.Sketch, error) {
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	if err := buildPrism(sk, u0, v0, u1, v1, corners); err != nil {
		return nil, nil, err
	}
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(height), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude: %w", err)
	}
	return body, sk, nil
}

// buildPrism draws the rectangle [u0,u1] x [v0,v1] with its side lines held by direction and distance from the
// origin, and rounds the corners that corners names.
func buildPrism(sk *sketch.Sketch, u0, v0, u1, v1 float64, corners [4]float64) error {
	ps := [4]*sketch.Point{
		sk.CreatePoint(u0, v0), sk.CreatePoint(u1, v0), sk.CreatePoint(u1, v1), sk.CreatePoint(u0, v1),
	}
	var ls [4]*sketch.Line
	for i := range ls {
		ls[i] = sk.CreateLine(ps[i], ps[(i+1)%4])
	}
	coords := [4]float64{v0, u1, v1, u0}
	for i, l := range ls {
		axisLineConstraints(sk, l, i%2 == 0, coords[i])
	}
	for i, r := range corners {
		if r <= 0 {
			continue
		}
		if _, err := sketch.CreateFillet(sk, ls[(i+3)%4], ls[i], ps[i], r); err != nil {
			return fmt.Errorf("round corner %d: %w", i, err)
		}
	}
	return nil
}

// moveBy translates a body by v.
func moveBy(ctx context.Context, b *decad.Body, v r3.Vec) (*decad.Body, error) {
	t, err := r3.Translation(v)
	if err != nil {
		return nil, fmt.Errorf("create translation: %w", err)
	}
	moved, err := decad.Transform(b, t).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("translate: %w", err)
	}
	return moved, nil
}

// cornerBlock builds the raw corner block in the cube's frame: the box [0,18.5]^3 with the plan round ri at (18.5,
// 18.5), the round ri over the top chain, then the round rf over the three visible-face loops, moved by
// (-28.5, -28.5, -28.5).
func cornerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, "corner block"); err != nil {
		return nil, nil, err
	}
	s, ri, rf := blockSide, p.InnerRound, p.FaceRound
	f, err := standardFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("corner block frame", err)
	}
	b0, sk, err := prismFrom(ctx, doc, f, 0, 0, s, s, [4]float64{0, 0, ri, 0}, s)
	if err != nil {
		return nil, nil, wrap("corner block prism", err)
	}
	o := r3.Vec{}
	chain := edgeSet(
		lineAt(r3.Vec{X: s, Z: s}, dirY),
		arcAt(r3.Vec{X: s, Y: s - ri, Z: s}),
		lineAt(r3.Vec{Y: s, Z: s}, dirX),
	)
	b1, err := decad.Fillet(b0, chain, mm(ri)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner block inner round", err)
	}
	loops := edgeSet(
		// face y = 0
		lineAt(o, dirX), lineAt(r3.Vec{X: s}, dirZ), arcAt(r3.Vec{X: s, Z: s - ri}), lineAt(r3.Vec{Z: s}, dirX),
		lineAt(o, dirZ),
		// face z = 0
		lineAt(r3.Vec{X: s}, dirY), arcAt(r3.Vec{X: s, Y: s - ri}), lineAt(r3.Vec{Y: s}, dirX), lineAt(o, dirY),
		// face x = 0
		lineAt(r3.Vec{Y: s}, dirZ), arcAt(r3.Vec{Y: s, Z: s - ri}), lineAt(r3.Vec{Z: s}, dirY),
	)
	b2, err := decad.Fillet(b1, loops, mm(rf)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner block face round", err)
	}
	b3, err := moveBy(ctx, b2, r3.Vec{X: -HalfSize, Y: -HalfSize, Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("corner block placement", err)
	}
	return b3, []*sketch.Sketch{sk}, nil
}

// edgeBlock builds the raw edge block in the cube's frame: x +-9.25, y and z in [0,18.75] with the plan rounds ri at
// (+-9.25, 18.75), the round ri over the top chain, then the round rf over the two visible-face loops, moved by
// (0, -28.5, -28.5).
func edgeBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, "edge block"); err != nil {
		return nil, nil, err
	}
	e, h, ri, rf := blockHalf, blockHeight, p.InnerRound, p.FaceRound
	f, err := standardFrame(r3.Vec{})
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
	loops := edgeSet(
		// face y = 0
		lineAt(r3.Vec{X: -e}, dirX), lineAt(r3.Vec{X: e}, dirZ), arcAt(r3.Vec{X: e, Z: h - ri}),
		lineAt(r3.Vec{X: -e + ri, Z: h}, dirX), arcAt(r3.Vec{X: -e, Z: h - ri}), lineAt(r3.Vec{X: -e}, dirZ),
		// face z = 0
		lineAt(r3.Vec{X: e}, dirY), arcAt(r3.Vec{X: e, Y: h - ri}), lineAt(r3.Vec{X: -e + ri, Y: h}, dirX),
		arcAt(r3.Vec{X: -e, Y: h - ri}), lineAt(r3.Vec{X: -e}, dirY),
	)
	b2, err := decad.Fillet(b1, loops, mm(rf)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge block face round", err)
	}
	b3, err := moveBy(ctx, b2, r3.Vec{Y: -HalfSize, Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("edge block placement", err)
	}
	return b3, []*sketch.Sketch{sk}, nil
}

// centerBlock builds the raw center block in the cube's frame: x, y +-9.25 with the plan rounds rc at all four
// corners, z in [0,18.75], the round rf over the outer loop of the start cap, moved by (0, 0, -28.5).
func centerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, "center block"); err != nil {
		return nil, nil, err
	}
	e, h, rc, rf := blockHalf, blockHeight, p.CenterInnerRound, p.FaceRound
	f, err := standardFrame(r3.Vec{})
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
	b2, err := moveBy(ctx, b1, r3.Vec{Z: -HalfSize})
	if err != nil {
		return nil, nil, wrap("center block placement", err)
	}
	return b2, []*sketch.Sketch{sk}, nil
}
