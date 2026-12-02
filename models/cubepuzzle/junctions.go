package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// junctionMatch is how far a held edge endpoint may lie from its closed-form point and still name that edge. Held
// vertices of mesh Boolean results lie within the body's bound (under 0.03 mm in every case) of their exact point;
// the nearest other vertex at a junction end lies more than 0.3 mm away.
const junctionMatch = 0.05

// edgeEnds names one edge by its two closed-form endpoints, in either order.
type edgeEnds struct {
	a, b r3.Vec
}

// j1Layout is the corner's J1 junction in closed form. When the column's plan-round cylinders meet Rout, loop holds
// the six edges of the closed loop. Otherwise (InnerRound 6 with Rout 22.9, case MAX) the cylinders lie wholly
// outside Rout, loop is empty, and J1 is the one closed edge where Rout meets the corner sphere (centre, radius).
type j1Layout struct {
	loop           []edgeEnds
	centre         r3.Vec
	radius, sphere float64
}

// j1Junction returns the corner's J1 junction. c = CornerInner + InnerRound is the distance of the corner sphere's
// centre from each axis plane, and the corner sphere's radius is InnerRound.
func j1Junction(p Params, dm Dimensions) j1Layout {
	ri := p.InnerRound
	c := CornerInner + ri
	out := j1Layout{centre: r3.NewVec(-c, -c, -c), radius: ri, sphere: dm.Rout}
	// On the plane z = -c, the column's cylinder (x + c)^2 + (y + c)^2 = ri^2 meets Rout where u + v = s with
	// u = x + c, v = y + c, and uv = (s^2 - ri^2)/2. No real root: the cylinder lies outside Rout.
	s := (ri*ri + 3*c*c - dm.Rout*dm.Rout) / (2 * c)
	disc := 2*ri*ri - s*s
	if !(disc > 0) {
		return out
	}
	far, near := -c+(s+math.Sqrt(disc))/2, -c+(s-math.Sqrt(disc))/2
	// v(i, j) puts far on axis i, near on axis j and -c on the third axis.
	v := func(i, j int) r3.Vec {
		q := [3]float64{-c, -c, -c}
		q[i], q[j] = far, near
		return r3.NewVec(q[0], q[1], q[2])
	}
	out.loop = []edgeEnds{
		{v(0, 1), v(1, 0)}, // sphere-cylinder, plane z = -c
		{v(1, 0), v(1, 2)}, // sphere-sphere, pole on the y = -CornerInner flat
		{v(1, 2), v(2, 1)}, // sphere-cylinder, plane x = -c
		{v(2, 1), v(2, 0)}, // sphere-sphere, pole on the z = -CornerInner flat
		{v(2, 0), v(0, 2)}, // sphere-cylinder, plane y = -c
		{v(0, 2), v(0, 1)}, // sphere-sphere, pole on the x = -CornerInner flat
	}
	return out
}

// selector selects the J1 edges of b by their held endpoints.
func (j j1Layout) selector(b *decad.Body) (*decad.EdgeQuery, error) {
	if len(j.loop) > 0 {
		return heldEdges(b, j.loop, "J1 loop")
	}
	var found []*decad.Edge
	for _, e := range b.Edges() {
		s := e.Start().Position().Value
		if s != e.End().Position().Value {
			continue
		}
		if math.Abs(s.Len()-j.sphere) <= junctionMatch && math.Abs(s.Sub(j.centre).Len()-j.radius) <= junctionMatch {
			found = append(found, e)
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("cubepuzzle: J1 closed edge on Rout and the corner sphere: want 1 edge, found %d",
			len(found))
	}
	return decad.Edges(decad.EndpointAt(found[0].Start().Position().Value)), nil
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

// roundJ1 blends the corner's J1 junction at CornerRootRound in one Fillet call.
func roundJ1(ctx context.Context, core *decad.Body, p Params, dm Dimensions) (*decad.Body, error) {
	sel, err := j1Junction(p, dm).selector(core)
	if err != nil {
		return nil, err
	}
	return filletBody(ctx, "corner J1 round", core, sel, CornerRootRound)
}
