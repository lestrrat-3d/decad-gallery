package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
)

const (
	collarRadius = 2.6
	collarRound  = 0.5
)

// bump is the floor bump's profile in (Y, Z): from y0 it rises toward the front as a rounded 20 degree ramp to a
// short flat, then rounds down again. It returns the outline and the Y where the flat starts.
func bump(d Dimensions, b Bearing) ([]edge, float64) {
	const r, angle = 2.0, 20.0
	sin, cos := math.Sincos(angle * math.Pi / 180)
	xn := notchHalf(b)
	y0 := -(math.Sqrt(b.OD*b.OD/4-xn*xn) + 0.6)
	// The foot round starts 0.05 below the plate top, so it crosses the top instead of just touching it: decad cannot
	// yet verify a round that exactly touches a face (hq decad plan, row 885). Put it back at 0 once decad can.
	const sunk = 0.05
	y1, z1 := y0-r*sin, r*(1-cos)-sunk
	// The straight ramp is as long as brings the two rounds to exactly BumpHeight.
	ramp := (BumpHeight + sunk - 2*r*(1-cos)) * cos / sin
	y2, z2 := y1-ramp, z1+ramp*sin/cos
	crest := y2 - r*sin
	const flat, lip = 0.4, 0.8
	return []edge{
		line(y0, -0.5),
		arc(y0, r-sunk, r, 270, true),
		line(y1, z1),
		arc(y2-r*sin, z2-r*cos, r, 90-angle, false),
		line(crest, BumpHeight),
		arc(crest-flat, BumpHeight-lip, lip, 90, false),
		line(crest-flat-lip, BumpHeight-lip),
		line(crest-flat-lip, -0.5),
	}, crest
}

// notchHalf is half the width of the floor's finger notch.
func notchHalf(b Bearing) float64 { return 0.3 * b.OD }

// floor builds the plate under the body with its bumps and the two collars the levers turn on.
func (b *builder) floor(d Dimensions, plan *housingPlan, bearing Bearing) (*decad.Body, error) {
	profile, crest := bump(d, bearing)
	x0, x1, front := -d.Outer, Pitch+d.Outer, crest-1.6
	outline, err := b.flat(0, rounded(corner{x0, front, 2}, corner{x1, front, 2},
		corner{x1, d.Back - 1, 0}, corner{x1 - 1, d.Back, 0}, corner{x0 + 1, d.Back, 0}, corner{x0, d.Back - 1, 0}))
	if err != nil {
		return nil, fmt.Errorf("floor outline: %w", err)
	}
	floor, err := b.extrude(outline, 0, floorThickness)
	if err != nil {
		return nil, fmt.Errorf("extrude floor: %w", err)
	}
	half := d.LaneWidth/2 - bearingPlay
	ramp, err := b.draw(r3.Vec{X: -half}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, profile)
	if err != nil {
		return nil, fmt.Errorf("floor bump: %w", err)
	}
	ridge, err := b.extrude(ramp, 2*half, 0)
	if err != nil {
		return nil, fmt.Errorf("extrude floor bump: %w", err)
	}
	collar, err := b.collar(d)
	if err != nil {
		return nil, fmt.Errorf("collar: %w", err)
	}
	parts := []*decad.Body{floor, ridge, collar}
	for _, part := range []*decad.Body{ridge, collar} {
		other, err := b.mirrored(part)
		if err != nil {
			return nil, fmt.Errorf("mirror onto the right side: %w", err)
		}
		parts = append(parts, other)
	}
	if floor, err = decad.Union(parts...).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("join bumps and collars: %w", err)
	}
	xn := notchHalf(bearing)
	notches, err := b.flat(0, both(lanes(), func(x float64) []edge {
		return []edge{line(x-xn, front-1), arc(x, -xn, xn, 180, true), line(x+xn, -xn), line(x+xn, front-1)}
	})...)
	if err != nil {
		return nil, fmt.Errorf("finger notches: %w", err)
	}
	under := -floorThickness
	pockets, err := b.flat(under, both(pivots(), func(x float64) []edge {
		return circle(x, d.PivotY, m2fastener.HeadPocketRadius)
	})...)
	if err != nil {
		return nil, fmt.Errorf("head pockets: %w", err)
	}
	// Layered bridges over the pocket's floor print it without support.
	bridges, err := b.flat(-2.1, both(pivots(), func(x float64) []edge { return bridge(x, d.PivotY, 2.5, bridgeSlot) })...)
	if err != nil {
		return nil, fmt.Errorf("head bridges: %w", err)
	}
	squares, err := b.flat(-1.7, both(pivots(), func(x float64) []edge {
		return bridge(x, d.PivotY, bridgeSquare, bridgeSquare)
	})...)
	if err != nil {
		return nil, fmt.Errorf("head bridge squares: %w", err)
	}
	// The head pockets are cut from the top down and the holes last: each cut then meets the fewest earlier rims, so
	// decad can prove the floor sound.
	return b.cutAll(floor,
		cut{"finger notches", notches, BumpHeight + 1, floorThickness + 1},
		cut{"band recess", plan.band, 1, 1.8},
		cut{"head bridge squares", squares, 0.5, 0},
		cut{"head bridges", bridges, 0.5, 0},
		cut{"head pockets", pockets, m2fastener.HeadPocketDepth, m2fastener.Stock},
		cut{"back slot and screw holes", plan.shared, SlotHeight + 1, floorThickness + 1})
}

// collar builds the left collar. Its foot is a concave round, from collarRadius+collarRound on the floor in to
// collarRadius.
func (b *builder) collar(d Dimensions) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{X: PivotX, Y: d.PivotY}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	const foot, chords = collarRadius + collarRound, 8
	meridian := [][2]float64{{-collarRound, 0}, {-collarRound, foot}}
	for i := range chords + 1 {
		sin, cos := math.Sincos(math.Pi / 2 * float64(i) / chords)
		meridian = append(meridian, [2]float64{collarRound * (1 - cos), foot - collarRound*sin})
	}
	meridian = append(meridian, [2]float64{SlotHeight, collarRadius}, [2]float64{SlotHeight, 0})
	collar, s, err := fastenertool.RoundedRevolve(b.ctx, b.doc, frame, meridian)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, s)
	return collar, nil
}

// mirrored returns a copy of part mirrored about the dispenser's middle plane.
func (b *builder) mirrored(part *decad.Body) (*decad.Body, error) {
	middle, err := r3.NewFrame(r3.Vec{X: Mid}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	return decad.MirroredCopy(part, decad.MirrorFrame{Frame: middle}).Do(b.ctx)
}
