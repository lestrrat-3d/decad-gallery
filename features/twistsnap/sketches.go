package twistsnap

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// builder carries the state of one Apply call.
type builder struct {
	ctx      context.Context
	doc      *decad.Document
	f        r3.Frame
	p        Params
	sketches []*sketch.Sketch
}

// angleDirs returns the radial direction e(a) and the tangential direction t(a) = N x e(a) for an angle in degrees,
// with cos(a) and sin(a) from math.Sincos. The male lugs and hollows use it.
func (b *builder) angleDirs(a float64) (e, t r3.Vec) {
	s, c := math.Sincos(a * math.Pi / 180)
	return b.dirs(s, c)
}

// exactAngleDirs is angleDirs with exact cos(a) and sin(a) at 0, 90, 180 and 270 degrees. The female's slots, grooves
// and bumps use it, so a = 180 places each slot side wall exactly in its groove wall's plane.
func (b *builder) exactAngleDirs(a float64) (e, t r3.Vec) {
	var s, c float64
	switch a {
	case 0:
		s, c = 0, 1
	case 90:
		s, c = 1, 0
	case 180:
		s, c = 0, -1
	case 270:
		s, c = -1, 0
	default:
		s, c = math.Sincos(a * math.Pi / 180)
	}
	return b.dirs(s, c)
}

// dirs returns e = cos U + sin V and t = N x e.
func (b *builder) dirs(s, c float64) (e, t r3.Vec) {
	e = b.f.U().Scale(c).Add(b.f.V().Scale(s))
	return e, b.f.N().Cross(e)
}

// along returns the point O + N*n on the joint's axis.
func (b *builder) along(n float64) r3.Vec {
	return b.f.Origin().Add(b.f.N().Scale(n))
}

// planeSketch makes a fresh sketch on the plane with the given origin and axes, and records it.
func (b *builder) planeSketch(origin, u, v r3.Vec) (*sketch.Sketch, error) {
	return newPlaneSketch(&b.sketches, origin, u, v)
}

// newPlaneSketch makes a sketch on a plane and appends it to the record.
func newPlaneSketch(record *[]*sketch.Sketch, origin, u, v r3.Vec) (*sketch.Sketch, error) {
	fr, err := r3.NewFrame(origin, u, v)
	if err != nil {
		return nil, fmt.Errorf("plane frame: %w", err)
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(fr)
	if err != nil {
		return nil, fmt.Errorf("plane: %w", err)
	}
	sk, err := w.CreateSketch(plane)
	if err != nil {
		return nil, fmt.Errorf("sketch: %w", err)
	}
	*record = append(*record, sk)
	return sk, nil
}

// halfSection makes a sketch on the plane with origin O, u = U and v = N, so x is r and y is N.
func (b *builder) halfSection() (*sketch.Sketch, error) {
	return b.planeSketch(b.f.Origin(), b.f.U(), b.f.N())
}

// finish solves a sketch, requires it to be fully constrained and returns its one valid profile without holes.
func finish(ctx context.Context, sk *sketch.Sketch) (*sketch.Profile, error) {
	if _, err := sk.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return nil, fmt.Errorf("verify: %w", err)
	}
	var found []*sketch.Profile
	for _, pr := range sk.Profiles() {
		if pr.Valid && len(pr.Holes) == 0 {
			found = append(found, pr)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return nil, errors.New("no valid profile without holes")
	default:
		return nil, fmt.Errorf("%d valid profiles without holes, want 1", len(found))
	}
}

// extrude finishes the sketch and extrudes its profile along the plane's normal.
func (b *builder) extrude(sk *sketch.Sketch, length float64) (*decad.Body, error) {
	pr, err := finish(b.ctx, sk)
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(b.doc, sk, pr, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return body, nil
}

// revolve finishes the sketch and revolves its profile about the joint's axis.
func (b *builder) revolve(sk *sketch.Sketch) (*decad.Body, error) {
	pr, err := finish(b.ctx, sk)
	if err != nil {
		return nil, err
	}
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
		return fmt.Errorf("move operand: %w", err)
	}
	return nil
}

// cut subtracts tool from target.
func (b *builder) cut(target, tool *decad.Body) (*decad.Body, error) {
	if err := b.adopt(target, tool); err != nil {
		return nil, err
	}
	body, err := decad.Cut(target, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut: %w", err)
	}
	return body, nil
}

// union joins second to first.
func (b *builder) union(first, second *decad.Body) (*decad.Body, error) {
	if err := b.adopt(first, second); err != nil {
		return nil, err
	}
	body, err := decad.Union(first, second).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("union: %w", err)
	}
	return body, nil
}

// intersect returns the volume shared by first and second.
func (b *builder) intersect(first, second *decad.Body) (*decad.Body, error) {
	if err := b.adopt(first, second); err != nil {
		return nil, err
	}
	body, err := decad.Intersect(first, second).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("intersect: %w", err)
	}
	return body, nil
}

// coneSection draws the five-point half-section shared by the chamber and the lug cone and revolves it. Its points
// are (0, -bottom), (x1, -bottom), (x1, -side), (x3, -top) and (0, -top), where every y is given as a positive
// distance below the sketch origin.
func (b *builder) coneSection(bottom, x1, side, x3, top float64) (*decad.Body, error) {
	sk, err := b.halfSection()
	if err != nil {
		return nil, err
	}
	p0 := sk.CreatePoint(0, -bottom)
	p1 := sk.CreatePoint(x1, -bottom)
	p2 := sk.CreatePoint(x1, -side)
	p3 := sk.CreatePoint(x3, -top)
	p4 := sk.CreatePoint(0, -top)
	l01 := sk.CreateLine(p0, p1)
	l12 := sk.CreateLine(p1, p2)
	sk.CreateLine(p2, p3)
	l34 := sk.CreateLine(p3, p4)
	l40 := sk.CreateLine(p4, p0)
	o := sk.Origin()
	sk.AddConstraint(
		sketch.NewVerticalPoints(o, p0),
		sketch.NewVerticalDistance(p0, o, bottom),
		sketch.NewHorizontal(l01),
		sketch.NewHorizontalDistance(o, p1, x1),
		sketch.NewVertical(l12),
		sketch.NewVerticalDistance(p2, o, side),
		sketch.NewHorizontalDistance(o, p3, x3),
		sketch.NewVerticalDistance(p3, o, top),
		sketch.NewHorizontal(l34),
		sketch.NewVertical(l40),
	)
	return b.revolve(sk)
}

// flankAngle constrains a bump or hollow's end flank, line from base corner two up to the ridge.
func flankAngle(sk *sketch.Sketch, base, flank *sketch.Line, endFlank float64) {
	if endFlank == 90 {
		sk.AddConstraint(sketch.NewVertical(flank))
		return
	}
	sk.AddConstraint(sketch.NewAngle(base, flank, 180-endFlank))
}
