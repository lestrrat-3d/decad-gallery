package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/models/fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Core dimensions in millimeters.
const (
	coreSeamRim       = 0.5   // seam rim chamfer, measured along the sphere
	coreRound         = 0.5   // inside corner round of bores, counterbores and cavity caps
	boreRoofStart     = 15.8  // axial start of the teardrop roof prism
	boreRoofReach     = 1.5   // the roof prism ends this far past RK
	boreReach         = 1.0   // the bore revolve ends this far past RK
	teardropHalfWidth = 3.6   // teardrop prism half width at the bottom
	teardropTopHalf   = 1.0   // teardrop prism half width at the top
	teardropBottom    = -1.0  // teardrop prism bottom, in height away from the seam
	teardropTop       = 6.425 // teardrop prism top, in height away from the seam
	teardropChamfer   = 0.5   // teardrop start cap chamfer
	counterboreRadius = 3.2   // joint counterbore radius
	headFloor         = 13.5  // upper joint counterbore floor
	nutFloor          = 13.6  // lower joint counterbore floor
	jointNutPocket    = 3.0   // joint nut pocket depth
	bluntTruncation   = 1.32  // blunting cone truncation radius
	keyPocketLong     = 6.2   // key pocket length
	keyPocketShort    = 3.2   // key pocket width
	keyPocketRadius   = 1.05  // key pocket corner radius
	keyPocketChamfer  = 0.5   // key pocket closed-end chamfer
	keyPocketLead     = 1.0   // key pocket tool starts this far past the seam
	keyPocketDepth    = 2.2   // key pocket depth into the half
	keyPocketCenter   = 7.5   // key pocket centers at (+-7.5, -+7.5)
	keyLong           = 6.0   // key length
	keyShort          = 3.0   // key width
	keyRadius         = 0.95  // key corner radius
	keyHeight         = 4.2   // key height
	keyChamfer        = 0.55  // key cap chamfer
	spiderNeck        = 6.0   // spider seat disc radius
	spiderRim         = 16.0  // spider body radius
	spiderSeat        = 15.0  // spider seat height
	spiderShoulder    = 5.0   // spider rim half height
	spiderBox         = 17.0  // spider cutter box reach
	keyholeReach      = 17.0  // keyhole slot reach from the axis
)

// kCore holds the bodies of the sphere core K.
type kCore struct {
	Halves     [2]*decad.Body // upper, lower
	Keys       [2]*decad.Body
	JointBolts [2]*fastener.Bolt
	JointNuts  [2]*fastener.Nut
}

// one wraps a single sketch as a slice.
func one(sk *sketch.Sketch) []*sketch.Sketch { return []*sketch.Sketch{sk} }

// toolBuild builds one fresh cutting tool and the sketches it used.
type toolBuild func() (*decad.Body, []*sketch.Sketch, error)

// cutTool builds a fresh tool and cuts it from body, collecting the tool's sketches.
func cutTool(ctx context.Context, body *decad.Body, sks *[]*sketch.Sketch, step string,
	build toolBuild) (*decad.Body, error) {
	if err := checkCtx(ctx, step); err != nil {
		return nil, err
	}
	tool, tsks, err := build()
	if err != nil {
		return nil, wrap(step+" tool", err)
	}
	*sks = append(*sks, tsks...)
	out, err := decad.Cut(body, tool).Do(ctx)
	if err != nil {
		return nil, wrap(step, err)
	}
	return out, nil
}

// holeTool is the rounded clearance hole of a site.
func holeTool(ctx context.Context, doc *decad.Document, s m2fastener.Site) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		b, sk, err := m2fastener.RoundedHoleTool(ctx, doc, s)
		if err != nil {
			return nil, nil, err
		}
		return b, one(sk), nil
	}
}

// cavityTool is the hex nut cavity of a site with both cap outer loops rounded R0.5.
func cavityTool(ctx context.Context, doc *decad.Document, s m2fastener.Site) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		tool, sk, err := m2fastener.HexPocketTool(ctx, doc, s, m2fastener.NutCavityHeight)
		if err != nil {
			return nil, nil, err
		}
		loops := decad.Edges(decad.OuterLoopOf(decad.CapStart(tool))).Or(decad.OuterLoopOf(decad.CapEnd(tool)))
		if tool, err = decad.Fillet(tool, loops, mm(coreRound)).Do(ctx); err != nil {
			return nil, nil, fmt.Errorf("round nut cavity caps: %w", err)
		}
		return tool, one(sk), nil
	}
}

// pocketToolBuild is the head pocket of a site.
func pocketToolBuild(ctx context.Context, doc *decad.Document, s m2fastener.Site) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		b, sk, err := m2fastener.PocketTool(ctx, doc, s)
		if err != nil {
			return nil, nil, err
		}
		return b, one(sk), nil
	}
}

// roundedHexPocketBuild is the rounded hex pocket of a site, depth deep.
func roundedHexPocketBuild(ctx context.Context, doc *decad.Document, s m2fastener.Site, depth,
	round float64) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		b, sk, err := m2fastener.RoundedHexPocketTool(ctx, doc, s, depth, round)
		if err != nil {
			return nil, nil, err
		}
		return b, one(sk), nil
	}
}

// hemisphereBlank revolves the half's profile about Z: the upper half for z >= 0, the lower for z <= 0.
func hemisphereBlank(ctx context.Context, doc *decad.Document, dm Dimensions, upper bool) (*decad.Body,
	*sketch.Sketch, error) {
	f, err := r3.NewFrame(r3.Vec{}, dirX, dirZ)
	if err != nil {
		return nil, nil, fmt.Errorf("create hemisphere frame: %w", err)
	}
	rk := dm.RK
	return revolveAbout(ctx, doc, f, r3.Vec{}, dirZ, func(sk *sketch.Sketch) error {
		buildHemisphere(sk, rk, upper)
		return nil
	})
}

// buildHemisphere draws the closed profile of one half in (rho, z): the seam line, the 0.5 rim chamfer, the arc of
// the RK sphere to the pole and the axis.
func buildHemisphere(sk *sketch.Sketch, rk float64, upper bool) {
	phi := coreSeamRim / rk
	sign := 1.0
	if !upper {
		sign = -1
	}
	origin := sk.Origin()
	a := sk.CreatePoint(rk-coreSeamRim, 0)
	p1 := sketchcheck.DimensionArcEnd(sk, rk*math.Cos(phi), sign*rk*math.Sin(phi))
	pole := sk.CreatePoint(0, sign*rk)
	seam := sk.CreateLine(origin, a)
	sk.AddConstraint(sketch.NewHorizontal(seam), sketch.NewHorizontalDistance(origin, a, rk-coreSeamRim))
	sk.CreateLine(a, p1)
	var arc *sketch.Arc
	if upper {
		arc = sk.CreateArc(origin, p1, pole)
	} else {
		arc = sk.CreateArc(origin, pole, p1)
	}
	sk.AddConstraint(sketch.NewRadius(arc, rk))
	axis := sk.CreateLine(pole, origin)
	sk.AddConstraint(sketch.NewVertical(axis))
}

// boreRevolve revolves the center bore of the core about the line through the origin along axis: the floor at
// a = 15.0 with the R0.5 round, the wall at KBoreRadius out to RK + 1.
func boreRevolve(ctx context.Context, doc *decad.Document, dm Dimensions, axis r3.Vec) (*decad.Body,
	*sketch.Sketch, error) {
	return revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		return buildBore(sk, dm)
	})
}

// buildBore draws the bore profile in (rho, a): the floor at a = 15.0, the R0.5 floor round, the wall and the top.
func buildBore(sk *sketch.Sketch, dm Dimensions) error {
	top := dm.RK + boreReach
	g0 := sk.CreatePoint(0, Seat)
	corner := sk.CreatePoint(KBoreRadius, Seat)
	g2 := sk.CreatePoint(KBoreRadius, top)
	g3 := sk.CreatePoint(0, top)
	floor := axisLine(sk, g0, corner, true, Seat)
	wall := axisLine(sk, corner, g2, false, KBoreRadius)
	axisLine(sk, g2, g3, true, top)
	axisLine(sk, g3, g0, false, 0)
	if _, err := sketch.CreateFillet(sk, floor, wall, corner, coreRound); err != nil {
		return fmt.Errorf("round bore floor: %w", err)
	}
	return nil
}

// teardropRoof builds the roof prism of a seam bore with its start cap chamfered, for the half whose roof points
// along hgt and the bore along u.
func teardropRoof(ctx context.Context, doc *decad.Document, dm Dimensions, u, hgt r3.Vec) (*decad.Body,
	*sketch.Sketch, error) {
	across := hgt.Cross(u)
	f, err := r3.NewFrame(u.Scale(boreRoofStart), across, hgt)
	if err != nil {
		return nil, nil, fmt.Errorf("create teardrop frame: %w", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	buildTeardrop(sk)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	length := dm.RK + boreRoofReach - boreRoofStart
	prism, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(length), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude teardrop roof: %w", err)
	}
	capRef := decad.Faces(decad.FaceCreatedBy(decad.CapStart(prism)))
	loop := decad.OuterLoopOf(decad.CapStart(prism))
	roofs := decad.Edges(loop, decad.ParallelTo(hgt.Sub(across))).Or(loop, decad.ParallelTo(hgt.Add(across)))
	rest := decad.Edges(loop, decad.ParallelTo(hgt)).Or(loop, decad.ParallelTo(across))
	r1, err := decad.Chamfer(prism, roofs, mm(teardropChamfer)).Asymmetric(capRef, mm(math.Sqrt2/2)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer teardrop roof edges: %w", err)
	}
	r2, err := decad.Chamfer(r1, rest, mm(teardropChamfer)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer teardrop side edges: %w", err)
	}
	return r2, sk, nil
}

// buildTeardrop draws the teardrop roof polygon in (across, height): 12 coordinates, 12 constraints.
func buildTeardrop(sk *sketch.Sketch) {
	origin := sk.Origin()
	const topFlat = teardropTop - (teardropHalfWidth - teardropTopHalf) // roof height at the sides
	b0 := sk.CreatePoint(-teardropHalfWidth, teardropBottom)
	b1 := sk.CreatePoint(teardropHalfWidth, teardropBottom)
	r := sk.CreatePoint(teardropHalfWidth, topFlat)
	t1 := sk.CreatePoint(teardropTopHalf, teardropTop)
	t0 := sk.CreatePoint(-teardropTopHalf, teardropTop)
	l := sk.CreatePoint(-teardropHalfWidth, topFlat)
	bottom := sk.CreateLine(b0, b1)
	rightSide := sk.CreateLine(b1, r)
	rightRoof := sk.CreateLine(r, t1)
	top := sk.CreateLine(t1, t0)
	leftRoof := sk.CreateLine(l, t0)
	leftSide := sk.CreateLine(b0, l)
	sk.AddConstraint(
		sketch.NewHorizontal(bottom),
		sketch.NewHorizontal(top),
		sketch.NewVertical(rightSide),
		sketch.NewVertical(leftSide),
		sketch.NewHorizontalDistance(origin, b0, -teardropHalfWidth),
		sketch.NewHorizontalDistance(origin, b1, teardropHalfWidth),
		sketch.NewHorizontalDistance(origin, t1, teardropTopHalf),
		sketch.NewHorizontalDistance(origin, t0, -teardropTopHalf),
		sketch.NewVerticalDistance(origin, b0, teardropBottom),
		sketch.NewVerticalDistance(origin, t1, teardropTop),
		sketch.NewAngle(bottom, rightRoof, 135),
		sketch.NewAngle(bottom, leftRoof, 45),
	)
}

// seamBore is the bore of a seam axis u for the half whose roof points along hgt: the bore revolve joined with the
// teardrop roof prism.
func seamBore(ctx context.Context, doc *decad.Document, dm Dimensions, u, hgt r3.Vec) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		bore, bsk, err := boreRevolve(ctx, doc, dm, u)
		if err != nil {
			return nil, nil, err
		}
		roof, rsk, err := teardropRoof(ctx, doc, dm, u, hgt)
		if err != nil {
			return nil, nil, err
		}
		joined, err := decad.Union(bore, roof).Do(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("join bore and roof: %w", err)
		}
		return joined, []*sketch.Sketch{bsk, rsk}, nil
	}
}

// jointBore revolves a joint counterbore about the joint axis through (jx, jy): the head counterbore above the seam,
// or its mirror below it with the floor at -13.6.
func jointBore(ctx context.Context, doc *decad.Document, dm Dimensions, s m2fastener.Site, upper bool) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		origin := r3.Vec{X: s.Head.X, Y: s.Head.Y}
		f, err := r3.NewFrame(origin, dirX, dirZ)
		if err != nil {
			return nil, nil, fmt.Errorf("create joint frame: %w", err)
		}
		floorZ, topZ := headFloor, dm.RK+boreReach
		if !upper {
			floorZ, topZ = -nutFloor, -(dm.RK + boreReach)
		}
		body, sk, err := revolveAbout(ctx, doc, f, origin, dirZ, func(sk *sketch.Sketch) error {
			return buildJointBore(sk, floorZ, topZ)
		})
		if err != nil {
			return nil, nil, err
		}
		return body, one(sk), nil
	}
}

// buildJointBore draws the joint counterbore profile in (rho, z) from the floor to the top, with the R0.5 floor round.
func buildJointBore(sk *sketch.Sketch, floorZ, topZ float64) error {
	q0 := sk.CreatePoint(0, floorZ)
	corner := sk.CreatePoint(counterboreRadius, floorZ)
	q2 := sk.CreatePoint(counterboreRadius, topZ)
	q3 := sk.CreatePoint(0, topZ)
	floor := axisLine(sk, q0, corner, true, floorZ)
	wall := axisLine(sk, corner, q2, false, counterboreRadius)
	axisLine(sk, q2, q3, true, topZ)
	axisLine(sk, q3, q0, false, 0)
	if _, err := sketch.CreateFillet(sk, floor, wall, corner, coreRound); err != nil {
		return fmt.Errorf("round joint counterbore floor: %w", err)
	}
	return nil
}

// rimBlunt revolves the 45 degree frustum that blunts a counterbore's rim on the dome, about the line through the
// origin along n, where n is the dome normal at the joint axis's crossing point.
func rimBlunt(ctx context.Context, doc *decad.Document, dm Dimensions, s m2fastener.Site, upper bool) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		rk, rc := dm.RK, dm.BluntRadius
		jx, jy := s.Head.X, s.Head.Y
		zj := math.Sqrt(rk*rk - jx*jx - jy*jy)
		if !upper {
			zj = -zj
		}
		n, ok := r3.Vec{X: jx, Y: jy, Z: zj}.Normalize()
		if !ok {
			return nil, nil, fmt.Errorf("blunting axis: zero joint axis")
		}
		m, ok := r3.Vec{X: -jy, Y: jx}.Normalize()
		if !ok {
			return nil, nil, fmt.Errorf("blunting frame: zero joint offset")
		}
		f, err := r3.NewFrame(r3.Vec{}, n, m)
		if err != nil {
			return nil, nil, fmt.Errorf("create blunting frame: %w", err)
		}
		body, sk, err := revolveAbout(ctx, doc, f, r3.Vec{}, n, func(sk *sketch.Sketch) error {
			buildRimBlunt(sk, rk, rc)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		return body, one(sk), nil
	}
}

// buildRimBlunt draws the frustum profile in (t along n, r from the line): the truncated 45 degree cone that meets
// the sphere of radius rk in the circle r = rc.
func buildRimBlunt(sk *sketch.Sketch, rk, rc float64) {
	origin := sk.Origin()
	ts := math.Sqrt(rk*rk - rc*rc)
	x0 := ts - rc + bluntTruncation
	p0 := sketchcheck.DimensionPoint(sk, x0, 0)
	p1 := sketchcheck.DimensionPoint(sk, x0, bluntTruncation)
	p2 := sk.CreatePoint(rk+1, rc+rk+1-ts)
	sk.AddConstraint(sketch.NewHorizontalDistance(origin, p2, rk+1))
	p3 := sketchcheck.DimensionPoint(sk, rk+1, 0)
	sk.CreateLine(p0, p1)
	slant := sk.CreateLine(p1, p2)
	sk.CreateLine(p2, p3)
	closing := sk.CreateLine(p3, p0)
	sk.AddConstraint(sketch.NewAngle(slant, closing, 135))
}

// keyAxis returns the long axis of a key pocket, along (1,-1,0).
func keyAxis() r3.Vec { return r3.Vec{X: math.Sqrt2 / 2, Y: -math.Sqrt2 / 2} }

// keyCenters are the centers of the two key pockets.
func keyCenters() [2]r3.Vec {
	return [2]r3.Vec{{X: keyPocketCenter, Y: -keyPocketCenter}, {X: -keyPocketCenter, Y: keyPocketCenter}}
}

// keyFrame is the frame of a key sketch at center c and height z, with normal n and U along the long axis.
func keyFrame(c r3.Vec, z float64, n r3.Vec) (r3.Frame, error) {
	u := keyAxis()
	f, err := r3.NewFrame(r3.Vec{X: c.X, Y: c.Y, Z: z}, u, n.Cross(u))
	if err != nil {
		return r3.Frame{}, fmt.Errorf("create key frame: %w", err)
	}
	return f, nil
}

// keyPocket builds the pocket tool of one half at center c: from 1.0 past the seam to 2.2 into the half, with the
// closed end's cap loop chamfered.
func keyPocket(ctx context.Context, doc *decad.Document, c r3.Vec, upper bool) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		z, n := keyPocketLead, r3.Vec{Z: -1}
		if upper {
			z, n = -keyPocketLead, r3.Vec{Z: 1}
		}
		f, err := keyFrame(c, z, n)
		if err != nil {
			return nil, nil, err
		}
		hl, hs, r := keyPocketLong/2, keyPocketShort/2, keyPocketRadius
		b, sk, err := prismFrom(ctx, doc, f, -hl, -hs, hl, hs, [4]float64{r, r, r, r}, keyPocketLead+keyPocketDepth)
		if err != nil {
			return nil, nil, err
		}
		tool, err := decad.Chamfer(b, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b))), mm(keyPocketChamfer)).Do(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("chamfer key pocket end: %w", err)
		}
		return tool, one(sk), nil
	}
}

// keyBody builds one key: a rounded rectangle bar centered on the seam with both cap loops chamfered.
func keyBody(ctx context.Context, doc *decad.Document, c r3.Vec) (*decad.Body, *sketch.Sketch, error) {
	f, err := keyFrame(c, -keyHeight/2, r3.Vec{Z: 1})
	if err != nil {
		return nil, nil, err
	}
	hl, hs, r := keyLong/2, keyShort/2, keyRadius
	b, sk, err := prismFrom(ctx, doc, f, -hl, -hs, hl, hs, [4]float64{r, r, r, r}, keyHeight)
	if err != nil {
		return nil, nil, err
	}
	key, err := chamferBothCaps(ctx, b, keyChamfer)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer key: %w", err)
	}
	return key, sk, nil
}

// hemisphere builds one K half: the blank, then every tool of the cut table, one at a time.
func hemisphere(ctx context.Context, doc *decad.Document, dm Dimensions, upper bool) (*decad.Body, []*sketch.Sketch,
	error) {
	name := "lower half"
	own, hgt, ownAxis := dm.CenterSites[0], r3.Vec{Z: -1}, r3.Vec{Z: -1}
	if upper {
		name = "upper half"
		own, hgt, ownAxis = dm.CenterSites[1], r3.Vec{Z: 1}, r3.Vec{Z: 1}
	}
	half, bsk, err := hemisphereBlank(ctx, doc, dm, upper)
	if err != nil {
		return nil, nil, wrap(name+" blank", err)
	}
	sks := []*sketch.Sketch{bsk}
	seamSites := dm.CenterSites[2:]

	step := func(label string, build toolBuild) error {
		var cutErr error
		half, cutErr = cutTool(ctx, half, &sks, name+" "+label, build)
		return cutErr
	}

	// 1. own bore
	if err := step("own bore", func() (*decad.Body, []*sketch.Sketch, error) {
		b, sk, err := boreRevolve(ctx, doc, dm, ownAxis)
		if err != nil {
			return nil, nil, err
		}
		return b, one(sk), nil
	}); err != nil {
		return nil, nil, err
	}
	// 2. seam bores
	for i, s := range seamSites {
		if err := step(fmt.Sprintf("seam bore %d", i), seamBore(ctx, doc, dm, s.Dir.Scale(-1), hgt)); err != nil {
			return nil, nil, err
		}
	}
	// 3. bolt holes
	holes := append([]m2fastener.Site{own}, seamSites...)
	holes = append(holes, dm.JointSites[:]...)
	for i, s := range holes {
		if err := step(fmt.Sprintf("bolt hole %d", i), holeTool(ctx, doc, s)); err != nil {
			return nil, nil, err
		}
	}
	// 4. nut cavities
	for i, s := range append([]m2fastener.Site{own}, seamSites...) {
		if err := step(fmt.Sprintf("nut cavity %d", i), cavityTool(ctx, doc, s)); err != nil {
			return nil, nil, err
		}
	}
	// 5 to 8. joint counterbores and pockets
	for i, s := range dm.JointSites {
		if upper {
			if err := step(fmt.Sprintf("joint %d head counterbore", i), jointBore(ctx, doc, dm, s, true)); err != nil {
				return nil, nil, err
			}
		}
	}
	for i, s := range dm.JointSites {
		if upper {
			if err := step(fmt.Sprintf("joint %d head pocket", i), pocketToolBuild(ctx, doc, s)); err != nil {
				return nil, nil, err
			}
		}
	}
	for i, s := range dm.JointSites {
		if !upper {
			if err := step(fmt.Sprintf("joint %d nut counterbore", i), jointBore(ctx, doc, dm, s, false)); err != nil {
				return nil, nil, err
			}
		}
	}
	for i, s := range dm.JointSites {
		if !upper {
			build := roundedHexPocketBuild(ctx, doc, s, jointNutPocket, coreRound)
			if err := step(fmt.Sprintf("joint %d nut pocket", i), build); err != nil {
				return nil, nil, err
			}
		}
	}
	// 9. counterbore rim blunting
	for i, s := range dm.JointSites {
		if err := step(fmt.Sprintf("joint %d rim blunting", i), rimBlunt(ctx, doc, dm, s, upper)); err != nil {
			return nil, nil, err
		}
	}
	// 10. key pockets
	for i, c := range keyCenters() {
		if err := step(fmt.Sprintf("key pocket %d", i), keyPocket(ctx, doc, c, upper)); err != nil {
			return nil, nil, err
		}
	}
	if !half.IsSolid() {
		return nil, nil, fmt.Errorf("cubepuzzle: %s is not solid", name)
	}
	return half, sks, nil
}

// coreK builds the K core: both hemispheres, both keys, and the two joint bolts and nuts.
func coreK(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (kCore, []*sketch.Sketch, error) {
	var k kCore
	var sks []*sketch.Sketch
	for i, upper := range []bool{true, false} {
		half, hsks, err := hemisphere(ctx, doc, dm, upper)
		if err != nil {
			return kCore{}, nil, err
		}
		k.Halves[i] = half
		sks = append(sks, hsks...)
	}
	for i, c := range keyCenters() {
		if err := checkCtx(ctx, "key"); err != nil {
			return kCore{}, nil, err
		}
		key, ksk, err := keyBody(ctx, doc, c)
		if err != nil {
			return kCore{}, nil, wrap(fmt.Sprintf("key %d", i), err)
		}
		k.Keys[i] = key
		sks = append(sks, ksk)
	}
	for i, s := range dm.JointSites {
		if err := checkCtx(ctx, "joint fasteners"); err != nil {
			return kCore{}, nil, err
		}
		bolt, err := m2fastener.PlaceBolt(ctx, doc, s)
		if err != nil {
			return kCore{}, nil, wrap(fmt.Sprintf("joint %d bolt", i), err)
		}
		k.JointBolts[i] = bolt
		sks = append(sks, bolt.Sketches()...)
		nut, err := m2fastener.PlaceNut(ctx, doc, s)
		if err != nil {
			return kCore{}, nil, wrap(fmt.Sprintf("joint %d nut", i), err)
		}
		k.JointNuts[i] = nut
		sks = append(sks, nut.Sketches()...)
	}
	return k, sks, nil
}

// spiderBlank revolves the spider body about Z.
func spiderBlank(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch, error) {
	f, err := r3.NewFrame(r3.Vec{}, dirX, dirZ)
	if err != nil {
		return nil, nil, fmt.Errorf("create spider frame: %w", err)
	}
	return revolveAbout(ctx, doc, f, r3.Vec{}, dirZ, func(sk *sketch.Sketch) error {
		buildSpider(sk)
		return nil
	})
}

// buildSpider draws the spider profile in (rho, z): the seat discs and the two exact 45 degree cones.
func buildSpider(sk *sketch.Sketch) {
	origin := sk.Origin()
	v0 := sketchcheck.DimensionPoint(sk, 0, -spiderSeat)
	v1 := sketchcheck.DimensionPoint(sk, spiderNeck, -spiderSeat)
	v2 := sk.CreatePoint(spiderRim, -spiderShoulder)
	sk.AddConstraint(sketch.NewHorizontalDistance(origin, v2, spiderRim))
	v3 := sketchcheck.DimensionPoint(sk, spiderRim, spiderShoulder)
	v4 := sk.CreatePoint(spiderNeck, spiderSeat)
	sk.AddConstraint(sketch.NewVerticalDistance(origin, v4, spiderSeat))
	v5 := sketchcheck.DimensionPoint(sk, 0, spiderSeat)
	bottom := sk.CreateLine(v0, v1)
	lowerCone := sk.CreateLine(v1, v2)
	sk.CreateLine(v2, v3)
	upperCone := sk.CreateLine(v3, v4)
	topLine := sk.CreateLine(v4, v5)
	sk.CreateLine(v5, v0)
	sk.AddConstraint(sketch.NewAngle(bottom, lowerCone, 45), sketch.NewAngle(upperCone, topLine, 45))
}

// buildKeyhole draws the keyhole polygon: the half hexagon whose corners lie on the nut cavity circle, away from the
// slot direction (+U), joined to the slot rectangle.
func buildKeyhole(sk *sketch.Sketch) {
	origin := sk.Origin()
	rc := m2fastener.NutCavityRadius
	h := rc * math.Cos(math.Pi/6)
	a := sk.CreatePoint(-rc, 0)
	b := sk.CreatePoint(-rc/2, h)
	c := sk.CreatePoint(keyholeReach, h)
	d := sk.CreatePoint(keyholeReach, -h)
	e := sk.CreatePoint(-rc/2, -h)
	top := axisLine(sk, b, c, true, h)
	axisLine(sk, c, d, false, keyholeReach)
	axisLine(sk, d, e, true, h)
	lowerHex := sk.CreateLine(e, a)
	upperHex := sk.CreateLine(a, b)
	sk.AddConstraint(
		sketch.NewVerticalDistance(origin, a, 0),
		sketch.NewHorizontalDistance(origin, a, -rc),
		sketch.NewAngle(top, upperHex, 60),
		sketch.NewAngle(top, lowerHex, 120),
	)
}

// keyhole builds the keyhole tool of a spider site: the half hexagon away from the slot, joined to the slot
// rectangle, extruded over the nut cavity's height with both cap loops rounded.
func keyhole(ctx context.Context, doc *decad.Document, s m2fastener.Site) toolBuild {
	return func() (*decad.Body, []*sketch.Sketch, error) {
		f, err := s.Across(s.Cavity)
		if err != nil {
			return nil, nil, fmt.Errorf("create keyhole frame: %w", err)
		}
		sk, err := newSketch(f)
		if err != nil {
			return nil, nil, err
		}
		buildKeyhole(sk)
		profile, err := finishSketch(ctx, sk)
		if err != nil {
			return nil, nil, err
		}
		tool, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(m2fastener.NutCavityHeight),
			Dir: decad.Along}).Do(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("extrude keyhole: %w", err)
		}
		loops := decad.Edges(decad.OuterLoopOf(decad.CapStart(tool))).Or(decad.OuterLoopOf(decad.CapEnd(tool)))
		if tool, err = decad.Fillet(tool, loops, mm(coreRound)).Do(ctx); err != nil {
			return nil, nil, fmt.Errorf("round keyhole caps: %w", err)
		}
		return tool, one(sk), nil
	}
}

// coreS builds the spider core.
func coreS(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, "spider"); err != nil {
		return nil, nil, err
	}
	body, bsk, err := spiderBlank(ctx, doc)
	if err != nil {
		return nil, nil, wrap("spider blank", err)
	}
	sks := []*sketch.Sketch{bsk}
	reach := spiderBox
	boxes := [4][6]float64{
		{spiderSeat, reach, -reach, reach, -reach, reach},
		{-reach, -spiderSeat, -reach, reach, -reach, reach},
		{-reach, reach, spiderSeat, reach, -reach, reach},
		{-reach, reach, -reach, -spiderSeat, -reach, reach},
	}
	for i, bx := range boxes {
		build := func() (*decad.Body, []*sketch.Sketch, error) {
			b, sk, err := box(ctx, doc, bx[0], bx[1], bx[2], bx[3], bx[4], bx[5])
			if err != nil {
				return nil, nil, err
			}
			return b, one(sk), nil
		}
		if body, err = cutTool(ctx, body, &sks, fmt.Sprintf("spider flat %d", i), build); err != nil {
			return nil, nil, err
		}
	}
	for i, s := range dm.CenterSites {
		if body, err = cutTool(ctx, body, &sks, fmt.Sprintf("spider bolt hole %d", i), holeTool(ctx, doc, s)); err != nil {
			return nil, nil, err
		}
	}
	for i, s := range dm.CenterSites {
		if body, err = cutTool(ctx, body, &sks, fmt.Sprintf("spider keyhole %d", i), keyhole(ctx, doc, s)); err != nil {
			return nil, nil, err
		}
	}
	if !body.IsSolid() {
		return nil, nil, fmt.Errorf("cubepuzzle: spider is not solid")
	}
	return body, sks, nil
}
