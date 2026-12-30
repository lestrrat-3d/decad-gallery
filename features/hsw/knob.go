package hsw

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// knob builds one knob on the origin, standing along +Z from the plane z = 0, with its first face normal turn radians
// from +X. The snap details are built facing +Y and turned onto each face.
func (b *builder) knob(ctx context.Context, turn float64) (*decad.Body, error) {
	const half = KnobAcrossFlats / 2

	low, lowProfile, err := b.hexagon(ctx, -footSink, half+rootChamfer+footSink, turn, "root base")
	if err != nil {
		return nil, err
	}
	high, highProfile, err := b.hexagon(ctx, rootChamfer, half, turn, "root top")
	if err != nil {
		return nil, err
	}
	root, err := decad.Loft(b.doc, low, lowProfile, high, highProfile).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: loft root: %w", err)
	}
	s, profile, err := b.hexagon(ctx, rootChamfer, half, turn, "body")
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(b.doc, s, profile,
		decad.Distance{D: units.Millimeters(KnobLength - rootChamfer), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: extrude body: %w", err)
	}
	if body, err = decad.Union(root, body).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: join root: %w", err)
	}

	bore, err := b.sketchOn(b.world.XY(), -1)
	if err != nil {
		return nil, err
	}
	bore.AddConstraint(sketch.NewRadius(bore.CreateCircle(bore.Origin(), boreRadius), boreRadius))
	tool, err := b.extrude(ctx, bore, KnobLength+2, "bore")
	if err != nil {
		return nil, err
	}
	if body, err = decad.Cut(body, tool).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: cut bore: %w", err)
	}

	window, err := b.window(ctx)
	if err != nil {
		return nil, err
	}
	slot, err := b.slot(ctx)
	if err != nil {
		return nil, err
	}
	catch, err := b.catch(ctx)
	if err != nil {
		return nil, err
	}
	for k := range 6 {
		// The details face +Y, a quarter turn from +X.
		angle := turn - math.Pi/2 + float64(k)*math.Pi/3
		rot, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(math.Round(angle*180/math.Pi)))
		if err != nil {
			return nil, fmt.Errorf("hsw: turn face %d: %w", k, err)
		}
		for _, step := range []struct {
			source *decad.Body
			add    bool
			what   string
		}{{window, false, "window"}, {slot, false, "slot"}, {catch, true, "catch"}} {
			part, err := placed(ctx, step.source, rot)
			if err != nil {
				return nil, fmt.Errorf("hsw: place %s %d: %w", step.what, k, err)
			}
			if step.add {
				body, err = decad.Union(body, part).Do(ctx)
			} else {
				body, err = decad.Cut(body, part).Do(ctx)
			}
			if err != nil {
				return nil, fmt.Errorf("hsw: apply %s %d: %w", step.what, k, err)
			}
		}
	}
	for _, source := range []*decad.Body{window, slot, catch} {
		if err := decad.Remove(source).Do(ctx); err != nil {
			return nil, fmt.Errorf("hsw: remove tool: %w", err)
		}
	}
	return body, nil
}

// placed returns a copy of source moved by t.
func placed(ctx context.Context, source *decad.Body, t r3.Transform) (*decad.Body, error) {
	c, err := decad.Copy(source).Do(ctx)
	if err != nil {
		return nil, err
	}
	return decad.Transform(c, t).Do(ctx)
}

// window is the opening under the snap strip on the +Y face, with its inner corners rounded.
func (b *builder) window(ctx context.Context) (*decad.Body, error) {
	s, err := b.sketchOn(b.world.XY(), windowBottom)
	if err != nil {
		return nil, err
	}
	const w, y0, y1, r = windowHalf, slotInner, catchReach + 1, cornerRound
	o := s.Origin()
	at := func(x, y float64) *sketch.Point {
		p := s.CreatePoint(x, y)
		s.AddConstraint(sketch.NewHorizontalDistance(o, p, x), sketch.NewVerticalDistance(o, p, y))
		return p
	}
	outerLeft, outerRight := at(-w, y1), at(w, y1)
	leftTop, rightTop := arcEnd(s, -w, y0+r, false), arcEnd(s, w, y0+r, false)
	leftLow, rightLow := arcEnd(s, -w+r, y0, true), arcEnd(s, w-r, y0, true)
	left := s.CreateArc(at(-w+r, y0+r), leftTop, leftLow)
	right := s.CreateArc(at(w-r, y0+r), rightLow, rightTop)
	s.CreateLine(outerLeft, leftTop)
	s.CreateLine(leftLow, rightLow)
	s.CreateLine(rightTop, outerRight)
	s.CreateLine(outerRight, outerLeft)
	s.AddConstraint(sketch.NewRadius(left, r), sketch.NewRadius(right, r))
	return b.extrude(ctx, s, stripBottom-windowBottom, "window")
}

// slot is the gap behind the snap strip on the +Y face. Its ends are full rounds, so the strip's roots are round.
func (b *builder) slot(ctx context.Context) (*decad.Body, error) {
	s, err := b.sketchOn(b.world.XY(), stripBottom-slotDrop)
	if err != nil {
		return nil, err
	}
	const r = (slotOuter - slotInner) / 2
	const x, mid = slotHalf - r, slotInner + r
	o := s.Origin()
	center := func(u float64) *sketch.Point {
		p := s.CreatePoint(u, mid)
		s.AddConstraint(sketch.NewHorizontalDistance(o, p, u), sketch.NewVerticalDistance(o, p, mid))
		return p
	}
	lowLeft, lowRight := arcEnd(s, -x, slotInner, true), arcEnd(s, x, slotInner, true)
	topLeft, topRight := arcEnd(s, -x, slotOuter, true), arcEnd(s, x, slotOuter, true)
	s.CreateLine(lowLeft, lowRight)
	right := s.CreateArc(center(x), lowRight, topRight)
	s.CreateLine(topRight, topLeft)
	left := s.CreateArc(center(-x), topLeft, lowLeft)
	s.AddConstraint(sketch.NewRadius(left, r), sketch.NewRadius(right, r))
	return b.extrude(ctx, s, KnobLength-stripBottom+1+slotDrop, "slot")
}

// catch is the hook on the +Y strip: a side profile with a 45 degree lower face, trimmed to 45 degree ends.
func (b *builder) catch(ctx context.Context) (*decad.Body, error) {
	const face, root = KnobAcrossFlats / 2, slotOuter + 0.45
	const end = 1.5
	side, err := b.prism(ctx, b.world.YZ(), -end, 2*end, []Point{{root, stripBottom}, {face, stripBottom},
		{catchReach, catchFlatFrom}, {catchReach, catchFlatTo}, {face, catchTop}, {root, catchTop}}, "catch side")
	if err != nil {
		return nil, err
	}
	const tip = catchReach + 0.03
	const narrow = end - (tip - face)
	trim, err := b.prism(ctx, b.world.XY(), windowBottom, KnobLength-windowBottom, []Point{{-end, root - 0.1},
		{end, root - 0.1}, {end, face}, {narrow, tip}, {-narrow, tip}, {-end, face}}, "catch ends")
	if err != nil {
		return nil, err
	}
	out, err := decad.Intersect(side, trim).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: trim catch: %w", err)
	}
	return out, nil
}
