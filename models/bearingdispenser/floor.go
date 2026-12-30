package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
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
	ramp := (BumpHeight - sunk - 2*r*(1-cos)) * cos / sin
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
func (b *builder) floor(d Dimensions, bearing Bearing) (*decad.Body, error) {
	profile, crest := bump(d, bearing)
	x0, x1, front := -d.Outer, Pitch+d.Outer, crest-1.6
	floor, err := b.prism(-floorThickness, 0, rounded(corner{x0, front, 2}, corner{x1, front, 2},
		corner{x1, d.Back - 1, 0}, corner{x1 - 1, d.Back, 0}, corner{x0 + 1, d.Back, 0}, corner{x0, d.Back - 1, 0}))
	if err != nil {
		return nil, fmt.Errorf("floor outline: %w", err)
	}
	half := d.LaneWidth/2 - bearingPlay
	for _, x := range [2]float64{0, Pitch} {
		ridge, err := b.extrude(r3.Vec{X: x - half}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, profile, 2*half)
		if err != nil {
			return nil, fmt.Errorf("floor bump: %w", err)
		}
		if floor, err = decad.Union(floor, ridge).Do(b.ctx); err != nil {
			return nil, fmt.Errorf("join floor bump: %w", err)
		}
	}
	xn := notchHalf(bearing)
	var tools []tool
	for _, x := range [2]float64{0, Pitch} {
		tools = append(tools, tool{"finger notch", -floorThickness - 1, BumpHeight + 1, []edge{
			line(x-xn, front-1), arc(x, -xn, xn, 180, true), line(x+xn, -xn), line(x+xn, front-1),
		}})
	}
	tools = append(tools, tool{"band recess", -1.8, 1, bandBay(d)})
	for i, edges := range backSlot(d) {
		tools = append(tools, tool{"back slot", -floorThickness - 1 - 0.1*float64(i), 1.5, edges})
	}
	if floor, err = b.cutPrisms(floor, tools...); err != nil {
		return nil, err
	}
	for _, x := range pivots() {
		frame, err := r3.NewFrame(r3.Vec{X: x, Y: d.PivotY}, r3.Vec{Z: 1}, r3.Vec{X: 1})
		if err != nil {
			return nil, err
		}
		// The foot is a concave round, from collarRadius+collarRound on the floor in to collarRadius.
		const foot, chords = collarRadius + collarRound, 8
		meridian := [][2]float64{{-collarRound, 0}, {-collarRound, foot}}
		for i := range chords + 1 {
			sin, cos := math.Sincos(math.Pi / 2 * float64(i) / chords)
			meridian = append(meridian, [2]float64{collarRound * (1 - cos), foot - collarRound*sin})
		}
		meridian = append(meridian, [2]float64{SlotHeight, collarRadius}, [2]float64{SlotHeight, 0})
		collar, s, err := fastenertool.RoundedRevolve(b.ctx, b.doc, frame, meridian)
		if err != nil {
			return nil, fmt.Errorf("collar: %w", err)
		}
		b.sketches = append(b.sketches, s)
		if floor, err = decad.Union(floor, collar).Do(b.ctx); err != nil {
			return nil, fmt.Errorf("join collar: %w", err)
		}
	}
	return floor, nil
}
