package cubepuzzle

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

var (
	dirX = r3.NewVec(1, 0, 0)
	dirY = r3.NewVec(0, 1, 0)
	dirZ = r3.NewVec(0, 0, 1)
)

// lineAt returns the predicates of a straight edge that has an endpoint at point and runs along dir.
func lineAt(point, dir r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.ParallelTo(dir)}
}

// arcAt returns the predicates of an arc that has an endpoint at point.
func arcAt(point r3.Vec) []decad.EdgePredicate {
	return []decad.EdgePredicate{decad.EndpointAt(point), decad.Circular()}
}

// edgeSet builds the union of the given predicate lists.
func edgeSet(sets ...[]decad.EdgePredicate) *decad.EdgeQuery {
	q := decad.Edges(sets[0]...)
	for _, s := range sets[1:] {
		q.Or(s...)
	}
	return q
}

// prismFrom draws the rectangle [u0,u1] x [v0,v1] in the frame's (U, V), rounds the corners with corners[i] > 0 and
// extrudes it along the frame's normal. Corner i is (u0,v0), (u1,v0), (u1,v1), (u0,v1) in turn.
func prismFrom(ctx context.Context, doc *decad.Document, f r3.Frame, u0, v0, u1, v1 float64, corners [4]float64,
	height float64) (*decad.Body, *sketch.Sketch, error) {
	if err := checkCtx(ctx, "prism"); err != nil {
		return nil, nil, err
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("prism sketch", err)
	}
	if err := drawRectangle(sk, u0, v0, u1, v1, corners); err != nil {
		return nil, nil, wrap("prism sketch", err)
	}
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, wrap("prism sketch", err)
	}
	body, err := extrudeAlong(ctx, "prism extrude", doc, sk, profile, height)
	if err != nil {
		return nil, nil, err
	}
	return body, sk, nil
}

// drawRectangle adds the rectangle of prismFrom to sk. Each side line carries its own position constraint and no
// corner point is dimensioned, so a corner fillet removes only its point.
func drawRectangle(sk *sketch.Sketch, u0, v0, u1, v1 float64, corners [4]float64) error {
	ps := [4]*sketch.Point{sk.CreatePoint(u0, v0), sk.CreatePoint(u1, v0), sk.CreatePoint(u1, v1), sk.CreatePoint(u0, v1)}
	var ls [4]*sketch.Line
	for i := range ls {
		ls[i] = sk.CreateLine(ps[i], ps[(i+1)%4])
	}
	sk.AddConstraint(
		sketch.NewHorizontal(ls[0]), sketch.NewVertical(ls[1]),
		sketch.NewHorizontal(ls[2]), sketch.NewVertical(ls[3]),
	)
	coordinates := [4]float64{v0, u1, v1, u0}
	for i, l := range ls {
		sk.AddConstraint(lineAtDistance(sk, l, coordinates[i]))
	}
	for i, r := range corners {
		if r <= 0 {
			continue
		}
		if _, err := sketch.CreateFillet(sk, ls[(i+3)%4], ls[i], ps[i], r); err != nil {
			return err
		}
	}
	return nil
}

// cornerBlock builds the raw corner block at the (-,-,-) octant.
func cornerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const s = 2 * EdgeHalfLength
	ri, rf := p.InnerRound, p.FaceRound
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("corner block frame", err)
	}
	b, sk, err := prismFrom(ctx, doc, f, 0, 0, s, s, [4]float64{0, 0, ri, 0}, s)
	if err != nil {
		return nil, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	top := edgeSet(
		lineAt(r3.NewVec(s, 0, s), dirY),
		arcAt(r3.NewVec(s, s-ri, s)),
		lineAt(r3.NewVec(0, s, s), dirX),
	)
	if b, err = filletBody(ctx, "corner block inner round", b, top, ri); err != nil {
		return nil, nil, err
	}
	o := r3.Vec{}
	loops := edgeSet(
		// face y = 0
		lineAt(o, dirX), lineAt(r3.NewVec(s, 0, 0), dirZ), arcAt(r3.NewVec(s, 0, s-ri)), lineAt(r3.NewVec(0, 0, s), dirX),
		lineAt(o, dirZ),
		// face z = 0
		lineAt(r3.NewVec(s, 0, 0), dirY), arcAt(r3.NewVec(s, s-ri, 0)), lineAt(r3.NewVec(0, s, 0), dirX), lineAt(o, dirY),
		// face x = 0
		lineAt(r3.NewVec(0, s, 0), dirZ), arcAt(r3.NewVec(0, s, s-ri)), lineAt(r3.NewVec(0, 0, s), dirY),
	)
	if b, err = filletBody(ctx, "corner block face round", b, loops, rf); err != nil {
		return nil, nil, err
	}
	if b, err = translateBody(ctx, "corner block placement", b, r3.NewVec(-HalfSize, -HalfSize, -HalfSize)); err != nil {
		return nil, nil, err
	}
	return b, sketches, nil
}

// edgeBlock builds the raw edge block along X at y, z < 0.
func edgeBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const (
		e = EdgeHalfLength
		h = 18.75
	)
	ri, rf := p.InnerRound, p.FaceRound
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("edge block frame", err)
	}
	b, sk, err := prismFrom(ctx, doc, f, -e, 0, e, h, [4]float64{0, 0, ri, ri}, h)
	if err != nil {
		return nil, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	top := edgeSet(
		lineAt(r3.NewVec(e, 0, h), dirY),
		arcAt(r3.NewVec(e, h-ri, h)),
		lineAt(r3.NewVec(-e+ri, h, h), dirX),
		arcAt(r3.NewVec(-e, h-ri, h)),
		lineAt(r3.NewVec(-e, 0, h), dirY),
	)
	if b, err = filletBody(ctx, "edge block inner round", b, top, ri); err != nil {
		return nil, nil, err
	}
	loops := edgeSet(
		// face y = 0
		lineAt(r3.NewVec(-e, 0, 0), dirX), lineAt(r3.NewVec(e, 0, 0), dirZ), arcAt(r3.NewVec(e, 0, h-ri)),
		lineAt(r3.NewVec(-e+ri, 0, h), dirX), arcAt(r3.NewVec(-e, 0, h-ri)), lineAt(r3.NewVec(-e, 0, 0), dirZ),
		// face z = 0
		lineAt(r3.NewVec(e, 0, 0), dirY), arcAt(r3.NewVec(e, h-ri, 0)), lineAt(r3.NewVec(-e+ri, h, 0), dirX),
		arcAt(r3.NewVec(-e, h-ri, 0)), lineAt(r3.NewVec(-e, 0, 0), dirY),
	)
	if b, err = filletBody(ctx, "edge block face round", b, loops, rf); err != nil {
		return nil, nil, err
	}
	if b, err = translateBody(ctx, "edge block placement", b, r3.NewVec(0, -HalfSize, -HalfSize)); err != nil {
		return nil, nil, err
	}
	return b, sketches, nil
}

// centerBlock builds the raw center block on -Z.
func centerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	const (
		e = EdgeHalfLength
		h = 18.75
	)
	rc, rf := p.CenterInnerRound, p.FaceRound
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("center block frame", err)
	}
	b0, sk, err := prismFrom(ctx, doc, f, -e, -e, e, e, [4]float64{rc, rc, rc, rc}, h)
	if err != nil {
		return nil, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	b, err := filletBody(ctx, "center block face round", b0, decad.Edges(decad.OuterLoopOf(decad.CapStart(b0))), rf)
	if err != nil {
		return nil, nil, err
	}
	if b, err = translateBody(ctx, "center block placement", b, r3.NewVec(0, 0, -HalfSize)); err != nil {
		return nil, nil, err
	}
	return b, sketches, nil
}
