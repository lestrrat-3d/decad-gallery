package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

type bracedFrame struct {
	supportedFrame
	brace *decad.Body
}

func (b *builder) fitBrace(frame supportedFrame, params lapParams, station float64) (bracedFrame, error) {
	gap := params.clearance
	if !braceFinite(station) || !braceFinite(gap) || !braceFinite(params.beamAInboard) || !braceFinite(params.beamBInboard) {
		return bracedFrame{}, fmt.Errorf("brace inputs must be finite")
	}
	if gap < 0 {
		return bracedFrame{}, fmt.Errorf("brace clearance must not be negative")
	}
	edge := (52.5 + gap) * math.Sqrt2
	first := station - edge
	last := station + 15 + gap + edge
	if first <= 60 || last >= params.beamAInboard || last >= params.beamBInboard {
		return bracedFrame{}, fmt.Errorf("brace station %.6g leaves no room for both housings [%g,%g]", station, first, last)
	}

	plan, err := r3.NewFrame(
		r3.Vec{X: (station + 60) / 2, Y: (station + 60) / 2, Z: 55},
		r3.Vec{X: 1, Y: -1}, r3.Vec{X: 1, Y: 1},
	)
	if err != nil {
		return bracedFrame{}, fmt.Errorf("brace stock frame: %w", err)
	}
	stockLength := math.Sqrt2*(station-30) + 210
	brace, err := b.prism(plan, -stockLength/2, -52.5, stockLength, 105, 105)
	if err != nil {
		return bracedFrame{}, fmt.Errorf("build brace stock: %w", err)
	}
	clip, err := b.box(45, 45, 54, station+120, station+120, 108)
	if err != nil {
		return bracedFrame{}, fmt.Errorf("build brace plan clip: %w", err)
	}
	brace, err = decad.Intersect(brace, clip).Do(b.ctx)
	if err != nil {
		return bracedFrame{}, fmt.Errorf("clip brace shoulders: %w", err)
	}

	beamA, beamB := frame.beamA, frame.beamB
	for _, name := range []string{"A", "B"} {
		tool, err := b.braceHousingTool(plan, station, gap)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("build beam %s brace housing tool: %w", name, err)
		}
		if name == "A" {
			beamA, err = decad.Cut(beamA, tool).Do(b.ctx)
		} else {
			beamB, err = decad.Cut(beamB, tool).Do(b.ctx)
		}
		if err != nil {
			return bracedFrame{}, fmt.Errorf("cut beam %s broad brace housing: %w", name, err)
		}
	}

	for _, joint := range []struct {
		name  string
		beam  *decad.Body
		width r3.Vec
		depth r3.Vec
	}{
		{"A", beamA, r3.Vec{X: 0, Y: 1}, r3.Vec{X: -1, Y: 0}},
		{"B", beamB, r3.Vec{X: -1, Y: 0}, r3.Vec{X: 0, Y: -1}},
	} {
		jointFrame, err := r3.NewFrame(r3.Vec{X: 45, Y: station + 15, Z: 107.5}, joint.width, joint.depth)
		if joint.name == "B" {
			jointFrame, err = r3.NewFrame(r3.Vec{X: station + 15, Y: 45, Z: 107.5}, joint.width, joint.depth)
		}
		if err != nil {
			return bracedFrame{}, fmt.Errorf("build beam %s dovetail frame: %w", joint.name, err)
		}
		tenon, err := b.braceDovetail(jointFrame, -1, 30, 0, 52.5)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("build beam %s brace tenon: %w", joint.name, err)
		}
		brace, err = decad.Union(brace, tenon).Do(b.ctx)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("join beam %s brace tenon: %w", joint.name, err)
		}

		toolFrame, err := r3.NewFrame(jointFrame.Origin().Sub(r3.Vec{Z: gap}), joint.width, joint.depth)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("build beam %s receiver frame: %w", joint.name, err)
		}
		tool, err := b.braceDovetail(toolFrame, -1, 30+gap, gap*math.Sqrt(1+1.0/16), 52.5+2*gap)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("build beam %s brace receiver: %w", joint.name, err)
		}
		beam, err := decad.Cut(joint.beam, tool).Do(b.ctx)
		if err != nil {
			return bracedFrame{}, fmt.Errorf("cut beam %s brace receiver: %w", joint.name, err)
		}
		if joint.name == "A" {
			beamA = beam
		} else {
			beamB = beam
		}
	}

	frame.beamA = beamA
	frame.beamB = beamB
	return bracedFrame{supportedFrame: frame, brace: brace}, nil
}

func (b *builder) braceHousingTool(plan r3.Frame, station, gap float64) (*decad.Body, error) {
	length := math.Sqrt2*(station-30) + 210
	base, err := r3.NewFrame(
		r3.Vec{X: plan.Origin().X, Y: plan.Origin().Y, Z: 55 - gap}, plan.U(), plan.V(),
	)
	if err != nil {
		return nil, fmt.Errorf("build housing strip frame: %w", err)
	}
	strip, err := b.prism(base, -length/2, -(52.5 + gap), length, 105+2*gap, 106+gap)
	if err != nil {
		return nil, fmt.Errorf("extrude diagonal housing strip: %w", err)
	}
	clip, err := b.box(45-gap, 45-gap, 55-gap, station+120+gap, station+120+gap, 106+gap)
	if err != nil {
		return nil, fmt.Errorf("build housing clipping box: %w", err)
	}
	tool, err := decad.Intersect(strip, clip).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("clip diagonal housing strip: %w", err)
	}
	return tool, nil
}

func (b *builder) braceDovetail(frame r3.Frame, depthStart, depthEnd, sideClearance, height float64) (*decad.Body, error) {
	sk, err := yosemune.SectionSketch(frame)
	if err != nil {
		return nil, fmt.Errorf("create dovetail sketch: %w", err)
	}
	nearHalf := 15 + depthStart/4 + sideClearance
	farHalf := 15 + depthEnd/4 + sideClearance
	nearLeft := sk.CreatePoint(-nearHalf, depthStart)
	nearRight := sk.CreatePoint(nearHalf, depthStart)
	farLeft := sk.CreatePoint(-farHalf, depthEnd)
	farRight := sk.CreatePoint(farHalf, depthEnd)
	near := sk.CreateLine(nearLeft, nearRight)
	far := sk.CreateLine(farRight, farLeft)
	sk.CreateLine(nearRight, farRight)
	sk.CreateLine(farLeft, nearLeft)
	sk.AddConstraint(
		sketch.NewHorizontal(near), sketch.NewHorizontal(far),
		sketch.NewHorizontalDistance(sk.Origin(), nearLeft, -nearHalf),
		sketch.NewVerticalDistance(sk.Origin(), nearLeft, depthStart),
		sketch.NewHorizontalDistance(nearLeft, nearRight, 2*nearHalf),
		sketch.NewVerticalDistance(nearLeft, farLeft, depthEnd-depthStart),
		sketch.NewHorizontalDistance(nearLeft, farLeft, -(farHalf-nearHalf)),
		sketch.NewHorizontalDistance(farLeft, farRight, 2*farHalf),
	)
	b.sketches = append(b.sketches, sk)
	body, err := yosemune.ExtrudeSection(b.ctx, b.doc, sk, height)
	if err != nil {
		return nil, fmt.Errorf("extrude dovetail: %w", err)
	}
	return body, nil
}

func braceFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
