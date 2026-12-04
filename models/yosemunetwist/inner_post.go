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

func (b *builder) fitInnerPost(hip *decad.Body, underside r3.Frame, p hipParams, center, gap float64) (innerPostFit, error) {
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
	linePoint := underside.Origin().Add(underside.V().Scale(57.5))
	tFar := (center + 52.5 - linePoint.X) / underside.N().X
	if !(tFar+12+4.5+gap < p.inboard) || !finite(tFar) {
		return result, fmt.Errorf("fit interior post: key station %.3f with half-width exceeds inboard hip stock %.3f", tFar+12, p.inboard)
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
	topZ := topBase + p.depth/underside.V().Z + 130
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

	keyStation := tFar + 12
	keyCenter := underside.Origin().Add(underside.N().Scale(keyStation)).Add(underside.V().Scale(50))
	keyFrameOrigin := keyCenter.Add(underside.U().Scale(25))
	keyFrame, err := r3.NewFrame(keyFrameOrigin, underside.N(), underside.V())
	if err != nil {
		return result, fmt.Errorf("fit interior post: place key frame: %w", err)
	}
	key, err := b.prism(keyFrame, -4.5, -7.5, 9, 15, 50)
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
	result = innerPostFit{hip: shapedHip, post: post, key: key}
	return result, nil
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
