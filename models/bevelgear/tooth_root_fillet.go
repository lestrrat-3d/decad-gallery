package bevelgear

import (
	"math"

	"github.com/lestrrat-3d/sketch"
)

// The root fillet of a radial-flank tooth (docs/model-pipeline.md "Corners and roots").
//
// Every surface of a straight bevel tooth is a cone through the pitch apex, so a fillet drawn in the back-cone tooth
// sketch and lofted to the apex scales with the distance from the apex: each section is a similar copy of the heel
// section, and the radius at the toe is the heel radius times toe_scale.
//
// The fillet cannot end tangent to the blank's root cone. The tooth Union would then hold a tangent contact, which
// decad's sector join cannot certify. The fillet arc therefore stops at T3 short of tangency, and a straight run-out
// line tangent to the arc there crosses the root cone at rootRunoutAngle and ends on the tooth's own root arc,
// which lies rootArcDepthRatio of the module inside the blank's root. The material outline then follows the root cone,
// turns by the run-out angle where the run-out crosses it, follows the arc to the flank, and follows the flank.
//
// In the tooth sketch's plane the root cone is not the circle of the blank's root radius: its outline falls toward the
// apex away from the tooth's centre line. The fillet is therefore sized against that outline (rootOutline) at the
// angle where each point lands, so no fillet foot hangs above the blank.
const (
	// rootFilletRatio is the fillet radius over the module, the rack value the spur gears use.
	rootFilletRatio = 0.38
	// rootRunoutAngle is the angle in radians at which the run-out line crosses the blank's root cone. It is the
	// largest crease the corner check accepts at the toe of the fan pinion (docs/model-pipeline.md).
	rootRunoutAngle = 10 * math.Pi / 180
	// rootArcDepthRatio is the depth of the tooth's own root arc below the root cone's outline, at the run-out's end,
	// over the module: 0.024 mm at module 2.
	rootArcDepthRatio = 0.012
	// rootFilletMinVirtualTeeth is the fewest virtual teeth that draw the fillet. decad certifies the join at the
	// fan pinion's 15.65 and above, and refuses it at 15.0 (module 4, 12 teeth against 16), 11.3 (8 against 8) and
	// 5.7 (4 against 4), where the neighbouring run-outs close the gap.
	rootFilletMinVirtualTeeth = 15.5
)

// rootFilletDims holds the heel section's fillet dimensions about the back-cone origin.
type rootFilletDims struct {
	rho    float64 // fillet radius
	hi     float64 // radius of the run-out's start T3 about the origin: the root outline there plus the run-out depth
	rc     float64 // distance from the origin to the fillet centre
	root   float64 // radius of the tooth's own root arc
	tangle float64 // distance from the origin to the flank tangent point T1
}

// radialRootFilletDims sizes the fillet of a radial-flank tooth against a blank root circle of radius blankRoot, which
// its run-out crosses at the angle runout. It reports false when the fillet does not fit: the flank's tangent point must
// lie below the base circle, where the radial line ends.
func radialRootFilletDims(module, blankRoot, base, runout float64) (rootFilletDims, bool) {
	rho := rootFilletRatio * module
	depth := rho * (1 - math.Cos(runout)) / 2
	rc := blankRoot - depth + rho
	if rc <= rho {
		return rootFilletDims{}, false
	}
	foot := math.Sqrt(rc*rc - rho*rho)
	if foot >= base-0.1*module {
		return rootFilletDims{}, false
	}
	return rootFilletDims{rho: rho, hi: blankRoot + depth, rc: rc, root: blankRoot - rootArcDepthRatio*module, tangle: foot}, true
}

// rootOutline is the radius, about the back-cone apex, at which the blank's root cone cuts the tooth sketch's plane at
// the angle phi from the tooth's centre line.
func rootOutline(d dimensions, phi float64) float64 {
	tan := math.Tan(d.coneAngle - math.Atan(d.dedendum/d.coneDist))
	c, s := math.Cos(phi), math.Sin(phi)
	return tan * d.coneDist / math.Cos(d.coneAngle) /
		(math.Hypot(c*math.Cos(d.coneAngle), s) + tan*c*math.Sin(d.coneAngle))
}

// runoutPoints places the fillet centre, the run-out's start T3 and its end D on the root arc, for the flank at the
// angle theta. sign is the side of the flank the fillet lies on.
func runoutPoints(theta, sign float64, dims rootFilletDims) (center, t3, end [2]float64) {
	rho, rc := dims.rho, dims.rc
	ca := theta + sign*math.Asin(rho/rc)
	cx, cy := rc*math.Cos(ca), rc*math.Sin(ca)
	k := (dims.hi*dims.hi - rc*rc - rho*rho) / (2 * rho * rc)
	t := ca + math.Pi + sign*math.Acos(-k)
	x3, y3 := cx+rho*math.Cos(t), cy+rho*math.Sin(t)
	// The run-out leaves T3 toward the gap's centre and inward, so its direction points down in radius.
	tx, ty := -math.Sin(t), math.Cos(t)
	if tx*x3+ty*y3 > 0 {
		tx, ty = -tx, -ty
	}
	bq := x3*tx + y3*ty
	cq := x3*x3 + y3*y3 - dims.root*dims.root
	sd := -bq - math.Sqrt(bq*bq-cq)
	return [2]float64{cx, cy}, [2]float64{x3, y3}, [2]float64{x3 + sd*tx, y3 + sd*ty}
}

// runoutCrease is the angle at which the run-out line from t3 to end crosses the root cone's outline.
func runoutCrease(d dimensions, t3, end [2]float64) float64 {
	above := func(at float64) (float64, float64, float64) {
		x, y := t3[0]+at*(end[0]-t3[0]), t3[1]+at*(end[1]-t3[1])
		phi := math.Atan2(y, x)
		return math.Hypot(x, y) - rootOutline(d, phi), phi, math.Hypot(x, y)
	}
	lo, hi := 0.0, 1.0
	for range 60 {
		mid := (lo + hi) / 2
		if gap, _, _ := above(mid); gap > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	_, phi, radius := above(hi)
	const step = 1e-5
	slope := (rootOutline(d, phi+step) - rootOutline(d, phi-step)) / (2 * step)
	// The outline runs along (slope, radius) in the radial and turning directions there.
	along := phi + math.Atan2(radius, slope)
	line := math.Atan2(end[1]-t3[1], end[0]-t3[0])
	return math.Abs(math.Remainder(line-along, math.Pi))
}

// rootFilletFor sizes the fillet of the tooth that p draws, and reports false when p has none: the member is not a
// straight one asking for it, its flanks start on an involute below the root, or the fillet does not fit.
func rootFilletFor(p Params) (rootFilletDims, bool) {
	if !p.rootFillet {
		return rootFilletDims{}, false
	}
	d, err := derive(p)
	if err != nil || d.virtualBase < d.virtualRoot || d.virtualTeeth < rootFilletMinVirtualTeeth {
		return rootFilletDims{}, false
	}
	// The flank is radial at this angle from the tooth's centre line.
	theta := math.Pi/(2*thinnedTeeth(d, p.Backlash)) + math.Tan(p.PressureAngle) - p.PressureAngle
	// The sizing depends on the angles of T3 and D, which depend on the sizing; a few rounds settle them. The root cone's
	// outline is no circle, so each round also turns the run-out by what its crease still misses.
	var dims rootFilletDims
	phi, endPhi, runout := 0.0, 0.0, rootRunoutAngle
	for range 40 {
		var ok bool
		if dims, ok = radialRootFilletDims(p.Module, rootOutline(d, phi), d.virtualBase, runout); !ok {
			return rootFilletDims{}, false
		}
		dims.root = rootOutline(d, endPhi) - rootArcDepthRatio*p.Module
		_, t3, end := runoutPoints(theta, 1, dims)
		phi, endPhi = math.Atan2(t3[1], t3[0]), math.Atan2(end[1], end[0])
		runout += rootRunoutAngle - runoutCrease(d, t3, end)
	}
	return dims, true
}

// drawRadialRootFillet draws one side of the root. flank is the first flank sample, on the base circle, and
// (fx, fy) are its coordinates. It returns the end D of the run-out on the tooth's root arc.
//
// Constraints: T1 lies on the flank's radial line through the origin; the fillet arc is tangent to that line at T1
// with radius rho and its centre rc from the origin; the run-out is tangent to the arc at T3, which lies hi from the
// origin. Dimensioning the centre's distance, not T3's collinearity, keeps the set free of redundancy.
func drawRadialRootFillet(s *sketch.Sketch, flank *sketch.Point, fx, fy float64, dims rootFilletDims) *sketch.Point {
	center := s.Origin()
	theta := math.Atan2(fy, fx)
	// The tooth is centred at pi. The fillet lies on the side of the flank away from the tooth's centre.
	sign := 1.0
	if math.Remainder(theta-math.Pi, 2*math.Pi) < 0 {
		sign = -1
	}
	rho, rc := dims.rho, dims.rc
	centerAt, t3At, endAt := runoutPoints(theta, sign, dims)
	cx, cy, x3, y3 := centerAt[0], centerAt[1], t3At[0], t3At[1]

	t1 := s.CreatePoint(dims.tangle*math.Cos(theta), dims.tangle*math.Sin(theta))
	c := s.CreatePoint(cx, cy)
	t3 := s.CreatePoint(x3, y3)
	d := s.CreatePoint(endAt[0], endAt[1])
	line := s.CreateLine(t1, flank)
	// An arc runs counterclockwise from its start to its end.
	var arc *sketch.Arc
	if (t1.X()-cx)*(y3-cy)-(t1.Y()-cy)*(x3-cx) < 0 {
		arc = s.CreateArc(c, t3, t1)
	} else {
		arc = s.CreateArc(c, t1, t3)
	}
	runout := s.CreateLine(t3, d)
	s.AddConstraint(
		sketch.NewPointOnLine(center, line),
		sketch.NewTangent(line, arc),
		sketch.NewDistance(c, t1, rho),
		sketch.NewDistance(center, c, rc),
		sketch.NewTangent(runout, arc),
		sketch.NewDistance(center, t3, dims.hi),
	)
	return d
}

// radialToothOutlineEdges is the edge count of a filleted radial-flank tooth: two flanks, the tip arc, the root arc,
// and per side a flank line, a fillet arc and a run-out line.
const radialToothOutlineEdges = 10
