package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// junctionMatch is how far a held edge endpoint may lie from its closed-form point and still name that edge. Held
// vertices of mesh Boolean results lie within the body's bound (under 0.03 mm in the test cases) of their exact point;
// the nearest other vertex at a junction end lies more than 0.3 mm away.
const junctionMatch = 0.05

// edgeEnds names one edge by its two closed-form endpoints, in either order.
type edgeEnds struct {
	a, b r3.Vec
}

// j1Loop returns the six edges of the corner's J1 loop on Rout: three sphere-cylinder edges, each with both ends on
// one of the planes x, y, z = -c, alternating with three sphere-sphere edges round the poles of the corner sphere on
// the column flats. c = CornerInner + InnerRound is the distance of the corner sphere's centre from each axis plane.
// It returns nil when the column's plan-round cylinders lie wholly outside Rout (InnerRound above about 5.82 at Rout
// 22.9, case MAX): J1 is then one closed edge between Rout and the corner sphere, which decad cannot round, and it
// stays sharp.
func j1Loop(p Params, dm Dimensions) []edgeEnds {
	ri := p.InnerRound
	c := CornerInner + ri
	// On the plane z = -c, the column's cylinder (x + c)^2 + (y + c)^2 = ri^2 meets Rout where u + v = s with
	// u = x + c, v = y + c, and uv = (s^2 - ri^2)/2. No real root: the cylinder lies outside Rout.
	s := (ri*ri + 3*c*c - dm.Rout*dm.Rout) / (2 * c)
	disc := 2*ri*ri - s*s
	if !(disc > 0) {
		return nil
	}
	far, near := -c+(s+math.Sqrt(disc))/2, -c+(s-math.Sqrt(disc))/2
	// v(i, j) puts far on axis i, near on axis j and -c on the third axis.
	v := func(i, j int) r3.Vec {
		q := [3]float64{-c, -c, -c}
		q[i], q[j] = far, near
		return r3.NewVec(q[0], q[1], q[2])
	}
	return []edgeEnds{
		{v(0, 1), v(1, 0)}, // sphere-cylinder, plane z = -c
		{v(1, 0), v(1, 2)}, // sphere-sphere, pole on the y = -CornerInner flat
		{v(1, 2), v(2, 1)}, // sphere-cylinder, plane x = -c
		{v(2, 1), v(2, 0)}, // sphere-sphere, pole on the z = -CornerInner flat
		{v(2, 0), v(0, 2)}, // sphere-cylinder, plane y = -c
		{v(0, 2), v(0, 1)}, // sphere-sphere, pole on the x = -CornerInner flat
	}
}

// heldEdges selects, for each wanted edge, the one edge of b whose held endpoints lie within junctionMatch of the
// closed-form ends. EndpointAt compares exact positions, and a Boolean result holds its vertices near, not at, their
// exact points, so the query names each edge by its held endpoints.
func heldEdges(b *decad.Body, want []edgeEnds, what string) (*decad.EdgeQuery, error) {
	var q *decad.EdgeQuery
	for i, w := range want {
		var found []*decad.Edge
		for _, e := range b.Edges() {
			s, t := e.Start().Position().Value, e.End().Position().Value
			if (near3(s, w.a) && near3(t, w.b)) || (near3(s, w.b) && near3(t, w.a)) {
				found = append(found, e)
			}
		}
		if len(found) != 1 {
			return nil, fmt.Errorf("cubepuzzle: %s edge %d from %v to %v: want 1 edge, found %d", what, i, w.a, w.b,
				len(found))
		}
		s, t := found[0].Start().Position().Value, found[0].End().Position().Value
		if q == nil {
			q = decad.Edges(decad.EndpointAt(s), decad.EndpointAt(t))
			continue
		}
		q.Or(decad.EndpointAt(s), decad.EndpointAt(t))
	}
	return q, nil
}

func near3(a, b r3.Vec) bool {
	return a.Sub(b).Len() <= junctionMatch
}

// roundJ1 blends the corner's J1 loop at CornerRootRound in one Fillet call. A corner whose J1 the model keeps sharp
// (dm.J1Rounded false) is returned unchanged: J1 is one closed edge (j1Loop returns nil), or the parameters lie outside
// the J1 round box (InnerRound <= J1MaxInnerRound, RadialClearance <= J1MaxRadialClearance). Outside it decad refuses
// the round at some grid points with one of four messages: the sphere chain's ball "touches the corner sphere ...,
// which is built only above radius ...", its ball "meets the corner sphere", its "window on face 7 leaves no margin",
// or its "flat member ... is too short at radius 0.5 to build".
func roundJ1(ctx context.Context, core *decad.Body, p Params, dm Dimensions) (*decad.Body, error) {
	if !dm.J1Rounded {
		return core, nil
	}
	sel, err := heldEdges(core, j1Loop(p, dm), "J1 loop")
	if err != nil {
		return nil, err
	}
	return filletBody(ctx, "corner J1 round", core, sel, CornerRootRound)
}

// neckLanding returns the coordinate, across the neck, at which the slab face |x| = w lands on the edge block's plan
// round: the round's centre line is at |x| = EdgeHalfLength - InnerRound, LayerInner + InnerRound from the axis.
func neckLanding(p Params, dm Dimensions) float64 {
	ri := p.InnerRound
	dx := dm.TongueHalfWidth - (EdgeHalfLength - ri)
	return -(LayerInner + ri) + math.Sqrt(ri*ri-dx*dx)
}

// onSphere returns the point (x, a, b) for a neck along y, or (x, b, a) for a neck along z, on the sphere of radius
// r, with b < 0.
func onSphere(x, a, r float64, alongY bool) r3.Vec {
	b := -math.Sqrt(r*r - x*x - a*a)
	if alongY {
		return r3.NewVec(x, a, b)
	}
	return r3.NewVec(x, b, a)
}

// j2Ends returns the edge piece's two J2 arcs, one per slab face x = +-w, where the face meets the Ru sphere. Each
// runs between the two plan rounds the slab face lands on.
func j2Ends(p Params, dm Dimensions) []edgeEnds {
	w := dm.TongueHalfWidth
	land := neckLanding(p, dm)
	var out []edgeEnds
	for _, x := range []float64{-w, w} {
		out = append(out, edgeEnds{onSphere(x, land, Ru, true), onSphere(x, land, Ru, false)})
	}
	return out
}

// lobeSetback returns how far the J2 round of radius r ends past the arm corner W along the line L' where the slab
// face x = w meets the plan round (y = neckLanding). The round is a torus about X: its contact with the slab face is
// the circle of radius sqrt((Ru - r)^2 - (w + r)^2) about X, and W is the point of L' on Rout. A positive value means
// the round ends on the arm side of W.
func lobeSetback(p Params, dm Dimensions, r float64) float64 {
	w := dm.TongueHalfWidth
	land := neckLanding(p, dm)
	contact := math.Sqrt((Ru-r)*(Ru-r) - (w+r)*(w+r) - land*land)
	corner := math.Sqrt(dm.Rout*dm.Rout - w*w - land*land)
	return corner - contact
}

// lobeRound returns the J2 radius: LobeRootRound, or LobeRootRoundWide when the round at LobeRootRound would end
// less than lobeTieMargin past W. At MAX the 0.5 round ends 0.0015 mm past W, closer than any held bound can separate,
// and decad refuses it; 0.55 ends 0.071 mm past W.
func lobeRound(p Params, dm Dimensions) (float64, error) {
	for _, r := range []float64{LobeRootRound, LobeRootRoundWide} {
		if lobeSetback(p, dm, r) >= lobeTieMargin {
			return r, nil
		}
	}
	return 0, fmt.Errorf("cubepuzzle: the J2 round ends within %g mm of the arm corner at %g and at %g mm",
		lobeTieMargin, LobeRootRound, LobeRootRoundWide)
}

// roundJ2 blends the edge's two J2 arcs at LobeRound in one Fillet call.
func roundJ2(ctx context.Context, core *decad.Body, p Params, dm Dimensions) (*decad.Body, error) {
	sel, err := heldEdges(core, j2Ends(p, dm), "J2 arc")
	if err != nil {
		return nil, err
	}
	return filletBody(ctx, "edge J2 round", core, sel, dm.LobeRound)
}

// j3Ends returns the six edges of the edge piece's J3 chains on Rout, three for each neck face y = -LayerInner and
// z = -LayerInner. A chain has two sphere-cylinder edges, where Rout meets the plan round from the slab face x = +-w to
// the round's tangent line x = +-(EdgeHalfLength - InnerRound), and between them the plane-sphere edge across the neck
// face.
func j3Ends(p Params, dm Dimensions) []edgeEnds {
	w := dm.TongueHalfWidth
	e := EdgeHalfLength - p.InnerRound
	land := neckLanding(p, dm)
	var out []edgeEnds
	for _, alongY := range []bool{true, false} {
		endL := onSphere(-w, land, dm.Rout, alongY)
		roundL := onSphere(-e, -LayerInner, dm.Rout, alongY)
		roundR := onSphere(e, -LayerInner, dm.Rout, alongY)
		endR := onSphere(w, land, dm.Rout, alongY)
		out = append(out, edgeEnds{endL, roundL}, edgeEnds{roundL, roundR}, edgeEnds{roundR, endR})
	}
	return out
}

// roundJ3 blends the edge's two J3 chains at ArmRootRound in one Fillet call. It runs after roundJ2: decad builds the
// chain's end on the slab face only where J2's round has carried the plan-round cylinder past that face.
func roundJ3(ctx context.Context, core *decad.Body, p Params, dm Dimensions) (*decad.Body, error) {
	sel, err := heldEdges(core, j3Ends(p, dm), "J3 chain")
	if err != nil {
		return nil, err
	}
	return filletBody(ctx, "edge J3 round", core, sel, ArmRootRound)
}
