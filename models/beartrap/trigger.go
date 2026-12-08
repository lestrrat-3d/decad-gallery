package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// The trigger follows the owner's reference: a dog hinged on an arm outboard of the +Y jaw lies across that jaw when
// it is flat, and its tip sits under a lip on the pan's lever. The lever turns on a pivot between two cheeks on the
// base. Weight on the pan turns the lip off the dog's tip, the loop springs lift the jaw, and the jaw throws the dog
// up.
//
// The lip's underside is tangent, at the dog's tip corner, to the circle about the pan pivot through that corner. The
// dog's push on the lip therefore points at the pivot and turns the pan neither way, and as the pan turns the lip
// slides off the corner without pressing the dog down. A leaf printed on the lever presses on the plate and holds the
// lever on the pan stop; it sets most of the firing weight.
const (
	dogX0, dogX1       = 5.3, 9.3 // the dog lies in the gap between two of the +Y jaw's teeth
	panX0, panX1       = 3.3, 11.3
	sideGap            = 0.5 // each side of a part that turns between cheeks or tines
	cheekT             = 4.5
	dogTipY            = 30.75 // the dog's tip; the lip ends 3 mm past it
	dogBarZ0, dogBarZ1 = 49.5, 53.5
	lipY1              = dogTipY + 3
	panR               = 30.0
	panZ0, panZ1       = 42.0, 45.0
	noseY              = 72.0   // the middle of the dog nose's foot, which bears on the +Y jaw's rim
	noseZ              = 38.851 // the flat +Y jaw's rim under that point
	noseTilt           = 9.4    // the rim leans this far, so the nose's foot does too
	footT              = 3.0    // the arm's foot, in a slot under the plate
	bossTop            = 8.0    // top of each foot bolt's nut boss on the plate
	tabX0, tabX1       = -4.0, 19.0
	tabY1              = 46.0 // the base's tab under the pan cheeks reaches past the plate's +Y edge to here
	slotGap            = 0.35 // the regular fit round the arm's foot in its slot
	slotRound          = 1.0
	cheekY0, cheekY1   = 25.0, 44.0
	cheekTop           = 26.0 // each cheek's side face stays under 400 mm², so its edges need no chamfer
	stopY0             = 40.5 // the pan stop's face, which the lever's +Y face meets when set
	slotCorner         = 0.75 // round on the cheek slot's inner corners; the cheeks' root round is smaller
	cheekRoot          = 0.5
	footY0             = -10.5
	armStepY           = 48.0 // the arm rises from its foot here, 2 mm past the tab
	leafPreload        = 1.17 // the leaf finger's reach below the plate top when set: about 20 Nmm on the lever
	nutBossHalf        = 4.0  // each foot bolt's nut boss is 8 mm square, 1.49 mm past the nut pocket's corners
)

var (
	// PanPivot and DogPivot are the (Y, Z) of the pan's and the dog's pivots, both along X.
	PanPivot = [2]float64{35, 18}
	DogPivot = [2]float64{92, 51.5}
	cheekLo  = [2]float64{panX0 - sideGap - cheekT, panX0 - sideGap} // -X pan cheek
	cheekHi  = [2]float64{panX1 + sideGap, panX1 + sideGap + cheekT} // +X pan cheek
	// The dog's fork: the -X tine holds the nut, 1 mm past the slot; the +X tine holds the head, 1.5 mm under it.
	forkLo    = [2]float64{dogX0 - sideGap - 4.5, dogX0 - sideGap}
	forkHi    = [2]float64{dogX1 + sideGap, dogX1 + sideGap + 3.5}
	footX     = (forkLo[0] + forkHi[1]) / 2
	footBolts = []float64{-6, 4} // Y of each foot bolt
)

// panPivotSite is the M2 x 16 pan pivot bolt: head on the +X cheek's outer face, nut in a hex pocket open to the -X
// cheek's outer face, tip flush with it.
func panPivotSite() m2fastener.Site {
	return m2fastener.Site{Head: r3.Vec{X: cheekHi[1], Y: PanPivot[0], Z: PanPivot[1]}, Dir: r3.Vec{X: -1},
		Corner: r3.Vec{Z: 1}, Length: 16, Cavity: cheekHi[1] - cheekLo[0] - m2fastener.NutCavityHeight}
}

// dogPivotSite is the M2 x 10 dog pivot bolt: head on the +X tine's outer face, nut 1 mm inside the -X tine in a hex
// pocket open to its outer face. The tip stays inside that pocket.
func dogPivotSite() m2fastener.Site {
	return m2fastener.Site{Head: r3.Vec{X: forkHi[1], Y: DogPivot[0], Z: DogPivot[1]}, Dir: r3.Vec{X: -1},
		Corner: r3.Vec{Z: 1}, Length: 10, Cavity: forkHi[1] - forkLo[1] + 1}
}

// footSite is the M2 x 6 bolt at Y = y that rises from the arm foot's underside into a nut boss on the plate. Its tip
// ends flush with the boss's top.
func footSite(y float64) m2fastener.Site {
	return m2fastener.Site{Head: r3.Vec{X: footX, Y: y}, Dir: r3.Vec{Z: 1}, Corner: r3.Vec{X: 1}, Length: 6,
		Cavity: bossTop - m2fastener.NutCavityHeight}
}

// discSite is the M2 x 6 bolt that holds the pan disc on the lever's seat: head in the disc's top, nut in a hex
// pocket open to the seat's underside, tip flush with it.
func discSite() m2fastener.Site {
	return m2fastener.Site{Head: r3.Vec{X: (panX0 + panX1) / 2, Y: discBoltY, Z: panZ1}, Dir: r3.Vec{Z: -1},
		Corner: r3.Vec{Y: 1}, Length: 6, Cavity: panZ1 - seatZ0 - m2fastener.NutCavityHeight}
}

type fastenerTool func(context.Context, *decad.Document, m2fastener.Site) (*decad.Body, *sketch.Sketch, error)

// fastenerCut cuts the tool a fastener builder returns for site s from body.
func fastenerCut(ctx context.Context, doc *decad.Document, body *decad.Body, tool fastenerTool, s m2fastener.Site) *decad.Body {
	t, _, err := tool(ctx, doc, s)
	if err != nil {
		panic(fmt.Errorf("fastener tool: %w", err))
	}
	return mustPair(decad.Cut(body, t).Do(ctx))
}

// roundedPocket is the head pocket's cutter with its floor corner rounded by m2fastener.RoundRadius, for a pocket
// whose axis lies along the print bed, so a layer across it reads a round, not a corner.
func roundedPocket(ctx context.Context, doc *decad.Document, s m2fastener.Site) (*decad.Body, *sketch.Sketch, error) {
	r, d := m2fastener.HeadPocketRadius, m2fastener.HeadPocketDepth
	pts := [][2]float64{{-m2fastener.Stock, 0}, {-m2fastener.Stock, r}}
	pts = append(pts, fastenertool.QuarterRound(d-m2fastener.RoundRadius, r-m2fastener.RoundRadius, m2fastener.RoundRadius,
		0, 8)...)
	pts = append(pts, [2]float64{d, 0})
	f, err := r3.NewFrame(s.Head, s.Dir, s.Corner)
	if err != nil {
		return nil, nil, err
	}
	return fastenertool.RoundedRevolve(ctx, doc, f, pts)
}

// roundedHexTo returns the cutter of a hex pocket from the site's Cavity to the face at distance face from its head,
// and Stock past it, with the pocket floor's outline rounded.
func roundedHexTo(face float64) fastenerTool {
	return func(ctx context.Context, doc *decad.Document, s m2fastener.Site) (*decad.Body, *sketch.Sketch, error) {
		return m2fastener.RoundedHexPocketTool(ctx, doc, s, face-s.Cavity+m2fastener.Stock, m2fastener.RoundRadius)
	}
}

// addTriggerParts joins the base's trigger pieces to the plate and its tab, and rounds their roots by 0.5 mm: the pan
// cheeks with the pan stop, and the arm foot's nut bosses.
func addTriggerParts(ctx context.Context, doc *decad.Document, base *decad.Body) *decad.Body {
	// The cheeks and the pan stop are one block, U-shaped in plan: two cheeks, and a stop wall across their +Y ends
	// whose -Y face the lever's +Y face meets when set. Every upright corner is rounded, so its root on the plate is
	// one tangent loop, named by its +Y line. The root round must stay under the
	// slot's corner rounds, which the lever's chamfered corners clear.
	cheeks := extrudeSketch(ctx, doc, cheekPlanSketch(), 0, cheekTop-blockFoot, "pan cheeks")
	base = mustPair(decad.Union(base, cheeks).Do(ctx))
	for _, y := range footBolts {
		boss := extrudeSketch(ctx, doc, bossSketch(y), 0, bossTop-blockFoot, "nut boss")
		base = mustPair(decad.Union(base, boss).Do(ctx))
	}
	// All roots take one round, in one call: decad reads which edges are inside corners only before any round. Each
	// root is one tangent loop, named by one of its lines.
	root := decad.Edges(decad.Reflex(), decad.ParallelTo(r3.Vec{X: 1}),
		decad.EndpointAt(r3.Vec{X: cheekLo[0] + 1, Y: cheekY1, Z: plateT}))
	for _, y := range footBolts {
		root = root.Or(decad.Reflex(), decad.ParallelTo(r3.Vec{X: 1}),
			decad.EndpointAt(r3.Vec{X: footX - nutBossHalf + 2, Y: y - nutBossHalf, Z: plateT}))
	}
	return mustPair(decad.Fillet(base, root.Exactly(3), units.Millimeters(cheekRoot)).TangentChain().Do(ctx))
}

// cheekPlanSketch draws the pan cheeks and stop in plan on Z = blockFoot: a U whose slot holds the lever.
func cheekPlanSketch() *sketch.Sketch {
	xa, xb, xc, xd := cheekLo[0], cheekLo[1], cheekHi[0], cheekHi[1]
	plan := [][2]float64{{xa, cheekY0}, {xb, cheekY0}, {xb, stopY0}, {xc, stopY0}, {xc, cheekY0}, {xd, cheekY0},
		{xd, cheekY1}, {xa, cheekY1}}
	return roundedOutline(r3.Vec{Z: blockFoot}, r3.Vec{X: 1}, r3.Vec{Y: 1}, plan,
		[]float64{1, 1, slotCorner, slotCorner, 1, 1, 1, 1})
}

// bossSketch draws the nut boss of the foot bolt at Y = y in plan on Z = blockFoot.
func bossSketch(y float64) *sketch.Sketch {
	h := nutBossHalf
	return roundedOutline(r3.Vec{Z: blockFoot}, r3.Vec{X: 1}, r3.Vec{Y: 1},
		[][2]float64{{footX - h, y - h}, {footX + h, y - h}, {footX + h, y + h}, {footX - h, y + h}}, []float64{2, 2, 2, 2})
}

// slotSketch draws the arm foot's slot under the base in plan on Z = -1. It is open past the tab's +Y end.
func slotSketch() *sketch.Sketch {
	x0, x1, y0 := forkLo[0]-slotGap, forkHi[1]+slotGap, footY0-1.8
	return roundedOutline(r3.Vec{Z: -1}, r3.Vec{X: 1}, r3.Vec{Y: 1},
		[][2]float64{{x0, y0}, {x1, y0}, {x1, tabY1 + 1}, {x0, tabY1 + 1}}, []float64{slotRound, slotRound, 0, 0})
}

// cutTriggerSeats cuts the arm foot's slot and the pan pivot's and foot bolts' holes and pockets from the base.
func cutTriggerSeats(ctx context.Context, doc *decad.Document, base *decad.Body) *decad.Body {
	slot := extrudeSketch(ctx, doc, slotSketch(), 0, footT+1, "foot slot")
	base = mustPair(decad.Cut(base, slot).Do(ctx))
	s := panPivotSite()
	base = fastenerCut(ctx, doc, base, m2fastener.HoleTool, s)
	base = fastenerCut(ctx, doc, base, roundedPocket, s)
	base = fastenerCut(ctx, doc, base, roundedHexTo(s.CavityFar()), s)
	for _, y := range footBolts {
		f := footSite(y)
		base = fastenerCut(ctx, doc, base, m2fastener.HoleTool, f)
		base = fastenerCut(ctx, doc, base, roundedHexTo(f.CavityFar()), f)
	}
	return base
}

// BuildArm builds the dog arm: a foot in the slot under the base, a rail past the tab, and a tower whose fork holds
// the dog's pivot bolt. It prints standing on its foot, so the fork's slot opens upward.
func BuildArm(ctx context.Context, doc *decad.Document) *decad.Body {
	y := DogPivot[0]
	top := DogPivot[1] + 6
	arm := extrudeSketch(ctx, doc, armSketch(), 0, forkHi[1]-forkLo[0], "arm")
	arm, _, err := edgefinish.Chamfer(ctx, arm, r3.Vec{X: 1}, []float64{forkLo[0], forkHi[1]}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish arm edges: %w", err))
	}
	// The fork's slot opens upward and to both sides; its floor corners take 0.5 mm rounds.
	fork := box(ctx, doc, r3.Vec{X: forkLo[1], Y: y - 8, Z: forkFloor}, r3.Vec{X: forkHi[0], Y: y + 8, Z: top + 1}, "fork slot")
	for _, x := range []float64{forkLo[1], forkHi[0]} {
		edge := decad.Edges(decad.ParallelTo(r3.Vec{Y: 1}), decad.EndpointAt(r3.Vec{X: x, Y: y - 8, Z: forkFloor}))
		fork = mustPair(decad.Fillet(fork, edge.Exactly(1), units.Millimeters(.5)).Do(ctx))
	}
	arm = mustPair(decad.Cut(arm, fork).Do(ctx))
	s := dogPivotSite()
	arm = fastenerCut(ctx, doc, arm, m2fastener.HoleTool, s)
	arm = fastenerCut(ctx, doc, arm, roundedPocket, s)
	arm = fastenerCut(ctx, doc, arm, roundedHexTo(forkHi[1]-forkLo[0]), s)
	for _, fy := range footBolts {
		f := footSite(fy)
		arm = fastenerCut(ctx, doc, arm, m2fastener.HoleTool, f)
		arm = fastenerCut(ctx, doc, arm, m2fastener.PocketTool, f)
	}
	return verified(ctx, arm, "arm")
}

// armSketch draws the arm's outline in (Y, Z) on its -X face. The tower's root on the rail is a stressed root: half
// the 6 mm rail. The foot's root takes half its 3 mm.
func armSketch() *sketch.Sketch {
	y, top := DogPivot[0], DogPivot[1]+6
	outline := [][2]float64{{footY0, 0}, {y + 6, 0}, {y + 6, top}, {y - 6, top}, {y - 6, plateT}, {armStepY, plateT},
		{armStepY, footT}, {footY0, footT}}
	return roundedOutline(r3.Vec{X: forkLo[0]}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, outline, []float64{0, 0, 5.5, 5.5, 3, 0, 1.5, 0})
}

// forkFloor is the floor of the arm fork's slot, 2 mm under the dog's lowest point.
const forkFloor = 44.0

// BuildDog builds the dog in the set pose, as one 4 mm plate that prints on its side: a bar from the pivot block to
// its tip under the pan's lip, and a nose that drops between two teeth onto the flat +Y jaw's rim. The nose and the
// pivot block meet the bar with 2 mm stressed-root rounds.
func BuildDog(ctx context.Context, doc *decad.Document) *decad.Body {
	dog := extrudeSketch(ctx, doc, dogSketch(), 0, dogX1-dogX0, "dog")
	dog = fastenerCut(ctx, doc, dog, m2fastener.HoleTool, dogPivotSite())
	return verified(ctx, dog, "dog")
}

// dogSketch draws the dog's outline in (Y, Z) on its -X face.
func dogSketch() *sketch.Sketch {
	c, s := math.Cos(noseTilt*math.Pi/180), math.Sin(noseTilt*math.Pi/180)
	b0 := [2]float64{noseY - 2.5*c, noseZ - 2.5*s}
	b1 := [2]float64{noseY + 2.5*c, noseZ + 2.5*s}
	up := func(b [2]float64) [2]float64 { // where the nose side from b meets the bar's underside
		t := (dogBarZ0 - b[1]) / c
		return [2]float64{b[0] - s*t, dogBarZ0}
	}
	y, z := DogPivot[0], DogPivot[1]
	outline := [][2]float64{{dogTipY, dogBarZ0}, up(b0), b0, b1, up(b1), {y - 5, dogBarZ0}, {y - 5, z - 5},
		{y + 5, z - 5}, {y + 5, z + 5}, {y - 5, z + 5}, {y - 5, dogBarZ1}, {dogTipY, dogBarZ1}}
	return roundedOutline(r3.Vec{X: dogX0}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, outline,
		[]float64{0, 2, 0, 0, 2, 2, 0, 4.5, 4.5, 0, 2, 0})
}

// The lever's seat carries the pan disc: its top at the disc's underside, its underside seatZ0, from Y seatY0 to the
// post. The disc bolt stands at Y discBoltY.
const (
	seatZ0    = 37.0
	seatY0    = 15.5
	postY0    = 25.5
	postY1    = 28.75
	lipTop    = 57.0
	leafZ0    = 8.0
	leafT     = 1.2 // the leaf bends in use, so it is three lines thick
	leafY0    = 13.0
	tabY      = 36.5
	discBoltY = 19.5
	notchY0   = postY0 - 2 - sideGap // the disc's notch round the post clears the post's root round
)

// lipZ returns the height of the lip's underside at y: the tangent at the dog's tip corner to the circle about the pan
// pivot through it.
func lipZ(y float64) float64 {
	return dogBarZ1 + (y-dogTipY)*(PanPivot[0]-dogTipY)/(dogBarZ1-PanPivot[1])
}

// leverOutline is the pan lever's outline in (Y, Z) and its corner rounds. Its +Y face steps back from the stop up to
// 4 mm above the pivot: the face below the pivot moves toward the stop as the pan is pressed, and the face just above
// it hardly moves away.
func leverOutline() ([][2]float64, []float64) {
	y, z := PanPivot[0], PanPivot[1]
	pts := [][2]float64{
		{leafY0, plateT - leafPreload}, {leafY0 + 2, plateT - leafPreload}, {leafY0 + 2, leafZ0}, {stopY0 - 1.1, leafZ0},
		{stopY0 - 1.1, stepZ()}, {stopY0, stepZ()}, {stopY0, cheekTop + 5}, {postY1, cheekTop + 5 + stopY0 - postY1},
		{postY1, lipZ(postY1)}, {lipY1, lipZ(lipY1)}, {lipY1, lipTop}, {postY0, lipTop}, {postY0, panZ0},
		{seatY0, panZ0}, {seatY0, seatZ0}, {y - 5.5, seatZ0}, {y - 5.5, z - 5.5}, {tabY, z - 5.5},
		{tabY, leafZ0 + leafT}, {leafY0, leafZ0 + leafT},
	}
	radii := []float64{.9, .9, .6, 1, .5, 0, 0, 2, 1.5, 0, 0, 0, 2, 0, 0, 2.5, 3, 1, 1, .5}
	return pts, radii
}

// leverSketch draws the lever's outline in (Y, Z) on its -X face.
func leverSketch() *sketch.Sketch {
	pts, radii := leverOutline()
	return roundedOutline(r3.Vec{X: panX0}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, pts, radii)
}

// stepZ is the height of the step in the lever's +Y face: above it the face meets the stop.
func stepZ() float64 { return PanPivot[1] + 4 }

// leverCornerSketch draws, in plan below the step, the triangle cut from the -X (side 0) or +X (side 1) corner of the
// lever's +Y face above the step. Its 45° face meets the lever's side 0.5 mm in front of the stop: that clears the
// step's 0.5 mm inside round, which ends 1.1 - 0.5 = 0.6 mm in front of the stop, and leaves 0.4 mm to the
// stop's corner rounds. A cut that starts at the step itself is refused by Decad.
func leverCornerSketch(side int) *sketch.Sketch {
	corner := [][2]float64{{panX0 - 1, stopY0 - 1.5}, {panX0 + 1.5, stopY0 + 1}, {panX0 - 1, stopY0 + 1}}
	if side == 1 {
		corner = [][2]float64{{panX1 + 1, stopY0 - 1.5}, {panX1 + 1, stopY0 + 1}, {panX1 - 1.5, stopY0 + 1}}
	}
	return roundedOutline(r3.Vec{Z: PanPivot[1] - 2}, r3.Vec{X: 1}, r3.Vec{Y: 1}, corner, []float64{0, 0, 0})
}

// BuildPan builds the pan's lever in the set pose: one 8 mm plate that prints on its side, turning on the pivot bolt
// between the cheeks. Its +Y face meets the pan stop when set; its post carries the lip over the dog's tip; its seat
// carries the disc; its leaf presses on the plate. The +Y face's two upright corners are cut back 0.5 mm at 45° to
// clear the stop's corner rounds.
func BuildPan(ctx context.Context, doc *decad.Document) *decad.Body {
	lever := extrudeSketch(ctx, doc, leverSketch(), 0, panX1-panX0, "pan lever")
	for side := range 2 {
		cut := extrudeSketch(ctx, doc, leverCornerSketch(side), 0, cheekTop+8-PanPivot[1], "lever corner")
		lever = mustPair(decad.Cut(lever, cut).Do(ctx))
	}
	lever = fastenerCut(ctx, doc, lever, m2fastener.HoleTool, panPivotSite())
	s := discSite()
	lever = fastenerCut(ctx, doc, lever, m2fastener.HoleTool, s)
	lever = fastenerCut(ctx, doc, lever, roundedHexTo(panZ1-seatZ0), s)
	return verified(ctx, lever, "pan lever")
}

// BuildDisc builds the pan's disc in the set pose: a 30 mm disc, notched round the lever's post and bolted to the
// lever's seat. It prints flat.
func BuildDisc(ctx context.Context, doc *decad.Document) *decad.Body {
	disc := extrudeSketch(ctx, doc, discSketch(), 0, panZ1-panZ0, "pan disc")
	s := discSite()
	disc = fastenerCut(ctx, doc, disc, m2fastener.HoleTool, s)
	disc = fastenerCut(ctx, doc, disc, m2fastener.PocketTool, s)
	disc, _, err := edgefinish.Chamfer(ctx, disc, r3.Vec{Z: 1}, []float64{panZ0, panZ1}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish disc edges: %w", err))
	}
	return verified(ctx, disc, "pan disc")
}

// discSketch draws the disc's outline on its underside.
func discSketch() *sketch.Sketch {
	sk := newSketch(r3.Vec{Z: panZ0}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	o := sk.Origin()
	x0, x1 := panX0-sideGap, panX1+sideGap
	yr := func(x float64) float64 { return math.Sqrt(panR*panR - x*x) }
	center := sk.CreatePoint(0, 0)
	e0, e1 := sk.CreatePoint(x1, yr(x1)), sk.CreatePoint(x0, yr(x0))
	a1, a1c := sk.CreatePoint(x1, notchY0+1), sk.CreatePoint(x1-1, notchY0+1)
	b1, b0 := sk.CreatePoint(x1-1, notchY0), sk.CreatePoint(x0+1, notchY0)
	a0, a0c := sk.CreatePoint(x0, notchY0+1), sk.CreatePoint(x0+1, notchY0+1)
	rim := sk.CreateArc(center, e1, e0) // the long way round, outside the notch
	side1, bottom, side0 := sk.CreateLine(e0, a1), sk.CreateLine(b1, b0), sk.CreateLine(a0, e1)
	r1, r0 := sk.CreateArc(a1c, b1, a1), sk.CreateArc(a0c, a0, b0)
	sk.AddConstraint(
		sketch.NewCoincident(center, o), sketch.NewRadius(rim, panR), sketch.NewVertical(side1), sketch.NewVertical(side0),
		sketch.NewHorizontal(bottom), sketch.NewTangent(side1, r1), sketch.NewTangent(bottom, r1),
		sketch.NewTangent(side0, r0), sketch.NewTangent(bottom, r0), sketch.NewRadius(r1, 1), sketch.NewRadius(r0, 1),
		sketch.NewHorizontalDistance(o, e0, x1), sketch.NewHorizontalDistance(o, e1, x0),
		sketch.NewVerticalDistance(o, b0, notchY0))
	return sk
}

// PanPose turns the pan deg degrees about its pivot; positive presses the disc down.
func PanPose(deg float64) r3.Transform {
	return mustPair(r3.RotationAround(r3.Vec{Y: PanPivot[0], Z: PanPivot[1]}, r3.Vec{X: 1}, units.Degrees(deg)))
}

// DogPose turns the dog deg degrees about its pivot; positive throws it up, off the jaw.
func DogPose(deg float64) r3.Transform {
	return mustPair(r3.RotationAround(r3.Vec{Y: DogPivot[0], Z: DogPivot[1]}, r3.Vec{X: 1}, units.Degrees(-deg)))
}
