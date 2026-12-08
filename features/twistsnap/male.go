package twistsnap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// buildMale adds the plug and lugs and cuts the hollows (steps 6 to 8).
func (b *builder) buildMale(male *decad.Body) (*decad.Body, error) {
	male, err := b.addPlug(male)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: male plug: %w", err)
	}
	for _, a := range []float64{90, 270} {
		lug, err := b.lugTool(a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: male lug at %v: %w", a, err)
		}
		if male, err = b.union(male, lug); err != nil {
			return nil, fmt.Errorf("twistsnap: male lug join at %v: %w", a, err)
		}
	}
	for _, a := range []float64{90, 270} {
		hollow, err := b.hollowTool(a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: male hollow at %v: %w", a, err)
		}
		if male, err = b.cut(male, hollow); err != nil {
			return nil, fmt.Errorf("twistsnap: male hollow cut at %v: %w", a, err)
		}
	}
	return male, nil
}

// addPlug joins the chamfered plug to the host and rounds its root.
func (b *builder) addPlug(male *decad.Body) (*decad.Body, error) {
	sk, err := b.planeSketch(b.atN(PlugEnd), b.f.U(), b.f.V())
	if err != nil {
		return nil, err
	}
	circle := sk.CreateCircle(sk.Origin(), PlugRadius)
	sk.AddConstraint(sketch.NewRadius(circle, PlugRadius))
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	plug, err := b.extrude(sk, pr, 1-PlugEnd)
	if err != nil {
		return nil, err
	}
	plug, err = decad.Chamfer(plug, decad.Edges(decad.OuterLoopOf(decad.CapStart(plug))),
		units.Millimeters(EdgeChamfer)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("plug tip chamfer: %w", err)
	}
	male, err = b.union(male, plug)
	if err != nil {
		return nil, err
	}
	var start r3.Vec
	found := false
	for _, e := range male.Edges() {
		s := e.Start().Position().Value
		l := b.f.ToLocal(s)
		if math.Abs(l.Z) <= 1e-6 && math.Abs(math.Hypot(l.X, l.Y)-PlugRadius) <= 1e-3 {
			start, found = s, true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("plug root edge not found")
	}
	male, err = decad.Fillet(male, decad.Edges(decad.Circular(), decad.EndpointAt(start)).Exactly(1),
		units.Millimeters(PlugRootRadius)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("plug root round: %w", err)
	}
	return male, nil
}

// lugTool builds the lug at lock frame angle a: plan prism with chamfered bottom edges, cut by the lug cone.
func (b *builder) lugTool(a float64) (*decad.Body, error) {
	plan, err := b.lugPlan(a)
	if err != nil {
		return nil, fmt.Errorf("plan prism: %w", err)
	}
	sk, pr, err := b.halfSection(PlugEnd-1, 17.5, LugCone-17.5, 10, LugCone-10)
	if err != nil {
		return nil, fmt.Errorf("cone: %w", err)
	}
	cone, err := b.revolve(sk, pr)
	if err != nil {
		return nil, fmt.Errorf("cone: %w", err)
	}
	lug, err := b.intersect(plan, cone)
	if err != nil {
		return nil, fmt.Errorf("lug intersect: %w", err)
	}
	return lug, nil
}

func (b *builder) lugPlan(a float64) (*decad.Body, error) {
	sk, err := b.planeSketch(b.atN(PlugEnd), b.radial(a), b.tangential(a))
	if err != nil {
		return nil, err
	}
	h, rr := LugHalfWidth, LugRootRadius
	oe := math.Sqrt(LugRadius*LugRadius - h*h)
	ra := RootAlong
	org := sk.Origin()
	am := sk.CreatePoint(6, -7)
	qm := sk.CreatePoint(ra-4, -7)
	sm := sk.CreatePoint(ra, -h)
	om := sk.CreatePoint(oe, -h)
	op := sk.CreatePoint(oe, h)
	sp := sk.CreatePoint(ra, h)
	qp := sk.CreatePoint(ra-4, 7)
	ap := sk.CreatePoint(6, 7)
	cm := sk.CreatePoint(ra, -(h + rr))
	cp := sk.CreatePoint(ra, h+rr)
	lAmQm := sk.CreateLine(am, qm)
	lSmOm := sk.CreateLine(sm, om)
	lOpSp := sk.CreateLine(op, sp)
	lQpAp := sk.CreateLine(qp, ap)
	lApAm := sk.CreateLine(ap, am)
	arcM := sk.CreateArc(cm, sm, qm)
	arcP := sk.CreateArc(cp, qp, sp)
	outer := sk.CreateArc(org, om, op)
	sk.AddConstraint(
		sketch.NewRadius(outer, LugRadius),
		sketch.NewHorizontal(lSmOm),
		sketch.NewHorizontal(lOpSp),
		sketch.NewVerticalDistance(om, org, h),
		sketch.NewVerticalDistance(org, op, h),
		sketch.NewRadius(arcM, rr),
		sketch.NewTangent(lSmOm, arcM),
		sketch.NewDistance(org, cm, RootCentre),
		sketch.NewRadius(arcP, rr),
		sketch.NewTangent(lOpSp, arcP),
		sketch.NewDistance(org, cp, RootCentre),
		sketch.NewVerticalDistance(qm, org, 7),
		sketch.NewVerticalDistance(org, qp, 7),
		sketch.NewHorizontal(lAmQm),
		sketch.NewHorizontal(lQpAp),
		sketch.NewVertical(lApAm),
		sketch.NewHorizontalDistance(org, am, 6),
	)
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	plan, err := b.extrude(sk, pr, 9)
	if err != nil {
		return nil, err
	}
	var query *decad.EdgeQuery
	for _, e := range plan.Edges() {
		s := b.f.ToLocal(e.Start().Position().Value)
		t := b.f.ToLocal(e.End().Position().Value)
		if math.Abs(s.Z-PlugEnd) > 1e-6 || math.Abs(t.Z-PlugEnd) > 1e-6 {
			continue
		}
		if math.Hypot(s.X, s.Y) <= 11.9 && math.Hypot(t.X, t.Y) <= 11.9 {
			continue
		}
		preds := []decad.EdgePredicate{
			decad.EndpointAt(e.Start().Position().Value),
			decad.EndpointAt(e.End().Position().Value),
		}
		if query == nil {
			query = decad.Edges(preds...)
		} else {
			query = query.Or(preds...)
		}
	}
	if query == nil {
		return nil, fmt.Errorf("no lug bottom edges to chamfer")
	}
	plan, err = decad.Chamfer(plan, query.Exactly(5), units.Millimeters(EdgeChamfer)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("lug bottom chamfer: %w", err)
	}
	return plan, nil
}

// hollowTool builds the click hollow at lock frame angle a.
func (b *builder) hollowTool(a float64) (*decad.Body, error) {
	sk, pr, err := b.triangleSketch(a, HollowInner, b.p.HollowOutline(), GrooveFloor)
	if err != nil {
		return nil, err
	}
	return b.extrude(sk, pr, HollowOuter-HollowInner)
}
