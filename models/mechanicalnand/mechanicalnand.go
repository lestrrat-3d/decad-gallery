package mechanicalnand

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

type Params struct{ A, B bool }
type Model struct {
	Bed, Lid, A, B, Output   *decad.Body
	KeyA, KeyB, KeyOut, Band *decad.Body
}
type Pair struct {
	First, Second *Model
	Link          *decad.Body
}

type rect struct{ x, y, z, w, h, d float64 }

func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("mechanical NAND: context and document must be non-nil")
	}
	m, err := build(ctx, doc, p, false, nil)
	if err != nil {
		return nil, err
	}
	if err := finish(doc, m, true); err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, err
	}
	return m, nil
}

func rectangle(ctx context.Context, doc *decad.Document, x, y, z, w, h, d float64) (*decad.Body, error) {
	world := sketch.NewWorld()
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	plane, err := world.CreatePlaneFromFrame(f)
	if err != nil {
		return nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	rect := s.CreateRectangle(0, 0, w, h)
	s.AddConstraint(sketch.NewCoincident(rect.A, s.Origin()), sketch.NewHorizontalDistance(rect.A, rect.B, w), sketch.NewVerticalDistance(rect.A, rect.D, h))
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve rectangle: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify rectangle: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("rectangle produced %d profiles or an invalid profile", len(profiles))
	}
	body, err := decad.Extrude(doc, s, profiles[0], decad.Distance{D: units.Millimeters(d), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude rectangle: %w", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("rectangle extrusion is not solid")
	}
	if x == 0 && y == 0 && z == 0 {
		return body, nil
	}
	trans, err := r3.Translation(r3.Vec{X: x, Y: y, Z: z})
	if err != nil {
		return nil, err
	}
	body, err = decad.Transform(body, trans).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("place rectangle: %w", err)
	}
	return body, nil
}

func blank(ctx context.Context, doc *decad.Document, r rect, chamfer bool) (*decad.Body, error) {
	b, err := rectangle(ctx, doc, 0, 0, 0, r.w, r.h, r.d)
	if err != nil {
		return nil, err
	}
	if chamfer && r.w*r.h >= 400 {
		b, _, err = edgefinish.Chamfer(ctx, b, r3.Vec{Z: 1}, []float64{0, r.d}, edgefinish.Outer, .5)
		if err != nil {
			return nil, fmt.Errorf("finish blank: %w", err)
		}
	}
	trans, err := r3.Translation(r3.Vec{X: r.x, Y: r.y, Z: r.z})
	if err != nil {
		return nil, err
	}
	b, err = decad.Transform(b, trans).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("place blank: %w", err)
	}
	return b, nil
}

func cutRect(ctx context.Context, doc *decad.Document, host *decad.Body, x, y, z, w, h, d float64) (*decad.Body, error) {
	tool, err := rectangle(ctx, doc, x, y, z, w, h, d)
	if err != nil {
		return nil, err
	}
	out, err := decad.Cut(host, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut rectangular slot: %w", err)
	}
	if !out.IsSolid() {
		return nil, fmt.Errorf("slot result is not solid")
	}
	return out, nil
}

func build(ctx context.Context, doc *decad.Document, p Params, second bool, lid *decad.Body) (*Model, error) {
	prefix := "mechanical NAND"
	mapRect := func(r rect) rect {
		if second {
			r.x, r.y = 40-r.x-r.w, 60-r.y-r.h
		}
		return r
	}
	makeBlank := func(r rect, finish bool) (*decad.Body, error) { return blank(ctx, doc, mapRect(r), finish) }
	bed, err := makeBlank(rect{-16, 0, -5.6, 32, 60, 5.6}, true)
	if err != nil {
		return nil, fmt.Errorf("%s bed: %w", prefix, err)
	}
	if lid == nil {
		lid, err = makeBlank(rect{-16, 0, 7, 32, 60, 6.1}, true)
		if err != nil {
			return nil, fmt.Errorf("%s lid: %w", prefix, err)
		}
	}
	ya, yb := 28., 28.
	if p.A {
		ya = 20
	}
	if p.B {
		yb = 20
	}
	input := func(x, end float64) (*decad.Body, error) {
		r := mapRect(rect{x - 6, end - 50, .5, 12, 50, 6})
		b, e := blank(ctx, doc, r, true)
		if e != nil {
			return nil, e
		}
		sx, sy := x-3.4, end-25
		if second {
			sx, sy = 40-sx-6.8, 60-sy-22
		}
		return cutRect(ctx, doc, b, sx, sy, -.5, 6.8, 22, 8)
	}
	a, err := input(-8, ya)
	if err != nil {
		return nil, fmt.Errorf("%s input A: %w", prefix, err)
	}
	b, err := input(8, yb)
	if err != nil {
		return nil, fmt.Errorf("%s input B: %w", prefix, err)
	}
	u := math.Max(ya, yb) + .5
	outRect := mapRect(rect{-14, u, .5, 28, 61.5, 6})
	out, err := blank(ctx, doc, outRect, true)
	if err != nil {
		return nil, fmt.Errorf("%s output: %w", prefix, err)
	}
	sx, sy := -6.4, u+7
	if second {
		sx, sy = 40-sx-12.8, 60-sy-38
	}
	out, err = cutRect(ctx, doc, out, sx, sy, -.5, 12.8, 38, 8)
	if err != nil {
		return nil, fmt.Errorf("%s output slot: %w", prefix, err)
	}
	ka, err := makeBlank(rect{-11, 4, .25, 6, 12, 6.5}, false)
	if err != nil {
		return nil, err
	}
	kb, err := makeBlank(rect{5, 4, .25, 6, 12, 6.5}, false)
	if err != nil {
		return nil, err
	}
	ko, err := makeBlank(rect{-6, 36, .25, 12, 16, 6.5}, false)
	if err != nil {
		return nil, err
	}
	bandY := u + 45 - 53
	band, err := makeBlank(rect{-2, 52.5, 2.5, 4, bandY, 2}, false)
	if err != nil {
		return nil, err
	}
	keys := []struct {
		key  **decad.Body
		x, y float64
	}{{&ka, -8, 10}, {&kb, 8, 10}, {&ko, 0, 44}}
	for _, item := range keys {
		px, py := item.x, item.y
		if second {
			px, py = 40-px, 60-py
		}
		site := m2fastener.Site{Head: r3.Vec{X: px, Y: py, Z: 13.1}, Dir: r3.Vec{Z: -1}, Corner: r3.Vec{X: 1}, Length: 16, Cavity: 16.7}
		if err := clamp(ctx, doc, &lid, &bed, item.key, site); err != nil {
			return nil, fmt.Errorf("frame clamp: %w", err)
		}
	}
	m := &Model{Bed: bed, Lid: lid, A: a, B: b, Output: out, KeyA: ka, KeyB: kb, KeyOut: ko, Band: band}
	return m, nil
}

func BuildPair(ctx context.Context, doc *decad.Document, p Params, freeA bool) (*Pair, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("mechanical NAND pair: context and document must be non-nil")
	}
	lid, err := blank(ctx, doc, rect{-16, 0, 7, 72, 60, 6.1}, true)
	if err != nil {
		return nil, err
	}
	first, err := build(ctx, doc, p, false, lid)
	if err != nil {
		return nil, err
	}
	bounds, err := first.Output.Bounds()
	if err != nil {
		return nil, fmt.Errorf("first output bounds: %w", err)
	}
	v := bounds.Max.Y - 6
	second, err := build(ctx, doc, Params{A: freeA, B: bounds.Max.Y > 86}, true, first.Lid)
	if err != nil {
		return nil, err
	}
	first.Lid = second.Lid
	link, err := blank(ctx, doc, rect{-5, v - 5, 7, 42, 10, 6.2}, true)
	if err != nil {
		return nil, err
	}
	for i, base := range []**decad.Body{&first.Output, &second.B} {
		site := m2fastener.Site{Head: r3.Vec{X: float64(i) * 32, Y: v, Z: 13.2}, Dir: r3.Vec{Z: -1}, Corner: r3.Vec{X: 1}, Length: 10, Cavity: 10.7}
		if err := clamp(ctx, doc, &link, base, nil, site); err != nil {
			return nil, fmt.Errorf("coupling fastener: %w", err)
		}
	}
	if err := group(doc, "Couplings", link); err != nil {
		return nil, err
	}
	if err := finish(doc, first, true); err != nil {
		return nil, err
	}
	if err := finish(doc, second, false); err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, err
	}
	return &Pair{First: first, Second: second, Link: link}, nil
}

func clamp(ctx context.Context, doc *decad.Document, top, base, key **decad.Body, site m2fastener.Site) error {
	cut := func(host **decad.Body, tool *decad.Body, err error) error {
		if err != nil {
			return err
		}
		*host, err = decad.Cut(*host, tool).Do(ctx)
		return err
	}
	tool, _, err := m2fastener.PocketTool(ctx, doc, site)
	if err = cut(top, tool, err); err != nil {
		return fmt.Errorf("head pocket: %w", err)
	}
	tool, _, err = m2fastener.HoleTool(ctx, doc, site)
	if err = cut(top, tool, err); err != nil {
		return fmt.Errorf("lid hole: %w", err)
	}
	if key != nil {
		tool, _, err = m2fastener.HoleTool(ctx, doc, site)
		if err = cut(key, tool, err); err != nil {
			return fmt.Errorf("key hole: %w", err)
		}
	}
	tool, _, err = m2fastener.HexPocketTool(ctx, doc, site, 3)
	if err = cut(base, tool, err); err != nil {
		return fmt.Errorf("nut pocket: %w", err)
	}
	tool, _, err = m2fastener.HoleTool(ctx, doc, site)
	if err = cut(base, tool, err); err != nil {
		return fmt.Errorf("bed hole: %w", err)
	}
	bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
	if err != nil {
		return err
	}
	nut, err := m2fastener.PlaceNut(ctx, doc, site)
	if err != nil {
		return err
	}
	if err := group(doc, "Bolts", bolt.Body); err != nil {
		return err
	}
	return group(doc, "Nuts", nut.Body)
}

func group(doc *decad.Document, name string, body *decad.Body) error {
	c, err := doc.Root().ChildNamed(name)
	if err != nil {
		return err
	}
	return c.AddBody(body)
}

func finish(doc *decad.Document, m *Model, addLid bool) error {
	parts := []struct {
		name string
		body *decad.Body
	}{{"Plates", m.Bed}, {"Inputs", m.A}, {"Inputs", m.B}, {"Outputs", m.Output}, {"Keys", m.KeyA}, {"Keys", m.KeyB}, {"Keys", m.KeyOut}, {"Returns", m.Band}}
	if addLid {
		parts = append(parts, struct {
			name string
			body *decad.Body
		}{"Plates", m.Lid})
	}
	for _, p := range parts {
		if err := group(doc, p.name, p.body); err != nil {
			return err
		}
	}
	return nil
}
