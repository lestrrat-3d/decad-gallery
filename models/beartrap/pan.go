package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// The pan is the owner's: a 2 mm plate R33.33 with a rim hanging to Z 43, chamfered 0.5 round its top and bottom
// outer edges, and a bead on the rim's inside, which leans out from R30.44 at the rim's foot to R31.33 under the
// plate, with an R0.5 round on its inside corner at the foot. The model rounds the rim's inside corner under the
// plate R0.5 too. The carrier is one printed part with it: two
// cheeks either side of the dog hang from the plate's underside to a hub about P. A nose under the -X cheek carries a
// 45° bump that sits on the leaf spring's ridge and holds the pan level. The pan prints upside down, on its top face.
const (
	panR      = 33.33 // the pan's outer radius, the owner's
	panTop    = 50.0  // the pan's top face
	panUnder  = 48.0  // the plate's underside
	rimBottom = 43.0  // the rim's bottom face, which the dog's end catches under
	panEdge   = 0.5   // the owner's chamfers round the top and bottom outer edges
	beadFoot  = 30.44 // the rim's inside radius at its foot
	beadTop   = 31.33 // the rim's inside radius under the plate
	beadRound = 0.5   // the rounds at the rim's inside foot and under the plate

	cheekX0, cheekX1 = 2.5, 5.5 // |X| of each cheek's inner and outer faces: the dog passes between them
	cheekFront       = -2.0     // the cheeks' -Y faces
	cheekLow         = 16.0     // the cheeks' bottom edge at their -Y face
	hubR             = 6.0      // the hub round P
	carrierBoreR     = 3.85     // the bore on the pivot axle: Regular fit
	cheekBack        = 32.37    // the cheeks' +Y faces, inside the rim's flat foot at |X| = 5.5
	cheekEdge        = 0.5      // the chamfer on the cheeks' faces

	// The nose, drawn in (X, Z) and extruded over |Y| <= noseHalfY under the -X cheek: a finger whose -X face carries
	// the bump. With the pan level the bump's lower flank lies on the ridge's upper flank.
	noseX0, noseX1 = -4.7, -2.6 // the finger's faces
	noseTip        = 7.9        // the finger's tip
	noseBump       = 1.0        // how far the bump stands off the finger
	noseHalfY      = 2.0
)

// noseBumpZ is the bump's crest height with the pan level: its lower flank on the ridge's upper flank.
const noseBumpZ = ridgeZ + ridgeH + noseBump - (noseX0 - leafFace)

// panSketch draws the pan's half section in (r, Z) on the plane X = 0, r along +Y, for a revolve about the Z axis. Its
// two inside corners are sharp here: BuildPan rounds them after the revolve.
func panSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	axisLow := s.CreatePoint(0, panUnder)
	corner := s.CreatePoint(beadTop, panUnder)
	foot := s.CreatePoint(beadFoot, rimBottom)
	lowOut := s.CreatePoint(panR-panEdge, rimBottom)
	sideLow := s.CreatePoint(panR, rimBottom+panEdge)
	sideTop := s.CreatePoint(panR, panTop-panEdge)
	topOut := s.CreatePoint(panR-panEdge, panTop)
	axisTop := s.CreatePoint(0, panTop)
	bottom := s.CreateLine(axisLow, corner)
	s.CreateLine(corner, foot)
	rimLow := s.CreateLine(foot, lowOut)
	s.CreateLine(lowOut, sideLow)
	side := s.CreateLine(sideLow, sideTop)
	s.CreateLine(sideTop, topOut)
	top := s.CreateLine(topOut, axisTop)
	axis := s.CreateLine(axisTop, axisLow)
	s.AddConstraint(
		sketch.NewHorizontalDistance(o, axisLow, 0), sketch.NewVerticalDistance(o, axisLow, panUnder),
		sketch.NewHorizontal(bottom), sketch.NewHorizontalDistance(axisLow, corner, beadTop),
		sketch.NewVertical(axis), sketch.NewVerticalDistance(axisLow, axisTop, panTop-panUnder),
		sketch.NewHorizontal(top), sketch.NewHorizontalDistance(axisTop, topOut, panR-panEdge),
		sketch.NewHorizontalDistance(topOut, sideTop, panEdge), sketch.NewVerticalDistance(sideTop, topOut, panEdge),
		sketch.NewVertical(side), sketch.NewVerticalDistance(sideLow, sideTop, panTop-rimBottom-2*panEdge),
		sketch.NewHorizontalDistance(lowOut, sideLow, panEdge), sketch.NewVerticalDistance(lowOut, sideLow, panEdge),
		sketch.NewHorizontal(rimLow), sketch.NewHorizontalDistance(foot, lowOut, panR-panEdge-beadFoot),
	)
	return s
}

// circleEdge names the one circular edge of body round the Z axis at height z with radius r.
func circleEdge(body *decad.Body, r, z float64) *decad.EdgeQuery {
	var q *decad.EdgeQuery
	for _, e := range body.Edges() {
		c, ok := e.Curve().(decad.Circle3)
		if !ok || math.Abs(c.Center.Z-z) > 1e-6 || math.Abs(c.Radius.Base()-r) > 1e-6 {
			continue
		}
		if q != nil {
			panic(fmt.Errorf("more than one circular edge R%g at Z %g", r, z))
		}
		q = decad.Edges(decad.EndpointAt(e.Start().Position().Value), decad.Circular())
	}
	if q == nil {
		panic(fmt.Errorf("no circular edge R%g at Z %g", r, z))
	}
	return q
}

// BuildPan builds the pan with its carrier and nose, level, in place over the trap.
func BuildPan(ctx context.Context, doc *decad.Document) *decad.Body {
	s := panSketch()
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve pan: %w", err))
	}
	profile := singleProfile(ctx, s, 0, "pan")
	pan := mustPair(decad.Revolve(doc, s, profile, decad.ConstructionAxis{Origin: r3.Vec{}, Dir: r3.Vec{Z: 1}},
		decad.FullRevolution{}).Do(ctx))
	// The rim's inside corner at its foot takes the owner's R0.5 round, and the corner where it meets the plate's
	// underside the same round.
	for _, c := range [][2]float64{{beadFoot, rimBottom}, {beadTop, panUnder}} {
		pan = mustPair(decad.Fillet(pan, circleEdge(pan, c[0], c[1]).Exactly(1), units.Millimeters(beadRound)).Do(ctx))
	}
	// Each cheek is bored, coved and chamfered as plain prisms, and the nose joins the -X cheek, before the cheek joins
	// the pan: after the union Decad refuses each of these.
	for _, x0 := range []float64{-cheekX1, cheekX0} {
		cheek := extrudeSketch(ctx, doc, cheekSketch(x0), 0, cheekX1-cheekX0, "carrier cheek")
		bore := rod(ctx, doc, r3.Vec{X: x0 - 1, Y: TriggerPivot[0], Z: TriggerPivot[1]}, r3.Vec{X: 1}, cheekX1-cheekX0+2,
			carrierBoreR, "carrier bore")
		cheek = coveCheek(ctx, doc, mustPair(decad.Cut(cheek, bore).Do(ctx)), x0)
		// The chamfer round each cheek's faces stops 3 mm short of the plate: Decad cannot chamfer an edge that meets
		// the coves' rounds.
		near := func(e *decad.Edge) bool {
			return max(e.Start().Position().Value.Z, e.End().Position().Value.Z) > panUnder-3
		}
		cheek, _, err := edgefinish.ChamferExcept(ctx, cheek, r3.Vec{X: 1}, []float64{x0, x0 + cheekX1 - cheekX0},
			edgefinish.Outer, near, cheekEdge)
		if err != nil {
			panic(fmt.Errorf("finish cheek edges: %w", err))
		}
		if x0 < 0 {
			cheek = mustPair(decad.Union(cheek, xzPrism(ctx, doc, noseOutline(), -noseHalfY, noseHalfY, "nose")).Do(ctx))
		}
		pan = mustPair(decad.Union(pan, cheek).Do(ctx))
	}
	return verified(ctx, pan, "pan")
}

// coveCheek rounds R0.5 the two corners where a cheek, its -X face at x0, will meet the plate's underside along its
// sides. Decad cannot round them once the cheek has joined the pan, so the cheek first takes a slab of the plate's
// underside, the slab and the cheek are rounded as plain prisms, and the slab later joins the plate it lies in. The
// slab ends at Y 30, where the plate's underside meets its rim round, and the cheek's front corner stays sharp:
// Decad refuses a fillet whose edges share a corner.
func coveCheek(ctx context.Context, doc *decad.Document, cheek *decad.Body, x0 float64) *decad.Body {
	x1 := x0 + cheekX1 - cheekX0
	slab := box(ctx, doc, r3.Vec{X: x0 - 1, Y: cheekFront - 1, Z: panUnder}, r3.Vec{X: x1 + 1, Y: 30, Z: panUnder + 1},
		"cheek slab")
	cheek = mustPair(decad.Union(cheek, slab).Do(ctx))
	q, n := edgesWhere(cheek, func(a, b r3.Vec) bool {
		on := func(p r3.Vec) bool {
			return math.Abs(p.Z-panUnder) < 1e-6 && p.X > x0-1e-6 && p.X < x1+1e-6 && p.Y < 30+1e-6
		}
		return on(a) && on(b) && math.Abs(a.X-b.X) < 1e-6
	})
	if n == 0 {
		panic("cove: no cheek edge under the slab")
	}
	return mustPair(decad.Fillet(cheek, q.Exactly(n), units.Millimeters(beadRound)).Do(ctx))
}

// edgesWhere names every reflex edge of body whose two ends keep accepts, and how many there are.
func edgesWhere(body *decad.Body, keep func(a, b r3.Vec) bool) (*decad.EdgeQuery, int) {
	var q *decad.EdgeQuery
	n := 0
	for _, e := range body.Edges() {
		a, b := e.Start().Position().Value, e.End().Position().Value
		if !keep(a, b) || e.Wedge() != decad.WedgeReflex {
			continue
		}
		preds := []decad.EdgePredicate{decad.EndpointAt(a), decad.EndpointAt(b)}
		if q == nil {
			q = decad.Edges(preds...)
		} else {
			q = q.Or(preds...)
		}
		n++
	}
	return q, n
}

// noseOutline is the nose in (X, Z): the finger from its tip up into the cheek, its -X face stepping out over the
// bump's two 45° flanks, and a 0.8 mm flat below the bump that blunts the tip.
func noseOutline() [][2]float64 {
	c := noseBumpZ
	return [][2]float64{
		{noseX1, noseTip}, {noseX1, cheekLow + 1}, {noseX0, cheekLow + 1}, {noseX0, c + noseBump},
		{noseX0 - noseBump, c}, {noseX0, c - noseBump}, {noseX0, noseTip},
	}
}

// cheekSketch draws one cheek in (Y, Z) on the plane X = x0, its normal along +X: from its -Y face along a bottom edge
// tangent to the hub, round the hub's underside, up a 45° face tangent to the hub to cheekBack, and up that face into
// the plate.
func cheekSketch(x0 float64) *sketch.Sketch {
	s := newSketch(r3.Vec{X: x0}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	py, pz := TriggerPivot[0], TriggerPivot[1]
	k := hubR / math.Sqrt2
	backLow := pz + k + (py + k - cheekBack) // where the 45° face meets cheekBack
	topZ := panUnder + 1                     // inside the plate
	front := s.CreatePoint(cheekFront, cheekLow)
	low := s.CreatePoint(py-1, pz-hubR+.05)
	high := s.CreatePoint(py+k, pz+k)
	back := s.CreatePoint(cheekBack, backLow)
	backTop := s.CreatePoint(cheekBack, topZ)
	frontTop := s.CreatePoint(cheekFront, topZ)
	center := s.CreatePoint(py, pz)
	bottom := s.CreateLine(front, low)
	hub := s.CreateArc(center, low, high)
	slope := s.CreateLine(high, back)
	backFace := s.CreateLine(back, backTop)
	topFace := s.CreateLine(backTop, frontTop)
	frontFace := s.CreateLine(frontTop, front)
	s.AddConstraint(
		sketch.NewHorizontalDistance(o, center, py), sketch.NewVerticalDistance(o, center, pz), sketch.NewRadius(hub, hubR),
		sketch.NewHorizontalDistance(o, front, cheekFront), sketch.NewVerticalDistance(o, front, cheekLow),
		sketch.NewTangent(bottom, hub), sketch.NewTangent(slope, hub),
		sketch.NewHorizontalDistance(o, back, cheekBack), sketch.NewVerticalDistance(o, back, backLow),
		sketch.NewVertical(backFace), sketch.NewHorizontal(topFace), sketch.NewVertical(frontFace),
		sketch.NewVerticalDistance(o, frontTop, topZ),
	)
	return s
}

// singleProfile requires s fully constrained and returns its one valid profile with holes holes.
func singleProfile(ctx context.Context, s *sketch.Sketch, holes int, name string) *sketch.Profile {
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify %s: %w", name, err))
	}
	var profile *sketch.Profile
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == holes {
			if profile != nil {
				panic(fmt.Errorf("%s: more than one valid profile with %d holes", name, holes))
			}
			profile = p
		}
	}
	if profile == nil {
		panic(fmt.Errorf("%s: no valid profile with %d holes", name, holes))
	}
	return profile
}

// PanAxle is the carrier's printed axle along X through P, pressed into both ears of the base and flush with their
// outer faces. It goes in from +X and steps up toward +X: radius panAxleRm in the -X ear, panAxleR through the
// cheeks, panAxleRp in the +X ear, each step a 30° cone. Between each cheek and its ear a printed collar ring sits on
// the axle: each ring stops on a cone, so the cones hold the carrier clear of the ears. The axle prints as two
// half-rounds split by the plane through its axis and Z, as the jaw rods do, and the two press-fit sockets hold the
// halves together.
const (
	panAxleR, panAxleRm, panAxleRp = 3.5, 3.0, 3.95
	collarR                        = 5.5           // the collar rings' outer radius
	collarX0                       = cheekX1 + 0.2 // |X| of each ring's cheek face: a Tight gap to the cheek
	collarLen                      = 3.0
	earX0, earX1                   = collarX0 + collarLen, collarX0 + collarLen + 4 // |X| of each ear's faces
)

// panAxleProfile is the axle's half section in (X, r): each cone starts where it meets its ring's bore at the
// ring's ear face, so the ring stops there, and both ends carry a rodTipChamfer bevel.
func panAxleProfile() [][2]float64 {
	k := math.Tan(math.Pi / 6) // a 30° cone's radial rise per unit along the axis
	cm := -earX0 + collarLen - pressGap/k
	cp := earX0 - pressGap/k
	return [][2]float64{
		{-earX1, 0}, {-earX1, panAxleRm - rodTipChamfer}, {-earX1 + rodTipChamfer, panAxleRm}, {cm, panAxleRm},
		{cm + (panAxleR-panAxleRm)/k, panAxleR}, {cp, panAxleR}, {cp + (panAxleRp-panAxleR)/k, panAxleRp},
		{earX1 - rodTipChamfer, panAxleRp}, {earX1, panAxleRp - rodTipChamfer}, {earX1, 0},
	}
}

// BuildPanAxle builds the carrier's axle by revolving panAxleProfile about P.
func BuildPanAxle(ctx context.Context, doc *decad.Document) *decad.Body {
	p := r3.Vec{Y: TriggerPivot[0], Z: TriggerPivot[1]}
	s := chainSketch(p, r3.Vec{X: 1}, r3.Vec{Z: 1}, panAxleProfile())
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve pan axle: %w", err))
	}
	axle := mustPair(decad.Revolve(doc, s, singleProfile(ctx, s, 0, "pan axle"), decad.ConstructionAxis{Origin: p,
		Dir: r3.Vec{X: 1}}, decad.FullRevolution{}).Do(ctx))
	return verified(ctx, axle, "pan axle")
}

// BuildPanCollar builds the collar ring at end (-1 or 1) of the axle: collarLen long, collarR round, pressed on the
// axle section it sits on. It prints on a face, its axis vertical, and its outer edges carry 0.5 chamfers.
func BuildPanCollar(ctx context.Context, doc *decad.Document, end float64) *decad.Body {
	bore := panAxleR
	x0 := collarX0
	if end < 0 {
		bore, x0 = panAxleRm, -earX0
	}
	s := newSketch(r3.Vec{X: x0, Y: TriggerPivot[0], Z: TriggerPivot[1]}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	s.AddConstraint(sketch.NewRadius(s.CreateCircle(s.Origin(), collarR), collarR),
		sketch.NewRadius(s.CreateCircle(s.Origin(), bore+pressGap), bore+pressGap))
	ring := extrudeSketch(ctx, doc, s, 1, collarLen, "pan collar")
	edges := decad.Edges(decad.OuterLoopOf(decad.CapStart(ring))).Or(decad.OuterLoopOf(decad.CapEnd(ring))).Exactly(2)
	return verified(ctx, mustPair(decad.Chamfer(ring, edges, units.Millimeters(.5)).Do(ctx)), "pan collar")
}
