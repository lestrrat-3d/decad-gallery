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

// faces is the number of a knob's sides. Each carries one snap strip.
const faces = 6

// knob builds one knob on the origin, standing along +Z from the plane z = 0, with a face toward +Y.
func (b *builder) knob(ctx context.Context) (*decad.Body, error) {
	body, err := b.plug(ctx)
	if err != nil {
		return nil, err
	}
	if body, err = b.cutStrips(ctx, body); err != nil {
		return nil, err
	}
	catch, err := b.catch(ctx)
	if err != nil {
		return nil, err
	}
	others, err := decad.PatternCopies(catch, decad.CircularPattern{Axis: r3.Vec{Z: 1}, Count: faces}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: repeat catch: %w", err)
	}
	if body, err = decad.Union(append([]*decad.Body{body, catch}, others...)...).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: join catches: %w", err)
	}
	return body, nil
}

// plug is the solid hexagon and its root, both extruded from one sketch, up and down from where the root starts. The
// root widens by 45 degrees down to the foot.
func (b *builder) plug(ctx context.Context) (*decad.Body, error) {
	s, profile, err := b.hexagon(ctx, 0, KnobAcrossFlats/2, math.Pi/2, "hexagon")
	if err != nil {
		return nil, err
	}
	start := units.Millimeters(rootChamfer)
	body, err := decad.Extrude(b.doc, s, profile, up(KnobLength-rootChamfer)).StartOffset(start).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: extrude body: %w", err)
	}
	root, err := decad.Extrude(b.doc, s, profile,
		decad.Distance{D: units.Millimeters(rootChamfer + footSink), Dir: decad.Against}).
		StartOffset(start).Taper(units.Degrees(-45)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: extrude root: %w", err)
	}
	if body, err = decad.Union(root, body).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: join root: %w", err)
	}
	return body, nil
}

// cutStrips cuts the bore, and under and behind each face's snap strip a window and a slot.
func (b *builder) cutStrips(ctx context.Context, body *decad.Body) (*decad.Body, error) {
	under, err := b.sketchOn(b.world.XY(), 0)
	if err != nil {
		return nil, err
	}
	bore := under.CreateCircle(under.Origin(), boreRadius)
	under.AddConstraint(sketch.NewRadius(bore, boreRadius))
	for k := range faces {
		outline(under, window(), k)
	}
	profiles, err := b.finish(ctx, under, faces+1, "bore and windows")
	if err != nil {
		return nil, err
	}
	var hole, windows []*sketch.Profile
	for _, p := range profiles {
		if p.Entities[0] == sketch.Entity(bore) {
			hole = append(hole, p)
			continue
		}
		windows = append(windows, p)
	}
	const past = 1.0
	through := decad.TwoSided{One: decad.DistanceSide{D: units.Millimeters(KnobLength + past)},
		Two: decad.DistanceSide{D: units.Millimeters(past)}}
	if body, err = decad.CutExtrude(body, under, hole, through).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: cut bore: %w", err)
	}
	if body, err = decad.CutExtrude(body, under, windows, up(stripBottom-windowBottom)).
		StartOffset(units.Millimeters(windowBottom)).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: cut windows: %w", err)
	}

	behind, err := b.sketchOn(b.world.XY(), 0)
	if err != nil {
		return nil, err
	}
	for k := range faces {
		outline(behind, slot(), k)
	}
	slots, err := b.finish(ctx, behind, faces, "slots")
	if err != nil {
		return nil, err
	}
	if body, err = decad.CutExtrude(body, behind, slots, up(KnobLength-stripBottom+past+slotDrop)).
		StartOffset(units.Millimeters(stripBottom - slotDrop)).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: cut slots: %w", err)
	}
	return body, nil
}

// window is the opening under the snap strip on the +Y face, with its inner corners rounded.
func window() []edge {
	const w, y0, y1, r = windowHalf, slotInner, catchReach + 1, cornerRound
	return []edge{{at: Point{-w, y1}}, {at: Point{-w, y0 + r}, arc: true, centre: Point{-w + r, y0 + r}},
		{at: Point{-w + r, y0}}, {at: Point{w - r, y0}, arc: true, centre: Point{w - r, y0 + r}},
		{at: Point{w, y0 + r}}, {at: Point{w, y1}}}
}

// slot is the gap behind the snap strip on the +Y face. Its ends are full rounds, so the strip's roots are round.
func slot() []edge {
	const r = (slotOuter - slotInner) / 2
	const x, mid = slotHalf - r, slotInner + r
	return []edge{{at: Point{-x, slotInner}}, {at: Point{x, slotInner}, arc: true, centre: Point{x, mid}},
		{at: Point{x, slotOuter}}, {at: Point{-x, slotOuter}, arc: true, centre: Point{-x, mid}}}
}

// catch is the hook on the +Y strip: a side profile with a 45 degree lower face, trimmed to 45 degree ends.
func (b *builder) catch(ctx context.Context) (*decad.Body, error) {
	const face, root = KnobAcrossFlats / 2, slotOuter + 0.45
	const end = 1.5
	side, err := b.prism(ctx, b.world.YZ(), -end, 2*end, []Point{{root, stripBottom},
		{face, stripBottom}, {catchReach, catchFlatFrom}, {catchReach, catchFlatTo}, {face, catchTop}, {root, catchTop}},
		"catch side")
	if err != nil {
		return nil, err
	}
	const tip = catchReach + 0.03
	const narrow = end - (tip - face)
	trim, err := b.prism(ctx, b.world.XY(), 0, KnobLength, []Point{{-end, root - 0.1}, {end, root - 0.1},
		{end, face}, {narrow, tip}, {-narrow, tip}, {-end, face}}, "catch ends")
	if err != nil {
		return nil, err
	}
	out, err := decad.Intersect(side, trim).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: trim catch: %w", err)
	}
	return out, nil
}
