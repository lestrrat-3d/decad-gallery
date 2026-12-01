package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// requireSolid returns an error naming the part when b is not a solid.
func requireSolid(b *decad.Body, part string) error {
	if !b.IsSolid() {
		return fmt.Errorf("cubepuzzle: %s: body is not solid", part)
	}
	return nil
}

// cornerParts are the uncombined operands of the canonical corner.
type cornerParts struct {
	Block, Foot, BallRin *decad.Body
	Sketches             []*sketch.Sketch
}

// cornerOperands builds the corner block, the foot blob and Ball(Rin).
func cornerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (cornerParts, error) {
	var parts cornerParts
	block, sks, err := cornerBlock(ctx, doc, p)
	if err != nil {
		return parts, err
	}
	parts.Block = block
	parts.Sketches = append(parts.Sketches, sks...)
	if err := checkCtx(ctx, "before corner foot"); err != nil {
		return parts, err
	}
	oct, sk, err := box(ctx, doc, -40, -FootPlane, -40, -FootPlane, -40, -FootPlane)
	if err != nil {
		return parts, wrap("foot octant", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	v := r3.Vec{X: -FootPlane, Y: -FootPlane, Z: -FootPlane}
	meeting := decad.Edges(decad.EndpointAt(v), decad.ParallelTo(dirX)).
		Or(decad.EndpointAt(v), decad.ParallelTo(dirY)).
		Or(decad.EndpointAt(v), decad.ParallelTo(dirZ))
	if oct, err = decad.Fillet(oct, meeting, mm(FootRound)).Do(ctx); err != nil {
		return parts, wrap("foot octant round", err)
	}
	outer, sk, err := ball(ctx, doc, dm.Rout)
	if err != nil {
		return parts, wrap("foot outer ball", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	if parts.Foot, err = decad.Intersect(oct, outer).Do(ctx); err != nil {
		return parts, wrap("foot blob", err)
	}
	inner, sk, err := ball(ctx, doc, Rin)
	if err != nil {
		return parts, wrap("inner ball", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	parts.BallRin = inner
	return parts, nil
}

// cornerPiece builds the canonical corner at the (-,-,-) octant, with its three tile pockets cut and no tiles.
func cornerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	parts, err := cornerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "before corner join"); err != nil {
		return nil, nil, err
	}
	joined, err := decad.Union(parts.Block, parts.Foot).Do(ctx)
	if err != nil {
		return nil, nil, wrap("join corner block and foot", err)
	}
	core, err := decad.Cut(joined, parts.BallRin).Do(ctx)
	if err != nil {
		return nil, nil, wrap("cut corner inner ball", err)
	}
	piece, sks, err := cutPockets(ctx, doc, p, core, cornerPoses)
	if err != nil {
		return nil, nil, wrap("corner pockets", err)
	}
	if err := requireSolid(piece, "corner piece"); err != nil {
		return nil, nil, err
	}
	return piece, append(parts.Sketches, sks...), nil
}

// edgeParts are the uncombined operands of the canonical edge.
type edgeParts struct {
	Block, Arm, S, BallRin *decad.Body
	Sketches               []*sketch.Sketch
}

// edgeOperands builds the edge block, the arm blob, the shell cutter S and Ball(Rin).
func edgeOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (edgeParts, error) {
	var parts edgeParts
	w := dm.TongueHalfWidth
	block, sks, err := edgeBlock(ctx, doc, p)
	if err != nil {
		return parts, err
	}
	parts.Block = block
	parts.Sketches = append(parts.Sketches, sks...)
	if err := checkCtx(ctx, "before edge arm"); err != nil {
		return parts, err
	}
	armBox, sk, err := box(ctx, doc, -(w + 1), w+1, -24, -4, -24, -4)
	if err != nil {
		return parts, wrap("arm box", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	outer, sk, err := ball(ctx, doc, dm.Rout)
	if err != nil {
		return parts, wrap("arm outer ball", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	if parts.Arm, err = decad.Intersect(armBox, outer).Do(ctx); err != nil {
		return parts, wrap("arm blob", err)
	}
	slab, sk, err := box(ctx, doc, -w, w, -40, -TongueTip, -40, -TongueTip)
	if err != nil {
		return parts, wrap("slab box", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	barrel, sk, err := barrelX(ctx, doc)
	if err != nil {
		return parts, wrap("barrel", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	if parts.S, err = decad.Cut(barrel, slab).Do(ctx); err != nil {
		return parts, wrap("barrel cut by slab", err)
	}
	inner, sk, err := ball(ctx, doc, Rin)
	if err != nil {
		return parts, wrap("inner ball", err)
	}
	parts.Sketches = append(parts.Sketches, sk)
	parts.BallRin = inner
	return parts, nil
}

// edgePiece builds the canonical edge along X at y, z < 0, with its two tile pockets cut and no tiles.
func edgePiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	parts, err := edgeOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "before edge join"); err != nil {
		return nil, nil, err
	}
	joined, err := decad.Union(parts.Block, parts.Arm).Do(ctx)
	if err != nil {
		return nil, nil, wrap("join edge block and arm", err)
	}
	shelled, err := decad.Cut(joined, parts.S).Do(ctx)
	if err != nil {
		return nil, nil, wrap("cut edge shell cutter", err)
	}
	core, err := decad.Cut(shelled, parts.BallRin).Do(ctx)
	if err != nil {
		return nil, nil, wrap("cut edge inner ball", err)
	}
	piece, sks, err := cutPockets(ctx, doc, p, core, edgePoses)
	if err != nil {
		return nil, nil, wrap("edge pockets", err)
	}
	if err := requireSolid(piece, "edge piece"); err != nil {
		return nil, nil, err
	}
	return piece, append(parts.Sketches, sks...), nil
}

// extent is the bounding box of a boundary polyline.
type extent struct{ minX, maxX, minY, maxY float64 }

// profileExtent returns the extent of the points of a profile's outer boundary.
func profileExtent(pr *sketch.Profile) (extent, bool) {
	e := extent{minX: math.Inf(1), maxX: math.Inf(-1), minY: math.Inf(1), maxY: math.Inf(-1)}
	n := 0
	for _, edge := range pr.Outer {
		for _, pt := range edge.Polyline {
			e.minX, e.maxX = math.Min(e.minX, pt[0]), math.Max(e.maxX, pt[0])
			e.minY, e.maxY = math.Min(e.minY, pt[1]), math.Max(e.maxY, pt[1])
			n++
		}
	}
	return e, n > 0
}

// near reports whether a and b differ by at most tol.
func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// barrelSketch draws the circle-built barrel profile (x, rho), solves and verifies it, and returns it with the union
// of the middle region and the two small regions between the circle, a cone line and a vertical line.
func barrelSketch(ctx context.Context) (*sketch.Sketch, *sketch.Profile, error) {
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, fmt.Errorf("barrel frame: %w", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	const half = LayerInner
	rhoE := math.Sqrt(Ru*Ru - EdgeHalfLength*EdgeHalfLength)
	c := rhoE - 8.25
	xA := (-c + math.Sqrt(2*Ru*Ru-c*c)) / 2
	lt := (half-xA)*math.Sqrt2 + 1.0
	origin := sk.Origin()

	circ := sk.CreateCircle(origin, Ru)
	a0 := sk.CreatePoint(-(Ru + 1), 0)
	a1 := sk.CreatePoint(Ru+1, 0)
	axis := sk.CreateLine(a0, a1)
	sk.AddConstraint(
		sketch.NewRadius(circ, Ru),
		sketch.NewHorizontal(axis),
		sketch.NewPointOnLine(origin, axis),
		sketch.NewHorizontalDistance(origin, a1, Ru+1),
		sketch.NewHorizontalDistance(origin, a0, -(Ru+1)),
	)
	d := xA - 1/math.Sqrt2
	for _, s := range []float64{1, -1} {
		v0 := sk.CreatePoint(s*half, 0)
		t := sk.CreatePoint(s*half, rhoE+1.5)
		c0 := sk.CreatePoint(s*d, c+d)
		vl := sk.CreateLine(v0, t)
		var cl *sketch.Line
		var angle float64
		if s > 0 {
			cl, angle = sk.CreateLine(c0, t), 45
		} else {
			cl, angle = sk.CreateLine(t, c0), -45
		}
		sk.AddConstraint(
			sketch.NewPointOnLine(v0, axis),
			sketch.NewHorizontalDistance(origin, v0, s*half),
			sketch.NewVertical(vl),
			sketch.NewVerticalDistance(origin, t, rhoE+1.5),
			sketch.NewAngle(axis, cl, angle),
			sketch.NewDistance(c0, t, lt),
		)
	}
	if err := solveVerified(ctx, sk); err != nil {
		return nil, nil, err
	}
	profiles := sk.Profiles()
	var middle, small []int
	for i, pr := range profiles {
		if !pr.Valid || len(pr.Holes) != 0 {
			continue
		}
		e, ok := profileExtent(pr)
		if !ok {
			continue
		}
		switch {
		case near(e.minX, -half, 0.01) && near(e.maxX, half, 0.01) && near(e.minY, 0, 1e-6) && near(e.maxY, Ru, 0.01):
			middle = append(middle, i)
		case near(e.maxY, rhoE+1.5, 1e-6) && near(e.minY, math.Sqrt(Ru*Ru-half*half), 0.05) &&
			((near(e.minX, xA, 0.05) && near(e.maxX, half, 1e-6)) || (near(e.maxX, -xA, 0.05) && near(e.minX, -half, 1e-6))):
			small = append(small, i)
		}
	}
	if len(middle) != 1 || len(small) != 2 {
		return nil, nil, fmt.Errorf("select barrel regions: found %d middle and %d small regions of %d",
			len(middle), len(small), len(profiles))
	}
	idx := append(append([]int{}, middle...), small...)
	union, err := sk.UnionProfiles(idx...)
	if err != nil {
		return nil, nil, fmt.Errorf("union barrel regions: %w", err)
	}
	var area float64
	for _, i := range idx {
		area += profiles[i].Area
	}
	if !near(union.Area, area, 1e-9) {
		return nil, nil, fmt.Errorf("union barrel regions: area %g differs from the sum %g", union.Area, area)
	}
	return sk, union, nil
}

// barrelX builds BarrelX: the revolve about the X axis of the region under the larger of the Ru circle and the two
// 45 degree cone lines.
func barrelX(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch, error) {
	sk, profile, err := barrelSketch(ctx)
	if err != nil {
		return nil, nil, err
	}
	body, err := decad.Revolve(doc, sk, profile, decad.ConstructionAxis{Dir: dirX}, decad.FullRevolution{}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("revolve barrel: %w", err)
	}
	return body, sk, nil
}

// centerParts are the uncombined operands of the canonical center.
type centerParts struct {
	Block, Cutter, Bores *decad.Body
	Sketches             []*sketch.Sketch
}

// centerCutterSketch draws the CenterCutter profile in (rho, a) on sk.
func centerCutterSketch(sk *sketch.Sketch, dm Dimensions) error {
	rhoC := math.Sqrt(Ru*Ru - CenterCut*CenterCut)
	aCross := math.Sqrt(Ru*Ru - CenterTubeRadius*CenterTubeRadius)
	te := dm.CenterTubeEnd
	origin := sk.Origin()
	p0 := sketchcheck.DimensionPoint(sk, 0, 9.0)
	p1 := sketchcheck.DimensionPoint(sk, 14.0, 9.0)
	p2 := sketchcheck.DimensionPoint(sk, 14.0, CenterCut)
	p3 := sk.CreatePoint(rhoC, CenterCut)
	p4 := sk.CreatePoint(CenterTubeRadius, aCross)
	p5 := sketchcheck.DimensionPoint(sk, CenterTubeRadius, te+0.6)
	p6 := sketchcheck.DimensionPoint(sk, CenterTubeRadius-0.6, te)
	p7 := sketchcheck.DimensionPoint(sk, 0, te)
	sk.CreateLine(p0, p1)
	sk.CreateLine(p1, p2)
	sk.CreateLine(p2, p3)
	arc := sk.CreateArc(origin, p3, p4)
	wall := sk.CreateLine(p4, p5)
	sk.CreateLine(p5, p6)
	sk.CreateLine(p6, p7)
	sk.CreateLine(p7, p0)
	sk.AddConstraint(
		sketch.NewVerticalDistance(origin, p3, CenterCut),
		sketch.NewRadius(arc, Ru),
		sketch.NewVertical(wall),
	)
	if _, err := sketch.CreateFillet(sk, arc, wall, p4, 0.5); err != nil {
		return fmt.Errorf("round tube root: %w", err)
	}
	return nil
}

// centerBoresSketch draws the Bores profile in (rho, a) on sk.
func centerBoresSketch(sk *sketch.Sketch, dm Dimensions) {
	polyLoop(sk, []pvert{
		{u: 0, v: 14.0},
		{u: dm.CenterBoreRadius, v: 14.0},
		{u: dm.CenterBoreRadius, v: dm.CenterShoulder - 0.4},
		{u: dm.CenterBoreTop, v: dm.CenterShoulder},
		{u: CounterboreRadius, v: dm.CenterShoulder},
		{u: CounterboreRadius, v: dm.PocketFloor + 0.5},
		{u: 0, v: dm.PocketFloor + 0.5},
	})
}

// centerOperands builds the center block, the CenterCutter and the Bores.
func centerOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (centerParts, error) {
	var parts centerParts
	block, sks, err := centerBlock(ctx, doc, p)
	if err != nil {
		return parts, err
	}
	parts.Block = block
	parts.Sketches = append(parts.Sketches, sks...)
	if err := checkCtx(ctx, "before center cutter"); err != nil {
		return parts, err
	}
	axis := r3.Vec{Z: -1}
	cutter, sk, err := revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		return centerCutterSketch(sk, dm)
	})
	if err != nil {
		return parts, wrap("center cutter", err)
	}
	parts.Cutter = cutter
	parts.Sketches = append(parts.Sketches, sk)
	bores, sk, err := revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		centerBoresSketch(sk, dm)
		return nil
	})
	if err != nil {
		return parts, wrap("center bores", err)
	}
	parts.Bores = bores
	parts.Sketches = append(parts.Sketches, sk)
	return parts, nil
}

// centerPiece builds the canonical center on -Z with its tile pocket cut and no tile.
func centerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch,
	error) {
	parts, err := centerOperands(ctx, doc, p, dm)
	if err != nil {
		return nil, nil, err
	}
	if err := checkCtx(ctx, "before center cuts"); err != nil {
		return nil, nil, err
	}
	trimmed, err := decad.Cut(parts.Block, parts.Cutter).Do(ctx)
	if err != nil {
		return nil, nil, wrap("cut center cutter", err)
	}
	core, err := decad.Cut(trimmed, parts.Bores).Do(ctx)
	if err != nil {
		return nil, nil, wrap("cut center bores", err)
	}
	piece, sks, err := cutPockets(ctx, doc, p, core, centerPoses)
	if err != nil {
		return nil, nil, wrap("center pocket", err)
	}
	if err := requireSolid(piece, "center piece"); err != nil {
		return nil, nil, err
	}
	return piece, append(parts.Sketches, sks...), nil
}

// pieceOperands builds the named CSG operands of one canonical piece, live and uncombined, for witness
// classification. piece is "corner", "edge" or "center".
func pieceOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions, piece string) (
	map[string]*decad.Body, error) {
	switch piece {
	case "corner":
		parts, err := cornerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{"CornerBlock": parts.Block, "FootBlob": parts.Foot, "BallRin": parts.BallRin}, nil
	case "edge":
		parts, err := edgeOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"EdgeBlock": parts.Block, "ArmBlob": parts.Arm, "S": parts.S, "BallRin": parts.BallRin,
		}, nil
	case "center":
		parts, err := centerOperands(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		return map[string]*decad.Body{
			"CenterBlock": parts.Block, "CenterCutter": parts.Cutter, "Bores": parts.Bores,
		}, nil
	default:
		return nil, fmt.Errorf("cubepuzzle: unknown piece %q", piece)
	}
}
