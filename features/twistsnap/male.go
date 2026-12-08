package twistsnap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// buildMale adds the plug and the lugs to the host and cuts the hollows (steps 6 to 8).
func (b *builder) buildMale(host *decad.Body) (*decad.Body, error) {
	host, err := b.joinPlug(host)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: male plug: %w", err)
	}
	for _, a := range []float64{90, 270} {
		host, err = b.joinLug(host, a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: male lug at %v degrees: %w", a, err)
		}
	}
	for _, a := range []float64{90, 270} {
		host, err = b.cutHollow(host, a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: male hollow at %v degrees: %w", a, err)
		}
	}
	return host, nil
}

// joinPlug joins the plug cylinder to the host and rounds its root (step 6).
func (b *builder) joinPlug(host *decad.Body) (*decad.Body, error) {
	sk, err := b.planeSketch(b.along(PlugEnd), b.f.U(), b.f.V())
	if err != nil {
		return nil, err
	}
	circle := sk.CreateCircle(sk.Origin(), PlugRadius)
	sk.AddConstraint(sketch.NewRadius(circle, PlugRadius))
	plug, err := b.extrude(sk, 1-PlugEnd)
	if err != nil {
		return nil, err
	}
	plug, err = decad.Chamfer(plug, decad.Edges(decad.OuterLoopOf(decad.CapStart(plug))),
		units.Millimeters(EdgeChamfer)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("plug tip chamfer: %w", err)
	}
	host, err = b.union(host, plug)
	if err != nil {
		return nil, err
	}
	var start r3.Vec
	found := false
	for _, edge := range host.Edges() {
		pos := edge.Start().Position().Value
		local := b.f.ToLocal(pos)
		if math.Abs(local.Z) <= 1e-6 && math.Abs(math.Hypot(local.X, local.Y)-PlugRadius) <= 1e-3 {
			start, found = pos, true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("no edge at the plug root (N = 0, r = %v)", PlugRadius)
	}
	host, err = decad.Fillet(host, decad.Edges(decad.Circular(), decad.EndpointAt(start)).Exactly(1),
		units.Millimeters(PlugRootRadius)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("plug root round: %w", err)
	}
	return host, nil
}

// lugPlan builds the lug's plan prism at angle a and chamfers its five outer bottom edges.
func (b *builder) lugPlan(a float64) (*decad.Body, error) {
	e, t := b.angleDirs(a)
	sk, err := b.planeSketch(b.along(PlugEnd), e, t)
	if err != nil {
		return nil, err
	}
	const h, rad, rr = LugHalfWidth, LugRadius, LugRootRadius
	oe := math.Sqrt(rad*rad - h*h)
	qd := math.Sqrt(rr*rr - (h+rr-5.25)*(h+rr-5.25))
	ra := RootAlong
	am := sk.CreatePoint(6, -5.25)
	qm := sk.CreatePoint(ra-qd, -5.25)
	sm := sk.CreatePoint(ra, -h)
	om := sk.CreatePoint(oe, -h)
	op := sk.CreatePoint(oe, h)
	sp := sk.CreatePoint(ra, h)
	qp := sk.CreatePoint(ra-qd, 5.25)
	ap := sk.CreatePoint(6, 5.25)
	cm := sk.CreatePoint(ra, -(h + rr))
	cp := sk.CreatePoint(ra, h+rr)
	amQm := sk.CreateLine(am, qm)
	smOm := sk.CreateLine(sm, om)
	opSp := sk.CreateLine(op, sp)
	qpAp := sk.CreateLine(qp, ap)
	apAm := sk.CreateLine(ap, am)
	arcM := sk.CreateArc(cm, sm, qm)
	arcP := sk.CreateArc(cp, qp, sp)
	o := sk.Origin()
	outer := sk.CreateArc(o, om, op)
	sk.AddConstraint(
		sketch.NewRadius(outer, rad),
		sketch.NewHorizontal(smOm),
		sketch.NewHorizontal(opSp),
		sketch.NewVerticalDistance(om, o, h),
		sketch.NewVerticalDistance(o, op, h),
		sketch.NewRadius(arcM, rr),
		sketch.NewTangent(smOm, arcM),
		sketch.NewDistance(o, cm, RootCentre),
		sketch.NewRadius(arcP, rr),
		sketch.NewTangent(opSp, arcP),
		sketch.NewDistance(o, cp, RootCentre),
		sketch.NewVerticalDistance(qm, o, 5.25),
		sketch.NewVerticalDistance(o, qp, 5.25),
		sketch.NewHorizontal(amQm),
		sketch.NewHorizontal(qpAp),
		sketch.NewVertical(apAm),
		sketch.NewHorizontalDistance(o, am, 6),
	)
	plan, err := b.extrude(sk, 9)
	if err != nil {
		return nil, err
	}
	var query *decad.EdgeQuery
	count := 0
	for _, edge := range plan.Edges() {
		s := edge.Start().Position().Value
		en := edge.End().Position().Value
		ls, le := b.f.ToLocal(s), b.f.ToLocal(en)
		if math.Abs(ls.Z-PlugEnd) > 1e-6 || math.Abs(le.Z-PlugEnd) > 1e-6 {
			continue
		}
		if math.Hypot(ls.X, ls.Y) <= PlugRadius && math.Hypot(le.X, le.Y) <= PlugRadius {
			continue
		}
		if query == nil {
			query = decad.Edges(decad.EndpointAt(s), decad.EndpointAt(en))
		} else {
			query = query.Or(decad.EndpointAt(s), decad.EndpointAt(en))
		}
		count++
	}
	if count != 5 {
		return nil, fmt.Errorf("found %d outer bottom edges to chamfer, want 5", count)
	}
	plan, err = decad.Chamfer(plan, query.Exactly(5), units.Millimeters(EdgeChamfer)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("lug bottom chamfer: %w", err)
	}
	return plan, nil
}

// joinLug builds the lug at angle a and joins it to the host (step 7).
func (b *builder) joinLug(host *decad.Body, a float64) (*decad.Body, error) {
	plan, err := b.lugPlan(a)
	if err != nil {
		return nil, fmt.Errorf("plan prism: %w", err)
	}
	cone, err := b.coneSection(-PlugEnd+1, 17.5, 17.5-LugCone, 10, 10-LugCone)
	if err != nil {
		return nil, fmt.Errorf("cone: %w", err)
	}
	lug, err := b.intersect(plan, cone)
	if err != nil {
		return nil, err
	}
	return b.union(host, lug)
}

// cutHollow builds the hollow at the lock frame a and cuts it from the host (step 8).
func (b *builder) cutHollow(host *decad.Body, a float64) (*decad.Body, error) {
	e, t := b.angleDirs(a)
	sk, err := b.planeSketch(b.f.Origin().Add(e.Scale(HollowInner)), t, b.f.N())
	if err != nil {
		return nil, err
	}
	out := b.p.HollowOutline()
	h1 := sk.CreatePoint(out[0][0], out[0][1])
	h2 := sk.CreatePoint(out[1][0], out[1][1])
	h3 := sk.CreatePoint(out[2][0], out[2][1])
	l12 := sk.CreateLine(h1, h2)
	l23 := sk.CreateLine(h2, h3)
	l13 := sk.CreateLine(h1, h3)
	o := sk.Origin()
	sk.AddConstraint(
		sketch.NewHorizontal(l12),
		sketch.NewVerticalDistance(h1, o, -GrooveFloor),
		sketch.NewHorizontalDistance(o, h3, out[2][0]),
		sketch.NewVerticalDistance(h3, o, -out[2][1]),
		sketch.NewAngle(l12, l13, 45),
	)
	flankAngle(sk, l12, l23, b.p.EndFlank)
	hollow, err := b.extrude(sk, HollowOuter-HollowInner)
	if err != nil {
		return nil, err
	}
	if err := checkPoint(h2, out[1]); err != nil {
		return nil, fmt.Errorf("hollow corner: %w", err)
	}
	return b.cut(host, hollow)
}
