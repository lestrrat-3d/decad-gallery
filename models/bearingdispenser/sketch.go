package bearingdispenser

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
// coordinate free for the arc's equal-radius relation, so the outline is fully constrained.
func draw(s *sketch.Sketch, edges []edge) {
	n := len(edges)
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
		if !e.arc {
			s.CreateLine(points[i], next)
			continue
		}
		center := sketchcheck.DimensionPoint(s, e.c.x, e.c.y)
		if e.cw {
			s.CreateArc(center, next, points[i])
			continue
		}
		s.CreateArc(center, points[i], next)
	}
}

// builder carries the context and document through one Build.
type builder struct {
	ctx      context.Context
	doc      *decad.Document
	sketches []*sketch.Sketch
}

// extrude draws the outline on the plane through origin spanned by u and v, and extrudes it length along u x v.
func (b *builder) extrude(origin, u, v r3.Vec, edges []edge, length float64) (*decad.Body, error) {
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
	draw(s, edges)
	if _, err := s.Solve(b.ctx); err != nil {
		return nil, fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(b.ctx, s); err != nil {
		return nil, fmt.Errorf("verify sketch: %w", err)
	}
	b.sketches = append(b.sketches, s)
	var profile *sketch.Profile
	for _, c := range s.Profiles() {
		if !c.Valid {
			continue
		}
		if profile != nil {
			return nil, fmt.Errorf("sketch has several profiles")
		}
		profile = c
	}
	if profile == nil {
		return nil, fmt.Errorf("sketch has no valid profile")
	}
	return decad.Extrude(b.doc, s, profile, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(b.ctx)
}

// prism extrudes the outline, drawn in world X and Y, from z0 to z1.
func (b *builder) prism(z0, z1 float64, edges []edge) (*decad.Body, error) {
	return b.extrude(r3.Vec{Z: z0}, r3.Vec{X: 1}, r3.Vec{Y: 1}, edges, z1-z0)
}

// tool is a prism to cut from a part; what names it in an error.
type tool struct {
	what   string
	z0, z1 float64
	edges  []edge
}

// cutPrisms cuts each tool from body in turn.
func (b *builder) cutPrisms(body *decad.Body, tools ...tool) (*decad.Body, error) {
	for _, t := range tools {
		cutter, err := b.prism(t.z0, t.z1, t.edges)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.what, err)
		}
		if body, err = decad.Cut(body, cutter).Do(b.ctx); err != nil {
			return nil, fmt.Errorf("cut %s: %w", t.what, err)
		}
	}
	return body, nil
}
