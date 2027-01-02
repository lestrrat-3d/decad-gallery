package nandgate

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// The latch's heights and widths. The crank and the finger lie in one layer over the slider, and the button covers them.
const (
	latchHalf    = 12.85 // half the latch's width
	wallIn       = 11.25 // its side walls' inner faces
	wallOut      = 12.65 // and their outer ones, inside the plate's edge
	ledgeIn      = 9.7   // the ledges the button slides on
	buttonHalf   = wallIn - gap
	buttonX0     = -57.0 // the button's wide part
	buttonX1     = -2.5
	buttonEnd    = -81.0
	tailHalf     = 7.0 // half the pad that sticks out to be pressed
	latchX0      = -80.0
	latchSliderH = sliderH - 0.01
	latchLug     = nextX - (latchHook + linkSpan - inputHook) // its slider's stop lug, in the frame of a module in its place

	swingZ      = 6.35 // the crank's and the finger's undersides
	swingT      = 3.0
	seatZ       = swingZ - gap
	seatR       = 4.4
	swingR      = 2.6 // their posts
	swingB      = swingR + gap
	buttonZ     = 10.75 // the button's underside, clear of the rounds at the pins' roots
	slotDeep    = 4.0
	buttonT     = 6.25
	buttonBevel = 1.7
	buttonHi    = buttonZ + buttonT
	swingPin    = 1.0 // the rounds at the roots of the crank's and the finger's pins

	returnX   = -54.0 // the return band's post on the button
	returnY   = -7.6
	returnR   = 2.2
	returnV   = 0.8   // the round at its root
	anchorX   = -74.5 // and the band's pin on the base
	anchorTop = 1.8   // the pad it stands on, which deepens its slot
	anchorPad = bladeX + pressGap + 2
	clipHalf  = 5.0 // half a button clip's length

	// The base stops the button at both ends of its travel, before its slots would stop on the pins.
	stopPlay = 0.15
	outStop  = buttonX0 - stopPlay
	inStop   = returnX + returnR + pressFull + stopPlay
)

// ButtonCut is a height at which a cut through the button shows both its slots.
const ButtonCut = buttonZ + slotDeep - 1

// ButtonUnderside is the height of the seated button's underside.
const ButtonUnderside = buttonZ

// LatchSlider builds the part that moves the gate's input: the link's windows toward +X, as on an output carriage, and
// a pin up into the crank's fork.
func LatchSlider(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		neck = crankX + seatR + gap + 0.3 // clear of the crank's seat and the cone at its root
		side = crankY + seatR + gap + 0.3
		tail = sliderPinX - 4.8
		root = 0.6
	)
	const end = latchHook + windowsEnd
	body, err := windowed(ctx, doc, []vertex{{tail, side, 1}, {neck, side, 0.5}, {neck, -5, 1}, {end, -5, 1},
		{end, 5, 1}, {tail, 5, 1}}, latchSliderH, latchHook, 1, windowY+0.01, false)
	if err != nil {
		return nil, err
	}
	return apply(ctx, doc, body, upPin(sliderPinX, sliderPinY, latchSliderH, swingZ+swingT-gap-gap, root).join, footHole(latchFootX, false).cut)
}

// upPin is a driving pin that stands on a face at height z, up to top, with a round of radius r at its root.
func upPin(x, y, z, top, r float64) turned {
	rx, rz := run10(r)
	return turned{"pin", x, y, []step{
		line(0, z-sunk), line(pinR+footOf(r), z-sunk), line(pinR+footOf(r), z),
		{r: pinR + rx, z: z + rz, arc: true, cr: pinR + r, cz: z + r, cw: true},
		line(pinR, z+r), line(pinR, top), line(0, top),
	}}
}

// swingBore is the hole a crank or finger turns on, opened at the bottom clear of its post's root.
func swingBore() turned {
	const open = 0.7
	return turned{"bore", 0, 0, []step{
		line(0, -1), line(swingB+open+1, -1), line(swingB, open), line(swingB, swingT+1), line(0, swingT+1),
	}}
}

// Crank builds the crank with its underside at z = 0, its post's axis at the origin and its fork straight along +Y.
func Crank(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	half := pinR + gap
	reach := math.Hypot(stroke/2, forkY)
	s, c := math.Sincos(camLead)
	px, py := camR*s, camR*c
	body, err := shape{name: "arm", to: swingT, outlines: allRounded([]vertex{{-4.3, 0, 0}, {4.3, 0, 0}, {4.3, py - 3, 1}, {px, py - 3, 0},
		{px, py + 3, 0}, {3.3, reach + half + 2, 0}, {-4.3, reach + half + 2, 1}})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	return apply(ctx, doc, body,
		shape{name: "boss and tip", to: swingT, outlines: [][]step{circle(0, 0, seatR), circle(px, py, 3)}}.join,
		upPin(px, py, swingT, buttonZ+slotDeep-gap-swingZ, swingPin).join,
		shape{name: "fork", from: -1, to: swingT + 1, outlines: allRounded([]vertex{{-half, forkY - half, 1}, {half, forkY - half, 1},
			{half, reach + half, 1}, {-half, reach + half, 1}})}.cut,
		swingBore().cut)
}

// Finger builds the finger with its underside at z = 0, its post's axis at the origin and its pin on +X.
func Finger(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	wide, narrow := gusset(2, seatR)
	body, err := shape{name: "arm", to: swingT, outlines: allRounded([]vertex{{0, -wide.x, 0}, {wide.y, -wide.x, 0}, {narrow.y, -narrow.x, 0},
		{fingerL, -2, 0}, {fingerL, 2, 0}, {narrow.y, narrow.x, 0}, {wide.y, wide.x, 0}, {0, wide.x, 0}})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	return apply(ctx, doc, body,
		shape{name: "boss and tip", to: swingT, outlines: [][]step{circle(0, 0, seatR), circle(fingerL, 0, 2.95)}}.join,
		upPin(fingerL, 0, swingT, buttonZ+slotDeep-gap-swingZ, 0.9).join,
		swingBore().cut)
}

// grown places a drawn line of the track on the button, moves its edges by trackR and rounds its corners: solid outside
// the line for the track's wall, inside it for the heart.
func grown(drawn []point, solidInside bool) []vertex {
	n := len(drawn)
	p := make([]point, n)
	area := 0.0
	for i, q := range drawn {
		p[i] = point{fingerPinX - (q[0] + trackZero), q[1] + trackShift}
	}
	for i, a := range p {
		b := p[(i+1)%n]
		area += a[0]*b[1] - b[0]*a[1]
	}
	if area < 0 {
		slices.Reverse(p)
	}
	off := -trackR
	if solidInside {
		off = trackR
	}
	out := make([]vertex, n)
	for i, b := range p {
		a, c := p[(i+n-1)%n], p[(i+1)%n]
		ux, uy := unit(b[0]-a[0], b[1]-a[1])
		wx, wy := unit(c[0]-b[0], c[1]-b[1])
		turn := ux*wy - uy*wx
		k := math.Tan(math.Atan2(turn, ux*wx+uy*wy) / 2)
		out[i] = vertex{b[0] + off*(uy+k*ux), b[1] + off*(-ux+k*uy), 2 * trackR}
		if (turn > 0) == solidInside {
			out[i].r = trackR
		}
	}
	return out
}

// camSlot is the cam slot's outline on the button.
func camSlot() []vertex {
	const half, end = pinR + gap, pinR + gap - 0.05
	p := cam()
	ux, uy := unit(p.corner[0]-p.start[0], p.corner[1]-p.start[1])
	at := func(q point, along, across, r float64) vertex {
		return vertex{crankX + q[0] + along*ux - across*uy, crankY + q[1] + along*uy + across*ux, r}
	}
	// The middle line turns right into its straight run, so its left side is the outside of the bend. The two edges of
	// each side meet on the line that halves the turn.
	k := half * math.Tan(math.Atan2(-uy, -ux)/2)
	last, y := crankX+p.end[0]-half, crankY+p.end[1]
	return []vertex{
		at(p.start, -half, half, end), at(p.start, -half, -half, end),
		at(p.corner, -k, -half, camBend-half), {last, y + half, end}, {last, y - half, end},
		at(p.corner, k, half, camBend+half),
	}
}

// Button builds the button where it stands when out. Its cam slot and its track open downward. It prints on its top.
func Button(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const deep = buttonZ + slotDeep
	body, err := shape{name: "plate", from: buttonZ, to: buttonHi, outlines: allRounded([]vertex{{buttonX0, -buttonHalf, 0.8}, {buttonX1, -buttonHalf, 0.8},
		{buttonX1, buttonHalf, 0.8}, {buttonX0, buttonHalf, 0.8}, {buttonX0, tailHalf, 1}, {buttonEnd, tailHalf, 2}, {buttonEnd, -tailHalf, 2}, {buttonX0, -tailHalf, 1}})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	if body, err = chamfered(ctx, body, buttonHi); err != nil {
		return nil, err
	}
	// The clips hook over deep bevels along the wide part, so that they end level with the links.
	const eave = buttonHi - buttonBevel - 1 // the bevels start 1 outside the button
	bevel := []vertex{{buttonHalf + 1, eave, 0}, {buttonHalf + 1, buttonHi + 1, 0}, {buttonHalf - buttonBevel - 1, buttonHi + 1, 0}}
	rx, rz := run10(returnV)
	return apply(ctx, doc, body,
		shape{name: "bevels", on: onSide, from: buttonEnd - 1, to: buttonX1 + 1, outlines: allRounded(bevel, facing(-1, bevel))}.cut,
		shape{name: "cam slot and track", from: buttonZ - 1, to: deep, outlines: allRounded(camSlot(), grown(track, false)),
			holes: allRounded(grown(heart, true))}.cut,
		turned{"band post", returnX, returnY, []step{
			line(0, 0.6), line(returnR, 0.6), {r: returnR, z: buttonZ - returnV, arc: true, cr: returnR + returnV, cz: buttonZ - returnV, cw: true},
			line(returnR+rx, buttonZ-rz), line(returnR+footOf(returnV), buttonZ), line(returnR+footOf(returnV), buttonZ+sunk), line(0, buttonZ+sunk),
		}}.join)
}

// LatchBase builds the latch's base. It is drawn where it stands behind the lane of input A in a module's own frame, so
// that it shares the module's joint.
func LatchBase(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		x, y   = latchLug, laneA // the slider's stop lug
		walls  = 17.5            // the side walls' end, short of the clips' arms
		wallHi = buttonHi
		guides = plateX2 - latchLug - 0.5
	)
	shifted := func(o []vertex) []vertex {
		o = slices.Clone(o)
		for i := range o {
			o[i].x += x
			o[i].y += y
		}
		return o
	}
	raise := func(name string, top float64, outlines ...[]vertex) shape {
		for i, o := range outlines {
			outlines[i] = shifted(o)
		}
		return shape{name: name, from: -1, to: top, outlines: allRounded(outlines...)}
	}
	// The slits beside the two clip arms are part of the outline. The arms' outer sides have room to spring, and so has
	// the plate beyond them.
	const (
		backR      = clipBack / 2
		armA, armB = clipOut, 2*laneA - clipOut // the sides the two arms' ridges are on
	)
	body, err := shape{name: "plate", from: -plateT, outlines: allRounded([]vertex{{x + latchX0, y - latchHalf, 1}, {clipRoot, y - latchHalf, 0},
		{clipRoot, clipIn, 1}, {clipEnd, clipIn, 0}, {clipEnd, armA, 0}, {clipRoot, armA, backR},
		{clipRoot, armA + clipBack, backR}, {plateX2, armA + clipBack, 0}, {plateX2, armB - clipBack, 0}, {clipRoot, armB - clipBack, backR},
		{clipRoot, armB, backR}, {clipEnd, armB, 0}, {clipEnd, 2*laneA - clipIn, 0}, {clipRoot, 2*laneA - clipIn, 1},
		{clipRoot, y + latchHalf, 0}, {x + latchX0, y + latchHalf, 1}})}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	swingPost := func(name string, px, py float64) turned {
		ox, oz := run10(topRoot)
		// A 45 degree cone at the root, which goes on into the plate, so that it crosses the plate's face and does
		// not end on it.
		return turned{name, x + px, y + py, []step{
			line(0, -sunk), line(seatR+outRoot+0.2, -sunk), line(seatR+outRoot+0.2, -0.2),
			line(seatR, outRoot), line(seatR, seatZ), line(swingR+footOf(topRoot), seatZ),
			{r: swingR + ox, z: seatZ + oz, arc: true, cr: swingR + topRoot, cz: seatZ + topRoot, cw: true},
			line(swingR, seatZ+topRoot), line(swingR, swingZ+swingT), line(0, swingZ+swingT),
		}}
	}
	// The side walls are in pieces, with a sprung clip between each two, and ledges inside them.
	clips := []float64{-32, -8}
	var sideWalls, ledges [][]vertex
	for _, side := range []float64{1, -1} {
		from := -56.0
		for i := range len(clips) + 1 {
			to := walls
			if i < len(clips) {
				to = clips[i] - clipHalf - 1
			}
			wall := box(from, wallIn, to, wallOut)
			if side > 0 && i == 0 { // its end turns in behind the button's wide part and stops it there
				wall = []vertex{{outStop - 2.6, tailHalf + gap, round}, {outStop, tailHalf + gap, round}, {outStop, wallIn, round}, {to, wallIn, 0},
					{to, wallOut, 0}, {outStop - 2.6, wallOut, 0}}
			}
			sideWalls = append(sideWalls, flipY(side, wall))
			ledge := box(from, ledgeIn, to, wallIn+0.5)
			if i == 0 { // it runs into the end stop at 45 degrees
				ledge = []vertex{{outStop - 0.8, ledgeIn - 1.8, 0}, {outStop + 1, ledgeIn, 0}, {to, ledgeIn, 0}, {to, wallIn + 0.5, 0},
					{outStop - 0.8, wallIn + 0.5, 0}}
			}
			if side > 0 || i > 0 { // the return band's post passes where the first ledge on -Y would be
				ledges = append(ledges, flipY(side, ledge))
			}
			if i < len(clips) {
				from = clips[i] + clipHalf + 1
			}
		}
	}
	features := []feature{
		// The joint comes first, while the plate is still held finely enough for the clips' ridges.
		clipsLowered(box(plateX2, clipIn-1, clipEnd+2, clipOut+1), box(plateX2, armB-1, clipEnd+2, 2*laneA-clipIn+1)).cut,
		clipRidges(armSide{armA, 1}, armSide{armB, -1}).join,
		sideBevels(x+latchX0, clipRoot-1, y, latchHalf).cut,
		swingPost("crank post", crankX, crankY).join,
		swingPost("finger post", fingerX, trackShift).join,
		raise("slider guides and stop", wallTop, []vertex{{5, 5.35, 1}, {guides, 5.35, 0}, {guides, 7.7, 0}, {5, 7.7, 0}},
			[]vertex{{5, -7.7, 0}, {guides, -7.7, 0}, {guides, -5.35, 0}, {5, -5.35, 1}},
			[]vertex{{inStop, returnY - 2.2, round}, {inStop + 3, returnY - 2.2, round}, {inStop + 3, returnY + 2.2, round},
				{inStop, returnY + 2.2, round}}).join,
		shape{name: "band pin pad", from: -sunk, to: anchorTop, outlines: [][]step{circle(x+anchorX, y+returnY, anchorPad)}}.join,
		raise("side walls", wallHi, sideWalls...).join,
		raise("ledges", buttonZ-gap, ledges...).join,
	}
	for _, clip := range clips {
		features = append(features, buttonClips(x+clip, y).join)
	}
	return apply(ctx, doc, body, append(features, joinSockets(y).cut, bandSlots(anchorTop, vertex{x: x + anchorX, y: y + returnY}).cut,
		footTrack(x+latchFootX, x+latchFootX+stroke, y).cut)...)
}

// sideBevels cuts the plate's two long sides at both faces, from x0 to x1. They stop short of the clips' arms, which take
// the place of the sides there.
func sideBevels(x0, x1, y, half float64) shape {
	var outlines [][]step
	for _, side := range []float64{1, -1} {
		for _, z := range []struct{ face, up float64 }{{0, 1}, {-plateT, -1}} {
			o := []vertex{{half - edgeCut - 1, z.face + z.up, 0}, {half + 0.5, z.face - z.up*(edgeCut+0.5), 0}, {half + 0.5, z.face + z.up, 0}}
			if z.up < 0 {
				slices.Reverse(o)
			}
			outlines = append(outlines, rounded(across(y, facing(side, o))))
		}
	}
	return shape{name: "side bevels", on: onSide, from: x0 - 1, to: x1, outlines: outlines}
}

// buttonClips are two sprung pieces of the side walls, at x, whose barbs reach over the button's bevelled top edges.
func buttonClips(x, y float64) shape {
	const (
		tip  = wallIn - 1.2    // the barb's reach
		tipZ = buttonHi - 0.35 // its underside runs 0.35 from the button's bevel
		top  = buttonHi + 0.5  // level with the link
		root = 0.8
		in   = wallIn - tip
	)
	clip := []vertex{{wallIn - root, -1, 0}, {wallOut, -1, 0},
		{wallOut, top, 0}, {tip + top - tipZ, top, 0}, {tip, tipZ, 0}, {wallIn, tipZ - in, 0},
		{wallIn, root, 0}, {wallIn - root, 0, 0}}
	return shape{name: "button clips", on: onSide, from: x - clipHalf, to: x + clipHalf,
		outlines: allRounded(across(y, clip), across(y, facing(-1, clip)))}
}

// latchParts lists the parts of the latch numbered n on the given input lane of the module that stands at at.
func latchParts(l Latch, n int, at r3.Vec, lane float64) []Placement {
	var out []Placement
	x, y := at.X-nextX, at.Y+lane
	add := func(part, source, container string, t r3.Transform) {
		out = append(out, Placement{fmt.Sprintf("%s %d", part, n), source, container, t})
	}
	turn := func(a, px, py, z float64) r3.Transform {
		t, _ := r3.Rotation(r3.Vec{Z: 1}, units.Radians(a))
		t, _ = t.Then(shiftBy(x+latchLug+px, y+py, z))
		return t
	}
	add("latch base", "latch base", LatchBasesContainerName, shiftBy(x, y-laneA, 0))
	add("latch slider", "latch slider", LatchSlidersContainerName, shiftBy(x+latchLug+l.Slide, y, gap))
	add("crank", "crank", CranksContainerName, turn(-forkAngle(l.Slide), crankX, crankY, swingZ))
	add("finger", "finger", FingersContainerName, turn(math.Asin(l.Finger/fingerL), fingerX, trackShift, swingZ))
	add("button", "button", ButtonsContainerName, shiftBy(x+latchLug+l.Press, y, 0))
	add("latch band pin", "band pin", BandPinsContainerName, shiftBy(x+latchLug+anchorX, y+returnY, anchorTop+pressGap))
	add("latch slider pin", "foot pin", FootPinsContainerName, shiftBy(x+latchLug+l.Slide+latchFootX, y, 0))
	return out
}
