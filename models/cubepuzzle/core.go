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

// kCore is the K core: two hemispheres, two keys and two joint bolts with their nuts.
type kCore struct {
	Halves     [2]*decad.Body // upper, lower
	Keys       [2]*decad.Body
	JointBolts [2]*fastener.Bolt
	JointNuts  [2]*fastener.Nut
}

// K core dimensions in millimeters.
const (
	boreFloor        = 15.0  // axial position of every K bore floor
	boreRound        = 0.5   // round of a bore floor and of a counterbore floor
	roofStart        = 15.8  // axial position where the teardrop roof prism starts
	jointUpperFloor  = 13.5  // upper joint counterbore floor
	jointLowerFloor  = -13.6 // lower joint counterbore floor
	jointCounterbore = 3.2   // joint counterbore radius
	jointOffset      = 7.5   // joint axes at (+-7.5, +-7.5)
	keyPocketLong    = 6.2
	keyPocketShort   = 3.2
	keyPocketRound   = 1.05
	keyPocketDepth   = 2.2
	keyLong          = 6.0
	keyShort         = 3.0
	keyRound         = 0.95
	keyHeight        = 4.2
	keyChamfer       = 0.55
	pocketCapChamfer = 0.5
)

// one adapts a tool constructor that returns a single sketch.
func one(b *decad.Body, sk *sketch.Sketch, err error) (*decad.Body, []*sketch.Sketch, error) {
	if err != nil {
		return nil, nil, err
	}
	return b, []*sketch.Sketch{sk}, nil
}

// cutter cuts tools, each built fresh by its function, from one body and collects the tools' sketches.
type cutter struct {
	ctx      context.Context
	body     *decad.Body
	sketches []*sketch.Sketch
}

// cut builds a tool and cuts it from the body.
func (c *cutter) cut(step string, build func() (*decad.Body, []*sketch.Sketch, error)) error {
	if err := checkCtx(c.ctx, step); err != nil {
		return err
	}
	tool, sks, err := build()
	if err != nil {
		return wrap(step, err)
	}
	c.sketches = append(c.sketches, sks...)
	out, err := decad.Cut(c.body, tool).Do(c.ctx)
	if err != nil {
		return wrap(step, err)
	}
	c.body = out
	return nil
}

// roundedBoreSketch draws the closed profile (0, floor) -> (radius, floor) -> (radius, top) -> (0, top) in (rho, a)
// with the floor corner rounded by a sketch fillet. floor and top may be negative for a mirrored profile.
func roundedBoreSketch(sk *sketch.Sketch, floor, radius, top, round float64) error {
	vs := []pvert{
		{u: 0, v: floor},
		{u: radius, v: floor, free: true, round: round},
		{u: radius, v: top},
		{u: 0, v: top},
	}
	pts, lines := polyLoop(sk, vs)
	sk.AddConstraint(sketch.NewHorizontal(lines[0]), sketch.NewVertical(lines[1]))
	return roundCorners(sk, vs, pts, lines)
}

// boreRevolve builds the K bore revolve about the axis u from a = 15.0 to RK + 1.
func boreRevolve(ctx context.Context, doc *decad.Document, dm Dimensions, u r3.Vec) (*decad.Body, *sketch.Sketch,
	error) {
	return revolveRho(ctx, doc, r3.Vec{}, u, func(sk *sketch.Sketch) error {
		return roundedBoreSketch(sk, boreFloor, KBoreRadius, dm.RK+1, boreRound)
	})
}

// teardropSketch draws the roof polygon in (across, height) on sk.
func teardropSketch(sk *sketch.Sketch) {
	origin := sk.Origin()
	p0 := sk.CreatePoint(-3.6, -1)
	p1 := sk.CreatePoint(3.6, -1)
	p2 := sk.CreatePoint(3.6, 3.825)
	p3 := sk.CreatePoint(1.0, 6.425)
	p4 := sk.CreatePoint(-1.0, 6.425)
	p5 := sk.CreatePoint(-3.6, 3.825)
	bottom := sk.CreateLine(p0, p1)
	rightSide := sk.CreateLine(p1, p2)
	rightRoof := sk.CreateLine(p2, p3)
	top := sk.CreateLine(p3, p4)
	leftRoof := sk.CreateLine(p5, p4)
	leftSide := sk.CreateLine(p0, p5)
	sk.AddConstraint(
		sketch.NewHorizontal(bottom),
		sketch.NewHorizontal(top),
		sketch.NewVertical(rightSide),
		sketch.NewVertical(leftSide),
		sketch.NewHorizontalDistance(origin, p0, -3.6),
		sketch.NewHorizontalDistance(origin, p1, 3.6),
		sketch.NewHorizontalDistance(origin, p3, 1.0),
		sketch.NewHorizontalDistance(origin, p4, -1.0),
		sketch.NewVerticalDistance(origin, p0, -1),
		sketch.NewVerticalDistance(origin, p3, 6.425),
		sketch.NewAngle(bottom, rightRoof, 135),
		sketch.NewAngle(bottom, leftRoof, 45),
	)
}

// teardropPrism builds the roof prism of the seam bore about u for the half whose roof direction is hgt, with its
// start cap chamfered in two calls.
func teardropPrism(ctx context.Context, doc *decad.Document, dm Dimensions, hgt, u r3.Vec) (*decad.Body,
	*sketch.Sketch, error) {
	across := hgt.Cross(u)
	f, err := r3.NewFrame(u.Scale(roofStart), across, hgt)
	if err != nil {
		return nil, nil, fmt.Errorf("teardrop frame: %w", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	teardropSketch(sk)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	prism, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(dm.RK + 1.5 - roofStart), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude teardrop prism: %w", err)
	}
	capRef := decad.Faces(decad.FaceCreatedBy(decad.CapStart(prism)))
	loop := decad.OuterLoopOf(decad.CapStart(prism))
	roofs := decad.Edges(loop, decad.ParallelTo(hgt.Sub(across))).Or(loop, decad.ParallelTo(hgt.Add(across)))
	rest := decad.Edges(loop, decad.ParallelTo(hgt)).Or(loop, decad.ParallelTo(across))
	r1, err := decad.Chamfer(prism, roofs, mm(0.5)).Asymmetric(capRef, mm(math.Sqrt2/2)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer teardrop roof edges: %w", err)
	}
	r2, err := decad.Chamfer(r1, rest, mm(0.5)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer teardrop side edges: %w", err)
	}
	return r2, sk, nil
}

// seamBore builds the bore about the seam axis u joined with its teardrop roof prism.
func seamBore(ctx context.Context, doc *decad.Document, dm Dimensions, hgt, u r3.Vec) (*decad.Body,
	[]*sketch.Sketch, error) {
	bore, bsk, err := boreRevolve(ctx, doc, dm, u)
	if err != nil {
		return nil, nil, fmt.Errorf("seam bore revolve: %w", err)
	}
	prism, psk, err := teardropPrism(ctx, doc, dm, hgt, u)
	if err != nil {
		return nil, nil, fmt.Errorf("teardrop roof: %w", err)
	}
	out, err := decad.Union(bore, prism).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("join seam bore and roof: %w", err)
	}
	return out, []*sketch.Sketch{bsk, psk}, nil
}

// nutCavityTool builds the nut cavity of a site: the hexagon from the site's Cavity, with one R0.5 round over both
// cap outer loops.
func nutCavityTool(ctx context.Context, doc *decad.Document, site m2fastener.Site) (*decad.Body, *sketch.Sketch,
	error) {
	tool, sk, err := m2fastener.HexPocketTool(ctx, doc, site, m2fastener.NutCavityHeight)
	if err != nil {
		return nil, nil, err
	}
	rounded, err := decad.Fillet(tool, bothCaps(tool), mm(boreRound)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("round nut cavity: %w", err)
	}
	return rounded, sk, nil
}

// jointBore builds the counterbore revolve about a joint axis through (jx, jy): the upper head counterbore with its
// floor at z = 13.5, or the lower nut counterbore with its floor at z = -13.6.
func jointBore(ctx context.Context, doc *decad.Document, dm Dimensions, jx, jy float64, upper bool) (*decad.Body,
	*sketch.Sketch, error) {
	origin := r3.Vec{X: jx, Y: jy}
	f, err := r3.NewFrame(origin, dirX, dirZ)
	if err != nil {
		return nil, nil, fmt.Errorf("joint bore frame: %w", err)
	}
	floor, top := jointUpperFloor, dm.RK+1
	if !upper {
		floor, top = jointLowerFloor, -(dm.RK + 1)
	}
	return revolveAbout(ctx, doc, f, origin, dirZ, func(sk *sketch.Sketch) error {
		return roundedBoreSketch(sk, floor, jointCounterbore, top, boreRound)
	})
}

// bluntTool builds the rim blunting cone of the counterbore on the joint axis through (jx, jy) in the upper or lower
// dome: a revolve about the line through the origin along n = P_J / RK.
func bluntTool(ctx context.Context, doc *decad.Document, dm Dimensions, jx, jy float64, upper bool) (*decad.Body,
	*sketch.Sketch, error) {
	z := math.Sqrt(dm.RK*dm.RK - 2*jointOffset*jointOffset)
	if !upper {
		z = -z
	}
	n := r3.Vec{X: jx, Y: jy, Z: z}.Scale(1 / dm.RK)
	m, ok := r3.Vec{X: -jy, Y: jx}.Normalize()
	if !ok {
		return nil, nil, fmt.Errorf("blunting frame: zero joint offset")
	}
	f, err := r3.NewFrame(r3.Vec{}, n, m)
	if err != nil {
		return nil, nil, fmt.Errorf("blunting frame: %w", err)
	}
	rc := dm.BluntRadius
	tS := math.Sqrt(dm.RK*dm.RK - rc*rc)
	return revolveAbout(ctx, doc, f, r3.Vec{}, f.U(), func(sk *sketch.Sketch) error {
		polyLoop(sk, []pvert{
			{u: tS - rc + 1.32, v: 0},
			{u: tS - rc + 1.32, v: 1.32},
			{u: dm.RK + 1.0, v: rc + dm.RK + 1.0 - tS},
			{u: dm.RK + 1.0, v: 0},
		})
		return nil
	})
}

// keyFrame returns the frame of a key or key pocket centered at (cx, cy) whose plane is at z. Its U runs along the
// radial line (1, -1, 0) and its normal is +Z, or -Z when down is true.
func keyFrame(cx, cy, z float64, down bool) (r3.Frame, error) {
	u := r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2}
	v := r3.Vec{X: 1 / math.Sqrt2, Y: 1 / math.Sqrt2}
	if down {
		v = v.Scale(-1)
	}
	return r3.NewFrame(r3.Vec{X: cx, Y: cy, Z: z}, u, v)
}

// keyPocketTool builds the pocket of one key in the upper or lower half: from 1.0 past the seam to 2.2 into the half,
// with its closed end's cap loop chamfered.
func keyPocketTool(ctx context.Context, doc *decad.Document, cx, cy float64, upper bool) (*decad.Body,
	*sketch.Sketch, error) {
	z := -1.0
	if !upper {
		z = 1.0
	}
	f, err := keyFrame(cx, cy, z, !upper)
	if err != nil {
		return nil, nil, fmt.Errorf("key pocket frame: %w", err)
	}
	r := keyPocketRound
	b, sk, err := prismFrom(ctx, doc, f, -keyPocketLong/2, -keyPocketShort/2, keyPocketLong/2, keyPocketShort/2,
		[4]float64{r, r, r, r}, 1.0+keyPocketDepth)
	if err != nil {
		return nil, nil, err
	}
	out, err := decad.Chamfer(b, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b))), mm(pocketCapChamfer)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer key pocket end: %w", err)
	}
	return out, sk, nil
}

// keyBody builds one key: a rounded rectangle bar centered on the seam, both cap loops chamfered.
func keyBody(ctx context.Context, doc *decad.Document, cx, cy float64) (*decad.Body, *sketch.Sketch, error) {
	f, err := keyFrame(cx, cy, -keyHeight/2, false)
	if err != nil {
		return nil, nil, fmt.Errorf("key frame: %w", err)
	}
	r := keyRound
	b, sk, err := prismFrom(ctx, doc, f, -keyLong/2, -keyShort/2, keyLong/2, keyShort/2, [4]float64{r, r, r, r}, keyHeight)
	if err != nil {
		return nil, nil, err
	}
	out, err := decad.Chamfer(b, bothCaps(b), mm(keyChamfer)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer key: %w", err)
	}
	return out, sk, nil
}

// keyCenters are the centers of the two keys and their pockets.
var keyCenters = [2][2]float64{{jointOffset, -jointOffset}, {-jointOffset, jointOffset}}

// hemisphereSketch draws the hemisphere blank profile in (rho, z) on sk: the seam rim chamfer, the dome arc and the axis.
func hemisphereSketch(sk *sketch.Sketch, dm Dimensions, upper bool) {
	rk := dm.RK
	phi := 0.5 / rk
	sgn := 1.0
	if !upper {
		sgn = -1
	}
	origin := sk.Origin()
	a := sketchcheck.DimensionPoint(sk, rk-0.5, 0)
	p1 := sk.CreatePoint(rk*math.Cos(phi), sgn*rk*math.Sin(phi))
	t := sk.CreatePoint(0, sgn*rk)
	var arc *sketch.Arc
	if upper {
		arc = sk.CreateArc(origin, p1, t)
	} else {
		arc = sk.CreateArc(origin, t, p1)
	}
	sk.CreateLine(origin, a)
	sk.CreateLine(a, p1)
	sk.CreateLine(t, origin)
	sk.AddConstraint(
		sketch.NewRadius(arc, rk),
		sketch.NewVerticalDistance(origin, p1, sgn*rk*math.Sin(phi)),
		sketch.NewHorizontalDistance(origin, t, 0),
	)
}

// hemisphere builds one K hemisphere: the blank and every cut listed for that half, in order.
func hemisphere(ctx context.Context, doc *decad.Document, dm Dimensions, upper bool) (*decad.Body,
	[]*sketch.Sketch, error) {
	axisZ := r3.Vec{Z: 1}
	hgt := axisZ
	own := dm.CenterSites[1]
	if !upper {
		axisZ = r3.Vec{Z: -1}
		hgt = axisZ
		own = dm.CenterSites[0]
	}
	blank, bsk, err := revolveRho(ctx, doc, r3.Vec{}, r3.Vec{Z: 1}, func(sk *sketch.Sketch) error {
		hemisphereSketch(sk, dm, upper)
		return nil
	})
	if err != nil {
		return nil, nil, wrap("hemisphere blank", err)
	}
	c := &cutter{ctx: ctx, body: blank, sketches: []*sketch.Sketch{bsk}}
	seam := dm.CenterSites[2:]
	seamAxes := dm.CenterAxes[2:]

	// 1. Own bore.
	if err := c.cut("own bore", func() (*decad.Body, []*sketch.Sketch, error) {
		return one(boreRevolve(ctx, doc, dm, axisZ))
	}); err != nil {
		return nil, nil, err
	}
	// 2. Seam bores with their teardrop roofs.
	for i, u := range seamAxes {
		if err := c.cut(fmt.Sprintf("seam bore %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return seamBore(ctx, doc, dm, hgt, u)
		}); err != nil {
			return nil, nil, err
		}
	}
	// 3. Bolt holes: own site, seam sites and both joint sites.
	holes := append([]m2fastener.Site{own}, seam...)
	holes = append(holes, dm.JointSites[:]...)
	for i, s := range holes {
		if err := c.cut(fmt.Sprintf("bolt hole %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(m2fastener.RoundedHoleTool(ctx, doc, s))
		}); err != nil {
			return nil, nil, err
		}
	}
	// 4. Nut cavities: own site and seam sites.
	for i, s := range append([]m2fastener.Site{own}, seam...) {
		if err := c.cut(fmt.Sprintf("nut cavity %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(nutCavityTool(ctx, doc, s))
		}); err != nil {
			return nil, nil, err
		}
	}
	// 5 and 7. Joint counterbores: the head counterbore (upper) or the nut counterbore (lower).
	for i, j := range dm.JointSites {
		jx, jy := j.Head.X, j.Head.Y
		if err := c.cut(fmt.Sprintf("joint counterbore %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(jointBore(ctx, doc, dm, jx, jy, upper))
		}); err != nil {
			return nil, nil, err
		}
	}
	// 6 and 8. Joint pockets: the head pocket (upper) or the rounded nut pocket (lower).
	for i, j := range dm.JointSites {
		if err := c.cut(fmt.Sprintf("joint pocket %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			if upper {
				return one(m2fastener.PocketTool(ctx, doc, j))
			}
			return one(m2fastener.RoundedHexPocketTool(ctx, doc, j, 3.0, 0.5))
		}); err != nil {
			return nil, nil, err
		}
	}
	// 9. Counterbore rim blunting.
	for i, j := range dm.JointSites {
		jx, jy := j.Head.X, j.Head.Y
		if err := c.cut(fmt.Sprintf("rim blunting %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(bluntTool(ctx, doc, dm, jx, jy, upper))
		}); err != nil {
			return nil, nil, err
		}
	}
	// 10. Key pockets.
	for i, k := range keyCenters {
		if err := c.cut(fmt.Sprintf("key pocket %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(keyPocketTool(ctx, doc, k[0], k[1], upper))
		}); err != nil {
			return nil, nil, err
		}
	}
	name := "upper hemisphere"
	if !upper {
		name = "lower hemisphere"
	}
	if err := requireSolid(c.body, name); err != nil {
		return nil, nil, err
	}
	return c.body, c.sketches, nil
}

// coreK builds the K core: both hemispheres, both keys and the joint bolts and nuts.
func coreK(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (kCore, []*sketch.Sketch, error) {
	var core kCore
	var sketches []*sketch.Sketch
	for i, upper := range []bool{true, false} {
		half, sks, err := hemisphere(ctx, doc, dm, upper)
		if err != nil {
			return core, nil, err
		}
		core.Halves[i] = half
		sketches = append(sketches, sks...)
	}
	for i, k := range keyCenters {
		if err := checkCtx(ctx, "before key"); err != nil {
			return core, nil, err
		}
		key, sk, err := keyBody(ctx, doc, k[0], k[1])
		if err != nil {
			return core, nil, wrap(fmt.Sprintf("key %d", i), err)
		}
		core.Keys[i] = key
		sketches = append(sketches, sk)
	}
	for i, site := range dm.JointSites {
		if err := checkCtx(ctx, "before joint fasteners"); err != nil {
			return core, nil, err
		}
		bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
		if err != nil {
			return core, nil, wrap(fmt.Sprintf("joint bolt %d", i), err)
		}
		nut, err := m2fastener.PlaceNut(ctx, doc, site)
		if err != nil {
			return core, nil, wrap(fmt.Sprintf("joint nut %d", i), err)
		}
		core.JointBolts[i], core.JointNuts[i] = bolt, nut
	}
	return core, sketches, nil
}

// spiderBlank revolves the spider body about Z.
func spiderBlank(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch, error) {
	return revolveRho(ctx, doc, r3.Vec{}, dirZ, func(sk *sketch.Sketch) error {
		polyLoop(sk, []pvert{
			{u: 0, v: -15}, {u: 6, v: -15}, {u: 16, v: -5}, {u: 16, v: 5}, {u: 6, v: 15}, {u: 0, v: 15},
		})
		return nil
	})
}

// keyholeSketch draws the keyhole polygon on sk, in (slot direction, Dir x slot direction): the half hexagon away
// from the slot joined to the slot rectangle.
func keyholeSketch(sk *sketch.Sketch) {
	r := m2fastener.NutCavityRadius
	h := r * math.Sqrt(3) / 2
	polyLoop(sk, []pvert{
		{u: -r, v: 0}, {u: -r / 2, v: h}, {u: 17, v: h}, {u: 17, v: -h}, {u: -r / 2, v: -h},
	})
}

// keyholeTool builds the nut cavity and slot of a spider site: an extrude along the bolt axis over the cavity's
// height, with both cap loops rounded.
func keyholeTool(ctx context.Context, doc *decad.Document, site m2fastener.Site) (*decad.Body, *sketch.Sketch,
	error) {
	slot := site.Corner
	f, err := r3.NewFrame(site.At(site.Cavity), slot, site.Dir.Cross(slot))
	if err != nil {
		return nil, nil, fmt.Errorf("keyhole frame: %w", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, err
	}
	keyholeSketch(sk)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, err
	}
	b, err := decad.Extrude(doc, sk, profile, decad.Distance{D: mm(m2fastener.NutCavityHeight), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude keyhole: %w", err)
	}
	out, err := decad.Fillet(b, bothCaps(b), mm(boreRound)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("round keyhole: %w", err)
	}
	return out, sk, nil
}

// coreS builds the spider: the blank, four flats, six bolt holes and six keyhole slots.
func coreS(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error) {
	blank, sk, err := spiderBlank(ctx, doc)
	if err != nil {
		return nil, nil, wrap("spider blank", err)
	}
	c := &cutter{ctx: ctx, body: blank, sketches: []*sketch.Sketch{sk}}
	flats := [4][6]float64{
		{15, 17, -17, 17, -17, 17},
		{-17, -15, -17, 17, -17, 17},
		{-17, 17, 15, 17, -17, 17},
		{-17, 17, -17, -15, -17, 17},
	}
	for i, b := range flats {
		if err := c.cut(fmt.Sprintf("spider flat %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(box(ctx, doc, b[0], b[1], b[2], b[3], b[4], b[5]))
		}); err != nil {
			return nil, nil, err
		}
	}
	for i, s := range dm.CenterSites {
		if err := c.cut(fmt.Sprintf("spider bolt hole %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(m2fastener.RoundedHoleTool(ctx, doc, s))
		}); err != nil {
			return nil, nil, err
		}
	}
	for i, s := range dm.CenterSites {
		if err := c.cut(fmt.Sprintf("spider keyhole %d", i), func() (*decad.Body, []*sketch.Sketch, error) {
			return one(keyholeTool(ctx, doc, s))
		}); err != nil {
			return nil, nil, err
		}
	}
	if err := requireSolid(c.body, "spider"); err != nil {
		return nil, nil, err
	}
	return c.body, c.sketches, nil
}
