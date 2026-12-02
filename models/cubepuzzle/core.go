package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

const (
	seamRoofStart     = 15.8  // the teardrop roof prism starts here along the seam axis
	boreFloorRound    = 0.5   // R0.5 floor round of every bore and counterbore
	boreReach         = 1.0   // a bore revolve ends this far past RK
	roofReach         = 1.5   // a roof prism ends this far past RK
	jointBoreRadius   = 3.2   // joint counterbore radius
	jointUpperFloor   = 13.5  // upper counterbore floor z
	jointLowerFloor   = -13.6 // lower counterbore floor z
	seamChamfer       = 0.5   // seam rim chamfer and teardrop chamfers
	nutCavityRound    = 0.5   // R0.5 round of a nut cavity tool's cap loops
	jointNutDepth     = 3.0   // depth of the joint nut pocket
	frustumTruncation = 1.32  // the blunting cone is cut off at this radius
	keyPocketLong     = 6.2   // key pocket length
	keyPocketShort    = 3.2   // key pocket width
	keyPocketRound    = 1.05  // key pocket corner radius
	keyPocketReach    = 1.0   // key pocket starts this far past the seam
	keyPocketDepth    = 2.2   // key pocket depth into the half
	keyLong           = 6.0   // key length
	keyShort          = 3.0   // key width
	keyRound          = 0.95  // key corner radius
	keyHeight         = 4.2   // key height
	keyChamfer        = 0.55  // chamfer of both key cap loops
	spiderSlot        = 17.0  // keyhole slot reaches this far from the axis
	spiderEdge        = 15.0  // spider flats lie at +-15
	spiderBoxReach    = 17.0  // cutting boxes reach this far
)

// keyCenters are the key and key pocket centers, both on the line y = -x.
var keyCenters = [2]r3.Vec{r3.NewVec(jointOffset, -jointOffset, 0), r3.NewVec(-jointOffset, jointOffset, 0)}

// kCore holds the parts of the sphere core.
type kCore struct {
	Halves     [2]*decad.Body // upper, lower
	Keys       [2]*decad.Body
	JointBolts [2]*fastener.Bolt
	JointNuts  [2]*fastener.Nut
}

// cutter removes tools from one body in turn and keeps the sketches the tools came from.
type cutter struct {
	ctx      context.Context
	body     *decad.Body
	sketches []*sketch.Sketch
	label    string
}

// at names the step the next cut belongs to.
func (c *cutter) at(label string) *cutter {
	c.label = label
	return c
}

// cut removes a tool built by this package. The builder has already wrapped its error.
func (c *cutter) cut(tool *decad.Body, sks []*sketch.Sketch, err error) error {
	if err != nil {
		return err
	}
	c.sketches = append(c.sketches, sks...)
	out, err := cutBody(c.ctx, c.label, c.body, tool)
	if err != nil {
		return err
	}
	c.body = out
	return nil
}

// cutFastener removes a tool built by m2fastener.
func (c *cutter) cutFastener(tool *decad.Body, sk *sketch.Sketch, err error) error {
	if err != nil {
		return wrap(c.label, err)
	}
	return c.cut(tool, []*sketch.Sketch{sk}, nil)
}

// drawCap draws the closed profile (0, floor) -> (rho, floor) -> (rho, top) -> (0, top) with the corner at
// (rho, floor) rounded. The sides are positioned by their lines, so the fillet removes only its corner point.
func drawCap(sk *sketch.Sketch, floor, rho, top, round float64) error {
	p0 := sk.CreatePoint(0, floor)
	corner := sk.CreatePoint(rho, floor)
	far := sk.CreatePoint(rho, top)
	e := sk.CreatePoint(0, top)
	l0 := sk.CreateLine(p0, corner)
	l1 := sk.CreateLine(corner, far)
	l2 := sk.CreateLine(far, e)
	l3 := sk.CreateLine(e, p0)
	sk.AddConstraint(
		sketch.NewHorizontal(l0), sketch.NewVertical(l1), sketch.NewHorizontal(l2), sketch.NewVertical(l3),
		lineAtDistance(sk, l0, floor), lineAtDistance(sk, l1, rho), lineAtDistance(sk, l2, top),
		lineAtDistance(sk, l3, 0),
	)
	_, err := sketch.CreateFillet(sk, l0, l1, corner, round)
	return err
}

// drawHemisphere draws the blank's profile in (rho, z): the equator, the 0.5 seam rim chamfer, the arc to the pole and
// the axis.
func drawHemisphere(sk *sketch.Sketch, rk float64, upper bool) {
	o := sk.Origin()
	phi := 0.5 / rk
	sign := 1.0
	if !upper {
		sign = -1
	}
	equator := sk.CreatePoint(rk-seamChamfer, 0)
	rim := sk.CreatePoint(rk*math.Cos(phi), sign*rk*math.Sin(phi))
	pole := sk.CreatePoint(0, sign*rk)
	var arc *sketch.Arc
	if upper {
		arc = sk.CreateArc(o, rim, pole)
	} else {
		arc = sk.CreateArc(o, pole, rim)
	}
	sk.CreateLine(equator, rim)
	sk.CreateLine(o, equator)
	axis := sk.CreateLine(pole, o)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(o, equator, rk-seamChamfer),
		sketch.NewVerticalDistance(o, equator, 0),
		sketch.NewRadius(arc, rk),
		sketch.NewVertical(axis),
		sketch.NewVerticalDistance(o, rim, sign*rk*math.Sin(phi)),
	)
}

// boreTool builds the bore revolve about the axis u from a = 15.0 to RK + 1.
func boreTool(ctx context.Context, doc *decad.Document, dm Dimensions, u r3.Vec) (*decad.Body, []*sketch.Sketch,
	error) {
	body, sk, err := revolveRho(ctx, doc, r3.Vec{}, u, func(s *sketch.Sketch) error {
		return drawCap(s, Seat, KBoreRadius, dm.RK+boreReach, boreFloorRound)
	})
	if err != nil {
		return nil, nil, err
	}
	return body, []*sketch.Sketch{sk}, nil
}

// drawRoof draws the teardrop polygon in (across, height) with six lines head to tail, counter-clockwise.
func drawRoof(sk *sketch.Sketch) {
	o := sk.Origin()
	p := [6]*sketch.Point{
		sk.CreatePoint(-3.6, -1), sk.CreatePoint(3.6, -1), sk.CreatePoint(3.6, 3.825),
		sk.CreatePoint(1.0, 6.425), sk.CreatePoint(-1.0, 6.425), sk.CreatePoint(-3.6, 3.825),
	}
	var l [6]*sketch.Line
	for i := range l {
		l[i] = sk.CreateLine(p[i], p[(i+1)%len(p)])
	}
	bottom, rightSide, rightRoof, top, leftRoof, leftSide := l[0], l[1], l[2], l[3], l[4], l[5]
	sk.AddConstraint(
		sketch.NewHorizontal(bottom), sketch.NewHorizontal(top), sketch.NewVertical(rightSide),
		sketch.NewVertical(leftSide),
		sketch.NewHorizontalDistance(o, p[0], -3.6), sketch.NewHorizontalDistance(o, p[1], 3.6),
		sketch.NewHorizontalDistance(o, p[3], 1.0), sketch.NewHorizontalDistance(o, p[4], -1.0),
		sketch.NewVerticalDistance(o, p[0], -1), sketch.NewVerticalDistance(o, p[3], 6.425),
		sketch.NewAngle(bottom, rightRoof, 135), sketch.NewAngle(bottom, leftRoof, -135),
	)
}

// roofPrism builds the teardrop roof prism along the seam axis u for a half whose roof points along hgt, with its
// start cap chamfered.
func roofPrism(ctx context.Context, doc *decad.Document, dm Dimensions, u, hgt r3.Vec) (*decad.Body, *sketch.Sketch,
	error) {
	across := hgt.Cross(u)
	f, err := r3.NewFrame(u.Scale(seamRoofStart), across, hgt)
	if err != nil {
		return nil, nil, wrap("roof frame", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("roof sketch", err)
	}
	drawRoof(sk)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, wrap("roof sketch", err)
	}
	prism, err := extrudeAlong(ctx, "roof prism", doc, sk, profile, dm.RK+roofReach-seamRoofStart)
	if err != nil {
		return nil, nil, err
	}
	capRef := decad.Faces(decad.FaceCreatedBy(decad.CapStart(prism)))
	loop := decad.OuterLoopOf(decad.CapStart(prism))
	roofs := decad.Edges(loop, decad.ParallelTo(across.Scale(-1).Add(hgt))).Or(loop, decad.ParallelTo(across.Add(hgt)))
	rest := decad.Edges(loop, decad.ParallelTo(hgt)).Or(loop, decad.ParallelTo(across))
	if err := checkCtx(ctx, "roof edge chamfer"); err != nil {
		return nil, nil, err
	}
	r1, err := decad.Chamfer(prism, roofs, mm(seamChamfer)).Asymmetric(capRef, mm(math.Sqrt2/2)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("roof edge chamfer", err)
	}
	r2, err := chamferBody(ctx, "roof side chamfer", r1, rest, seamChamfer)
	if err != nil {
		return nil, nil, err
	}
	return r2, sk, nil
}

// seamBoreTool builds the bore about the seam axis u joined with the teardrop roof prism of the half.
func seamBoreTool(ctx context.Context, doc *decad.Document, dm Dimensions, u, hgt r3.Vec) (*decad.Body,
	[]*sketch.Sketch, error) {
	bore, sks, err := boreTool(ctx, doc, dm, u)
	if err != nil {
		return nil, nil, err
	}
	roof, sk, err := roofPrism(ctx, doc, dm, u, hgt)
	if err != nil {
		return nil, nil, err
	}
	both, err := unionBodies(ctx, "seam bore and roof", bore, roof)
	if err != nil {
		return nil, nil, err
	}
	return both, append(sks, sk), nil
}

// nutCavityTool builds the hexagonal nut cavity of a site with an R0.5 round over both cap loops.
func nutCavityTool(ctx context.Context, doc *decad.Document, site m2fastener.Site) (*decad.Body, []*sketch.Sketch,
	error) {
	if err := checkCtx(ctx, "nut cavity"); err != nil {
		return nil, nil, err
	}
	tool, sk, err := m2fastener.HexPocketTool(ctx, doc, site, m2fastener.NutCavityHeight)
	if err != nil {
		return nil, nil, wrap("nut cavity", err)
	}
	tool, err = filletBody(ctx, "nut cavity round", tool, loopsOfBothCaps(tool), nutCavityRound)
	if err != nil {
		return nil, nil, err
	}
	return tool, []*sketch.Sketch{sk}, nil
}

// jointBore builds the counterbore revolve about the joint axis: the head counterbore for the upper half and the nut
// counterbore, mirrored, for the lower half.
func jointBore(ctx context.Context, doc *decad.Document, dm Dimensions, site m2fastener.Site, upper bool) (
	*decad.Body, []*sketch.Sketch, error) {
	jx, jy := site.Head.X, site.Head.Y
	origin := r3.NewVec(jx, jy, 0)
	f, err := r3.NewFrame(origin, dirX, dirZ)
	if err != nil {
		return nil, nil, wrap("joint bore frame", err)
	}
	floor, top := jointUpperFloor, dm.RK+boreReach
	if !upper {
		floor, top = jointLowerFloor, -(dm.RK + boreReach)
	}
	body, sk, err := revolveAbout(ctx, doc, f, origin, dirZ, func(s *sketch.Sketch) error {
		return drawCap(s, floor, jointBoreRadius, top, boreFloorRound)
	})
	if err != nil {
		return nil, nil, err
	}
	return body, []*sketch.Sketch{sk}, nil
}

// drawFrustum draws the rim blunting profile in (t along the joint normal, r from it). The slanted line is exactly
// 45 degrees.
func drawFrustum(sk *sketch.Sketch, rk, rc float64) {
	o := sk.Origin()
	tS := math.Sqrt(rk*rk - rc*rc)
	t0 := tS - rc + frustumTruncation
	tEnd := rk + 1.0
	q := [4]*sketch.Point{
		sk.CreatePoint(t0, 0),
		sk.CreatePoint(t0, frustumTruncation),
		sk.CreatePoint(tEnd, rc+rk+1.0-tS),
		sk.CreatePoint(tEnd, 0),
	}
	sk.CreateLine(q[0], q[1])
	slant := sk.CreateLine(q[1], q[2])
	sk.CreateLine(q[2], q[3])
	axisLine := sk.CreateLine(q[3], q[0])
	sk.AddConstraint(
		sketch.NewHorizontalDistance(o, q[0], t0), sketch.NewVerticalDistance(o, q[0], 0),
		sketch.NewHorizontalDistance(o, q[1], t0), sketch.NewVerticalDistance(o, q[1], frustumTruncation),
		sketch.NewHorizontalDistance(o, q[2], tEnd),
		sketch.NewHorizontalDistance(o, q[3], tEnd), sketch.NewVerticalDistance(o, q[3], 0),
		sketch.NewAngle(slant, axisLine, 135),
	)
}

// bluntTool builds the frustum that blunts the rim of a joint counterbore where it meets the dome.
func bluntTool(ctx context.Context, doc *decad.Document, dm Dimensions, site m2fastener.Site, upper bool) (
	*decad.Body, []*sketch.Sketch, error) {
	jx, jy := site.Head.X, site.Head.Y
	zJ := math.Sqrt(dm.RK*dm.RK - (jx*jx + jy*jy))
	if !upper {
		zJ = -zJ
	}
	n := r3.NewVec(jx, jy, zJ).Scale(1 / dm.RK)
	m, ok := r3.NewVec(-jy, jx, 0).Normalize()
	if !ok {
		return nil, nil, fmt.Errorf("cubepuzzle: blunting tool: joint axis lies on the Z axis")
	}
	f, err := r3.NewFrame(r3.Vec{}, n, m)
	if err != nil {
		return nil, nil, wrap("blunting frame", err)
	}
	body, sk, err := revolveAbout(ctx, doc, f, r3.Vec{}, n, func(s *sketch.Sketch) error {
		drawFrustum(s, dm.RK, dm.BluntRadius)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return body, []*sketch.Sketch{sk}, nil
}

// keyFrame is the frame of a key or key pocket sketch: its long side runs along (1, -1, 0), its normal is +Z for up
// and -Z otherwise.
func keyFrame(origin r3.Vec, up bool) (r3.Frame, error) {
	long := r3.NewVec(1/math.Sqrt2, -1/math.Sqrt2, 0)
	normal := r3.NewVec(0, 0, 1)
	if !up {
		normal = r3.NewVec(0, 0, -1)
	}
	return r3.NewFrame(origin, long, normal.Cross(long))
}

// keyPocketTool builds one key pocket cutter: from 1.0 past the seam to 2.2 into the half, with its closed end's cap
// loop chamfered 0.5.
func keyPocketTool(ctx context.Context, doc *decad.Document, center r3.Vec, upper bool) (*decad.Body,
	[]*sketch.Sketch, error) {
	z := -keyPocketReach
	if !upper {
		z = keyPocketReach
	}
	f, err := keyFrame(r3.NewVec(center.X, center.Y, z), upper)
	if err != nil {
		return nil, nil, wrap("key pocket frame", err)
	}
	r := keyPocketRound
	b, sk, err := prismFrom(ctx, doc, f, -keyPocketLong/2, -keyPocketShort/2, keyPocketLong/2, keyPocketShort/2,
		[4]float64{r, r, r, r}, keyPocketReach+keyPocketDepth)
	if err != nil {
		return nil, nil, err
	}
	tool, err := chamferBody(ctx, "key pocket chamfer", b, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b))), seamChamfer)
	if err != nil {
		return nil, nil, err
	}
	return tool, []*sketch.Sketch{sk}, nil
}

// keyBody builds one key centered on the seam with both cap loops chamfered.
func keyBody(ctx context.Context, doc *decad.Document, center r3.Vec) (*decad.Body, *sketch.Sketch, error) {
	f, err := keyFrame(r3.NewVec(center.X, center.Y, -keyHeight/2), true)
	if err != nil {
		return nil, nil, wrap("key frame", err)
	}
	r := keyRound
	b, sk, err := prismFrom(ctx, doc, f, -keyLong/2, -keyShort/2, keyLong/2, keyShort/2, [4]float64{r, r, r, r},
		keyHeight)
	if err != nil {
		return nil, nil, err
	}
	key, err := chamferBody(ctx, "key chamfer", b, loopsOfBothCaps(b), keyChamfer)
	if err != nil {
		return nil, nil, err
	}
	return key, sk, nil
}

// hemisphere builds one K hemisphere: the blank and every cut of its half.
func hemisphere(ctx context.Context, doc *decad.Document, dm Dimensions, upper bool) (*decad.Body, []*sketch.Sketch,
	error) {
	name := "upper core half"
	ownIndex, hgt := 1, dirZ
	if !upper {
		name = "lower core half"
		ownIndex, hgt = 0, dirZ.Scale(-1)
	}
	f, err := r3.NewFrame(r3.Vec{}, dirX, dirZ)
	if err != nil {
		return nil, nil, wrap(name+" frame", err)
	}
	blank, sk, err := revolveAbout(ctx, doc, f, r3.Vec{}, dirZ, func(s *sketch.Sketch) error {
		drawHemisphere(s, dm.RK, upper)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	c := &cutter{ctx: ctx, body: blank, sketches: []*sketch.Sketch{sk}}
	own := dm.CenterSites[ownIndex]
	seams := dm.CenterSites[2:]
	axes := dm.CenterAxes[2:]

	if err := c.at(name + " own bore").cut(boreTool(ctx, doc, dm, dm.CenterAxes[ownIndex])); err != nil {
		return nil, nil, err
	}
	for i := range seams {
		if err := c.at(name + " seam bore").cut(seamBoreTool(ctx, doc, dm, axes[i], hgt)); err != nil {
			return nil, nil, err
		}
	}
	if err := c.at(name + " own bolt hole").cutFastener(m2fastener.RoundedHoleTool(ctx, doc, own)); err != nil {
		return nil, nil, err
	}
	for _, site := range seams {
		if err := c.at(name + " seam bolt hole").cutFastener(m2fastener.RoundedHoleTool(ctx, doc, site)); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.JointSites {
		if err := c.at(name + " joint bolt hole").cutFastener(m2fastener.RoundedHoleTool(ctx, doc, site)); err != nil {
			return nil, nil, err
		}
	}
	if err := c.at(name + " own nut cavity").cut(nutCavityTool(ctx, doc, own)); err != nil {
		return nil, nil, err
	}
	for _, site := range seams {
		if err := c.at(name + " seam nut cavity").cut(nutCavityTool(ctx, doc, site)); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.JointSites {
		if err := c.at(name + " joint counterbore").cut(jointBore(ctx, doc, dm, site, upper)); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.JointSites {
		if upper {
			if err := c.at(name + " joint head pocket").cutFastener(m2fastener.PocketTool(ctx, doc, site)); err != nil {
				return nil, nil, err
			}
			continue
		}
		if err := c.at(name + " joint nut pocket").cutFastener(
			m2fastener.RoundedHexPocketTool(ctx, doc, site, jointNutDepth, nutCavityRound)); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.JointSites {
		if err := c.at(name + " rim blunting").cut(bluntTool(ctx, doc, dm, site, upper)); err != nil {
			return nil, nil, err
		}
	}
	for _, center := range keyCenters {
		if err := c.at(name + " key pocket").cut(keyPocketTool(ctx, doc, center, upper)); err != nil {
			return nil, nil, err
		}
	}
	if err := requireSolid(c.body, name); err != nil {
		return nil, nil, err
	}
	return c.body, c.sketches, nil
}

// coreK builds the K core: two hemispheres, two keys and the joint bolts and nuts.
func coreK(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (kCore, []*sketch.Sketch, error) {
	var k kCore
	var sketches []*sketch.Sketch
	for i, upper := range []bool{true, false} {
		half, sks, err := hemisphere(ctx, doc, dm, upper)
		if err != nil {
			return kCore{}, nil, err
		}
		k.Halves[i] = half
		sketches = append(sketches, sks...)
	}
	for i, center := range keyCenters {
		key, sk, err := keyBody(ctx, doc, center)
		if err != nil {
			return kCore{}, nil, err
		}
		k.Keys[i] = key
		sketches = append(sketches, sk)
	}
	for i, site := range dm.JointSites {
		if err := checkCtx(ctx, "joint bolt"); err != nil {
			return kCore{}, nil, err
		}
		bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
		if err != nil {
			return kCore{}, nil, wrap("joint bolt", err)
		}
		k.JointBolts[i] = bolt
		sketches = append(sketches, bolt.Sketches()...)
		if err := checkCtx(ctx, "joint nut"); err != nil {
			return kCore{}, nil, err
		}
		nut, err := m2fastener.PlaceNut(ctx, doc, site)
		if err != nil {
			return kCore{}, nil, wrap("joint nut", err)
		}
		k.JointNuts[i] = nut
		sketches = append(sketches, nut.Sketches()...)
	}
	return k, sketches, nil
}

// drawSpider draws the spider blank's profile in (rho, z). Both cone lines are exactly 45 degrees.
func drawSpider(sk *sketch.Sketch) {
	o := sk.Origin()
	p := [6]*sketch.Point{
		sk.CreatePoint(0, -15), sk.CreatePoint(6, -15), sk.CreatePoint(16, -5),
		sk.CreatePoint(16, 5), sk.CreatePoint(6, 15), sk.CreatePoint(0, 15),
	}
	var l [6]*sketch.Line
	for i := range l {
		l[i] = sk.CreateLine(p[i], p[(i+1)%len(p)])
	}
	bottom, lowerCone, upperCone, top := l[0], l[1], l[3], l[4]
	sk.AddConstraint(
		sketch.NewHorizontalDistance(o, p[0], 0), sketch.NewVerticalDistance(o, p[0], -15),
		sketch.NewHorizontalDistance(o, p[1], 6), sketch.NewVerticalDistance(o, p[1], -15),
		sketch.NewHorizontalDistance(o, p[2], 16),
		sketch.NewHorizontalDistance(o, p[3], 16), sketch.NewVerticalDistance(o, p[3], 5),
		sketch.NewVerticalDistance(o, p[4], 15),
		sketch.NewHorizontalDistance(o, p[5], 0), sketch.NewVerticalDistance(o, p[5], 15),
		sketch.NewAngle(bottom, lowerCone, 45), sketch.NewAngle(upperCone, top, 45),
	)
}

// drawKeyhole draws the keyhole polygon in the frame of a site's cavity: the half hexagon opposite the slot joined to
// a rectangle of the hexagon's width that runs out along +U.
func drawKeyhole(sk *sketch.Sketch) {
	o := sk.Origin()
	r := m2fastener.NutCavityRadius
	flat := r * math.Sqrt(3) / 2
	q := [5]*sketch.Point{
		sk.CreatePoint(spiderSlot, -flat), sk.CreatePoint(spiderSlot, flat), sk.CreatePoint(-r/2, flat),
		sk.CreatePoint(-r, 0), sk.CreatePoint(-r/2, -flat),
	}
	var l [5]*sketch.Line
	for i := range l {
		l[i] = sk.CreateLine(q[i], q[(i+1)%len(q)])
	}
	sk.AddConstraint(
		sketch.NewVertical(l[0]), sketch.NewHorizontal(l[1]), sketch.NewHorizontal(l[4]),
		sketch.NewVerticalDistance(o, q[1], flat), sketch.NewVerticalDistance(o, q[4], -flat),
		sketch.NewHorizontalDistance(o, q[0], spiderSlot),
		sketch.NewHorizontalDistance(o, q[3], -r), sketch.NewVerticalDistance(o, q[3], 0),
		sketch.NewHorizontalDistance(o, q[2], -r/2), sketch.NewHorizontalDistance(o, q[4], -r/2),
	)
}

// keyholeTool builds one keyhole tool: an extrude along the site's bolt axis over the nut cavity's height with both
// cap loops rounded.
func keyholeTool(ctx context.Context, doc *decad.Document, site m2fastener.Site) (*decad.Body, []*sketch.Sketch,
	error) {
	f, err := site.Across(site.Cavity)
	if err != nil {
		return nil, nil, wrap("keyhole frame", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, nil, wrap("keyhole sketch", err)
	}
	drawKeyhole(sk)
	profile, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, nil, wrap("keyhole sketch", err)
	}
	tool, err := extrudeAlong(ctx, "keyhole", doc, sk, profile, m2fastener.NutCavityHeight)
	if err != nil {
		return nil, nil, err
	}
	tool, err = filletBody(ctx, "keyhole round", tool, loopsOfBothCaps(tool), nutCavityRound)
	if err != nil {
		return nil, nil, err
	}
	return tool, []*sketch.Sketch{sk}, nil
}

// coreS builds the spider: the blank, four side cuts, six bolt holes and six keyhole slots.
func coreS(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error) {
	f, err := r3.NewFrame(r3.Vec{}, dirX, dirZ)
	if err != nil {
		return nil, nil, wrap("spider frame", err)
	}
	blank, sk, err := revolveAbout(ctx, doc, f, r3.Vec{}, dirZ, func(s *sketch.Sketch) error {
		drawSpider(s)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	c := &cutter{ctx: ctx, body: blank, sketches: []*sketch.Sketch{sk}}
	reach := spiderBoxReach
	cuts := [][6]float64{
		{spiderEdge, reach, -reach, reach, -reach, reach},
		{-reach, -spiderEdge, -reach, reach, -reach, reach},
		{-reach, reach, spiderEdge, reach, -reach, reach},
		{-reach, reach, -reach, -spiderEdge, -reach, reach},
	}
	for _, b := range cuts {
		tool, bsk, err := box(ctx, doc, b[0], b[1], b[2], b[3], b[4], b[5])
		if err != nil {
			return nil, nil, err
		}
		if err := c.at("spider side cut").cut(tool, []*sketch.Sketch{bsk}, nil); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.CenterSites {
		if err := c.at("spider bolt hole").cutFastener(m2fastener.RoundedHoleTool(ctx, doc, site)); err != nil {
			return nil, nil, err
		}
	}
	for _, site := range dm.CenterSites {
		if err := c.at("spider keyhole").cut(keyholeTool(ctx, doc, site)); err != nil {
			return nil, nil, err
		}
	}
	if err := requireSolid(c.body, "spider"); err != nil {
		return nil, nil, err
	}
	return c.body, c.sketches, nil
}
