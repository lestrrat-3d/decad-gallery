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
