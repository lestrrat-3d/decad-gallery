package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// vertex is one corner of an outline; r > 0 rounds it.
type vertex struct{ x, y, r float64 }

func box(x0, y0, x1, y1 float64) []vertex {
	return []vertex{{x0, y0, 0}, {x1, y0, 0}, {x1, y1, 0}, {x0, y1, 0}}
}

// A step is one straight line, or one arc about (cr, cz), of a closed outline, starting at (r, z). An outline of one
// arc is a full circle.
type step struct {
	r, z   float64
	arc    bool
	cr, cz float64
	cw     bool // the arc runs clockwise from this point
}

func line(r, z float64) step { return step{r: r, z: z} }

func circle(x, y, r float64) []step { return []step{{r: x + r, z: y, arc: true, cr: x, cz: y}} }

// rounded is the outline with an arc for each corner that has a radius. Two neighbours whose rounds meet about one
// centre, as at the end of a slot, make one arc. The first and the last corner do not join that way.
func rounded(outline []vertex) []step {
	n := len(outline)
	var out []step
	for i, v := range outline {
		if v.r == 0 {
			out = append(out, line(v.x, v.y))
			continue
		}
		prev, next := outline[(i+n-1)%n], outline[(i+1)%n]
		ux, uy := unit(v.x-prev.x, v.y-prev.y)
		wx, wy := unit(next.x-v.x, next.y-v.y)
		turn := ux*wy - uy*wx
		side := math.Copysign(v.r, turn)
		cut := v.r * math.Tan(math.Abs(math.Atan2(turn, ux*wx+uy*wy))/2)
		arc := step{r: v.x - cut*ux, z: v.y - cut*uy, arc: true, cr: v.x - cut*ux - side*uy, cz: v.y - cut*uy + side*ux, cw: turn < 0}
		end := line(v.x+cut*wx, v.y+cut*wy)
		if m := len(out); m > 1 && out[m-2].arc && math.Hypot(out[m-2].cr-arc.cr, out[m-2].cz-arc.cz) < 1e-9 {
			out[m-1] = end // the arc before runs on to here
			continue
		}
		out = append(out, arc, end)
	}
	return out
}

func allRounded(outlines ...[]vertex) [][]step {
	var out [][]step
	for _, o := range outlines {
		out = append(out, rounded(o))
	}
	return out
}

// drawSteps adds the closed outline to s and returns its first line, arc or circle.
func drawSteps(s *sketch.Sketch, steps []step) sketch.Entity {
	n := len(steps)
	if n == 1 {
		r := steps[0].r - steps[0].cr
		round := s.CreateCircle(sketchcheck.DimensionPoint(s, steps[0].cr, steps[0].cz), r)
		s.AddConstraint(sketch.NewRadius(round, r))
		return round
	}
	pts := make([]*sketch.Point, n)
	for i, p := range steps {
		prev := steps[(i+n-1)%n]
		if !prev.arc {
			pts[i] = sketchcheck.DimensionPoint(s, p.r, p.z)
			continue
		}
		// The arc's radius fixes the coordinate of its end that lies along the radius; dimension the other one.
		pts[i] = s.CreatePoint(p.r, p.z)
		if math.Abs(p.r-prev.cr) >= math.Abs(p.z-prev.cz) {
			s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), pts[i], p.z))
		} else {
			s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), pts[i], p.r))
		}
	}
	var first sketch.Entity
	for i, p := range steps {
		a, b := pts[i], pts[(i+1)%n]
		var made sketch.Entity
		if !p.arc {
			made = s.CreateLine(a, b)
		} else if p.cw {
			made = s.CreateArc(sketchcheck.DimensionPoint(s, p.cr, p.cz), b, a)
		} else {
			made = s.CreateArc(sketchcheck.DimensionPoint(s, p.cr, p.cz), a, b)
		}
		if i == 0 {
			first = made
		}
	}
	return first
}

// drawing is a fully constrained sketch and the region inside each of its outlines.
type drawing struct {
	sketch   *sketch.Sketch
	profiles []*sketch.Profile
}

// draw draws outlines that lie apart, and the holes in them, in one sketch on the plane through origin spanned by u
// and v.
func draw(ctx context.Context, origin, u, v r3.Vec, outlines, holes [][]step) (*drawing, error) {
	frame, err := r3.NewFrame(origin, u, v)
	if err != nil {
		return nil, err
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	first := make([]sketch.Entity, len(outlines))
	for i, o := range outlines {
		first[i] = drawSteps(s, o)
	}
	for _, o := range holes {
		drawSteps(s, o)
	}
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify sketch: %w", err)
	}
	out := &drawing{sketch: s}
	cut := 0
	for _, entity := range first {
		for _, p := range s.Profiles() {
			if p.Valid && slices.Contains(p.Entities, entity) {
				out.profiles = append(out.profiles, p)
				cut += len(p.Holes)
			}
		}
	}
	if len(out.profiles) != len(outlines) || cut != len(holes) {
		return nil, errors.New("an outline has no valid region of its own")
	}
	return out, nil
}

// The planes through the origin that the parts are drawn on.
const (
	onTop   = iota // X and Y, extruded along Z
	onSide         // Y and Z, extruded along X
	onFront        // X and Z, extruded along Y
)

// shape is one sketch whose outlines are all extruded together, between two places along the third axis.
type shape struct {
	name     string
	on       int
	from, to float64
	outlines [][]step
	holes    [][]step
}

func (p shape) draw(ctx context.Context) (*drawing, error) {
	u, v := r3.Vec{X: 1}, r3.Vec{Y: 1}
	switch p.on {
	case onSide:
		u, v = r3.Vec{Y: 1}, r3.Vec{Z: 1}
	case onFront:
		v = r3.Vec{Z: 1}
	}
	d, err := draw(ctx, r3.Vec{}, u, v, p.outlines, p.holes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.name, err)
	}
	return d, nil
}

// start is where the extrusion begins along the sketch's normal. The one of onFront points to -Y.
func (p shape) start() float64 {
	if p.on == onFront {
		return -p.to
	}
	return p.from
}

func (p shape) depth() decad.Extent {
	return decad.Distance{D: units.Millimeters(p.to - p.from), Dir: decad.Along}
}

// bodies extrudes each outline into a body.
func (p shape) bodies(ctx context.Context, doc *decad.Document) ([]*decad.Body, error) {
	d, err := p.draw(ctx)
	if err != nil {
		return nil, err
	}
	var out []*decad.Body
	for _, profile := range d.profiles {
		cmd := decad.Extrude(doc, d.sketch, profile, p.depth())
		if p.start() != 0 {
			cmd = cmd.StartOffset(units.Millimeters(p.start()))
		}
		body, err := cmd.Do(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.name, err)
		}
		out = append(out, body)
	}
	return out, nil
}

// body extrudes the only outline.
func (p shape) body(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	bodies, err := p.bodies(ctx, doc)
	if err != nil {
		return nil, err
	}
	return bodies[0], nil
}

// feature is one change to a body.
type feature func(ctx context.Context, doc *decad.Document, body *decad.Body) (*decad.Body, error)

// apply makes each change in turn.
func apply(ctx context.Context, doc *decad.Document, body *decad.Body, features ...feature) (*decad.Body, error) {
	for _, f := range features {
		var err error
		if body, err = f(ctx, doc, body); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// join adds the shape's bodies.
func (p shape) join(ctx context.Context, doc *decad.Document, body *decad.Body) (*decad.Body, error) {
	added, err := p.bodies(ctx, doc)
	if err != nil {
		return nil, err
	}
	if body, err = decad.Union(slices.Concat([]*decad.Body{body}, added)...).Do(ctx); err != nil {
		return nil, fmt.Errorf("join %s: %w", p.name, err)
	}
	return body, nil
}

// cut removes the shape, straight from its sketch.
func (p shape) cut(ctx context.Context, _ *decad.Document, body *decad.Body) (*decad.Body, error) {
	d, err := p.draw(ctx)
	if err != nil {
		return nil, err
	}
	cmd := decad.CutExtrude(body, d.sketch, d.profiles, p.depth())
	if p.start() != 0 {
		cmd = cmd.StartOffset(units.Millimeters(p.start()))
	}
	if body, err = cmd.Do(ctx); err != nil {
		return nil, fmt.Errorf("cut %s: %w", p.name, err)
	}
	return body, nil
}

// turned is an outline of distances from an upright axis through (x, y) and heights, spun about that axis.
type turned struct {
	name    string
	x, y    float64
	outline []step
}

// draw draws the section on an origin plane where the axis lies in one.
func (p turned) draw(ctx context.Context) (*drawing, decad.Axis, error) {
	origin, u, along := r3.Vec{Y: p.y}, r3.Vec{X: 1}, p.x
	if p.x == 0 && p.y != 0 {
		origin, u, along = r3.Vec{}, r3.Vec{Y: 1}, p.y
	}
	outline := slices.Clone(p.outline)
	for i := range outline {
		outline[i].r += along
		outline[i].cr += along
	}
	d, err := draw(ctx, origin, u, r3.Vec{Z: 1}, [][]step{outline}, [][]step{})
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", p.name, err)
	}
	return d, decad.SketchLine{Start: decad.Point2{U: along}, End: decad.Point2{U: along, V: 1}}, nil
}

func (p turned) body(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	d, axis, err := p.draw(ctx)
	if err != nil {
		return nil, err
	}
	body, err := decad.Revolve(doc, d.sketch, d.profiles[0], axis, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.name, err)
	}
	return body, nil
}

func (p turned) join(ctx context.Context, doc *decad.Document, body *decad.Body) (*decad.Body, error) {
	added, err := p.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	if body, err = decad.Union(body, added).Do(ctx); err != nil {
		return nil, fmt.Errorf("join %s: %w", p.name, err)
	}
	return body, nil
}

func (p turned) cut(ctx context.Context, _ *decad.Document, body *decad.Body) (*decad.Body, error) {
	d, axis, err := p.draw(ctx)
	if err != nil {
		return nil, err
	}
	if body, err = decad.CutRevolve(body, d.sketch, d.profiles, axis, decad.FullRevolution{}).Do(ctx); err != nil {
		return nil, fmt.Errorf("cut %s: %w", p.name, err)
	}
	return body, nil
}

func unit(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	return x / l, y / l
}
