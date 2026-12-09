package beartrap

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// The pins are the owner's: printed, keyed so they cannot turn, each with a flat. A jaw pin passes through the outer
// post, both jaw barrels and the inner post. A foot under its inner end sits in the inner post's keyway, and a separate
// key slid into the outer post's keyway locks the pin's outer end through a dovetail slot. The loop pin passes through
// both lugs and the loop's barrel. A head plate on its -Y end lies against the -Y lug, and a key under the pin sits in
// that lug's keyway. The jaws and the loop turn on the pins.
const (
	jawPinR      = 4.5 // the jaw pins
	jawBoreR     = 5.0 // the posts' bores for them, the owner's: a Loose fit
	jawPinFlat   = 4.0 // the +X jaw pin's flat lies at Y = +4: it prints on that face
	loopPinR     = 4.0 // the loop pin
	loopPinBoreR = 4.5 // the lugs' bores for it, the owner's: a Loose fit
	loopPinFlat  = 3.5 // the loop pin's flat lies 3.5 mm toward -X from its axis: it prints on that face
	// loopPinY0, loopPinY1 is the loop pin's Y span, head plate excluded. The pin stands 3.35 mm proud of the +Y lug.
	loopPinY0, loopPinY1 = -lugY1 - 0.35, lugY1 + 3.35
	headT                = 2.0 // the loop pin's head plate thickness, outside loopPinY0
	// headFoot is the head plate's bottom. The owner's plate reaches the base's bottom beside a narrow base; ours stops
	// where its inner bottom corner clears the -Y lug's R2 root round by 0.25 mm.
	headFoot = plateT + rootR + 1.6
)

// The jaw pin's foot and the jaw keys share one dovetail profile in (Y, Z): 6 mm wide at the bottom, 3 mm wide 5 mm
// up, where its corners meet the pin's circle. A key widens again to 4 mm another 5 mm up, inside the pin's slot.
const (
	keyBottom    = PivotZ - 9.24 // the feet's and keys' bottoms
	keyWaist     = keyBottom + 5 // where they are narrowest
	keyTop       = keyWaist + 5  // the key's top, in the pin's slot
	keyHalfBase  = 3.0
	keyHalfWaist = 1.5
	keyHalfTop   = 2.0
	keyLen       = 3.0  // the foot's and the key's length along X
	keySlotGap   = 0.25 // the pin's slot runs this far past the key's inner end
	// keySlotGrow widens the pin's dovetail slot round the key: 1.76 mm half width at its bottom, 2.28 at its top.
	keySlotGrow = 0.26
	// keywayGrow widens the posts' keyways round the foot and the key: 3.34 mm half width at the bottom, 1.88 at the
	// waist, 0.25 mm below the key's bottom.
	keywayGrow = 0.34
)

// jawPinX0, jawPinX1 is the +X jaw pin's span: the inner post's -X face to the outer post's +X face.
var jawPinX0, jawPinX1 = postXs[2], postXs[3] + postW

// BuildJawPin builds the +X jaw pin. The -X pin is the same part turned 180 degrees about Z.
func BuildJawPin(ctx context.Context, doc *decad.Document) *decad.Body {
	pin := extrudeSketch(ctx, doc, jawPinSketch(jawPinX0), 0, jawPinX1-jawPinX0, "jaw pin")
	slot := extrudeSketch(ctx, doc, jawKeySlotSketch(), 0, keyLen+keySlotGap+1, "jaw key slot")
	pin = mustPair(decad.Cut(pin, slot).Do(ctx))
	foot := extrudeSketch(ctx, doc, jawFootSketch(), 0, keyLen, "jaw pin foot")
	pin = mustPair(decad.Union(pin, foot).Do(ctx))
	return verified(ctx, pin, "jaw pin")
}

// jawFootSketch draws the +X jaw pin's foot on the pin's -X end, its normal along +X: the dovetail from the foot's
// bottom, run on 1 mm into the pin past its waist.
func jawFootSketch() *sketch.Sketch {
	slope := (keyHalfBase - keyHalfWaist) / (keyWaist - keyBottom)
	return dovetailSketch(jawPinX0, keyBottom, keyWaist+1, keyHalfBase, keyHalfWaist-slope)
}

// jawKeySlotSketch draws the +X jaw pin's slot for its key: the key's upper part grown by keySlotGrow (0.28 mm at the
// top), 0.25 mm over the key's top. Its sides run on down past the pin's circle so the cut leaves no sliver.
func jawKeySlotSketch() *sketch.Sketch {
	h0, h1 := keyHalfWaist+keySlotGrow, keyHalfTop+keySlotGrow+.02
	z0, z1 := keyWaist+.1, keyTop+.25
	slope := (h1 - h0) / (z1 - z0)
	return dovetailSketch(jawPinX1-keyLen-keySlotGap, z0-1, z1, h0-slope, h1)
}

// BuildJawKey builds the +X jaw pin's key, in place in the outer post.
func BuildJawKey(ctx context.Context, doc *decad.Document) *decad.Body {
	return verified(ctx, extrudeSketch(ctx, doc, jawKeySketch(), 0, keyLen, "jaw key"), "jaw key")
}

// jawKeySketch draws the +X jaw key's section on its -X face, its normal along +X.
func jawKeySketch() *sketch.Sketch {
	s := newSketch(r3.Vec{X: jawPinX1 - keyLen}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	pts := [][2]float64{{-keyHalfBase, keyBottom}, {keyHalfBase, keyBottom}, {keyHalfWaist, keyWaist},
		{keyHalfTop, keyTop}, {-keyHalfTop, keyTop}, {-keyHalfWaist, keyWaist}}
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
// by the flat at Y = +4.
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

// jawKeywayTool is what each jaw post loses under its bore: the dovetail the foot or the key sits in, grown by
// keywayGrow and 0.25 mm under the key, through all four posts along X. Its narrow end runs 0.5 mm into the bore.
func jawKeywayTool(ctx context.Context, doc *decad.Document) *decad.Body {
	return extrudeSketch(ctx, doc, jawKeywaySketch(), 0, plateX+2, "jaw keyway")
}

// jawKeywaySketch draws the jaw keyway's section at the plate's -X end, its normal along +X.
func jawKeywaySketch() *sketch.Sketch {
	h0 := keyHalfBase + keywayGrow
	z0 := keyBottom - .25
	hw := keyHalfWaist + keywayGrow + .04
	zw := PivotZ - math.Sqrt(jawBoreR*jawBoreR-hw*hw)
	slope := (h0 - hw) / (zw - z0)
	return dovetailSketch(-plateX/2-1, z0, zw+.5, h0, hw-.5*slope)
}

// loopKeywayTool is what the -Y lug loses under its bore: the key's trapezoid grown by loopKeyGrow, down to the plate's
// keywayFloor. The owner's keyway stops 0.25 mm past the key; this one runs through the lug, from beyond its outer
// root round into the recess, so the print leaves no pocket with sharp ends.
func loopKeywayTool(ctx context.Context, doc *decad.Document) *decad.Body {
	y0 := -lugY1 - rootR - 1
	return extrudeSketch(ctx, doc, loopKeySketch(y0, loopKeyGrow, keywayFloor), 0, -lugY0+1-y0, "loop pin keyway")
}

// BuildLoopPin builds the loop pin: the R4 pin with its flat, the head plate on its -Y end and the key under it.
func BuildLoopPin(ctx context.Context, doc *decad.Document) *decad.Body {
	pin := extrudeSketch(ctx, doc, loopPinSketch(loopPinY1), 0, loopPinY1-loopPinY0, "loop pin")
	head := extrudeSketch(ctx, doc, lugSketch(loopPinY0, headFoot), 0, headT, "loop pin head")
	pin = mustPair(decad.Union(pin, head).Do(ctx))
	key := extrudeSketch(ctx, doc, loopKeySketch(loopPinY0+.01, 0, keywayFloor+.25), 0, loopKeyLen-.01, "loop pin key")
	pin = mustPair(decad.Union(pin, key).Do(ctx))
	// The pin prints lying on its flat, so the head plate and the key stop at the flat's plane too.
	trim := box(ctx, doc, r3.Vec{X: lugX0 - 1, Y: loopPinY0 - headT - 1, Z: plateT},
		r3.Vec{X: LoopHinge.X - loopPinFlat, Y: loopPinY1 + 1, Z: LoopHinge.Z + 10}, "loop pin trim")
	pin = mustPair(decad.Cut(pin, trim).Do(ctx))
	return verified(ctx, pin, "loop pin")
}

// The loop pin's key is a trapezoid in (X, Z) under the pin, 5 mm long from the pin's -Y end. Its sides run from 8 mm
// apart at the plate's top to 4 mm apart where they meet the pin's circle. The owner's key stands on the plate; this
// one stops 0.25 mm above its keyway's floor, so the pin hangs on its bores and no zero-clearance fit is left.
const (
	loopKeyHalfBase = 4.0
	loopKeyHalfTop  = 2.0
	loopKeyLen      = 5.0
	loopKeyGrow     = 0.25 // the keyway's widening round the key, a Tight fit on the sloping sides
	// keywayFloor is the loop pin keyway's floor, 0.25 mm over the plate's top; the key stops 0.25 mm above it.
	keywayFloor = plateT + 0.25
)

// loopKeySketch draws the loop pin's key on the plane Y = y, its normal along +Y, grown by grow on its sides and cut
// off at bottom. Its narrow end runs 0.3 mm into the pin.
func loopKeySketch(y, grow, bottom float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Y: y}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	o := s.Origin()
	hx, hz := LoopHinge.X, LoopHinge.Z
	meetZ := hz - math.Sqrt(loopPinR*loopPinR-loopKeyHalfTop*loopKeyHalfTop)
	slope := (loopKeyHalfBase - loopKeyHalfTop) / (meetZ - plateT)
	half := func(z float64) float64 { return loopKeyHalfBase - slope*(z-plateT) + grow }
	topZ := meetZ + .3
	// The sketch's u runs along Z and v along X.
	a, b := s.CreatePoint(bottom, hx-half(bottom)), s.CreatePoint(bottom, hx+half(bottom))
	c, d := s.CreatePoint(topZ, hx+half(topZ)), s.CreatePoint(topZ, hx-half(topZ))
	ab, cd := s.CreateLine(a, b), s.CreateLine(c, d)
	s.CreateLine(b, c)
	s.CreateLine(d, a)
	s.AddConstraint(sketch.NewVertical(ab), sketch.NewVertical(cd),
		sketch.NewHorizontalDistance(o, a, bottom), sketch.NewVerticalDistance(o, a, hx-half(bottom)),
		sketch.NewVerticalDistance(o, b, hx+half(bottom)), sketch.NewHorizontalDistance(o, c, topZ),
		sketch.NewVerticalDistance(o, c, hx+half(topZ)), sketch.NewVerticalDistance(o, d, hx-half(topZ)))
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
