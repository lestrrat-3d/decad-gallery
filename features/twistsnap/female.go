package twistsnap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// buildFemale cuts the socket, slots and grooves from the host and joins the two bumps (steps 2 to 5).
func (b *builder) buildFemale(host *decad.Body) (*decad.Body, error) {
	host, err := b.cutBore(host)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: female bore: %w", err)
	}
	for _, a := range []float64{0, 180} {
		host, err = b.cutSlotAndGroove(host, a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female slot and groove at %v degrees: %w", a, err)
		}
	}
	for _, a := range []float64{90, 270} {
		host, err = b.joinBump(host, a)
		if err != nil {
			return nil, fmt.Errorf("twistsnap: female bump at %v degrees: %w", a, err)
		}
	}
	return host, nil
}

// cutBore cuts the solid of revolution that forms the socket (step 2).
func (b *builder) cutBore(host *decad.Body) (*decad.Body, error) {
	sk, err := b.halfSection()
	if err != nil {
		return nil, err
	}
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
	sk.CreateLine(p3, p4)
	l45 := sk.CreateLine(p4, p5)
	l56 := sk.CreateLine(p5, p6)
	l60 := sk.CreateLine(p6, p0)
	arc := sk.CreateArc(k, p1, p2)
	o := sk.Origin()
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
	bore, err := b.revolve(sk)
	if err != nil {
		return nil, err
	}
	return b.cut(host, bore)
}

// slotTool builds the entry slot prism at angle a (step 3).
func (b *builder) slotTool(a float64) (*decad.Body, error) {
	e, t := b.exactAngleDirs(a)
	sk, err := b.planeSketch(b.along(-SlotDepth), e, t)
	if err != nil {
		return nil, err
	}
	const w, o, r, si = SlotHalfWidth, SlotReach, SlotRound, SlotInner
	im := sk.CreatePoint(si, -w)
	p1 := sk.CreatePoint(o-r, -w)
	p2 := sk.CreatePoint(o, -w+r)
	p3 := sk.CreatePoint(o, w-r)
	p4 := sk.CreatePoint(o-r, w)
	ip := sk.CreatePoint(si, w)
	k1 := sk.CreatePoint(o-r, -w+r)
	k2 := sk.CreatePoint(o-r, w-r)
	imP1 := sk.CreateLine(im, p1)
	p2P3 := sk.CreateLine(p2, p3)
	p4Ip := sk.CreateLine(p4, ip)
	ipIm := sk.CreateLine(ip, im)
	arc1 := sk.CreateArc(k1, p1, p2)
	arc2 := sk.CreateArc(k2, p3, p4)
	org := sk.Origin()
	sk.AddConstraint(
		sketch.NewHorizontal(imP1),
		sketch.NewHorizontal(p4Ip),
		sketch.NewVerticalDistance(im, org, w),
		sketch.NewVerticalDistance(org, ip, w),
		sketch.NewVertical(ipIm),
		sketch.NewHorizontalDistance(org, im, si),
		sketch.NewVertical(p2P3),
		sketch.NewHorizontalDistance(org, p2, o),
		sketch.NewRadius(arc1, r),
		sketch.NewTangent(imP1, arc1),
		sketch.NewTangent(p2P3, arc1),
		sketch.NewRadius(arc2, r),
		sketch.NewTangent(p2P3, arc2),
		sketch.NewTangent(p4Ip, arc2),
	)
	return b.extrude(sk, SlotDepth+1)
}

// grooveTool builds the groove at angle a: a plan prism intersected with a chamber of revolution (step 4).
func (b *builder) grooveTool(a float64) (*decad.Body, error) {
	e, t := b.exactAngleDirs(a)
	sk, err := b.planeSketch(b.along(GrooveFloor), e, t)
	if err != nil {
		return nil, err
	}
	const w, rad, r, si = SlotHalfWidth, GrooveRadius, SlotRound, SlotInner
	const rc = rad - r
	gx := math.Sqrt(rc*rc - (w-r)*(w-r))
	i := sk.CreatePoint(si, -w)
	g1 := sk.CreatePoint(gx, -w)
	k1 := sk.CreatePoint(gx, -(w - r))
	g2 := sk.CreatePoint(gx*rad/rc, -(w-r)*rad/rc)
	g3 := sk.CreatePoint(-(w-r)*rad/rc, gx*rad/rc)
	k2 := sk.CreatePoint(-(w - r), gx)
	g4 := sk.CreatePoint(-w, gx)
	ip := sk.CreatePoint(-w, si)
	iG1 := sk.CreateLine(i, g1)
	g4Ip := sk.CreateLine(g4, ip)
	sk.CreateLine(ip, i)
	org := sk.Origin()
	arc1 := sk.CreateArc(k1, g1, g2)
	outer := sk.CreateArc(org, g2, g3)
	arc2 := sk.CreateArc(k2, g3, g4)
	sk.AddConstraint(
		sketch.NewHorizontal(iG1),
		sketch.NewVerticalDistance(i, org, w),
		sketch.NewHorizontalDistance(org, i, si),
		sketch.NewRadius(outer, rad),
		sketch.NewRadius(arc1, r),
		sketch.NewTangent(iG1, arc1),
		sketch.NewTangentCircles(outer, arc1, true),
		sketch.NewRadius(arc2, r),
		sketch.NewTangent(g4Ip, arc2),
		sketch.NewTangentCircles(outer, arc2, true),
		sketch.NewVertical(g4Ip),
		sketch.NewHorizontalDistance(g4, org, w),
		sketch.NewVerticalDistance(org, ip, si),
	)
	plan, err := b.extrude(sk, -5-GrooveFloor)
	if err != nil {
		return nil, fmt.Errorf("plan prism: %w", err)
	}
	plan, err = decad.Fillet(plan, decad.Edges(decad.OuterLoopOf(decad.CapStart(plan))),
		units.Millimeters(SlotRound)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("floor round: %w", err)
	}
	cs, err := b.coneSection(16, 19, 19-LedgeCone, LedgeCone+6, 6)
	if err != nil {
		return nil, fmt.Errorf("chamber: %w", err)
	}
	return b.intersect(plan, cs)
}

// cutSlotAndGroove cuts the groove at angle a from the host, then the slot (steps 3 and 4).
func (b *builder) cutSlotAndGroove(host *decad.Body, a float64) (*decad.Body, error) {
	groove, err := b.grooveTool(a)
	if err != nil {
		return nil, fmt.Errorf("groove: %w", err)
	}
	host, err = b.cut(host, groove)
	if err != nil {
		return nil, fmt.Errorf("groove: %w", err)
	}
	slot, err := b.slotTool(a)
	if err != nil {
		return nil, fmt.Errorf("slot: %w", err)
	}
	host, err = b.cut(host, slot)
	if err != nil {
		return nil, fmt.Errorf("slot: %w", err)
	}
	return host, nil
}

// joinBump builds the bump at the lock frame a and joins it to the host (step 5).
func (b *builder) joinBump(host *decad.Body, a float64) (*decad.Body, error) {
	e, t := b.exactAngleDirs(a)
	sk, err := b.planeSketch(b.f.Origin().Add(e.Scale(BumpInner)), t, b.f.N())
	if err != nil {
		return nil, err
	}
	out := b.p.BumpOutline()
	b1 := sk.CreatePoint(out[0][0], out[0][1])
	b2 := sk.CreatePoint(out[1][0], out[1][1])
	b3 := sk.CreatePoint(out[2][0], out[2][1])
	l12 := sk.CreateLine(b1, b2)
	l23 := sk.CreateLine(b2, b3)
	l13 := sk.CreateLine(b1, b3)
	o := sk.Origin()
	sk.AddConstraint(
		sketch.NewHorizontal(l12),
		sketch.NewVerticalDistance(b1, o, 0.3-GrooveFloor),
		sketch.NewHorizontalDistance(o, b3, BumpOffset),
		sketch.NewVerticalDistance(b3, o, -(GrooveFloor+b.p.BumpHeight)),
		sketch.NewAngle(l12, l13, 45),
	)
	flankAngle(sk, l12, l23, b.p.EndFlank)
	bump, err := b.extrude(sk, BumpOuter-BumpInner)
	if err != nil {
		return nil, err
	}
	if err := checkPoint(b2, out[1]); err != nil {
		return nil, fmt.Errorf("bump corner: %w", err)
	}
	return b.union(host, bump)
}

// checkPoint requires a solved sketch point to match an expected (x, y) within 1e-6.
func checkPoint(p *sketch.Point, want [2]float64) error {
	if math.Abs(p.X()-want[0]) > 1e-6 || math.Abs(p.Y()-want[1]) > 1e-6 {
		return fmt.Errorf("solved point (%v, %v), want (%v, %v)", p.X(), p.Y(), want[0], want[1])
	}
	return nil
}
