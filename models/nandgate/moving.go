package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
)

// The lever and the summing bar turn on printed posts of radius pivotR, each in a bore with the post's clearance.
const (
	pivotR  = 3.2
	boreR   = pivotR + gap + 0.02 // the clearance survives the export chord
	bossR   = boreR + 2.0         // 2 mm of wall round a bore
	pinR    = 2.0                 // the lever's two driving pins
	pinEnd  = 2.9
	pinRoot = 1.5
	armW    = 4.1
	armIn   = 10.0
	armOut  = 36.0

	noseR          = 3.0
	barZ0, barZ1   = 6.05, 9.05 // the bar rides over the guide walls
	faceX          = 10.0       // the carrier's driving face from its pin
	blockT         = 5.0
	carrierPinRoot = 0.6
)

// Lever builds the lever where it sits on the first gate's post, at 0 degrees: an arm along Y with a pin down to the
// carrier and one down into the shuttle.
func Lever(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, leverZ, leverZ+leverT,
		box(pivotX-armW, pivotY-armOut-armW, pivotX+armW, pivotY+armIn+armW))
	if err != nil {
		return nil, fmt.Errorf("arm: %w", err)
	}
	boss, err := disc(ctx, doc, pivotX, pivotY, bossR, leverZ, leverZ+leverT)
	if err != nil {
		return nil, fmt.Errorf("boss: %w", err)
	}
	if body, err = union(ctx, body, boss); err != nil {
		return nil, fmt.Errorf("boss union: %w", err)
	}
	x, z := run10(pinRoot)
	for _, y := range []float64{pivotY + armIn, pivotY - armOut} {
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
		if body, err = union(ctx, body, pin); err != nil {
			return nil, fmt.Errorf("pin union at %g: %w", y, err)
		}
	}
	bore, err := disc(ctx, doc, pivotX, pivotY, boreR, leverZ-1, leverZ+leverT+1)
	if err != nil {
		return nil, fmt.Errorf("bore: %w", err)
	}
	return cut(ctx, body, bore)
}

// Bar builds the summing bar, centred on its middle bore.
func Bar(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, barZ0+0.3, barZ1-0.3, box(-2, -24, 2, 24))
	if err != nil {
		return nil, fmt.Errorf("beam: %w", err)
	}
	for _, d := range []struct{ y, r float64 }{{24, noseR}, {-24, noseR}, {0, bossR}} {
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

// Carrier builds the slider under the bar's middle: a block with a driving face at +X and the bar's keyed pivot post.
func Carrier(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, 0, blockT, box(-6, -4, faceX, 4))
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
