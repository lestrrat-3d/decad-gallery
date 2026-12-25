package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// The lever and the summing bar turn on printed posts of radius pivotR, each in a bore with the post's clearance.
const (
	pivotR  = 3.2
	boreR   = pivotR + gap + 0.02 // the clearance survives the export chord
	bossR   = boreR + 2.0         // 2 mm of wall round a bore
	hubR    = 4.4                 // the lever's hub below its arm, clear of the short pin
	pinR    = 2.0                 // the lever's two driving pins
	pinEnd  = 2.9
	pinRoot = 1.5
	armW    = 4.1
	armIn   = 6.85
	armOut  = 23.0
	armEnd  = armOut + 2.2 // the long arm stops inside the module's edge
	armTip  = 3.2          // its end's corners, so that two levers side by side clear as they swing

	noseR          = 3.0
	barZ0, barZ1   = 6.05, 9.05                // the bar rides over the guide walls
	faceX          = pivotX - pinR - leverRest // the carrier's driving faces from its pin
	blockT         = 5.0
	carrierPinRoot = 0.6
)

// Lever builds the lever where it sits on the post, at 0 degrees, for the output in line with input B: an arm along Y
// with a pin down to the carrier and one down into the shuttle. Turned half round on the post, it serves input A's lane.
func Lever(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	outline := box(pivotX-armW, -armEnd, pivotX+armW, armIn+armW)
	outline[0].r, outline[1].r = armTip, armTip
	body, err := prism(ctx, doc, leverZ, leverHi, outline)
	if err != nil {
		return nil, fmt.Errorf("arm: %w", err)
	}
	// The hub reaches below the arm, so that the short pin's root clears the seat.
	hub, err := disc(ctx, doc, pivotX, 0, hubR, hubZ, leverZ+1)
	if err != nil {
		return nil, fmt.Errorf("hub: %w", err)
	}
	if body, err = union(ctx, body, hub); err != nil {
		return nil, fmt.Errorf("hub union: %w", err)
	}
	boss, err := disc(ctx, doc, pivotX, 0, bossR, leverZ, leverHi)
	if err != nil {
		return nil, fmt.Errorf("boss: %w", err)
	}
	if body, err = union(ctx, body, boss); err != nil {
		return nil, fmt.Errorf("boss union: %w", err)
	}
	x, z := run10(pinRoot)
	for _, y := range []float64{armIn, -armOut} {
		pin, err := turned(ctx, doc, pivotX, y, []step{
			line(0, pinEnd),
			line(pinR, pinEnd),
			{r: pinR, z: leverZ - pinRoot, arc: true, cr: pinR + pinRoot, cz: leverZ - pinRoot, cw: true},
			line(pinR+x, leverZ-z),
			line(pinR+footOf(pinRoot), leverZ),
			line(pinR+footOf(pinRoot), leverZ+sunk),
			line(0, leverZ+sunk),
		})
		if err != nil {
			return nil, fmt.Errorf("pin at %g: %w", y, err)
		}
		if y < 0 { // the root round stops just short of the arm's end
			end, err := prism(ctx, doc, 0, leverHi+1, box(pivotX-armW-1, y-5, pivotX+armW+1, 0.1-armEnd))
			if err != nil {
				return nil, fmt.Errorf("arm end: %w", err)
			}
			if pin, err = cut(ctx, pin, end); err != nil {
				return nil, fmt.Errorf("arm end cut: %w", err)
			}
		}
		if body, err = union(ctx, body, pin); err != nil {
			return nil, fmt.Errorf("pin union at %g: %w", y, err)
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
	wide, narrow := gusset(2, bossR)
	body, err := prism(ctx, doc, barZ0+0.3, barZ1-0.3, []vertex{
		{-2, -laneA, 0}, {2, -laneA, 0}, {2, -narrow.y, 0}, {wide.x, -wide.y, 0}, {wide.x, wide.y, 0}, {2, narrow.y, 0},
		{2, laneA, 0}, {-2, laneA, 0}, {-2, narrow.y, 0}, {-wide.x, wide.y, 0}, {-wide.x, -wide.y, 0}, {-2, -narrow.y, 0},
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

// Carrier builds the slider under the bar's middle, with the bar's keyed pivot post. Its fork straddles the lever's post
// and drives the lever's short pin on either side.
func Carrier(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, 0, blockT, []vertex{
		{-6, -4, 1}, {faceX - 11.5, -4, 0.5}, {faceX - 11.5, -9.1, 1}, {faceX, -9.1, 1}, {faceX, -5, 1},
		{faceX - 6.5, -5, 1}, {faceX - 6.5, 5, 1}, {faceX, 5, 1}, {faceX, 9.1, 1}, {faceX - 11.5, 9.1, 1},
		{faceX - 11.5, 4, 0.5}, {-6, 4, 1},
	})
	if err != nil {
		return nil, fmt.Errorf("block: %w", err)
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
	return footHole(ctx, doc, body, carrierFootX)
}
