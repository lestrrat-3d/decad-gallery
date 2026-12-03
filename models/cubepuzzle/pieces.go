package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

const (
	barrelHalfWidth = 9.75 // BarrelX planes lie 0.5 outside the block's +-9.25 faces
	barrelOverrun   = 1.0  // each cone line extends this far past the circle
	profileLine     = 1e-6 // tolerance of a straight line's extent in the barrel regions
	profileArc      = 0.01 // tolerance of a sampled arc's extent in the barrel regions
	cutterFloor     = 9.0  // CenterCutter bottom, 0.75 below the block's inner face
	cutterRadius    = 14.0 // CenterCutter outer cylinder, outside the block's plan corners
	boresFloor      = 14.0 // Bores start, 1.25 below the tube end
	rootRound       = 0.5  // center root round
	tipRound        = 0.75 // largest tested 0.25 mm step passing the print-corner check; R1.0 fails at Rin
	chamferLeg      = 0.6  // tube-end outer chamfer leg
	tubeEndInner    = 3.9  // rho of the tube-end chamfer's lower end
	pocketBoreClear = 0.5  // Bores top lies this far inside the pocket tool
)

// box builds an extruded rectangle [x0,x1] x [y0,y1] x [z0,z1] from a fully constrained sketch on the plane z = z0.
func box(ctx context.Context, doc *decad.Document, x0, x1, y0, y1, z0, z1 float64) (*decad.Body, *sketch.Sketch,
	error) {
	f, err := xyFrame(r3.NewVec(0, 0, z0))
	if err != nil {
		return nil, nil, wrap("box frame", err)
	}
	return prismFrom(ctx, doc, f, x0, y0, x1, y1, [4]float64{}, z1-z0)
}

// cornerSet holds the operands of the canonical corner piece.
type cornerSet struct {
	Block, Foot, Ball *decad.Body
	Sketches          []*sketch.Sketch
}

// cornerOperands builds CornerBlock, FootBlob and Ball(Rin), uncombined.
func cornerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (cornerSet, error) {
	var set cornerSet
	var err error
	var sks []*sketch.Sketch
	if set.Block, sks, err = cornerBlock(ctx, doc, p); err != nil {
		return cornerSet{}, err
	}
	set.Sketches = append(set.Sketches, sks...)

	oct, sk, err := box(ctx, doc, -40, -FootPlane, -40, -FootPlane, -40, -FootPlane)
	if err != nil {
		return cornerSet{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	vertex := r3.NewVec(-FootPlane, -FootPlane, -FootPlane)
	if oct, err = filletBody(ctx, "foot octant round", oct,
		edgeSet(lineAt(vertex, dirX), lineAt(vertex, dirY), lineAt(vertex, dirZ)), FootRound); err != nil {
		return cornerSet{}, err
	}
	outer, sk, err := ball(ctx, doc, dm.Rout)
	if err != nil {
		return cornerSet{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	if set.Foot, err = intersectBodies(ctx, "foot blob", oct, outer); err != nil {
		return cornerSet{}, err
	}
	if set.Ball, sk, err = ball(ctx, doc, Rin); err != nil {
		return cornerSet{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	return set, nil
}

// cutPockets cuts one pocket tool per pose, one at a time.
func cutPockets(ctx context.Context, doc *decad.Document, p Params, b *decad.Body, poses []pocketPose,
	sketches []*sketch.Sketch) (*decad.Body, []*sketch.Sketch, error) {
	for _, pose := range poses {
		tool, sks, err := pocketTool(ctx, doc, p, pose)
		if err != nil {
			return nil, nil, err
		}
		sketches = append(sketches, sks...)
		if b, err = cutBody(ctx, "tile pocket", b, tool); err != nil {
			return nil, nil, err
		}
	}
	return b, sketches, nil
}

// cornerPiece builds the canonical corner at the (-,-,-) octant, with its pockets cut and no tiles.
func cornerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	set, err := cornerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	sketches := set.Sketches
	core, err := unionBodies(ctx, "corner block and foot", set.Block, set.Foot)
	if err != nil {
		return nil, nil, err
	}
	if core, err = cutBody(ctx, "corner inner sphere", core, set.Ball); err != nil {
		return nil, nil, err
	}
	if core, err = roundJ1(ctx, core, p, dm); err != nil {
		return nil, nil, err
	}
	corner, sketches, err := cutPockets(ctx, doc, p, core, cornerPoses, sketches)
	if err != nil {
		return nil, nil, err
	}
	if err := requireSolid(corner, "corner piece"); err != nil {
		return nil, nil, err
	}
	return corner, sketches, nil
}

// edgeParts holds the operands of the canonical edge piece.
type edgeParts struct {
	Block, Arm, S, Ball *decad.Body
	Sketches            []*sketch.Sketch
}

// edgeOperands builds EdgeBlock, ArmBlob, S and Ball(Rin), uncombined.
func edgeOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (edgeParts, error) {
	var set edgeParts
	var err error
	var sks []*sketch.Sketch
	if set.Block, sks, err = edgeBlock(ctx, doc, p); err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sks...)
	w := dm.TongueHalfWidth

	armBox, sk, err := box(ctx, doc, -(w + 1), w+1, -24, -4, -24, -4)
	if err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	outer, sk, err := ball(ctx, doc, dm.Rout)
	if err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	if set.Arm, err = intersectBodies(ctx, "arm blob", armBox, outer); err != nil {
		return edgeParts{}, err
	}

	slab, sk, err := box(ctx, doc, -w, w, -40, -TongueTip, -40, -TongueTip)
	if err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	slab, err = filletBody(ctx, "tongue tip rounds", slab, edgeSet(
		lineAt(r3.NewVec(-w, -TongueTip, -40), dirZ), lineAt(r3.NewVec(w, -TongueTip, -40), dirZ),
		lineAt(r3.NewVec(-w, -TongueTip, -40), dirX), lineAt(r3.NewVec(-w, -TongueTip, -TongueTip), dirX),
		lineAt(r3.NewVec(-w, -40, -TongueTip), dirY), lineAt(r3.NewVec(w, -40, -TongueTip), dirY),
		lineAt(r3.NewVec(-w, -40, -TongueTip), dirX),
	), tipRound)
	if err != nil {
		return edgeParts{}, err
	}
	barrel, sk, err := barrelX(ctx, doc)
	if err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	if set.S, err = cutBody(ctx, "barrel slab cut", barrel, slab); err != nil {
		return edgeParts{}, err
	}
	if set.Ball, sk, err = ball(ctx, doc, Rin); err != nil {
		return edgeParts{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	return set, nil
}

// edgePiece builds the canonical edge along X at y, z < 0, with its pockets cut and no tiles.
func edgePiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	set, err := edgeOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	sketches := set.Sketches
	core, err := unionBodies(ctx, "edge block and arm", set.Block, set.Arm)
	if err != nil {
		return nil, nil, err
	}
	if core, err = cutBody(ctx, "edge shell cut", core, set.S); err != nil {
		return nil, nil, err
	}
	if core, err = cutBody(ctx, "edge inner sphere", core, set.Ball); err != nil {
		return nil, nil, err
	}
	if core, err = roundJ2(ctx, core, p, dm); err != nil {
		return nil, nil, err
	}
	if core, err = roundJ3(ctx, core, p, dm); err != nil {
		return nil, nil, err
	}
	edge, sketches, err := cutPockets(ctx, doc, p, core, edgePoses, sketches)
	if err != nil {
		return nil, nil, err
	}
	if err := requireSolid(edge, "edge piece"); err != nil {
		return nil, nil, err
	}
	return edge, sketches, nil
}

// barrelLevels are the closed-form numbers of the barrel sketch.
type barrelLevels struct {
	rhoE, c, xA, length float64
}

func barrelNumbers() barrelLevels {
	rhoE := math.Sqrt(Ru*Ru - EdgeHalfLength*EdgeHalfLength)
	c := rhoE - 8.25
	xA := (-c + math.Sqrt(2*Ru*Ru-c*c)) / 2
	return barrelLevels{rhoE: rhoE, c: c, xA: xA, length: (barrelHalfWidth-xA)*math.Sqrt2 + barrelOverrun}
}

// drawBarrel adds the circle, axis, vertical lines and 45 degree cone lines of the barrel to sk. Sketch x is the X
// axis and sketch y is rho.
func drawBarrel(sk *sketch.Sketch) {
	n := barrelNumbers()
	o := sk.Origin()
	circle := sk.CreateCircle(o, Ru)
	a0 := sk.CreatePoint(-(Ru + 1), 0)
	a1 := sk.CreatePoint(Ru+1, 0)
	axis := sk.CreateLine(a0, a1)
	sk.AddConstraint(
		sketch.NewRadius(circle, Ru),
		sketch.NewHorizontal(axis),
		sketch.NewPointOnLine(o, axis),
		sketch.NewHorizontalDistance(o, a1, Ru+1),
		sketch.NewHorizontalDistance(o, a0, -(Ru+1)),
	)
	off := 1 / math.Sqrt2
	for _, s := range []float64{1, -1} {
		v0 := sk.CreatePoint(s*barrelHalfWidth, 0)
		t := sk.CreatePoint(s*barrelHalfWidth, n.rhoE+1.5)
		vertical := sk.CreateLine(v0, t)
		c0 := sk.CreatePoint(s*(n.xA-off), n.c+n.xA-off)
		var cone *sketch.Line
		if s > 0 {
			cone = sk.CreateLine(c0, t)
		} else {
			cone = sk.CreateLine(t, c0)
		}
		sk.AddConstraint(
			sketch.NewPointOnLine(v0, axis),
			sketch.NewHorizontalDistance(o, v0, s*barrelHalfWidth),
			sketch.NewVertical(vertical),
			sketch.NewVerticalDistance(o, t, n.rhoE+1.5),
			sketch.NewAngle(axis, cone, s*45),
			sketch.NewDistance(c0, t, n.length),
		)
	}
}

// extent returns the bounding box of the outer loop of a profile.
func extent(pr *sketch.Profile) (minX, maxX, minY, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, edge := range pr.Outer {
		for _, pt := range edge.Polyline {
			minX, maxX = math.Min(minX, pt[0]), math.Max(maxX, pt[0])
			minY, maxY = math.Min(minY, pt[1]), math.Max(maxY, pt[1])
		}
	}
	return minX, maxX, minY, maxY
}

func near(v, want, tol float64) bool {
	return math.Abs(v-want) <= tol
}

// barrelRegions returns the indices of the middle region and the two small regions of the barrel sketch.
func barrelRegions(sk *sketch.Sketch) ([]int, error) {
	n := barrelNumbers()
	floor := math.Sqrt(Ru*Ru - barrelHalfWidth*barrelHalfWidth)
	var middle, small []int
	for i, pr := range sk.Profiles() {
		if !pr.Valid || len(pr.Holes) != 0 {
			continue
		}
		minX, maxX, minY, maxY := extent(pr)
		switch {
		case near(minX, -barrelHalfWidth, profileLine) && near(maxX, barrelHalfWidth, profileLine) &&
			near(minY, 0, profileLine) && near(maxY, Ru, profileArc):
			middle = append(middle, i)
		case minX*maxX > 0 && near(math.Min(math.Abs(minX), math.Abs(maxX)), n.xA, profileArc) &&
			near(math.Max(math.Abs(minX), math.Abs(maxX)), barrelHalfWidth, profileLine) &&
			near(minY, floor, profileArc) && near(maxY, n.rhoE+1.5, profileLine):
			small = append(small, i)
		}
	}
	if len(middle) != 1 || len(small) != 2 {
		return nil, fmt.Errorf("select barrel regions: want 1 middle and 2 small regions, got %d and %d",
			len(middle), len(small))
	}
	return append(middle, small...), nil
}

// barrelProfile solves and verifies the barrel sketch and returns the union of its middle and two small regions.
func barrelProfile(ctx context.Context, sk *sketch.Sketch) (*sketch.Profile, error) {
	if err := solveVerified(ctx, sk); err != nil {
		return nil, err
	}
	indices, err := barrelRegions(sk)
	if err != nil {
		return nil, err
	}
	profiles := sk.Profiles()
	var sum float64
	for _, i := range indices {
		sum += profiles[i].Area
	}
	union, err := sk.UnionProfiles(indices...)
	if err != nil {
		return nil, fmt.Errorf("union barrel regions: %w", err)
	}
	if !near(union.Area, sum, 1e-9) {
		return nil, fmt.Errorf("union barrel regions: area %g differs from the sum %g", union.Area, sum)
	}
	return union, nil
}

// barrelX builds BarrelX: the revolve about the X axis of the circle-built barrel profile.
func barrelX(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch, error) {
	if err := checkCtx(ctx, "barrel"); err != nil {
		return nil, nil, err
	}
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("barrel frame", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("barrel sketch", err)
	}
	drawBarrel(sk)
	profile, err := barrelProfile(ctx, sk)
	if err != nil {
		return nil, nil, wrap("barrel sketch", err)
	}
	body, err := decad.Revolve(doc, sk, profile,
		decad.ConstructionAxis{Origin: r3.Vec{}, Dir: dirX}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, wrap("barrel revolve", err)
	}
	return body, sk, nil
}

// centerSet holds the operands of the canonical center piece.
type centerSet struct {
	Block, Cutter, Bores *decad.Body
	Sketches             []*sketch.Sketch
}

// centerAxis is the outward axis of the canonical center.
var centerAxis = r3.NewVec(0, 0, -1)

// centerOperands builds CenterBlock, CenterCutter and Bores, uncombined.
func centerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (centerSet, error) {
	var set centerSet
	var err error
	var sk *sketch.Sketch
	var sks []*sketch.Sketch
	if set.Block, sks, err = centerBlock(ctx, doc, p); err != nil {
		return centerSet{}, err
	}
	set.Sketches = append(set.Sketches, sks...)
	if set.Cutter, sk, err = revolveRho(ctx, doc, r3.Vec{}, centerAxis, func(s *sketch.Sketch) error {
		return drawCenterCutter(s, dm)
	}); err != nil {
		return centerSet{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	if set.Bores, sk, err = revolveRho(ctx, doc, r3.Vec{}, centerAxis, func(s *sketch.Sketch) error {
		drawCenterBores(s, dm)
		return nil
	}); err != nil {
		return centerSet{}, err
	}
	set.Sketches = append(set.Sketches, sk)
	return set, nil
}

// drawCenterCutter draws the CenterCutter profile in (rho, a): the root round is a sketch fillet.
func drawCenterCutter(sk *sketch.Sketch, dm Dimensions) error {
	o := sk.Origin()
	rhoC := math.Sqrt(Ru*Ru - CenterCut*CenterCut)
	crossing := math.Sqrt(Ru*Ru - CenterTubeRadius*CenterTubeRadius)
	tubeEnd := dm.CenterTubeEnd
	p0 := sk.CreatePoint(0, cutterFloor)
	p1 := sk.CreatePoint(cutterRadius, cutterFloor)
	p2 := sk.CreatePoint(cutterRadius, CenterCut)
	p3 := sk.CreatePoint(rhoC, CenterCut)
	x := sk.CreatePoint(CenterTubeRadius, crossing)
	c := sk.CreatePoint(CenterTubeRadius, tubeEnd+chamferLeg)
	d := sk.CreatePoint(tubeEndInner, tubeEnd)
	e := sk.CreatePoint(0, tubeEnd)
	l01 := sk.CreateLine(p0, p1)
	l12 := sk.CreateLine(p1, p2)
	l23 := sk.CreateLine(p2, p3)
	arc := sk.CreateArc(o, p3, x)
	tube := sk.CreateLine(x, c)
	chamfer := sk.CreateLine(c, d)
	axisLine := sk.CreateLine(d, e)
	closure := sk.CreateLine(e, p0)
	sk.AddConstraint(
		sketch.NewVertical(closure), sketch.NewPointOnLine(o, closure),
		sketch.NewVerticalDistance(o, p0, cutterFloor), sketch.NewVerticalDistance(o, e, tubeEnd),
		sketch.NewHorizontal(l01), sketch.NewHorizontalDistance(o, p1, cutterRadius),
		sketch.NewVertical(l12), sketch.NewVerticalDistance(o, p2, CenterCut),
		sketch.NewHorizontal(l23), sketch.NewRadius(arc, Ru),
		sketch.NewVertical(tube), sketch.NewDistancePointLine(o, tube, CenterTubeRadius),
		sketch.NewVerticalDistance(o, c, tubeEnd+chamferLeg),
		sketch.NewHorizontal(axisLine), sketch.NewAngle(axisLine, chamfer, 45),
	)
	_, err := sketch.CreateFillet(sk, arc, tube, x, rootRound)
	return err
}

// drawCenterBores draws the Bores profile in (rho, a), a closed polygon with a 45 degree bore-top chamfer.
func drawCenterBores(sk *sketch.Sketch, dm Dimensions) {
	o := sk.Origin()
	shoulder := dm.CenterShoulder
	top := dm.PocketFloor + pocketBoreClear
	points := []*sketch.Point{
		sk.CreatePoint(0, boresFloor),
		sk.CreatePoint(dm.CenterBoreRadius, boresFloor),
		sk.CreatePoint(dm.CenterBoreRadius, shoulder-boreTopLeg),
		sk.CreatePoint(dm.CenterBoreTop, shoulder),
		sk.CreatePoint(CounterboreRadius, shoulder),
		sk.CreatePoint(CounterboreRadius, top),
		sk.CreatePoint(0, top),
	}
	var l [7]*sketch.Line
	for i := range l {
		l[i] = sk.CreateLine(points[i], points[(i+1)%len(points)])
	}
	sk.AddConstraint(
		sketch.NewHorizontal(l[0]), sketch.NewVertical(l[1]), sketch.NewHorizontal(l[3]),
		sketch.NewVertical(l[4]), sketch.NewHorizontal(l[5]), sketch.NewVertical(l[6]),
		lineAtDistance(sk, l[0], boresFloor), lineAtDistance(sk, l[1], dm.CenterBoreRadius),
		lineAtDistance(sk, l[3], shoulder), lineAtDistance(sk, l[4], CounterboreRadius),
		lineAtDistance(sk, l[5], top), lineAtDistance(sk, l[6], 0),
		sketch.NewVerticalDistance(o, points[2], shoulder-boreTopLeg),
		sketch.NewAngle(l[2], l[3], -45),
	)
}

// centerPiece builds the canonical center on -Z, with its pocket cut and no tile.
func centerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	set, err := centerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	core, err := cutBody(ctx, "center cutter", set.Block, set.Cutter)
	if err != nil {
		return nil, nil, err
	}
	if core, err = cutBody(ctx, "center bores", core, set.Bores); err != nil {
		return nil, nil, err
	}
	center, sketches, err := cutPockets(ctx, doc, p, core, centerPoses, set.Sketches)
	if err != nil {
		return nil, nil, err
	}
	if err := requireSolid(center, "center piece"); err != nil {
		return nil, nil, err
	}
	return center, sketches, nil
}

// pieceOperands builds the named CSG operands of one canonical piece, live and uncombined. piece is "corner",
// "edge" or "center".
func pieceOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions, piece string) (
	map[string]*decad.Body, error) {
	switch piece {
	case "corner":
		set, err := cornerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{"CornerBlock": set.Block, "FootBlob": set.Foot, "BallRin": set.Ball}, nil
	case "edge":
		set, err := edgeOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"EdgeBlock": set.Block, "ArmBlob": set.Arm, "S": set.S, "BallRin": set.Ball,
		}, nil
	case "center":
		set, err := centerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{"CenterBlock": set.Block, "CenterCutter": set.Cutter, "Bores": set.Bores}, nil
	default:
		return nil, fmt.Errorf("cubepuzzle: piece must be corner, edge or center, got %q", piece)
	}
}
