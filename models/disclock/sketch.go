package disclock

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// vertex starts one edge of a closed outline. The edge runs to the next vertex as a line, or as a counter-clockwise
// arc about (cx, cy) when arc is set.
type vertex struct {
	x, y    float64
	arc, cw bool
	cx, cy  float64
	round   float64 // radius of the fillet that rounds this corner in roundedOutline; zero keeps it sharp
}

// rounded returns v with its corner rounded to radius r.
func rounded(v vertex, r float64) vertex {
	v.round = r
	return v
}

func pt(x, y float64) vertex { return vertex{x: x, y: y} }

func arcFrom(x, y, cx, cy float64) vertex { return vertex{x: x, y: y, arc: true, cx: cx, cy: cy} }

// cwArcFrom starts a clockwise arc about (cx, cy).
func cwArcFrom(x, y, cx, cy float64) vertex {
	return vertex{x: x, y: y, arc: true, cw: true, cx: cx, cy: cy}
}

// polar returns the sketch coordinates at radius r and angle a degrees.
func polar(r, a float64) (float64, float64) {
	s, c := math.Sincos(a * math.Pi / 180)
	return r * c, r * s
}

// outline draws a closed loop of lines and arcs. Each line vertex is dimensioned from the origin. An arc's end keeps
// one coordinate free for the arc's radius relation, so the loop is fully constrained without fixing every point.
func outline(s *sketch.Sketch, vs []vertex) {
	drawOutline(s, vs)
}

// roundedOutline draws the loop as outline does, then rounds each corner whose vertex has a radius with a tangent
// fillet. A fillet removes the corner and its dimensions, so a construction point with the corner's own dimensions
// takes its place, and each leg is held to it: a line passes through it; an arc keeps its radius, by a radius
// dimension when the arc starts there and by the point's distance from its centre when it ends there.
func roundedOutline(s *sketch.Sketch, vs []vertex) error {
	points, curves := drawOutline(s, vs)
	n := len(vs)
	for i, v := range vs {
		if v.round == 0 {
			continue
		}
		prev, next := curves[(i+n-1)%n], curves[i]
		pa, prevArc := prev.(*sketch.Arc)
		na, nextArc := next.(*sketch.Arc)
		radius := 0.0
		if nextArc {
			radius = math.Hypot(na.Start.X()-na.Center.X(), na.Start.Y()-na.Center.Y())
		}
		if err := fillet(s, prev, next, points[i], v.round); err != nil {
			return fmt.Errorf("round corner at (%.2f, %.2f): %w", v.x, v.y, err)
		}
		var corner *sketch.Point
		if prevArc {
			corner = arcEnd(s, v.x, v.y, vs[(i+n-1)%n].cx, vs[(i+n-1)%n].cy)
			s.AddConstraint(sketch.NewDistance(pa.Center, corner, math.Hypot(v.x-pa.Center.X(), v.y-pa.Center.Y())))
		} else {
			corner = sketchcheck.DimensionPoint(s, v.x, v.y)
			s.AddConstraint(sketch.NewPointOnLine(corner, prev.(*sketch.Line)))
		}
		if nextArc {
			s.AddConstraint(sketch.NewRadius(na, radius))
		} else {
			s.AddConstraint(sketch.NewPointOnLine(corner, next.(*sketch.Line)))
		}
	}
	return nil
}

func fillet(s *sketch.Sketch, a, b any, corner *sketch.Point, r float64) error {
	var err error
	switch a := a.(type) {
	case *sketch.Line:
		switch b := b.(type) {
		case *sketch.Line:
			_, err = sketch.CreateFillet(s, a, b, corner, r)
		case *sketch.Arc:
			_, err = sketch.CreateFillet(s, a, b, corner, r)
		}
	case *sketch.Arc:
		switch b := b.(type) {
		case *sketch.Line:
			_, err = sketch.CreateFillet(s, a, b, corner, r)
		case *sketch.Arc:
			_, err = sketch.CreateFillet(s, a, b, corner, r)
		}
	}
	return err
}

// drawOutline draws the loop of outline and returns its corner points and, for each vertex, the curve it starts.
func drawOutline(s *sketch.Sketch, vs []vertex) ([]*sketch.Point, []any) {
	n := len(vs)
	points := make([]*sketch.Point, n)
	curves := make([]any, n)
	for i, v := range vs {
		prev := vs[(i+n-1)%n]
		if prev.arc {
			points[i] = arcEnd(s, v.x, v.y, prev.cx, prev.cy)
			continue
		}
		points[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
	}
	for i, v := range vs {
		next := points[(i+1)%n]
		if !v.arc {
			curves[i] = s.CreateLine(points[i], next)
			continue
		}
		center := s.Origin()
		if v.cx != 0 || v.cy != 0 {
			center = sketchcheck.DimensionPoint(s, v.cx, v.cy)
		}
		if v.cw {
			curves[i] = s.CreateArc(center, next, points[i])
			continue
		}
		curves[i] = s.CreateArc(center, points[i], next)
	}
	return points, curves
}

// arcEnd places an arc's end point and dimensions only its coordinate across the radius, leaving the radial one to
// the arc's equal-radius relation about (cx, cy).
func arcEnd(s *sketch.Sketch, x, y, cx, cy float64) *sketch.Point {
	p := s.CreatePoint(x, y)
	if math.Abs(x-cx) >= math.Abs(y-cy) {
		s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), p, y))
	} else {
		s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), p, x))
	}
	return p
}

// polygon draws a closed loop of lines through the given (x, y) pairs.
func polygon(s *sketch.Sketch, xy ...[2]float64) {
	vs := make([]vertex, len(xy))
	for i, p := range xy {
		vs[i] = pt(p[0], p[1])
	}
	outline(s, vs)
}

// roundedSector draws sectorLoop's region with its two outer corners rounded to radius r.
func roundedSector(s *sketch.Sketch, inner, outer, from, to, r float64) error {
	ax, ay := polar(inner, from)
	bx, by := polar(outer, from)
	cx, cy := polar(outer, to)
	dx, dy := polar(inner, to)
	return roundedOutline(s, []vertex{pt(ax, ay), rounded(arcFrom(bx, by, 0, 0), r), rounded(pt(cx, cy), r),
		arcFrom(dx, dy, 0, 0)})
}

// sectorLoop draws the region inside radius outer between the rays at from and to degrees, joined to a relief
// circle of radius inner about the origin. inner must be smaller than outer, and to-from under 360.
func sectorLoop(s *sketch.Sketch, inner, outer, from, to float64) {
	ax, ay := polar(inner, from)
	bx, by := polar(outer, from)
	cx, cy := polar(outer, to)
	dx, dy := polar(inner, to)
	outline(s, []vertex{pt(ax, ay), arcFrom(bx, by, 0, 0), pt(cx, cy), arcFrom(dx, dy, 0, 0)})
}

// annularLoop draws the region between radii inner and outer and between the rays at from and to degrees.
func annularLoop(s *sketch.Sketch, inner, outer, from, to float64) {
	ax, ay := polar(inner, from)
	bx, by := polar(outer, from)
	cx, cy := polar(outer, to)
	dx, dy := polar(inner, to)
	outline(s, []vertex{pt(ax, ay), arcFrom(bx, by, 0, 0), pt(cx, cy), cwArcFrom(dx, dy, 0, 0)})
}

// radialBox draws the rectangle from radius r0 to r1 and t across, in the frame whose U axis points along the radius.
func radialBox(s *sketch.Sketch, r0, r1, width float64) {
	h := width / 2
	polygon(s, [2]float64{r0, -h}, [2]float64{r1, -h}, [2]float64{r1, h}, [2]float64{r0, h})
}

func direction(angle float64) r3.Vec {
	sine, cosine := math.Sincos(angle * math.Pi / 180)
	return r3.Vec{X: cosine, Y: sine}
}

// sketchAt returns a sketch on the plane normal to +Z through origin, with its U axis at angle degrees from +X.
func sketchAt(origin r3.Vec, angle float64) (*sketch.Sketch, error) {
	u := direction(angle)
	return sketchOn(origin, u, r3.Vec{X: -u.Y, Y: u.X})
}

// meridianAt returns a sketch on the half plane through the Z axis at angle degrees: U radial, V along +Z.
func meridianAt(angle float64) (*sketch.Sketch, error) {
	return sketchOn(r3.Vec{}, direction(angle), r3.Vec{Z: 1})
}

func sketchOn(origin, u, v r3.Vec) (*sketch.Sketch, error) {
	frame, err := r3.NewFrame(origin, u, v)
	if err != nil {
		return nil, err
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	return world.CreateSketch(plane)
}

func circle(s *sketch.Sketch, center *sketch.Point, radius float64) {
	s.AddConstraint(sketch.NewRadius(s.CreateCircle(center, radius), radius))
}

func holeAt(s *sketch.Sketch, x, y, radius float64) {
	circle(s, sketchcheck.DimensionPoint(s, x, y), radius)
}

// verifiedProfile solves s, requires full constraint and returns its one valid profile with the given hole count.
func verifiedProfile(ctx context.Context, s *sketch.Sketch, holes int) (*sketch.Profile, error) {
	if _, err := s.Solve(ctx); err != nil {
		return nil, err
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, err
	}
	var profile *sketch.Profile
	for _, candidate := range s.Profiles() {
		if !candidate.Valid || len(candidate.Holes) != holes {
			continue
		}
		if profile != nil {
			return nil, fmt.Errorf("several profiles with %d holes", holes)
		}
		profile = candidate
	}
	if profile == nil {
		return nil, fmt.Errorf("no valid profile with %d holes", holes)
	}
	return profile, nil
}

func distance(length float64) decad.Distance {
	return decad.Distance{D: units.Millimeters(length), Dir: decad.Along}
}

// builder carries the context and document through one Build.
type builder struct {
	ctx context.Context
	doc *decad.Document
}

func (b *builder) extrude(s *sketch.Sketch, holes int, length float64) (*decad.Body, error) {
	profile, err := verifiedProfile(b.ctx, s, holes)
	if err != nil {
		return nil, err
	}
	return decad.Extrude(b.doc, s, profile, distance(length)).Do(b.ctx)
}

func (b *builder) cut(body *decad.Body, s *sketch.Sketch, holes int, length float64) (*decad.Body, error) {
	profile, err := verifiedProfile(b.ctx, s, holes)
	if err != nil {
		return nil, err
	}
	return decad.CutExtrude(body, s, []*sketch.Profile{profile}, distance(length)).Do(b.ctx)
}

// revolveZ spins the one profile of s about the Z axis through span degrees, counter-clockwise from s's half plane.
func (b *builder) revolveZ(s *sketch.Sketch, span float64) (*decad.Body, error) {
	profile, err := verifiedProfile(b.ctx, s, 0)
	if err != nil {
		return nil, err
	}
	axis := decad.ConstructionAxis{Dir: r3.Vec{Z: 1}}
	return decad.Revolve(b.doc, s, profile, axis,
		decad.AngleExtent{A: units.Degrees(span), Dir: decad.Along}).Do(b.ctx)
}

// cylinder extrudes a circle of radius r about (x, y) from z0 to z1.
func (b *builder) cylinder(x, y, r, z0, z1 float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z0}, 0)
	if err != nil {
		return nil, err
	}
	holeAt(s, x, y, r)
	return b.extrude(s, 0, z1-z0)
}

// cutCylinder removes a circle of radius r about (x, y) from z0 to z1.
func (b *builder) cutCylinder(body *decad.Body, x, y, r, z0, z1 float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z0}, 0)
	if err != nil {
		return nil, err
	}
	holeAt(s, x, y, r)
	return b.cut(body, s, 0, z1-z0)
}

// cutRadialBox removes the radial rectangle r0..r1 by width at angle degrees from z0 to z1.
// cutRadialBox cuts radialBox from z0 to z1, its inner corners rounded to inner and its outer ones to outer.
func (b *builder) cutRadialBox(body *decad.Body, angle, r0, r1, width, z0, z1, inner, outer float64) (*decad.Body,
	error) {
	s, err := sketchAt(r3.Vec{Z: z0}, angle)
	if err != nil {
		return nil, err
	}
	h := width / 2
	if err := roundedOutline(s, []vertex{rounded(pt(r0, -h), inner), rounded(pt(r1, -h), outer),
		rounded(pt(r1, h), outer), rounded(pt(r0, h), inner)}); err != nil {
		return nil, err
	}
	return b.cut(body, s, 0, z1-z0)
}

// finish chamfers by edgefinish.MinChamfer the kept loops of body's large planar faces that face along ±normal at
// the offsets: Surface edge finishing's 0.5 mm chamfer.
func (b *builder) finish(body *decad.Body, normal r3.Vec, offsets []float64, keep edgefinish.LoopFilter) (*decad.Body,
	error) {
	out, _, err := edgefinish.Chamfer(b.ctx, body, normal, offsets, keep, edgefinish.MinChamfer)
	return out, err
}

// union joins bodies two at a time, in order.
func (b *builder) union(bodies ...*decad.Body) (*decad.Body, error) {
	joined := bodies[0]
	for _, next := range bodies[1:] {
		var err error
		if joined, err = decad.Union(joined, next).Do(b.ctx); err != nil {
			return nil, err
		}
	}
	return joined, nil
}

func (b *builder) addBody(container, name string, body *decad.Body) (Part, error) {
	c, err := b.doc.Root().ChildNamed(container)
	if err != nil {
		return Part{}, err
	}
	if err := c.AddBody(body); err != nil {
		return Part{}, err
	}
	return Part{Name: name, Container: container, Body: body}, nil
}
