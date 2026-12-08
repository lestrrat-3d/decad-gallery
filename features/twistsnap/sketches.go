package twistsnap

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

// builder carries the state shared by the construction steps.
type builder struct {
	ctx      context.Context //nolint:containedctx // scoped to one Apply call
	doc      *decad.Document
	f        r3.Frame
	p        Params
	sketches []*sketch.Sketch
}

// radial returns e(a) for a in degrees.
func (b *builder) radial(a float64) r3.Vec {
	s, c := math.Sincos(a * math.Pi / 180)
	return b.f.U().Scale(c).Add(b.f.V().Scale(s))
}

// tangential returns t(a) = N x e(a).
func (b *builder) tangential(a float64) r3.Vec { return b.f.N().Cross(b.radial(a)) }

// atN returns the point on the axis at N = n.
func (b *builder) atN(n float64) r3.Vec { return b.f.Origin().Add(b.f.N().Scale(n)) }

// planeSketch makes a sketch on the plane with the given origin and axes.
func (b *builder) planeSketch(origin, u, v r3.Vec) (*sketch.Sketch, error) {
	fr, err := r3.NewFrame(origin, u, v)
	if err != nil {
		return nil, fmt.Errorf("sketch frame: %w", err)
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(fr)
	if err != nil {
		return nil, fmt.Errorf("sketch plane: %w", err)
	}
	sk, err := w.CreateSketch(plane)
	if err != nil {
		return nil, fmt.Errorf("create sketch: %w", err)
	}
	b.sketches = append(b.sketches, sk)
	return sk, nil
}

// halfSketch makes a half-section sketch: x is r from the axis, y is N.
func (b *builder) halfSketch() (*sketch.Sketch, error) {
	return b.planeSketch(b.f.Origin(), b.f.U(), b.f.N())
}

// finish solves the sketch, requires it fully constrained and returns its one plain profile.
func (b *builder) finish(sk *sketch.Sketch) (*sketch.Profile, error) {
	if _, err := sk.Solve(b.ctx); err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(b.ctx, sk); err != nil {
		return nil, fmt.Errorf("verify: %w", err)
	}
	var found []*sketch.Profile
	for _, pr := range sk.Profiles() {
		if pr.Valid && len(pr.Holes) == 0 {
			found = append(found, pr)
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("expected one valid profile without holes, found %d", len(found))
	}
	return found[0], nil
}

func (b *builder) extrude(sk *sketch.Sketch, pr *sketch.Profile, length float64) (*decad.Body, error) {
	body, err := decad.Extrude(b.doc, sk, pr, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return body, nil
}

func (b *builder) revolve(sk *sketch.Sketch, pr *sketch.Profile) (*decad.Body, error) {
	axis := decad.ConstructionAxis{Origin: b.f.Origin(), Dir: b.f.N()}
	body, err := decad.Revolve(b.doc, sk, pr, axis, decad.FullRevolution{}).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("revolve: %w", err)
	}
	return body, nil
}

// adopt moves second into the container of first.
func (b *builder) adopt(first, second *decad.Body) error {
	c, err := b.doc.ContainerOf(first)
	if err != nil {
		return fmt.Errorf("container: %w", err)
	}
	if err := c.AddBody(second); err != nil {
		return fmt.Errorf("add body: %w", err)
	}
	return nil
}

func (b *builder) cut(target, tool *decad.Body) (*decad.Body, error) {
	if err := b.adopt(target, tool); err != nil {
		return nil, err
	}
	out, err := decad.Cut(target, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut: %w", err)
	}
	return out, nil
}

func (b *builder) union(first, second *decad.Body) (*decad.Body, error) {
	if err := b.adopt(first, second); err != nil {
		return nil, err
	}
	out, err := decad.Union(first, second).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("union: %w", err)
	}
	return out, nil
}

func (b *builder) intersect(first, second *decad.Body) (*decad.Body, error) {
	if err := b.adopt(first, second); err != nil {
		return nil, err
	}
	out, err := decad.Intersect(first, second).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("intersect: %w", err)
	}
	return out, nil
}

// outlinePoints creates the points of a closed polyline at their exact positions.
func polyLines(sk *sketch.Sketch, pts ...*sketch.Point) []*sketch.Line {
	lines := make([]*sketch.Line, len(pts))
	for i := range pts {
		lines[i] = sk.CreateLine(pts[i], pts[(i+1)%len(pts)])
	}
	return lines
}

// halfSection builds a five-point half-section sketch whose constraints follow the shared pattern
// of the chamber and the lug cone: points (0,y0), (x1,y0), (x1,y2), (x3,y3), (0,y3).
func (b *builder) halfSection(y0, x1, y2, x3, y3 float64) (*sketch.Sketch, *sketch.Profile, error) {
	sk, err := b.halfSketch()
	if err != nil {
		return nil, nil, err
	}
	o := sk.Origin()
	p0 := sk.CreatePoint(0, y0)
	p1 := sk.CreatePoint(x1, y0)
	p2 := sk.CreatePoint(x1, y2)
	p3 := sk.CreatePoint(x3, y3)
	p4 := sk.CreatePoint(0, y3)
	l := polyLines(sk, p0, p1, p2, p3, p4)
	sk.AddConstraint(
		sketch.NewVerticalPoints(o, p0),
		sketch.NewVerticalDistance(p0, o, -y0),
		sketch.NewHorizontal(l[0]),
		sketch.NewHorizontalDistance(o, p1, x1),
		sketch.NewVertical(l[1]),
		sketch.NewVerticalDistance(p2, o, -y2),
		sketch.NewHorizontalDistance(o, p3, x3),
		sketch.NewVerticalDistance(p3, o, -y3),
		sketch.NewHorizontal(l[3]),
		sketch.NewVertical(l[4]),
	)
	pr, err := b.finish(sk)
	if err != nil {
		return nil, nil, err
	}
	return sk, pr, nil
}

// triangleSketch builds the bump or hollow triangle on the plane at radius r0 along e(a),
// with u = t(a) and v = N, from corners c (see Params.BumpOutline) and the base N value.
func (b *builder) triangleSketch(a, r0 float64, c [3][2]float64, baseN float64) (*sketch.Sketch, *sketch.Profile, error) {
	origin := b.f.Origin().Add(b.radial(a).Scale(r0))
	sk, err := b.planeSketch(origin, b.tangential(a), b.f.N())
	if err != nil {
		return nil, nil, err
	}
	o := sk.Origin()
	p1 := sk.CreatePoint(c[0][0], c[0][1])
	p2 := sk.CreatePoint(c[1][0], c[1][1])
	p3 := sk.CreatePoint(c[2][0], c[2][1])
	l12 := sk.CreateLine(p1, p2)
	l23 := sk.CreateLine(p2, p3)
	l13 := sk.CreateLine(p1, p3)
	sk.AddConstraint(
		sketch.NewHorizontal(l12),
		sketch.NewVerticalDistance(p1, o, -baseN),
		sketch.NewHorizontalDistance(o, p3, c[2][0]),
		sketch.NewVerticalDistance(p3, o, -c[2][1]),
		sketch.NewAngle(l12, l13, 45),
	)
	if b.p.EndFlank >= 90 {
		sk.AddConstraint(sketch.NewVertical(l23))
	} else {
		sk.AddConstraint(sketch.NewAngle(l12, l23, 180-b.p.EndFlank))
	}
	pr, err := b.finish(sk)
	if err != nil {
		return nil, nil, err
	}
	return sk, pr, nil
}

// reliefGeometry holds the lug root relief points in the slot frame (e, t).
type reliefGeometry struct {
	wallE   float64 // W.e, the wall point's e coordinate (RootAlong)
	iE, iT  float64 // I = (iE, iT) for the entry-side relief (t < 0)
	length  float64 // |I - W|
	radiusI float64 // |I|
}

// relief computes W, I, the relief length and |I| from the formulas of the instructions.
func relief() reliefGeometry {
	cE, cT := RootAlong, -(LugHalfWidth + LugRootRadius)
	k := BoreRadius / RootCentre
	bE, bT := cE*k, cT*k
	wE, wT := RootAlong, -SlotHalfWidth
	d := math.Hypot(bE-wE, bT-wT)
	iE := bE + 3*(bE-wE)/d
	iT := bT + 3*(bT-wT)/d
	return reliefGeometry{
		wallE:   wE,
		iE:      iE,
		iT:      iT,
		length:  math.Hypot(iE-wE, iT-wT),
		radiusI: math.Hypot(iE, iT),
	}
}
