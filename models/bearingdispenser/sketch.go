package bearingdispenser

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// point is a position in a sketch.
type point struct{ x, y float64 }

// edge starts at a point and runs to the next edge's point, as a line or as an arc about c.
type edge struct {
	at      point
	arc, cw bool
	c       point
}

func line(x, y float64) edge { return edge{at: point{x, y}} }

// arc starts an arc of radius r about (cx, cy) at angle from, in degrees.
func arc(cx, cy, r, from float64, cw bool) edge {
	s, c := math.Sincos(from * math.Pi / 180)
	return edge{at: point{cx + r*c, cy + r*s}, arc: true, cw: cw, c: point{cx, cy}}
}

// corner is a polygon corner, rounded to radius r when r is above zero.
type corner struct{ x, y, r float64 }

// rounded returns the closed outline of the polygon, each corner with a radius replaced by a tangent arc.
func rounded(corners ...corner) []edge {
	var out []edge
	n := len(corners)
	for i, q := range corners {
		if q.r == 0 {
			out = append(out, line(q.x, q.y))
			continue
		}
		out = append(out, roundCorner(corners[(i+n-1)%n], q, corners[(i+1)%n])...)
	}
	return out
}

// roundCorner replaces corner q between p and next with a tangent arc of radius q.r and the start of the next side.
func roundCorner(p, q, next corner) []edge {
	ux, uy := unit(p.x-q.x, p.y-q.y)
	vx, vy := unit(next.x-q.x, next.y-q.y)
	half := math.Acos(ux*vx+uy*vy) / 2
	along, away := q.r/math.Tan(half), q.r/math.Sin(half)
	bx, by := unit(ux+vx, uy+vy)
	// Going from the first tangent point to the second, the arc turns the way the outline does.
	cw := (q.x-p.x)*(next.y-q.y)-(q.y-p.y)*(next.x-q.x) < 0
	return []edge{{at: point{q.x + along*ux, q.y + along*uy}, arc: true, cw: cw,
		c: point{q.x + away*bx, q.y + away*by}}, line(q.x+along*vx, q.y+along*vy)}
}

func unit(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	return x / l, y / l
}

func polygon(xy ...point) []edge {
	out := make([]edge, len(xy))
	for i, p := range xy {
		out[i] = edge{at: p}
	}
	return out
}

// draw adds the closed outline to s. A point that starts after a line is dimensioned both ways. An arc's end keeps one
// coordinate free for the arc's equal-radius relation, so the outline is fully constrained. It returns the first edge's
// entity.
func draw(s *sketch.Sketch, edges []edge) sketch.Entity {
	n := len(edges)
	if n == 1 {
		center := sketchcheck.DimensionPoint(s, edges[0].c.x, edges[0].c.y)
		r := edges[0].at.x - edges[0].c.x
		round := s.CreateCircle(center, r)
		s.AddConstraint(sketch.NewRadius(round, r))
		return round
	}
	var first sketch.Entity
	points := make([]*sketch.Point, n)
	for i, e := range edges {
		prev := edges[(i+n-1)%n]
		if !prev.arc {
			points[i] = sketchcheck.DimensionPoint(s, e.at.x, e.at.y)
			continue
		}
		points[i] = s.CreatePoint(e.at.x, e.at.y)
		if math.Abs(e.at.x-prev.c.x) >= math.Abs(e.at.y-prev.c.y) {
			s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), points[i], e.at.y))
		} else {
			s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), points[i], e.at.x))
		}
	}
	for i, e := range edges {
		next := points[(i+1)%n]
		var made sketch.Entity
		if !e.arc {
			made = s.CreateLine(points[i], next)
		} else {
			center := sketchcheck.DimensionPoint(s, e.c.x, e.c.y)
			if e.cw {
				made = s.CreateArc(center, next, points[i])
			} else {
				made = s.CreateArc(center, points[i], next)
			}
		}
		if i == 0 {
			first = made
		}
	}
	return first
}

// circle is the closed outline of a full circle about (x, y).
func circle(x, y, r float64) []edge { return []edge{arc(x, y, r, 0, false)} }

// both returns the outline of each of the two sides, drawn at the two X positions.
func both(xs [2]float64, outline func(x float64) []edge) [][]edge {
	return [][]edge{outline(xs[0]), outline(xs[1])}
}

// builder carries the context and document through one Build.
type builder struct {
	ctx      context.Context
	doc      *decad.Document
	sketches []*sketch.Sketch
}

// drawing is a verified sketch and the profile of each outline drawn in it, in the order drawn.
type drawing struct {
	sketch   *sketch.Sketch
	profiles []*sketch.Profile
}

// draw draws the outlines, which must lie apart, in one sketch on the plane through origin spanned by u and v.
func (b *builder) draw(origin, u, v r3.Vec, outlines ...[]edge) (*drawing, error) {
	frame, err := r3.NewFrame(origin, u, v)
	if err != nil {
		return nil, err
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	first := make([]sketch.Entity, len(outlines))
	for i, edges := range outlines {
		first[i] = draw(s, edges)
	}
	if _, err := s.Solve(b.ctx); err != nil {
		return nil, fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(b.ctx, s); err != nil {
		return nil, fmt.Errorf("verify sketch: %w", err)
	}
	b.sketches = append(b.sketches, s)
	found := s.Profiles()
	if len(found) != len(outlines) {
		return nil, fmt.Errorf("sketch has %d profiles, want %d", len(found), len(outlines))
	}
	out := &drawing{sketch: s}
	for i, entity := range first {
		for _, p := range found {
			if p.Valid && len(p.Holes) == 0 && slices.Contains(p.Entities, entity) {
				out.profiles = append(out.profiles, p)
			}
		}
		if len(out.profiles) != i+1 {
			return nil, fmt.Errorf("outline %d has no valid profile of its own", i+1)
		}
	}
	return out, nil
}

// flat draws the outlines in world X and Y at Z 0, the floor's top.
func (b *builder) flat(outlines ...[]edge) (*drawing, error) {
	return b.draw(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1}, outlines...)
}

// pick returns the drawing with only the profiles from index from up to, not including, index to.
func (d *drawing) pick(from, to int) *drawing {
	return &drawing{sketch: d.sketch, profiles: slices.Clone(d.profiles[from:to])}
}

// span is an extent that runs up along the sketch's normal and down against it. One of the two may be 0.
func span(up, down float64) decad.Extent {
	if down == 0 {
		return decad.Distance{D: units.Millimeters(up), Dir: decad.Along}
	}
	if up == 0 {
		return decad.Distance{D: units.Millimeters(down), Dir: decad.Against}
	}
	return decad.TwoSided{One: decad.DistanceSide{D: units.Millimeters(up)}, Two: decad.DistanceSide{D: units.Millimeters(down)}}
}

// extrude extrudes the drawing's only profile, from start above the sketch.
func (b *builder) extrude(d *drawing, start, up, down float64) (*decad.Body, error) {
	cmd := decad.Extrude(b.doc, d.sketch, d.profiles[0], span(up, down))
	if start != 0 {
		cmd = cmd.StartOffset(units.Millimeters(start))
	}
	return cmd.Do(b.ctx)
}

// cut is one cut of all a drawing's profiles at once, up and down from start above the sketch; what names it in an
// error.
type cut struct {
	what            string
	from            *drawing
	start, up, down float64
}

// cutAll makes each cut in turn, straight from its sketch.
func (b *builder) cutAll(body *decad.Body, cuts ...cut) (*decad.Body, error) {
	for _, c := range cuts {
		cmd := decad.CutExtrude(body, c.from.sketch, c.from.profiles, span(c.up, c.down))
		if c.start != 0 {
			cmd = cmd.StartOffset(units.Millimeters(c.start))
		}
		var err error
		if body, err = cmd.Do(b.ctx); err != nil {
			return nil, fmt.Errorf("cut %s: %w", c.what, err)
		}
	}
	return body, nil
}
