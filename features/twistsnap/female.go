package twistsnap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch"
)

// buildFemale cuts the socket, slots and grooves and adds the bumps (steps 2 to 5).
func (b *builder) buildFemale(female *decad.Body) (*decad.Body, error) {
	bore, err := b.boreTool()
	if err != nil {
		return nil, fmt.Errorf("twistsnap: female bore: %w", err)
	}
	if female, err = b.cut(female, bore); err != nil {
		return nil, fmt.Errorf("twistsnap: female bore cut: %w", err)
	}
	for _, a := range []float64{0, 180} {
		slot, err := b.slotTool(a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female slot at %v: %w", a, err)
		}
		groove, err := b.grooveTool(a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female groove at %v: %w", a, err)
		}
		tool, err := b.union(groove, slot)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female slot and groove tool at %v: %w", a, err)
		}
		if female, err = b.cut(female, tool); err != nil {
			return nil, fmt.Errorf("twistsnap: female slot and groove cut at %v: %w", a, err)
		}
	}
	for _, a := range []float64{90, 270} {
		bump, err := b.bumpTool(a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female bump at %v: %w", a, err)
		}
		if female, err = b.union(female, bump); err != nil {
			return nil, fmt.Errorf("twistsnap: female bump join at %v: %w", a, err)
		}
	}
	return female, nil
}

// boreTool builds the solid of revolution that is the socket bore.
func (b *builder) boreTool() (*decad.Body, error) {
	sk, err := b.halfSketch()
	if err != nil {
		return nil, err
	}
	o := sk.Origin()
	p0 := sk.CreatePoint(0, -BoreDepth)
	p1 := sk.CreatePoint(BoreRadius-FloorRound, -BoreDepth)
	k := sk.CreatePoint(BoreRadius-FloorRound, -BoreDepth+FloorRound)
	p2 := sk.CreatePoint(BoreRadius, -BoreDepth+FloorRound)
	p3 := sk.CreatePoint(BoreRadius, -MouthChamfer)
	p4 := sk.CreatePoint(BoreRadius+MouthChamfer, 0)
	p5 := sk.CreatePoint(BoreRadius+MouthChamfer, 1)
	p6 := sk.CreatePoint(0, 1)
	l01 := sk.CreateLine(p0, p1)
	l23 := sk.CreateLine(p2, p3)
	l34 := sk.CreateLine(p3, p4)
	l45 := sk.CreateLine(p4, p5)
	l56 := sk.CreateLine(p5, p6)
	l60 := sk.CreateLine(p6, p0)
	arc := sk.CreateArc(k, p1, p2)
	sk.AddConstraint(
		sketch.NewVerticalPoints(o, p0),
		sketch.NewVerticalDistance(p0, o, BoreDepth),
		sketch.NewHorizontal(l01),
		sketch.NewRadius(arc, FloorRound),
		sketch.NewTangent(l01, arc),
		sketch.NewTangent(l23, arc),
		sketch.NewVertical(l23),
		sketch.NewHorizontalDistance(o, p2, BoreRadius),
		sketch.NewVerticalDistance(p3, o, MouthChamfer),
		sketch.NewHorizontalDistance(p3, p4, MouthChamfer),
		sketch.NewHorizontalPoints(o, p4),
		sketch.NewVertical(l45),
		sketch.NewHorizontal(l56),
		sketch.NewVertical(l60),
		sketch.NewVerticalDistance(o, p6, 1),
	)
	_ = l34
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	return b.revolve(sk, pr)
}

// slotTool builds the entry slot prism at slot frame angle a.
func (b *builder) slotTool(a float64) (*decad.Body, error) {
	sk, err := b.planeSketch(b.atN(-SlotDepth), b.radial(a), b.tangential(a))
	if err != nil {
		return nil, err
	}
	rl := relief()
	w, o, r := SlotHalfWidth, SlotReach, SlotRound
	org := sk.Origin()
	im := sk.CreatePoint(rl.iE, rl.iT)
	wm := sk.CreatePoint(rl.wallE, -w)
	p1 := sk.CreatePoint(o-r, -w)
	p2 := sk.CreatePoint(o, -w+r)
	p3 := sk.CreatePoint(o, w-r)
	p4 := sk.CreatePoint(o-r, w)
	wp := sk.CreatePoint(rl.wallE, w)
	ip := sk.CreatePoint(rl.iE, -rl.iT)
	k1 := sk.CreatePoint(o-r, -w+r)
	k2 := sk.CreatePoint(o-r, w-r)
	imWm := sk.CreateLine(im, wm)
	wmP1 := sk.CreateLine(wm, p1)
	p2p3 := sk.CreateLine(p2, p3)
	p4Wp := sk.CreateLine(p4, wp)
	wpIp := sk.CreateLine(wp, ip)
	ipIm := sk.CreateLine(ip, im)
	arc1 := sk.CreateArc(k1, p1, p2)
	arc2 := sk.CreateArc(k2, p3, p4)
	_, _, _ = imWm, wpIp, ipIm
	sk.AddConstraint(
		sketch.NewHorizontal(wmP1),
		sketch.NewHorizontal(p4Wp),
		sketch.NewVerticalDistance(wm, org, w),
		sketch.NewVerticalDistance(org, wp, w),
		sketch.NewHorizontalDistance(org, wm, rl.wallE),
		sketch.NewHorizontalDistance(org, wp, rl.wallE),
		sketch.NewDistance(wm, im, rl.length),
		sketch.NewDistance(org, im, rl.radiusI),
		sketch.NewDistance(wp, ip, rl.length),
		sketch.NewDistance(org, ip, rl.radiusI),
		sketch.NewVertical(p2p3),
		sketch.NewHorizontalDistance(org, p2, o),
		sketch.NewRadius(arc1, r),
		sketch.NewTangent(wmP1, arc1),
		sketch.NewTangent(p2p3, arc1),
		sketch.NewRadius(arc2, r),
		sketch.NewTangent(p2p3, arc2),
		sketch.NewTangent(p4Wp, arc2),
	)
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	return b.extrude(sk, pr, SlotDepth+1)
}

// grooveTool builds the turning groove (plan prism intersected with the chamber) at slot angle a.
func (b *builder) grooveTool(a float64) (*decad.Body, error) {
	plan, err := b.groovePlan(a)
	if err != nil {
		return nil, fmt.Errorf("plan prism: %w", err)
	}
	sk, pr, err := b.halfSection(-16, 19, LedgeCone-19, LedgeCone+6, -6)
	if err != nil {
		return nil, fmt.Errorf("chamber: %w", err)
	}
	chamber, err := b.revolve(sk, pr)
	if err != nil {
		return nil, fmt.Errorf("chamber: %w", err)
	}
	groove, err := b.intersect(plan, chamber)
	if err != nil {
		return nil, fmt.Errorf("groove intersect: %w", err)
	}
	return groove, nil
}

func (b *builder) groovePlan(a float64) (*decad.Body, error) {
	sk, err := b.planeSketch(b.atN(GrooveFloor), b.radial(a), b.tangential(a))
	if err != nil {
		return nil, err
	}
	rl := relief()
	w, rr, r := SlotHalfWidth, GrooveRadius, SlotRound
	rc := rr - r
	gx := math.Sqrt(rc*rc - (w-r)*(w-r))
	org := sk.Origin()
	pI := sk.CreatePoint(rl.iE, rl.iT)
	pW := sk.CreatePoint(rl.wallE, -w)
	g1 := sk.CreatePoint(gx, -w)
	k1 := sk.CreatePoint(gx, -(w - r))
	g2 := sk.CreatePoint(gx*rr/rc, -(w-r)*rr/rc)
	g3 := sk.CreatePoint(-(w-r)*rr/rc, gx*rr/rc)
	k2 := sk.CreatePoint(-(w - r), gx)
	g4 := sk.CreatePoint(-w, gx)
	wEnd := sk.CreatePoint(-w, rl.wallE)
	iEnd := sk.CreatePoint(rl.iT, rl.iE)
	lIW := sk.CreateLine(pI, pW)
	lWG1 := sk.CreateLine(pW, g1)
	lG4W := sk.CreateLine(g4, wEnd)
	lWI := sk.CreateLine(wEnd, iEnd)
	lII := sk.CreateLine(iEnd, pI)
	arc1 := sk.CreateArc(k1, g1, g2)
	outer := sk.CreateArc(org, g2, g3)
	arc2 := sk.CreateArc(k2, g3, g4)
	_, _, _ = lIW, lWI, lII
	sk.AddConstraint(
		sketch.NewHorizontal(lWG1),
		sketch.NewVerticalDistance(pW, org, w),
		sketch.NewHorizontalDistance(org, pW, rl.wallE),
		sketch.NewDistance(pW, pI, rl.length),
		sketch.NewDistance(org, pI, rl.radiusI),
		sketch.NewRadius(outer, rr),
		sketch.NewRadius(arc1, r),
		sketch.NewTangent(lWG1, arc1),
		sketch.NewTangentCircles(outer, arc1, true),
		sketch.NewRadius(arc2, r),
		sketch.NewTangent(lG4W, arc2),
		sketch.NewTangentCircles(outer, arc2, true),
		sketch.NewVertical(lG4W),
		sketch.NewHorizontalDistance(g4, org, w),
		sketch.NewVerticalDistance(org, wEnd, rl.wallE),
		sketch.NewDistance(wEnd, iEnd, rl.length),
		sketch.NewDistance(org, iEnd, rl.radiusI),
	)
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	return b.extrude(sk, pr, -5-GrooveFloor)
}

// bumpTool builds the click bump at lock frame angle a.
func (b *builder) bumpTool(a float64) (*decad.Body, error) {
	sk, pr, err := b.triangleSketch(a, BumpInner, b.p.BumpOutline(), GrooveFloor-Play)
	if err != nil {
		return nil, err
	}
	return b.extrude(sk, pr, BumpOuter-BumpInner)
}
