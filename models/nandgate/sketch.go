package nandgate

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

// vertex is one corner of a counter-clockwise outline; r > 0 rounds it.
type vertex struct{ x, y, r float64 }

func box(x0, y0, x1, y1 float64) []vertex {
	return []vertex{{x0, y0, 0}, {x1, y0, 0}, {x1, y1, 0}, {x0, y1, 0}}
}

// extrude draws a fully constrained sketch on the plane through origin spanned by X and v, and extrudes the profile
// with the given number of holes by depth.
func extrude(ctx context.Context, doc *decad.Document, origin, v r3.Vec, depth float64, holes int,
	draw func(*sketch.Sketch)) (*decad.Body, error) {
	frame, err := r3.NewFrame(origin, r3.Vec{X: 1}, v)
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
	draw(s)
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify sketch: %w", err)
	}
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == holes {
			return decad.Extrude(doc, s, p, decad.Distance{D: units.Millimeters(depth), Dir: decad.Along}).Do(ctx)
		}
	}
	return nil, errors.New("no valid profile")
}

// prism extrudes the first outline from z0 to z1, less the other outlines.
func prism(ctx context.Context, doc *decad.Document, z0, z1 float64, outlines ...[]vertex) (*decad.Body, error) {
	return extrude(ctx, doc, r3.Vec{Z: z0}, r3.Vec{Y: 1}, z1-z0, len(outlines)-1, func(s *sketch.Sketch) {
		for _, o := range outlines {
			drawOutline(s, o)
		}
	})
}

// sidePrism extrudes an X-Z outline to the given width, centred on y = 0.
func sidePrism(ctx context.Context, doc *decad.Document, outline []vertex, width float64) (*decad.Body, error) {
	return extrude(ctx, doc, r3.Vec{Y: width / 2}, r3.Vec{Z: 1}, width, 0, func(s *sketch.Sketch) {
		drawOutline(s, outline)
	})
}

func disc(ctx context.Context, doc *decad.Document, x, y, r, z0, z1 float64) (*decad.Body, error) {
	return extrude(ctx, doc, r3.Vec{Z: z0}, r3.Vec{Y: 1}, z1-z0, 0, func(s *sketch.Sketch) {
		s.AddConstraint(sketch.NewRadius(s.CreateCircle(sketchcheck.DimensionPoint(s, x, y), r), r))
	})
}

// rounded is box with 0.5 mm corners.
func rounded(x0, y0, x1, y1 float64) []vertex {
	v := box(x0, y0, x1, y1)
	for i := range v {
		v[i].r = 0.5
	}
	return v
}

// drawOutline adds the outline to s as one closed loop.
func drawOutline(s *sketch.Sketch, outline []vertex) {
	n := len(outline)
	starts, ends := make([]*sketch.Point, n), make([]*sketch.Point, n)
	for i, v := range outline {
		if v.r == 0 {
			p := sketchcheck.DimensionPoint(s, v.x, v.y)
			starts[i], ends[i] = p, p
			continue
		}
		prev, next := outline[(i+n-1)%n], outline[(i+1)%n]
		ux, uy := unit(v.x-prev.x, v.y-prev.y)
		wx, wy := unit(next.x-v.x, next.y-v.y)
		turn := ux*wy - uy*wx
		side := math.Copysign(v.r, turn)
		cut := v.r * math.Tan(math.Abs(math.Atan2(turn, ux*wx+uy*wy))/2)
		cx, cy := v.x-cut*ux-side*uy, v.y-cut*uy+side*ux
		starts[i] = sketchcheck.DimensionPoint(s, v.x-cut*ux, v.y-cut*uy)
		centre := sketchcheck.DimensionPoint(s, cx, cy)
		ex, ey := v.x+cut*wx, v.y+cut*wy
		ends[i] = s.CreatePoint(ex, ey)
		// The arc's radius fixes the coordinate that lies along the radius; dimension the other one.
		if math.Abs(ex-cx) >= math.Abs(ey-cy) {
			s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), ends[i], ey))
		} else {
			s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), ends[i], ex))
		}
		if ux*wy-uy*wx > 0 {
			s.CreateArc(centre, starts[i], ends[i])
		} else {
			s.CreateArc(centre, ends[i], starts[i])
		}
	}
	for i := range outline {
		s.CreateLine(ends[i], starts[(i+1)%n])
	}
}

func unit(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	return x / l, y / l
}
