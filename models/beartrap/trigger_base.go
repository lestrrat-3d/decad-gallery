package beartrap

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// What the trigger adds to the base: a tab that carries the plate past its +Y edge under the carrier's two ears, the
// ears with the axle's press-fit sockets, the arm's slot through the underside with the groove that holds the arm's
// rib, and the pan's leaf spring cut free in the plate with the nose's pocket beside its tip.
const (
	tabX  = 16.0  // the tab's half width: 3.3 mm past the ears
	tabY  = 51.45 // the tab's +Y edge, 4 mm past the ears
	tabIn = 2.0   // the round in each inside corner where the tab leaves the plate's edge

	// The arm's slot runs right through the base's underside along Y at X = armX0..armX1, Tight on its sides and as
	// high as the arm's bar, which bears on its roof.
	armX0, armX1 = 0.0, 5.0
	armBar       = 8.0 // the arm's bar height, the owner's
	slotGap      = 0.2 // Tight
	fitGap       = 0.2 // Tight: the rib in its groove
	ribY0, ribY1 = -27.0, -21.0
	ribDepth     = 1.0 // the rib stands off the arm's X = 0 face
	ribLow       = 2.0 // the rib's flat underside, which the groove's floor holds up
	ribHigh      = 3.0 // where the rib's outer face meets its 45° top
	// armDrop is how far +Y of its place the arm goes in: there the rib passes up through the entry notch.
	armDrop = 6.4
	// notchGrow is how far the entry notch stands past the groove where the two meet: they are flush.
	notchGrow = 0

	// The leaf spring: a strip cut free from the plate by slits right through it, bending in the print plane. Its root
	// is at leafRoot; its tip carries the ridge the nose sits on.
	leafX0   = -7.2
	leafFace = -6.0 // the leaf's +X face
	leafRoot = -25.4
	ridgeZ   = 9.0 // the ridge's crest, its upper flank ending on the leaf's top edge
	ridgeH   = 1.0 // the ridge stands off the leaf, and each flank rises as much
	ridgeY   = 2.3 // the ridge's half length on the leaf's face, short of its tip; its ends are 45° in plan
	// The slits: the -X one leaves the leaf room to bend, the +X one and the tip slit free it, all right through.
	slitOutX, slitOutW = -7.95, 1.5
	slitInX, slitInW   = -5.4, 1.2
	slitTipY, slitTipW = 3.15, 1.3
	// The nose's pocket beside the leaf's tip, open to the top, its floor the pan's stop.
	pocketX1, pocketY0, pocketY1 = -2.1, -2.5, 3.8
	pocketFloor                  = 4.2
)

// earXs are the -X faces of the carrier's two ears.
var earXs = [2]float64{-earX1, earX0}

// addTab joins the tab to the plate's +Y edge and rounds each inside corner where it leaves the edge tabIn. Joined
// to the plain plate first, as a sketched outline, the tab's rounds stop Decad rounding the lugs.
func addTab(ctx context.Context, doc *decad.Document, base *decad.Body) *decad.Body {
	hy := plateY / 2
	tab := box(ctx, doc, r3.Vec{X: -tabX, Y: hy - 1}, r3.Vec{X: tabX, Y: tabY, Z: plateT}, "tab")
	base = mustPair(decad.Union(base, tab).Do(ctx))
	corners := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: -tabX, Y: hy})).
		Or(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: tabX, Y: hy}))
	return mustPair(decad.Fillet(base, corners.Exactly(2), units.Millimeters(tabIn)).Do(ctx))
}

// slotSketch draws a slot with round ends of radius r about (x1, y1) and (x2, y2) on the plane Z = z.
func slotSketch(z, x1, y1, x2, y2, r float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	o := s.Origin()
	sl := mustPair(s.CreateSlot(x1, y1, x2, y2, r))
	s.AddConstraint(sketch.NewHorizontalDistance(o, sl.C1, x1), sketch.NewVerticalDistance(o, sl.C1, y1),
		sketch.NewHorizontalDistance(o, sl.C2, x2), sketch.NewVerticalDistance(o, sl.C2, y2), sketch.NewRadius(sl.A1, r))
	return s
}

// grooveRoof is the height of the groove's 45° roof at x: the rib's top flank, through (-ribDepth, ribHigh), offset
// fitGap.
func grooveRoof(x float64) float64 { return x + ribDepth + ribHigh + fitGap*math.Sqrt2 }

// recessTools are the cuts that hold the arm's rib: the groove along the slot's -X wall, closed at its -Y end, and
// the entry notch through the underside at its +Y end. Each is a 45°-roofed section along Y cut to a plan outline
// with 45° ends, so no print section has a sharp inside corner.
func recessTools(ctx context.Context, doc *decad.Document) []*decad.Body {
	wall, in := armX0-slotGap, armX0+.5
	tool := func(name string, floor, grow, y0, y1 float64) *decad.Body {
		back := armX0 - ribDepth - fitGap - grow
		roof := func(x float64) float64 { return grooveRoof(x) + grow }
		d := wall - back
		top := roof(wall) + .1
		section := xzPrism(ctx, doc, [][2]float64{
			{in, floor}, {back, floor}, {back, roof(back)}, {wall, roof(wall)}, {in, roof(wall)},
		}, y0-1, y1+1, name+" section")
		// The 45° ends run on past the wall into the arm's slot: ending them on the wall leaves a crease there that
		// Decad cannot bound.
		e := .3
		plan := xyPrism(ctx, doc, [][2]float64{
			{in + .1, y0 - e}, {wall + e, y0 - e}, {back, y0 + d}, {back, y1 - d}, {wall + e, y1 + e}, {in + .1, y1 + e},
		}, floor-.1, top, name+" plan")
		return mustPair(decad.Intersect(section, plan).Do(ctx))
	}
	y1 := ribY1 + armDrop + fitGap*math.Sqrt2
	groove := tool("rib groove", ribLow-fitGap, 0, ribY0-fitGap*math.Sqrt2, y1)
	notch := tool("rib notch", -0.9, notchGrow, ribY0+armDrop-fitGap*math.Sqrt2, y1+notchGrow)
	return []*decad.Body{mustPair(decad.Union(groove, notch).Do(ctx))}
}

// leafTools are the cuts that free the leaf spring and make room for the nose: the two slits along it and the slit
// round its tip, right through the plate, and the pocket beside its tip down to pocketFloor.
func leafTools(ctx context.Context, doc *decad.Document) []*decad.Body {
	h := plateT + 2
	out := extrudeSketch(ctx, doc, slotSketch(-1, slitOutX, leafRoot, slitOutX, slitTipY, slitOutW/2), 0, h, "leaf -X slit")
	in := extrudeSketch(ctx, doc, slotSketch(-1, slitInX, leafRoot, slitInX, slitTipY, slitInW/2), 0, h, "leaf +X slit")
	tip := extrudeSketch(ctx, doc, slotSketch(-1, slitOutX, slitTipY, slitInX, slitTipY, slitTipW/2), 0, h, "leaf tip slit")
	c := .5 // the pocket's +X corners are 45° chamfers
	pocket := xyPrism(ctx, doc, [][2]float64{
		{slitInX, pocketY0}, {pocketX1 - c, pocketY0}, {pocketX1, pocketY0 + c}, {pocketX1, pocketY1 - c},
		{pocketX1 - c, pocketY1}, {slitInX, pocketY1},
	}, pocketFloor, plateT+1, "nose pocket")
	return []*decad.Body{out, in, tip, pocket}
}

// buildRidge builds the leaf's ridge: a 45° crest on the leaf's +X face at ridgeZ, its ends 45° in plan.
func buildRidge(ctx context.Context, doc *decad.Document) *decad.Body {
	e := .1
	section := xzPrism(ctx, doc, [][2]float64{
		{leafFace - e, ridgeZ - ridgeH - e}, {leafFace + ridgeH, ridgeZ}, {leafFace, ridgeZ + ridgeH}, {leafFace - e, ridgeZ + ridgeH},
	}, -ridgeY-e, ridgeY+e, "ridge section")
	plan := xyPrism(ctx, doc, [][2]float64{
		{leafFace - e, -ridgeY - e}, {leafFace + ridgeH, -ridgeY + ridgeH}, {leafFace + ridgeH, ridgeY - ridgeH}, {leafFace - e, ridgeY + e},
	}, ridgeZ-ridgeH-2*e, ridgeZ+ridgeH, "ridge plan")
	return mustPair(decad.Intersect(section, plan).Do(ctx))
}

// cutTrigger cuts the trigger's features in the finished base: the axle sockets, the arm's slot and rib recess, and
// the leaf's slits and the nose's pocket round the leaf's ridge.
func cutTrigger(ctx context.Context, doc *decad.Document, base *decad.Body) *decad.Body {
	py, pz := TriggerPivot[0], TriggerPivot[1]
	// The arm's slot, the rib's groove and its entry notch are one tool: cut one after another, the second cut whose
	// faces lie in the first one's planes is refused.
	slot := box(ctx, doc, r3.Vec{X: armX0 - slotGap, Y: -plateY/2 - 1, Z: -1}, r3.Vec{X: armX1 + slotGap, Y: tabY + 1, Z: armBar},
		"arm slot")
	for _, tool := range recessTools(ctx, doc) {
		slot = mustPair(decad.Union(slot, tool).Do(ctx))
	}
	tools := []*decad.Body{
		rod(ctx, doc, r3.Vec{X: -earX1 - 1, Y: py, Z: pz}, r3.Vec{X: 1}, earX1-earX0+2, panAxleRm+pressGap, "-X axle socket"),
		rod(ctx, doc, r3.Vec{X: earX0 - 1, Y: py, Z: pz}, r3.Vec{X: 1}, earX1-earX0+2, panAxleRp+pressGap, "+X axle socket"),
		slot,
	}
	// The slits and the pocket are one tool, less the ridge, which so stays standing on the leaf: the ridge joined
	// after the cuts, or the pocket cut on its own, Decad refuses where they touch the cut faces along a line.
	leaf := leafTools(ctx, doc)
	for _, tool := range leaf[1:] {
		leaf[0] = mustPair(decad.Union(leaf[0], tool).Do(ctx))
	}
	tools = append(tools, mustPair(decad.Cut(leaf[0], buildRidge(ctx, doc)).Do(ctx)))
	for _, tool := range tools {
		base = mustPair(decad.Cut(base, tool).Do(ctx))
	}
	return base
}

// The detent's numbers. The leaf bends in the print plane about its root, the bump's lower flank pressing the ridge's
// upper flank; both are 45°, with friction between them.
const (
	plaModulus  = 3500.0  // PLA's Young's modulus, MPa
	plaFriction = 0.25    // PLA on PLA
	plaDensity  = 1.24e-3 // g/mm³, solid PLA: the heaviest a printed part can be
	gravity     = 9.81e-3 // N per gram
)

// LeafStiffness is the leaf's spring rate at the ridge, in N/mm: a cantilever 1.2 mm thick (along X) and 10 mm high
// from its root to the ridge's middle at Y = 0.
func LeafStiffness() float64 {
	t, h, l := leafFace-leafX0, plateT, -leafRoot
	return 3 * plaModulus * (h * t * t * t / 12) / (l * l * l)
}

// DetentOverlap is how far the leaf must bend for the bump's crest to pass the ridge's crest, in mm along X.
func DetentOverlap() float64 { return leafFace + ridgeH - (noseX0 - noseBump) }

// DetentCrestForce is the downward force on the nose, in N, that pushes the bump over the ridge's crest: the leaf's
// push at full bend, turned through the 45° flanks against friction.
func DetentCrestForce() float64 {
	return LeafStiffness() * DetentOverlap() * (1 + plaFriction) / (1 - plaFriction)
}

// LeafRootStress is the bending stress at the leaf's root with the bump on the ridge's crest, in MPa.
func LeafRootStress() float64 {
	t, h := leafFace-leafX0, plateT
	return LeafStiffness() * DetentOverlap() * -leafRoot * (t / 2) / (h * t * t * t / 12)
}

// FirePress is the press, in N, at the pan's centre that fires the trap: it and the pan's own weight, weight N with
// its centroid at Y = centroidY, together turn the pan about P as hard as the detent's crest force on the nose does.
func FirePress(weight, centroidY float64) float64 {
	arm := TriggerPivot[0] // the pan's centre and the nose both lie at Y = 0
	return DetentCrestForce() - weight*(TriggerPivot[0]-centroidY)/arm
}

// SnapTilt is the pan's tilt at which the bump's crest drops past the ridge's crest. The crest's end nearest P drops
// least, so it passes last.
func SnapTilt() float64 {
	return bisect(0, 10, func(tilt float64) bool {
		return PanPose(tilt).Apply(r3.Vec{Y: ridgeY - ridgeH, Z: noseBumpZ}).Z <= ridgeZ
	})
}
