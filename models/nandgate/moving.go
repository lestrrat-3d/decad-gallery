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
	body, err := shape{name: "arm", from: leverZ, to: leverHi, outlines: allRounded(outline)}.body(ctx, doc)
	if err != nil {
		return nil, err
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
	return apply(ctx, doc, body,
		// The hub reaches below the arm, so that the short pin's root clears the seat.
		turned{"hub", pivotX, 0, []step{line(0, hubZ), line(hubR, hubZ), line(hubR, leverZ), line(bossR, leverZ),
			line(bossR, leverHi), line(0, leverHi)}}.join,
		turned{"short pin", pivotX, armIn, drive}.join,
		outerPin(turned{"long pin", pivotX, -armOut, drive}),
		outerPin(turned{"band pin", pivotX, armOut, hold}),
		shape{name: "bore", from: hubZ - 1, to: leverHi + 1, outlines: [][]step{circle(pivotX, 0, boreR)}}.cut)
}

// outerPin joins a pin near the arm's end. Its root is cut off first, just short of that end, so the arm keeps its own.
func outerPin(pin turned) feature {
	return func(ctx context.Context, doc *decad.Document, body *decad.Body) (*decad.Body, error) {
		side := math.Copysign(1, pin.y)
		past := shape{name: "arm end", from: leverZ - pinRoot - 0.5, to: leverHi + 1,
			outlines: allRounded(flipY(side, box(pivotX-armW-1, armEnd-0.1, pivotX+armW+1, armEnd+5)))}
		added, err := pin.body(ctx, doc)
		if err != nil {
			return nil, err
		}
		if added, err = past.cut(ctx, doc, added); err != nil {
			return nil, err
		}
		if body, err = decad.Union(body, added).Do(ctx); err != nil {
			return nil, fmt.Errorf("join %s: %w", pin.name, err)
		}
		return body, nil
	}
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
	body, err := shape{name: "beam", from: barZ0 + 0.3, to: barZ1 - 0.3, outlines: allRounded([]vertex{
		{-2, -laneA, 0}, {2, -laneA, 0}, {2, -9.5, 0}, {2.5, -narrow.y, 0}, {wide.x, -wide.y, 0}, {wide.x, wide.y, 0}, {2.5, narrow.y, 0},
		{2, 9.5, 0}, {2, laneA, 0}, {-2, laneA, 0}, {-2, 9.5, 0}, {-2.5, narrow.y, 0}, {-wide.x, wide.y, 0}, {-wide.x, -wide.y, 0},
		{-2.5, -narrow.y, 0}, {-2, -9.5, 0},
	})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	return apply(ctx, doc, body,
		shape{name: "bosses", from: barZ0, to: barZ1, outlines: [][]step{circle(0, laneA, noseR), circle(0, -laneA, noseR), circle(0, 0, bossR)}}.join,
		shape{name: "bore", from: barZ0 - 1, to: barZ1 + 1, outlines: [][]step{circle(0, 0, boreR)}}.cut)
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
	body, err := shape{name: "block", to: blockT, outlines: allRounded([]vertex{
		{tailX, -4, 1}, {0, -4, 0.5}, {0, -wingY, 1}, {tip, -wingY, 1.3}, {tip, -forkY0, 1}, {forkX, -forkY0, 1},
		{forkX, forkY0, 1}, {tip, forkY0, 1}, {tip, wingY, 1.3}, {0, wingY, 1}, {0, 4, 0.5}, {tailX, 4, 1},
	})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	pad := []vertex{{padBack, forkY0 + 0.3, round}, {faceX, forkY0 + 0.3, round}, {faceX, wingY - 0.5, round}, {padBack, wingY - 0.5, round}}
	// The post's height is measured in the gate, where the carrier's underside is at z = gap.
	const top, held = blockT + gap, barZ1
	x, z := run10(carrierPinRoot)
	features := []feature{
		shape{name: "pads", from: blockT - 1, to: padTop, outlines: allRounded(pad, flipY(-1, pad))}.join,
		shape{name: "groove", from: -1, to: grooveZ, outlines: allRounded([]vertex{{-11, -groove, round}, {forkX + 1, -groove, 0},
			{forkX + 1, groove, 0}, {-11, groove, round}})}.cut,
		turned{"post", 0, 0, []step{
			line(0, top-gap-sunk),
			line(pivotR+footOf(carrierPinRoot), top-gap-sunk),
			line(pivotR+footOf(carrierPinRoot), top-gap),
			{r: pivotR + x, z: top - gap + z, arc: true, cr: pivotR + carrierPinRoot, cz: top - gap + carrierPinRoot, cw: true},
			line(pivotR, top-gap+carrierPinRoot),
			line(pivotR, held+postOver-gap),
			line(0, held+postOver-gap),
		}}.join,
	}
	features = append(features, keySlots(0, pivotR, held-gap)...)
	return apply(ctx, doc, body, append(features, footHole(carrierFootX, false).cut)...)
}
