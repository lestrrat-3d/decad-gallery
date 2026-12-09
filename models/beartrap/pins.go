package beartrap

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// The pins are plain printed rods, each printed as two half-rounds split lengthwise on a plane through its axis, as
// Split shafts in docs/model-pipeline.md sets out. The gallery builds each rod as one round body. Both ends of every
// rod sit in a press-fit socket in the base: one socket runs through its post or lug, the other is blind. The sockets
// hold the two halves together and hold the rod in; the blind socket's floor stops it going further in. The jaws and
// the loop turn on the rods with clearance.
const (
	jawPinR  = 4.5 // the jaw rods
	loopPinR = 4.0 // the loop rod
	// pressGap is a press fit's radial clearance, from Part clearances: each rod presses into both its sockets.
	pressGap = 0.05
	// socketFloor is the material each blind socket leaves behind its floor.
	socketFloor = 2.0
	// rodEndGap is each rod's gap to its blind socket's floor with its other end flush: the rod's play inward before
	// the floor stops it.
	rodEndGap = 0.25
	// floorRound rounds each blind socket's floor rim, the inside corner a print section cuts there. rodTipChamfer
	// bevels each rod's inner end so it clears that round and starts into the sockets.
	floorRound    = 0.5
	rodTipChamfer = 0.5
)

// jawFloorX is the +X inner post's blind socket floor. jawPinX0, jawPinX1 is the +X jaw rod's span: rodEndGap off that
// floor to the outer post's +X face, where the rod ends flush.
var (
	jawFloorX          = postXs[2] + socketFloor
	jawPinX0, jawPinX1 = jawFloorX + rodEndGap, postXs[3] + postW
)

// loopFloorY is the -Y lug's blind socket floor. loopPinY0, loopPinY1 is the loop rod's span: rodEndGap off that floor
// to the +Y lug's outer face, where the rod ends flush.
const (
	loopFloorY           = -lugY1 + socketFloor
	loopPinY0, loopPinY1 = loopFloorY + rodEndGap, lugY1
)

// jawSeam and loopSeam are the normals of the rods' split planes. Each plane holds the rod's axis and Z, so the
// jaws' and the loop's mostly vertical loads lie in the seam and bend the two halves side by side.
var jawSeam, loopSeam = r3.Vec{Y: 1}, r3.Vec{X: 1}

// BuildJawPin builds the +X jaw rod. The -X rod is the same part turned 180 degrees about Z.
func BuildJawPin(ctx context.Context, doc *decad.Document) *decad.Body {
	return buildRod(ctx, doc, jawPinSketch(), jawPinX1-jawPinX0, "jaw pin")
}

// buildRod extrudes a rod's circle drawn on its inner end and bevels that end rodTipChamfer.
func buildRod(ctx context.Context, doc *decad.Document, s *sketch.Sketch, length float64, name string) *decad.Body {
	rod := extrudeSketch(ctx, doc, s, 0, length, name)
	tip := decad.Edges(decad.OuterLoopOf(decad.CapStart(rod))).Exactly(1)
	return verified(ctx, mustPair(decad.Chamfer(rod, tip, units.Millimeters(rodTipChamfer)).Do(ctx)), name)
}

// jawPinSketch draws the +X jaw rod's circle on its inner end, its normal along +X.
func jawPinSketch() *sketch.Sketch {
	return rodSketch(r3.Vec{X: jawPinX0, Z: PivotZ}, r3.Vec{X: 1}, jawPinR)
}

// BuildLoopPin builds the loop rod.
func BuildLoopPin(ctx context.Context, doc *decad.Document) *decad.Body {
	return buildRod(ctx, doc, loopPinSketch(), loopPinY1-loopPinY0, "loop pin")
}

// loopPinSketch draws the loop rod's circle on its -Y end, its normal along +Y.
func loopPinSketch() *sketch.Sketch {
	return rodSketch(r3.Vec{X: LoopHinge.X, Y: loopPinY0, Z: LoopHinge.Z}, r3.Vec{Y: 1}, loopPinR)
}

// socketSketches are the base's press-fit sockets for the rods, each drawn on its start with its depth: each inner
// post's blind socket from its floor out past its jaw-side face, each outer post's socket right through it, the -Y
// lug's blind socket from its floor out past its inner face, and the +Y lug's socket right through it.
func socketSketches() []socketTool {
	jr, lr := jawPinR+pressGap, loopPinR+pressGap
	jaw := func(x float64) *sketch.Sketch { return rodSketch(r3.Vec{X: x, Z: PivotZ}, r3.Vec{X: 1}, jr) }
	loop := func(y float64) *sketch.Sketch {
		return rodSketch(r3.Vec{X: LoopHinge.X, Y: y, Z: LoopHinge.Z}, r3.Vec{Y: 1}, lr)
	}
	innerDepth := postW - socketFloor + 1
	return []socketTool{
		{"+X inner socket", jaw(jawFloorX), innerDepth, floorAtStart, false},
		{"-X inner socket", jaw(-jawFloorX - innerDepth), innerDepth, floorAtEnd, false},
		{"+X outer socket", jaw(postXs[3] - 1), postW + 2, noFloor, false},
		{"-X outer socket", jaw(postXs[0] - 1), postW + 2, noFloor, false},
		{"-Y lug socket", loop(loopFloorY), lugY1 - lugY0 - socketFloor + 1, floorAtStart, true},
		{"+Y lug socket", loop(lugY0 - 1), lugY1 - lugY0 + 2, noFloor, true},
	}
}

// socketTool is one socket's hole: its circle drawn on its start, its depth, and which end of it is a blind floor.
type socketTool struct {
	name  string
	s     *sketch.Sketch
	depth float64
	floor socketFloorEnd
	loop  bool // a loop rod's socket, cut at both ends
}

// socketFloorEnd says which end of a socket's hole is its blind floor.
type socketFloorEnd int

const (
	noFloor socketFloorEnd = iota
	floorAtStart
	floorAtEnd
)

// build extrudes the hole and rounds its floor rim floorRound, so the socket's floor meets its wall in a round.
func (c socketTool) build(ctx context.Context, doc *decad.Document) *decad.Body {
	hole := extrudeSketch(ctx, doc, c.s, 0, c.depth, c.name)
	cap := decad.CapStart(hole)
	switch c.floor {
	case noFloor:
		return hole
	case floorAtEnd:
		cap = decad.CapEnd(hole)
	}
	rim := decad.Edges(decad.OuterLoopOf(cap)).Exactly(1)
	return mustPair(decad.Fillet(hole, rim, units.Millimeters(floorRound)).Do(ctx))
}

// cutSockets cuts the rods' press-fit sockets into the base: each lug socket at both ends, the -X one turned a half
// turn about Z.
func cutSockets(ctx context.Context, doc *decad.Document, base *decad.Body) *decad.Body {
	for _, c := range socketSketches() {
		tool := c.build(ctx, doc)
		if c.loop {
			turned := mustPair(decad.Transform(mustPair(decad.Copy(tool).Do(ctx)), halfTurn()).Do(ctx))
			base = mustPair(decad.Cut(base, turned).Do(ctx))
		}
		base = mustPair(decad.Cut(base, tool).Do(ctx))
	}
	return base
}
