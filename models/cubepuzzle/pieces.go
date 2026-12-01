package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Barrel and center cutter dimensions.
const (
	barrelHalf        = 9.75 // the barrel's vertical lines lie 0.5 outside the block's +-9.25 faces
	barrelConeRise    = 1.5  // the cone line tops lie this far above the circle at the block face
	barrelConeOverrun = 1.0  // each cone line extends this far past the circle crossing, into the circle
	slabLimit         = 40.0 // the slab box reaches this far from the origin
	armLimit          = 24.0 // the arm blob's outer plane
	armInner          = 4.0  // the arm blob's inner plane
	centerCutterFloor = 9.0  // the center cutter's bottom, axial
	centerCutterReach = 14.0 // the center cutter's outer cylinder
	centerRootRound   = 0.5  // the tube and cap root round
	tubeEndChamfer    = 0.6  // leg of the tube-end outer chamfer
	boreFloor         = 14.0 // axial start of the center bores
	boreRoofMargin    = 0.5  // the bores' top plane lies this far inside the pocket tool's void
	boundsTolerance   = 1e-6 // tolerance when reading a straight profile edge
	arcTolerance      = 0.01 // tolerance when reading a sampled arc
)

// box builds a rectangle sketch on the plane z = z0 and extrudes it by z1 - z0 along +z.
func box(ctx context.Context, doc *decad.Document, x0, x1, y0, y1, z0, z1 float64) (*decad.Body, *sketch.Sketch,
	error) {
	f, err := standardFrame(r3.Vec{Z: z0})
	if err != nil {
		return nil, nil, err
	}
	return prismFrom(ctx, doc, f, x0, y0, x1, y1, [4]float64{}, z1-z0)
}

// intersectWithBall intersects body with Ball(r) and collects the ball's sketch.
func intersectWithBall(ctx context.Context, doc *decad.Document, body *decad.Body, r float64,
	sks []*sketch.Sketch) (*decad.Body, []*sketch.Sketch, error) {
	b, bsk, err := ball(ctx, doc, r)
	if err != nil {
		return nil, nil, err
	}
	out, err := decad.Intersect(body, b).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("intersect with ball: %w", err)
	}
	return out, append(sks, bsk), nil
}

// cornerOps are the uncombined operands of the canonical corner: the piece is (CornerBlock union FootBlob) - BallRin.
type cornerOps struct {
	CornerBlock, FootBlob, BallRin *decad.Body
	sketches                       []*sketch.Sketch
}

// cornerOperands builds the operands of the canonical corner.
func cornerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (cornerOps, error) {
	var ops cornerOps
	blk, sks, err := cornerBlock(ctx, doc, p)
	if err != nil {
		return ops, err
	}
	ops.CornerBlock = blk
	if err := checkCtx(ctx, "corner foot"); err != nil {
		return ops, err
	}
	oct, bsk, err := box(ctx, doc, -slabLimit, -FootPlane, -slabLimit, -FootPlane, -slabLimit, -FootPlane)
	if err != nil {
		return ops, wrap("corner foot box", err)
	}
	sks = append(sks, bsk)
	v := r3.Vec{X: -FootPlane, Y: -FootPlane, Z: -FootPlane}
	meet := edgeSet(lineAt(v, dirX), lineAt(v, dirY), lineAt(v, dirZ))
	if oct, err = decad.Fillet(oct, meet, mm(FootRound)).Do(ctx); err != nil {
		return ops, wrap("corner foot round", err)
	}
	if ops.FootBlob, sks, err = intersectWithBall(ctx, doc, oct, dm.Rout, sks); err != nil {
		return ops, wrap("corner foot blob", err)
	}
	rin, rsk, err := ball(ctx, doc, Rin)
	if err != nil {
		return ops, wrap("corner inner ball", err)
	}
	ops.BallRin = rin
	ops.sketches = append(sks, rsk)
	return ops, nil
}

// cornerPiece builds the canonical corner at the (-,-,-) octant with its three tile pockets cut.
func cornerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	ops, err := cornerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "corner piece"); err != nil {
		return nil, nil, err
	}
	joined, err := decad.Union(ops.CornerBlock, ops.FootBlob).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner union", err)
	}
	core, err := decad.Cut(joined, ops.BallRin).Do(ctx)
	if err != nil {
		return nil, nil, wrap("corner inner cut", err)
	}
	body, sks, err := cutPockets(ctx, doc, p, "corner", core, cornerPoses, ops.sketches)
	if err != nil {
		return nil, nil, err
	}
	if !body.IsSolid() {
		return nil, nil, fmt.Errorf("cubepuzzle: corner piece is not solid")
	}
	return body, sks, nil
}

// edgeOps are the uncombined operands of the canonical edge: the piece is
// ((EdgeBlock union ArmBlob) - S) - BallRin.
type edgeOps struct {
	EdgeBlock, ArmBlob, S, BallRin *decad.Body
	sketches                       []*sketch.Sketch
}

// edgeOperands builds the operands of the canonical edge along X at y, z < 0.
func edgeOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (edgeOps, error) {
	var ops edgeOps
	blk, sks, err := edgeBlock(ctx, doc, p)
	if err != nil {
		return ops, err
	}
	ops.EdgeBlock = blk
	if err := checkCtx(ctx, "edge arm"); err != nil {
		return ops, err
	}
	w := dm.TongueHalfWidth
	arm, asc, err := box(ctx, doc, -(w + 1), w+1, -armLimit, -armInner, -armLimit, -armInner)
	if err != nil {
		return ops, wrap("edge arm box", err)
	}
	sks = append(sks, asc)
	if ops.ArmBlob, sks, err = intersectWithBall(ctx, doc, arm, dm.Rout, sks); err != nil {
		return ops, wrap("edge arm blob", err)
	}
	slab, ssk, err := box(ctx, doc, -w, w, -slabLimit, -TongueTip, -slabLimit, -TongueTip)
	if err != nil {
		return ops, wrap("edge slab box", err)
	}
	sks = append(sks, ssk)
	barrel, bsk, err := barrelX(ctx, doc)
	if err != nil {
		return ops, wrap("edge barrel", err)
	}
	sks = append(sks, bsk)
	if ops.S, err = decad.Cut(barrel, slab).Do(ctx); err != nil {
		return ops, wrap("edge barrel cut", err)
	}
	rin, rsk, err := ball(ctx, doc, Rin)
	if err != nil {
		return ops, wrap("edge inner ball", err)
	}
	ops.BallRin = rin
	ops.sketches = append(sks, rsk)
	return ops, nil
}

// edgePiece builds the canonical edge along X at y, z < 0 with its two tile pockets cut.
func edgePiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	ops, err := edgeOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "edge piece"); err != nil {
		return nil, nil, err
	}
	joined, err := decad.Union(ops.EdgeBlock, ops.ArmBlob).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge union", err)
	}
	shaped, err := decad.Cut(joined, ops.S).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge barrel cut", err)
	}
	core, err := decad.Cut(shaped, ops.BallRin).Do(ctx)
	if err != nil {
		return nil, nil, wrap("edge inner cut", err)
	}
	body, sks, err := cutPockets(ctx, doc, p, "edge", core, edgePoses, ops.sketches)
	if err != nil {
		return nil, nil, err
	}
	if !body.IsSolid() {
		return nil, nil, fmt.Errorf("cubepuzzle: edge piece is not solid")
	}
	return body, sks, nil
}

// barrelX builds the barrel of the edge piece: a revolve about the X axis of the region under the larger of the
// circle of radius Ru and the two 45 degree cone lines. The sketch is built from a whole circle, so Decad records Ru
// exactly, and the region is the union of three of the sketch's regions.
func barrelX(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch, error) {
	f, err := standardFrame(r3.Vec{})
	if err != nil {
		return nil, nil, err
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	g := buildBarrelSketch(sk)
	if err := solveVerified(ctx, sk); err != nil {
		return nil, nil, err
	}
	union, err := barrelRegion(sk, g)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Revolve(doc, sk, union, decad.ConstructionAxis{Dir: dirX}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("revolve barrel: %w", err)
	}
	return body, sk, nil
}

// barrelGeometry holds the closed-form values of the barrel sketch.
type barrelGeometry struct {
	rhoE, xA float64
}

// newBarrelGeometry computes rhoE = sqrt(Ru^2 - 9.25^2), c = rhoE - 8.25 and xA, where the line rho = c + x meets
// the circle.
func newBarrelGeometry() (barrelGeometry, float64) {
	rhoE := math.Sqrt(Ru*Ru - EdgeHalfLength*EdgeHalfLength)
	c := rhoE - (barrelHalf - 1.5)
	xA := (-c + math.Sqrt(2*Ru*Ru-c*c)) / 2
	return barrelGeometry{rhoE: rhoE, xA: xA}, c
}

// buildBarrelSketch adds the barrel's entities and constraints to sk: the circle, the axis line, and for each side a
// vertical line and a 45 degree cone line.
func buildBarrelSketch(sk *sketch.Sketch) barrelGeometry {
	g, c := newBarrelGeometry()
	origin := sk.Origin()
	circ := sk.CreateCircle(origin, Ru)
	sk.AddConstraint(sketch.NewRadius(circ, Ru))

	a0 := sk.CreatePoint(-(Ru + 1), 0)
	a1 := sk.CreatePoint(Ru+1, 0)
	ax := sk.CreateLine(a0, a1)
	sk.AddConstraint(
		sketch.NewHorizontal(ax),
		sketch.NewPointOnLine(origin, ax),
		sketch.NewHorizontalDistance(origin, a1, Ru+1),
		sketch.NewHorizontalDistance(origin, a0, -(Ru+1)),
	)

	off := 1 / math.Sqrt2
	lt := (barrelHalf-g.xA)*math.Sqrt2 + barrelConeOverrun
	for _, s := range []float64{1, -1} {
		v0 := sk.CreatePoint(s*barrelHalf, 0)
		t := sk.CreatePoint(s*barrelHalf, g.rhoE+barrelConeRise)
		c0 := sk.CreatePoint(s*(g.xA-off), c+g.xA-off)
		vl := sk.CreateLine(v0, t)
		var cl *sketch.Line
		angle := 45.0
		if s > 0 {
			cl = sk.CreateLine(c0, t)
		} else {
			cl = sk.CreateLine(t, c0)
			angle = -45
		}
		sk.AddConstraint(
			sketch.NewPointOnLine(v0, ax),
			sketch.NewHorizontalDistance(origin, v0, s*barrelHalf),
			sketch.NewVertical(vl),
			sketch.NewVerticalDistance(origin, t, g.rhoE+barrelConeRise),
			sketch.NewAngle(ax, cl, angle),
			sketch.NewDistance(c0, t, lt),
		)
	}
	return g
}

// profileBounds returns the bounding box of a profile's outer boundary, read from its sampled polylines.
func profileBounds(p *sketch.Profile) (minX, maxX, minY, maxY float64, ok bool) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, e := range p.Outer {
		for _, pt := range e.Polyline {
			minX, maxX = math.Min(minX, pt[0]), math.Max(maxX, pt[0])
			minY, maxY = math.Min(minY, pt[1]), math.Max(maxY, pt[1])
			ok = true
		}
	}
	return minX, maxX, minY, maxY, ok
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// barrelRegion unions the middle region and the two small regions of the barrel sketch.
func barrelRegion(sk *sketch.Sketch, g barrelGeometry) (*sketch.Profile, error) {
	var picked []int
	var sum float64
	profiles := sk.Profiles()
	for i, pr := range profiles {
		if !pr.Valid {
			continue
		}
		minX, maxX, minY, maxY, ok := profileBounds(pr)
		if !ok {
			continue
		}
		middle := near(minX, -barrelHalf, boundsTolerance) && near(maxX, barrelHalf, boundsTolerance) &&
			near(minY, 0, boundsTolerance) && maxY >= Ru-arcTolerance && maxY <= Ru+boundsTolerance
		lo, hi := math.Min(math.Abs(minX), math.Abs(maxX)), math.Max(math.Abs(minX), math.Abs(maxX))
		small := minX*maxX > 0 && near(lo, g.xA, arcTolerance) && near(hi, barrelHalf, boundsTolerance) &&
			minY > Ru/2 && near(maxY, g.rhoE+barrelConeRise, boundsTolerance)
		if middle || small {
			picked = append(picked, i)
			sum += pr.Area
		}
	}
	if len(picked) != 3 {
		return nil, fmt.Errorf("select barrel regions: want 3 regions, got %d", len(picked))
	}
	union, err := sk.UnionProfiles(picked...)
	if err != nil {
		return nil, fmt.Errorf("union barrel regions: %w", err)
	}
	if !near(union.Area, sum, 1e-9) {
		return nil, fmt.Errorf("union barrel regions: area %g differs from the sum %g", union.Area, sum)
	}
	return union, nil
}

// centerOps are the uncombined operands of the canonical center: the piece is (CenterBlock - CenterCutter) - Bores.
type centerOps struct {
	CenterBlock, CenterCutter, Bores *decad.Body
	sketches                         []*sketch.Sketch
}

// centerOperands builds the operands of the canonical center on -Z.
func centerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (centerOps, error) {
	var ops centerOps
	blk, sks, err := centerBlock(ctx, doc, p)
	if err != nil {
		return ops, err
	}
	ops.CenterBlock = blk
	if err := checkCtx(ctx, "center cutter"); err != nil {
		return ops, err
	}
	down := r3.Vec{Z: -1}
	cutter, csk, err := revolveRho(ctx, doc, r3.Vec{}, down, func(sk *sketch.Sketch) error {
		return buildCenterCutter(sk, dm)
	})
	if err != nil {
		return ops, wrap("center cutter", err)
	}
	ops.CenterCutter = cutter
	bores, bsk, err := revolveRho(ctx, doc, r3.Vec{}, down, func(sk *sketch.Sketch) error {
		return buildCenterBores(sk, dm)
	})
	if err != nil {
		return ops, wrap("center bores", err)
	}
	ops.Bores = bores
	ops.sketches = append(sks, csk, bsk)
	return ops, nil
}

// buildCenterCutter draws the closed profile of the center cutter in (rho, a): the bottom, the outer cylinder, the
// plane a = CenterCut, the arc of the Ru circle, the R0.5 root round, the tube wall, the 45 degree tube-end chamfer
// and the tube-end plane.
func buildCenterCutter(sk *sketch.Sketch, dm Dimensions) error {
	origin := sk.Origin()
	te := dm.CenterTubeEnd
	rhoC := math.Sqrt(Ru*Ru - CenterCut*CenterCut)
	tubeA := math.Sqrt(Ru*Ru - CenterTubeRadius*CenterTubeRadius)

	p0 := sk.CreatePoint(0, centerCutterFloor)
	p1 := sk.CreatePoint(centerCutterReach, centerCutterFloor)
	p2 := sk.CreatePoint(centerCutterReach, CenterCut)
	p3 := sk.CreatePoint(rhoC, CenterCut)
	corner := sk.CreatePoint(CenterTubeRadius, tubeA)
	p4 := sk.CreatePoint(CenterTubeRadius, te+tubeEndChamfer)
	p5 := sk.CreatePoint(CenterTubeRadius-tubeEndChamfer, te)
	p6 := sk.CreatePoint(0, te)

	axisLine(sk, p0, p1, true, centerCutterFloor)
	axisLine(sk, p1, p2, false, centerCutterReach)
	axisLine(sk, p2, p3, true, CenterCut)
	arc := sk.CreateArc(origin, p3, corner)
	sk.AddConstraint(sketch.NewRadius(arc, Ru))
	wall := sk.CreateLine(corner, p4)
	sk.AddConstraint(
		sketch.NewVertical(wall),
		sketch.NewHorizontalDistance(origin, p4, CenterTubeRadius),
		sketch.NewVerticalDistance(origin, p4, te+tubeEndChamfer),
	)
	chamfer := sk.CreateLine(p4, p5)
	tubeEnd := sk.CreateLine(p5, p6)
	sk.AddConstraint(
		sketch.NewVerticalDistance(origin, p5, te),
		sketch.NewHorizontal(tubeEnd),
		sketch.NewAngle(tubeEnd, chamfer, 45),
	)
	axisLine(sk, p6, p0, false, 0)
	if _, err := sketch.CreateFillet(sk, arc, wall, corner, centerRootRound); err != nil {
		return fmt.Errorf("round center root: %w", err)
	}
	return nil
}

// buildCenterBores draws the closed profile of the center bores in (rho, a): the journal bore, its 45 degree top
// chamfer, the shoulder, the counterbore and the roof.
func buildCenterBores(sk *sketch.Sketch, dm Dimensions) error {
	origin := sk.Origin()
	shoulder := dm.CenterShoulder
	roof := dm.PocketFloor + boreRoofMargin

	b0 := sk.CreatePoint(0, boreFloor)
	b1 := sk.CreatePoint(dm.CenterBoreRadius, boreFloor)
	b2 := sk.CreatePoint(dm.CenterBoreRadius, shoulder-boreTopChamfer)
	b3 := sk.CreatePoint(dm.CenterBoreTop, shoulder)
	b4 := sk.CreatePoint(CounterboreRadius, shoulder)
	b5 := sk.CreatePoint(CounterboreRadius, roof)
	b6 := sk.CreatePoint(0, roof)

	axisLine(sk, b0, b1, true, boreFloor)
	wall := axisLine(sk, b1, b2, false, dm.CenterBoreRadius)
	chamfer := sk.CreateLine(b2, b3)
	sk.AddConstraint(
		sketch.NewVerticalDistance(origin, b2, shoulder-boreTopChamfer),
		sketch.NewAngle(wall, chamfer, -45),
	)
	axisLine(sk, b3, b4, true, shoulder)
	axisLine(sk, b4, b5, false, CounterboreRadius)
	axisLine(sk, b5, b6, true, roof)
	axisLine(sk, b6, b0, false, 0)
	return nil
}

// centerPiece builds the canonical center on -Z with its tile pocket cut.
func centerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	ops, err := centerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "center piece"); err != nil {
		return nil, nil, err
	}
	shaped, err := decad.Cut(ops.CenterBlock, ops.CenterCutter).Do(ctx)
	if err != nil {
		return nil, nil, wrap("center cutter cut", err)
	}
	core, err := decad.Cut(shaped, ops.Bores).Do(ctx)
	if err != nil {
		return nil, nil, wrap("center bores cut", err)
	}
	body, sks, err := cutPockets(ctx, doc, p, "center", core, centerPoses, ops.sketches)
	if err != nil {
		return nil, nil, err
	}
	if !body.IsSolid() {
		return nil, nil, fmt.Errorf("cubepuzzle: center piece is not solid")
	}
	return body, sks, nil
}

// pieceOperands builds the named CSG operands of one canonical piece, live and uncombined. The keys are CornerBlock,
// FootBlob and BallRin for "corner"; EdgeBlock, ArmBlob, S and BallRin for "edge"; CenterBlock, CenterCutter and
// Bores for "center".
func pieceOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions, piece string) (
	map[string]*decad.Body, error) {
	switch piece {
	case "corner":
		ops, err := cornerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"CornerBlock": ops.CornerBlock, "FootBlob": ops.FootBlob, "BallRin": ops.BallRin,
		}, nil
	case "edge":
		ops, err := edgeOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"EdgeBlock": ops.EdgeBlock, "ArmBlob": ops.ArmBlob, "S": ops.S, "BallRin": ops.BallRin,
		}, nil
	case "center":
		ops, err := centerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"CenterBlock": ops.CenterBlock, "CenterCutter": ops.CenterCutter, "Bores": ops.Bores,
		}, nil
	default:
		return nil, fmt.Errorf("cubepuzzle: piece must be corner, edge or center, got %q", piece)
	}
}
