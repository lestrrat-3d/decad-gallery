package beartrap

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// The pins are the owner's: printed, keyed so they cannot turn, each with a flat it prints on. A jaw pin goes in from
// the trap's middle, through the inner post, both jaw barrels and the outer post. A foot under its inner end follows
// it into the inner post's keyway and stops at the keyway's blind end, so the pin cannot slide outward. A separate key
// pressed into the outer post's keyway and the pin's slot holds the pin against sliding back by friction. The loop pin
// goes through both lugs and the loop's barrel. A head plate on its -Y end lies against the -Y lug, and a key under the
// pin presses into that lug's blind keyway. The jaws and the loop turn on the pins.
const (
	jawPinR      = 4.5 // the jaw pins
	jawBoreR     = 5.0 // the posts' bores for them, the owner's: a Loose fit
	jawPinFlat   = 3.0 // the +X jaw pin's flat lies at Y = +3: it prints on that face, and its foot's +Y side lies in it
	loopPinR     = 4.0 // the loop pin
	loopPinBoreR = 4.5 // the lugs' bores for it, the owner's: a Loose fit
	loopPinFlat  = 3.5 // the loop pin's flat lies 3.5 mm toward -X from its axis: it prints on that face
	// loopPinY0, loopPinY1 is the loop pin's Y span, head plate excluded. The pin stands 3.35 mm proud of the +Y lug.
	loopPinY0, loopPinY1 = -lugY1 - 0.35, lugY1 + 3.35
	headT                = 2.0 // the loop pin's head plate thickness, outside loopPinY0
	// headFoot is the head plate's bottom. The owner's plate reaches the base's bottom beside a narrow base; ours stops
	// where its inner bottom corner clears the -Y lug's R2 root round by 0.25 mm.
	headFoot = plateT + rootR + 1.6
	// pressGap is a press fit's clearance on each side, from Part clearances: each key presses into its keyway and the
	// jaw keys into the pins' slots too.
	pressGap = 0.05
	// keyEndGap is a foot's or a key's gap to its keyway's blind end: the pin's play along its axis.
	keyEndGap = 0.25
	// keywayEndRound rounds a blind keyway's end corners. keyEndChamfer bevels the foot's and the key's end edges that
	// sit in them; a bevel prints on the pin's flat where a round would hang over the bed.
	keywayEndRound = 1.0
	keyEndChamfer  = 1.0
)

// pressGrow is how far a keyway's sloping side moves sideways to stand pressGap off a side of the given slope (sideways
// change per unit of height).
func pressGrow(slope float64) float64 { return pressGap * math.Sqrt(1+slope*slope) }

// The jaw pin's foot and the jaw keys share a dovetail side in (Y, Z): 3 mm off the axis at the bottom, 1.5 mm 5 mm up,
// where it meets the pin's circle. The foot's other side is the pin's flat plane, so the foot lies on the bed with the
// pin. A key is a full dovetail up to its waist. Above it, inside the pin's slot, its +Y side widens to 1.75 mm at its
// top and its -Y side climbs at 45 degrees, so the slot's roof prints on the pin without support.
const (
	keyBottom    = PivotZ - 9.24 // the feet's and keys' bottoms
	keyWaist     = keyBottom + 5 // where they are narrowest, on the pin's circle
	keyTop       = keyWaist + 2.5
	keyHalfBase  = 3.0
	keyHalfWaist = 1.5
	keyHalfTop   = 1.75 // the key's +Y side at its top
	keyLen       = 3.0  // the foot's and the key's length along X
	keySlotGap   = 0.25 // the pin's slot runs this far past the key's inner end
	// footGrow widens the inner posts' keyways round the foot: 0.34 mm on its flat side, 0.33 mm on its dovetail side.
	footGrow = 0.34
)

// keySlope and keyTopSlope are the key's side slopes below and above its waist.
var keySlope, keyTopSlope = (keyHalfBase - keyHalfWaist) / (keyWaist - keyBottom), (keyHalfTop - keyHalfWaist) / (keyTop - keyWaist)

// jawPinX0, jawPinX1 is the +X jaw pin's span: the inner post's -X face to the outer post's +X face.
var jawPinX0, jawPinX1 = postXs[2], postXs[3] + postW

// BuildJawPin builds the +X jaw pin. The -X pin is the same part turned 180 degrees about Z.
func BuildJawPin(ctx context.Context, doc *decad.Document) *decad.Body {
	pin := extrudeSketch(ctx, doc, jawPinSketch(jawPinX0), 0, jawPinX1-jawPinX0, "jaw pin")
	slot := extrudeSketch(ctx, doc, jawKeySlotSketch(), 0, keyLen+keySlotGap+1, "jaw key slot")
	pin = mustPair(decad.Cut(pin, slot).Do(ctx))
	foot := extrudeSketch(ctx, doc, jawFootSketch(), 0, keyLen, "jaw pin foot")
	xe := jawPinX0 + keyLen
	ends := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: xe, Y: jawPinFlat, Z: keyBottom})).
		Or(decad.EndpointAt(r3.Vec{X: xe, Y: -keyHalfBase, Z: keyBottom}),
			decad.EndpointAt(r3.Vec{X: xe, Y: -(keyHalfWaist - keySlope), Z: keyWaist + 1}))
	foot = mustPair(decad.Chamfer(foot, ends.Exactly(2), units.Millimeters(keyEndChamfer)).Do(ctx))
	pin = mustPair(decad.Union(pin, foot).Do(ctx))
	return verified(ctx, pin, "jaw pin")
}

// jawFootSketch draws the +X jaw pin's foot on the pin's -X end, its normal along +X: from the foot's bottom, run on
// 1 mm into the pin past its waist, between the dovetail side at -Y and the flat's plane at +Y.
func jawFootSketch() *sketch.Sketch {
	return halfDovetailSketch(jawPinX0, keyBottom, keyWaist+1, keyHalfBase, keyHalfWaist-keySlope, jawPinFlat)
}

// jawKeySlotSketch draws the +X jaw pin's slot for its key, its normal along +X: the key's part above its waist, its
// sides moved pressGap off, closing to a peak over the key's top. Its sides run on 1 mm below the waist, out of the
// pin, so the cut leaves no sliver.
func jawKeySlotSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{X: jawPinX1 - keyLen - keySlotGap}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	gp, gn := pressGrow(keyTopSlope), pressGrow(1)
	pos := func(z float64) float64 { return keyHalfWaist + keyTopSlope*(z-keyWaist) + gp }
	neg := func(z float64) float64 { return -keyHalfWaist + (z - keyWaist) - gn }
	z0 := keyWaist - 1
	zp := keyWaist + (2*keyHalfWaist+gp+gn)/(1-keyTopSlope) // where the two sides meet
	a, b, c := s.CreatePoint(neg(z0), z0), s.CreatePoint(pos(z0), z0), s.CreatePoint(pos(zp), zp)
	bottom := s.CreateLine(a, b)
	s.CreateLine(b, c)
	s.CreateLine(c, a)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewHorizontalDistance(o, a, neg(z0)),
		sketch.NewVerticalDistance(o, a, z0), sketch.NewHorizontalDistance(o, b, pos(z0)),
		sketch.NewHorizontalDistance(o, c, pos(zp)), sketch.NewVerticalDistance(o, c, zp))
	return s
}

// BuildJawKey builds the +X jaw pin's key, in place in the outer post.
func BuildJawKey(ctx context.Context, doc *decad.Document) *decad.Body {
	return verified(ctx, extrudeSketch(ctx, doc, jawKeySketch(), 0, keyLen, "jaw key"), "jaw key")
}

// jawKeySketch draws the +X jaw key's section on its -X face, its normal along +X.
func jawKeySketch() *sketch.Sketch {
	s := newSketch(r3.Vec{X: jawPinX1 - keyLen}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	topNeg := -keyHalfWaist + (keyTop - keyWaist) // the 45 degree side's top
	pts := [][2]float64{{-keyHalfBase, keyBottom}, {keyHalfBase, keyBottom}, {keyHalfWaist, keyWaist},
		{keyHalfTop, keyTop}, {topNeg, keyTop}, {-keyHalfWaist, keyWaist}}
	ps := make([]*sketch.Point, len(pts))
	for i, p := range pts {
		ps[i] = s.CreatePoint(p[0], p[1])
	}
	lines := make([]*sketch.Line, len(ps))
	for i := range ps {
		lines[i] = s.CreateLine(ps[i], ps[(i+1)%len(ps)])
	}
	s.AddConstraint(sketch.NewHorizontal(lines[0]), sketch.NewHorizontal(lines[3]))
	for i, p := range ps {
		s.AddConstraint(sketch.NewHorizontalDistance(o, p, pts[i][0]))
		if i != 1 && i != 4 {
			s.AddConstraint(sketch.NewVerticalDistance(o, p, pts[i][1]))
		}
	}
	return s
}

// jawPinSketch draws the jaw pin's section on the plane X = x, its normal along +X: the R4.5 circle about the pivot cut
// by the flat at Y = +3.
func jawPinSketch(x float64) *sketch.Sketch {
	s := newSketch(r3.Vec{X: x}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	flatZ := math.Sqrt(jawPinR*jawPinR - jawPinFlat*jawPinFlat)
	center := s.CreatePoint(0, PivotZ)
	f0, f1 := s.CreatePoint(jawPinFlat, PivotZ-flatZ), s.CreatePoint(jawPinFlat, PivotZ+flatZ)
	flat := s.CreateLine(f0, f1)
	arc := s.CreateArc(center, f1, f0)
	s.AddConstraint(sketch.NewHorizontalDistance(o, center, 0), sketch.NewVerticalDistance(o, center, PivotZ),
		sketch.NewVertical(flat), sketch.NewHorizontalDistance(o, f0, jawPinFlat), sketch.NewRadius(arc, jawPinR))
	return s
}

// dovetailSketch draws a trapezoid on the plane X = x, its normal along +X: half width h0 at height z0, h1 at z1.
func dovetailSketch(x, z0, z1, h0, h1 float64) *sketch.Sketch {
	s := newSketch(r3.Vec{X: x}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	a, b := s.CreatePoint(-h0, z0), s.CreatePoint(h0, z0)
	c, d := s.CreatePoint(h1, z1), s.CreatePoint(-h1, z1)
	bottom, top := s.CreateLine(a, b), s.CreateLine(c, d)
	s.CreateLine(b, c)
	s.CreateLine(d, a)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewHorizontal(top),
		sketch.NewHorizontalDistance(o, a, -h0), sketch.NewVerticalDistance(o, a, z0),
		sketch.NewHorizontalDistance(o, b, h0), sketch.NewHorizontalDistance(o, c, h1),
		sketch.NewHorizontalDistance(o, d, -h1), sketch.NewVerticalDistance(o, c, z1))
	return s
}

// halfDovetailSketch draws a quadrilateral on the plane X = x, its normal along +X: a sloping side at -Y from -h0 at
// height z0 to -h1 at z1, and a straight side at Y = yPos.
func halfDovetailSketch(x, z0, z1, h0, h1, yPos float64) *sketch.Sketch {
	s := newSketch(r3.Vec{X: x}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	a, b := s.CreatePoint(-h0, z0), s.CreatePoint(yPos, z0)
	c, d := s.CreatePoint(yPos, z1), s.CreatePoint(-h1, z1)
	bottom, side, top := s.CreateLine(a, b), s.CreateLine(b, c), s.CreateLine(c, d)
	s.CreateLine(d, a)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewVertical(side), sketch.NewHorizontal(top),
		sketch.NewHorizontalDistance(o, a, -h0), sketch.NewVerticalDistance(o, a, z0),
		sketch.NewHorizontalDistance(o, b, yPos), sketch.NewHorizontalDistance(o, d, -h1),
		sketch.NewVerticalDistance(o, d, z1))
	return s
}

// keywayTop is where the jaw keyways' sides stop, inside the bore.
const keywayTop = keyWaist + 1

// jawKeywayTools are what the jaw posts lose under their bores. Each inner post's keyway takes the foot, footGrow
// round it and 0.25 mm under it, from the post's middle-side face to a blind end keyEndGap past the foot, its end
// corners rounded. Each outer post's keyway takes the key with pressGap on its sides, right through the post.
func jawKeywayTools(ctx context.Context, doc *decad.Document) []*decad.Body {
	x0 := postXs[2] - 1
	xe := jawPinX0 + keyLen + keyEndGap
	inner := extrudeSketch(ctx, doc, innerKeywaySketch(x0), 0, xe-x0, "inner jaw keyway")
	z0 := keyBottom - .25
	inner = roundKeywayEnd(ctx, inner,
		r3.Vec{X: xe, Y: -footHalf(z0), Z: z0}, r3.Vec{X: xe, Y: -footHalf(keywayTop), Z: keywayTop},
		r3.Vec{X: xe, Y: jawPinFlat + footGrow, Z: z0})
	outer := extrudeSketch(ctx, doc, outerKeywaySketch(postXs[3]-1), 0, postW+2, "outer jaw keyway")
	half := mustPair(r3.Rotation(r3.Vec{Z: 1}, units.Degrees(180)))
	tools := []*decad.Body{inner, outer}
	for _, b := range []*decad.Body{inner, outer} {
		tools = append(tools, mustPair(decad.Transform(mustPair(decad.Copy(b).Do(ctx)), half).Do(ctx)))
	}
	return tools
}

// innerKeywaySketch draws the +X inner post's keyway section on the plane X = x, its normal along +X.
func innerKeywaySketch(x float64) *sketch.Sketch {
	z0 := keyBottom - .25
	return halfDovetailSketch(x, z0, keywayTop, footHalf(z0), footHalf(keywayTop), jawPinFlat+footGrow)
}

// footHalf is the inner keyway's dovetail side's distance from the pivot at height z.
func footHalf(z float64) float64 { return keyHalfBase + footGrow - keySlope*(z-keyBottom) }

// outerKeywaySketch draws the +X outer post's keyway section on the plane X = x, its normal along +X.
func outerKeywaySketch(x float64) *sketch.Sketch {
	z0 := keyBottom - .25
	half := func(z float64) float64 { return keyHalfBase + pressGrow(keySlope) - keySlope*(z-keyBottom) }
	return dovetailSketch(x, z0, keywayTop, half(z0), half(keywayTop))
}

// BuildLoopPin builds the loop pin: the R4 pin with its flat, the head plate on its -Y end and the key under it.
func BuildLoopPin(ctx context.Context, doc *decad.Document) *decad.Body {
	pin := extrudeSketch(ctx, doc, loopPinSketch(loopPinY1), 0, loopPinY1-loopPinY0, "loop pin")
	head := extrudeSketch(ctx, doc, lugSketch(loopPinY0, headFoot), 0, headT, "loop pin head")
	pin = mustPair(decad.Union(pin, head).Do(ctx))
	// The key is drawn 0.5 mm past the flat's plane and trimmed back to it with the head plate.
	x0, ye, zb := LoopHinge.X-loopPinFlat-.5, loopPinY0+loopKeyLen, keywayFloor+.25
	key := extrudeSketch(ctx, doc, loopKeySketch(ye, x0, 0, zb), 0, loopKeyLen-.01, "loop pin key")
	// The -X end edge takes the extra 0.5 mm, so after the trim both end bevels are keyEndChamfer.
	side := decad.Edges(decad.EndpointAt(r3.Vec{X: loopKeySide(zb, 0), Y: ye, Z: zb}),
		decad.EndpointAt(r3.Vec{X: loopKeySide(loopKeyTop, 0), Y: ye, Z: loopKeyTop}))
	key = mustPair(decad.Chamfer(key, side.Exactly(1), units.Millimeters(keyEndChamfer)).Do(ctx))
	flat := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: x0, Y: ye, Z: zb}))
	key = mustPair(decad.Chamfer(key, flat.Exactly(1), units.Millimeters(keyEndChamfer+.5)).Do(ctx))
	pin = mustPair(decad.Union(pin, key).Do(ctx))
	// The pin prints lying on its flat, so the head plate and the key stop at the flat's plane too.
	trim := box(ctx, doc, r3.Vec{X: lugX0 - 1, Y: loopPinY0 - headT - 1, Z: plateT},
		r3.Vec{X: LoopHinge.X - loopPinFlat, Y: ye + 1, Z: LoopHinge.Z + 10}, "loop pin trim")
	pin = mustPair(decad.Cut(pin, trim).Do(ctx))
	return verified(ctx, pin, "loop pin")
}

// The loop pin's key sits under the pin, 5 mm long from the pin's -Y end. Its -X side is the flat's plane, so it lies
// on the bed with the pin. Its +X side slopes from 4 mm off the axis at the plate's top to 2 mm where it meets the
// pin's circle. The owner's key stands on the plate; this one stops 0.25 mm above its keyway's floor.
const (
	loopKeyHalfBase = 4.0
	loopKeyHalfTop  = 2.0
	loopKeyLen      = 5.0
	// keywayFloor is the loop pin keyway's floor, 0.25 mm over the plate's top; the key stops 0.25 mm above it.
	keywayFloor = plateT + 0.25
	// loopKeyTop is the key's and the keyway's top, on the flat's plane inside the pin and inside the bore.
	loopKeyTop = 17.7
)

// loopKeySlope is the key's +X side slope, and loopKeyHalf the side's distance from the hinge's X at height z.
var loopKeySlope = (loopKeyHalfBase - loopKeyHalfTop) / (LoopHinge.Z - math.Sqrt(loopPinR*loopPinR-loopKeyHalfTop*loopKeyHalfTop) - plateT)

func loopKeyHalf(z float64) float64 { return loopKeyHalfBase - loopKeySlope*(z-plateT) }

// loopKeySide is the X of the key's sloping side at height z, moved gap off it.
func loopKeySide(z, gap float64) float64 {
	return LoopHinge.X + loopKeyHalf(z) + gap*math.Sqrt(1+loopKeySlope*loopKeySlope)
}

// loopKeywayTool is what the -Y lug loses under its bore: the key with pressGap on its sides, down to the plate's
// keywayFloor, from beyond the lug's outer root round to a blind end keyEndGap past the key, its end corners rounded.
func loopKeywayTool(ctx context.Context, doc *decad.Document) *decad.Body {
	y0 := -lugY1 - rootR - 1
	ye := loopPinY0 + loopKeyLen + keyEndGap
	x0 := LoopHinge.X - loopPinFlat - pressGap
	tool := extrudeSketch(ctx, doc, loopKeySketch(ye, x0, pressGap, keywayFloor), 0, ye-y0, "loop pin keyway")
	return roundKeywayEnd(ctx, tool,
		r3.Vec{X: loopKeySide(keywayFloor, pressGap), Y: ye, Z: keywayFloor},
		r3.Vec{X: loopKeySide(loopKeyTop, pressGap), Y: ye, Z: loopKeyTop}, r3.Vec{X: x0, Y: ye, Z: keywayFloor})
}

// roundKeywayEnd rounds a blind keyway tool's two end side edges keywayEndRound: the sloping edge from slope0 to
// slope1, then the vertical edge through upright. Decad rounds a sloping edge only on the plain prism and on its own,
// so the sloping edge goes first, in a call of its own.
func roundKeywayEnd(ctx context.Context, tool *decad.Body, slope0, slope1, upright r3.Vec) *decad.Body {
	r := units.Millimeters(keywayEndRound)
	sloping := decad.Edges(decad.EndpointAt(slope0), decad.EndpointAt(slope1))
	tool = mustPair(decad.Fillet(tool, sloping.Exactly(1), r).Do(ctx))
	vertical := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(upright))
	return mustPair(decad.Fillet(tool, vertical.Exactly(1), r).Do(ctx))
}

// loopKeySketch draws the loop pin's key on the plane Y = y, its normal along -Y: its -X side at x0, its sloping side
// moved gap off, cut off at bottom. Decad rounds the keyway's sloping end edge only when the end lies on the sketch's
// own plane and the sketch's U runs along X, so the key and the keyway are drawn from their +Y ends.
func loopKeySketch(y, x0, gap, bottom float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Y: y}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	a, b := s.CreatePoint(x0, bottom), s.CreatePoint(loopKeySide(bottom, gap), bottom)
	c, d := s.CreatePoint(loopKeySide(loopKeyTop, gap), loopKeyTop), s.CreatePoint(x0, loopKeyTop)
	ab, cd, da := s.CreateLine(a, b), s.CreateLine(c, d), s.CreateLine(d, a)
	s.CreateLine(b, c)
	s.AddConstraint(sketch.NewHorizontal(ab), sketch.NewHorizontal(cd), sketch.NewVertical(da),
		sketch.NewHorizontalDistance(o, a, x0), sketch.NewVerticalDistance(o, a, bottom),
		sketch.NewHorizontalDistance(o, b, loopKeySide(bottom, gap)),
		sketch.NewHorizontalDistance(o, c, loopKeySide(loopKeyTop, gap)), sketch.NewVerticalDistance(o, c, loopKeyTop))
	return s
}

// loopPinSketch draws the loop pin's section on the plane Y = y, its normal along -Y: the R4 circle about the hinge
// cut by the flat 3.5 mm toward -X.
func loopPinSketch(y float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Y: y}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	hx, hz := LoopHinge.X, LoopHinge.Z
	flatZ := math.Sqrt(loopPinR*loopPinR - loopPinFlat*loopPinFlat)
	center := s.CreatePoint(hx, hz)
	f0, f1 := s.CreatePoint(hx-loopPinFlat, hz-flatZ), s.CreatePoint(hx-loopPinFlat, hz+flatZ)
	flat := s.CreateLine(f1, f0)
	arc := s.CreateArc(center, f0, f1)
	s.AddConstraint(sketch.NewHorizontalDistance(o, center, hx), sketch.NewVerticalDistance(o, center, hz),
		sketch.NewVertical(flat), sketch.NewHorizontalDistance(o, f0, hx-loopPinFlat), sketch.NewRadius(arc, loopPinR))
	return s
}
