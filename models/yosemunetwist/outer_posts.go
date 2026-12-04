package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
)

type outerPostParams struct {
	endSetback, tenonHeight, firstSeat, secondSeat, rafterDrop float64
}

type supportedFrame struct {
	frameMembers
	outerA, outerB *decad.Body
}

func (b *builder) fitOuterPosts(frame frameMembers, lap lapParams, p outerPostParams) (supportedFrame, error) {
	gap := lap.clearance
	values := []float64{p.endSetback, p.tenonHeight, p.firstSeat, p.secondSeat, p.rafterDrop,
		lap.beamAInboard, lap.beamBInboard, lap.beamAOutboard, lap.postBelow, gap, beamBOutboard}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return supportedFrame{}, fmt.Errorf("outer post dimensions must be finite")
		}
	}
	if !(gap > 0) || !(p.endSetback > 52.5) || !(p.tenonHeight > 0) || !(lap.postBelow > 0) ||
		!(p.rafterDrop > 0) || !(lap.beamAInboard > 0) || !(lap.beamBInboard > 0) ||
		!(lap.beamAOutboard > 18+gap) || !(beamBOutboard > 18+gap) {
		return supportedFrame{}, fmt.Errorf("outer post dimensions and beam runs must be positive")
	}
	if math.Abs(p.firstSeat-p.secondSeat) < 45+2*gap {
		return supportedFrame{}, fmt.Errorf("outer rafter seats must be separated by at least %g mm", 45+2*gap)
	}
	if p.firstSeat <= 60+22.5+gap || p.secondSeat <= 60+22.5+gap ||
		p.firstSeat+22.5+gap >= lap.beamAInboard || p.secondSeat+22.5+gap >= lap.beamAInboard ||
		p.firstSeat+22.5+gap >= lap.beamBInboard || p.secondSeat+22.5+gap >= lap.beamBInboard {
		return supportedFrame{}, fmt.Errorf("rafter seats must fit in both inboard beam runs outside the crossing")
	}
	centerA, centerB := lap.beamAInboard-p.endSetback, lap.beamBInboard-p.endSetback
	if centerA-52.5 <= 60 || centerB-52.5 <= 60 || centerA+52.5 >= lap.beamAInboard ||
		centerB+52.5 >= lap.beamBInboard || p.tenonHeight+gap > 160-p.rafterDrop {
		return supportedFrame{}, fmt.Errorf("outer posts or tenons do not fit the inboard beam runs")
	}

	post := func(x, y float64) (*decad.Body, error) {
		base, err := b.box(x-52.5, y-52.5, -lap.postBelow-gap, 105, 105, lap.postBelow)
		if err != nil {
			return nil, fmt.Errorf("build outer post base: %w", err)
		}
		tenon, err := b.box(x-15, y-15, -gap-1, 30, 30, p.tenonHeight+1)
		if err != nil {
			return nil, fmt.Errorf("build outer post tenon: %w", err)
		}
		joined, err := decad.Union(base, tenon).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("join outer post tenon: %w", err)
		}
		return joined, nil
	}
	outerA, err := post(0, centerA)
	if err != nil {
		return supportedFrame{}, err
	}
	outerB, err := post(centerB, 0)
	if err != nil {
		return supportedFrame{}, err
	}

	cutSocket := func(host *decad.Body, x, y float64) (*decad.Body, error) {
		reach := lap.postBelow + gap + p.tenonHeight + 1
		tool, err := b.box(x-15-gap, y-15-gap, -lap.postBelow-gap-1,
			30+2*gap, 30+2*gap, reach)
		if err != nil {
			return nil, fmt.Errorf("build outer post socket: %w", err)
		}
		cut, err := decad.Cut(host, tool).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut outer post socket: %w", err)
		}
		return cut, nil
	}
	beamA, err := cutSocket(frame.beamA, 0, centerA)
	if err != nil {
		return supportedFrame{}, err
	}
	beamB, err := cutSocket(frame.beamB, centerB, 0)
	if err != nil {
		return supportedFrame{}, err
	}

	cutToePocket := func(host *decad.Body, risesX bool, outboard float64) (*decad.Body, error) {
		sqrt5 := math.Sqrt(5)
		point := r3.Vec{Z: 160 - p.rafterDrop}
		along := r3.Vec{X: 2 / sqrt5, Z: 1 / sqrt5}
		across := r3.Vec{Y: 1}
		if risesX {
			point.X = -60
		} else {
			point.Y = -60
			along = r3.Vec{Y: 2 / sqrt5, Z: 1 / sqrt5}
			across = r3.Vec{X: -1}
		}
		up := along.Cross(across)
		point = point.Sub(along.Scale(outboard + 100)).Sub(up.Scale(gap))
		toolFrame, err := r3.NewFrame(point, across, up)
		if err != nil {
			return nil, fmt.Errorf("place centered toe pocket: %w", err)
		}
		halfWidth := 22.5 + gap
		tool, err := b.prism(toolFrame, -halfWidth, 0, 2*halfWidth, 400, outboard+400)
		if err != nil {
			return nil, fmt.Errorf("build centered toe pocket: %w", err)
		}
		windowX, windowY := -62.0, -outboard-1
		windowWidth, windowLength := 124.0, 19+gap
		if risesX {
			windowX, windowY = -outboard-1, -62
			windowWidth, windowLength = 19+gap, 124
		}
		window, err := b.box(windowX, windowY, point.Z-1, windowWidth, windowLength, 600)
		if err != nil {
			return nil, fmt.Errorf("build centered toe pocket window: %w", err)
		}
		bounded, err := decad.Intersect(tool, window).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("bound centered toe pocket: %w", err)
		}
		cut, err := decad.Cut(host, bounded).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut centered toe pocket: %w", err)
		}
		return cut, nil
	}
	cutBearings := func(host *decad.Body, risesX bool, outboard float64, seats [2]float64) (*decad.Body, error) {
		end, sk, err := yosemune.CutRafterBearing(b.ctx, b.doc, host, yosemune.RafterBearing{
			Station: 0, Drop: p.rafterDrop, Height: 55, HalfWidth: 61, RisesX: risesX,
		})
		if err != nil {
			return nil, fmt.Errorf("cut eaves end bevel: %w", err)
		}
		b.sketches = append(b.sketches, sk)
		cut, err := cutToePocket(end, risesX, outboard)
		if err != nil {
			return nil, err
		}
		host = cut
		for _, station := range seats {
			cut, seatSketch, err := yosemune.CutRafterBearing(b.ctx, b.doc, host, yosemune.RafterBearing{
				Station: station, Drop: p.rafterDrop, Clearance: gap, HalfWidth: 22.5 + gap, RisesX: !risesX,
			})
			if err != nil {
				return nil, fmt.Errorf("cut rafter seat at %g: %w", station, err)
			}
			b.sketches = append(b.sketches, seatSketch)
			host = cut
		}
		return host, nil
	}
	beamA, err = cutBearings(beamA, false, lap.beamAOutboard, [2]float64{p.firstSeat, p.secondSeat})
	if err != nil {
		return supportedFrame{}, err
	}
	beamB, err = cutBearings(beamB, true, beamBOutboard, [2]float64{p.firstSeat, p.secondSeat})
	if err != nil {
		return supportedFrame{}, err
	}

	frame.beamA, frame.beamB = beamA, beamB
	return supportedFrame{frameMembers: frame, outerA: outerA, outerB: outerB}, nil
}
