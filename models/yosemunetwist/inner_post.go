package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

type innerPostFit struct {
	hip, post, key *decad.Body
}

func (b *builder) fitInnerPost(
	hip *decad.Body, underside r3.Frame, p hipParams, roof outerPostParams, center, gap float64,
) (innerPostFit, error) {
	var result innerPostFit
	if hip == nil {
		return result, fmt.Errorf("fit interior post: hip is nil")
	}
	for _, value := range []float64{p.depth, p.backingDrop, p.outboard, p.inboard, center, gap} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return result, fmt.Errorf("fit interior post: dimensions, center, and gap must be finite")
		}
	}
	if p.depth < 80 || p.backingDrop <= 0 || p.outboard <= 0 || p.inboard <= 0 || gap <= 0 {
		return result, fmt.Errorf("fit interior post: hip depth must reach 80 mm and dimensions and gap must be positive")
	}
	if math.Abs(underside.N().X) < 1e-9 || math.Abs(underside.V().Z) < 1e-9 {
		return result, fmt.Errorf("fit interior post: underside frame cannot define the hip axis and plane")
	}
	root3 := math.Sqrt(10)
	f := 45 - 3*p.backingDrop
	side := 45 + gap
	bottom := -gap
	sideTop := p.depth - p.backingDrop + (root3-1)*gap/3
	crown := f + (root3-3)*gap
	crownTop := p.depth + gap
	if f <= 0 || crown <= 0 || crown >= side || sideTop >= crownTop {
		return result, fmt.Errorf("fit interior post: backed crown is invalid for depth %.3f and backing drop %.3f", p.depth, p.backingDrop)
	}
	lowKeyPoint := underside.Origin().Add(underside.V().Scale(42.5 - gap))
	tStop := (center + 52.5 - lowKeyPoint.X - 21/math.Sqrt2) / underside.N().X
	keyStation := tStop + gap + 4.5
	keyStart := keyStation - 4.5 - gap
	keyEnd := keyStation + 4.5 + gap
	if 42.5-gap < 20 || 57.5+gap > 80 || 57.5+gap > p.depth {
		return result, fmt.Errorf("fit interior post: expanded key passage %.3f..%.3f exceeds retained tongue height 20..%.3f", 42.5-gap, 57.5+gap, math.Min(80, p.depth))
	}
	if !finite(tStop) || keyStart < -p.outboard || keyEnd > p.inboard {
		return result, fmt.Errorf("fit interior post: key passage %.3f..%.3f exceeds retained hip tongue %.3f..%.3f", keyStart, keyEnd, -p.outboard, p.inboard)
	}

	baseCorner := r3.Vec{X: center - 52.5, Y: center - 52.5}
	baseZ, err := sectionPlaneZ(underside, baseCorner)
	if err != nil {
		return result, fmt.Errorf("fit interior post: evaluate underside at near post corner: %w", err)
	}
	topBase, err := sectionPlaneZ(underside, r3.Vec{X: center, Y: center})
	if err != nil {
		return result, fmt.Errorf("fit interior post: evaluate underside at post center: %w", err)
	}
	topZ := topBase + p.depth/underside.V().Z + 180
	postBottom := baseZ - 80
	post, err := b.box(center-52.5, center-52.5, postBottom, 105, 105, topZ-postBottom)
	if err != nil {
		return result, fmt.Errorf("fit interior post: build 105 mm stock: %w", err)
	}

	sectionFrame, err := r3.NewFrame(underside.Origin().Sub(underside.N().Scale(p.outboard+1)), underside.U(), underside.V())
	if err != nil {
		return result, fmt.Errorf("fit interior post: place receiver frame: %w", err)
	}
	receiverSketch, err := yosemune.SectionSketch(sectionFrame)
	if err != nil {
		return result, fmt.Errorf("fit interior post: create receiver sketch: %w", err)
	}
	pts := []*sketch.Point{
		receiverSketch.CreatePoint(-side, bottom), receiverSketch.CreatePoint(side, bottom),
		receiverSketch.CreatePoint(side, sideTop), receiverSketch.CreatePoint(crown, crownTop),
		receiverSketch.CreatePoint(-crown, crownTop), receiverSketch.CreatePoint(-side, sideTop),
	}
	lines := make([]*sketch.Line, len(pts))
	for i := range pts {
		lines[i] = receiverSketch.CreateLine(pts[i], pts[(i+1)%len(pts)])
	}
	receiverSketch.AddConstraint(
		sketch.NewHorizontalDistance(receiverSketch.Origin(), pts[0], -side),
		sketch.NewVerticalDistance(receiverSketch.Origin(), pts[0], bottom),
		sketch.NewHorizontal(lines[0]), sketch.NewVertical(lines[1]),
		sketch.NewHorizontal(lines[3]), sketch.NewVertical(lines[5]),
		sketch.NewHorizontalDistance(pts[0], pts[1], 2*side),
		sketch.NewVerticalDistance(pts[1], pts[2], sideTop-bottom),
		sketch.NewVerticalDistance(pts[0], pts[5], sideTop-bottom),
		sketch.NewHorizontalDistance(pts[4], pts[3], 2*crown),
		sketch.NewHorizontalDistance(pts[2], pts[3], crown-side),
		sketch.NewVerticalDistance(pts[2], pts[3], crownTop-sideTop),
	)
	length := p.outboard + p.inboard + 2
	receiver, err := yosemune.ExtrudeSection(b.ctx, b.doc, receiverSketch, length)
	if err != nil {
		return result, fmt.Errorf("fit interior post: extrude broad receiver: %w", err)
	}
	b.sketches = append(b.sketches, receiverSketch)

	pad := p.depth + p.outboard + p.inboard + 200
	quadrant, err := b.box(center-52.5+15+gap, center-52.5+15+gap, -pad, 2*pad, 2*pad, 4*pad)
	if err != nil {
		return result, fmt.Errorf("fit interior post: build far-quadrant cutter: %w", err)
	}
	receiver, err = decad.Cut(receiver, quadrant).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("fit interior post: remove far-quadrant receiver: %w", err)
	}
	receiver, err = b.relieveInnerHipCheeks(receiver, roof, gap, true)
	if err != nil {
		return result, fmt.Errorf("fit interior post: match the receiver to the relieved hip: %w", err)
	}
	post, err = decad.Cut(post, receiver).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("fit interior post: cut broad post receiver: %w", err)
	}

	passageFrame, err := r3.NewFrame(underside.Origin().Sub(underside.N().Scale(p.outboard+1)), underside.U(), underside.V())
	if err != nil {
		return result, fmt.Errorf("fit interior post: place tongue passage frame: %w", err)
	}
	passage, err := b.prism(passageFrame, -15-gap, 20-gap, 30+2*gap, 60+2*gap, length)
	if err != nil {
		return result, fmt.Errorf("fit interior post: build tongue passage: %w", err)
	}
	post, err = decad.Cut(post, passage).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("fit interior post: cut tongue passage: %w", err)
	}
	if len(post.Lumps()) != 1 {
		return result, fmt.Errorf("fit interior post: passage leaves %d post lumps, want one", len(post.Lumps()))
	}

	keyCenter := underside.Origin().Add(underside.N().Scale(keyStation)).Add(underside.V().Scale(50))
	keyFrameOrigin := keyCenter.Add(underside.U().Scale(50))
	keyFrame, err := r3.NewFrame(keyFrameOrigin, underside.N(), underside.V())
	if err != nil {
		return result, fmt.Errorf("fit interior post: place key frame: %w", err)
	}
	key, err := b.prism(keyFrame, -4.5, -7.5, 9, 15, 80)
	if err != nil {
		return result, fmt.Errorf("fit interior post: build 9 by 15 key: %w", err)
	}
	keyPassageOrigin := keyCenter.Add(underside.U().Scale(15 + gap + 1))
	keyPassageFrame, err := r3.NewFrame(keyPassageOrigin, underside.N(), underside.V())
	if err != nil {
		return result, fmt.Errorf("fit interior post: place key passage frame: %w", err)
	}
	keyPassage, err := b.prism(keyPassageFrame, -4.5-gap, -7.5-gap, 9+2*gap, 15+2*gap, 2*(15+gap+1))
	if err != nil {
		return result, fmt.Errorf("fit interior post: build key passage: %w", err)
	}
	shapedHip, err := decad.Cut(hip, keyPassage).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("fit interior post: cut key passage in hip: %w", err)
	}
	postSeat, err := b.postKeySeats(underside, center, postBottom, topZ, tStop, gap)
	if err != nil {
		return result, fmt.Errorf("fit interior post: build key seats: %w", err)
	}
	post, err = decad.Cut(post, postSeat).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("fit interior post: cut key seats: %w", err)
	}
	if len(post.Lumps()) != 1 {
		return result, fmt.Errorf("fit interior post: key seats leave %d post lumps, want one", len(post.Lumps()))
	}
	result = innerPostFit{hip: shapedHip, post: post, key: key}
	return result, nil
}

func (b *builder) postKeySeats(frame r3.Frame, center, postBottom, postTop, tStop, gap float64) (*decad.Body, error) {
	u, v, n := frame.U(), frame.V(), frame.N()
	origin := frame.Origin()
	centerPoint := r3.Vec{X: center, Y: center, Z: (postBottom + postTop) / 2}
	uCenter := (centerPoint.X-origin.X)*u.X + (centerPoint.Y-origin.Y)*u.Y + (centerPoint.Z-origin.Z)*u.Z
	uHalf := 52.5*math.Abs(u.X) + 52.5*math.Abs(u.Y) + (postTop-postBottom)/2*math.Abs(u.Z)
	nFar, err := maxFrameNInVBand(origin, n, v, center-52.5, center+52.5, center-52.5, center+52.5, postBottom, postTop, 42.5-gap, 57.5+gap)
	if err != nil {
		return nil, fmt.Errorf("find far post face: %w", err)
	}
	length := nFar - tStop + 1
	if !(length > 0) || !finite(length) {
		return nil, fmt.Errorf("key seat stop %.3f is beyond far post face %.3f", tStop, nFar)
	}
	seatOrigin := origin.Add(n.Scale(tStop)).Add(v.Scale(50)).Add(u.Scale(uCenter + uHalf + 1))
	seatFrame, err := r3.NewFrame(seatOrigin, n, v)
	if err != nil {
		return nil, fmt.Errorf("place key seat section: %w", err)
	}
	return b.prism(seatFrame, 0, -7.5-gap, length, 15+2*gap, 2*(uHalf+1))
}

func maxFrameNInVBand(origin, n, v r3.Vec, x0, x1, y0, y1, z0, z1, vMin, vMax float64) (float64, error) {
	points := []r3.Vec{
		{X: x0, Y: y0, Z: z0}, {X: x1, Y: y0, Z: z0},
		{X: x0, Y: y1, Z: z0}, {X: x1, Y: y1, Z: z0},
		{X: x0, Y: y0, Z: z1}, {X: x1, Y: y0, Z: z1},
		{X: x0, Y: y1, Z: z1}, {X: x1, Y: y1, Z: z1},
	}
	edges := [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {4, 5}, {4, 6}, {5, 7}, {6, 7}, {0, 4}, {1, 5}, {2, 6}, {3, 7}}
	maxN := math.Inf(-1)
	projectV := func(point r3.Vec) float64 {
		d := point.Sub(origin)
		return d.X*v.X + d.Y*v.Y + d.Z*v.Z
	}
	projectN := func(point r3.Vec) float64 {
		d := point.Sub(origin)
		return d.X*n.X + d.Y*n.Y + d.Z*n.Z
	}
	consider := func(point r3.Vec) {
		vCoord := projectV(point)
		if vCoord >= vMin && vCoord <= vMax {
			maxN = math.Max(maxN, projectN(point))
		}
	}
	for _, point := range points {
		consider(point)
	}
	for _, edge := range edges {
		a, c := points[edge[0]], points[edge[1]]
		va, vc := projectV(a), projectV(c)
		if va == vc {
			continue
		}
		for _, target := range []float64{vMin, vMax} {
			ratio := (target - va) / (vc - va)
			if ratio > 0 && ratio < 1 {
				consider(a.Add(c.Sub(a).Scale(ratio)))
			}
		}
	}
	if math.IsInf(maxN, -1) {
		return 0, fmt.Errorf("height band %.3f..%.3f misses post stock", vMin, vMax)
	}
	return maxN, nil
}

func sectionPlaneZ(frame r3.Frame, point r3.Vec) (float64, error) {
	n := frame.V()
	if math.Abs(n.Z) < 1e-9 {
		return 0, fmt.Errorf("section plane is vertical")
	}
	o := frame.Origin()
	return o.Z - (n.X*(point.X-o.X)+n.Y*(point.Y-o.Y))/n.Z, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
