package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// The lever and the summing bar turn on printed posts of radius pivotR, each in a bore with the post's clearance.
const (
	pivotR   = 3.2
	boreR    = pivotR + gap + 0.02 // the clearance survives the export chord
	bossR    = boreR + 2.0         // 2 mm of wall round a bore
	hubR     = 4.9                 // the lever's hub below its arm, clear of the short pin and the carrier's pads
	pinR     = 2.0                 // the latch's driving pins
	leverPin = 2.4                 // the lever's
	pinEnd   = 2.9
	pinRoot  = 1.0
	armW     = 4.1
	armSlim  = 2.7 // half the arm where a link passes in front of it
	armTip   = 3.6 // and round the outer pins
	armIn    = 7.8
	armOut   = 23.0
	armEnd   = armOut + 2.2 // the arm stops inside the module's edge

	bandPin, bandRim = 2.0, 2.7 // the return band's pin on the lever's free end, and its rim
	bandLow          = 6.1      // the rim passes over the outer wall

	noseR          = 3.0
	barZ0, barZ1   = 6.05, 9.05                                // the bar rides over the guide walls
	faceX          = pivotX - leverHalf - leverPin - leverRest // the carrier's driving faces from its post
	blockT         = 5.0
	carrierPinRoot = 0.6
)

// Lever builds the lever square across the module, for the output in line with input B: an arm along Y with a pin down
// to the carrier, one down into the output slider and, on its free end, one that holds the return band. Turned half
// round on the post, it serves input A's lane.
func Lever(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	var side []vertex
	for _, p := range []vertex{{armW, 0, 0}, {armW, 8.4, 1}, {armSlim, 10, 1.5}, {armSlim, 18, 1.5}, {armTip, 19.8, 1}, {armTip, armEnd, 0.8}} {
		side = append(side, vertex{p.x, p.y, p.r})
	}
	var outline []vertex // counter-clockwise, from the +X side of the +Y arm
	for _, p := range side[1:] {
		outline = append(outline, vertex{pivotX + p.x, p.y, p.r})
	}
	for i := len(side) - 1; i > 0; i-- {
		outline = append(outline, vertex{pivotX - side[i].x, side[i].y, side[i].r})
	}
	for _, p := range side[1:] {
		outline = append(outline, vertex{pivotX - p.x, -p.y, p.r})
	}
	for i := len(side) - 1; i > 0; i-- {
		outline = append(outline, vertex{pivotX + side[i].x, -side[i].y, side[i].r})
	}
	body, err := prism(ctx, doc, leverZ, leverHi, outline)
	if err != nil {
		return nil, fmt.Errorf("arm: %w", err)
	}
	// The hub reaches below the arm, so that the short pin's root clears the seat.
	for _, d := range []struct {
		name      string
		r, z0, z1 float64
	}{{"hub", hubR, hubZ, leverZ + 1}, {"boss", bossR, leverZ, leverHi}} {
		tool, err := disc(ctx, doc, pivotX, 0, d.r, d.z0, d.z1)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.name, err)
		}
		if body, err = union(ctx, body, tool); err != nil {
			return nil, fmt.Errorf("%s union: %w", d.name, err)
		}
	}
	x, z := run10(pinRoot)
	rooted := func(r float64, end ...step) []step {
		return append(end,
			step{r: r, z: leverZ - pinRoot, arc: true, cr: r + pinRoot, cz: leverZ - pinRoot, cw: true},
			line(r+x, leverZ-z), line(r+footOf(pinRoot), leverZ), line(r+footOf(pinRoot), leverZ+sunk), line(0, leverZ+sunk))
	}
	drive := rooted(leverPin, line(0, pinEnd), line(leverPin, pinEnd))
	const rise = bandRim - bandPin
	hold := rooted(bandPin, line(0, bandLow), line(bandRim, bandLow), line(bandRim, bandLow+0.4), line(bandPin, bandLow+0.4+rise))
	for _, p := range []struct {
		y       float64
		outline []step
	}{{armIn, drive}, {-armOut, drive}, {armOut, hold}} {
		pin, err := turned(ctx, doc, pivotX, p.y, p.outline)
		if err != nil {
			return nil, fmt.Errorf("pin at %g: %w", p.y, err)
		}
		if side := math.Copysign(1, p.y); math.Abs(p.y) == armOut { // the root round stops just short of the arm's end
			end, err := prism(ctx, doc, leverZ-pinRoot-0.5, leverHi+1, flipY(side, box(pivotX-armW-1, armEnd-0.1, pivotX+armW+1, armEnd+5)))
			if err != nil {
				return nil, fmt.Errorf("arm end: %w", err)
			}
			if pin, err = cut(ctx, pin, end); err != nil {
				return nil, fmt.Errorf("arm end cut: %w", err)
			}
		}
		if body, err = union(ctx, body, pin); err != nil {
			return nil, fmt.Errorf("pin union at %g: %w", p.y, err)
		}
	}
	bore, err := disc(ctx, doc, pivotX, 0, boreR, hubZ-1, leverHi+1)
	if err != nil {
		return nil, fmt.Errorf("bore: %w", err)
	}
	return cut(ctx, body, bore)
}

// gusset widens a beam that runs along +Y into a round boss of radius r at the origin, so that neither end of the
// widening turns more than 45 degrees. half is half the beam's width. It returns where the widening ends inside the
// boss and where it leaves the beam.
func gusset(half, r float64) (wide, narrow vertex) {
	const grow, into = 1.2, 1.0
	slope := math.Tan(35 * math.Pi / 180)
	x := half + grow
	y := math.Sqrt(r*r - x*x)
	return vertex{x + into*slope, y - into, 0}, vertex{half, y + grow/slope, 0}
}

// Bar builds the summing bar, centred on its middle bore.
func Bar(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	wide, narrow := gusset(2.5, bossR)
	body, err := prism(ctx, doc, barZ0+0.3, barZ1-0.3, []vertex{
		{-2, -laneA, 0}, {2, -laneA, 0}, {2, -9.5, 0}, {2.5, -narrow.y, 0}, {wide.x, -wide.y, 0}, {wide.x, wide.y, 0}, {2.5, narrow.y, 0},
		{2, 9.5, 0}, {2, laneA, 0}, {-2, laneA, 0}, {-2, 9.5, 0}, {-2.5, narrow.y, 0}, {-wide.x, wide.y, 0}, {-wide.x, -wide.y, 0},
		{-2.5, -narrow.y, 0}, {-2, -9.5, 0},
	})
	if err != nil {
		return nil, fmt.Errorf("beam: %w", err)
	}
	for _, d := range []struct{ y, r float64 }{{laneA, noseR}, {-laneA, noseR}, {0, bossR}} {
		boss, err := disc(ctx, doc, 0, d.y, d.r, barZ0, barZ1)
		if err != nil {
			return nil, fmt.Errorf("boss at %g: %w", d.y, err)
		}
		if body, err = union(ctx, body, boss); err != nil {
			return nil, fmt.Errorf("boss union at %g: %w", d.y, err)
		}
	}
	bore, err := disc(ctx, doc, 0, 0, boreR, barZ0-1, barZ1+1)
	if err != nil {
		return nil, fmt.Errorf("bore: %w", err)
	}
	return cut(ctx, body, bore)
}

// The carrier's wings, in its own frame.
const (
	tailX    = -26.0
	forkX    = 6.7 // the fork's floor, clear of the lever's seat
	forkY0   = 5.0 // its sides
	wingY    = 8.9
	padTop   = 8.2 // the pads that push the lever's short pin, near the pin's root
	padBack  = 8.3 // clear of the tilted bar
	padProud = 0.3 // the pads stand ahead of the wings
	groove   = railHalf + gap
	grooveZ  = railTop // above the carrier's underside, which stands gap over the plate
)

// Carrier builds the slider under the bar's middle, with the bar's keyed pivot post. Its fork straddles the lever's post
// and drives the lever's short pin on either side. A groove in its underside runs on the plate's rail.
func Carrier(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const tip = faceX - padProud
	body, err := prism(ctx, doc, 0, blockT, []vertex{
		{tailX, -4, 1}, {0, -4, 0.5}, {0, -wingY, 1}, {tip, -wingY, 1.3}, {tip, -forkY0, 1}, {forkX, -forkY0, 1},
		{forkX, forkY0, 1}, {tip, forkY0, 1}, {tip, wingY, 1.3}, {0, wingY, 1}, {0, 4, 0.5}, {tailX, 4, 1},
	})
	if err != nil {
		return nil, fmt.Errorf("block: %w", err)
	}
	for _, side := range []float64{1, -1} {
		pad, err := prism(ctx, doc, blockT-1, padTop, flipY(side, []vertex{{padBack, forkY0 + 0.3, round}, {faceX, forkY0 + 0.3, round},
			{faceX, wingY - 0.5, round}, {padBack, wingY - 0.5, round}}))
		if err != nil {
			return nil, fmt.Errorf("pad: %w", err)
		}
		if body, err = union(ctx, body, pad); err != nil {
			return nil, fmt.Errorf("pad union: %w", err)
		}
	}
	channel, err := prism(ctx, doc, -1, grooveZ, []vertex{{-11, -groove, round}, {forkX + 1, -groove, 0}, {forkX + 1, groove, 0}, {-11, groove, round}})
	if err != nil {
		return nil, fmt.Errorf("groove tool: %w", err)
	}
	if body, err = cut(ctx, body, channel); err != nil {
		return nil, fmt.Errorf("groove: %w", err)
	}
	// The post's height is measured in the gate, where the carrier's underside is at z = gap.
	const top, held = blockT + gap, barZ1
	x, z := run10(carrierPinRoot)
	pin, err := turned(ctx, doc, 0, 0, []step{
		line(0, top-gap-sunk),
		line(pivotR+footOf(carrierPinRoot), top-gap-sunk),
		line(pivotR+footOf(carrierPinRoot), top-gap),
		{r: pivotR + x, z: top - gap + z, arc: true, cr: pivotR + carrierPinRoot, cz: top - gap + carrierPinRoot, cw: true},
		line(pivotR, top-gap+carrierPinRoot),
		line(pivotR, held+postOver-gap),
		line(0, held+postOver-gap),
	})
	if err != nil {
		return nil, fmt.Errorf("pin: %w", err)
	}
	if pin, err = keyed(ctx, doc, pin, 0, 0, pivotR, held-gap); err != nil {
		return nil, fmt.Errorf("pin: %w", err)
	}
	if body, err = union(ctx, body, pin); err != nil {
		return nil, fmt.Errorf("pin union: %w", err)
	}
	return footHole(ctx, doc, body, carrierFootX, false)
}
